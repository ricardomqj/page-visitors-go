package visitors

import (
	"strconv"
	"sync"
	"testing"
)

func TestCountDistinctVisitors(t *testing.T) {
	store := NewStore()
	store.Record("/home", "ana")
	store.Record("/home", "ana")
	store.Record("/home", "ricardo")
	store.Record("/about", "ana")

	tests := []struct {
		name string
		url  string
		want int
	}{
		{"repeat visits count once", "/home", 2},
		{"pages are counted separately", "/about", 1},
		{"unknown page has no visitors", "/unknown", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := store.Count(tt.url); got != tt.want {
				t.Errorf("Count(%q) = %d, want %d", tt.url, got, tt.want)
			}
		})
	}
}

func TestConcurrentAccess(t *testing.T) {
	const visitors = 100
	store := NewStore()

	var wg sync.WaitGroup
	for i := range visitors {
		id := strconv.Itoa(i)
		// Testing the scenario where each visitor is recorded twice while the page is being read.
		wg.Go(func() { store.Record("/home", id) })
		wg.Go(func() { store.Record("/home", id) })
		wg.Go(func() { store.Count("/home") })
	}
	wg.Wait()

	if got := store.Count("/home"); got != visitors {
		t.Errorf("Count = %d, want %d", got, visitors)
	}
}
