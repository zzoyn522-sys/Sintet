package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
)

const portalService = "org.freedesktop.portal.Desktop"
const portalObject = dbus.ObjectPath("/org/freedesktop/portal/desktop")
const screenshotIF = "org.freedesktop.portal.Screenshot"

var colorPickCounter atomic.Uint64

func hasColorPortal(ctx context.Context, c *dbus.Conn) bool {
	var v dbus.Variant
	if c == nil || c.Object(portalService, portalObject).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, screenshotIF, "version").Store(&v) != nil {
		return false
	}
	version, ok := v.Value().(uint32)
	return ok && version >= 2
}
func portalHex(rgb []float64) (string, error) {
	if len(rgb) != 3 {
		return "", errors.New("Неверный ответ палитры")
	}
	var b [3]uint8
	for i, n := range rgb {
		if math.IsNaN(n) || n < 0 || n > 1 {
			return "", errors.New("Неверный цвет от портала")
		}
		b[i] = uint8(math.Round(n * 255))
	}
	return fmt.Sprintf("#%02X%02X%02X", b[0], b[1], b[2]), nil
}
func (a *App) PickScreenColor() (string, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 75*time.Second)
	defer cancel()
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		return "", err
	}
	defer c.Close()
	if !hasColorPortal(ctx, c) {
		return "", errors.New("Среда рабочего стола не предоставляет портальную пипетку")
	}
	token := fmt.Sprintf("sintet_%d", colorPickCounter.Add(1))
	sender := strings.ReplaceAll(strings.TrimPrefix(c.Names()[0], ":"), ".", "_")
	handle := dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + sender + "/" + token)
	// Subscribe before calling the portal so quick selection/cancel cannot be lost.
	sigs := make(chan *dbus.Signal, 8)
	c.Signal(sigs)
	defer c.RemoveSignal(sigs)
	if err = c.AddMatchSignalContext(ctx, dbus.WithMatchSender(portalService), dbus.WithMatchInterface("org.freedesktop.portal.Request"), dbus.WithMatchMember("Response"), dbus.WithMatchPathNamespace(dbus.ObjectPath("/org/freedesktop/portal/desktop/request/"+sender))); err != nil {
		return "", err
	}
	var actual dbus.ObjectPath
	err = c.Object(portalService, portalObject).CallWithContext(ctx, screenshotIF+".PickColor", 0, "", map[string]dbus.Variant{"handle_token": dbus.MakeVariant(token)}).Store(&actual)
	if err != nil {
		return "", err
	}
	if actual.IsValid() {
		handle = actual
	}
	for {
		select {
		case <-ctx.Done():
			_ = c.Object(portalService, handle).Call("org.freedesktop.portal.Request.Close", dbus.FlagNoReplyExpected)
			return "", ctx.Err()
		case sig, ok := <-sigs:
			if !ok {
				return "", errors.New("Портал закрыл соединение")
			}
			if sig == nil || sig.Path != handle || len(sig.Body) != 2 {
				continue
			}
			code, typed := sig.Body[0].(uint32)
			if !typed {
				return "", errors.New("Неверный статус портала")
			}
			if code == 1 {
				return "", errors.New("Отмена выбора цвета")
			}
			if code != 0 {
				return "", errors.New("Пипетка недоступна в этой сессии")
			}
			m, ok := sig.Body[1].(map[string]dbus.Variant)
			if !ok {
				return "", errors.New("Портал не вернул цвет")
			}
			triple := struct{ R, G, B float64 }{}
			v, ok := m["color"]
			if !ok || v.Signature().String() != "(ddd)" || dbus.Store([]interface{}{v.Value()}, &triple) != nil {
				return "", errors.New("Неверный ответ портала")
			}
			return portalHex([]float64{triple.R, triple.G, triple.B})
		}
	}
}
