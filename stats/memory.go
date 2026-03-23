package stats

import (
	"sync"
)

type Memory struct {
	mut    sync.Mutex
	counts map[string]int
}

func NewMemory() *Memory {
	return &Memory{
		counts: make(map[string]int),
	}
}

func (s *Memory) Put(uri string) {
	// non-blocking fire-and-forget
	go func() {
		s.mut.Lock()
		defer s.mut.Unlock()
		s.counts[uri]++
	}()
}

func (s *Memory) Get() (uint, string) {
	s.mut.Lock()
	defer s.mut.Unlock()
	var maxPath string
	var maxCount int
	for path, count := range s.counts {
		if count > maxCount {
			maxPath = path
			maxCount = count
		}
	}
	return uint(maxCount), maxPath
}
