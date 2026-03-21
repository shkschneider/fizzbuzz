package back

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"fizzbuzz/core"
)

func TestOK(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 10,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.Equal(t, http.StatusOK, r.Code)
}

func TestInt1BiggerThanInt2(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 0,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}

func TestStr1Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 10,
		Str1: "",
		Str2: "buzz",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}

func TestStr2Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 10,
		Str1: "fizz",
		Str2: "",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}
