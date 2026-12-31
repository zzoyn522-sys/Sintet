package main

import (
	"testing"
	"time"
)

func TestDirectSignalBudgetCoversHostPollingAndICEGathering(t *testing.T) {
	budgets := directLobbyBudgets()
	// Reproduce the observed 5s gathering on each side, worst-case 6s idle
	// host polling interval, and 3s for HTTP round trips without wall-clock sleeps.
	observedPath := 5*time.Second + 6*time.Second + 5*time.Second + 3*time.Second
	if budgets[0].signaling < observedPath {
		t.Fatalf("first attempt expires before answer: budget=%v observed=%v", budgets[0].signaling, observedPath)
	}
	// The repeat can survive one extra poll interval, but neither budget should
	// exceed the answerer's 45s timeout or change the separate tunnel timers.
	if budgets[1].signaling < observedPath+6*time.Second || budgets[1].signaling >= 45*time.Second {
		t.Fatalf("retry signal budget %v is outside safe bounds", budgets[1].signaling)
	}
	if budgets[0].tunnel != 8*time.Second || budgets[1].tunnel != 13*time.Second {
		t.Fatal("signal fix changed the actual tunnel deadline")
	}
	if budgets[1].signaling != directRetrySignalBudget {
		t.Fatal("TURN-unavailable direct fallback uses a different signal budget")
	}
}
