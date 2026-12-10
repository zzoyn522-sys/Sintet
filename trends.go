package main

import (
	"context"

	"sintet/internal/serverdirectory"
)

func (a *App) TrendsServers() (serverdirectory.Listing, error) {
	return serverdirectory.Fetch(context.Background())
}
