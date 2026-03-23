package front

import (
	"sync"

	"github.com/labstack/echo/v5"
)

type stats struct {
	mut    sync.Mutex
	counts map[string]int
}

func newStats() stats {
	return stats {
		counts: make(map[string]int),
	}
}

func (s stats) middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			err := next(ctx)
			s.put(ctx.Request().URL.Path)
			return err
		}
	}
}

func (s stats) put(uri string) {
	s.mut.Lock()
	defer s.mut.Unlock()
	s.counts[uri]++
}

func (s stats) get() string {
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
	return maxPath
}
