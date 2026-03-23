package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/core"
	"fizzbuzz/back"
)

func Test_Stats_None(t *testing.T) {
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/stats").
		Expect(t).
		Status(http.StatusOK).
		End()
}

func Test_Stats_Some(t *testing.T) {
	core.Debug = true // for rate limit
	handler := NewServer(back.NewHandler()).(server).e
	for _ = range 5 {
		apitest.New().
			Handler(handler).
			Get("/3/5/5/fizz/buzz").
			Expect(t).
			End()
	}
	for _ = range 15 {
		apitest.New().
			Handler(handler).
			Get("/3/5/15/fizz/buzz").
			Expect(t).
			End()
	}
	for _ = range 5 {
		apitest.New().
			Handler(handler).
			Get("/3/5/5/fizz/buzz").
			Expect(t).
			End()
	}
	apitest.New().
		Handler(handler).
		Get("/stats").
		Expect(t).
		Status(http.StatusOK).
		Body("/3/5/15/fizz/buzz").
		End()
}
