package cluster

import (
	"fmt"
	"hash/fnv"
	"sort"
)

const virtualNodesPerNode = 100

// Ring maps keys to cluster nodes using consistent hashing.
type Ring struct {
	nodes      []Node
	hashes     []uint32
	hashToNode map[uint32]Node
}

// NewRing builds a consistent hash ring from the given cluster nodes.
func NewRing(nodes []Node) *Ring {
	ring := &Ring{
		nodes:      append([]Node(nil), nodes...),
		hashes:     make([]uint32, 0, len(nodes)*virtualNodesPerNode),
		hashToNode: make(map[uint32]Node, len(nodes)*virtualNodesPerNode),
	}

	for _, node := range nodes {
		for i := 0; i < virtualNodesPerNode; i++ {
			virtualNodeKey := fmt.Sprintf("%s#%d", node.ID, i)
			hash := hashKey(virtualNodeKey)

			ring.hashes = append(ring.hashes, hash)
			ring.hashToNode[hash] = node
		}
	}

	sort.Slice(ring.hashes, func(i, j int) bool {
		return ring.hashes[i] < ring.hashes[j]
	})

	return ring
}

// PrimaryForKey returns the primary owner for a key.
func (r *Ring) PrimaryForKey(key string) (Node, bool) {
	if len(r.hashes) == 0 {
		return Node{}, false
	}

	index := r.indexForKey(key)
	return r.hashToNode[r.hashes[index]], true
}

// ReplicasForKey returns the primary plus replica nodes for a key.
func (r *Ring) ReplicasForKey(key string, replicationFactor int) []Node {
	if len(r.hashes) == 0 || replicationFactor < 1 {
		return nil
	}
	if replicationFactor > len(r.nodes) {
		replicationFactor = len(r.nodes)
	}

	start := r.indexForKey(key)
	replicas := make([]Node, 0, replicationFactor)
	seen := make(map[string]bool, replicationFactor)

	for offset := 0; len(replicas) < replicationFactor && offset < len(r.hashes); offset++ {
		index := (start + offset) % len(r.hashes)
		node := r.hashToNode[r.hashes[index]]
		if seen[node.ID] {
			continue
		}

		seen[node.ID] = true
		replicas = append(replicas, node)
	}

	return replicas
}

func (r *Ring) indexForKey(key string) int {
	keyHash := hashKey(key)
	index := sort.Search(len(r.hashes), func(i int) bool {
		return r.hashes[i] >= keyHash
	})
	if index == len(r.hashes) {
		return 0
	}

	return index
}

func hashKey(key string) uint32 {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(key))
	return hasher.Sum32()
}
