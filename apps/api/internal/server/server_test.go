package server

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/config"
	"github.com/my-pets/api/internal/middleware"
	"github.com/stretchr/testify/require"
)

func TestNewHTTPServer_SetsTimeouts(t *testing.T) {
	srv := newHTTPServer(":8080", http.NotFoundHandler())

	require.Equal(t, ":8080", srv.Addr)
	require.Equal(t, readHeaderTimeout, srv.ReadHeaderTimeout)
	require.Equal(t, readTimeout, srv.ReadTimeout)
	require.Equal(t, writeTimeout, srv.WriteTimeout)
	require.Equal(t, idleTimeout, srv.IdleTimeout)
}

func TestNewRouter_LogsAndEchoesRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	previousWriter := gin.DefaultWriter
	gin.DefaultWriter = &logs
	t.Cleanup(func() {
		gin.DefaultWriter = previousWriter
	})

	r := newRouter(&config.Config{JWTSecret: "test-secret"}, nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = "203.0.113.10:4567"
	req.Header.Set("X-Forwarded-For", "198.51.100.20")
	req.Header.Set("X-Real-IP", "192.0.2.30")
	req.Header.Set(middleware.RequestIDHeader, "req-test-123")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "req-test-123", w.Header().Get(middleware.RequestIDHeader))
	require.Contains(t, logs.String(), `"request_id":"req-test-123"`)
	require.Contains(t, logs.String(), `"status":200`)
	require.Contains(t, logs.String(), `"method":"GET"`)
	require.NotContains(t, logs.String(), "203.0.113.10")
	require.NotContains(t, logs.String(), "198.51.100.20")
	require.NotContains(t, logs.String(), "192.0.2.30")
}

func TestNewRouter_AppliesCORSFromConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newRouter(&config.Config{
		JWTSecret:   "test-secret",
		FrontendURL: "http://localhost:3000",
	}, nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
}

func TestNewRouter_SetsSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newRouter(&config.Config{JWTSecret: "test-secret"}, nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	require.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"))
	require.NotEmpty(t, w.Header().Get("Content-Security-Policy"))
}

func TestServe_GracefulShutdownWaitsForInFlightRequest(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = w.Write([]byte("ok"))
	})

	srv := newHTTPServer(":0", handler)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- serve(ctx, srv, ln, time.Second)
	}()

	type response struct {
		status int
		body   string
		err    error
	}
	respCh := make(chan response, 1)
	go func() {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			respCh <- response{err: err}
			return
		}
		defer resp.Body.Close()
		body, readErr := io.ReadAll(resp.Body)
		respCh <- response{status: resp.StatusCode, body: string(body), err: readErr}
	}()

	<-started
	cancel()

	select {
	case err := <-serveErr:
		t.Fatalf("serve returned before the in-flight request finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	close(release)

	got := <-respCh
	require.NoError(t, got.err)
	require.Equal(t, http.StatusOK, got.status)
	require.Equal(t, "ok", got.body)
	require.NoError(t, <-serveErr)
}

func TestServe_ShutdownTimeoutForcesClose(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = w.Write([]byte("late"))
	})

	srv := newHTTPServer(":0", handler)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- serve(ctx, srv, ln, 50*time.Millisecond)
	}()

	requestDone := make(chan error, 1)
	go func() {
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://" + ln.Addr().String() + "/stuck")
		if err == nil {
			_ = resp.Body.Close()
		}
		requestDone <- err
	}()

	<-started
	cancel()

	err = <-serveErr
	require.Error(t, err)
	require.ErrorIs(t, err, context.DeadlineExceeded)

	close(release)
	<-requestDone
}
