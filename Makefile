# Names for what `go` does, for who has a make. Nothing is here that a line of go does not do.

.PHONY: install check test

install: # the language's command, into Go's bin folder
	go install ./cmd/oro

check: # every check of the repository
	go run ./cmd/check

test: # the compiler's tests alone
	go test -timeout 40m ./core/ ./emit/ ./ir/... ./eval/ ./cmd/...
