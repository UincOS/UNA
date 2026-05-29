# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (c) 2026 Altha36. All rights reserved.

APP     := una
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"
DEVDIR  := build
OUTDIR  := dist

.PHONY: una clean hotdev tidy

$(DEVDIR) $(OUTDIR):
	mkdir -p $@

una: $(OUTDIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(OUTDIR)/$(APP) .

hotdev: $(DEVDIR)
	go build $(LDFLAGS) -o $(DEVDIR)/$(APP)-HotDev .
	@echo "Use ./$(DEVDIR)/$(APP)-HotDev to run."

tidy:
	go mod tidy

clean:
	rm -rf $(OUTDIR) $(DEVDIR)