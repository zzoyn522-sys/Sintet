package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"html"
	"image/png"
	"sync/atomic"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const sniIF = "org.kde.StatusNotifierItem"
const watcherIF = "org.kde.StatusNotifierWatcher"
const menuIF = "com.canonical.dbusmenu"
const notifIF = "org.freedesktop.Notifications"
const itemPath = dbus.ObjectPath("/StatusNotifierItem")
const menuPath = dbus.ObjectPath("/MenuBar")

//go:embed installer/resources/Sintet.png
var linuxTrayPNG []byte

type trayPixmap struct {
	W, H int32
	Data []byte
}

func trayPixmaps() []trayPixmap {
	im, e := png.Decode(bytes.NewReader(linuxTrayPNG))
	if e != nil {
		return []trayPixmap{}
	}
	out := []trayPixmap{}
	b := im.Bounds()
	for _, s := range []int{22, 32, 64} {
		dat := make([]byte, s*s*4)
		for y := 0; y < s; y++ {
			for x := 0; x < s; x++ {
				r, g, bl, a := im.At(b.Min.X+x*b.Dx()/s, b.Min.Y+y*b.Dy()/s).RGBA()
				binary.BigEndian.PutUint32(dat[(y*s+x)*4:], uint32(a>>8)<<24|uint32(r>>8)<<16|uint32(g>>8)<<8|uint32(bl>>8))
			}
		}
		out = append(out, trayPixmap{int32(s), int32(s), dat})
	}
	return out
}

type launcherTray struct {
	conn    *dbus.Conn
	run     func(string)
	present atomic.Bool
	notice  atomic.Uint32
	stop    context.CancelFunc
	done    chan struct{}
}

func (t *launcherTray) available() bool { return t != nil && t.present.Load() }
func (t *launcherTray) close() {
	if t != nil {
		t.stop()
		<-t.done
	}
}
func (t *launcherTray) notify(title, body string) {
	if t == nil || t.conn == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(t.conn.Context(), 2*time.Second)
		defer cancel()
		var id uint32
		if e := t.conn.Object(notifIF, "/org/freedesktop/Notifications").CallWithContext(ctx, notifIF+".Notify", 0, "Sintet", uint32(0), "sintet", title, html.EscapeString(body), []string{"default", "Открыть"}, map[string]dbus.Variant{}, int32(8000)).Store(&id); e == nil {
			t.notice.Store(id)
		}
	}()
}

type sniMethods struct{ t *launcherTray }

func (s *sniMethods) Activate(x, y int32) *dbus.Error                    { go s.t.run("open"); return nil }
func (s *sniMethods) SecondaryActivate(x, y int32) *dbus.Error           { return s.Activate(x, y) }
func (s *sniMethods) ContextMenu(x, y int32) *dbus.Error                 { return s.Activate(x, y) }
func (s *sniMethods) Scroll(delta int32, orientation string) *dbus.Error { return nil }

type dbMenu struct{ t *launcherTray }
type menuLayout struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}
type menuGroup struct {
	ID    int32
	Props map[string]dbus.Variant
}

var trayLabels = []string{"", "Открыть Sintet", "Папка игры", "Выйти"}
var trayActions = []string{"", "open", "folder", "quit"}

func menuFields(id int32, keys []string) map[string]dbus.Variant {
	all := map[string]dbus.Variant{"enabled": dbus.MakeVariant(true), "visible": dbus.MakeVariant(true)}
	if id == 0 {
		all["children-display"] = dbus.MakeVariant("submenu")
	} else if id > 0 && int(id) < len(trayLabels) {
		all["label"] = dbus.MakeVariant(trayLabels[id])
	}
	if len(keys) == 0 {
		return all
	}
	v := map[string]dbus.Variant{}
	for _, k := range keys {
		if x, ok := all[k]; ok {
			v[k] = x
		}
	}
	return v
}
func (m *dbMenu) GetLayout(id, depth int32, keys []string) (uint32, menuLayout, *dbus.Error) {
	l := menuLayout{id, menuFields(id, keys), []dbus.Variant{}}
	if id < 0 || int(id) >= len(trayLabels) {
		return 0, l, dbus.NewError(menuIF+".Error", []interface{}{"Unknown item"})
	}
	if id == 0 && depth != 0 {
		for n := 1; n < len(trayLabels); n++ {
			i := int32(n)
			l.Children = append(l.Children, dbus.MakeVariant(menuLayout{i, menuFields(i, keys), []dbus.Variant{}}))
		}
	}
	return 1, l, nil
}
func (m *dbMenu) GetGroupProperties(ids []int32, keys []string) ([]menuGroup, *dbus.Error) {
	if len(ids) == 0 {
		ids = []int32{0, 1, 2, 3}
	}
	out := []menuGroup{}
	for _, id := range ids {
		if id >= 0 && int(id) < len(trayLabels) {
			out = append(out, menuGroup{id, menuFields(id, keys)})
		}
	}
	return out, nil
}
func (m *dbMenu) GetProperty(id int32, k string) (dbus.Variant, *dbus.Error) {
	if v, ok := menuFields(id, nil)[k]; ok {
		return v, nil
	}
	return dbus.MakeVariant(""), dbus.NewError(menuIF+".Error", []interface{}{"Unknown property"})
}
func (m *dbMenu) Event(id int32, event string, data dbus.Variant, stamp uint32) *dbus.Error {
	if event == "clicked" && id > 0 && int(id) < len(trayActions) {
		go m.t.run(trayActions[id])
	}
	return nil
}

