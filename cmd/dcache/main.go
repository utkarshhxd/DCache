package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/utkarsh/local-dcache/internal/cache"
	"github.com/utkarsh/local-dcache/internal/cluster"
	grpcserver "github.com/utkarsh/local-dcache/internal/transport/grpc"
	restserver "github.com/utkarsh/local-dcache/internal/transport/rest"
)

func main() {
	var (
		nodeID   = flag.String("id", "node-1", "node identifier")
		grpcAddr = flag.String("grpc", ":50051", "gRPC listen addr")
		restAddr = flag.String("rest", ":8080", "REST listen addr")
		maxItems = flag.Int("max", 10000, "max cache items")
		policy   = flag.String("policy", "lru", "eviction policy: lru|lfu")
	)
	flag.Parse()

	var pol cache.EvictionPolicy
	if *policy == "lfu" {
		pol = cache.PolicyLFU
	} else {
		pol = cache.PolicyLRU
	}

	c := cache.New(*maxItems, pol)
	m := cluster.NewMembership(3, 5*time.Second)
	m.AddNode(cluster.Node{ID: *nodeID, GRPCAddr: *grpcAddr})

	gs := grpcserver.New(c, m, *nodeID)
	_, err := gs.Start(*grpcAddr)
	if err != nil {
		log.Fatalf("start grpc: %v", err)
	}

	rs := restserver.New(c)
	httpMux := http.NewServeMux()
	httpMux.Handle("/", rs.Router())
	httpMux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{Addr: *restAddr, Handler: httpMux}
	go func() {
		log.Printf("REST listening on %s, gRPC on %s", *restAddr, *grpcAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("rest: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx2)
}
