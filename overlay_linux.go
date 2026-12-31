package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sintet/internal/accountfiles"
	"sintet/internal/launcher"
	"sintet/internal/sldcfg"
)

// Preview uses the real ImGui renderer in its own short-lived GL process.
// The request stream uses local pipes only; account, game and media services are not started.
const linuxPreviewDefaultWidth = 704
const linuxPreviewMaxWidth = 1920

// Use stable 16:9 buckets; resizing a settings pane by one pixel cannot
// create a new worker every frame. Never allocate a caller-specified size.
func linuxPreviewWidth(requested int) int {
	for _, width := range []int{704, 960, 1280, 1600, linuxPreviewMaxWidth} {
		if requested <= width {
			return width
		}
	}
	return linuxPreviewMaxWidth
}

// Capture only the first few KB of helper diagnostics; dynamically linked
// dependencies may fail before the helper can write READY.
type linuxPreviewLog struct{ data []byte }

func (l *linuxPreviewLog) Write(p []byte) (int, error) {
	n := len(p)
	if room := 4096 - len(l.data); room > 0 {
		l.data = append(l.data, p[:min(room, n)]...)
	}
	return n, nil
}

type overlayBridge struct {
	cmd            *exec.Cmd
	in             io.WriteCloser
	out            io.ReadCloser
	seq            uint64
	font, language string
	style          string
	width, height  int
}

func (b *overlayBridge) close() {
	if b == nil || b.cmd == nil {
		return
	}
	b.in.Close()
	if b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
	}
	b.out.Close()
	_ = b.cmd.Wait()
}

func (b *overlayBridge) timeout(d time.Duration) *time.Timer {
	return time.AfterFunc(d, func() { _ = b.cmd.Process.Kill() })
}

func (a *App) watchOverlay(ctx context.Context) {
	<-ctx.Done()
	a.overlayMu.Lock()
	defer a.overlayMu.Unlock()
	a.overlay.close()
	a.overlay = nil
}

func overlayHelperEnv(style, font, language string) []string {
	// Only desktop/graphics/runtime variables; never propagate Minecraft/IPC secrets.
	allowed := map[string]bool{"HOME": true, "PATH": true, "XDG_RUNTIME_DIR": true, "XDG_DATA_HOME": true, "XDG_CONFIG_HOME": true,
		"XDG_SESSION_TYPE": true, "DISPLAY": true, "WAYLAND_DISPLAY": true, "XAUTHORITY": true, "LANG": true, "LC_ALL": true,
		"LIBGL_ALWAYS_SOFTWARE": true, "MESA_LOADER_DRIVER_OVERRIDE": true, "__GLX_VENDOR_LIBRARY_NAME": true, "DRI_PRIME": true}
	out := []string{}
	for _, v := range os.Environ() {
		k, _, _ := strings.Cut(v, "=")
		if allowed[k] {
			out = append(out, v)
		}
	}
	return append(out, "SINTET_OVERLAY_APPEARANCE="+style, "SINTET_OVERLAY_FONT="+font, "SINTET_OVERLAY_LANGUAGE="+language)
}
func openLinuxPreview(style, font, language string, width int) (*overlayBridge, error) {
	width = linuxPreviewWidth(width)
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "sintet-overlay-preview"))
	cmd.Env = append(overlayHelperEnv(style, font, language), "SINTET_PREVIEW_WIDTH="+strconv.Itoa(width))
	var diagnostic linuxPreviewLog
	cmd.Stderr = &diagnostic
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		return nil, fmt.Errorf("Не удалось запустить модуль предпросмотра: %w", err)
	}
	b := &overlayBridge{cmd: cmd, in: in, out: out, font: font, language: language, style: style, width: width, height: width * 9 / 16}
	timer := b.timeout(6 * time.Second)
	var ready [6]byte
	_, err = io.ReadFull(out, ready[:])
	timer.Stop()
	if err != nil || string(ready[:]) != "READY\n" {
		b.close()
		if strings.Contains(string(diagnostic.data), "libglfw.so.3") {
			return nil, errors.New("Не найдена libglfw.so.3. Установите пакет libglfw3 для предпросмотра оверлея.")
		}
		return nil, errors.New("Не удалось создать OpenGL-контекст предпросмотра (нужен OpenGL 3.2)")
	}
	return b, nil
}
func (a *App) PreviewOverlay(style sldcfg.OverlayAppearance, accent string, mode int) error {
	if mode < 0 || mode > 3 {
		return errors.New("Неверный режим предпросмотра")
	}
	if mode == 3 {
		a.overlayMu.Lock()
		defer a.overlayMu.Unlock()
		a.overlay.close()
		a.overlay = nil
		return nil
	}
	if !style.Valid() {
		return errors.New("Проверь параметры оформления оверлея")
	}
	raw := style.RendererSettings(accent)
	if len(raw) > 240 || strings.ContainsAny(raw, "\r\n\x00") {
		return errors.New("Некорректные параметры предпросмотра")
	}
	a.mu.RLock()
	settings := a.settings
	a.mu.RUnlock()
	language := launcher.InterfaceLanguage(settings.InterfaceLanguage, launcher.SystemLanguage())
	font := a.overlayFontPath(settings.ApplyOverlayFont)
	a.overlayMu.Lock()
	defer a.overlayMu.Unlock()
	if a.overlay == nil && mode == 0 {
		return nil
	}
	width := linuxPreviewDefaultWidth
	if a.overlay != nil {
		width = a.overlay.width
	}
	if a.overlay != nil && (a.overlay.font != font || a.overlay.language != language) {
		a.overlay.close()
		a.overlay = nil
	}
	if a.overlay == nil {
		b, err := openLinuxPreview(raw, font, language, width)
		if err != nil {
			return err
		}
		a.overlay = b
	}
	timer := a.overlay.timeout(2 * time.Second)
	_, err := io.WriteString(a.overlay.in, "S "+raw+"\n")
	if err == nil {
		a.overlay.style = raw
	}
	timer.Stop()
	if err != nil {
		a.overlay.close()
		a.overlay = nil
	}
	return err
}
func linuxPreviewPointer(e [4]int, width, height int) [4]int {
	// Linux UI can send normalized coordinates (8..12) across a resize.
	// Legacy native-pixel events remain supported (0..4).
	if e[0] >= 8 && e[0] <= 12 {
		e[0] -= 8
		e[1] = (min(max(e[1], 0), 65535)*(width-1) + 32767) / 65535
		e[2] = (min(max(e[2], 0), 65535)*(height-1) + 32767) / 65535
	}
	return e
}

