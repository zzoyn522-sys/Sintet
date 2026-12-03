package workshop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

func validateOptimizationJars(ctx context.Context, target Target, stage string, additions map[string]Installed) error {
	if len(additions) == 0 {
		return nil
	}
	folder := filepath.Join(target.Directory, "mods")
	local, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	before := make(map[string]rangeMod, len(local))
	provided, added := map[string][]string{}, map[string][]string{}
	for _, item := range local {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !item.Type().IsRegular() || !safeFilename(item.Name()) {
			continue
		}
		meta, err := rangeMetadata(filepath.Join(folder, item.Name()), target.Loader)
		if err != nil {
			continue
		}
		before[item.Name()] = meta
		for id, versions := range meta.ids {
			provided[id] = append(provided[id], versions...)
		}
	}
	files := make([]string, 0, len(additions))
	for _, mod := range additions {
		files = append(files, mod.Filename)
	}
	sort.Strings(files)
	incoming := make(map[string]rangeMod, len(additions))
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		metadata, err := rangeMetadata(filepath.Join(stage, file), target.Loader)
		if err != nil || len(metadata.primary) == 0 {
			// Quilt also ships native quilt.mod.json, while this parser only reads
			// Fabric metadata. Keep Quilt's catalog and checksum checks in that case.
			if err == nil && target.Loader == "quilt" {
				continue
			}
			return fmt.Errorf("не удалось проверить метаданные мода %s", file)
		}
		incoming[file] = metadata
		for id, versions := range metadata.ids {
			added[id] = append(added[id], versions...)
			provided[id] = append(provided[id], versions...)
		}
	}
	for _, file := range files {
		meta, ok := incoming[file]
		if !ok {
			continue
		}
		if !matchesAll(target.Game, meta.game) {
			return fmt.Errorf("%s: JAR не подходит для Minecraft %s", file, target.Game)
		}
		loaderID := map[string]string{"fabric": "fabricloader", "quilt": "quilt_loader", "forge": "forge", "neoforge": "neoforge"}[target.Loader]
		if target.LoaderVersion != "" && !matchesAll(target.LoaderVersion, meta.runtime[loaderID]) {
			return fmt.Errorf("%s: JAR не подходит для загрузчика %s", file, target.LoaderVersion)
		}
		for id, rules := range meta.deps {
			if !satisfiesVersions(provided[id], rules) {
				return fmt.Errorf("%s: требуется совместимая версия %s", file, id)
			}
		}
		if err := incompatibleOptimizationMod(meta, file, provided); err != nil {
			return err
		}
	}
	for file, meta := range before {
		if err := incompatibleOptimizationMod(meta, file, added); err != nil {
			return err
		}
	}
	return nil
}

func incompatibleOptimizationMod(mod rangeMod, filename string, versions map[string][]string) error {
	for id, restrictions := range mod.breaks {
		for _, rule := range restrictions {
			if slices.ContainsFunc(versions[id], rule.match) {
				return fmt.Errorf("%s несовместим с модом %s", strings.TrimSuffix(filename, ".jar"), id)
			}
		}
	}
	return nil
}
