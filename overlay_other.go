//go:build !windows

package main

import (
	"fmt"
	"io"
	"os"
)

func lockOverlayDLL(_ string) (string, *os.File, error) {
	return "", nil, fmt.Errorf("оверлей пока доступен только в Windows")
}

func (a *App) prepareGameOverlay(_ string) (string, io.Closer, error) { return "", nil, nil }
