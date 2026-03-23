package core

import (
	"errors"
)

var (
	ErrInt1    = errors.New("int2 must be strictly positive")
	ErrInt2    = errors.New("int2 must be greater than int1")
	ErrLimit   = errors.New("limit must be positive")
	ErrStr1    = errors.New("str1 must not be empty")
	ErrStr2    = errors.New("str2 must not be empty")
	ErrTimeout = errors.New("timeout")
)
