package core

import (
	"errors"
)

var (
	ErrInt2    = errors.New("int2 must differ from int1")
	ErrLimit   = errors.New("limit is too low")
	ErrStr1    = errors.New("str1 is empty")
	ErrStr2    = errors.New("str2 is empty")
	ErrTimeout = errors.New("timeout")
)
