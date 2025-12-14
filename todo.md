# Ride-Hail System Implementation TODO

## Project Status: Early Stage (Database Schema & Basic Infrastructure Only)

---

## Phase 1: Core Infrastructure & Configuration (Partially Complete)

### 1.1 Database Layer
- [x] Database migrations created (001_ride.up.sql, 002_driver_location.up.sql)
- [x] SQLC queries defined for all tables
- [x] Generated database models and query functions
- [x] Database connection setup (`pkg/postgres/`)

### 1.2 Basic Infrastructure
- [x] Logger implementation with structured JSON logging (`pkg/logger/`)
- [x] RabbitMQ client wrapper (`pkg/mq/mq.go`)
- [x] Configuration utilities (`pkg/utils/`)
- [x] WebSocket basic structures (`internal/pkg/server/`)

### 1.3 Missing Core Infrastructure
- [x] Configuration file loader (YAML support for config.yaml)
- [x] Service startup/shutdown orchestration
- [x] Environment variable parsing for all services
- [x] Graceful shutdown handlers for all services
- [x] Health check endpoints for all services

---

## Phase 2: RabbitMQ Message Queue Infrastructure (NOT STARTED)

### 2.1 Message Queue Initialization
- [ ] Create `cmd/initMq/main.go` to setup RabbitMQ topology
- [ ] Declare exchanges:
  - [ ] `ride_topic` (Topic Exchange)
  - [ ] `driver_topic` (Topic Exchange)
  - [ ] `location_fanout` (Fanout Exchange)
- [ ] Declare queues with bindings:
  - [ ] `ride_requests` → `ride_topic` (ride.request.*)
  - [ ] `ride_status` → `ride_topic` (ride.status.*)
  - [ ] `driver_matching` → `ride_topic` (ride.request.*)
  - [ ] `driver_responses` → `driver_topic` (driver.response.*)
  - [ ] `driver_status` → `driver_topic` (driver.status.*)
  - [ ] `location_updates_ride` → `location_fanout`

### 2.2 Message Queue Client Enhancements
- [ ] Add reconnection logic to RabbitMQ client
- [ ] Implement exponential backoff for connection failures
- [ ] Add message acknowledgment handling
- [ ] Implement dead letter exchange for failed messages
- [ ] Add correlation ID tracking for request tracing

### 2.3 Message Publishers
- [ ] Create publisher interface/abstraction
- [ ] Implement ride event publisher
- [ ] Implement driver event publisher
- [ ] Implement location update publisher
- [ ] Add message serialization (JSON)

### 2.4 Message Consumers
- [ ] Create consumer interface/abstraction
- [ ] Implement consumer with prefetch and QoS settings
- [ ] Add concurrent message processing
- [ ] Implement error handling and retry logic

---

## Phase 3: Ride Service Implementation (NOT STARTED)

### 3.1 Service Structure
- [ ] Complete `internal/ride/app/ride.go` service layer
- [ ] Create ride handler functions
- [ ] Implement routing in `internal/ride/app/router/ride.go`
- [ ] Add HTTP middleware stack (logging, auth, CORS)

### 3.2 REST API Endpoints
- [ ] POST `/rides` - Create new ride request
  - [ ] Input validation (coordinates, addresses)
  - [ ] Coordinate range validation (-90 to 90 lat, -180 to 180 lng)
  - [ ] Fare calculation logic (dynamic pricing by vehicle type)
  - [ ] Create ride in database with REQUESTED status
  - [ ] Publish ride request to `ride_topic`
  - [ ] Start 2-minute timeout timer
  - [ ] Return ride details (id, number, status, estimated fare)

- [ ] POST `/rides/{ride_id}/cancel` - Cancel ride
  - [ ] Validate ride exists and belongs to passenger
  - [ ] Update ride status to CANCELLED
  - [ ] Publish cancellation event
  - [ ] Handle refund logic
  - [ ] Return cancellation confirmation

