package frontend

import (
	"github.com/labstack/echo/v5"

	"fizzbuzz/core"
	"fizzbuzz/backend"
)

type Server interface {
	Start() error
}

type server struct {
	e *echo.Echo
	h backend.Handler
}

func NewServer(h backend.Handler) Server {
	e := newServer()
	e.GET("/:int1/:int2/:str1/:str2", func (ctx *echo.Context) error {
		req := core.Request {}
		if err := ctx.Bind(&req); err != nil {
			return err
		}
		res := h.Process(req)
		return ctx.String(res.Code, res.Message)
	})
	return server {
		e: e,
		h: h,
	}
}

func (s server) Start() error {
	return s.e.Start(":8080")
}
