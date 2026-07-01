package cluster

// Router makes key ownership decisions for the current node.
type Router struct {
	selfID            string
	ring              *Ring
	replicationFactor int
}

// NewRouter creates a router for one running node.
func NewRouter(selfID string, ring *Ring, replicationFactor int) *Router {
	return &Router{
		selfID:            selfID,
		ring:              ring,
		replicationFactor: replicationFactor,
	}
}

// PrimaryForKey returns the primary owner for a key.
func (r *Router) PrimaryForKey(key string) (Node, bool) {
	if r.ring == nil {
		return Node{}, false
	}

	return r.ring.PrimaryForKey(key)
}

// IsPrimary reports whether the current node is the primary owner for a key.
func (r *Router) IsPrimary(key string) bool {
	primary, ok := r.PrimaryForKey(key)
	return ok && primary.ID == r.selfID
}

// WriteTargets returns the primary plus replica nodes for a write.
func (r *Router) WriteTargets(key string) []Node {
	if r.ring == nil {
		return nil
	}

	return r.ring.ReplicasForKey(key, r.replicationFactor)
}

// ReadTargets returns nodes in the order reads should try them.
func (r *Router) ReadTargets(key string) []Node {
	return r.WriteTargets(key)
}
