# Simple Makefile for deploy-radar

PACKAGE := ./...
GO := go

.PHONY: all fmt vet test tidy build clean

all: fmt vet test

fmt:
	$(GO) fmt $(PACKAGE)

vet:
	$(GO) vet $(PACKAGE)

test:
	$(GO) test $(PACKAGE)

build:
	$(GO) build $(PACKAGE)

tidy:
	$(GO) mod tidy

clean:
	find . -type f -name '*.test' -delete
