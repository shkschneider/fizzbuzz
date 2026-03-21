package back

import (
	"context"
	"net/http"

	"fizzbuzz/core"
)

type Handler interface {
	Process(context.Context, core.Request) core.Response
}

type handler struct {}

func NewHandler() Handler {
	return handler {}
}

func (h handler) Process(ctx context.Context, req core.Request) core.Response {
	if req.Int1 >= req.Int2 {
		return core.Response {
			Code: http.StatusBadRequest,
			Message: "int1 must be less than int2",
		}
	}
	if len(req.Str1) <= 0 {
		return core.Response {
			Code: http.StatusBadRequest,
			Message: "str1 must not be empty",
		}
	}
	if len(req.Str2) <= 0 {
		return core.Response {
			Code: http.StatusBadRequest,
			Message: "str2 must not be empty",
		}
	}
	ch := make(chan string, 1)
	go func() {
		ch <- fizzbuzz(req.Int1, req.Int2, req.Str1, req.Str2)
	}()
	select {
		case r := <-ch:
			return core.Response {
				Code: http.StatusOK,
				Message: r,
			}
		case <-ctx.Done():
			return core.Response {
				Code: http.StatusGatewayTimeout,
				Message: "TimeOut",
			}
	}
}
