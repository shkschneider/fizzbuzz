package front

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/stats"
)

type App interface {
	Start() error
}

type app struct {
	e *echo.Echo
	h back.Handler
	s stats.Store
}

func NewApp(h back.Handler, s stats.Store) App {
	e := newEcho()
	a := app{ e, h, s }
	if core.Debug {
		e.GET("/ping", a.ping)
	}
	e.GET("/:int1/:int2/:limit/:str1/:str2", a.fizzbuzz)
	e.GET("/stats", a.stats)
	e.Use(newStatsMiddleware(s))
	return a
}

func (a app) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	addr := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	core.Logger.Info("Starting")
	if err := a.e.Start(addr); err != nil {
		return err
	}
	<-ctx.Done()

	core.Logger.Info("Stopping")
	return nil
}
