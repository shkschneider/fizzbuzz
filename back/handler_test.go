package back

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"fizzbuzz/core"
)

func TestOK(t *testing.T) {
	h := NewHandler()
	r, err := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 15,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotNil(t, r)
	assert.Nil(t, err)
}

func TestLimitZero(t *testing.T) {
	h := NewHandler()
	_, err := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 0,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrLimit, err)
}

func TestLimitOne(t *testing.T) {
	h := NewHandler()
	_, err := h.Process(context.Background(), core.Request {
		Int1: 3,
		Int2: 5,
		Limit: 1,
		Str1: "fizz",
		Str2: "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrLimit, err)
}

func TestStr1Empty(t *testing.T) {
	h := NewHandler()
	_, err := h.Process(context.Background(), core.Request {
		Int1: 1,
		Int2: 10,
		Limit: 10,
		Str1: "",
		Str2: "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrStr1, err)
}

func TestStr2Empty(t *testing.T) {
	h := NewHandler()
	_, err := h.Process(context.Background(), core.Request {
		Int1: 1,
		Int2: 10,
		Limit: 10,
		Str1: "fizz",
		Str2: "",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrStr2, err)
}
