package crawler

import "sync"

type Visited struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewVisited() *Visited {
	return &Visited{seen: make(map[string]struct{})}
}

// TryAdd returns true if url was new, false if already seen.
func (v *Visited) TryAdd(url string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	if _, ok := v.seen[url]; ok {
		return false
	}
	v.seen[url] = struct{}{}
	return true
}

type Job struct {
	URL   string
	Depth int
}

type Result struct {
	URL       string
	Status    int
	Title     string
	LinkCount int
	Depth     int
	Err       error
}