### 3.3 Fare Calculation Engine
- [ ] Implement base fare + distance + duration formula
- [ ] Add rate tables for vehicle types:
  - [ ] ECONOMY: 500₸ base, 100₸/km, 50₸/min
  - [ ] PREMIUM: 800₸ base, 120₸/km, 60₸/min
  - [ ] XL: 1000₸ base, 150₸/km, 75₸/min
- [ ] Calculate estimated duration and distance
- [ ] Support for dynamic surge pricing (optional)

### 3.4 WebSocket Connection for Passengers
- [ ] Implement `/ws/passengers/{passenger_id}` endpoint
- [ ] Add connection authentication (JWT validation within 5 seconds)
- [ ] Implement keep-alive (ping/pong every 30s)
- [ ] Connection manager for passenger clients
- [ ] Send ride status updates to passengers:
  - [ ] `ride_status_update` (MATCHED, EN_ROUTE, ARRIVED, IN_PROGRESS, COMPLETED, CANCELLED)
  - [ ] `driver_location_update` with ETA
- [ ] Handle connection cleanup on disconnect

### 3.5 Message Queue Integration (Ride Service)
- [ ] Consumer for `driver_responses` queue
  - [ ] Process driver acceptance/rejection
  - [ ] Update ride status to MATCHED
  - [ ] Send match notification to passenger via WebSocket
  - [ ] Handle timeout if no driver accepts

- [ ] Consumer for `location_fanout` exchange
  - [ ] Process driver location updates
  - [ ] Calculate ETA to pickup/destination
  - [ ] Forward location to passenger via WebSocket

- [ ] Publisher for ride events
  - [ ] Publish to `ride_topic` with routing keys:
    - [ ] `ride.request.{ride_type}` for matching requests
    - [ ] `ride.status.{status}` for status updates

### 3.6 Ride Lifecycle Management
- [ ] Implement state machine for ride statuses:
  - [ ] REQUESTED → MATCHED → EN_ROUTE → ARRIVED → IN_PROGRESS → COMPLETED
  - [ ] Handle CANCELLED at any stage
- [ ] Update timestamps for each status transition
- [ ] Create ride events for audit trail
- [ ] Transaction handling for database operations

### 3.7 Authentication & Authorization
- [ ] JWT token validation middleware
- [ ] Passenger role verification
- [ ] Resource-level authorization (passenger can only access their rides)

---

## Phase 4: Driver & Location Service Implementation (NOT STARTED)

### 4.1 Service Structure
- [ ] Create `internal/driver/app/driver_service.go`
- [ ] Create handler functions
- [ ] Implement routing
- [ ] Add HTTP middleware stack

### 4.2 REST API Endpoints
- [ ] POST `/drivers/{driver_id}/online` - Driver goes online
  - [ ] Validate driver credentials
  - [ ] Create driver session
  - [ ] Update driver status to AVAILABLE
  - [ ] Store initial location
  - [ ] Return session details

- [ ] POST `/drivers/{driver_id}/offline` - Driver goes offline
  - [ ] End driver session
  - [ ] Update driver status to OFFLINE
  - [ ] Calculate session summary (duration, earnings)
  - [ ] Return session summary

- [ ] POST `/drivers/{driver_id}/location` - Update driver location
  - [ ] Validate location data
  - [ ] Rate limit (max 1 update per 3 seconds)
  - [ ] Update coordinates table (set previous to is_current=false)
  - [ ] Archive to location_history
  - [ ] Broadcast location via `location_fanout` exchange
  - [ ] Calculate ETA if driver has active ride

- [ ] POST `/drivers/{driver_id}/start` - Start ride
  - [ ] Validate ride assignment
  - [ ] Update ride status to IN_PROGRESS
  - [ ] Update driver status to BUSY
  - [ ] Record start timestamp
  - [ ] Publish status update event

- [ ] POST `/drivers/{driver_id}/complete` - Complete ride
  - [ ] Validate ride completion
  - [ ] Calculate final fare
  - [ ] Update ride status to COMPLETED
  - [ ] Update driver status to AVAILABLE
  - [ ] Increment driver stats (total_rides, earnings)
  - [ ] Publish completion event

