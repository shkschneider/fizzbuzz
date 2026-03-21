package core

type Request struct {
	Int1  uint   `param:"int1"`
	Int2  uint   `param:"int2"`
	Limit uint   `param:"limit"`
	Str1  string `param:"str1"`
	Str2  string `param:"str2"`
}
