package front

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (_ app) ping(c *echo.Context) error {
	return c.String(http.StatusOK, "pong")
}
