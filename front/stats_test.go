package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/stats"
)

func init() {
	core.Test()
}

func Test_Front_RateLimit(t *testing.T) {
	core.Debug = false // for rate limit
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	for _ = range int(core.RateLimit()) {
		apitest.New().
			Handler(handler).
			Get("/stats").
			Expect(t).
			Status(http.StatusOK).
			End()
	}
	apitest.New().
		Handler(handler).
		Get("/stats").
		Expect(t).
		Status(http.StatusTooManyRequests).
		End()
}

func Test_Front_Stats_None(t *testing.T) {
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/stats").
		Expect(t).
		Status(http.StatusOK).
		Body(`{"count":0,"uri":""}`).
		End()
}

func Test_Front_Stats_Some(t *testing.T) {
	core.Debug = true // for unlimited rate
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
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
