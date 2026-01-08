.DEFAULT_GOAL := check

check: lint test

lint:
	go tool golangci-lint run

test:
	go test ./... -coverprofile=.coverage -timeout=10s

clean:
	rm -f .coverage
	go clean -testcache
