package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLobbyPollDiagnosticSafeAndRateLimited(t *testing.T) {
	now := time.Unix(1000, 0)
	var d lobbyPollDiagnostic
	label, ok := d.record(now, lobbyExchangeDiagnostic{stage: "http", status: 503, cause: errors.New("token")})
	if !ok || label != "http status=503" {
		t.Fatal(label, ok)
	}
	if _, ok := d.record(now.Add(2*time.Second), lobbyExchangeDiagnostic{stage: "transport", cause: errors.New("private")}); ok {
		t.Fatal("rate limit bypass")
	}
	label, ok = d.record(now.Add(30*time.Second), lobbyExchangeDiagnostic{stage: "http", status: 999})
	if !ok || label != "http status=other" {
		t.Fatal(label, ok)
	}
	if _, ok := d.record(now.Add(60*time.Second), lobbyExchangeDiagnostic{stage: "transport", cause: context.Canceled}); ok {
		t.Fatal("cancel logged")
	}
	label, ok = d.record(now.Add(60*time.Second), lobbyExchangeDiagnostic{stage: "decode", cause: errors.New("private")})
	if !ok || label != "decode" {
		t.Fatal(label, ok)
	}
}
