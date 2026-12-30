package main

import (
	"context"
	"sintet/internal/identity"
	"time"
)

// ClaimPixFree бронирует годовое предложение через сервис входа с проверенной сессией.
// PIX не включает и не меняет правило доступа только для тестеров.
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

// PixFreeStatus смотрит статус годового предложения для вошедшего аккаунта Sintet ID.
// не бронирует его, не включает PIX и не даёт к нему доступ.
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
