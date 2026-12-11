package egress

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config — настройки клиента на стороне NotCursor (Settings → Network).
type Config struct {
	Enabled    bool
	Endpoint   string // host:port внутри VPN, например 10.8.0.1:7788
	Token      string
	ExtraHosts string // доп. allowlist (только для UI/подсказки; enforce на daemon)
}

// NormalizeEndpoint приводит «http://host:7788/» → «host:7788».
func NormalizeEndpoint(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")
	raw = strings.TrimRight(raw, "/")
	if _, _, err := net.SplitHostPort(raw); err != nil {
		// host без порта — дефолт daemon.
		raw = net.JoinHostPort(raw, "7788")
	}
	return raw
}

// ProxyURL строит URL HTTP-прокси для http.Transport.Proxy.
func ProxyURL(endpoint string) (*url.URL, error) {
	ep := NormalizeEndpoint(endpoint)
	if ep == "" {
		return nil, fmt.Errorf("egress endpoint is empty")
	}
	return url.Parse("http://" + ep)
}

// ConnectHeader — Proxy-Authorization для CONNECT.
func ConnectHeader(token string) http.Header {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	h := make(http.Header)
	h.Set("Proxy-Authorization", "Bearer "+token)
	return h
}

// SkipProxyHost — цель, которую нельзя гнать через egress (local / LAN).
func SkipProxyHost(host string) bool {
	host = normalizeHost(host)
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}

// ProbeResult — результат проверки туннеля из UI.
type ProbeResult struct {
	OK      bool   `json:"ok"`
	Latency string `json:"latency,omitempty"`
	Error   string `json:"error,omitempty"`
	Target  string `json:"target,omitempty"`
}

// Probe делает CONNECT через daemon к контрольному хосту и сразу рвёт канал.
// Не шлёт запрос к API и не тратит ключ — только TCP через прокси.
func Probe(ctx context.Context, endpoint, token, targetHost string) ProbeResult {
	ep := NormalizeEndpoint(endpoint)
	if ep == "" {
		return ProbeResult{OK: false, Error: "endpoint пуст"}
	}
	if strings.TrimSpace(token) == "" {
		return ProbeResult{OK: false, Error: "токен пуст"}
	}
	targetHost = normalizeHost(targetHost)
	if targetHost == "" {
		targetHost = "api.deepseek.com"
	}
	target := net.JoinHostPort(targetHost, "443")

	start := time.Now()
	d := net.Dialer{Timeout: 12 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", ep)
	if err != nil {
		return ProbeResult{OK: false, Error: fmt.Sprintf("нет связи с daemon %s: %v", ep, err), Target: target}
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	req := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Authorization: Bearer %s\r\n\r\n",
		target, target, token)
	if _, err := conn.Write([]byte(req)); err != nil {
		return ProbeResult{OK: false, Error: fmt.Sprintf("запись CONNECT: %v", err), Target: target}
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		return ProbeResult{OK: false, Error: fmt.Sprintf("ответ daemon: %v", err), Target: target}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ProbeResult{
			OK:     false,
			Error:  fmt.Sprintf("daemon ответил %d %s", resp.StatusCode, resp.Status),
			Target: target,
		}
	}
	return ProbeResult{
		OK:      true,
		Latency: time.Since(start).Round(time.Millisecond).String(),
		Target:  target,
	}
}
