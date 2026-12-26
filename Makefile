.PHONY: test test-cgo run install live

test:
	go test ./...

# SQLite in C (mattn/go-sqlite3) instead of modernc.org/sqlite; needs cgo and a C compiler.
test-cgo:
	CGO_ENABLED=1 go test -tags cgo_sqlite ./...

run:
	go run ./cmd/depviz

install:
	go install ./cmd/depviz

live:
	go run ./cmd/depviz live
