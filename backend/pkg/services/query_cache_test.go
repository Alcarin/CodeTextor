package services

import "testing"

func TestQueryEmbeddingCacheLRU(t *testing.T) {
	c := newQueryEmbeddingCache(2)

	c.Put("m1", "q1", []float32{1, 0})
	c.Put("m1", "q2", []float32{0, 1})

	// Access q1 so q2 becomes the least recently used
	got, ok := c.Get("m1", "q1")
	if !ok || len(got) != 2 || got[0] != 1 {
		t.Fatalf("expected cache hit for q1, got %v (%v)", got, ok)
	}

	// Mutating returned slice must not corrupt cached entry
	got[0] = 99
	gotAgain, _ := c.Get("m1", "q1")
	if gotAgain[0] != 1 {
		t.Fatalf("expected cached slice to be isolated from caller mutation, got %v", gotAgain)
	}

	// Inserting q3 evicts q2 (LRU)
	c.Put("m1", "q3", []float32{0.5, 0.5})
	if _, ok := c.Get("m1", "q2"); ok {
		t.Fatal("expected q2 to be evicted")
	}
	if _, ok := c.Get("m1", "q1"); !ok {
		t.Fatal("expected q1 to remain cached")
	}
	// Model isolation
	if _, ok := c.Get("m2", "q1"); ok {
		t.Fatal("expected model isolation between m1 and m2")
	}
}