### 4.3 Driver Matching Algorithm
- [ ] Consume ride requests from `driver_matching` queue
- [ ] Implement PostGIS-based location query:
  - [ ] Find available drivers within 5km radius
  - [ ] Filter by vehicle type
  - [ ] Order by distance and rating
  - [ ] Limit to top 10 drivers
- [ ] Send ride offers to selected drivers via WebSocket
- [ ] Implement 30-second timeout per driver offer
- [ ] Handle sequential offers (if first driver rejects, offer to next)
- [ ] Publish driver match response when accepted

### 4.4 WebSocket Connection for Drivers
- [ ] Implement `/ws/drivers/{driver_id}` endpoint
- [ ] Add connection authentication (JWT validation within 5 seconds)
- [ ] Implement keep-alive (ping/pong every 30s)
- [ ] Connection manager for driver clients
- [ ] Send ride offers to drivers:
  - [ ] `ride_offer` with offer_id, ride details, timeout
- [ ] Receive ride responses from drivers:
  - [ ] `ride_response` (accepted/rejected)
- [ ] Send ride details after acceptance:
  - [ ] `ride_details` with passenger info, pickup location
- [ ] Handle driver location updates from WebSocket

### 4.5 Location Tracking System
- [ ] Real-time location update processing
- [ ] Update coordinates table with transaction:
  - [ ] Set previous location to is_current=false
  - [ ] Insert new current location
- [ ] Archive previous coordinates to location_history
- [ ] ETA calculation based on distance and speed
- [ ] Broadcast location updates via `location_fanout` exchange
- [ ] Rate limiting mechanism (1 update per 3 seconds)

### 4.6 Message Queue Integration (Driver Service)
- [ ] Consumer for `ride_requests` queue
  - [ ] Process ride matching requests
  - [ ] Run matching algorithm
  - [ ] Send ride offers to drivers

- [ ] Consumer for `ride_status` queue
  - [ ] Process ride status updates
  - [ ] Update driver status accordingly
  - [ ] Notify drivers of status changes

- [ ] Publisher for driver events
  - [ ] Publish to `driver_topic`:
    - [ ] `driver.response.{ride_id}` for match responses
    - [ ] `driver.status.{driver_id}` for status changes
  - [ ] Publish to `location_fanout` for location updates

### 4.7 Driver Session Management
- [ ] Create session on driver going online
- [ ] Track session duration
- [ ] Track rides completed in session
- [ ] Track earnings in session
- [ ] End session on driver going offline
- [ ] Provide session summary

### 4.8 Authentication & Authorization
- [ ] JWT token validation middleware
- [ ] Driver role verification
- [ ] Resource-level authorization (driver can only update their own data)

---

## Phase 5: Admin Service Implementation (NOT STARTED)

### 5.1 Service Structure
- [ ] Create `internal/admin/app/admin_service.go`
- [ ] Create handler functions
- [ ] Implement routing
- [ ] Add HTTP middleware stack

### 5.2 REST API Endpoints
- [ ] GET `/admin/overview` - System metrics overview
  - [ ] Query ride statistics (active, completed, cancelled)
  - [ ] Query driver statistics (available, busy, offline)
  - [ ] Calculate averages (wait time, ride duration)
  - [ ] Calculate revenue metrics
  - [ ] Driver distribution by vehicle type
  - [ ] Identify hotspots (optional: requires geospatial analysis)
  - [ ] Return comprehensive metrics JSON

- [ ] GET `/admin/rides/active` - List active rides
  - [ ] Pagination support (page, page_size)
  - [ ] Query active rides (MATCHED, EN_ROUTE, ARRIVED, IN_PROGRESS)
  - [ ] Join with passenger, driver, coordinates data
  - [ ] Calculate progress metrics (distance completed/remaining)
  - [ ] Return paginated ride list

