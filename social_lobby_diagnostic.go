package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type lobbyExchangeDiagnostic struct {
	stage  string
	status int
	cause  error
}

func (e lobbyExchangeDiagnostic) Error() string {
	return "lobby status exchange failed (" + e.label() + ")"
}
func (e lobbyExchangeDiagnostic) Unwrap() error { return e.cause }
func (e lobbyExchangeDiagnostic) label() string {
	switch e.stage {
	case "transport", "decode":
		return e.stage
	case "http":
		switch e.status {
		case 400, 401, 403, 405, 410, 429, 500, 502, 503, 504:
			return fmt.Sprintf("http status=%d", e.status)
		default:
			return "http status=other"
		}
	default:
		return "unknown"
	}
}

type lobbyPollDiagnostic struct {
	last time.Time
}

func (d *lobbyPollDiagnostic) record(now time.Time, err error) (string, bool) {
	var detail lobbyExchangeDiagnostic
	if !errors.As(err, &detail) || errors.Is(err, context.Canceled) {
		return "", false
	}
	if !d.last.IsZero() && now.Sub(d.last) < 30*time.Second {
		return "", false
	}
	d.last = now
	return detail.label(), true
}