type dbMenuEvent struct {
	ID    int32
	Event string
	Data  dbus.Variant
	Stamp uint32
}

func (m *dbMenu) EventGroup(events []dbMenuEvent) ([]int32, *dbus.Error) {
	for _, e := range events {
		m.Event(e.ID, e.Event, e.Data, e.Stamp)
	}
	return []int32{}, nil
}
func (m *dbMenu) AboutToShow(id int32) (bool, *dbus.Error) { return false, nil }
func (m *dbMenu) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return []int32{}, []int32{}, nil
}

func exportTray(conn *dbus.Conn, path dbus.ObjectPath, name string, methods interface{}, fields map[string]interface{}) error {
	if e := conn.Export(methods, path, name); e != nil {
		return e
	}
	set := map[string]*prop.Prop{}
	for k, v := range fields {
		set[k] = &prop.Prop{Value: v, Emit: prop.EmitConst}
	}
	props, e := prop.Export(conn, path, prop.Map{name: set})
	if e != nil {
		return e
	}
	nd := &introspect.Node{Name: string(path), Interfaces: []introspect.Interface{prop.IntrospectData, {Name: name, Methods: introspect.Methods(methods), Properties: props.Introspection(name)}}}
	return conn.Export(introspect.NewIntrospectable(nd), path, "org.freedesktop.DBus.Introspectable")
}
func newLauncherTray(run func(string)) (*launcherTray, error) {
	conn, e := dbus.ConnectSessionBus()
	if e != nil {
		return nil, nil
	} // headless or bus disabled, keep window visible
	ctx, cancel := context.WithCancel(context.Background())
	t := &launcherTray{conn: conn, run: run, stop: cancel, done: make(chan struct{})}
	pix := trayPixmaps()
	props := map[string]interface{}{"Category": "ApplicationStatus", "Id": "sintet-launcher", "Title": "Sintet Launcher", "Status": "Active", "WindowId": uint32(0), "IconName": "", "IconPixmap": pix, "OverlayIconName": "", "OverlayIconPixmap": []trayPixmap{}, "AttentionIconName": "", "AttentionIconPixmap": []trayPixmap{}, "AttentionMovieName": "", "ToolTip": struct {
		Icon        string
		Pix         []trayPixmap
		Title, Body string
	}{"", pix, "Sintet Launcher", ""}, "ItemIsMenu": false, "Menu": menuPath}
	if e = exportTray(conn, itemPath, sniIF, &sniMethods{t}, props); e == nil {
		e = exportTray(conn, menuPath, menuIF, &dbMenu{t}, map[string]interface{}{"Version": uint32(3), "TextDirection": "ltr", "Status": "normal", "IconThemePath": []string{}})
	}
	if e != nil {
		cancel()
		conn.Close()
		return nil, e
	}
	sig := make(chan *dbus.Signal, 8)
	conn.Signal(sig)
	deadline, stop := context.WithTimeout(ctx, time.Second)
	_ = conn.AddMatchSignalContext(deadline, dbus.WithMatchSender(notifIF), dbus.WithMatchInterface(notifIF), dbus.WithMatchMember("ActionInvoked"))
	stop()
	owner := ""
	check := func() {
		deadline, done := context.WithTimeout(ctx, time.Second)
		defer done()
		var current string
		var v dbus.Variant
		ok := false
		watch := conn.Object(watcherIF, "/StatusNotifierWatcher")
		if conn.BusObject().CallWithContext(deadline, "org.freedesktop.DBus.GetNameOwner", 0, watcherIF).Store(&current) == nil && watch.CallWithContext(deadline, "org.freedesktop.DBus.Properties.Get", 0, watcherIF, "IsStatusNotifierHostRegistered").Store(&v) == nil {
			hosted, _ := v.Value().(bool)
			if hosted {
				ok = t.available() && current == owner
				if !ok {
					ok = watch.CallWithContext(deadline, watcherIF+".RegisterStatusNotifierItem", 0, string(itemPath)).Err == nil
				}
			}
		}
		owner = current
		if was := t.present.Swap(ok); was && !ok {
			go run("recover")
		}
	}
	check()
	go func() {
		defer close(t.done)
		defer func() {
			if t.present.Swap(false) && ctx.Err() == nil {
				go run("recover")
			}
		}()
		defer conn.Close()
		defer conn.RemoveSignal(sig)
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-conn.Context().Done():
				if t.present.Swap(false) {
					go run("recover")
				}
				return
			case <-ticker.C:
				check()
			case s, ok := <-sig:
				if !ok {
					return
				}
				if s != nil && s.Name == notifIF+".ActionInvoked" && len(s.Body) >= 2 {
					if id, _ := s.Body[0].(uint32); id != 0 && id == t.notice.Load() && s.Body[1] == "default" {
						go run("open")
					}
				}
			}
		}
	}()
	return t, nil
}