### 5.3 Analytics Queries
- [ ] Leverage existing analytics queries:
  - [ ] GetRideStats
  - [ ] GetSystemStats
  - [ ] GetRideWithDetails
  - [ ] GetDriverPerformance
  - [ ] GetDriverUtilizationRate
  - [ ] GetPassengerRidingPatterns
- [ ] Add caching layer for expensive queries
- [ ] Implement real-time metrics aggregation

### 5.4 Authentication & Authorization
- [ ] JWT token validation middleware
- [ ] Admin role verification
- [ ] Audit logging for admin actions

---

## Phase 6: Authentication & Security (NOT STARTED)

### 6.1 JWT Token Implementation
- [ ] Implement JWT token generation
- [ ] Implement JWT token validation
- [ ] Token refresh mechanism
- [ ] Token expiration handling
- [ ] Separate tokens for passengers/drivers/admin

### 6.2 User Authentication
- [ ] User registration endpoint
- [ ] User login endpoint
- [ ] Password hashing (bcrypt)
- [ ] Email validation
- [ ] Driver verification process

### 6.3 Authorization Middleware
- [ ] Role-based access control (RBAC)
- [ ] Resource-level permissions
- [ ] Request context with user info
- [ ] Authorization error handling

### 6.4 Security Measures
- [ ] Input validation for all endpoints
- [ ] SQL injection prevention (using parameterized queries)
- [ ] XSS prevention
- [ ] Rate limiting per endpoint
- [ ] CORS configuration
- [ ] TLS/HTTPS support
- [ ] Sanitize logs (remove passwords, tokens, phone numbers)
- [ ] WebSocket authentication timeout (5 seconds)

---

## Phase 7: Testing & Quality Assurance (NOT STARTED)

### 7.1 Unit Tests
- [ ] Database layer tests (CRUD operations)
- [ ] Service layer tests (business logic)
- [ ] Fare calculation tests
- [ ] Matching algorithm tests
- [ ] Message queue publisher/consumer tests
- [ ] WebSocket connection tests

### 7.2 Integration Tests
- [ ] End-to-end ride flow tests
- [ ] Driver matching tests
- [ ] Location tracking tests
- [ ] Message queue integration tests
- [ ] Database transaction tests

### 7.3 Load Testing
- [ ] Concurrent ride requests
- [ ] Multiple driver location updates
- [ ] WebSocket connection scalability
- [ ] RabbitMQ throughput testing
- [ ] Database query performance

### 7.4 Code Quality
- [ ] Run gofumpt on all code
- [ ] Fix all linting errors
- [ ] Add code documentation
- [ ] Error handling review
- [ ] Panic prevention (nil checks)

---

## Phase 8: Deployment & Operations (NOT STARTED)

### 8.1 Build & Compilation
- [ ] Ensure `go build -o ride-hail-system .` compiles successfully
- [ ] Create separate binaries for each service (optional)
- [ ] Add version information to binaries
- [ ] Optimize build flags

### 8.2 Docker Configuration
- [ ] Dockerfile for services
- [ ] Docker Compose for local development
- [ ] PostgreSQL container configuration
- [ ] RabbitMQ container configuration
- [ ] Network configuration between containers

### 8.3 Environment Configuration
- [ ] Create config.yaml template
- [ ] Environment variables documentation
- [ ] Default configuration values
- [ ] Configuration validation on startup

### 8.4 Monitoring & Observability
- [ ] Structured logging in all services
- [ ] Log aggregation setup
- [ ] Metrics collection (Prometheus format)
- [ ] Request tracing with correlation IDs
- [ ] Error tracking and alerting

### 8.5 Database Operations
- [ ] Migration runner script
- [ ] Database backup strategy
- [ ] Connection pooling configuration
- [ ] Database indexes optimization
- [ ] Query performance monitoring

---

## Critical Implementation Notes

