package main

import (
	"log"

	"github.com/2015WUJI01/sandbox/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
