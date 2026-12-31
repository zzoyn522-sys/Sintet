//go:build !windows && !linux

package main

func (a *App) presenceMedia(bool) (*presenceMusic, []byte)            { return nil, nil }
func (a *App) PixMusicPlaying(bool) bool                              { return false }
func (a *App) ProfileCurrentTrack(bool, string) *profileTrack         { return nil }
func (a *App) ProfileAudioSpectrum(bool) []uint32                     { return nil }
