package main

import (
	"fmt"
	"os"

	"fizzbuzz/frontend"
)

func main() {
	e := frontend.NewServer()
	if err := frontend.ServerStart(e); err != nil {
		fmt.Println("Critical: could not start the server :8080", "error", err)
		os.Exit(1)
	}
	os.Exit(0)
}
