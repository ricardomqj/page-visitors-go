package visitors

import "sync"

// Store keeps the distinct visitors of each page in memory.
type Store struct {
	mu    sync.RWMutex
	pages map[string]map[string]struct{} // page URL -> set of visitor IDs
}

// NewStore returns an empty in-memory store.
func NewStore() *Store {
	return &Store{
		pages: make(map[string]map[string]struct{}),
	}
}

// Record registers that a visitor has navigated to a page.
func (s *Store) Record(url, visitorID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pages[url] == nil {
		s.pages[url] = make(map[string]struct{})
	}

	s.pages[url][visitorID] = struct{}{}
}

// Count returns the number of distinct visitors to a page.
func (s *Store) Count(url string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.pages[url])
}
