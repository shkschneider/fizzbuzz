package back

import (
	"fizzbuzz/core"
)

type Handler interface {
	Validate(core.Request) error
	Process(core.Request) <-chan core.Response
}

type handler struct {}

func NewHandler() Handler {
	return handler {}
}

func (h handler) Validate(req core.Request) error {
	if req.Limit <= 1 {
		return core.ErrLimit
	}
	if req.Int2 == req.Int1 {
		return core.ErrInt2
	}
	if len(req.Str1) <= 0 {
		return core.ErrStr1
	}
	if len(req.Str2) <= 0 {
		return core.ErrStr2
	}
	return nil
}

func (h handler) Process(req core.Request) <-chan string {
	return fizzbuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2)
}
