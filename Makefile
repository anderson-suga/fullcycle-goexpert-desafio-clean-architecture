# Makefile for Database Migrations using golang-migrate
include cmd/ordersystem/.env
export

# Define where the migrate binary will be installed locally
MIGRATE_BIN=$(PWD)/bin/migrate

# Define where the wire binary will be installed locally
WIRE_BIN=$(PWD)/bin/wire

# Protobuf compiler and plugins
PROTOC_GEN_GO=$(PWD)/bin/protoc-gen-go
PROTOC_GEN_GO_GRPC=$(PWD)/bin/protoc-gen-go-grpc

# Define where the evans binary will be installed locally
EVANS_BIN=$(PWD)/bin/evans

# Database connection URL
DB_URL=mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)

.PHONY: migrate-install createmigration migrate-up migrate-down run wire grpc-install generate-grpc evans-install run-evans generate-graphql


# ==============================================================================
# Tools Setup
# ==============================================================================

# Download and install golang-migrate locally to ./bin
migrate-install:
	@mkdir -p bin
	@echo "Installing golang-migrate to ./bin..."
	GOBIN=$(PWD)/bin go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Download and install google/wire locally to ./bin
wire-install:
	@mkdir -p bin
	GOBIN=$(PWD)/bin go install github.com/google/wire/cmd/wire@latest

# Download and install gRPC protoc plugins locally to ./bin
grpc-install:
	@mkdir -p bin
	GOBIN=$(PWD)/bin go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(PWD)/bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Download and install evans locally to ./bin
evans-install:
	@mkdir -p bin
	GOBIN=$(PWD)/bin go install github.com/ktr0731/evans@latest

# ==============================================================================
# Migrations
# ==============================================================================

# Create a new migration file
createmigration:
	@if [ -z "$(name)" ]; then echo "Error: Please provide a name for the migration. Usage: make createmigration name=create_orders_table"; exit 1; fi
	$(MIGRATE_BIN) create -ext sql -dir ./migrations -seq $(name)

# Run migrations (UP)
migrate-up:
	$(MIGRATE_BIN) -path ./migrations -database "$(DB_URL)" up

# Revert migrations (DOWN)
migrate-down:
	$(MIGRATE_BIN) -path ./migrations -database "$(DB_URL)" down


# ==============================================================================
# Execution
# ==============================================================================

# Run the Order System application
run:
	@echo "Running Order System..."
	go run cmd/ordersystem/main.go cmd/ordersystem/wire_gen.go

# Generate the Wire dependency injection code
wire:
	@echo "Generating wire_gen.go..."
	cd cmd/ordersystem && $(WIRE_BIN)

# Generate gRPC code from proto files
generate-grpc:
	@echo "Generating gRPC code..."
	protoc --plugin=$(PROTOC_GEN_GO) \
	       --plugin=$(PROTOC_GEN_GO_GRPC) \
	       --go_out=internal/infra/grpc/pb --go_opt=paths=source_relative \
	       --go-grpc_out=internal/infra/grpc/pb --go-grpc_opt=paths=source_relative \
	       --proto_path=internal/infra/grpc/protofiles order.proto

# Generate GraphQL code using gqlgen
generate-graphql:
	@echo "Generating GraphQL code..."
	go run github.com/99designs/gqlgen generate

# Start evans REPL and preselect the proto package to avoid manual selection
run-evans:
	@echo "Starting evans REPL..."
	$(EVANS_BIN) -r repl --host localhost --port 50051 --package pb
