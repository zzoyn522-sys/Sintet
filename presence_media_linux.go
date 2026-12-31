package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"github.com/godbus/dbus/v5"
	"io"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var linuxPlayer struct {
	sync.Mutex
	updated time.Time
	track   *presenceMusic
	art     string
	cover   []byte
}

func localCover(uri string) []byte {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" || u.Host != "" || !strings.HasPrefix(u.Path, "/") {
		return nil
	}
	info, err := os.Stat(u.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil
	}
	file, err := os.Open(u.Path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil {
		return nil
	}
	return shrinkCover(data, 96)
}
func (a *App) presenceMedia(enabled bool) (*presenceMusic, []byte) {
	if !enabled {
		return nil, nil
	}
	p := &linuxPlayer
	p.Lock()
	defer p.Unlock()
	if time.Since(p.updated) > time.Second {
		p.updated = time.Now()
		p.track = nil
		ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
		defer cancel()
		bus, err := dbus.SessionBus()
		if err != nil {
			return nil, nil
		}
		var names []string
		if bus.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.ListNames", 0).Store(&names) != nil {
			return nil, nil
		}
		for _, name := range names {
			if !strings.HasPrefix(name, "org.mpris.MediaPlayer2.") {
				continue
			}
			var fields map[string]dbus.Variant
			obj := bus.Object(name, "/org/mpris/MediaPlayer2")
			if obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.GetAll", dbus.FlagNoAutoStart, "org.mpris.MediaPlayer2.Player").Store(&fields) != nil || fields["PlaybackStatus"].Value() != "Playing" {
				continue
			}
			meta, _ := fields["Metadata"].Value().(map[string]dbus.Variant)
			title, _ := meta["xesam:title"].Value().(string)
			artists, _ := meta["xesam:artist"].Value().([]string)
			if cleanActivityLabel(title) == "" {
				continue
			}
			p.track = &presenceMusic{Title: cleanActivityLabel(title), Artist: cleanActivityLabel(strings.Join(artists, ", "))}
			art, _ := meta["mpris:artUrl"].Value().(string)
			if strings.HasPrefix(art, "https://") {
				// Downloaded in the background; empty until it arrives.
				p.art, p.cover = art, shrinkCover(remoteMediaCovers.get(art), 96)
			} else if art != p.art {
				p.art = art
				p.cover = localCover(art)
			}
			if len(p.cover) > 0 {
				h := sha256.Sum256(p.cover)
				p.track.Digest = hex.EncodeToString(h[:])
			}
			break
		}
	}
	if p.track == nil {
		return nil, nil
	}
	track := *p.track
	return &track, p.cover
}
func (a *App) PixMusicPlaying(active bool) bool { t, _ := a.presenceMedia(active); return t != nil }
func (a *App) ProfileCurrentTrack(active bool, knownDigest string) *profileTrack {
	if !active {
		return nil
	}
	track, cover := a.presenceMedia(true)
	if track == nil {
		return nil
	}
	result := &profileTrack{presenceMusic: *track}
	if track.Digest != knownDigest && len(cover) > 0 {
		result.Cover = "data:image/png;base64," + base64.StdEncoding.EncodeToString(cover)
		if palette, err := readAvatarGlow(cover); err == nil {
			result.Palette = &palette
		}
	}
	return result
}
