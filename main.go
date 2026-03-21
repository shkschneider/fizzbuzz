package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.GET("/ping", func (ctx *echo.Context) error {
		return ctx.String(http.StatusOK, "pong\n")
	})
	e.GET("/", func (ctx *echo.Context) error {
		s := fizzbuzz(1, 100, "fizz", "buzz")
		return ctx.String(http.StatusOK, s + "\n")
	})
	if err := e.Start(":8080"); err != nil {
		fmt.Println("Critical: could not start the server :8080", "error", err)
		os.Exit(1)
	}
	os.Exit(0)
}
