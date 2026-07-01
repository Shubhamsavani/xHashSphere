package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Shubhamsavani/xHashSphere/internal/cluster"
	"github.com/Shubhamsavani/xHashSphere/internal/config"
	"github.com/Shubhamsavani/xHashSphere/internal/store"
)

func TestHealth(t *testing.T) {
	handler := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
	if body["node"] != "node1" {
		t.Fatalf("expected node1, got %q", body["node"])
	}
}

func TestHealthRejectsUnsupportedMethod(t *testing.T) {
	handler := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestNodes(t *testing.T) {
	handler := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/nodes", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body nodesResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Self.ID != "node1" {
		t.Fatalf("expected self node1, got %q", body.Self.ID)
	}
	if len(body.Nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(body.Nodes))
	}
	if body.ReplicationFactor != 2 {
		t.Fatalf("expected replication factor 2, got %d", body.ReplicationFactor)
	}
}

func TestNodesRejectsUnsupportedMethod(t *testing.T) {
	handler := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/nodes", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestPutKVWithRawBodyStoresValue(t *testing.T) {
	handler := newTestHandlerForPrimaryKey("name")

	req := httptest.NewRequest(http.MethodPut, "/kv/name", bytes.NewBufferString("shubham"))
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body kvResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Key != "name" {
		t.Fatalf("expected key name, got %q", body.Key)
	}
	if body.Value != "shubham" {
		t.Fatalf("expected value shubham, got %q", body.Value)
	}
	if body.Node != handler.cfg.NodeID {
		t.Fatalf("expected node %s, got %q", handler.cfg.NodeID, body.Node)
	}
}

