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

	core.Logger.Info("Starting...")
	if err := server.Start(); err != nil {
		core.Logger.Error(err.Error())
		os.Exit(1)
	}
	core.Logger.Info("Stopped")
}
