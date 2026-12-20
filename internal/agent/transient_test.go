// Created by nc.ai 1.3.4 on Papasha 2026-12-20 14:03:57
package agent

import (
	"context"
	"errors"
	"testing"

	"notcursor.ai/app/internal/llm"
)

// Сервер (или CDN) закрыл HTTP/2-соединение кадром GOAWAY посреди ответа — это
// обрыв, который надо повторить, а не отказ провайдера.
func TestGoAwayIsTransient(t *testing.T) {
	err := errors.New(`stream read: обрыв после 20 с тишины (строк получено: 4): ` +
		`http2: server sent GOAWAY and closed the connection; LastStreamID=53, ErrCode=NO_ERROR, debug=""`)
	if !isTransientError(err) {
		t.Fatalf("GOAWAY посреди потока должен считаться временной сетевой ошибкой: %v", err)
	}
}

func TestChatRetriesAfterGoAway(t *testing.T) {
	p := &fakeProvider{errs: []error{errors.New(
		"stream read: обрыв после 20 с тишины (строк получено: 4): http2: server sent GOAWAY and closed the connection; LastStreamID=53, ErrCode=NO_ERROR, debug=\"\"")}}
	r := &Runner{Provider: p, RetryBackoff: 1}
	var events []Event
	resp, _, err := r.chat(context.Background(), &llm.ChatRequest{}, func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if resp == nil || p.calls != 2 {
		t.Fatalf("calls=%d, want 2 (повтор после GOAWAY)", p.calls)
	}
	retried := false
	for _, e := range events {
		if e.Type == "reconnect" {
			retried = true
		}
	}
	if !retried {
		t.Fatalf("ожидали событие reconnect, получено: %v", events)
	}
}
