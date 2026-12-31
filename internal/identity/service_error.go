package identity

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type serviceError struct {
	message, method, route string
	action                 string
	elapsed                time.Duration
	cause                  error
	temporary              bool
	statusCode             int
	retryAt                time.Time
}

type serviceCooldown struct {
	until  time.Time
	status int
}

func (e *serviceError) Error() string { return e.message }
func (e *serviceError) Unwrap() error { return e.cause }

func TemporaryServiceError(err error) bool {
	var service *serviceError
	return errors.As(err, &service) && service.temporary
}

// RelayCredentialsUnavailable allows a direct-only fallback, not another credential request.
func RelayCredentialsUnavailable(err error) bool {
	var service *serviceError
	return errors.As(err, &service) && service.temporary && service.statusCode == http.StatusServiceUnavailable &&
		service.method == http.MethodPost && service.route == "/api/social" && service.action == "relay-credentials" &&
		service.retryAt.IsZero()
}

func serviceRetryTime(response *http.Response, now time.Time) time.Time {
	if response.StatusCode != http.StatusTooManyRequests && response.StatusCode != http.StatusServiceUnavailable {
		return time.Time{}
	}
	header := response.Header.Get("Retry-After")
	if seconds, err := strconv.ParseInt(header, 10, 32); err == nil && seconds > 0 {
		return now.Add(time.Duration(seconds) * time.Second)
	}
	if date, err := http.ParseTime(header); err == nil && date.After(now) {
		return date
	}
	if response.StatusCode == http.StatusTooManyRequests {
		return now.Add(time.Minute)
	}
	return time.Time{}
}

func ServiceRetryAt(err error) time.Time {
	var service *serviceError
	if errors.As(err, &service) {
		return service.retryAt
	}
	return time.Time{}
}

// Keep request tokens and query parameters out of diagnostic files.
func ServiceDiagnostic(err error) string {
	var service *serviceError
	if !errors.As(err, &service) {
		return fmt.Sprint(err)
	}
	cause := service.cause
	var request *url.Error
	if errors.As(cause, &request) {
		cause = request.Err
	}
	route, _, _ := strings.Cut(service.route, "?")
	if service.action != "" {
		return fmt.Sprintf("%s [%s %s action=%s elapsed=%dms]: %v", service.message, service.method, route, service.action, service.elapsed.Milliseconds(), cause)
	}
	return fmt.Sprintf("%s [%s %s]: %v", service.message, service.method, route, cause)
}

func safeServiceRetry(method, path string, body any) bool {
	if method == http.MethodGet {
		return true
	}
	if method == http.MethodPost && path == "/api/social" {
		if value, ok := body.(map[string]any); ok {
			return value["action"] == "presence" || value["action"] == "peer-state"
		}
	}
	return false
}

// socialActionLabel returns fixed labels only; never log request data,
// credentials, peer IDs, descriptions, invitation secrets, or unknown input.
func socialActionLabel(method, path string, body any) string {
	if method != http.MethodPost || path != "/api/social" {
		return ""
	}
	if value, ok := body.(map[string]any); ok {
		action, _ := value["action"].(string)
		switch action {
		case "room-join", "room-reconnect", "friend-lobby-join", "discord-join",
			"room-close", "signal", "reject-signal", "peer-state", "peer-leave",
			"relay-credentials", "presence", "invite", "diagnostic":
			return action
		}
	}
	return "other"
}

func (c *Client) request(ctx context.Context, method, path, token string, body any, out any) (requestErr error) {
	if action := socialActionLabel(method, path, body); action != "" {
		started := time.Now()
		defer func() {
			var service *serviceError
			if errors.As(requestErr, &service) {
				// These errors are produced by this request, not shared state.
				service.action = action
				service.elapsed = time.Since(started)
			}
		}()
	}
	retry := safeServiceRetry(method, path, body)
	for attempt := 0; ; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		call, cancel := context.WithCancel(ctx)
		if retry {
			cancel()
			call, cancel = context.WithTimeout(ctx, 8*time.Second)
		}
		err := c.requestOnce(call, method, path, token, body, out)
		cancel()
		if err == nil || !retry || attempt == 1 || !TemporaryServiceError(err) || !ServiceRetryAt(err).IsZero() {
			return err
		}
		timer := time.NewTimer(300 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
