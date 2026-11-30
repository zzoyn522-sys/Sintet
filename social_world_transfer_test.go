package main

import (
	"context"
	"testing"

	"sintet/internal/identity"
)

func TestWorldAcceptanceRejectsMissingAndStaleConsent(t *testing.T) {
	m := &socialManager{
		client:  identity.New("http://127.0.0.1:3033", ""),
		account: "receiver",
		state: socialState{LobbyProvider: "sintet", socialRemote: socialRemote{
			Room: &socialRoom{Code: "123456", Host: "host"},
		}},
		worldHandoff: worldHandoff{current: &worldTransfer{
			ID: "current-offer", Room: "123456", Phase: "offered", Recipient: "receiver",
		}},
	}
	for _, target := range []string{"", "previous-offer"} {
		if err := m.worldAction(context.Background(), "world-accept", target); err == nil {
			t.Fatalf("accepted stale or missing restart consent for %q", target)
		}
		if m.worldHandoff.cancel != nil {
			t.Fatal("started a world transfer without consent for the current offer")
		}
	}
}
