package main

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// Wait for the old Wails single-instance lock to disappear before starting the
// replacement. No shell, external helper, or user-controlled program path.
func startImportRelaunch() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.Command(exe, "--sintet-import-relaunch", strconv.Itoa(os.Getpid()))
	if err = child.Start(); err != nil {
		return err
	}
	return child.Process.Release()
}

func runImportRelaunch(arg string) {
	pid, err := strconv.Atoi(arg)
	if err != nil || pid <= 1 || pid == os.Getpid() {
		return
	}
	fd, err := unix.PidfdOpen(pid, 0)
	if err == nil {
		defer unix.Close(fd)
		deadline := time.Now().Add(30 * time.Second)
		wait := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		for {
			d := time.Until(deadline)
			if d <= 0 {
				return
			}
			n, e := unix.Poll(wait, int(d.Milliseconds())+1)
			if errors.Is(e, unix.EINTR) {
				continue
			}
			if e != nil || n == 0 || wait[0].Revents&(unix.POLLHUP|unix.POLLIN) == 0 {
				return
			}
			break
		}
	} else if !errors.Is(err, unix.ESRCH) {
		return
	}
	exe, e := os.Executable()
	if e != nil {
		return
	}
	child := exec.Command(exe, "--sintet-skip-update")
	if child.Start() == nil {
		_ = child.Process.Release()
	}
}
