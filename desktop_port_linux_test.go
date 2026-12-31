package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"sintet/internal/sldcfg"
)

func TestLinuxAutostartOwnershipAndQuoting(t *testing.T) {
	config := t.TempDir()
	p := filepath.Join(config, "autostart", "sintet-launcher.desktop")
	exe := "/tmp/space and 50% x/Sintet;$x"
	if e := writeLinuxAutostart(config, exe, true); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || !strings.Contains(string(b), "50%%") || !strings.Contains(string(b), linuxAutostartMark) || !strings.Contains(string(b), " --startup\n") {
		t.Fatalf("desktop entry %q %v", b, e)
	}
	if e = writeLinuxAutostart(config, exe, false); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("managed entry remains")
	}
	if e = os.WriteFile(p, []byte("mine"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, enable := range []bool{true, false} {
		if writeLinuxAutostart(config, exe, enable) == nil {
			t.Fatal("overwrote user entry")
		}
	}
	if _, e = linuxDesktopExec("/tmp/x\nName=bad"); e == nil {
		t.Fatal("injected desktop key")
	}
	if _, e = linuxDesktopExec("relative"); e == nil {
		t.Fatal("relative path accepted")
	}
}
func TestLinuxPortalColor(t *testing.T) {
	got, e := portalHex([]float64{0.2, 0.5, 1})
	if e != nil || got != "#3380FF" {
		t.Fatal(got, e)
	}
	if _, e = portalHex([]float64{0, math.NaN(), 0}); e == nil {
		t.Fatal("invalid channel accepted")
	}
	var rgb struct{ R, G, B float64 }
	v := dbus.MakeVariant(struct{ R, G, B float64 }{.2, .5, 1})
	if v.Signature().String() != "(ddd)" || dbus.Store([]interface{}{v.Value()}, &rgb) != nil || rgb.B != 1 {
		t.Fatal("D-Bus (ddd) decoding")
	}
}
func TestLinuxTrayProtocol(t *testing.T) {
	var nilTray *launcherTray
	if nilTray.available() {
		t.Fatal("absent tray")
	}
	pix := trayPixmaps()
	if len(pix) == 0 {
		t.Fatal("missing icon")
	}
	for _, p := range pix {
		if len(p.Data) != int(p.W*p.H*4) {
			t.Fatal(p.W, p.H)
		}
	}
	ui := make(chan string, 1)
	m := dbMenu{&launcherTray{run: func(k string) { ui <- k }}}
	_, tree, e := m.GetLayout(0, -1, nil)
	if e != nil || len(tree.Children) != 3 || dbus.SignatureOf(tree).String() != "(ia{sv}av)" {
		t.Fatal(tree, e)
	}
	if e = m.Event(1, "clicked", dbus.MakeVariant(0), 0); e != nil {
		t.Fatal(e)
	}
	select {
	case v := <-ui:
		if v != "open" {
			t.Fatal(v)
		}
	case <-time.After(time.Second):
		t.Fatal("no activation")
	}
}
func TestLinuxThemeSyntheticPreview(t *testing.T) {
	if os.Getenv("SINTET_TEST_THEME_PREVIEWS") != "1" {
		t.Skip("opt-in fixture-only capture, no desktop capture or upload")
	}
	output := os.Getenv("SINTET_TEST_THEME_PREVIEWS_OUTPUT")
	var first []byte
	for index, name := range []string{"sintet-theme-example", "sintet-theme-v1"} {
		t.Run(name, func(t *testing.T) {
			b, e := os.ReadFile("testdata/" + name + ".sldcfg")
			if e != nil {
				t.Fatal(e)
			}
			pk, e := sldcfg.Open(b, sldcfg.TrustedKey())
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
			defer cancel()
			out, e := captureThemePreviews(ctx, pk)
			if e != nil {
				t.Fatal(e)
			}
			if index == 0 {
				first = append([]byte(nil), out...)
			} else if bytes.Equal(first, out) {
				t.Fatal("different theme fixtures produced identical screenshots")
			}
			for _, screen := range themePreviewScreens {
				if len(out) < 4 {
					t.Fatal("truncated")
				}
				n := int(binary.BigEndian.Uint32(out))
				if n <= 0 || n > len(out)-4 {
					t.Fatal(n)
				}
				frame := out[4 : n+4]
				out = out[n+4:]
				cfg, e := jpeg.DecodeConfig(bytes.NewReader(frame))
				if e != nil || cfg.Width != windowWidth || cfg.Height != windowHeight {
					t.Fatal(cfg, e)
				}
				if output != "" {
					if e = os.WriteFile(filepath.Join(output, name+"-"+screen+".jpg"), frame, 0600); e != nil {
						t.Fatal(e)
					}
				}
				t.Logf("%s %s: %dx%d %d bytes SHA-256=%x", name, screen, cfg.Width, cfg.Height, n, sha256.Sum256(frame))
			}
			if len(out) != 0 {
				t.Fatal("trailing frame")
			}
		})
	}
}

// Exercise the actual session-bus objects against an isolated bus, not the user's desktop.
func TestLinuxTrayPrivateDBus(t *testing.T) {
	daemon, e := exec.LookPath("dbus-daemon")
	if e != nil {
		t.Skip("no dbus-daemon")
	}
	dir := t.TempDir()
	addr := "unix:path=" + filepath.Join(dir, "session")
	ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
	defer stop()
	cmd := exec.CommandContext(ctx, daemon, "--session", "--nofork", "--nopidfile", "--address="+addr)
	if e = cmd.Start(); e != nil {
		t.Skip(e)
	}
	defer func() { stop(); _ = cmd.Wait() }()
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", addr)
	var c *dbus.Conn
	for i := 0; i < 50; i++ {
		c, e = dbus.ConnectSessionBus()
		if e == nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	var reg atomic.Value
	if e = c.ExportMethodTable(map[string]interface{}{"RegisterStatusNotifierItem": func(path string) *dbus.Error { reg.Store(path); return nil }}, "/StatusNotifierWatcher", watcherIF); e != nil {
		t.Fatal(e)
	}
	if e = c.ExportMethodTable(map[string]interface{}{"Get": func(i, p string) (dbus.Variant, *dbus.Error) {
		return dbus.MakeVariant(i == watcherIF && p == "IsStatusNotifierHostRegistered"), nil
	}}, "/StatusNotifierWatcher", "org.freedesktop.DBus.Properties"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.RequestName(watcherIF, 0); e != nil {
		t.Fatal(e)
	}
	t2, e := newLauncherTray(func(string) {})
	if e != nil || t2 == nil {
		t.Fatal(e)
	}
	defer t2.close()
	if !t2.available() || reg.Load() != string(itemPath) {
		t.Fatal("SNI registration failed")
	}
	var v dbus.Variant
	if e = c.Object(t2.conn.Names()[0], itemPath).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, sniIF, "Title").Store(&v); e != nil || v.Value() != "Sintet Launcher" {
		t.Fatal(v, e)
	}
}

func TestLinuxThemePublishUnavailable(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	a := &App{}
	if a.LinuxDesktopCapabilities()["themePublish"] || a.PublishPortalTheme(0) == nil {
		t.Fatal("headless session must not permit theme publication")
	}
}

// Mock only: the upload callback is never a network client and no credentials are loaded.
func TestLinuxThemePublicationPreflight(t *testing.T) {
	pack := sldcfg.Package{}
	failed := errors.New("renderer failed")
	sends := 0
	sent := func(b []byte) error { sends++; return nil }
	bad := func(context.Context, sldcfg.Package) ([]byte, error) { return nil, failed }
	if err := captureThemeBeforePublish(context.Background(), pack, bad, sent); !errors.Is(err, failed) || sends != 0 {
		t.Fatal("capture failure invoked publish", err, sends)
	}
	broken := func(context.Context, sldcfg.Package) ([]byte, error) { return []byte{0, 0, 0, 20, 1}, nil }
	if err := captureThemeBeforePublish(context.Background(), pack, broken, sent); err == nil || sends != 0 {
		t.Fatal("invalid packet invoked publish", err, sends)
	}
	var packet bytes.Buffer
	// Clearly synthetic fixtures for testing the framed JPEG protocol, never publication.
	for i := 0; i < 3; i++ {
		im := image.NewRGBA(image.Rect(0, 0, windowWidth, windowHeight))
		for y := 0; y < windowHeight; y++ {
			for x := 0; x < windowWidth; x++ {
				im.SetRGBA(x, y, color.RGBA{uint8(i * 80), uint8(x % 256), uint8(y % 256), 255})
			}
		}
		var b bytes.Buffer
		if err := jpeg.Encode(&b, im, nil); err != nil {
			t.Fatal(err)
		}
		if err := binary.Write(&packet, binary.BigEndian, uint32(b.Len())); err != nil {
			t.Fatal(err)
		}
		packet.Write(b.Bytes())
	}
	expected := packet.Bytes()
	good := func(context.Context, sldcfg.Package) ([]byte, error) { return expected, nil }
	if e := captureThemeBeforePublish(context.Background(), pack, good, func(b []byte) error {
		if !bytes.Equal(expected, b) {
			t.Fatal("changed exact preview packet")
		}
		return sent(b)
	}); e != nil || sends != 1 {
		t.Fatal(e, sends)
	}
	if err := (&App{}).publishPortalThemeNative(0); err == nil {
		t.Fatal("publication without account")
	}
}
