package store

import (
	"fmt"
	"sync"
	"testing"
)

func TestMemoryStorePutAndGet(t *testing.T) {
	store := NewMemoryStore()

	store.Put("name", "shubham")

	value, ok := store.Get("name")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if value != "shubham" {
		t.Fatalf("expected value %q, got %q", "shubham", value)
	}
}

func TestMemoryStoreGetMissingKey(t *testing.T) {
	store := NewMemoryStore()

	value, ok := store.Get("missing")
	if ok {
		t.Fatalf("expected missing key, got value %q", value)
	}
}

func TestMemoryStoreOverwrite(t *testing.T) {
	store := NewMemoryStore()

	store.Put("name", "old")
	store.Put("name", "new")

	value, ok := store.Get("name")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if value != "new" {
		t.Fatalf("expected overwritten value %q, got %q", "new", value)
	}
}

func TestMemoryStoreConcurrentAccess(t *testing.T) {
	store := NewMemoryStore()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			key := fmt.Sprintf("key-%d", i)
			value := fmt.Sprintf("value-%d", i)
			store.Put(key, value)

			got, ok := store.Get(key)
			if !ok {
				t.Errorf("expected %s to exist", key)
				return
			}
			if got != value {
				t.Errorf("expected %q, got %q", value, got)
			}
		}(i)
	}

	wg.Wait()
}
