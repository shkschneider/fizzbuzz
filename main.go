package main

import (
	"fizzbuzz/core"
	"fizzbuzz/front"
	"fizzbuzz/back"
)

func main() {
	handler := back.NewHandler()
	server := front.NewServer(handler)
	if err := server.Start() ; err != nil {
		core.Logger.Error(err.Error())
	} else {
		core.Logger.Info("Stopped")
	}
}
