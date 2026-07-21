package main

import (
	"log"

	"github.com/swastik2828/socialcanvas/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		log.Fatalf("Error executing CLI : %v", err)
	}
}
