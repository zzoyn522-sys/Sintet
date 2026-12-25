package identity

import (
	"context"
	"errors"
	"net/http"
	"time"
)

const pixFreeReservationPath = "/api/launcher/free-reservation"

var errPixFreeUnavailable = errors.New("pix_free_unavailable")

// PixFreeReservation is a reservation only, never a PIX entitlement.
type PixFreeReservation struct {
	Reserved      bool       `json:"reserved"`
	StartsAt      *time.Time `json:"startsAt"`
	EndsAt        *time.Time `json:"endsAt"`
	AccessGranted bool       `json:"accessGranted"`
}

func (c *Client) ClaimPixFree(ctx context.Context, accountID string, ageConfirmed, termsAccepted bool) (PixFreeReservation, error) {
	if !ageConfirmed || !termsAccepted {
		return PixFreeReservation{}, errPixFreeUnavailable
	}
	body := struct {
		AgeConfirmed  bool `json:"ageConfirmed"`
		TermsAccepted bool `json:"termsAccepted"`
	}{ageConfirmed, termsAccepted}
	return c.pixFreeReservation(ctx, accountID, http.MethodPost, body)
}

// PixFreeStatus reads the current account's reservation without claiming it.
func (c *Client) PixFreeStatus(ctx context.Context, accountID string) (PixFreeReservation, error) {
	return c.pixFreeReservation(ctx, accountID, http.MethodGet, nil)
}

func (c *Client) pixFreeReservation(ctx context.Context, accountID, method string, body any) (PixFreeReservation, error) {
	c.mu.Lock()
	if accountID == "" || c.credential == nil || c.credential.Account.ID != accountID {
		c.mu.Unlock()
		return PixFreeReservation{}, PixChatSession
	}
	token, generation := c.credential.Token, c.generation
	c.mu.Unlock()

	// Require an explicit reservation state and false access grant. GET may confirm
	// no reservation, but POST must confirm that the user's reservation exists.
	var response struct {
		Reserved      *bool      `json:"reserved"`
		StartsAt      *time.Time `json:"startsAt"`
		EndsAt        *time.Time `json:"endsAt"`
		AccessGranted *bool      `json:"accessGranted"`
	}
	if err := c.requestOnce(ctx, method, pixFreeReservationPath, token, body, &response); err != nil {
		return PixFreeReservation{}, errPixFreeUnavailable
	}
	if response.Reserved == nil || response.AccessGranted == nil || *response.AccessGranted ||
		(method == http.MethodPost && !*response.Reserved) ||
		(!*response.Reserved && response.StartsAt != nil) ||
		(response.StartsAt == nil) != (response.EndsAt == nil) ||
		(response.StartsAt != nil && !response.EndsAt.After(*response.StartsAt)) {
		return PixFreeReservation{}, errPixFreeUnavailable
	}
	c.mu.Lock()
	sameAccount := c.credential != nil && c.credential.Account.ID == accountID &&
		c.credential.Token == token && c.generation == generation
	c.mu.Unlock()
	if !sameAccount {
		return PixFreeReservation{}, PixChatSession
	}
	return PixFreeReservation{Reserved: *response.Reserved, StartsAt: response.StartsAt, EndsAt: response.EndsAt, AccessGranted: false}, nil
}
