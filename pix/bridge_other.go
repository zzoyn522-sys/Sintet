//go:build !windows

package pix

import "os"

type Bridge struct{}

func (p *Bridge) SetViewport(loadDLL func() (string, *os.File, error), sequence, x, y, size int, enabled, visible, reduced bool) bool {
	return false
}

func (p *Bridge) Input(dx, dy int, react bool) {}

func (p *Bridge) Look(x, y int) {}

func (p *Bridge) Deform(xx, xy, yy int) {}

func (p *Bridge) Play(name string) {}

func (p *Bridge) Close() {}
