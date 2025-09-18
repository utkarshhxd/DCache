package restserver

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Cache interface {
	Get(key string) ([]byte, bool)
	Set(key string, value []byte, ttl time.Duration)
	Delete(key string) bool
}

type Server struct {
	cache Cache
}

func New(cache Cache) *Server { return &Server{cache: cache} }

func (s *Server) Router() http.Handler {
	r := mux.NewRouter()
	r.HandleFunc("/cache/{key}", s.handleGet).Methods(http.MethodGet)
	r.HandleFunc("/cache/{key}", s.handleSet).Methods(http.MethodPost, http.MethodPut)
	r.HandleFunc("/cache/{key}", s.handleDelete).Methods(http.MethodDelete)
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)
	return r
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	val, ok := s.cache.Get(key)
	if !ok { w.WriteHeader(http.StatusNotFound); return }
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(val)
}

type setReq struct {
	Value string `json:"value"`
	TTLms int64  `json:"ttl_ms"`
}

func (s *Server) handleSet(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	var req setReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest); return
	}
	var ttl time.Duration
	if req.TTLms > 0 { ttl = time.Duration(req.TTLms) * time.Millisecond }
	s.cache.Set(key, []byte(req.Value), ttl)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	_ = s.cache.Delete(key)
	w.WriteHeader(http.StatusNoContent)
}


