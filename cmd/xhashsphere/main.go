package main

import (
	"log"
	"net/http"

	"github.com/Shubhamsavani/xHashSphere/internal/api"
	"github.com/Shubhamsavani/xHashSphere/internal/cluster"
	"github.com/Shubhamsavani/xHashSphere/internal/config"
	"github.com/Shubhamsavani/xHashSphere/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	log.Printf(
		"starting xHashSphere node=%s addr=%s public_url=%s replication_factor=%d",
		cfg.NodeID,
		cfg.Addr,
		cfg.PublicURL,
		cfg.ReplicationFactor,
	)

	for _, node := range cfg.Nodes {
		log.Printf("cluster node id=%s url=%s", node.ID, node.URL)
	}

	ring := cluster.NewRing(cfg.Nodes)
	router := cluster.NewRouter(cfg.NodeID, ring, cfg.ReplicationFactor)
	memoryStore := store.NewMemoryStore()
	handler := api.NewHandler(cfg, router, memoryStore)

	log.Printf("listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, handler.Routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
