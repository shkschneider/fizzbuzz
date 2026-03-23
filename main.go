package main

import (
	"os"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/front"
	"fizzbuzz/stats"
)

func main() {
	if err := front.NewApp(back.NewHandler(), stats.NewStore()).Start(); err != nil {
		os.Exit(1)
	}
	core.Logger.Info("Stopped")
}
