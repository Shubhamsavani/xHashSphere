package cluster

import "testing"

func TestPrimaryForKeyIsDeterministic(t *testing.T) {
	ring := NewRing(testNodes())

	first, ok := ring.PrimaryForKey("user-123")
	if !ok {
		t.Fatal("expected primary node")
	}

	for i := 0; i < 20; i++ {
		next, ok := ring.PrimaryForKey("user-123")
		if !ok {
			t.Fatal("expected primary node")
		}
		if next != first {
			t.Fatalf("expected same primary %v, got %v", first, next)
		}
	}
}

func TestPrimaryForKeyReturnsKnownNode(t *testing.T) {
	nodes := testNodes()
	ring := NewRing(nodes)

	primary, ok := ring.PrimaryForKey("cart-456")
	if !ok {
		t.Fatal("expected primary node")
	}

	if !containsNode(nodes, primary.ID) {
		t.Fatalf("expected known node, got %q", primary.ID)
	}
}

func TestReplicasForKeyReturnsRequestedUniqueNodes(t *testing.T) {
	ring := NewRing(testNodes())

	replicas := ring.ReplicasForKey("order-789", 2)
	if len(replicas) != 2 {
		t.Fatalf("expected 2 replicas, got %d", len(replicas))
	}

	if replicas[0].ID == replicas[1].ID {
		t.Fatalf("expected unique physical nodes, got duplicate %q", replicas[0].ID)
	}
}

func TestReplicasForKeyStartsWithPrimary(t *testing.T) {
	ring := NewRing(testNodes())

	primary, ok := ring.PrimaryForKey("product-1")
	if !ok {
		t.Fatal("expected primary node")
	}

	replicas := ring.ReplicasForKey("product-1", 3)
	if len(replicas) == 0 {
		t.Fatal("expected replicas")
	}
	if replicas[0] != primary {
		t.Fatalf("expected first replica to be primary %v, got %v", primary, replicas[0])
	}
}

func TestReplicasForKeyCapsReplicationFactorToClusterSize(t *testing.T) {
	nodes := testNodes()
	ring := NewRing(nodes)

	replicas := ring.ReplicasForKey("session-1", 10)
	if len(replicas) != len(nodes) {
		t.Fatalf("expected %d replicas, got %d", len(nodes), len(replicas))
	}
}

func TestEmptyRing(t *testing.T) {
	ring := NewRing(nil)

	if _, ok := ring.PrimaryForKey("anything"); ok {
		t.Fatal("expected empty ring to have no primary")
	}

	replicas := ring.ReplicasForKey("anything", 2)
	if len(replicas) != 0 {
		t.Fatalf("expected no replicas, got %d", len(replicas))
	}
}

func testNodes() []Node {
	return []Node{
		{ID: "node1", URL: "http://localhost:8081"},
		{ID: "node2", URL: "http://localhost:8082"},
		{ID: "node3", URL: "http://localhost:8083"},
	}
}

func containsNode(nodes []Node, id string) bool {
	for _, node := range nodes {
		if node.ID == id {
			return true
		}
	}

	return false
}
