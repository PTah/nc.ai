package egress

import (
	"net"
	"strings"
)

// DefaultAllowHosts — хосты LLM API, на которые daemon имеет право открывать
// CONNECT. Local/Ollama и прочий RFC1918 сюда не входят: клиент ходит к ним
// напрямую, без egress.
var DefaultAllowHosts = []string{
	"api.deepseek.com",
	"api.z.ai",
	"openrouter.ai",
	"dashscope-intl.aliyuncs.com",
	"dashscope.aliyuncs.com",
	"token-plan.maas.qwencloudapi.com",
	"api.anthropic.com",
	"api.openai.com",
	"api.moonshot.ai",
	"api.moonshot.cn",
	"ai.api.cloud.yandex.net",
	"api.selora.ai",
	"api.atria-asi.ai",
	"generativelanguage.googleapis.com",
	"api.google.com",
	"gemini.google.com",
}

// Allowlist — множество разрешённых целевых хостов (без порта).
type Allowlist struct {
	exact map[string]struct{}
}

// NewAllowlist собирает список из дефолта и доп. хостов (через запятую/пробел/перевод строки).
func NewAllowlist(extra string) *Allowlist {
	a := &Allowlist{exact: make(map[string]struct{}, len(DefaultAllowHosts)+8)}
	for _, h := range DefaultAllowHosts {
		a.add(h)
	}
	for _, h := range SplitHosts(extra) {
		a.add(h)
	}
	return a
}

func (a *Allowlist) add(host string) {
	host = normalizeHost(host)
	if host == "" {
		return
	}
	a.exact[host] = struct{}{}
}

// Allowed сообщает, можно ли открывать CONNECT на host (без порта).
func (a *Allowlist) Allowed(host string) bool {
	host = normalizeHost(host)
	if host == "" {
		return false
	}
	if _, ok := a.exact[host]; ok {
		return true
	}
	// Поддомен явно разрешённого родителя: foo.openrouter.ai при openrouter.ai.
	for parent := range a.exact {
		if strings.HasSuffix(host, "."+parent) {
			return true
		}
	}
	return false
}

// SplitHosts разбирает «a.com, b.com\nc.com».
func SplitHosts(raw string) []string {
	raw = strings.ReplaceAll(raw, ";", ",")
	raw = strings.ReplaceAll(raw, "\n", ",")
	raw = strings.ReplaceAll(raw, "\t", ",")
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	if i := strings.IndexByte(host, '/'); i >= 0 {
		host = host[:i]
	}
	// host:port → host (порт проверим отдельно).
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(host, ".")
}
