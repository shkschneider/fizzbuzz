package core

import (
	"errors"
)

var (
	ErrLimitLow  = errors.New("limit is too low")
	ErrLimitHigh = errors.New("limit is too high")
	ErrInt2      = errors.New("int2 must differ from int1")
	ErrStr1      = errors.New("str1 is empty")
	ErrStr2      = errors.New("str2 is empty")
	ErrTimeout   = errors.New("timeout")
)
