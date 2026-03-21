package back

import (
	"context"

	"fizzbuzz/core"
)

type Handler interface {
	Process(context.Context, core.Request) (core.Response, error)
}

type handler struct {}

func NewHandler() Handler {
	return handler {}
}

func (h handler) Process(ctx context.Context, req core.Request) (core.Response, error) {
	if req.Limit <= 1 {
		return "", core.ErrLimit
	}
	if req.Int2 == req.Int1 {
		return "", core.ErrInt2
	}
	if len(req.Str1) <= 0 {
		return "", core.ErrStr1
	}
	if len(req.Str2) <= 0 {
		return "", core.ErrStr2
	}
	ch := make(chan string, 1)
	go func() {
		ch <- fizzbuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)
	}()
	select {
		case r := <-ch:
			return core.Response(r), nil
		case <-ctx.Done():
			return "", core.ErrTimeout
	}
}
