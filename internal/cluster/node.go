package cluster

// Node describes one HTTP server in the xHashSphere cluster.
type Node struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}
