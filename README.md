Distributed Cache (Local Dev)

Features
- Consistent hashing with virtual nodes
- Replication and heartbeat-based failure detection
- LRU/LFU and TTL eviction
- gRPC and REST APIs
- Redis storage integration (optional)
- Prometheus metrics

Prerequisites
- Go 1.22+
- protoc + protoc-gen-go + protoc-gen-go-grpc
- Redis (local)

Quick start
1) Install Go and protoc plugins.
2) Generate stubs:
   - protoc --go_out=. --go-grpc_out=. proto/cache.proto
3) Run a node:
   - go run ./cmd/dcache --id node-1 --grpc :50051 --rest :8080
4) REST examples:
   - curl -X POST http://localhost:8080/cache/foo -d '{"value":"bar","ttl_ms":0}' -H 'Content-Type: application/json'
   - curl http://localhost:8080/cache/foo
5) Metrics: http://localhost:8080/metrics


