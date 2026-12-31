//go:build windows

package main

import (
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

var trayGDI32 = windows.NewLazySystemDLL("gdi32.dll")
var trayShcore = windows.NewLazySystemDLL("shcore.dll")
var trayDWM = windows.NewLazySystemDLL("dwmapi.dll")

type trayMenuItem struct {
	action    string
	label     string
	separator bool
}

var trayMenuItems = [...]trayMenuItem{
	{action: "open", label: "Открыть Sintet"},
	{action: "friends", label: "Друзья и лобби"},
	{action: "workshop", label: "Мастерская"},
	{action: "settings", label: "Настройки"},
	{action: "folder", label: "Папка Minecraft", separator: true},
	{action: "logs", label: "Журнал игры"},
	{action: "quit", label: "Выйти", separator: true},
}

var trayLabels = map[string][7]string{
	"en": {"Open Sintet", "Friends and lobby", "Workshop", "Settings", "Minecraft folder", "Game log", "Quit"},
	"uk": {"Відкрити Sintet", "Друзі й лобі", "Майстерня", "Налаштування", "Папка Minecraft", "Журнал гри", "Вийти"},
	"pt": {"Abrir Sintet", "Amigos e sala", "Oficina", "Definições", "Pasta do Minecraft", "Registo do jogo", "Sair"},
	"es": {"Abrir Sintet", "Amigos y sala", "Taller", "Ajustes", "Carpeta de Minecraft", "Registro del juego", "Salir"},
}

func (m *trayMenu) label(index int) string {
	if labels, ok := trayLabels[m.language]; ok {
		return labels[index]
	}
	return trayMenuItems[index].label
}

type trayRect struct{ Left, Top, Right, Bottom int32 }

type trayIconIdentifier struct {
	size uint32
	hwnd uintptr
	id   uint32
	guid windows.GUID
}

type trayPopupParams struct {
	size    uint32
	exclude trayRect
}

type trayMenuInfo struct {
	size, mask, style, maxHeight uint32
	background                   uintptr
	helpID                       uint32
	data                         uintptr
}

type trayMenuItemInfo struct {
	size, mask, kind, state, id uint32
	submenu, checked, unchecked uintptr
	data                        uintptr
	label                       *uint16
	labelLength                 uint32
	bitmap                      uintptr
}

type trayMeasureItem struct {
	kind, control, id, width, height uint32
	data                             uintptr
}

type trayDrawItem struct {
	kind, control, id, action, state uint32
	window, dc                       uintptr
	rect                             trayRect
	data                             uintptr
}

type trayMenu struct {
	language             string
	tracking             bool
	styledWindow         uintptr
	dpi                  int32
	font                 uintptr
	background, selected uintptr
}

func (m *trayMenu) px(value int32) int32 { return (value*m.dpi + 48) / 96 }

func (m *trayMenu) measure(item *trayMeasureItem) bool {
	if item.kind != 1 || item.id == 0 || item.id > uint32(len(trayMenuItems)) {
		return false
	}
	item.width = uint32(m.px(188))
	item.height = uint32(m.px(28))
	if trayMenuItems[item.id-1].separator {
		item.height += uint32(m.px(8))
	}
	return true
}

func (m *trayMenu) styleWindow(owner, popup uintptr) {
	if m.font == 0 || m.background == 0 || m.selected == 0 || popup == 0 || popup == owner || popup == m.styledWindow {
		return
	}
	ownerThread, _, _ := trayUser32.NewProc("GetWindowThreadProcessId").Call(owner, 0)
	popupThread, _, _ := trayUser32.NewProc("GetWindowThreadProcessId").Call(popup, 0)
	if popupThread == 0 || popupThread != ownerThread {
		return
	}
	if supportsRoundedWindow() {
		border := uint32(0x343434)
		trayDWM.NewProc("DwmSetWindowAttribute").Call(popup, 34, uintptr(unsafe.Pointer(&border)), unsafe.Sizeof(border))
		corner := uint32(3) // DWMWCP_ROUNDSMALL
		trayDWM.NewProc("DwmSetWindowAttribute").Call(popup, 33, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))
	}
	m.styledWindow = popup
}

