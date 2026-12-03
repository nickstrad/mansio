.DEFAULT_GOAL := help
.PHONY: help test e2e

help:
	@echo "make test  Run the Go and TypeScript tests"
	@echo "make e2e   Run the SDK against a local agentd"

test:
	cd server && go test ./...
	deno task test

e2e:
	deno task e2e
