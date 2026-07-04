package authserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

type ManagedServer struct {
	srv     *Server
	ln      net.Listener
	baseURL string
	owned   bool
}

func (m *ManagedServer) Owned() bool {
	if m == nil {
		return false
	}
	return m.owned
}

func (m *ManagedServer) BaseURL() string {
	if m == nil {
		return ""
	}
	return m.baseURL
}

func (m *ManagedServer) Stop(ctx context.Context) {
	if m == nil || !m.owned {
		return
	}
	if m.ln != nil {
		_ = m.ln.Close()
	}
}

func Probe(baseURL string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/api/auth/status", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func EnsureRunning(ctx context.Context, cfg Config) (*ManagedServer, error) {
	if cfg.PublicBaseURL == "" {
		cfg.PublicBaseURL = DefaultPublicURL()
	}
	if Probe(cfg.PublicBaseURL) {
		return &ManagedServer{baseURL: cfg.PublicBaseURL, owned: false}, nil
	}
	srv, err := NewServer(cfg)
	if err != nil {
		return nil, err
	}
	addr := bindLoopbackAddr(cfg.Addr)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("auth server listen %s: %w", addr, err)
	}
	baseURL := cfg.PublicBaseURL
	if tcpAddr, ok := ln.Addr().(*net.TCPAddr); ok && strings.HasSuffix(cfg.Addr, ":0") {
		baseURL = loopbackURL(tcpAddr.Port)
		srv.cfg.PublicBaseURL = baseURL
	}
	go func() {
		_ = http.Serve(ln, srv.Handler())
	}()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if Probe(baseURL) {
			return &ManagedServer{
				srv:     srv,
				ln:      ln,
				baseURL: baseURL,
				owned:   true,
			}, nil
		}
		select {
		case <-ctx.Done():
			_ = ln.Close()
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	_ = ln.Close()
	return nil, fmt.Errorf("auth server failed to start on %s", baseURL)
}

func ListenAndServe(cfg Config, srv *Server) error {
	return http.ListenAndServe(bindLoopbackAddr(cfg.Addr), srv.Handler())
}

func Serve(ctx context.Context, cfg Config) error {
	ms, err := EnsureRunning(ctx, cfg)
	if err != nil {
		return err
	}
	if !ms.owned {
		return fmt.Errorf("auth server already running on %s", ms.baseURL)
	}
	fmt.Printf("domino auth server listening on %s\n", cfg.Addr)
	<-ctx.Done()
	ms.Stop(ctx)
	return nil
}
