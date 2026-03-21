package frontend

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func newServer() *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.GET("/ping", func (ctx *echo.Context) error {
		return ctx.String(http.StatusOK, "pong")
	})
	e.HTTPErrorHandler = httpErrorHandler
	return e
}

func httpErrorHandler(ctx *echo.Context, err error) {
	if r, e := echo.UnwrapResponse(ctx.Response()); e == nil {
		if r.Committed {
			return // already sent to the client
		}
	}
	code := http.StatusInternalServerError
	message := "Internal Server Error"
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = fmt.Sprintf("%v\n", he.Message)
	} else {
		message = fmt.Sprintf("%v\n", err.Error())
	}
	ctx.String(code, message)
}
