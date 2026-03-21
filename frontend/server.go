package frontend

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"fizzbuzz/backend"
)

// TODO struct to wrap

func NewServer() *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.GET("/ping", func (ctx *echo.Context) error {
		return ctx.String(http.StatusOK, "pong")
	})
	e.GET("/", func (ctx *echo.Context) error {
		s := backend.Fizzbuzz(1, 100, "fizz", "buzz")
		return ctx.String(http.StatusOK, s)
	})
	return e
}

func ServerStart(e *echo.Echo) error {
	return e.Start(":8080")
}
