package frontend

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/backend"
)

func Test_Ping(t *testing.T) {
	handler := NewServer(backend.NewFizzbuzz()).(ServerImpl).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusOK).
		End()
}

func Test_Fizz(t *testing.T) {
	handler := NewServer(backend.NewFizzbuzz()).(ServerImpl).e
	apitest.New().
		Handler(handler).
		Get("/1/3/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}


func Test_Buzz(t *testing.T) {
	handler := NewServer(backend.NewFizzbuzz()).(ServerImpl).e
	apitest.New().
		Handler(handler).
		Get("/1/5/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}


func Test_FizzBuzz(t *testing.T) {
	handler := NewServer(backend.NewFizzbuzz()).(ServerImpl).e
	apitest.New().
		Handler(handler).
		Get("/1/15/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		End()
}
