package front

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"fizzbuzz/core"
)

func newServer() *echo.Echo {
	e := echo.New()
	e.Logger = core.Logger
	// e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	if core.Debug {
		e.Use(middleware.Recover())
		e.GET("/ping", func (c *echo.Context) error {
			return c.String(http.StatusOK, "pong")
		})
	} else {
		e.Use(middleware.CORS("http://localhost"))
		e.Use(middleware.BodyLimit(1*1024*1014)) // 1MB
		e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(10.0))) // /s
		e.Use(middleware.ContextTimeout(1 * time.Second))
	}
	e.HTTPErrorHandler = httpErrorHandler
	return e
}

func httpErrorHandler(c *echo.Context, err error) {
	if r, e := echo.UnwrapResponse(c.Response()); e == nil {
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
	c.String(code, message)
}
