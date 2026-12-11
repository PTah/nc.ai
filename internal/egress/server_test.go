package egress

import (
	"context"
	"io"
	"net"
	"testing"
	"time"
)

func TestServerCONNECTAuthAndTunnel(t *testing.T) {
	upstream, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer upstream.Close()

	go func() {
		c, err := upstream.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 64)
		n, _ := c.Read(buf)
		_, _ = c.Write([]byte("echo:" + string(buf[:n])))
	}()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &Server{
		Token:      "test-token-secret",
		ExtraHosts: "probe.test.example",
		LookupIP: func(host string) ([]net.IP, error) {
			return []net.IP{net.ParseIP("1.1.1.1")}, nil
		},
		Dial: func(network, address string, timeout time.Duration) (net.Conn, error) {
			return net.DialTimeout("tcp", upstream.Addr().String(), timeout)
		},
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ctx, ln) }()

	// Без токена — отказ.
	bad := Probe(ctx, addr, "wrong", "probe.test.example")
	if bad.OK {
		t.Fatal("wrong token must fail")
	}

	ok := Probe(ctx, addr, "test-token-secret", "probe.test.example")
	if !ok.OK {
		t.Fatalf("probe: %+v", ok)
	}

	denied := Probe(ctx, addr, "test-token-secret", "evil.not-allowed.test")
	if denied.OK {
		t.Fatal("host outside allowlist must fail")
	}

	cancel()
	select {
	case <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop")
	}
}

func TestServerRejectsNonCONNECT(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := &Server{Token: "t"}
	go func() { _ = srv.Serve(ctx, ln) }()

	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = io.WriteString(conn, "GET / HTTP/1.1\r\nHost: x\r\nProxy-Authorization: Bearer t\r\n\r\n")
	buf := make([]byte, 128)
	n, _ := conn.Read(buf)
	got := string(buf[:n])
	if n < 12 || got[:12] != "HTTP/1.1 405" {
		t.Fatalf("want 405, got %q", got)
	}
	cancel()
}
