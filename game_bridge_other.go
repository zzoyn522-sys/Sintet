//go:build !windows && !linux

package main

func (a *App) prepareJavaBridge() (string, error) { return "", nil }