func (m *trayMenu) paint(item *trayDrawItem) bool {
	if item.kind != 1 || item.id == 0 || item.id > uint32(len(trayMenuItems)) {
		return false
	}
	row := trayMenuItems[item.id-1]
	rect := item.rect
	dc := item.dc
	trayUser32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&rect)), m.background)
	if row.separator {
		line := trayRect{rect.Left, rect.Top + m.px(3), rect.Right, rect.Top + m.px(3) + 1}
		trayUser32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&line)), m.selected)
		rect.Top += m.px(8)
	}
	if item.state&1 != 0 {
		trayUser32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&rect)), m.selected)
	}
	saved, _, _ := trayGDI32.NewProc("SaveDC").Call(dc)
	defer trayGDI32.NewProc("RestoreDC").Call(dc, saved)
	trayGDI32.NewProc("SetBkMode").Call(dc, 1)
	trayGDI32.NewProc("SelectObject").Call(dc, m.font)
	trayGDI32.NewProc("SetTextColor").Call(dc, 0xebebeb)
	label, _ := windows.UTF16PtrFromString(m.label(int(item.id) - 1))
	rect.Left += m.px(12)
	rect.Right -= m.px(12)
	trayUser32.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(label)), ^uintptr(0), uintptr(unsafe.Pointer(&rect)), 0x20|0x4|0x800|0x8000)
	return true
}

func (m *trayMenu) show(hwnd uintptr, point trayPoint) string {
	popup, _, _ := trayUser32.NewProc("CreatePopupMenu").Call()
	if popup == 0 {
		return ""
	}
	id := trayIconIdentifier{hwnd: hwnd, id: 1}
	id.size = uint32(unsafe.Sizeof(id))
	var params trayPopupParams
	params.size = uint32(unsafe.Sizeof(params))
	placement, _, _ := trayShell32.NewProc("Shell_NotifyIconGetRect").Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&params.exclude)))
	var paramPtr *trayPopupParams
	if placement == 0 {
		paramPtr = &params
		point = trayPoint{params.exclude.Right, params.exclude.Top}
	}

	coordinates := uintptr(uint32(point.X)) | uintptr(uint32(point.Y))<<32
	monitor, _, _ := trayUser32.NewProc("MonitorFromPoint").Call(coordinates, 2)
	var dpiX, dpiY uint32
	dpiResult, _, _ := trayShcore.NewProc("GetDpiForMonitor").Call(monitor, 0, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY)))
	if dpiResult != 0 || dpiX == 0 {
		dpiX = 96
	}
	*m = trayMenu{dpi: int32(dpiX), language: prelaunchLanguage(filepath.Join(documentsFolder(), "Sintet"))}
	defer func() {
		trayUser32.NewProc("DestroyMenu").Call(popup)
		for _, object := range []uintptr{m.font, m.background, m.selected} {
			if object != 0 {
				trayGDI32.NewProc("DeleteObject").Call(object)
			}
		}
		*m = trayMenu{}
	}()
	font := func(face string, size, weight int32) uintptr {
		name, _ := windows.UTF16PtrFromString(face)
		handle, _, _ := trayGDI32.NewProc("CreateFontW").Call(uintptr(-m.px(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(name)))
		return handle
	}
	m.font = font("Segoe UI", 13, 400)
	m.background, _, _ = trayGDI32.NewProc("CreateSolidBrush").Call(0x1e1e1e)
	m.selected, _, _ = trayGDI32.NewProc("CreateSolidBrush").Call(0x333333)
	ownerDraw := m.font != 0 && m.background != 0 && m.selected != 0
	if ownerDraw {
		info := trayMenuInfo{mask: 0x2, background: m.background}
		info.size = uint32(unsafe.Sizeof(info))
		trayUser32.NewProc("SetMenuInfo").Call(popup, uintptr(unsafe.Pointer(&info)))
	}
	for index := range trayMenuItems {
		label, _ := windows.UTF16PtrFromString(m.label(index))
		info := trayMenuItemInfo{mask: 0x100 | 0x40 | 0x2, id: uint32(index + 1), label: label}
		info.size = uint32(unsafe.Sizeof(info))
		if ownerDraw {
			info.kind = 0x100 // MFT_OWNERDRAW
		}
		ok, _, _ := trayUser32.NewProc("InsertMenuItemW").Call(popup, uintptr(index), 1, uintptr(unsafe.Pointer(&info)))
		if ok == 0 {
			return ""
		}
	}

	// The shell recognizes the native menu while it is tracking the pointer.
	m.tracking = true
	trayUser32.NewProc("SetForegroundWindow").Call(hwnd)
	selected, _, _ := trayUser32.NewProc("TrackPopupMenuEx").Call(popup, 0x100|0x40|0x20|0x8|0x2,
		uintptr(point.X), uintptr(point.Y), hwnd, uintptr(unsafe.Pointer(paramPtr)))
	trayUser32.NewProc("PostMessageW").Call(hwnd, 0, 0, 0)
	if selected == 0 || selected > uintptr(len(trayMenuItems)) {
		return ""
	}
	return trayMenuItems[selected-1].action
}

func trayMessagePoint(value uintptr) trayPoint {
	return trayPoint{int32(int16(value)), int32(int16(value >> 16))}
}
