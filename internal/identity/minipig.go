package identity

import (
	"context"
	"errors"
)

const minipigPath = "/api/launcher/minipig"

type MinipigReward struct {
	Claimed bool `json:"claimed"`
	Awarded bool `json:"awarded"`
}

func (c *Client) Minipig(ctx context.Context, method, accountID string) (MinipigReward, error) {
	c.mu.Lock()
	if c.credential == nil || c.credential.Account.ID != accountID {
		c.mu.Unlock()
		return MinipigReward{}, errors.New("аккаунт изменился")
	}
	token := c.credential.Token
	c.mu.Unlock()

	var reward MinipigReward
	err := c.request(ctx, method, minipigPath, token, nil, &reward)
	return reward, err
}
