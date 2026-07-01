package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Shubhamsavani/xHashSphere/internal/cluster"
)

const defaultReplicationFactor = 2

// Config is everything one xHashSphere process needs to know at startup.
type Config struct {
	NodeID            string
	Addr              string
	PublicURL         string
	Nodes             []cluster.Node
	ReplicationFactor int
}

// Load reads configuration from environment variables and validates it.
func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}

	cfg := Config{
		NodeID:            strings.TrimSpace(os.Getenv("NODE_ID")),
		Addr:              strings.TrimSpace(os.Getenv("ADDR")),
		PublicURL:         strings.TrimSpace(os.Getenv("PUBLIC_URL")),
		ReplicationFactor: defaultReplicationFactor,
	}

	nodes, err := parseClusterNodes(os.Getenv("CLUSTER_NODES"))
	if err != nil {
		return Config{}, err
	}
	cfg.Nodes = nodes

	if rawRF := strings.TrimSpace(os.Getenv("REPLICATION_FACTOR")); rawRF != "" {
		rf, err := strconv.Atoi(rawRF)
		if err != nil {
			return Config{}, fmt.Errorf("REPLICATION_FACTOR must be a number: %w", err)
		}
		cfg.ReplicationFactor = rf
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d invalid line, expected KEY=VALUE", path, lineNumber)
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			return fmt.Errorf("%s:%d empty key", path, lineNumber)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("%s:%d set %s: %w", path, lineNumber, key, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan %s: %w", path, err)
	}

	return nil
}

func parseClusterNodes(raw string) ([]cluster.Node, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("CLUSTER_NODES is required")
	}

	parts := strings.Split(raw, ",")
	nodes := make([]cluster.Node, 0, len(parts))
	seen := make(map[string]bool, len(parts))

	for _, part := range parts {
		pair := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(pair) != 2 {
			return nil, fmt.Errorf("invalid CLUSTER_NODES entry %q, expected id=url", part)
		}

		id := strings.TrimSpace(pair[0])
		url := strings.TrimSpace(pair[1])
		if id == "" {
			return nil, fmt.Errorf("CLUSTER_NODES contains an empty node id")
		}
		if url == "" {
			return nil, fmt.Errorf("CLUSTER_NODES contains an empty url for node %q", id)
		}
		if seen[id] {
			return nil, fmt.Errorf("CLUSTER_NODES contains duplicate node id %q", id)
		}

		seen[id] = true
		nodes = append(nodes, cluster.Node{ID: id, URL: url})
	}

	return nodes, nil
}

func (c *Config) validate() error {
	if c.NodeID == "" {
		return fmt.Errorf("NODE_ID is required")
	}
	if c.Addr == "" {
		return fmt.Errorf("ADDR is required")
	}
	if c.PublicURL == "" {
		return fmt.Errorf("PUBLIC_URL is required")
	}
	if len(c.Nodes) == 0 {
		return fmt.Errorf("CLUSTER_NODES must contain at least one node")
	}
	if c.ReplicationFactor < 1 {
		return fmt.Errorf("REPLICATION_FACTOR must be at least 1")
	}

	foundSelf := false
	for _, node := range c.Nodes {
		if node.ID == c.NodeID {
			foundSelf = true
			break
		}
	}
	if !foundSelf {
		return fmt.Errorf("NODE_ID %q is not present in CLUSTER_NODES", c.NodeID)
	}

	if c.ReplicationFactor > len(c.Nodes) {
		c.ReplicationFactor = len(c.Nodes)
	}

	return nil
}
