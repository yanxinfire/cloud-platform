# app version
VERSION = v$(shell cat version/version)

WORKSPACE ?= cloud-platform

IMAGEREGISTRY ?= ncliot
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

download:
	go mod tidy

up: download imports fmt openapi
	$(GO) run ./cmd/$(WORKSPACE)

build: download
	$(GOBUILD) -o ./bin/cloud-platform-$(GOOS)-$(GOARCH) ./cmd/cloud-platform
	#upx ./bin/cloud-platform-$(GOOS)-$(GOARCH)

openapi:
	go install github.com/swaggo/swag/cmd/swag
	swag init -g api/route.go --output api/docs

lint:
	golangci-lint run -v

fmt:
	go fmt ./...

imports:
	goimports -w .

cloud-platform-image:
	docker build -t $(IMAGEREGISTRY)/$(NAME):$(IMAGETAG) -f Dockerfile .
