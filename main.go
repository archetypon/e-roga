package main

import (
	"log"

	"github.com/archetypon/e-roga/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
