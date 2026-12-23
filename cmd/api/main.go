// The API: go run ./cmd/api, or go build -o api ./cmd/api for a single binary.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	orbel "github.com/orbelhq/go-framework/v2"

	"app/bootstrap"
)

func main() {
	if err := serve(); err != nil {
		log.Fatal(err)
	}
}

// serve runs the API of .env and the environment until an interrupt or a SIGTERM, then lets the requests in flight
// finish.
func serve() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := load()
	if err != nil {
		return err
	}

	return app.Run(ctx)
}

// load builds the API with the configuration of .env and the environment.
func load() (*orbel.App, error) {
	cfg, err := orbel.LoadConfig(".env")
	if err != nil {
		return nil, err
	}

	return orbel.New(cfg, bootstrap.API)
}
