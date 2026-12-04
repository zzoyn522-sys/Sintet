package main

import (
	"context"
	"errors"
	"time"

	"sintet/internal/identity"
)

func (a *App) LauncherAnnouncements(accountID string) ([]identity.Announcement, error) {
	client := a.activeUpdateClient()
	if client == nil {
		return nil, errors.New("войдите через Sintet ID")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	items, err := client.Announcements(ctx, accountID)
	if a.activeUpdateClient() != client {
		return nil, errors.New("аккаунт изменился")
	}
	return items, err
}
