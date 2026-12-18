BINARY := go-exhaustive

# The line directive test must keep its directive on the switch's line, which
# gofmt would move.
GOFMT_FILES = $(shell find . -name '*.go' -not -path './exhaustive/testdata/src/line_directive/*')

.PHONY: check build test lint fmt golden golden-update clean

check: lint test golden

build:
	go build -o $(BINARY) .

test:
	go test ./...

lint:
	@unformatted="$$(gofmt -l $(GOFMT_FILES))"; \
	if [ -n "$$unformatted" ]; then \
		echo "These files need gofmt:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	go mod tidy -diff
	cd example && go mod tidy -diff
	go vet ./...
	go tool staticcheck ./...

fmt:
	gofmt -w $(GOFMT_FILES)

golden: build
	cd example && go vet -vettool="$(CURDIR)/$(BINARY)" ./... 2>&1 | diff -u expected.txt -

golden-update: build
	cd example && go vet -vettool="$(CURDIR)/$(BINARY)" ./... > expected.txt 2>&1 || true

clean:
	rm -f $(BINARY)
