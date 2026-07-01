package cluster

import "testing"

func TestRouterPrimaryForKeyMatchesRing(t *testing.T) {
	ring := NewRing(testNodes())
	router := NewRouter("node1", ring, 2)

	fromRing, ok := ring.PrimaryForKey("name")
	if !ok {
		t.Fatal("expected ring primary")
	}

	fromRouter, ok := router.PrimaryForKey("name")
	if !ok {
		t.Fatal("expected router primary")
	}

	if fromRouter != fromRing {
		t.Fatalf("expected router primary %v to match ring primary %v", fromRouter, fromRing)
	}
}

func TestRouterIsPrimaryTrueForOwner(t *testing.T) {
	ring := NewRing(testNodes())
	key := "name"
	primary, ok := ring.PrimaryForKey(key)
	if !ok {
		t.Fatal("expected primary")
	}

	router := NewRouter(primary.ID, ring, 2)

	if !router.IsPrimary(key) {
		t.Fatalf("expected %s to be primary for %q", primary.ID, key)
	}
}

func TestRouterIsPrimaryFalseForNonOwner(t *testing.T) {
	ring := NewRing(testNodes())
	key := "name"
	primary, ok := ring.PrimaryForKey(key)
	if !ok {
		t.Fatal("expected primary")
	}

	selfID := firstDifferentNodeID(testNodes(), primary.ID)
	router := NewRouter(selfID, ring, 2)

	if router.IsPrimary(key) {
		t.Fatalf("expected %s not to be primary for %q", selfID, key)
	}
}

func TestRouterWriteTargets(t *testing.T) {
	ring := NewRing(testNodes())
	router := NewRouter("node1", ring, 2)

	targets := router.WriteTargets("cart")
	if len(targets) != 2 {
		t.Fatalf("expected 2 write targets, got %d", len(targets))
	}

	primary, ok := ring.PrimaryForKey("cart")
	if !ok {
		t.Fatal("expected primary")
	}
	if targets[0] != primary {
		t.Fatalf("expected first write target to be primary %v, got %v", primary, targets[0])
	}
	if targets[0].ID == targets[1].ID {
		t.Fatalf("expected unique write targets, got duplicate %q", targets[0].ID)
	}
}

func TestRouterReadTargetsUsePrimaryFirst(t *testing.T) {
	ring := NewRing(testNodes())
	router := NewRouter("node1", ring, 3)

	targets := router.ReadTargets("profile")
	if len(targets) != 3 {
		t.Fatalf("expected 3 read targets, got %d", len(targets))
	}

	primary, ok := ring.PrimaryForKey("profile")
	if !ok {
		t.Fatal("expected primary")
	}
	if targets[0] != primary {
		t.Fatalf("expected first read target to be primary %v, got %v", primary, targets[0])
	}
}

func TestRouterCapsTargetsToClusterSize(t *testing.T) {
	nodes := testNodes()
	ring := NewRing(nodes)
	router := NewRouter("node1", ring, 10)

	targets := router.WriteTargets("settings")
	if len(targets) != len(nodes) {
		t.Fatalf("expected %d targets, got %d", len(nodes), len(targets))
	}
}

func TestRouterHandlesNilRing(t *testing.T) {
	router := NewRouter("node1", nil, 2)

	if _, ok := router.PrimaryForKey("name"); ok {
		t.Fatal("expected nil ring to have no primary")
	}
	if router.IsPrimary("name") {
		t.Fatal("expected nil ring to not be primary")
	}
	if targets := router.WriteTargets("name"); len(targets) != 0 {
		t.Fatalf("expected no write targets, got %d", len(targets))
	}
	if targets := router.ReadTargets("name"); len(targets) != 0 {
		t.Fatalf("expected no read targets, got %d", len(targets))
	}
}

func firstDifferentNodeID(nodes []Node, id string) string {
	for _, node := range nodes {
		if node.ID != id {
			return node.ID
		}
	}

	return ""
}
