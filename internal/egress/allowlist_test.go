package egress

import "testing"

func TestAllowlistDefaultAndExtra(t *testing.T) {
	a := NewAllowlist("api.example.com, foo.bar.dev")
	if !a.Allowed("api.deepseek.com") {
		t.Fatal("default host must be allowed")
	}
	if !a.Allowed("chat.openrouter.ai") {
		t.Fatal("subdomain of allowlisted parent must pass")
	}
	if !a.Allowed("api.example.com") {
		t.Fatal("extra host must be allowed")
	}
	if a.Allowed("evil.example.org") {
		t.Fatal("unknown host must be denied")
	}
	if a.Allowed("127.0.0.1") {
		t.Fatal("loopback must not be in default allowlist")
	}
}

func TestNormalizeEndpoint(t *testing.T) {
	if got := NormalizeEndpoint("http://10.8.0.1:7788/"); got != "10.8.0.1:7788" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeEndpoint("10.8.0.1"); got != "10.8.0.1:7788" {
		t.Fatalf("default port: got %q", got)
	}
}

func TestSkipProxyHost(t *testing.T) {
	for _, h := range []string{"127.0.0.1", "localhost", "10.0.0.5", "192.168.1.10"} {
		if !SkipProxyHost(h) {
			t.Fatalf("%s must skip proxy", h)
		}
	}
	if SkipProxyHost("api.deepseek.com") {
		t.Fatal("public API must use proxy when egress is on")
	}
}
