// Package ipc is the daemon's control channel: a JSON-RPC 2.0 server over a
// Unix domain socket (named pipe on Windows, not yet implemented) that a
// local client — the desktop app, or any other tool — uses to query and
// drive the sync daemon instead of shelling out to CLI subcommands.
//
// Framing is one JSON object per line (newline-delimited), not
// Content-Length-prefixed like LSP — simpler to produce from any client and
// sufficient for a local socket where message boundaries aren't a scarce
// resource.
package ipc

import (
	"context"
	"encoding/json"
	"net"
	"sync"
)

// Handler answers one JSON-RPC method call. Returning an error surfaces it to
// the caller as a JSON-RPC error object; the returned value (on success) is
// marshaled as the response's result.
type Handler func(ctx context.Context, params json.RawMessage) (any, error)

// Logf is a simple logging callback.
type Logf func(format string, args ...any)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Standard JSON-RPC 2.0 error codes (https://www.jsonrpc.org/specification).
const (
	errParse        = -32700
	errMethodNotFnd = -32601
	errInvalidParam = -32602
	errServer       = -32000
)

// Server dispatches JSON-RPC requests to registered method handlers.
type Server struct {
	mu       sync.RWMutex
	handlers map[string]Handler
	Log      Logf
}

// NewServer returns a Server with no methods registered.
func NewServer() *Server {
	return &Server{handlers: map[string]Handler{}}
}

// Handle registers a handler for a method name, replacing any existing one.
func (s *Server) Handle(method string, h Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = h
}

// Serve accepts connections on ln until ctx is cancelled or Accept fails.
// Each connection is served in its own goroutine; within a connection,
// requests are read and dispatched sequentially.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	logf := s.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			ln.Close()
		case <-done:
		}
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}
		go s.handleConn(ctx, conn, logf)
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn, logf Logf) {
	defer conn.Close()
	dec := json.NewDecoder(conn)
	enc := json.NewEncoder(conn)
	for {
		var req request
		if err := dec.Decode(&req); err != nil {
			return // EOF, or the client sent something we can't parse — drop it.
		}
		resp := s.dispatch(ctx, req)
		if len(req.ID) == 0 {
			continue // notification: no response expected
		}
		if err := enc.Encode(resp); err != nil {
			logf("ipc: writing response: %v", err)
			return
		}
	}
}

func (s *Server) dispatch(ctx context.Context, req request) response {
	s.mu.RLock()
	h, ok := s.handlers[req.Method]
	s.mu.RUnlock()
	if !ok {
		return response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{
			Code: errMethodNotFnd, Message: "method not found: " + req.Method,
		}}
	}
	result, err := h(ctx, req.Params)
	if err != nil {
		return response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{
			Code: errServer, Message: err.Error(),
		}}
	}
	return response{JSONRPC: "2.0", ID: req.ID, Result: result}
}
