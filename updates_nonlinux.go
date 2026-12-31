//go:build !linux

package main

import "errors"

func (a *App) checkLinuxUpdates() updateView { return updateView{} }
func (a *App) installLinuxUpdate() error     { return errors.New("Linux updates are not available") }
func (a *App) RollbackLinuxUpdate() error    { return errors.New("Linux updates are not available") }

func linuxPackageVersion() string           { return "" }
func linuxReleaseDisplayLabel() string      { return "" }
func (a *App) linuxUpdateState() updateView { return updateView{} }
func (a *App) setLinuxUpdateChannel(string) error {
	return errors.New("Linux updates are not available")
}
func (a *App) returnLinuxToOfficial() error { return errors.New("Linux updates are not available") }
