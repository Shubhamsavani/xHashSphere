package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Shubhamsavani/xHashSphere/internal/cluster"
	"github.com/Shubhamsavani/xHashSphere/internal/config"
	"github.com/Shubhamsavani/xHashSphere/internal/store"
)

// Handler contains the dependencies needed by the HTTP API.
type Handler struct {
	cfg        config.Config
	router     *cluster.Router
	store      *store.MemoryStore
	httpClient *http.Client
}

// NewHandler creates the HTTP API handler for one node.
func NewHandler(cfg config.Config, router *cluster.Router, store *store.MemoryStore) *Handler {
	return &Handler{
		cfg:    cfg,
		router: router,
		store:  store,
		httpClient: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

// Routes returns all HTTP routes for this node.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/nodes", h.handleNodes)
	mux.HandleFunc("/kv/", h.handleKV)

	return mux
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"node":   h.cfg.NodeID,
	})
}

func (h *Handler) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, nodesResponse{
		Self:              h.selfNode(),
		Nodes:             h.cfg.Nodes,
		ReplicationFactor: h.cfg.ReplicationFactor,
	})
}

func (h *Handler) handleKV(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	if key == "" {
		writeError(w, http.StatusBadRequest, "key is required")
		return
	}

	switch r.Method {
	case http.MethodPut:
		isReplicaWrite := r.Header.Get(replicaHeader) == "true"
		if !isReplicaWrite && !h.router.IsPrimary(key) {
			if r.Header.Get(forwardedHeader) == "true" {
				writeError(w, http.StatusBadGateway, "request reached non-primary node after forwarding")
				return
			}

			h.forwardToPrimary(w, r, key)
			return
		}

		h.handleKVPut(w, r, key)
	case http.MethodGet:
		if r.Header.Get(readTargetHeader) == "true" {
			h.handleKVGetLocal(w, key)
			return
		}
		if r.Header.Get(forwardedHeader) == "true" && !h.router.IsPrimary(key) {
			writeError(w, http.StatusBadGateway, "request reached non-primary node after forwarding")
			return
		}

		h.handleKVGetWithFallback(w, r, key)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) forwardToPrimary(w http.ResponseWriter, r *http.Request, key string) {
	primary, ok := h.router.PrimaryForKey(key)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "no primary node available")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("read request body: %v", err))
		return
	}

	targetURL := strings.TrimRight(primary.URL, "/") + r.URL.RequestURI()
	req, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("create forwarded request: %v", err))
		return
	}

	req.Header = r.Header.Clone()
	req.Header.Set(forwardedHeader, "true")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("forward request to primary %s: %v", primary.ID, err))
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (h *Handler) handleKVPut(w http.ResponseWriter, r *http.Request, key string) {
	value, err := parseValue(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.store.Put(key, value)
	if r.Header.Get(replicaHeader) != "true" {
		h.replicatePut(r, key, value)
	}

	writeJSON(w, http.StatusOK, kvResponse{
		Key:   key,
		Value: value,
		Node:  h.cfg.NodeID,
	})
}

func (h *Handler) replicatePut(r *http.Request, key string, value string) {
	targets := h.router.WriteTargets(key)
	if len(targets) <= 1 {
		return
	}

	type replicationResult struct {
		node cluster.Node
		err  error
	}

	results := make(chan replicationResult, len(targets)-1)
	replicaCount := 0
	for _, target := range targets {
		if target.ID == h.cfg.NodeID {
			continue
		}

		replicaCount++
		go func(target cluster.Node) {
			err := h.sendReplicaPut(r, target, key, value)
			results <- replicationResult{node: target, err: err}
		}(target)
	}

	for i := 0; i < replicaCount; i++ {
		result := <-results
		if result.err != nil {
			log.Printf("replication failed node=%s key=%s error=%v", result.node.ID, key, result.err)
		}
	}
}

func (h *Handler) sendReplicaPut(r *http.Request, target cluster.Node, key string, value string) error {
	targetURL := strings.TrimRight(target.URL, "/") + "/kv/" + key
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPut, targetURL, strings.NewReader(value))
	if err != nil {
		return fmt.Errorf("create replica request: %w", err)
	}

	req.Header.Set(replicaHeader, "true")
	req.Header.Set("Content-Type", "text/plain")

	resp, err := h.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send replica request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("replica returned status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}

func (h *Handler) handleKVGetWithFallback(w http.ResponseWriter, r *http.Request, key string) {
	targets := h.router.ReadTargets(key)
	if len(targets) == 0 {
		writeError(w, http.StatusServiceUnavailable, "no read targets available")
		return
	}

	for _, target := range targets {
		if target.ID == h.cfg.NodeID {
			value, ok := h.store.Get(key)
			if ok {
				writeJSON(w, http.StatusOK, kvResponse{
					Key:   key,
					Value: value,
					Node:  h.cfg.NodeID,
				})
				return
			}
			continue
		}

		resp, err := h.readFromNode(r, target, key)
		if err != nil {
			log.Printf("read fallback failed node=%s key=%s error=%v", target.ID, key, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			copyHeaders(w.Header(), resp.Header)
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
			return
		}

		_, _ = io.Copy(io.Discard, resp.Body)
		if resp.StatusCode != http.StatusNotFound {
			log.Printf("read fallback skipped node=%s key=%s status=%d", target.ID, key, resp.StatusCode)
		}
	}

	writeError(w, http.StatusNotFound, fmt.Sprintf("key %q not found", key))
}

func (h *Handler) readFromNode(r *http.Request, target cluster.Node, key string) (*http.Response, error) {
	targetURL := strings.TrimRight(target.URL, "/") + "/kv/" + key
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create read request: %w", err)
	}

	req.Header.Set(readTargetHeader, "true")
	return h.httpClient.Do(req)
}

func (h *Handler) handleKVGetLocal(w http.ResponseWriter, key string) {
	value, ok := h.store.Get(key)
	if !ok {
		writeError(w, http.StatusNotFound, fmt.Sprintf("key %q not found", key))
		return
	}

	writeJSON(w, http.StatusOK, kvResponse{
		Key:   key,
		Value: value,
		Node:  h.cfg.NodeID,
	})
}

func (h *Handler) selfNode() cluster.Node {
	for _, node := range h.cfg.Nodes {
		if node.ID == h.cfg.NodeID {
			return node
		}
	}

	return cluster.Node{ID: h.cfg.NodeID, URL: h.cfg.PublicURL}
}

type nodesResponse struct {
	Self              cluster.Node   `json:"self"`
	Nodes             []cluster.Node `json:"nodes"`
	ReplicationFactor int            `json:"replication_factor"`
}

type kvResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Node  string `json:"node"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type putValueRequest struct {
	Value string `json:"value"`
}

const (
	forwardedHeader  = "X-XHashSphere-Forwarded"
	replicaHeader    = "X-XHashSphere-Replica"
	readTargetHeader = "X-XHashSphere-Read-Target"
)

func parseValue(r *http.Request) (string, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("read request body: %w", err)
	}
	if len(body) == 0 {
		return "", fmt.Errorf("value body is required")
	}

	var jsonBody putValueRequest
	if err := json.Unmarshal(body, &jsonBody); err == nil {
		return jsonBody.Value, nil
	}

	return strings.TrimRight(string(body), "\r\n"), nil
}

func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
