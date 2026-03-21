package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/core"
	"fizzbuzz/back"
)

func Test_DebugPing(t *testing.T) {
	core.Debug = true
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusOK).
		End()
}

func Test_ReleasePing(t *testing.T) {
	core.Debug = false
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusInternalServerError).
		End()
}

func Test_Fizz(t *testing.T) {
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/100/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}


func Test_Buzz(t *testing.T) {
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/100/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}


func Test_FizzBuzz(t *testing.T) {
	handler := NewServer(back.NewHandler()).(server).e
	apitest.New().
		Handler(handler).
		Get("/3/5/100/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}
