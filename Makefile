.PHONY: build test run-scan run-analyze

build:
	go build -o bin/ai-node-doctor ./cmd/ai-node-doctor

test:
	go test ./...

run-scan:
	go run ./cmd/ai-node-doctor scan

run-analyze:
	go run ./cmd/ai-node-doctor analyze --role gpu-worker --format markdown
