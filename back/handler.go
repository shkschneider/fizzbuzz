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
	if req.Limit <= 1 {
		return core.Response {
			Code: http.StatusBadRequest,
			Message: "limit must be greater strictly positive",
		}
	}
	if req.Int2 == req.Int1 {
		return core.Response {
			Code: http.StatusBadRequest,
			Message: "int2 must differ from int1",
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
		ch <- fizzbuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)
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
