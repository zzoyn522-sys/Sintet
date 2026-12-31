package sldcfg

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
	"image/png"
)

// Keep GIF frames and playback timing intact. Never trust a filename for the type.
func MascotExtension(data []byte) (string, error) {
	bad := errors.New("Выбери корректный PNG или GIF до 8 МБ и 2048 × 2048 пикселей.")
	if len(data) == 0 || len(data) > MaxMascot {
		return "", bad
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !fitsImage(cfg, 2048) {
		return "", bad
	}
	switch format {
	case "png":
		if _, err := png.Decode(bytes.NewReader(data)); err == nil {
			return ".png", nil
		}
	case "gif":
		if !boundedGIF(data, cfg) {
			return "", bad
		}
		if _, err := gif.DecodeAll(bytes.NewReader(data)); err == nil {
			return ".gif", nil
		}
	}
	return "", bad
}

// Check the frame budget before DecodeAll allocates a palette image per frame.
func boundedGIF(data []byte, cfg image.Config) bool {
	skipPalette := func(packed byte) int {
		if packed&0x80 == 0 {
			return 0
		}
		return 3 << ((packed & 7) + 1)
	}
	if len(data) < 13 {
		return false
	}
	frames := 0
	for pos := 13 + skipPalette(data[10]); pos < len(data); {
		switch data[pos] {
		case 0x3b:
			return pos+1 == len(data) && frames > 0
		case 0x21: // extension and label
			pos += 2
		case 0x2c: // image descriptor, optional color table and LZW code size
			frames++
			if pos+10 > len(data) || frames > 600 || int64(frames)*int64(cfg.Width)*int64(cfg.Height) > 64<<20 {
				return false
			}
			pos += 11 + skipPalette(data[pos+9])
		default:
			return false
		}
		for {
			if pos >= len(data) {
				return false
			}
			size := int(data[pos])
			pos += 1 + size
			if size == 0 {
				break
			}
		}
	}
	return false
}
