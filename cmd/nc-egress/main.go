// Command nc-egress — Remote LLM Egress daemon (Ubuntu VPS).
//
// Аутентифицированный HTTP CONNECT-прокси с allowlist хостов провайдеров.
// TLS к API завершает клиент NotCursor на локальном ПК: на VPS не видно
// API keys и тел промптов (режим A, docs/TZ.md §3.3).
//
// Пример:
//
//	nc-egress -listen 10.8.0.1:7788 -token "$NC_EGRESS_TOKEN"
//	nc-egress -listen 0.0.0.0:7788 -token-file /etc/nc-egress/token -extra api.my-router.example
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"notcursor.ai/app/internal/egress"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:7788", "address to bind (use VPN IP in production)")
	token := flag.String("token", "", "shared Bearer token (or env NC_EGRESS_TOKEN)")
	tokenFile := flag.String("token-file", "", "path to file with token (trimmed)")
	extra := flag.String("extra", "", "extra allowlisted hosts, comma-separated")
	flag.Parse()

	tok := strings.TrimSpace(*token)
	if tok == "" {
		tok = strings.TrimSpace(os.Getenv("NC_EGRESS_TOKEN"))
	}
	if tok == "" && strings.TrimSpace(*tokenFile) != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "token-file: %v\n", err)
			os.Exit(2)
		}
		tok = strings.TrimSpace(string(b))
	}
	if tok == "" {
		fmt.Fprintln(os.Stderr, "token required: -token, -token-file or NC_EGRESS_TOKEN")
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &egress.Server{
		ListenAddr: *listen,
		Token:      tok,
		ExtraHosts: *extra,
		Log:        log.New(os.Stdout, "", log.LstdFlags),
	}
	if err := srv.ListenAndServe(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "nc-egress: %v\n", err)
		os.Exit(1)
	}
}
