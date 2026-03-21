package back

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"fizzbuzz/core"
)

func TestOK(t *testing.T) {
	h := NewHandler()
	r := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 15,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.Equal(t, http.StatusOK, r.Code)
}

func TestLimitZero(t *testing.T) {
	h := NewHandler()
	r := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 0,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}

func TestLimitOne(t *testing.T) {
	h := NewHandler()
	r := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 1,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}

func TestStr1Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(context.Background(), core.Request {
		Int1: 1,
		Int2: 10,
		Limit: 10,
		Str1: "",
		Str2: "buzz",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}

func TestStr2Empty(t *testing.T) {
	h := NewHandler()
	r := h.Process(context.Background(), core.Request {
		Int1: 1,
		Int2: 10,
		Limit: 10,
		Str1: "fizz",
		Str2: "",
	})
	assert.NotEqual(t, http.StatusOK, r.Code)
}
