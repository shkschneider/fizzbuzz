package core

import (
	"errors"
)

var (
	ErrLimit   = errors.New("limit must be greater than 1")
	ErrInt2    = errors.New("int2 must differ from int1")
	ErrStr1    = errors.New("str1 must not be empty")
	ErrStr2    = errors.New("str2 must not be empty")
	ErrTimeout = errors.New("timeout")
)
