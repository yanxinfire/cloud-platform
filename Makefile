# app version
VERSION = v$(shell cat version/version)

IMAGEREGISTRY ?= yanxinfire0306
IMAGETAG ?= latest

PKG = $(shell cat go.mod | grep "^module " | sed -e "s/module //g")
NAME = $(shell basename $(PKG))
COMMIT_SHA ?= $(shell git rev-parse --short HEAD)
APPVERSION_KEY := $(PKG)/version.AppVersion
GITVERSION_KEY := $(PKG)/version.GitRevision
LDFLAGS ?= "-X $(APPVERSION_KEY)=$(VERSION) -X $(GITVERSION_KEY)=$(COMMIT_SHA)"

GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)
GO = GO111MODULE=on CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go

GOBUILD=$(GO) build -a -ldflags $(LDFLAGS)

.PHONY: download
download:
	go mod tidy

.PHONY: run
run: download imports fmt openapi
	$(GO) run ./cmd

.PHONY: build
build: download
	$(GOBUILD) -o ./bin/cloud-platform-$(GOOS)-$(GOARCH) ./cmd
	#upx ./bin/cloud-platform-$(GOOS)-$(GOARCH)

.PHONY: openapi
openapi:
	go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g api/route.go --output api/docs

.PHONY: lint
lint:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.5.0
	golangci-lint run -v

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: imports
imports:
	go install golang.org/x/tools/cmd/goimports@latest
	goimports -w .

.PHONY: image
image:
	docker build -t $(IMAGEREGISTRY)/$(NAME):$(IMAGETAG) -f Dockerfile .
