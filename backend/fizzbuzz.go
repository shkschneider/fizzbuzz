package backend

import (
	"fmt"
	"net/http"
	"strings"

	"fizzbuzz/core"
)

type Fizzbuzz interface {
	Process(core.Request) core.Response
}

type FizzbuzzImpl struct {}

func NewFizzbuzz() Fizzbuzz {
	return FizzbuzzImpl {}
}

func (this FizzbuzzImpl) Process(req core.Request) core.Response {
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
	s := fizzbuzz(req.Int1, req.Int2, req.Str1, req.Str2)
	return core.Response {
		Code: http.StatusOK,
		Message: s,
	}
}

func fizzbuzz(int1 uint, int2 uint, str1 string, str2 string) string {
	var buf strings.Builder
	for i := int1 ; i <= int2 ; i++ {
		if i > int1 {
			buf.WriteString(",")
		}
		if i % 15 == 0 {
			buf.WriteString(str1 + str2)
		} else if i % 5 == 0 {
			buf.WriteString(str2)
		} else if i % 3 == 0 {
			buf.WriteString(str1)
		} else {
			buf.WriteString(fmt.Sprintf("%v", i))
		}
	}
	return buf.String()
}