func TestPutKVWithJSONBodyStoresValue(t *testing.T) {
	handler := newTestHandlerForPrimaryKey("city")

	req := httptest.NewRequest(http.MethodPut, "/kv/city", bytes.NewBufferString(`{"value":"mumbai"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var body kvResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Key != "city" {
		t.Fatalf("expected key city, got %q", body.Key)
	}
	if body.Value != "mumbai" {
		t.Fatalf("expected value mumbai, got %q", body.Value)
	}
}

func TestGetKVReturnsStoredValue(t *testing.T) {
	handler := newTestHandlerForPrimaryKey("language")

	putReq := httptest.NewRequest(http.MethodPut, "/kv/language", bytes.NewBufferString("go"))
	putRec := httptest.NewRecorder()
	handler.Routes().ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected put status %d, got %d", http.StatusOK, putRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/kv/language", nil)
	getRec := httptest.NewRecorder()
	handler.Routes().ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected get status %d, got %d", http.StatusOK, getRec.Code)
	}

	var body kvResponse
	if err := json.NewDecoder(getRec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Key != "language" {
		t.Fatalf("expected key language, got %q", body.Key)
	}
	if body.Value != "go" {
		t.Fatalf("expected value go, got %q", body.Value)
	}
	if body.Node != handler.cfg.NodeID {
		t.Fatalf("expected node %s, got %q", handler.cfg.NodeID, body.Node)
	}
}

func TestGetKVMissingKeyReturnsNotFound(t *testing.T) {
	handler := newTestHandlerForPrimaryKey("missing")

	req := httptest.NewRequest(http.MethodGet, "/kv/missing", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestKVRequiresKey(t *testing.T) {
	handler := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/kv/", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestKVRejectsUnsupportedMethod(t *testing.T) {
	handler := newTestHandlerForPrimaryKey("name")

	req := httptest.NewRequest(http.MethodDelete, "/kv/name", nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestPutKVForwardsToPrimary(t *testing.T) {
	key := "forward-put"
	nodes := testNodes()
	primary := primaryForKey(t, nodes, key)
	nodes = withNodeURL(nodes, primary.ID, "http://primary.test")
	handler := newTestHandlerWithConfig(configForNode(firstDifferentNodeID(nodes, primary.ID), nodes))
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut {
			t.Fatalf("expected forwarded method PUT, got %s", r.Method)
		}
		if r.URL.Path != "/kv/"+key {
			t.Fatalf("expected forwarded path /kv/%s, got %s", key, r.URL.Path)
		}
		if r.Header.Get(forwardedHeader) != "true" {
			t.Fatal("expected forwarded header")
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(body) != "value-from-client" {
			t.Fatalf("expected forwarded body, got %q", string(body))
		}

		return jsonResponse(http.StatusOK, kvResponse{
			Key:   key,
			Value: "value-from-primary",
			Node:  primary.ID,
		}), nil
	})}

	req := httptest.NewRequest(http.MethodPut, "/kv/"+key, bytes.NewBufferString("value-from-client"))
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var body kvResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Node != primary.ID {
		t.Fatalf("expected response from primary %s, got %s", primary.ID, body.Node)
	}
	if body.Value != "value-from-primary" {
		t.Fatalf("expected primary response value, got %q", body.Value)
	}
}

func TestGetKVForwardsToPrimary(t *testing.T) {
	key := "forward-get"
	nodes := testNodes()
	primary := primaryForKey(t, nodes, key)
	nodes = withNodeURL(nodes, primary.ID, "http://primary.test")
	handler := newTestHandlerWithConfig(configForNode(firstDifferentNodeID(nodes, primary.ID), nodes))
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet {
			t.Fatalf("expected forwarded method GET, got %s", r.Method)
		}
		if r.URL.Path != "/kv/"+key {
			t.Fatalf("expected forwarded path /kv/%s, got %s", key, r.URL.Path)
		}
		if r.Header.Get(readTargetHeader) != "true" {
			t.Fatal("expected read target header")
		}

		return jsonResponse(http.StatusOK, kvResponse{
			Key:   key,
			Value: "value-from-primary",
			Node:  primary.ID,
		}), nil
	})}

	req := httptest.NewRequest(http.MethodGet, "/kv/"+key, nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var body kvResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Node != primary.ID {
		t.Fatalf("expected response from primary %s, got %s", primary.ID, body.Node)
	}
	if body.Value != "value-from-primary" {
		t.Fatalf("expected primary response value, got %q", body.Value)
	}
}

func TestGetKVFallsBackToReplicaWhenPrimaryMisses(t *testing.T) {
	key := "fallback-key"
	nodes := testNodes()
	ring := cluster.NewRing(nodes)
	targets := ring.ReplicasForKey(key, 2)
	if len(targets) != 2 {
		t.Fatalf("expected 2 read targets, got %d", len(targets))
	}

	handler := newTestHandlerWithConfig(configForNode(firstNodeNotIn(nodes, targets), nodes))
	var requested []string
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requested = append(requested, r.URL.Host)
		if r.Header.Get(readTargetHeader) != "true" {
			t.Fatal("expected read target header")
		}

		switch r.URL.Host {
		case strings.TrimPrefix(targets[0].URL, "http://"):
			return jsonResponse(http.StatusNotFound, errorResponse{Error: "missing on primary"}), nil
		case strings.TrimPrefix(targets[1].URL, "http://"):
			return jsonResponse(http.StatusOK, kvResponse{
				Key:   key,
				Value: "value-from-replica",
				Node:  targets[1].ID,
			}), nil
		default:
			t.Fatalf("unexpected read target %s", r.URL.Host)
			return nil, nil
		}
	})}

	req := httptest.NewRequest(http.MethodGet, "/kv/"+key, nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var body kvResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Value != "value-from-replica" {
		t.Fatalf("expected replica value, got %q", body.Value)
	}
	if body.Node != targets[1].ID {
		t.Fatalf("expected replica node %s, got %s", targets[1].ID, body.Node)
	}
	if len(requested) != 2 {
		t.Fatalf("expected primary then replica requests, got %d", len(requested))
	}
}

func TestGetKVReturnsNotFoundAfterAllReadTargetsMiss(t *testing.T) {
	key := "missing-everywhere"
	nodes := testNodes()
	ring := cluster.NewRing(nodes)
	targets := ring.ReplicasForKey(key, 2)

	handler := newTestHandlerWithConfig(configForNode(firstNodeNotIn(nodes, targets), nodes))
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusNotFound, errorResponse{Error: "missing"}), nil
	})}

	req := httptest.NewRequest(http.MethodGet, "/kv/"+key, nil)
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

func TestForwardedRequestStopsOnNonPrimary(t *testing.T) {
	key := "loop-protection"
	nodes := testNodes()
	primary := primaryForKey(t, nodes, key)
	handler := newTestHandlerWithConfig(configForNode(firstDifferentNodeID(nodes, primary.ID), nodes))

	req := httptest.NewRequest(http.MethodGet, "/kv/"+key, nil)
	req.Header.Set(forwardedHeader, "true")
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status %d, got %d", http.StatusBadGateway, rec.Code)
	}
}

func TestPrimaryPutReplicatesToReplicaTargets(t *testing.T) {
	key := "replicated-key"
	nodes := testNodes()
	primary := primaryForKey(t, nodes, key)
	handler := newTestHandlerWithConfig(configForNode(primary.ID, nodes))

	var mu sync.Mutex
	var replicaRequests []*http.Request
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read replica body: %v", err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		mu.Lock()
		replicaRequests = append(replicaRequests, r)
		mu.Unlock()

		if r.Method != http.MethodPut {
			t.Fatalf("expected replica method PUT, got %s", r.Method)
		}
		if r.URL.Path != "/kv/"+key {
			t.Fatalf("expected replica path /kv/%s, got %s", key, r.URL.Path)
		}
		if r.Header.Get(replicaHeader) != "true" {
			t.Fatal("expected replica header")
		}
		if string(body) != "replica-value" {
			t.Fatalf("expected replica body, got %q", string(body))
		}

		return jsonResponse(http.StatusOK, kvResponse{
			Key:   key,
			Value: "replica-value",
			Node:  "replica",
		}), nil
	})}

	req := httptest.NewRequest(http.MethodPut, "/kv/"+key, bytes.NewBufferString("replica-value"))
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	mu.Lock()
	gotReplicaRequests := len(replicaRequests)
	mu.Unlock()
	if gotReplicaRequests != handler.cfg.ReplicationFactor-1 {
		t.Fatalf("expected %d replica request, got %d", handler.cfg.ReplicationFactor-1, gotReplicaRequests)
	}
}

func TestReplicaPutStoresLocallyWithoutFanout(t *testing.T) {
	key := "replica-local"
	nodes := testNodes()
	primary := primaryForKey(t, nodes, key)
	replicaID := firstDifferentNodeID(nodes, primary.ID)
	handler := newTestHandlerWithConfig(configForNode(replicaID, nodes))

	replicationCalls := 0
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		replicationCalls++
		return jsonResponse(http.StatusOK, map[string]string{"status": "unexpected"}), nil
	})}

	req := httptest.NewRequest(http.MethodPut, "/kv/"+key, bytes.NewBufferString("stored-on-replica"))
	req.Header.Set(replicaHeader, "true")
	rec := httptest.NewRecorder()

	handler.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
	value, ok := handler.store.Get(key)
	if !ok {
		t.Fatal("expected replica write to store value locally")
	}
	if value != "stored-on-replica" {
		t.Fatalf("expected replica value, got %q", value)
	}
	if replicationCalls != 0 {
		t.Fatalf("expected no fanout from replica write, got %d calls", replicationCalls)
	}
}

func newTestHandler() *Handler {
	return newTestHandlerWithConfig(configForNode("node1", testNodes()))
}

func newTestHandlerForPrimaryKey(key string) *Handler {
	nodes := testNodes()
	primary := primaryForKey(nil, nodes, key)

	return newTestHandlerWithConfig(configForNode(primary.ID, nodes))
}

func newTestHandlerWithConfig(cfg config.Config) *Handler {
	ring := cluster.NewRing(cfg.Nodes)
	router := cluster.NewRouter(cfg.NodeID, ring, cfg.ReplicationFactor)

	handler := NewHandler(cfg, router, store.NewMemoryStore())
	handler.httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			return jsonResponse(http.StatusNotFound, errorResponse{Error: "missing"}), nil
		}
		return jsonResponse(http.StatusOK, map[string]string{"status": "ok"}), nil
	})}

	return handler
}

func configForNode(nodeID string, nodes []cluster.Node) config.Config {
	publicURL := ""
	for _, node := range nodes {
		if node.ID == nodeID {
			publicURL = node.URL
			break
		}
	}

	return config.Config{
		NodeID:            nodeID,
		Addr:              ":8081",
		PublicURL:         publicURL,
		Nodes:             nodes,
		ReplicationFactor: 2,
	}
}

func testNodes() []cluster.Node {
	return []cluster.Node{
		{ID: "node1", URL: "http://localhost:8081"},
		{ID: "node2", URL: "http://localhost:8082"},
		{ID: "node3", URL: "http://localhost:8083"},
	}
}

func primaryForKey(t *testing.T, nodes []cluster.Node, key string) cluster.Node {
	if t != nil {
		t.Helper()
	}

	ring := cluster.NewRing(nodes)
	primary, ok := ring.PrimaryForKey(key)
	if !ok {
		if t != nil {
			t.Fatal("expected primary")
		}
		panic("expected primary")
	}

	return primary
}

func withNodeURL(nodes []cluster.Node, id string, url string) []cluster.Node {
	updated := append([]cluster.Node(nil), nodes...)
	for i := range updated {
		if updated[i].ID == id {
			updated[i].URL = url
		}
	}

	return updated
}

func firstDifferentNodeID(nodes []cluster.Node, id string) string {
	for _, node := range nodes {
		if node.ID != id {
			return node.ID
		}
	}

	return ""
}

func firstNodeNotIn(nodes []cluster.Node, targets []cluster.Node) string {
	targetIDs := make(map[string]bool, len(targets))
	for _, target := range targets {
		targetIDs[target.ID] = true
	}

	for _, node := range nodes {
		if !targetIDs[node.ID] {
			return node.ID
		}
	}

	return nodes[0].ID
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func jsonResponse(status int, payload any) *http.Response {
	var body bytes.Buffer
	_ = json.NewEncoder(&body).Encode(payload)

	return &http.Response{
		StatusCode: status,
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
		Body: io.NopCloser(&body),
	}
}
