package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/stats"
)

func Test_DebugPing(t *testing.T) {
	core.Debug = true // for ping
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusOK).
		Body("pong").
		End()
}

func Test_RateLimit(t *testing.T) {
	core.Debug = false // for rate limit
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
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

func Test_ReleasePing(t *testing.T) {
	core.Debug = false // ping not available
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusInternalServerError).
		End()
}

func Test_Fizz(t *testing.T) {
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/3/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body("1,2,fizz").
		End()
}

func Test_Buzz(t *testing.T) {
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/5/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body("1,2,fizz,4,buzz").
		End()
}

func Test_FizzBuzz(t *testing.T) {
	handler := NewServer(back.NewHandler(), stats.NewMemory()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/15/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body("1,2,fizz,4,buzz,fizz,7,8,fizz,buzz,11,fizz,13,14,fizzbuzz").
		End()
}
