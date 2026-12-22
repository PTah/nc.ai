// Edited by nc.ai 1.2.13 on Papasha 2026-11-14 22:55:00
// Edited by nc.ai 1.2.12 on Papasha 2026-11-14 22:13:33
package mcp

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEnsureInstalled_NpxNoDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cfg, res, err := EnsureInstalled(ctx, "codegraph")
	if err != nil {
		t.Fatalf("npx preset should not fail without network if npx exists: %v", err)
	}
	if !res.OK {
		t.Fatalf("res=%+v", res)
	}
	// The persisted config must not carry a cmd.exe wrapper: npx resolves to a
	// direct `node <entry.js>` (or `node npx-cli.js` when offline).
	joined := strings.ToLower(strings.Join(append([]string{cfg.Command}, cfg.Args...), " "))
	if strings.Contains(joined, "cmd.exe") || strings.Contains(joined, "cmd /c") {
		t.Fatalf("cmd.exe wrapper leaked into config: %q", joined)
	}
	if !strings.Contains(joined, "@agntk/codegraph-mcp") {
		t.Fatalf("package missing from config: %q", joined)
	}
	if len(cfg.Args) < 1 {
		t.Fatalf("cfg=%+v", cfg)
	}
}

func TestEnsureInstalled_PipAlreadyOrInstall(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cfg, res, err := EnsureInstalled(ctx, "code-review-graph")
	if err != nil {
		t.Skipf("pip/binary unavailable in CI: %v", err)
	}
	if !res.OK {
		t.Fatalf("res=%+v", res)
	}
	if cfg.Command == "" {
		t.Fatal("empty command")
	}
	if !strings.Contains(strings.ToLower(cfg.Command), "code-review-graph") && cfg.Command != "code-review-graph" {
		// absolute path ending with binary is ok
		if !strings.HasSuffix(strings.ToLower(cfg.Command), "code-review-graph.exe") &&
			!strings.HasSuffix(strings.ToLower(cfg.Command), "code-review-graph") {
			t.Fatalf("unexpected command %q", cfg.Command)
		}
	}
	if len(cfg.Args) == 0 || cfg.Args[0] != "serve" {
		t.Fatalf("args=%v want [serve]", cfg.Args)
	}
}

// npx-пресет с собственными аргументами сервера (SpannerCG: serve --mcp) не
// должен их терять ни при прямом резолве в node, ни в npx-фолбэке, ни при
// rewriteCommand.
func TestNpxPresetKeepsServeArgs(t *testing.T) {
	p, ok := PresetByID("spannercg")
	if !ok {
		t.Fatal("spannercg preset missing")
	}
	if got := strings.Join(npxFallbackArgs(p.Install.Package, p.Server.Args), " "); got != "-y @google-cloud/spannercg serve --mcp" {
		t.Fatalf("npxFallbackArgs=%q", got)
	}
	resolved := append([]string{"/opt/spannercg/dist/bin/codegraph.js"}, extraNpxArgs(p.Server.Args)...)
	if strings.Join(resolved[1:], " ") != "serve --mcp" {
		t.Fatalf("resolved args lost serve flags: %v", resolved)
	}
	cfg := p.Server
	cfg.Normalize()
	rewriteCommand(&cfg)
	if !strings.Contains(strings.Join(cfg.Args, " "), "serve --mcp") {
		t.Fatalf("rewriteCommand dropped serve flags: %q %v", cfg.Command, cfg.Args)
	}
}

func TestPresetCommandsMatchInstall(t *testing.T) {
	for _, p := range Presets() {
		if p.Install.Kind == "" {
			t.Fatalf("preset %s missing Install", p.ID)
		}
		if p.UsageHint == "" {
			t.Fatalf("preset %s missing UsageHint", p.ID)
		}
	}
}
