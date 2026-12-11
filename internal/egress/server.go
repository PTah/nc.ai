package egress

import (
	"bufio"
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Server — аутентифицированный HTTP CONNECT-прокси с allowlist хостов.
// После CONNECT байты гоняются прозрачно: TLS к API завершает клиент на ПК,
// daemon не видит ключи и тела промптов (режим A из ТЗ §3.3.7).
type Server struct {
	ListenAddr string
	Token      string
	ExtraHosts string
	Log        *log.Logger

	// Опциональные хуки для тестов (nil → net.LookupIP / net.DialTimeout).
	LookupIP func(host string) ([]net.IP, error)
	Dial     func(network, address string, timeout time.Duration) (net.Conn, error)

	allow *Allowlist
}

// ListenAndServe поднимает listener на ListenAddr и обслуживает CONNECT до отмены ctx.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if strings.TrimSpace(s.ListenAddr) == "" {
		return fmt.Errorf("listen address is empty")
	}
	ln, err := net.Listen("tcp", s.ListenAddr)
	if err != nil {
		return err
	}
	return s.Serve(ctx, ln)
}

// Serve обслуживает CONNECT на уже открытом listener до отмены ctx.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	if ln == nil {
		return fmt.Errorf("listener is nil")
	}
	if strings.TrimSpace(s.Token) == "" {
		_ = ln.Close()
		return fmt.Errorf("token is empty: refusing to start an open proxy")
	}
	s.allow = NewAllowlist(s.ExtraHosts)
	if s.Log == nil {
		s.Log = log.Default()
	}
	s.Log.Printf("nc-egress listening on %s (CONNECT, allowlist=%d hosts)", ln.Addr(), len(s.allow.exact))

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	var wg sync.WaitGroup
	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				wg.Wait()
				return nil
			default:
				return err
			}
		}
		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			s.handle(c)
		}(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}

	if !s.authorized(req) {
		writeProxyStatus(conn, http.StatusProxyAuthRequired, "Proxy Authentication Required")
		return
	}

	if req.Method != http.MethodConnect {
		writeProxyStatus(conn, http.StatusMethodNotAllowed, "CONNECT only")
		return
	}

	host, port, err := net.SplitHostPort(req.Host)
	if err != nil {
		// CONNECT иногда приходит как host без порта.
		host = normalizeHost(req.Host)
		port = "443"
	}
	host = normalizeHost(host)
	if host == "" {
		writeProxyStatus(conn, http.StatusBadRequest, "empty host")
		return
	}
	if port != "443" && port != "80" {
		writeProxyStatus(conn, http.StatusForbidden, "only ports 443/80")
		return
	}
	if !s.allow.Allowed(host) {
		s.Log.Printf("deny CONNECT %s:%s (not in allowlist)", host, port)
		writeProxyStatus(conn, http.StatusForbidden, "host not allowed")
		return
	}

	lookup := s.LookupIP
	if lookup == nil {
		lookup = net.LookupIP
	}
	ips, err := lookup(host)
	if err != nil || len(ips) == 0 {
		writeProxyStatus(conn, http.StatusBadGateway, "dns failed")
		return
	}
	for _, ip := range ips {
		if isBlockedTargetIP(ip) {
			s.Log.Printf("deny CONNECT %s → %s (blocked IP)", host, ip)
			writeProxyStatus(conn, http.StatusForbidden, "blocked target IP")
			return
		}
	}

	target := net.JoinHostPort(host, port)
	dial := s.Dial
	if dial == nil {
		dial = net.DialTimeout
	}
	up, err := dial("tcp", target, 20*time.Second)
	if err != nil {
		writeProxyStatus(conn, http.StatusBadGateway, "upstream dial failed")
		return
	}
	defer up.Close()

	if _, err := io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	_ = conn.SetDeadline(time.Time{})
	_ = up.SetDeadline(time.Time{})

	// Остаток буфера после HTTP-заголовков (редко, но бывает) — в upstream.
	var client io.Reader = br
	tunnel(conn, client, up)
}

func (s *Server) authorized(req *http.Request) bool {
	want := strings.TrimSpace(s.Token)
	if want == "" {
		return false
	}
	h := strings.TrimSpace(req.Header.Get("Proxy-Authorization"))
	if h == "" {
		h = strings.TrimSpace(req.Header.Get("Authorization"))
	}
	const bearer = "Bearer "
	if len(h) > len(bearer) && strings.EqualFold(h[:len(bearer)], bearer) {
		got := strings.TrimSpace(h[len(bearer):])
		return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
	}
	return false
}

func writeProxyStatus(w io.Writer, code int, msg string) {
	_, _ = fmt.Fprintf(w, "HTTP/1.1 %d %s\r\nConnection: close\r\nContent-Length: 0\r\n\r\n", code, msg)
}

func tunnel(client net.Conn, clientReader io.Reader, upstream net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(upstream, clientReader)
		_ = closeWrite(upstream)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(client, upstream)
		_ = closeWrite(client)
	}()
	wg.Wait()
}

func closeWrite(c net.Conn) error {
	type closeWriter interface {
		CloseWrite() error
	}
	if cw, ok := c.(closeWriter); ok {
		return cw.CloseWrite()
	}
	return nil
}

func isBlockedTargetIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 169 && ip4[1] == 254 {
			return true
		}
		if ip4[0] == 0 {
			return true
		}
	}
	return false
}
