VERSION ?= 1.0.1
LDFLAGS = -s -w -X github.com/iliyaghobady403-ops/whobrokemyai/internal/version.Version=$(VERSION)

.PHONY: test build install smoke

test:
	go test ./...

build:
	go build -ldflags "$(LDFLAGS)" -o whobrokemyai ./cmd/whobrokemyai

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/whobrokemyai

smoke: build
	./whobrokemyai version
	./whobrokemyai diagnose --home testdata/fixture/home --project testdata/fixture/project --no-color
