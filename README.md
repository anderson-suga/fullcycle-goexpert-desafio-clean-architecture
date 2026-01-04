# Clean Architecture (Go Expert Challenge)

This project is a practical implementation of **Clean Architecture** concepts using **Go (Golang)**. The goal is to demonstrate the decoupling between business rules (Domain), application use cases, and external tools (Infrastructure), allowing the same core logic to be accessed via **REST API**, **gRPC**, and **GraphQL**.

## 🚀 Technologies

- **Language:** Go 1.25+
- **Dependency Injection:** [Google Wire](https://github.com/google/wire)
- **Database:** MySQL
- **Migrations:** [Golang Migrate](https://github.com/golang-migrate/migrate)
- **Configuration:** [Viper](https://github.com/spf13/viper)
- **GraphQL:** [Gqlgen](https://github.com/99designs/gqlgen)
- **gRPC:** [Protobuf](https://grpc.io/)
- **Messaging:** RabbitMQ (Structure ready for use)

## 📂 Project Structure

The structure follows the _Clean Architecture_ pattern, ensuring that dependencies only point inwards.

```text
.
├── cmd/ordersystem/         # Entry point (Main and Wire)
├── configs/                 # Environment configuration (Viper)
├── internal/
│   ├── entity/              # Enterprise Business Rules (Pure Domain)
│   ├── usecase/             # Application Business Rules (Orchestration)
│   └── infra/               # Interface Adapters (External World)
│       ├── database/        # Repository Implementations (SQL)
│       ├── web/             # HTTP Handlers (REST)
│       ├── grpc/            # gRPC Service Implementation
│       └── graph/           # GraphQL Resolvers
├── pkg/                     # Shared code (Events, Utils)
├── migrations/              # SQL Migration files
└── Makefile                 # Task automation

```

## ⚙️ Initial Setup

### 1. Prerequisites

Ensure you have the following installed:

- **Go** (1.20+)
- **Make**
- **Docker**

### 2. Environment Variables

Edit the environment variables in `cmd/ordersystem/.env` to match your local setup (database credentials, service endpoints, and ports). You must update these values when running against a real MySQL instance, RabbitMQ, or if you want to use non-default ports. For quick local development using the repository defaults (or an embedded/dev database), you may not need to change anything.

### 3. Tools (Makefile)

This project uses a `Makefile` to manage local tool dependencies (avoiding global system pollution).

Install the required tools (Migrate, Wire, Protoc Plugins):

```bash
make migrate-install
make wire-install
make grpc-install
make evans-install
```

## 🛠️ Running the Project

### 1. Start development services (Docker Compose)

Before running migrations, ensure the required services (database, message broker, etc.) are running. The project provides a Docker Compose configuration for development. Start the services in detached mode:

```bash
docker compose up -d
```

After starting the services, verify they are healthy and running with:

```bash
docker compose ps
```

Make sure your `cmd/ordersystem/.env` values (database host/port, credentials, RabbitMQ URL, ports) match the services started by Docker Compose. Update `.env` if you are using non-default ports or external services.

### 2. Database (Migrations)

Create the `orders` table in the configured database:

```bash
make migrate-up
```

### 3. Generate Code (Optional)

If you modify the GraphQL Schema, Protofiles, or Dependency Injection, regenerate the files:

```bash
make generate-graphql  # Generate GraphQL code
make generate-grpc     # Generates gRPC code
make wire              # Generates dependency injection code
```

### 4. Run the Application

Start the Web, gRPC, and GraphQL servers simultaneously:

```bash
make run
```

The terminal should output:

> _Starting web server on port 8000_ > _Starting gRPC server on port 50051_ > _Starting GraphQL server on port 8080_

---

## 📡 API Usage

The system allows creating and listing orders through three different interfaces.

### 1. REST API (Port 8000)

**Create Order (POST):**

```bash
curl -X POST http://localhost:8000/order \
     -H "Content-Type: application/json" \
     -d '{"id":"a", "price": 100.0, "tax": 10.5}'
```

**List Orders (GET):**

```bash
curl -X GET http://localhost:8000/order
```

### 2. GraphQL (Port 8080)

Access the Playground in your browser: [http://localhost:8080/](https://www.google.com/search?q=http://localhost:8080/)

**Mutation (Create):**

```graphql
mutation CreateOrder {
  createOrder(input: { id: "b", Price: 90.3, Tax: 10.6 }) {
    id
    Price
    Tax
    FinalPrice
  }
}
```

**Query (List):**

```graphql
query listOrders {
  orders {
    id
    Price
    Tax
    FinalPrice
  }
}
```

### 3. gRPC (Port 50051)

Open a separate terminal and run the Evans client (installed via the Makefile) to start an interactive gRPC REPL connected to the running server:

```bash
make run-evans
```

Inside Evans REPL:

```bash
# Displaying service details in Evans
show service

# List orders
call ListOrders

# Create order
call CreateOrder
# (Fill in the requested fields)
```

## 🧪 Useful Commands (Makefile)

| Command                       | Description                                |
| ----------------------------- | ------------------------------------------ |
| `make run`                    | Runs the application (main + wire_gen).    |
| `make migrate-install`        | Installs the `migrate` tool locally.       |
| `make wire-install`           | Installs the `wire` tool locally.          |
| `make grpc-install`           | Installs protobuf/grpc tools locally.      |
| `make evans-install`          | Installs the Evans gRPC REPL client.       |
| `make migrate-up`             | Runs database migrations.                  |
| `make migrate-down`           | Reverts database migrations.               |
| `make createmigration name=x` | Creates a new SQL migration file.          |
| `make wire`                   | Regenerates the dependency injection file. |
| `make generate-graphql`       | Generates GraphQL code using `gqlgen`.     |
| `make generate-grpc`          | Compiles `.proto` files to Go.             |
| `make run-evans`              | Runs the Evans client connected to gRPC.   |

---

</br>

> This is a postgraduate degree challenge from [Full Cycle - Go Expert](https://goexpert.fullcycle.com.br/pos-goexpert/)
