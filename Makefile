COVERAGE_FILE ?= coverage.out

.PHONY: build
build: build_bot build_scrapper

.PHONY: build_bot
build_bot:
	@echo "Выполняется go build для таргета bot"
	@mkdir -p .bin
	@go build -o ./bin/bot ./cmd/bot
	@echo "Успешно"

.PHONY: build_scrapper
build_scrapper:
	@echo "Выполняется go build для таргета scrapper"
	@mkdir -p .bin
	@go build -o ./bin/scrapper ./cmd/scrapper
	@echo "Успешно"

## test: run all tests
.PHONY: test
test:
	@go test -coverpkg='LinkTracker/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	@go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'

.PHONY: lint
lint: lint-golang

.PHONY: lint-golang
lint-golang:
	@golangci-lint run --fix ./...

.PHONY: clean
clean:
	@rm -rf ./bin