func (a *App) OverlayPreviewInput(events [][4]int) {
	if len(events) > 32 {
		return
	}
	a.overlayMu.Lock()
	defer a.overlayMu.Unlock()
	if a.overlay == nil {
		return
	}
	var lines strings.Builder
	for _, e := range events {
		e = linuxPreviewPointer(e, a.overlay.width, a.overlay.height)
		if e[0] < 0 || e[0] > 4 {
			continue
		}
		fmt.Fprintf(&lines, "E %d %d %d %d\n", e[0], e[1], e[2], e[3])
	}
	timer := a.overlay.timeout(2 * time.Second)
	_, err := io.WriteString(a.overlay.in, lines.String())
	timer.Stop()
	if err != nil {
		a.overlay.close()
		a.overlay = nil
	}
}
func (a *App) serveOverlayPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	a.overlayMu.Lock()
	b := a.overlay
	if b == nil {
		a.overlayMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// Upgrade/downgrade only on explicit bounded size requests. A single
	// reader waits for each frame, so there is no queue of high-res images.
	if requested, e := strconv.Atoi(r.URL.Query().Get("width")); e == nil && requested > 0 {
		width := linuxPreviewWidth(requested)
		if width != b.width {
			style, font, language, seq := b.style, b.font, b.language, b.seq
			b.close()
			a.overlay = nil
			var err error
			b, err = openLinuxPreview(style, font, language, width)
			if err != nil {
				a.overlayMu.Unlock()
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
			b.seq = seq
			a.overlay = b
		}
	}
	timer := b.timeout(3 * time.Second)
	var frame []byte
	_, err := io.WriteString(b.in, "F\n")
	if err == nil {
		frame = make([]byte, b.width*b.height*4)
		_, err = io.ReadFull(b.out, frame)
	}
	timer.Stop()
	if err != nil {
		b.close()
		a.overlay = nil
		a.overlayMu.Unlock()
		http.Error(w, "Overlay preview stopped", http.StatusServiceUnavailable)
		return
	}
	b.seq++
	sequence := b.seq
	width, height := b.width, b.height
	a.overlayMu.Unlock()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("X-Preview-Width", strconv.Itoa(width))
	w.Header().Set("X-Preview-Height", strconv.Itoa(height))
	w.Header().Set("X-Preview-Frame", strconv.FormatUint(sequence, 10))
	_, _ = w.Write(frame)
}

func (a *App) OverlayBuildHash() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	f, err := os.Open(filepath.Join(filepath.Dir(exe), "libsintet-glfw.so"))
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32<<20 {
		return ""
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}
func (a *App) overlayFontPath(enabled bool) string {
	if !enabled {
		return ""
	}
	appearance := a.GetAppearance()
	if appearance.Font == "custom" {
		if !appearanceFontFile.MatchString(appearance.FontFile) {
			return ""
		}
		p := filepath.Join(a.backgroundDir, appearance.FontFile)
		switch strings.ToLower(filepath.Ext(p)) {
		case ".ttf", ".otf":
			if s, e := os.Lstat(p); e == nil && s.Mode().IsRegular() {
				return p
			}
		}
		return ""
	}
	if family := map[string]string{"arial": "Arial", "georgia": "Georgia", "verdana": "Verdana", "calibri": "Calibri", "mono": "monospace", "segoe": "Segoe UI"}[appearance.Font]; family != "" {
		// Fontconfig picks the distribution's installed equivalents (including Flatpak).
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		data, err := exec.CommandContext(ctx, "fc-match", "-f", "%{file}", family).Output()
		p := strings.TrimSpace(string(data))
		if err == nil && filepath.IsAbs(p) {
			ext := strings.ToLower(filepath.Ext(p))
			s, e := os.Stat(p)
			if (ext == ".ttf" || ext == ".otf") && e == nil && s.Mode().IsRegular() {
				return p
			}
		}
		return ""
	}
	data, err := assets.ReadFile("frontend/assets/fonts/Inter-SemiBold.ttf")
	if err != nil || a.profiles == nil {
		return ""
	}
	digest := sha256.Sum256(data)
	p := filepath.Join(a.profiles.root, "components", "fonts", hex.EncodeToString(digest[:]), "Inter-SemiBold.ttf")
	if cached, e := os.ReadFile(p); e == nil && sha256.Sum256(cached) == digest {
		return p
	}
	if accountfiles.Write(p, data) != nil {
		return ""
	}
	return p
}
