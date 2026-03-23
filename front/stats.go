package front

import (
	"github.com/labstack/echo/v5"

	"fizzbuzz/stats"
)

type statsMiddleware struct {
	s stats.Store
}

func newStatsMiddleware(s stats.Store) statsMiddleware {
	return statsMiddleware{s: s}
}

func (m statsMiddleware) middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			err := next(ctx)
			m.s.Put(ctx.Request().URL.Path)
			return err
		}
	}
}
