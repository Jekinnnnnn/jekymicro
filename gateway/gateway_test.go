package gateway

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// echoServer starts a TCP listener that echoes back anything it receives.
func echoServer(t *testing.T, addr string) net.Listener {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 1024)
				for {
					n, err := c.Read(buf)
					if err != nil {
						return
					}
					if _, err := c.Write(buf[:n]); err != nil {
						return
					}
				}
			}(conn)
		}
	}()
	return ln
}

func TestProxy_FullDuplex(t *testing.T) {
	ln := echoServer(t, "127.0.0.1:0")
	defer ln.Close()

	// Client side of the proxy.
	clientLocal, clientRemote := net.Pipe()
	defer clientLocal.Close()
	defer clientRemote.Close()

	// Server side connects to echo server.
	serverConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial echo server failed: %v", err)
	}
	defer serverConn.Close()

	proxy := &ConnBridge{}
	proxy.Start(clientRemote, serverConn)

	// Send from client through proxy to echo server and back.
	go func() {
		clientLocal.Write([]byte("hello"))
	}()

	clientLocal.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	n, err := clientLocal.Read(buf)
	if err != nil {
		t.Fatalf("read back failed: %v", err)
	}
	if string(buf[:n]) != "hello" {
		t.Fatalf("expected echo 'hello', got %q", string(buf[:n]))
	}
}

func TestGateway_PickUserAddr_Direct(t *testing.T) {
	gw := NewGateway(&Options{
		UserServiceName: "127.0.0.1:9091",
	})
	addr, err := gw.pickUserAddr()
	if err != nil {
		t.Fatalf("pickUserAddr failed: %v", err)
	}
	if addr != "127.0.0.1:9091" {
		t.Fatalf("expected direct address, got %s", addr)
	}
}

func TestGateway_PickUserAddr_NoConfig(t *testing.T) {
	gw := NewGateway(&Options{})
	_, err := gw.pickUserAddr()
	if err == nil {
		t.Fatal("expected error when no config")
	}
}

func TestGateway_HTTPHandler_Health(t *testing.T) {
	gw := NewGateway(&Options{})
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	gw.HTTPHandler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if string(w.Body.Bytes()) != "gateway-ok\n" {
		t.Fatalf("unexpected body: %q", w.Body.Bytes())
	}
}

func TestGateway_HTTPHandler_Proxy(t *testing.T) {
	ln := echoServer(t, "127.0.0.1:0")
	defer ln.Close()

	gw := NewGateway(&Options{
		UserServiceName: ln.Addr().String(),
	})

	body := bytes.NewReader([]byte("ping"))
	req := httptest.NewRequest("POST", "/proxy", body)
	w := httptest.NewRecorder()
	gw.HTTPHandler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if string(w.Body.Bytes()) != "ping" {
		t.Fatalf("expected echo 'ping', got %q", w.Body.Bytes())
	}
}

func TestGateway_HTTPHandler_Streaming(t *testing.T) {
	ln := echoServer(t, "127.0.0.1:0")
	defer ln.Close()

	gw := NewGateway(&Options{
		UserServiceName: ln.Addr().String(),
	})

	// Use a body larger than the default read buffer to exercise streaming.
	body := bytes.NewReader(bytes.Repeat([]byte("x"), 64*1024))
	req := httptest.NewRequest("POST", "/proxy", body)
	w := httptest.NewRecorder()
	gw.HTTPHandler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.Len() != 64*1024 {
		t.Fatalf("expected %d bytes, got %d", 64*1024, w.Body.Len())
	}
}

// TestGateway_ServeListener tests full-duplex proxy through Gateway's TCP listener.
func TestGateway_ServeListener(t *testing.T) {
	// Start an echo user service.
	userLn := echoServer(t, "127.0.0.1:0")
	defer userLn.Close()

	gw := NewGateway(&Options{
		UserServiceName: userLn.Addr().String(),
	})

	// Gateway listener.
	gwLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("gateway listen failed: %v", err)
	}
	defer gwLn.Close()

	go gw.ServeListener(gwLn)

	// Connect to gateway.
	clientConn, err := net.Dial("tcp", gwLn.Addr().String())
	if err != nil {
		t.Fatalf("dial gateway failed: %v", err)
	}
	defer clientConn.Close()

	// Send and expect echo back.
	if _, err := clientConn.Write([]byte("through-gateway")); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	// The echo server will echo back, but because proxy is full-duplex,
	// we need to close write side to signal EOF, then read the response.
	if cw, ok := clientConn.(*net.TCPConn); ok {
		cw.CloseWrite()
	}

	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	resp, err := io.ReadAll(clientConn)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(resp) != "through-gateway" {
		t.Fatalf("expected 'through-gateway', got %q", string(resp))
	}
}

func TestTCPProxy(t *testing.T) {
	userLn := echoServer(t, "127.0.0.1:0")
	defer userLn.Close()

	proxy, err := NewTCPProxy("127.0.0.1:0")
	if err != nil {
		t.Fatalf("new tcp proxy failed: %v", err)
	}
	defer proxy.Close()

	gw := NewGateway(&Options{
		UserServiceName: userLn.Addr().String(),
		Proxy:           proxy,
	})

	_, ln, err := proxy.Setup(gw)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if ln == nil {
		t.Fatal("expected a listener")
	}

	go gw.ServeListener(ln)

	clientConn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial proxy failed: %v", err)
	}
	defer clientConn.Close()

	if _, err := clientConn.Write([]byte("tcp-proxy")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if cw, ok := clientConn.(*net.TCPConn); ok {
		cw.CloseWrite()
	}

	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	resp, err := io.ReadAll(clientConn)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(resp) != "tcp-proxy" {
		t.Fatalf("expected echo, got %q", string(resp))
	}
}

func TestUnixProxy(t *testing.T) {
	userLn := echoServer(t, "127.0.0.1:0")
	defer userLn.Close()

	addr := t.TempDir() + "/gateway.sock"
	proxy, err := NewUnixProxy(addr)
	if err != nil {
		t.Fatalf("new unix proxy failed: %v", err)
	}
	defer proxy.Close()

	gw := NewGateway(&Options{
		UserServiceName: userLn.Addr().String(),
		Proxy:           proxy,
	})

	_, ln, err := proxy.Setup(gw)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if ln == nil {
		t.Fatal("expected a listener")
	}

	go gw.ServeListener(ln)

	clientConn, err := net.Dial("unix", addr)
	if err != nil {
		t.Fatalf("dial proxy failed: %v", err)
	}
	defer clientConn.Close()

	if _, err := clientConn.Write([]byte("unix-proxy")); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	clientConn.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	n, err := clientConn.Read(buf)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(buf[:n]) != "unix-proxy" {
		t.Fatalf("expected echo, got %q", string(buf[:n]))
	}
}

func TestWebSocketProxy_Setup(t *testing.T) {
	gw := NewGateway(&Options{UserServiceName: "127.0.0.1:1"})
	proxy := NewWebSocketProxy(&WebSocketProxyConfig{Path: "/connect"})

	handler, ln, err := proxy.Setup(gw)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	if ln != nil {
		t.Fatal("expected no listener for websocket proxy")
	}
	if handler == nil {
		t.Fatal("expected an http.Handler")
	}
	defer proxy.Close()

	// Verify the WebSocket path is registered on the handler mux.
	req := httptest.NewRequest("GET", "http://localhost/connect", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	// Without a valid WebSocket handshake the upgrade will fail, but a 400
	// (or similar) confirms the route is registered.
	if w.Code == http.StatusNotFound {
		t.Fatalf("websocket path not registered")
	}
}
