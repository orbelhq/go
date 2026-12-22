# The verification of the project, the same on a laptop, in the git hooks and in CI: `make check` runs it all.

.PHONY: check verify vuln hooks

check: verify vuln

verify:
	go run ./cmd/orbel check

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

hooks:
	git config core.hooksPath .githooks
