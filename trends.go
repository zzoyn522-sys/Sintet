package main

import (
	"context"
	"time"

	"sintet/internal/serverdirectory"
	"sintet/internal/workshop"
)

func (a *App) TrendsServers() (serverdirectory.Listing, error) {
	return serverdirectory.Fetch(context.Background())
}

func (a *App) TrendsReleaseHistory(provider, id string) ([]workshop.ReleaseRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.workshop.Client.ReleaseHistory(ctx, provider, id)
}
