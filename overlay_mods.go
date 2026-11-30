package main

import (
	"context"
	"slices"
	"strings"

	"sintet/internal/workshop"
)

func overlayModsCatalog(ctx context.Context, directory string) ([]byte, error) {
	mods, err := workshop.ScanContext(ctx, directory, "mods")
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(mods, func(a, b workshop.LocalItem) int {
		if a.Enabled != b.Enabled {
			if a.Enabled {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	var catalog strings.Builder
	catalog.WriteString("mods-v1\n")
	for _, mod := range mods {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if catalog.Len() >= 7<<20 {
			catalog.WriteString("more\n")
			break
		}
		if mod.Enabled {
			catalog.WriteString("1")
		} else {
			catalog.WriteString("0")
		}
		for _, field := range []string{mod.Name, mod.Version, mod.Authors, mod.Loader, mod.Filename, mod.Description} {
			catalog.WriteByte('\t')
			runes := []rune(strings.Join(strings.Fields(strings.ToValidUTF8(field, "")), " "))
			catalog.WriteString(string(runes[:min(200, len(runes))]))
		}
		if data, err := workshop.Icon(directory, "mods", mod.Filename); err == nil {
			if icon, err := overlayPNG(data, false, 24); err == nil {
				catalog.WriteByte('\t')
				catalog.WriteString(icon)
			}
		}
		catalog.WriteByte('\n')
	}
	return []byte(catalog.String()), nil
}
