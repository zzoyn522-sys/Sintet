package identity

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var worldTransferRoute = regexp.MustCompile(`^/api/world-transfer(?:(?:\?room=[0-9]{6}|\?worlds=1)|/(?:world/)?[a-f0-9-]{36}/(?:manifest|block/[a-f0-9]{64}))?$`)

func (c *Client) WorldTransferRequest(ctx context.Context, method, path string, body io.Reader) (io.ReadCloser, error) {
	if !worldTransferRoute.MatchString(path) {
		return nil, errors.New("недопустимый адрес передачи мира")
	}
	c.mu.Lock()
	if c.credential == nil {
		c.mu.Unlock()
		return nil, errors.New("войдите через Sintet ID")
	}
	token := c.credential.Token
	base := c.ServiceBase
	if base == "" {
		base = c.base
	}
	c.mu.Unlock()
	// Keep ownership of an upload file with the caller. net/http closes
	// request bodies that implement io.ReadCloser, including *os.File.
	if _, closes := body.(io.Closer); closes {
		body = struct{ io.Reader }{body}
	}
	request, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/octet-stream")
	client := *c.HTTP
	client.Timeout = 75 * time.Second
	result, err := client.Do(request)
	if err != nil {
		return nil, errors.New("потеряно соединение с сервисом передачи миров")
	}
	if result.StatusCode != http.StatusOK {
		defer result.Body.Close()
		var problem struct{ Error string }
		if json.NewDecoder(io.LimitReader(result.Body, 4096)).Decode(&problem) == nil && problem.Error != "" {
			return nil, errors.New(problem.Error)
		}
		return nil, errors.New("сервис передачи миров недоступен")
	}
	return result.Body, nil
}
