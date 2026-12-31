package discordpresence

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func dial(ctx context.Context) (net.Conn, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		dir = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	d := net.Dialer{Timeout: 100 * time.Millisecond}
	for _, base := range []string{dir, filepath.Join(dir, "app/com.discordapp.Discord"), filepath.Join(dir, "snap.discord")} {
		for i := 0; i < 10; i++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			conn, err := d.DialContext(ctx, "unix", filepath.Join(base, fmt.Sprintf("discord-ipc-%d", i)))
			if err == nil {
				return conn, nil
			}
		}
	}
	return nil, errors.New("Discord IPC unavailable")
}
