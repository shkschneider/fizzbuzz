package front

import (
	"fmt"
	"os"

	"github.com/labstack/echo/v5"

	"fizzbuzz/core"
	"fizzbuzz/back"
)

type Server interface {
	Start() error
}

type server struct {
	e *echo.Echo
	h back.Handler
}

func NewServer(h back.Handler) Server {
	e := newServer()
	e.GET("/:int1/:int2/:str1/:str2", func (c *echo.Context) error {
		req := core.Request {}
		if err := c.Bind(&req); err != nil {
			return err
		}
		res := h.Process(req)
		return c.String(res.Code, res.Message)
	})
	return server {
		e: e,
		h: h,
	}
}

func (s server) Start() error {
	addr := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	return s.e.Start(addr)
}
