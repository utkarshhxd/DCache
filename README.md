Distributed Cache (dcache)

Overview
dcache is a simple, local-friendly distributed cache prototype written in Go. It exposes both REST and gRPC APIs, supports LRU/LFU eviction with TTLs, and includes basic cluster membership and heartbeats. It’s designed to be easy to run locally for demos, exploration, and interviews, while being structured in a way that’s familiar to production Go projects.

Features
- Consistent hashing ring with virtual nodes
- Replication factor with heartbeat-based liveness tracking
- LRU or LFU eviction, with TTL per key
- gRPC service and lightweight REST gateway
- Prometheus metrics endpoint
- Optional Redis-backed storage module (example integration)

Tech Stack
- Go 1.22+
- gRPC + Protocol Buffers
- Gorilla Mux (REST)
- Prometheus client_golang (metrics)
- Redis (optional example storage)

Project Structure
```
test/
  cmd/
    dcache/            # Main entrypoint
      main.go
  internal/
    cache/             # In-memory cache with LRU/LFU + TTL
      cache.go
    cluster/           # Simple membership + heartbeats
      cluster.go
    hashring/          # Consistent hashing ring
      ring.go
    storage/           # Example Redis storage integration
      redis.go
    transport/
      grpc/            # gRPC server + client
        server.go
        client.go
      rest/            # REST server (thin adapter over cache)
        server.go
  proto/
    cache.proto        # Protobuf definitions (dcache.v1)
    dcachev1/          # Generated Go protobuf code
      cache.pb.go
      cache_grpc.pb.go
  scripts/
    run-local.ps1      # Start 3 local nodes on Windows
  go.mod
  README.md
```

Getting Started
Prerequisites
- Go 1.22+
- Protocol Buffers compiler (protoc)
- Protobuf Go plugins: protoc-gen-go, protoc-gen-go-grpc
- Optional: Redis (if you want to test the example Redis storage)

Install tooling
- Go: https://go.dev/dl/
- Protoc: https://grpc.io/docs/protoc-installation/
- Plugins:
  - go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  - go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  Ensure your GOPATH/bin is on PATH so protoc can find the plugins.

Clone and install dependencies
```
git clone <your-fork-or-local-path> dcache
cd dcache
go mod tidy
```

Regenerate protobufs (only if you change proto/cache.proto)
```
protoc --go_out=. --go-grpc_out=. proto/cache.proto
```

Run Locally
Single node
```
go run ./cmd/dcache --id node-1 --grpc :50051 --rest :8080
```
You should see an HTTP server on http://localhost:8080 and gRPC on :50051. Metrics are exposed at http://localhost:8080/metrics.

Multiple nodes (Windows PowerShell)
```
./scripts/run-local.ps1
```
This will start 3 nodes:
- node-1: REST :8080, gRPC :50051
- node-2: REST :8081, gRPC :50052
- node-3: REST :8082, gRPC :50053

Usage
REST API
- Set value
```
curl -X POST http://localhost:8080/cache/foo \
  -H 'Content-Type: application/json' \
  -d '{"value":"bar","ttl_ms":60000}'
```
- Get value
```
curl http://localhost:8080/cache/foo
```
- Delete value
```
curl -X DELETE http://localhost:8080/cache/foo
```
- Metrics
```
curl http://localhost:8080/metrics
```

gRPC API
Service: dcache.v1.CacheService
- Methods: Get, Set, Delete, Heartbeat, Replicate
- Example with grpcurl (install from https://github.com/fullstorydev/grpcurl):
```
grpcurl -plaintext localhost:50051 list dcache.v1.CacheService
grpcurl -plaintext -d '{"key":"foo","value":"YmFy","ttl_ms":60000}' localhost:50051 dcache.v1.CacheService/Set
grpcurl -plaintext -d '{"key":"foo"}' localhost:50051 dcache.v1.CacheService/Get
```
Note: value is bytes; the example above shows base64 for "bar".

Prometheus
Point your Prometheus to scrape http://localhost:8080/metrics (or the REST port of any node). Example counters include dcache_grpc_requests_total.


