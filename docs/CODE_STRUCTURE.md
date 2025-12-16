# Code Structure

## Entry Points
| File | Purpose |
|------|---------|
| `cmd/main.go` | Main entry point (empty) |
| `cmd/initMq/main.go` | RabbitMQ topology initializer (stub) |

## Application Layer
| File | Purpose |
|------|---------|
| `internal/ride/app/ride.go` | Ride service business logic (empty struct) |
| `internal/ride/app/router/ride.go` | HTTP routing for `/rides` endpoint |
| `internal/config/config.go` | Application configuration (empty) |
| `internal/dependencies/deps.go` | Dependency injection (empty) |

## Infrastructure

### Server
| File | Purpose |
|------|---------|
| `internal/pkg/server/server.go` | HTTP server wrapper |
| `internal/pkg/server/ws_manager.go` | WebSocket connection manager |
| `internal/pkg/server/client.go` | WebSocket client with egress channel |

### Middleware
| File | Purpose |
|------|---------|
| `internal/pkg/middleware/middleware.go` | Middleware chain builder |
| `internal/pkg/middleware/auth.go` | Authentication middleware (empty) |

### Auth
| File | Purpose |
|------|---------|
| `internal/pkg/auth/auth.go` | Authentication service (empty) |

### Database (SQLC-generated)
| File | Purpose |
|------|---------|
| `internal/pkg/db/models.go` | Database models |
| `internal/pkg/db/querier.go` | Query interface |
| `internal/pkg/db/admin.sql.go` | System metrics queries |
| `internal/pkg/db/analytics.sql.go` | Driver performance queries |
| `internal/pkg/db/auth.sql.go` | User authentication queries |
| `internal/pkg/db/coordinates.sql.go` | Location operations |
| `internal/pkg/db/driver_sessions.sql.go` | Driver session tracking |
| `internal/pkg/db/drivers.sql.go` | Driver CRUD + location queries |
| `internal/pkg/db/enums.sql.go` | Enumeration operations |
| `internal/pkg/db/location_history.sql.go` | Location history tracking |
| `internal/pkg/db/matching.sql.go` | Driver-ride matching |
| `internal/pkg/db/passengers.sql.go` | Passenger operations |
| `internal/pkg/db/ride_events.sql.go` | Event sourcing |
| `internal/pkg/db/rides.sql.go` | Ride lifecycle operations |
| `internal/pkg/db/users.sql.go` | User management |

### Shared
| File | Purpose |
|------|---------|
| `internal/pkg/shared/event.go` | Event interface (Name, Payload) |
| `internal/pkg/shared/aggregate.go` | Domain aggregate root |
| `internal/pkg/shared/enums.go` | Shared enumerations (empty) |

## Utilities

### Database
| File | Purpose |
|------|---------|
| `pkg/postgres/postgres.go` | Connection pool manager |
| `pkg/postgres/config.go` | Database configuration |

### Message Queue
| File | Purpose |
|------|---------|
| `pkg/mq/mq.go` | RabbitMQ client wrapper |

### Logging
| File | Purpose |
|------|---------|
| `pkg/logger/logger.go` | Logger initialization |
| `pkg/logger/context.go` | Context-based logging |
| `pkg/logger/Wrapper.go` | Log middleware wrapper |
| `pkg/logger/pretty_handler.go` | Colorized dev formatter |

### Concurrency
| File | Purpose |
|------|---------|
| `pkg/conc/pool.go` | Worker pool with resizing |
| `pkg/conc/ticker.go` | Time-based operations |
| `pkg/group/error_group.go` | Goroutine coordination |

### Helpers
| File | Purpose |
|------|---------|
| `pkg/utils/env.go` | Environment variable getter |
| `pkg/utils/yaml.go` | YAML config loader |
| `pkg/uuid/uuid.go` | UUID generation & parsing |

## Tests
| File | Purpose |
|------|---------|
| `pkg/conc/pool_test.go` | Worker pool tests |
| `pkg/logger/logger_test.go` | Logger tests |
