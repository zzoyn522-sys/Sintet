//go:build !windows && !linux

package launcher

import "errors"

const platformVersion = ""

func availableDiskSpace(string) (uint64, error) { return 0, errors.New("disk probe not supported") }
func platformDiskFull(error) bool               { return false }
