package front

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/stats"
)

type Server interface {
	Start() error
}

type server struct {
	e *echo.Echo
	h back.Handler
	s stats.Store
}

func NewServer(h back.Handler, s stats.Store) Server {
	e := newServer()
	if core.Debug {
		e.GET("/ping", func(c *echo.Context) error {
			return c.String(http.StatusOK, "pong")
		})
	}
	e.GET("/:int1/:int2/:limit/:str1/:str2", func(c *echo.Context) error {
		req := core.Request{}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, core.ResponseError{
				Code: http.StatusBadRequest,
				Message: err.Error(),
			})
		}
		if err := h.Validate(req); err != nil {
			if errors.Is(err, core.ErrTimeout) {
				return c.JSON(http.StatusGatewayTimeout, core.ResponseError{
					Code: http.StatusGatewayTimeout,
					Message: err.Error(),
				})
			} else {
				return c.JSON(http.StatusBadRequest, core.ResponseError{
					Code: http.StatusBadRequest,
					Message: err.Error(),
				})
			}
		}
		c.Response().WriteHeader(http.StatusOK)
		for val := range h.Process(req) {
			select {
			case <-c.Request().Context().Done():
				return nil
			default:
			}
			c.Response().Write([]byte(val))
			if err := http.NewResponseController(c.Response()).Flush(); err != nil {
				return c.JSON(http.StatusInternalServerError, core.ResponseError{
					Code: http.StatusInternalServerError,
					Message: err.Error(),
				})
			}
		}
		return nil
	})
	m := newStatsMiddleware(s)
	e.Use(m.middleware())
	e.GET("/stats", func(c *echo.Context) error {
		n, uri := s.Get()
		return c.JSON(http.StatusOK, &core.ResponseStats {
			Count: n,
			Uri: uri,
		})
	})
	return server{
		e: e,
		h: h,
		s: s,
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
