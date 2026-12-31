package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"sintet/internal/serverdirectory"
	"sintet/internal/workshop"
)

func (a *App) TrendsServers() (serverdirectory.Listing, error) {
	listing, err := serverdirectory.Fetch(context.Background())
	if err != nil {
		return listing, err
	}
	offline := make(map[string]bool)
	for _, server := range listing.Servers {
		if server.Cracked != nil && *server.Cracked {
			offline[strings.ToLower(server.Address)] = true
		}
	}
	a.mu.Lock()
	a.trendsOffline, a.trendsDirectoryAt = offline, listing.GeneratedAt
	a.mu.Unlock()
	return listing, nil
}

// checkServerLogin is called with authMu held, before using the active account.
func (a *App) checkServerLogin(address string) error {
	if a.profiles != nil {
		if slot := a.profiles.find(a.profiles.active); slot != nil && slot.Provider == "microsoft" {
			return nil
		}
	}
	a.mu.RLock()
	allowsOffline := time.Since(a.trendsDirectoryAt) < 12*time.Minute && a.trendsOffline[strings.ToLower(strings.TrimSpace(address))]
	a.mu.RUnlock()
	if allowsOffline {
		return nil
	}
	return errors.New("Для этого сервера выбери аккаунт Microsoft с Minecraft Java или сервер с отметкой «Без лицензии»")
}

func (a *App) TrendsReleaseHistory(provider, id string) ([]workshop.ReleaseRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.workshop.Client.ReleaseHistory(ctx, provider, id)
}
