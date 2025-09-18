package grpc

import (
	"context"
	"net"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"

	dcachev1 "github.com/utkarsh/local-dcache/proto/dcachev1"
)

type Cache interface {
	Get(key string) ([]byte, bool)
	Set(key string, value []byte, ttl time.Duration)
	Delete(key string) bool
}

type Heartbeat interface {
	MarkHeartbeat(nodeID string)
}

var (
	grpcReqs = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "dcache_grpc_requests_total",
		Help: "Total gRPC requests",
	}, []string{"method"})
)

type Server struct {
	dcachev1.UnimplementedCacheServiceServer
	cache     Cache
	heartbeat Heartbeat
	nodeID    string
}

func New(cache Cache, hb Heartbeat, nodeID string) *Server {
	return &Server{cache: cache, heartbeat: hb, nodeID: nodeID}
}

func (s *Server) Start(listenAddr string) (*grpc.Server, error) {
	l, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}
	gs := grpc.NewServer()
	dcachev1.RegisterCacheServiceServer(gs, s)
	go gs.Serve(l)
	return gs, nil
}

func (s *Server) Get(ctx context.Context, req *dcachev1.Key) (*dcachev1.GetResponse, error) {
	grpcReqs.WithLabelValues("Get").Inc()
	val, ok := s.cache.Get(req.Key)
	return &dcachev1.GetResponse{Value: val, Found: ok}, nil
}

func (s *Server) Set(ctx context.Context, req *dcachev1.KeyValue) (*dcachev1.Ack, error) {
	grpcReqs.WithLabelValues("Set").Inc()
	var ttl time.Duration
	if req.TtlMs > 0 { ttl = time.Duration(req.TtlMs) * time.Millisecond }
	s.cache.Set(req.Key, req.Value, ttl)
	return &dcachev1.Ack{Ok: true}, nil
}

func (s *Server) Delete(ctx context.Context, req *dcachev1.Key) (*dcachev1.Ack, error) {
	grpcReqs.WithLabelValues("Delete").Inc()
	_ = s.cache.Delete(req.Key)
	return &dcachev1.Ack{Ok: true}, nil
}

func (s *Server) Heartbeat(ctx context.Context, req *dcachev1.NodeInfo) (*dcachev1.Ack, error) {
	grpcReqs.WithLabelValues("Heartbeat").Inc()
	if s.heartbeat != nil { s.heartbeat.MarkHeartbeat(req.Id) }
	return &dcachev1.Ack{Ok: true}, nil
}

func (s *Server) Replicate(ctx context.Context, req *dcachev1.ReplicateBatch) (*dcachev1.Ack, error) {
	grpcReqs.WithLabelValues("Replicate").Inc()
	for _, kv := range req.Items {
		var ttl time.Duration
		if kv.TtlMs > 0 { ttl = time.Duration(kv.TtlMs) * time.Millisecond }
		s.cache.Set(kv.Key, kv.Value, ttl)
	}
	return &dcachev1.Ack{Ok: true}, nil
}


