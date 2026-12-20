// The orbel command of the project: go run ./cmd/orbel routes (list, check, serve...).
package main

import (
	"os"

	"github.com/orbelhq/go-framework/console"

	"app/routes"
)

func main() {
	os.Exit(console.Run(routes.API(), os.Args[1:]))
}
