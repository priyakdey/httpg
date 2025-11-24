package main

import (
	"httpg/internal/server"
	"os"
)

func main() {
	s := server.DefaultServer()

	err := s.ListenAndServe()
	if err != nil {
		os.Exit(1)
	}
	
}
