package backend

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
	assert.Equal(t, r.Code, http.StatusOK)
}

func TestInt1BiggerThanInt2(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 0,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotEqual(t, r.Code, http.StatusOK)
}

func TestStr1Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 10,
		Str1: "",
		Str2: "buzz",
	})
	assert.NotEqual(t, r.Code, http.StatusOK)
}

func TestStr2Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(core.Request {
		Int1: 1,
		Int2: 10,
		Str1: "fizz",
		Str2: "",
	})
	assert.NotEqual(t, r.Code, http.StatusOK)
}
