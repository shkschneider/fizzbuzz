package back

import (
	"fizzbuzz/core"
)

type Handler interface {
	Validate(core.Request) error
	Process(core.Request) core.Response
}

type handler struct {}

func NewHandler() Handler {
	return handler {}
}

func (h handler) Validate(req core.Request) error {
	if req.Limit <= 1 {
		return core.ErrLimitLow
	}
	if req.Limit >= core.LimitMax {
		// TODO i would like to stream the response
		// to not be memory limited while computing it all in one go
		return core.ErrLimitHigh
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

func (h handler) Process(req core.Request) core.Response {
	return core.Response(fizzbuzz(req.Int1, req.Int2, req.Limit, req.Str1, req.Str2))
}
