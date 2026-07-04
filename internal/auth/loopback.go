package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/jordih/domino/internal/authserver"
)

type loopbackOAuth struct {
	redirectURI string
	close       func(context.Context) error
	code        chan string
}

func startLoopbackOAuth() (*loopbackOAuth, error) {
	ln, err := net.Listen("tcp", authserver.LoopbackAddr(0))
	if err != nil {
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://localhost:%d%s", port, loopbackCallback)
	lb := &loopbackOAuth{
		redirectURI: redirectURI,
		code:        make(chan string, 1),
	}
	mux := http.NewServeMux()
	mux.HandleFunc(loopbackCallback, func(w http.ResponseWriter, r *http.Request) {
		code := authserver.ParseClaudeAuthCode(r.URL.Query().Get("code"))
		if code == "" {
			http.Error(w, "missing code", 400)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(authserver.OAuthSuccessHTML))
		select {
		case lb.code <- code:
		default:
		}
	})
	srv := &http.Server{Handler: mux}
	lb.close = srv.Shutdown
	go func() { _ = srv.Serve(ln) }()
	return lb, nil
}
