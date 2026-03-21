package front

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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
		res := h.Process(c.Request().Context(), req)
		return c.String(res.Code, res.Message)
	})
	return server {
		e: e,
		h: h,
	}
}

func (s server) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	addr := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	core.Logger.Info("Starting")
	if err := s.e.Start(addr); err != nil {
		return err
	}
	<-ctx.Done()
	core.Logger.Info("Stopping")
	return nil
}
