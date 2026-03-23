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
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusOK).
		Body("pong").
		End()
}

func Test_ReleasePing(t *testing.T) {
	core.Debug = false
	handler := NewApp(back.NewHandler(), stats.NewMemory()).(app).e
	apitest.New().
		Handler(handler).
		Get("/ping").
		Expect(t).
		Status(http.StatusInternalServerError).
		End()
}
