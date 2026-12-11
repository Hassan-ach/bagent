BINARY := bagent
ALIAS := bgt
BIN_DIR := bin
COVERAGE := coverage.out
THRESHOLD := 80

.PHONY: build test cover lint e2e clean alias-check

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/$(BINARY)
	go build -o $(BIN_DIR)/$(ALIAS) ./cmd/$(ALIAS)

test:
	go test -race ./...

cover:
	go test -race -coverprofile=$(COVERAGE) ./...
	@go tool cover -func=$(COVERAGE) | tail -n 1
	@total=$$(go tool cover -func=$(COVERAGE) | tail -n 1 | awk '{gsub("%","",$$3); print $$3}'); \
	if awk "BEGIN {exit !(($$total)+0 < $(THRESHOLD))}"; then \
		echo "coverage $$total% is below $(THRESHOLD)%"; exit 1; \
	fi

lint:
	@test -z "$$(gofmt -l . | grep -v '^vendor/')" || (echo "gofmt needed:"; gofmt -l .; exit 1)
	go vet ./...
	@! grep -RIn --exclude=spect.md --exclude=Makefile --exclude-dir=.git --exclude-dir=bin '\buat\b' . || \
		(echo "retired CLI name found in sources"; exit 1)

alias-check: build
	@test "$$($(BIN_DIR)/$(BINARY) --version)" = "$$($(BIN_DIR)/$(ALIAS) --version)"
	@echo "bagent and bgt report the same version"

e2e: build
	go test ./tests/e2e/... -v
	bash tests/e2e/shell/run_all.sh

clean:
	rm -rf $(BIN_DIR) $(COVERAGE)
