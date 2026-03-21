package core

// TODO should use error or the result, maybe in list
// but here it's data-as-error :/ meh
type Response struct {
	Code    int
	Message string
}
