package main

import (
	"os"

	"fizzbuzz/back"
	"fizzbuzz/core"
	"fizzbuzz/front"
	"fizzbuzz/stats"
)

func main() {
	handler := back.NewHandler()
	var store stats.Store
	if db, err := stats.NewSqlite("fizzbuzz.db") ; err != nil {
		core.Logger.Error(err.Error())
		store = stats.NewMemory()
	} else {
		store = db
	}
	server := front.NewServer(handler, store)
	if err := server.Start(); err != nil {
		os.Exit(1)
	}
	core.Logger.Info("Stopped")
}
