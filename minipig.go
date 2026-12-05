package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"sintet/internal/identity"
)

func (a *App) MinipigStatus(accountID string) (identity.MinipigReward, error) {
	return a.minipigReward(http.MethodGet, accountID)
}

func (a *App) ClaimMinipig(accountID string) (identity.MinipigReward, error) {
	return a.minipigReward(http.MethodPost, accountID)
}

func (a *App) minipigReward(method, accountID string) (identity.MinipigReward, error) {
	client := a.activeUpdateClient()
	if client == nil {
		return identity.MinipigReward{}, errors.New("войдите через Sintet ID")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	reward, err := client.Minipig(ctx, method, accountID)
	if a.activeUpdateClient() != client {
		return identity.MinipigReward{}, errors.New("аккаунт изменился")
	}
	return reward, err
}
