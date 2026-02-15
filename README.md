# Go Mastery Roadmap

A comprehensive guide to mastering Go from fundamentals to cloud-native development.

## Phases

### Phase 1: Language Fundamentals
- [ ] Slices, Maps, and Strings
- [ ] Pointers & Memory (stack vs heap, escape analysis)
- [ ] Interfaces & Structs (duck typing, composition)
- [ ] Error Handling (fmt.Errorf, errors package)
- [ ] Internals (init, shadowing, GC basics)

### Phase 2: Concurrency & Runtime
- [ ] Goroutines (G-M-P scheduler)
- [ ] Channels (buffered, unbuffered, closing)
- [ ] Sync Package (WaitGroup, Mutex, Pool)
- [ ] Select Statement
- [ ] Context Package
- [ ] Patterns (Worker Pools, Fan-in/Fan-out, Pipelines)

### Phase 3: Web Architecture & Python Integration
- [ ] Web Frameworks (net/http, Gin, Echo)
- [ ] REST/JSON APIs for Flask/FastAPI
- [ ] gRPC & Protobuf
- [ ] Message Queues (RabbitMQ, Kafka)
- [ ] Middleware (logging, auth, recovery)
- [ ] Database Persistence (database/sql, GORM, Ent)

### Phase 4: Cloud Native & DevOps
- [ ] Dockerization (multi-stage, distroless)
- [ ] Kubernetes (graceful shutdown, health checks)
- [ ] Observability (Prometheus, OpenTelemetry)
- [ ] Configuration (Viper, envconfig)
- [ ] CI/CD (go test -race)

### Phase 5: Puzzles & Patterns
- [ ] Thread-safe LRU Cache
- [ ] Linked List / Binary Tree traversals
- [ ] Concurrency puzzles
- [ ] Design Patterns (Singleton, Factory, Functional Options)
- [ ] System Design (URL shortener, Rate Limiter)

## Structure

```
01-language-basics/     # Syntax and memory model
02-concurrency/         # Goroutines, channels, sync
03-web-and-integration/ # APIs, gRPC, Python interop
04-cloud-native/        # Docker, K8s, observability
05-puzzles/             # Coding challenges
```

## Go + Python Integration

Go is often used as a "Performance Sidecar" or "Backend-for-Frontend" for Python apps. While Python (FastAPI) excels at rapid development and ML, Go handles heavy concurrent loads, networking, and infrastructure tasks. This roadmap teaches how to bridge both worlds.
