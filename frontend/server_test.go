package frontend

import (
	"net/http"
	"testing"

	"github.com/steinfletcher/apitest"
)

func Test_Ping(t *testing.T) {
	apitest.New().
		Handler(NewServer()).
		Get("/ping").
		Expect(t).
		Status(http.StatusOK).
		End()
}
