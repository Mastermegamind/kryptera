# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 MegaMind Technologies LTD.

GO ?= go

.PHONY: all build vet test race cover fmt fmtcheck staticcheck vuln check tidy

all: check

build:
	$(GO) build ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

cover:
	$(GO) test -cover ./...

fmt:
	gofmt -w .

# Fail if any file is not gofmt-clean.
fmtcheck:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed on:"; echo "$$out"; exit 1; fi

staticcheck:
	$(GO) run honnef.co/go/tools/cmd/staticcheck@latest ./...

vuln:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

tidy:
	$(GO) mod tidy

# Full local gate; mirrors CI.
check: fmtcheck vet build race staticcheck vuln
