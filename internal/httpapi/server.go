package httpapi

import (
	"context"
	"net"
	"net/http"
	"time"
)

type Server struct{ http *http.Server }

func NewServer(addr string, handler http.Handler) *Server {
	return &Server{http: &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}}
}
func (s *Server) Serve(listener net.Listener) error  { return s.http.Serve(listener) }
func (s *Server) ListenAndServe() error              { return s.http.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }
