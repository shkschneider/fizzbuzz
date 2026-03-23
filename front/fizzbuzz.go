package front

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"fizzbuzz/core"
)

func (a app) fizzbuzz(c *echo.Context) error {
	req := core.Request{}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, core.ResponseError{
			Code: http.StatusBadRequest,
			Message: err.Error(),
		})
	}
	if err := a.h.Validate(req); err != nil {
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
	c.Response().Write([]byte("["))
	i := 0
	for val := range a.h.Process(req) {
		select {
		case <-c.Request().Context().Done():
			c.Response().Write([]byte("]"))
			return nil
		default:
		}
		if i == 0 {
			i++ // no need to indefinitely increment
		} else {
			c.Response().Write([]byte(","))
		}
		c.Response().Write([]byte("\""))
		c.Response().Write([]byte(val))
		c.Response().Write([]byte("\""))
		// flush sends
		if err := http.NewResponseController(c.Response()).Flush(); err != nil {
			core.Logger.Error(err.Error())
			return err
		}
	}
	c.Response().Write([]byte("]"))
	return nil
}
