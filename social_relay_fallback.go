package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// The guest gathers ICE before posting its offer; an idle host then polls,
	// gathers its answer, and posts it. The first deadline must cover all three.
	directSignalBudget      = 20 * time.Second
	directRetrySignalBudget = 30 * time.Second
)

func directLobbyBudgets() [2]struct{ signaling, tunnel time.Duration } {
	return [2]struct{ signaling, tunnel time.Duration }{
		{directSignalBudget, 8 * time.Second},
		{directRetrySignalBudget, 13 * time.Second},
	}
}

func runRelayFallback(ctx context.Context, directErr error, relay, directRetry func() error, relayUnavailable func(error) bool, log func(error)) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if directErr != nil {
		log(fmt.Errorf("P2P direct attempt before relay: %w", directErr))
	}
	err := relay()
	if err == nil || ctx.Err() != nil || errors.Is(err, context.Canceled) || !relayUnavailable(err) {
		return err
	}
	log(fmt.Errorf("P2P relay credentials unavailable; retrying direct: %w", err))
	return directRetry()
}
