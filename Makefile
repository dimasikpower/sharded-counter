


build:
	go build cmd/server/main.go

test:
	go test ./internal/counter/...

bench:
	./benchmark.sh