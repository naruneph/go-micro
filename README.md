# Go Micro

Microservices reference architecture in Go with gRPC and event-driven communication via RabbitMQ.

![Front Page](image.png)

## Architecture

```
┌──────────────┐
│   Frontend   │
│    :8080     │
└──────┬───────┘
       │ HTTP
       ▼
┌──────────────┐          ┌──────────────┐
│   Gateway    │──gRPC──▶│     Auth     │
│    :8081     │          │ :8082/:50051 │
└──────┬───────┘          │  (Postgres)  │
       │                  └──────┬───────┘
       │ publish                 │ publish
       ▼                         ▼
┌──────────────────────────────────────────┐
│              RabbitMQ :5672/:15672       │
└───────┬───────────────────┬──────────▲───┘
        │ consume           │ consume  │ publish
        ▼                   ▼          │
┌──────────────┐          ┌──────────────┐
│    Logger    │          │     Mail     │
│    :8083     │          │    :8084     │
│  (MongoDB)   │          │   (MailHog)  │
└──────────────┘          └──────────────┘
```

## Services

| Service | Port | Protocol | Description |
|---------|------|----------|-------------|
| Frontend | 8080 | HTTP | Web UI |
| Gateway | 8081 | HTTP | API Gateway, routes to services |
| Auth | 8082, 50051 | HTTP, gRPC | User auth, PostgreSQL backend |
| Logger | 8083 | HTTP | Event logging, MongoDB backend |
| Mail | 8084 | HTTP | Email via MailHog |

## Quick Start

```bash
# Build and start all services 
make docker-up-build

# List all usefull commands
make help

Usage: make [target]

Targets:
  help              Show this help message                          
  build             Build all services locally                      
  test              Run all tests                                   
  test-coverage     Run tests with coverage                         
  lint              Run linters                                     
  fmt               Format code                                     
  vet               Run go vet                                      
  clean             Clean build artifacts                           
  docker-build      Build all Docker images                         
  docker-up         Start all services                              
  docker-up-build   Build and start all services                    
  docker-down       Stop all services                               
  docker-down-v     Stop all services and remove volumes            
  docker-logs       View logs for all services                      
  docker-logs-svc   View logs for a specific service (usage          make docker-logs-svc SVC=auth)
  docker-ps         Show running containers                         
  docker-restart    Restart all services                            
  docker-dev        Start services in development mode              
  db-shell          Open PostgreSQL shell                           
  db-migrate        Run database migrations (requires migrate CLI)  
  db-migrate-down   Rollback last migration                         
  db-reset          Reset database (WARNING destroys all data)      
  deps              Download dependencies for all modules           
  tidy              Tidy dependencies for all modules               
  verify            Verify all modules                              
  proto             Generate protobuf code                          
  list-modules      List all discovered modules 
```

## Project Structure

```
go-micro/
├── api/auth/v1/     # Protobuf definitions
├── pkg/             # Shared packages (errors, events, httputil, logger, rabbitmq, validator)
├── services/        # auth, gateway, logger, mail, frontend
└── deployments/     # Docker configs
```


## Events

Services communicate asynchronously via RabbitMQ using a topic exchange pattern.

### Topology

```
                         ┌─────────────────────────────┐
                         │   Exchange: "events"        │
                         │   Type: topic               │
                         └─────────────┬───────────────┘
                                       │
              ┌────────────────────────┼────────────────────────┐
              │                        │                        │
              ▼                        ▼                        ▼
   ┌──────────────────┐    ┌──────────────────┐    ┌──────────────────┐
   │ Queue: logs.all  │    │ Queue: mail.     │    │ Queue: events.dlq│
   │ Binding: #       │    │   notifications  │    │ (Dead Letter)    │
   │                  │    │ Bindings:        │    │                  │
   │ Consumer: Logger │    │  - auth.user.*   │    │                  │
   └──────────────────┘    │  - *.email.      │    └──────────────────┘
                           │    requested     │
                           │                  │
                           │ Consumer: Mail   │
                           └──────────────────┘
```

### Routing Keys

Format: `<service>.<entity>.<action>`

| Routing Key | Publisher | Description |
|-------------|-----------|-------------|
| `auth.user.registered` | Auth | User account created |
| `auth.user.authenticated` | Auth | User logged in |
| `auth.user.updated` | Auth | User profile changed |
| `auth.user.deleted` | Auth | User account removed |
| `gateway.email.requested` | Gateway | Direct email request |
| `gateway.log.created` | Gateway | Log entry created |
| `mail.email.sent` | Mail | Email delivered successfully |
| `mail.email.failed` | Mail | Email delivery failed |

### Event Flow Examples

**User Login:**
```
Auth Service                    RabbitMQ                     Mail Service
     │                              │                              │
     │  publish                     │                              │
     │  auth.user.authenticated     │                              │
     ├─────────────────────────────►│                              │
     │                              │  deliver to                  │
     │                              │  mail.notifications          │
     │                              ├─────────────────────────────►│
     │                              │                              │
     │                              │              Send login notification
     │                              │                              │
```

### Event Structure

```json
{
  "id": "1737313656000000000",
  "type": "user.registered",
  "source": "auth-service",
  "timestamp": "2024-01-19T12:00:00Z",
  "data": {
    "user_id": 1,
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

### Connection Resilience

All services connect to RabbitMQ with retry logic:
- **Max retries:** 10 attempts
- **Retry delay:** 2 seconds between attempts
- **Dead Letter Queue:** Failed messages are routed to `events.dlq` for inspection

## License

MIT
