package main

import (
	"context"
	"slices"

	"sintet/internal/identity"
)

func (a *App) PixAgent(accountID, message string, history []identity.PixTurn, stepsJSON string) (identity.PixDecision, error) {
	client := a.activeUpdateClient()
	if client == nil || a.social == nil {
		return identity.PixDecision{}, identity.PixChatSession
	}
	profile := a.social.snapshot().LobbyProfile
	if profile == nil || profile.ID != accountID || !slices.Contains(profile.Badges, "tester") {
		return identity.PixDecision{}, identity.PixChatTesterDenied
	}
	ctx, cancel := context.WithTimeout(context.Background(), identity.PixChatTimeout)
	defer cancel()
	decision, err := client.PixAgent(ctx, accountID, message, history, stepsJSON)
	if client != a.activeUpdateClient() {
		return identity.PixDecision{}, identity.PixChatSession
	}
	return decision, err
}

// PixChat отправляет только одно сообщение пользователя и не вызывает мост агента.
func (a *App) PixChat(accountID, message string) (string, error) {
	client := a.activeUpdateClient()
	if client == nil {
		return "", identity.PixChatSession
	}
	ctx, cancel := context.WithTimeout(context.Background(), identity.PixChatTimeout)
	defer cancel()
	reply, err := client.PixChat(ctx, accountID, message)
	if a.activeUpdateClient() != client {
		return "", identity.PixChatSession
	}
	return reply, err
}
