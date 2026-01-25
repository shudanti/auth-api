include MakeBuild.mk

GOHOSTOS:=$(shell go env GOHOSTOS)
GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always)
PROTO_PATH=../protobuf-go

ifeq ($(GOHOSTOS), windows)
	#the `find.exe` is different from `find` in bash/shell.
	#to see https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/find.
	#changed to use git-bash.exe to run find cli or other cli friendly, caused of every developer has a Git.
	#Git_Bash= $(subst cmd\,bin\bash.exe,$(dir $(shell where git)))
	Git_Bash="$(subst \,/,$(subst cmd\git.exe,bin\bash.exe,$(shell where git)))"
	INTERNAL_PROTO_FILES=$(shell $(Git_Bash) -c "find internal -name *.proto")
	DOC_PROTO_FILES=$(shell $(Git_Bash) -c "find $(PROTO_PATH)/proto/health -name *.proto")
else
	INTERNAL_PROTO_FILES=$(shell find internal -name *.proto)
	DOC_PROTO_FILES=$(shell find $(PROTO_PATH)/proto/health -name *.proto)
endif

.PHONY: init
# init env
init:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
	go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
	go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	go install github.com/favadi/protoc-go-inject-tag@latest

.PHONY: config
# generate internal proto
config:
	protoc --proto_path=./internal \
	       --proto_path=$(PROTO_PATH)/third_party \
 	       --go_out=paths=source_relative:./internal \
	       $(INTERNAL_PROTO_FILES)

.PHONY: doc
# generate api proto
doc:
	protoc --proto_path=$(PROTO_PATH)/proto \
    	   --proto_path=$(PROTO_PATH)/third_party \
    	       --openapi_out=fq_schema_naming=true,default_response=false:./swagger \
    	       $(DOC_PROTO_FILES)

.PHONY: build
# build
build:
	mkdir -p bin/ && GOWORK=off go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/ ./...

.PHONY: test
# run unit tests
test:
	go test -v -race ./...

.PHONY: test-all
# run all tests including integration (requires Docker)
test-all:
	go test -v -race -tags=integration ./...

# check error codes against ARB file
check-errors:
	@go run gitlab.com/wenill/go-helper/tools/check_error_codes .

# auto-add new error codes to ARB file
errors:
	@go run gitlab.com/wenill/go-helper/tools/check_error_codes --arb i10n/auth_errors_en.arb --fix .

.PHONY: generate
# generate
generate:
	go mod tidy
	GOWORK=off go generate ./...

.PHONY: all
# generate all
all:
	(cd $(PROTO_PATH) && make all)
	make config
	make doc
	make generate

.PHONY: update
# generate all
update:
	go get gitlab.com/wenill/go-helper
	go get gitlab.com/wenill/protobuf-go
	go get github.com/google/wire/cmd/wire@latest

.PHONY: docker
# generate all
docker:
	docker compose up -d --build

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
