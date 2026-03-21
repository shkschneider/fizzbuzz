package main

import (
	"fmt"
	"os"

	"fizzbuzz/frontend"
	"fizzbuzz/backend"
)

func main() {
	fizzbuzz := backend.NewFizzbuzz()
	server := frontend.NewServer(fizzbuzz)
	if err := server.Start(); err != nil {
		fmt.Println("Critical: could not start the server", err)
		os.Exit(1)
	}
	os.Exit(0)
}
