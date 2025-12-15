# DDD-Lite

A lightweight Domain-Driven Design (DDD) code generator for Go projects. Generate clean, well-structured domain modules following DDD principles with hexagonal architecture.

## Features

- **Clean Architecture**: Generates code following hexagonal/ports-and-adapters architecture
- **DDD Patterns**: Implements core DDD building blocks (entities, repositories, domain events, value objects)
- **Multiple Adapters**: HTTP handlers, PostgreSQL repositories, messaging, River job queues, and Temporal workflows
- **CQRS Support**: Command and event handlers with Watermill integration
- **Service Layer**: Application services with optional decorators for cross-cutting concerns
- **Validation**: Built-in domain validation patterns
- **Testing**: Optional test file generation
- Customizable: Flexible flags to generate only what you need

## What Gets Generated

### Core Domain Layer (`internal/{domain}/`)
- **Entity** (`{domain}.go`): Aggregate root with domain logic
- **Repository** (`repository.go`): Repository interface (port)
- **Events** (`events.go`): Domain events for event-driven architecture
- **Errors** (`errors.go`): Domain-specific error types
- **Validation** (`validation.go`): Domain validation rules

### Application Layer (`internal/{domain}/app/`)
- **Service** (`service.go`): Application service with business use cases
- **Tests** (`service_test.go`): Unit tests (optional, `-with-tests`)
- **Decorators** (`decorators.go`): Logging, metrics, caching, audit trails (optional, `-with-decorators`)
- **Wiring Example** (`wiring_example.go`): Dependency injection example (optional, `-with-decorators`)

### CQRS Layer (`internal/{domain}/cqrs/`) (optional, `-with-cqrs`)
- **Commands** (`commands.go`): Command structs (Create, Update, Delete, etc.)
- **Command Handlers** (`command_handlers.go`): Command processing logic
- **Events** (`events.go`): Domain event structs
- **Event Handlers** (`event_handlers.go`): Event processing and read models
- **Wiring** (`wiring.go`): Watermill CQRS setup and configuration

### Adapter Layer (`internal/{domain}/adapters/`)
- **HTTP Handler** (`{domain}_http.go`): REST API endpoints
- **PostgreSQL Repository** (`{domain}_postgres.go`): Database implementation
- **Messaging** (`{domain}_messaging.go`): Pub/sub event handlers (optional, `-with-messaging`)
- **River Jobs** (`{domain}_river.go`): Job queue with River (optional, `-with-river`)
- **Temporal Workflows** (`{domain}_temporal.go`): Workflow orchestration (optional, `-with-workflows`)

## Installation

```bash
# Clone the repository
git clone https://github.com/Ianmuhia/ddd-lite.git
cd ddd-lite

# Install dependencies
go mod download

# Build the generator
go build -o ddd-lite main.go

# Or install globally
go install

# Or run directly
go run main.go --domain=booking
```

## Usage

### Basic Usage

Generate a basic domain module:

```bash
# Using long flags
ddd-lite --domain=booking

# Using short flags
ddd-lite -d booking

# Specify output directory
ddd-lite -d booking -o ./services/booking/internal
```

This creates:
```
internal/booking/
├── booking.go           # Domain entity
├── repository.go        # Repository interface
├── errors.go           # Domain errors
├── events.go           # Domain events
├── validation.go       # Validation logic
├── app/
│   └── service.go      # Application service
└── adapters/
    ├── booking_http.go     # HTTP handlers
    └── booking_postgres.go # PostgreSQL repository
```

### Advanced Usage

Generate with specific optional components:

```bash
# With tests and CQRS
ddd-lite -d order -t -c

# With River and decorators
ddd-lite --domain=notification --with-river --with-decorators

# Generate everything
ddd-lite -d payment --all
```

### Command-Line Flags

| Flag | Alias | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--domain` | `-d` | string | *required* | Domain name (e.g., `booking`, `user`, `order`) |
| `--output` | `-o` | string | `./internal` | Output directory for generated code |
| `--with-tests` | `-t` | bool | `false` | Generate test files |
| `--with-messaging` | `-m` | bool | `false` | Generate messaging/pub-sub adapter |
| `--with-river` | `-r` | bool | `false` | Generate River job queue adapter |
| `--with-cqrs` | `-c` | bool | `false` | Generate CQRS components (Watermill) |
| `--with-workflows` | `-w` | bool | `false` | Generate Temporal workflow adapter |
| `--with-decorators` | | bool | `false` | Generate service decorators (logging, metrics, etc.) |
| `--all` | | bool | `false` | Generate all optional components |
| `--help` | `-h` | | | Show help information |
| `--version` | `-v` | | | Show version information |

## Examples

### E-commerce Order System

```bash
ddd-lite -d order -r -w
```

Generates an order domain with:
- Order entity with validation
- Order service for business logic
- HTTP endpoints for order management
- PostgreSQL repository for persistence
- River job queue for background processing
- Temporal workflows for order orchestration

### Background Job Processing

```bash
ddd-lite -d notification -r
```

Generates a notification domain with:
- Notification entity and validation
- Notification service
- HTTP handlers
- PostgreSQL repository
- River workers for async notification delivery

### CQRS-based Event-Driven System

```bash
ddd-lite -d payment -c
```

Generates a payment domain with CQRS pattern:
- Payment entity and validation
- Command handlers (CreatePayment, ProcessPayment, RefundPayment)
- Event handlers (PaymentCreated, PaymentProcessed, PaymentRefunded)
- Command and Event buses with Watermill
- Read model builders for query optimization
- Complete CQRS wiring and setup

### User Management Module

```bash
ddd-lite -d user -t --with-decorators
```

Generates a user domain with:
- User entity and validation
- User service with decorators (audit, permissions, metrics)
- HTTP handlers for user CRUD
- PostgreSQL repository
- Unit tests for service layer

### Booking System

```bash
ddd-lite -d booking -o ./services/booking-service/internal
```

Generates a booking domain in a custom directory with all core components.

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                   HTTP / API                        │
│              (adapters/*_http.go)                   │
└──────────────────────┬──────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────┐
│              Application Layer                      │
│                  (app/service.go)                   │
│  ┌────────────────────────────────────────────┐    │
│  │  Decorators (logging, metrics, cache)      │    │
│  └────────────────────────────────────────────┘    │
└──────────────────────┬──────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────┐
│               Domain Layer                          │
│  • Entity (aggregate root)                          │
│  • Repository Interface (port)                      │
│  • Domain Events                                    │
│  • Business Rules & Validation                      │
└──────────────────────┬──────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────┐
│            Infrastructure Layer                     │
│  • PostgreSQL Repository (adapters/*_postgres.go)   │
│  • Messaging/Events (adapters/*_messaging.go)       │
│  • Workflows (adapters/*_temporal.go)               │
└─────────────────────────────────────────────────────┘
```

## Customization

After generation, customize the generated code:

1. **Domain Entity**: Add domain-specific fields and business logic
2. **Repository**: Add custom query methods
3. **Service**: Implement your use cases
4. **HTTP Handlers**: Adjust API contracts and validation
5. **Events**: Define domain events for your bounded context

## Code Style

Generated code follows:
- Go best practices and idioms
- Clean Architecture principles
- SOLID principles
- Hexagonal architecture patterns
- Domain-Driven Design tactical patterns

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by Domain-Driven Design principles by Eric Evans
- Hexagonal Architecture by Alistair Cockburn
- Clean Architecture by Robert C. Martin

## Further Reading

- [Domain-Driven Design](https://www.domainlanguage.com/ddd/)
- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
