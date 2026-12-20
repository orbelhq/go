// The API: go run ./cmd/api, or go build -o api ./cmd/api for a single binary.
package main

import (
	"log"

	"app/routes"
)

func main() {
	app, err := routes.API()

	if err == nil {
		err = app.Run()
	}

	if err != nil {
		log.Fatal(err)
	}
}
