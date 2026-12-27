// The API: go run ./cmd/api, or go build -o api ./cmd/api for a single binary.
package main

import (
	"log"

	orbel "github.com/orbelhq/go-framework/v2"

	"app/bootstrap"
)

// main serves the API of .env and the environment until an interrupt or a SIGTERM.
func main() {
	if err := orbel.Serve(bootstrap.API); err != nil {
		log.Fatal(err)
	}
}
