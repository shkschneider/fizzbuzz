package front

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"fizzbuzz/core"
	"fizzbuzz/stats"
)

func newStatsMiddleware(s stats.Store) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx *echo.Context) error {
			err := next(ctx)
			s.Put(ctx.Request().URL.Path)
			return err
		}
	}
}

func (a app) stats(c *echo.Context) error {
	n, uri := a.s.Get()
	return c.JSON(http.StatusOK, &core.ResponseStats {
		Count: n,
		Uri: uri,
	})
}
