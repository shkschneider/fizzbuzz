package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/stats"
)

func Test_Stats_None(t *testing.T) {
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/stats").
		Expect(t).
		Status(http.StatusOK).
		Body(`{"count":0,"uri":""}`).
		End()
}

func Test_Stats_Some(t *testing.T) {
	core.Debug = true // for rate limit
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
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
		Body(`{"count":15,"uri":"/3/5/15/fizz/buzz"}`).
		End()
}
