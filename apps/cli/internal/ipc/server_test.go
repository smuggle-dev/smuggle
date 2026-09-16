package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"
)

// pipeConn wraps net.Pipe as a net.Listener that yields exactly one
// connection, so Server.Serve can be exercised without a real socket.
type pipeListener struct {
	conns chan net.Conn
	done  chan struct{}
}

func newPipeListener() (*pipeListener, net.Conn) {
	server, client := net.Pipe()
	pl := &pipeListener{conns: make(chan net.Conn, 1), done: make(chan struct{})}
	pl.conns <- server
	return pl, client
}

func (pl *pipeListener) Accept() (net.Conn, error) {
	select {
	case c, ok := <-pl.conns:
		if !ok {
			return nil, errors.New("listener closed")
		}
		return c, nil
	case <-pl.done:
		return nil, errors.New("listener closed")
	}
}
func (pl *pipeListener) Close() error {
	select {
	case <-pl.done:
	default:
		close(pl.done)
	}
	return nil
}
func (pl *pipeListener) Addr() net.Addr { return fakeAddr{} }

type fakeAddr struct{}

func (fakeAddr) Network() string { return "pipe" }
func (fakeAddr) String() string  { return "pipe" }

func TestDispatchSuccess(t *testing.T) {
	s := NewServer()
	s.Handle("echo", func(_ context.Context, params json.RawMessage) (any, error) {
		var p struct {
			Msg string `json:"msg"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, err
		}
		return map[string]string{"echoed": p.Msg}, nil
	})

	ln, client := newPipeListener()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Serve(ctx, ln)

	enc := json.NewEncoder(client)
	dec := json.NewDecoder(client)

	if err := enc.Encode(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "echo", "params": map[string]string{"msg": "hi"},
	}); err != nil {
		t.Fatal(err)
	}
	var resp response
	if err := dec.Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
	m, ok := resp.Result.(map[string]any)
	if !ok || m["echoed"] != "hi" {
		t.Fatalf("unexpected result: %+v", resp.Result)
	}
}

func TestDispatchMethodNotFound(t *testing.T) {
	s := NewServer()
	ln, client := newPipeListener()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Serve(ctx, ln)

	enc := json.NewEncoder(client)
	dec := json.NewDecoder(client)
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "nope"}); err != nil {
		t.Fatal(err)
	}
	var resp response
	if err := dec.Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error == nil || resp.Error.Code != errMethodNotFnd {
		t.Fatalf("expected method-not-found error, got %+v", resp.Error)
	}
}

func TestDispatchHandlerError(t *testing.T) {
	s := NewServer()
	s.Handle("boom", func(context.Context, json.RawMessage) (any, error) {
		return nil, errors.New("kaboom")
	})
	ln, client := newPipeListener()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Serve(ctx, ln)

	enc := json.NewEncoder(client)
	dec := json.NewDecoder(client)
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "boom"}); err != nil {
		t.Fatal(err)
	}
	var resp response
	if err := dec.Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Error == nil || resp.Error.Message != "kaboom" {
		t.Fatalf("expected handler error to surface, got %+v", resp.Error)
	}
}

func TestNotificationGetsNoResponse(t *testing.T) {
	s := NewServer()
	called := make(chan struct{}, 1)
	s.Handle("ping", func(context.Context, json.RawMessage) (any, error) {
		called <- struct{}{}
		return "pong", nil
	})
	ln, client := newPipeListener()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Serve(ctx, ln)

	enc := json.NewEncoder(client)
	// No "id" field: a notification, no response expected.
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "method": "ping"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("handler was never invoked for the notification")
	}

	// A follow-up real request on the same connection should still get a
	// reply, proving the connection wasn't left in a bad state.
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); err != nil {
		t.Fatal(err)
	}
	var resp response
	if err := json.NewDecoder(client).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result != "pong" {
		t.Fatalf("unexpected result: %+v", resp.Result)
	}
}
