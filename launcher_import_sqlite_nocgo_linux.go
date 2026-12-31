//go:build linux && !cgo

package main

// The graphical Linux release uses CGO. Tooling-only no-CGO builds can
// continue to read profile.json but must not advertise SQLite metadata.
type importDatabase struct{}

func openImportDatabase(string) (importDatabase, bool)  { return importDatabase{}, false }
func (importDatabase) close()                           {}
func (importDatabase) rows(string, int, int) [][]string { return nil }
