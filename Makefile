SHELL := /bin/bash

MISE ?= mise
BUN ?= bun
GO_CACHE_DIR ?= /tmp/rolegen-go-cache
GO_MOD_CACHE_DIR ?= /tmp/rolegen-go-modcache
GOENV = env GOCACHE=$(GO_CACHE_DIR) GOMODCACHE=$(GO_MOD_CACHE_DIR)
GO = $(GOENV) $(MISE) exec -- go
GOFMT = $(GOENV) $(MISE) exec -- gofmt
GOFILES = cmd/rolegen-go/main.go internal/gorolegen/*.go
ARGS ?=

.DEFAULT_GOAL := help

.PHONY: help mise-install deps fmt fmt-ts fmt-go fmt-go-check format-check lint typecheck \
	test test-ts test-go vet-go verify verify-ts verify-go build build-ts build-ts-unsigned \
	build-go run-ts run-go tidy-go examples-ts examples-go

help: ## 사용 가능한 타깃 출력
	@awk 'BEGIN {FS = ":.*## "}; /^[a-zA-Z0-9_.-]+:.*## / {printf "%-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

mise-install: ## mise 도구 설치
	$(MISE) install

deps: ## Bun 의존성 설치
	$(BUN) install

fmt: fmt-ts fmt-go ## 전체 포맷 적용

fmt-ts: ## TypeScript/문서 포맷 적용
	$(BUN) run format

fmt-go: ## Go 포맷 적용
	$(GOFMT) -w $(GOFILES)

fmt-go-check: ## Go 포맷 확인
	test -z "$$($(GOFMT) -l $(GOFILES))"

format-check: ## TypeScript/문서 포맷 확인
	$(BUN) run format:check

lint: ## TypeScript lint
	$(BUN) run lint

typecheck: ## TypeScript typecheck
	$(BUN) run typecheck

test: verify ## 전체 검증 실행

test-ts: ## Bun 테스트 실행
	$(BUN) run test

test-go: ## Go 테스트 실행
	$(GO) test ./...

vet-go: ## Go vet 실행
	$(GO) vet ./...

verify: verify-ts verify-go ## TypeScript + Go 전체 검증

verify-ts: format-check lint typecheck test-ts ## TypeScript 검증

verify-go: fmt-go-check vet-go test-go ## Go 검증

build: build-ts build-go ## TypeScript standalone + Go binary 빌드

build-ts: ## TypeScript standalone binary 빌드
	$(BUN) run build

build-ts-unsigned: ## TypeScript unsigned standalone binary 빌드
	$(BUN) run build:unsigned

build-go: ## Go CLI binary 빌드
	mkdir -p dist
	$(GO) build -o dist/rolegen-go ./cmd/rolegen-go

run-ts: ## TypeScript CLI 실행. 예: make run-ts ARGS='render role --spec ...'
	$(BUN) run src/main.ts $(ARGS)

run-go: ## Go CLI 실행. 예: make run-go ARGS='render role --spec ...'
	$(GO) run ./cmd/rolegen-go $(ARGS)

tidy-go: ## Go 모듈 정리
	$(GO) mod tidy

examples-ts: ## TypeScript 예제 산출물 재생성
	$(BUN) run src/main.ts render role --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml --out examples/aws/generated/role.yaml
	$(BUN) run src/main.ts render terraform --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml --out examples/aws/generated/main.tf
	$(BUN) run src/main.ts migrate aws-legacy --input examples/aws/legacy-manifest.yaml --out examples/aws/generated/migrated-role-spec.yaml

examples-go: ## Go 예제 산출물 재생성
	$(GO) run ./cmd/rolegen-go render role --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml --out examples/aws/generated/role.yaml
	$(GO) run ./cmd/rolegen-go render terraform --spec examples/aws/role-spec.yaml --bundle examples/aws/permission-bundles/common-read.yaml --bundle examples/aws/permission-bundles/s3-readonly.yaml --out examples/aws/generated/main.tf
	$(GO) run ./cmd/rolegen-go migrate aws-legacy --input examples/aws/legacy-manifest.yaml --out examples/aws/generated/migrated-role-spec.yaml
