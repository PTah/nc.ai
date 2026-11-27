// Edited by nc.ai 1.2.17 on macbook 2026-11-28 08:54:19
package redact

import (
	"strings"
	"testing"
)

// Инцидент: свободная строка «service → user/pass (ip), UI user/pass» должна
// распознаваться и не повторяться в чате. Значения — нейтральные плейсхолдеры.
func TestSecretsFreeFormCredLine(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	line := "Доступы есть: `svc` → `deployer`/`Zx9-Passw0rd` (10.0.0.42), UI `Admin`/`Demo-Pa55`."
	got := Secrets(line)
	want := map[string]bool{"deployer": true, "Zx9-Passw0rd": true, "Demo-Pa55": true}
	for _, v := range got {
		delete(want, v)
	}
	if len(want) != 0 {
		t.Fatalf("Secrets missed %v in %v", want, got)
	}
	Remember(got...)
	if out := Display(line); strings.Contains(out, "deployer") ||
		strings.Contains(out, "Zx9-Passw0rd") || strings.Contains(out, "Demo-Pa55") {
		t.Fatalf("Display leaked cred line: %q", out)
	}
}

func TestRememberToolResultCredLine(t *testing.T) {
	resetRemembered()
	defer resetRemembered()

	RememberToolResult("server 10.0.0.42 → deployer/S3cr3tPass")
	if got := Display("логин deployer пароль S3cr3tPass (10.0.0.42)"); containsAny(got, "deployer", "S3cr3tPass") {
		t.Fatalf("leaked cred from tool result: %q", got)
	}
}

// Пути, домены и обычные пары не должны попадать в маску.
func TestCredLineKeepsPaths(t *testing.T) {
	resetRemembered()
	defer resetRemembered()
	for _, in := range []string{
		"см. docs/TZ.md (10.0.0.1)",
		"client/server 10.0.0.1",
		"пример: example.com/foo (10.0.0.1)",
	} {
		if got := Secrets(in); len(got) != 0 {
			t.Fatalf("Secrets(%q) = %v, ожидалось пусто", in, got)
		}
	}
}
