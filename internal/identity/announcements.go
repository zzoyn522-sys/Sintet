package identity

import (
	"context"
	"errors"
	"net/http"
)

type AnnouncementAuthor struct {
	Username  string   `json:"username"`
	AvatarURL string   `json:"avatarUrl"`
	Badges    []string `json:"badges"`
}

type Announcement struct {
	ID           string             `json:"id"`
	Author       AnnouncementAuthor `json:"author"`
	Title        string             `json:"title"`
	Body         string             `json:"body"`
	Presentation string             `json:"presentation"`
	CreatedAt    string             `json:"created_at"`
}

// Announcements reads the website feed using the active launcher session.
func (c *Client) Announcements(ctx context.Context, accountID string) ([]Announcement, error) {
	c.mu.Lock()
	session := c.credential
	if session == nil || session.Account.ID != accountID {
		c.mu.Unlock()
		return nil, errors.New("аккаунт изменился")
	}
	token := session.Token
	c.mu.Unlock()

	var feed struct {
		Items []Announcement `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, "/api/launcher/announcements", token, nil, &feed)
	return feed.Items, err
}
