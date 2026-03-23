package back

import (
	"fizzbuzz/core"
)

type Handler interface {
	Process(core.Request) (core.Response, error)
}

type handler struct {}

func NewHandler() Handler {
	return handler {}
}

func (h handler) Process(req core.Request) (core.Response, error) {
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
	return core.Response(fizzbuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)), nil
}
