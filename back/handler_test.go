package back

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fizzbuzz/core"
)

func Test_Validate_OK(t *testing.T) {
	h := NewHandler()
	err := h.Validate(core.Request{
		Int1:  3,
		Int2:  5,
		Limit: 15,
		Str1:  "fizz",
		Str2:  "buzz",
	})
	assert.Nil(t, err)
}

func Test_Validate_LimitZero(t *testing.T) {
	h := NewHandler()
	err := h.Validate(core.Request{
		Int1:  3,
		Int2:  5,
		Limit: 0,
		Str1:  "fizz",
		Str2:  "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrLimit, err)
}

func Test_Validate_LimitOne(t *testing.T) {
	h := NewHandler()
	err := h.Validate(core.Request{
		Int1:  3,
		Int2:  5,
		Limit: 1,
		Str1:  "fizz",
		Str2:  "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrLimit, err)
}

func Test_Validate_Str1Empty(t *testing.T) {
	h := NewHandler()
	err := h.Validate(core.Request{
		Int1:  1,
		Int2:  10,
		Limit: 10,
		Str1:  "",
		Str2:  "buzz",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrStr1, err)
}

func Test_Validate_Str2Empty(t *testing.T) {
	h := NewHandler()
	err := h.Validate(core.Request{
		Int1:  1,
		Int2:  10,
		Limit: 10,
		Str1:  "fizz",
		Str2:  "",
	})
	assert.NotNil(t, err)
	assert.Equal(t, core.ErrStr2, err)
}
