package workshop

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// PrepareWorldForHost переносит встроенное состояние прежнего владельца одиночного мира в данные игроков.
// по UUID получателя загружается его уже существующее состояние.
func PrepareWorldForHost(world, priorHost string) error {
	id, err := uuid.Parse(priorHost)
	if err != nil {
		return errors.New("не удалось проверить UUID предыдущего хоста")
	}
	file := filepath.Join(world, "level.dat")
	data, fields, err := readWorldMetadata(file)
	if err != nil {
		return err
	}
	player, exists := fields["Player"]
	if !exists {
		return nil
	}
	if player.kind != 10 || player.start < 9 {
		return errWorldMetadata
	}
	current := worldNBT{data: data, pos: player.start}
	found := false
	for !current.invalid {
		kind := byte(current.number(1))
		if kind == 0 {
			break
		}
		name, start := current.name(), current.pos
		current.skip(kind, 3)
		if name == "UUID" {
			if found || kind != 11 || current.pos-start != 20 || !bytes.Equal(data[start+4:current.pos], id[:]) {
				return errors.New("сохранение игрока не совпадает с профилем предыдущего хоста")
			}
			found = true
		}
	}
	if !found || current.invalid || current.pos != player.end {
		return errors.New("не удалось проверить инвентарь предыдущего хоста")
	}
	players := filepath.Join(world, "playerdata")
	if err := os.MkdirAll(players, 0700); err != nil {
		return err
	}
	if err := writeWorldMetadata(filepath.Join(players, id.String()+".dat"), []byte{10, 0, 0}, data[player.start:player.end]); err != nil {
		return err
	}
	clean := [][]byte{data[:player.start-9], data[player.end:]}
	if err := writeWorldMetadata(file, clean...); err != nil {
		return err
	}
	previous := filepath.Join(world, "level.dat_old")
	if _, err := os.Lstat(previous); err == nil {
		return writeWorldMetadata(previous, clean...)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
