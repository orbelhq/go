// The API: go run ./cmd/api, or go build -o api ./cmd/api for a single binary.
package main

import "app/routes"

func main() {
	routes.API().Run()
}
