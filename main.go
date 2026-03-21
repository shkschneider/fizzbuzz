package main

import (
	"fmt"
	"os"

	"fizzbuzz/frontend"
	"fizzbuzz/backend"
)

func main() {
	handler := backend.NewHandler()
	server := frontend.NewServer(handler)
	if err := server.Start(); err != nil {
		fmt.Println("Critical: could not start the server", err)
		os.Exit(1)
	}
	os.Exit(0)
}
