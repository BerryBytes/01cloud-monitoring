REPOSITORY    := gcr.io/zerone-devops-labs
NAME          := 01cloud-monitoring
BRANCH        := $(shell git rev-parse --abbrev-ref HEAD)
HASH          := $(shell git rev-parse --short HEAD)
SUFFIX        ?= -$(subst /,-,$(BRANCH))
VERSION       := 0.1
DIRNAME       := $(shell basename $(CURDIR))
PARENTDIRNAME := $(shell basename $(shell dirname $(CURDIR)))

.PHONY: help all test test-dev unit-test format fmtcheck vet lint lint-dev run-dev qa deps clean nuke build

# Display general help about this command
help:
	@echo ""
	@echo "The following commands are available:"
	@echo ""
	@echo "    make qa          : Run all the tests"
	@echo "    make test-dev    : Run the unit tests locally"
	@echo ""
	@echo "    make format      : Format the source code"
	@echo "    make fmtcheck    : Check if the source code has been formatted"
	@echo "    make vet         : Check for suspicious constructs"
	@echo "    make lint-dev    : Run golangci-lint locally"
	@echo "    make lint        : Run lint in Docker"
	@echo ""
	@echo "    make deps        : Download Go dependencies"
	@echo "    make clean       : Remove any build artifact"
	@echo "    make nuke        : Deletes any intermediate file"
	@echo ""

.PHONY: test
test:
	DOCKER_BUILDKIT=1 docker build . --ssh default --target test

.PHONY: lint
lint:
	DOCKER_BUILDKIT=1 docker build . --ssh default --target lint

.PHONY: test-dev
test-dev:
	go test -cover -v -coverprofile=cover.out ./...
	go tool cover -func=cover.out

.PHONY: lint-dev
lint-dev:
	golangci-lint run --timeout 10m ./...

.PHONY: run-dev
run-dev:
	go run main.go

.PHONY: unit-test
unit-test: test-dev

run-mockgen:
	mockgen -package mockdb -destination  ./internal/app/adapter/mock/environment_mock.go -source=internal/app/models/environment.go
# Alias for help target
all: help

# Format the source code
format:
	@find ./ -type f -name "*.go" -exec gofmt -w {} \;

# Check if the source code has been formatted
fmtcheck:
	@mkdir -p target
	@find ./ -type f -name "*.go" -exec gofmt -d {} \; | tee target/format.diff
	@test ! -s target/format.diff || { echo "ERROR: the source code has not been formatted - please use 'make format' or 'gofmt'"; exit 1; }

# Check for syntax errors
vet:
	GOPATH=$(GOPATH) go vet ./...



# Alias to run all quality-assurance checks
qa: fmtcheck test vet lint

# --- INSTALL ---

# Get the dependencies
deps:
	go mod download

# Remove any build artifact
clean:
	GOPATH=$(GOPATH) go clean ./...

# Deletes any intermediate file
nuke:
	rm -rf ./target
	GOPATH=$(GOPATH) go clean -i ./...

build:
	@echo ">> building $(REPOSITORY)/$(NAME):$(HASH)"
	@docker build -t "$(REPOSITORY)/$(NAME):$(HASH)" .
	#@docker tag "$(REPOSITORY)/$(NAME):$(VERSION)-$(DIRNAME)$(SUFFIX)" "$(REPOSITORY)/$(NAME):$(PARENTDIRNAME)-$(DIRNAME)$(SUFFIX)"
