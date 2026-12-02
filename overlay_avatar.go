package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"sintet/internal/identity"
)

func (a *App) overlayBuildIcon(icon string) (preset, pixels string) {
	if name, start, end := workshopPresetIcon(icon); name != "" {
		return name, overlayPresetArtwork(name, start, end)
	}
	if name := customBuildIconName(icon); name != "" {
		file, err := os.Open(filepath.Join(a.profiles.root, "BuildIcons", name))
		if err == nil {
			defer file.Close()
			const maxIconBytes = 64 << 10
			data, err := io.ReadAll(io.LimitReader(file, maxIconBytes+1))
			if err == nil && len(data) <= maxIconBytes {
				if rgba, err := overlayAvatarPNG(data, false); err == nil {
					return "grass", rgba
				}
			}
		}
	}
	return "grass", ""
}

func overlayPresetArtwork(name, start, end string) string {
	file, err := assets.Open("frontend/assets/build-icons/" + name + ".png")
	if err != nil {
		return ""
	}
	defer file.Close()
	art, err := png.Decode(file)
	if err != nil {
		return ""
	}
	from, _ := hex.DecodeString(start)
	to, _ := hex.DecodeString(end)
	const size = 36
	const diagonal = 2 * (size - 1)
	bounds := image.Rect(0, 0, size, size)
	background, foreground := image.NewNRGBA(bounds), image.NewNRGBA(bounds)
	artBounds := art.Bounds()
	for y := range size {
		for x := range size {
			position := x + y
			gradient := color.NRGBA{A: 255}
			gradient.R = byte((int(from[0])*(diagonal-position) + int(to[0])*position) / diagonal)
			gradient.G = byte((int(from[1])*(diagonal-position) + int(to[1])*position) / diagonal)
			gradient.B = byte((int(from[2])*(diagonal-position) + int(to[2])*position) / diagonal)
			background.SetNRGBA(x, y, gradient)
			foreground.Set(x, y, art.At(artBounds.Min.X+x*artBounds.Dx()/size, artBounds.Min.Y+y*artBounds.Dy()/size))
		}
	}
	draw.Draw(background, bounds, foreground, image.Point{}, draw.Over)
	return hex.EncodeToString(background.Pix)
}

// Only a small RGBA image crosses into the game process, never a session token.
func (a *App) overlayAvatar(account *identity.Account) string {
	target, parseErr := url.Parse(account.Skin.URL)
	if parseErr == nil && target.Hostname() == "textures.minecraft.net" && target.Scheme == "http" {
		target.Scheme = "https"
	}
	if parseErr == nil && target.Scheme == "https" && target.User == nil {
		client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		if response, err := client.Get(target.String()); err == nil {
			data, readErr := io.ReadAll(io.LimitReader(response.Body, (512<<10)+1))
			response.Body.Close()
			if response.StatusCode == http.StatusOK && readErr == nil && len(data) <= 512<<10 {
				if rgba, err := overlayAvatarPNG(data, true); err == nil {
					return rgba
				}
			}
		}
	}
	if data, _, err := a.avatarBytes(account.AvatarURL); err == nil {
		if rgba, err := overlayAvatarPNG(data, false); err == nil {
			return rgba
		}
	}
	return ""
}

func overlayAvatarPNG(data []byte, skin bool) (string, error) {
	return overlayPNG(data, skin, 36)
}

func overlayPNG(data []byte, skin bool, size int) (string, error) {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 512 || config.Height > 512 {
		return "", fmt.Errorf("invalid overlay image")
	}
	if skin && (config.Width != 64 || config.Height != 32 && config.Height != 64) {
		return "", fmt.Errorf("invalid skin dimensions")
	}
	source, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	if skin {
		head := image.NewNRGBA(image.Rect(0, 0, 8, 8))
		draw.Draw(head, head.Bounds(), source, image.Pt(8, 8), draw.Src)
		draw.Draw(head, head.Bounds(), source, image.Pt(40, 8), draw.Over)
		source = head
	}
	output := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			output.Set(x, y, source.At(x*source.Bounds().Dx()/size, y*source.Bounds().Dy()/size))
		}
	}
	return hex.EncodeToString(output.Pix), nil
}
