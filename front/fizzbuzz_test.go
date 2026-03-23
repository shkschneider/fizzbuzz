package front

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"

	"fizzbuzz/core"
	"fizzbuzz/back"
	"fizzbuzz/stats"
)

func init() {
	core.Test()
}

func Test_Front_FizzBuzz_Empty(t *testing.T) {
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/3/5/0/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body(`[]`).
		End()
}


func Test_Front_FizzBuzz_Fizz(t *testing.T) {
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/3/5/3/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body(`["1","2","fizz"]`).
		End()
}

func Test_Front_FizzBuzz_Buzz(t *testing.T) {
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/3/5/5/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body(`["1","2","fizz","4","buzz"]`).
		End()
}

func Test_Front_FizzBuzz_FizzBuzz(t *testing.T) {
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/3/5/15/fizz/buzz").
		Expect(t).
		Status(http.StatusOK).
		Body(`["1","2","fizz","4","buzz","fizz","7","8","fizz","buzz","11","fizz","13","14","fizzbuzz"]`).
		End()
}
