package identity

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// Retain compatibility with builds without cgo and systems with only the CLI.
func secretToolKey(id, value string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tool := func(action string, args ...string) *exec.Cmd {
		args = append(args, "application", "sintet", "key-id", id)
		return exec.CommandContext(ctx, "secret-tool", append([]string{action}, args...)...)
	}

	if value != "" {
		cmd := tool("store", "--label=Sintet ID")
		cmd.Stdin = strings.NewReader(value)
		err := cmd.Run()
		if errors.Is(err, exec.ErrNotFound) {
			return "", errKeyringMissing
		}
		if err != nil {
			return "", errKeyringLocked
		}
		return "", nil
	}
	raw, err := tool("lookup").Output()
	if errors.Is(err, exec.ErrNotFound) {
		return "", errKeyringMissing
	}
	if err != nil {
		return "", errKeyringLocked
	}
	return strings.TrimSpace(string(raw)), nil
}
