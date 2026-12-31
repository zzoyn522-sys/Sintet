package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const pixChatURL = "https://sintet-pix.zzoyn522.workers.dev/agent-v6"

type PixTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type PixDecision struct {
	Reply string          `json:"reply"`
	Call  json.RawMessage `json:"call,omitempty"`
}

func (c *Client) PixAgent(ctx context.Context, accountID, message string, history []PixTurn, stepsJSON string) (PixDecision, error) {
	var result PixDecision
	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > 500 || len(history) > 4 {
		return result, errors.New("Сообщение для PIX слишком длинное.")
	}
	for _, turn := range history {
		if (turn.Role != "user" && turn.Role != "assistant") || utf8.RuneCountInString(turn.Content) > 500 {
			return result, PixChatUnavailable
		}
	}
	c.mu.Lock()
	if c.credential == nil || c.credential.Account.ID != accountID {
		c.mu.Unlock()
		return result, errors.New("Войди через Sintet ID, чтобы поговорить с PIX.")
	}
	token := c.credential.Token
	c.mu.Unlock()

	body, err := json.Marshal(struct {
		Message string          `json:"message"`
		History []PixTurn       `json:"history"`
		Steps   json.RawMessage `json:"steps"`
	}{message, history, json.RawMessage(stepsJSON)})
	if err != nil || len(body) > 40000 {
		return result, errors.New("Сообщение для PIX слишком длинное.")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pixChatURL, bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := *c.HTTP
	client.Timeout = PixChatTimeout
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return result, pixChatRequestError(err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusUnauthorized, http.StatusGone:
		return result, PixChatSession
	case http.StatusForbidden:
		return result, PixChatTesterDenied
	case http.StatusTooManyRequests:
		return result, PixChatRateLimited
	case http.StatusOK:
		if json.NewDecoder(io.LimitReader(response.Body, 8192)).Decode(&result) == nil {
			return result, nil
		}
	}
	return result, errors.New("PIX сейчас недоступен. Попробуй ещё раз.")
}

const (
	pixTesterChatURL = "https://sintet-pix.zzoyn522.workers.dev/tester-chat"
	PixChatTimeout   = 36 * time.Second
)

// PixChatError holds a public category only; do not attach response bodies or transport errors.
type PixChatError string

func (e PixChatError) Error() string { return string(e) }

const (
	PixChatSession          PixChatError = "pix_chat_session"
	PixChatTesterDenied     PixChatError = "pix_chat_tester_denied"
	PixChatRateLimited      PixChatError = "pix_chat_rate_limited"
	PixChatTimedOut         PixChatError = "pix_chat_timeout"
	PixChatUnavailable      PixChatError = "pix_chat_unavailable"
	PixChatRateCheck        PixChatError = "pix_chat_rate_check"
	PixChatSessionCheck     PixChatError = "pix_chat_session_check"
	PixChatEntitlementCheck PixChatError = "pix_chat_entitlement_check"
	PixChatModelBackend     PixChatError = "pix_chat_model_backend"
	PixChatModelOutput      PixChatError = "pix_chat_model_output"
)

func pixChatRequestError(err error) PixChatError {
	var timeout net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeout) && timeout.Timeout() {
		return PixChatTimedOut
	}
	return PixChatUnavailable
}

// Only typed stage hints from the dedicated worker may influence a 5xx error.
// Never forward request metadata, response bodies or unknown server strings to the UI.
func pixChatServerError(response *http.Response) PixChatError {
	fallback := PixChatUnavailable
	if response.StatusCode == http.StatusGatewayTimeout {
		fallback = PixChatTimedOut
	}
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		return fallback
	}
	const maxErrorSize = 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, maxErrorSize+1))
	if err != nil || len(data) > maxErrorSize {
		return fallback
	}
	var payload struct {
		Stage string
	}
	if json.Unmarshal(data, &payload) != nil {
		return fallback
	}
	switch payload.Stage {
	case "rate_limit":
		return PixChatRateCheck
	case "identity_session":
		return PixChatSessionCheck
	case "identity_entitlement":
		return PixChatEntitlementCheck
	case "model_backend":
		return PixChatModelBackend
	case "model_timeout":
		return PixChatTimedOut
	case "model_output":
		return PixChatModelOutput
	default:
		return fallback
	}
}

// PixChat uses the server-side tester gate and returns text alone.
func (c *Client) PixChat(ctx context.Context, accountID, message string) (string, error) {
	message = strings.TrimSpace(message)
	if !utf8.ValidString(message) || message == "" || utf8.RuneCountInString(message) > 500 {
		return "", PixChatUnavailable
	}
	c.mu.Lock()
	if c.credential == nil || c.credential.Account.ID != accountID || accountID == "" {
		c.mu.Unlock()
		return "", PixChatSession
	}
	token := c.credential.Token
	generation := c.generation
	c.mu.Unlock()

	body, err := json.Marshal(struct {
		Message string `json:"message"`
	}{message})
	if err != nil {
		return "", PixChatUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pixTesterChatURL, bytes.NewReader(body))
	if err != nil {
		return "", PixChatUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	client := *c.HTTP
	client.Timeout = PixChatTimeout
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return "", pixChatRequestError(err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusGone:
		return "", PixChatSession
	case http.StatusForbidden:
		return "", PixChatTesterDenied
	case http.StatusTooManyRequests:
		return "", PixChatRateLimited
	case http.StatusRequestTimeout:
		return "", PixChatTimedOut
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return "", pixChatServerError(response)
	default:
		return "", PixChatUnavailable
	}
	const maxReplySize = 8192
	data, err := io.ReadAll(io.LimitReader(response.Body, maxReplySize+1))
	if err != nil {
		return "", pixChatRequestError(err)
	}
	if len(data) > maxReplySize {
		return "", PixChatUnavailable
	}
	var result struct {
		Reply string `json:"reply"`
	}
	if json.Unmarshal(data, &result) != nil {
		return "", PixChatUnavailable
	}
	text := strings.TrimSpace(result.Reply)
	if text == "" {
		return "", PixChatUnavailable
	}
	c.mu.Lock()
	sameAccount := c.credential != nil && c.credential.Account.ID == accountID &&
		c.credential.Token == token && c.generation == generation
	c.mu.Unlock()
	if !sameAccount {
		return "", PixChatSession
	}
	return text, nil
}
