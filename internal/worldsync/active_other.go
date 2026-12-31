//go:build !windows && !linux

package worldsync

import "errors"

func sessionInUse(string) (bool, error) {
	return false, errors.New("проверка открытого мира пока доступна на Windows")
}
