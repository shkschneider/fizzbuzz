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
	for val := range a.h.Process(req) {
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
}