### Dependencies (Already Satisfied)
- Go 1.25.5
- PostgreSQL driver: `pgx/v5`
- RabbitMQ client: `rabbitmq/amqp091-go`
- WebSocket: `gorilla/websocket`
- JWT: `golang-jwt/jwt/v5`

### Key Architecture Decisions

1. **Service Communication:**
   - REST APIs for synchronous operations
   - RabbitMQ for asynchronous events
   - WebSocket for real-time bidirectional communication

2. **Database:**
   - Shared database across services (SOA pattern)
   - Transactional consistency for critical operations
   - Event sourcing for audit trail (ride_events table)

3. **Real-time Features:**
   - Location updates via fanout exchange
   - WebSocket for passenger/driver notifications
   - 30-second driver offer timeout
   - 3-second location update rate limit

4. **Scalability Considerations:**
   - Stateless services (horizontally scalable)
   - RabbitMQ for load distribution
   - Connection pooling for database
   - WebSocket connection manager

### Common Pitfalls to Avoid

1. **RabbitMQ:**
   - Must handle connection failures and reconnections
   - Acknowledge messages properly to prevent loss
   - Use correlation IDs for request tracing
   - Set appropriate prefetch count for consumers

2. **WebSocket:**
   - Implement proper authentication before accepting messages
   - Handle connection cleanup to prevent memory leaks
   - Implement keep-alive mechanism
   - Handle concurrent write access to connections

3. **Database:**
   - Use transactions for multi-step operations
   - Handle concurrent updates (optimistic locking if needed)
   - Proper index usage for location queries
   - Connection pool management

4. **Concurrency:**
   - Goroutine leak prevention
   - Proper context cancellation
   - Race condition prevention
   - Deadlock avoidance

---

## Success Criteria

### Functional Requirements
- [ ] Passenger can request a ride
- [ ] System matches ride with nearby driver
- [ ] Driver receives ride offer via WebSocket
- [ ] Driver can accept/reject ride
- [ ] Real-time location updates during ride
- [ ] Ride can be completed with fare calculation
- [ ] Ride can be cancelled
- [ ] Admin can view system metrics
- [ ] All endpoints return proper status codes
- [ ] WebSocket connections are stable

### Non-Functional Requirements
- [ ] Code compiles without errors
- [ ] Code follows gofumpt formatting
- [ ] No panic crashes during operation
- [ ] Only allowed packages used
- [ ] Graceful shutdown implemented
- [ ] Structured JSON logging throughout
- [ ] RabbitMQ reconnection handling
- [ ] Database transactions used appropriately
- [ ] WebSocket authentication enforced
- [ ] Input validation on all endpoints

### Performance Targets
- [ ] Driver matching within 30 seconds
- [ ] Location update latency < 1 second
- [ ] API response time < 500ms (p95)
- [ ] Support 100+ concurrent WebSocket connections
- [ ] Handle 1000+ location updates per minute

---

## Recommended Implementation Order

1. **Start Here:** Complete RabbitMQ topology initialization
2. **Then:** Implement Ride Service REST endpoints
3. **Next:** Add WebSocket support for passengers
4. **Then:** Implement Driver Service REST endpoints
5. **Next:** Add WebSocket support for drivers
6. **Then:** Implement driver matching algorithm
7. **Next:** Integrate message queue consumers/publishers
8. **Then:** Implement location tracking system
9. **Next:** Add Admin Service
10. **Finally:** Add authentication, testing, and polish

---

## Current Progress Summary

**Completed:**
- Database schema and migrations
- SQLC code generation
- Basic infrastructure (logger, MQ client, utilities)
- Database models and queries

**Next Immediate Steps:**
1. Initialize RabbitMQ topology (exchanges and queues)
2. Implement Ride Service POST /rides endpoint
3. Add passenger WebSocket connection support
4. Implement basic driver matching algorithm

**Estimated Completion:** This is a complex distributed system requiring 40-60 hours of focused development work to complete all phases.

---

*Generated based on README.md requirements and current codebase analysis*
*Last Updated: December 14, 2025*
