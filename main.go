package main

import (
	"os"

	"fizzbuzz/core"
	"fizzbuzz/front"
	"fizzbuzz/back"
)

func main() {
	handler := back.NewHandler()
	server := front.NewServer(handler)
	if err := server.Start() ; err != nil {
		os.Exit(1)
	}
	core.Logger.Info("Stopped")
}
