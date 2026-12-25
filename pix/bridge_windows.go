//go:build windows

package pix

import (
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Bridge struct {
	mu                                      sync.Mutex
	handle                                  windows.Handle
	file                                    *os.File
	stop, place, input, state, look, deform uintptr
	sequence                                int
	closed                                  bool
}

func (p *Bridge) start(loadDLL func() (string, *os.File, error)) bool {
	path, file, err := loadDLL()
	if err != nil {
		return false
	}
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		file.Close()
		return false
	}
	started := false
	defer func() {
		if !started {
			windows.FreeLibrary(handle)
			file.Close()
		}
	}()
	symbols := map[string]*uintptr{"SintetPixStop": &p.stop, "SintetPixPlace": &p.place, "SintetPixInput": &p.input}
	for name, target := range symbols {
		*target, err = windows.GetProcAddress(handle, name)
		if err != nil {
			return false
		}
	}
	start, err := windows.GetProcAddress(handle, "SintetPixStart")
	if err != nil {
		return false
	}
	result, _, _ := syscall.SyscallN(start)
	if result == 0 {
		return false
	}
	p.state, _ = windows.GetProcAddress(handle, "SintetPixState")
	p.look, _ = windows.GetProcAddress(handle, "SintetPixLook")
	p.deform, _ = windows.GetProcAddress(handle, "SintetPixDeform")
	p.handle, p.file = handle, file
	started = true
	return true
}

func (p *Bridge) SetViewport(loadDLL func() (string, *os.File, error), sequence, x, y, size int, enabled, visible, reduced bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return false
	}
	if sequence < p.sequence {
		return true
	}
	p.sequence = sequence
	if p.handle == 0 && (!enabled || !p.start(loadDLL)) {
		return !enabled
	}
	var show, still uintptr
	if enabled && visible {
		show = 1
	}
	if reduced {
		still = 1
	}
	syscall.SyscallN(p.place, uintptr(x), uintptr(y), uintptr(size), show, still)
	return true
}

func (p *Bridge) Input(dx, dy int, react bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == 0 {
		return
	}
	var reaction uintptr
	if react {
		reaction = 1
	}
	syscall.SyscallN(p.input, uintptr(dx), uintptr(dy), reaction)
}

func (p *Bridge) Look(x, y int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != 0 && p.look != 0 {
		syscall.SyscallN(p.look, uintptr(x), uintptr(y))
	}
}

func (p *Bridge) Deform(xx, xy, yy int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != 0 && p.deform != 0 {
		syscall.SyscallN(p.deform, uintptr(xx), uintptr(xy), uintptr(yy))
	}
}

func (p *Bridge) Play(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == 0 || p.state == 0 || len(name) > 128 {
		return
	}
	ptr, err := syscall.BytePtrFromString(name)
	if err == nil {
		syscall.SyscallN(p.state, uintptr(unsafe.Pointer(ptr)))
		runtime.KeepAlive(ptr)
	}
}

func (p *Bridge) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	if p.handle == 0 {
		return
	}
	syscall.SyscallN(p.stop)
	windows.FreeLibrary(p.handle)
	p.file.Close()
	p.handle = 0
}
