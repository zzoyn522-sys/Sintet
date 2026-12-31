package main

import (
	"context"
	"sintet/internal/identity"
	"time"
)

// ClaimPixFree reserves the annual offer via the authenticated identity service;
// it does not activate PIX or change its tester-only access rules.
func (a *App) ClaimPixFree(accountID string, ageConfirmed, termsAccepted bool) (identity.PixFreeReservation, error) {
	client := a.activeUpdateClient()
	if client == nil {
		return identity.PixFreeReservation{}, identity.PixChatSession
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	reservation, err := client.ClaimPixFree(ctx, accountID, ageConfirmed, termsAccepted)
	if a.activeUpdateClient() != client {
		return identity.PixFreeReservation{}, identity.PixChatSession
	}
	return reservation, err
}

// PixFreeStatus reads the authenticated Sintet ID's annual offer status without
// reserving, activating, or granting access to PIX.
func (a *App) PixFreeStatus(accountID string) (identity.PixFreeReservation, error) {
	client := a.activeUpdateClient()
	if client == nil {
		return identity.PixFreeReservation{}, identity.PixChatSession
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	reservation, err := client.PixFreeStatus(ctx, accountID)
	if a.activeUpdateClient() != client {
		return identity.PixFreeReservation{}, identity.PixChatSession
	}
	return reservation, err
}
