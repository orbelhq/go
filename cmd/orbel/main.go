// The orbel command of the project: go run ./cmd/orbel routes (list, check, serve...).
package main

import (
	"os"

	"github.com/orbelhq/go-framework/v2/console"

	"app/bootstrap"
)

func main() {
	os.Exit(console.Run(bootstrap.API, os.Args[1:]))
}
