//go:build linux && !cgo

package main

import (
	"context"
	"errors"
	"sintet/internal/sldcfg"
)

func nativeThemeAvailable() bool { return false }
func nativeThemeScreens(context.Context, sldcfg.Package) ([]byte, error) {
	return nil, errors.New("Для предпросмотра нужен WebKitGTK или Chromium")
}
