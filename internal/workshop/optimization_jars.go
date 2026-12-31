package workshop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type optimizationDependencyError struct {
	file     string
	id       string
	rules    []modRequirement
	versions []string
}

func (e *optimizationDependencyError) Error() string {
	return fmt.Sprintf("%s: требуется совместимая версия %s", e.file, e.id)
}

func (m *Manager) selectVerifiedOptimization(ctx context.Context, plan Plan, stage string, additions map[string]Installed) (map[string]Installed, []string, error) {
	if err := validateOptimizationJars(ctx, plan.Target, stage, additions); err == nil {
		return additions, nil, nil
	}
	selected := map[string]Installed{}
	var replaced []string
	for _, group := range plan.optimizationGroups {
		trial := make(map[string]Installed, len(selected)+len(group))
		for k, mod := range selected {
			trial[k] = mod
		}
		for _, k := range group {
			if mod, ok := additions[k]; ok {
				trial[k] = mod
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		trial, removed, err := m.completeOptimizationDependencies(ctx, plan.Target, stage, trial)
		if err != nil {
			plan.optimizationReport.Skipped = append(plan.optimizationReport.Skipped, err.Error())
			continue
		}
		selected = trial
		replaced = append(replaced, removed...)
	}
	if len(selected) == 0 && !plan.Optimization.Java {
		return nil, nil, fmt.Errorf("после проверки не осталось совместимых изменений: %w",
			errors.New(strings.Join(plan.optimizationReport.Skipped, "; ")))
	}
	return selected, replaced, nil
}

func (m *Manager) completeOptimizationDependencies(ctx context.Context, target Target, stage string, additions map[string]Installed) (map[string]Installed, []string, error) {
	combined := make(map[string]Installed, len(additions))
	for key, mod := range additions {
		combined[key] = mod
	}
	var removed []string
	for attempt := 0; attempt < 16; attempt++ {
		err := validateOptimizationJarsReplacing(ctx, target, stage, combined, removed)
		if err == nil {
			return combined, removed, nil
		}
		var missing *optimizationDependencyError
		if !errors.As(err, &missing) {
			return nil, nil, err
		}
		m.maintenanceProgress("Подбираю совместимую зависимость "+missing.id+"…", 90)
		more, replacements, err := m.resolveOptimizationDependency(ctx, target, stage, combined, missing)
		if err != nil {
			return nil, nil, err
		}
		for key, mod := range more {
			if existing, ok := combined[key]; ok && existing.Version != mod.Version {
				return nil, nil, fmt.Errorf("зависимость %s требует конфликтующие версии", mod.Name)
			}
			combined[key] = mod
		}
		removed = append(removed, replacements...)
	}
	return nil, nil, errors.New("слишком много обязательных зависимостей оптимизации")
}

func (m *Manager) resolveOptimizationDependency(ctx context.Context, target Target, stage string, additions map[string]Installed, missing *optimizationDependencyError) (map[string]Installed, []string, error) {
	query := strings.ToLower(strings.TrimSpace(missing.id))
	if !safeID.MatchString(query) {
		return nil, nil, errors.New("в JAR указан неверный ID зависимости")
	}
	results, err := m.Client.SearchFiltered(ctx, "modrinth", query, 0, SearchFilters{Kind: "mods", Game: target.Game, Loader: target.Loader})
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось найти зависимость %s: %w", query, err)
	}
	project := exactDependencyProject(results.Items, query)
	if project.ID == "" {
		return nil, nil, fmt.Errorf("не найдена совместимая версия зависимости %s", query)
	}
	replacement, err := m.optimizationDependencyReplacement(target, missing.id, missing.rules)
	if err != nil {
		return nil, nil, err
	}
	if len(missing.versions) != 0 && len(replacement) == 0 {
		return nil, nil, fmt.Errorf("в сборке уже установлена несовместимая версия %s", query)
	}
	versions, err := m.Client.Versions(ctx, "modrinth", project.ID, target.Game, target.Loader)
	if err != nil {
		return nil, nil, fmt.Errorf("не удалось подобрать версию %s: %w", project.Name, err)
	}
	for _, version := range versions {
		if version.Project != project.ID || version.Release != "release" || !version.Compatible(target.Game, target.Loader) ||
			version.Hash == "" || version.URL == "" || !safeFilename(version.Filename) {
			continue
		}
		records, err := registry(target.Directory)
		if err != nil {
			return nil, nil, err
		}
		entries, err := m.resolveMod(ctx, "modrinth", project.ID, version.ID, target, 0,
			func(provider, id string) Installed {
				record := records[key(provider, id)]
				if installedFile(target.Directory, record) {
					return record
				}
				return Installed{}
			}, true)
		if err != nil {
			continue
		}
		attempt, err := os.MkdirTemp(filepath.Dir(stage), ".sintet-opt-dependency-")
		if err != nil {
			return nil, nil, err
		}
		newMods := make(map[string]Installed)
		provided := false
		for _, entry := range entries.Entries {
			if entry.Version.Release != "release" || entry.Version.Hash == "" || !entry.Version.Compatible(target.Game, target.Loader) {
				err = errors.New("обязательная зависимость доступна только в предварительной версии")
				break
			}
			if entry.Installed {
				continue
			}
			file := filepath.Join(attempt, entry.Version.Filename)
			digest, downloadErr := m.downloadOptimization(ctx, entry.Version, file, func(int64, int64) {})
			err = downloadErr
			if err != nil {
				break
			}
			metadata, metadataErr := rangeMetadata(file, target.Loader)
			if metadataErr != nil {
				err = metadataErr
				break
			}
			if !provided && entry.Version.Project == project.ID &&
				satisfiesVersions(metadata.ids[missing.id], missing.rules) {
				provided = true
			}
			newMods[key(entry.Project.Provider, entry.Version.Project)] = Installed{Provider: entry.Project.Provider,
				Project: entry.Version.Project, Version: entry.Version.ID, Filename: entry.Version.Filename,
				Name: entry.Project.Name, Hash: digest, Icon: entry.Project.Icon, URL: publicModSource(entry.Project.Provider, entry.Version.URL)}
		}
		if err != nil || !provided {
			_ = os.RemoveAll(attempt)
			continue
		}
		merged := make(map[string]Installed, len(additions)+len(newMods))
		for key, mod := range additions {
			merged[key] = mod
		}
		for key, mod := range newMods {
			if current, exists := merged[key]; exists && current.Version != mod.Version {
				err = errors.New("зависимость требует другую установленную версию")
				break
			}
			merged[key] = mod
		}
		if err != nil {
			_ = os.RemoveAll(attempt)
			continue
		}
		verification, err := os.MkdirTemp(filepath.Dir(stage), ".sintet-opt-verify-")
		if err != nil {
			_ = os.RemoveAll(attempt)
			return nil, nil, err
		}
		for _, mod := range merged {
			if err = copyMaintenanceFile(ctx, filepath.Join(stage, mod.Filename), filepath.Join(verification, mod.Filename)); err != nil {
				if _, newFile := newMods[key(mod.Provider, mod.Project)]; newFile {
					err = copyMaintenanceFile(ctx, filepath.Join(attempt, mod.Filename), filepath.Join(verification, mod.Filename))
				}
			}
			if err != nil {
				break
			}
		}
		if err == nil {
			err = validateOptimizationJarsReplacing(ctx, target, verification, merged, replacement)
		}
		if err == nil {
			for _, mod := range newMods {
				if _, exists := additions[key(mod.Provider, mod.Project)]; exists {
					continue
				}
				if err = os.Rename(filepath.Join(attempt, mod.Filename), filepath.Join(stage, mod.Filename)); err != nil {
					break
				}
			}
		}
		_ = os.RemoveAll(verification)
		_ = os.RemoveAll(attempt)
		if err == nil {
			return newMods, replacement, nil
		}
	}
	return nil, nil, fmt.Errorf("не найдена совместимая версия зависимости %s", missing.id)
}

func exactDependencyProject(projects []Project, modID string) Project {
	normalize := func(value string) string {
		value = strings.ToLower(value)
		value = strings.NewReplacer("-", "", "_", "", " ", "").Replace(value)
		return value
	}
	want := normalize(modID)
	for _, project := range projects {
		if normalize(project.Slug) == want || normalize(project.Name) == want {
			return project
		}
	}
	return Project{}
}

func (m *Manager) optimizationDependencyReplacement(target Target, modID string, rules []modRequirement) ([]string, error) {
	folder := filepath.Join(target.Directory, "mods")
	items, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var replacement string
	for _, item := range items {
		if !item.Type().IsRegular() || !safeFilename(item.Name()) || strings.HasSuffix(strings.ToLower(item.Name()), disabledSuffix) {
			continue
		}
		metadata, err := rangeMetadata(filepath.Join(folder, item.Name()), target.Loader)
		if err != nil {
			continue
		}
		primaryVersion, providesDependency := metadata.primary[modID]
		if !providesDependency || satisfiesVersions([]string{primaryVersion}, rules) {
			continue
		}
		if len(metadata.primary) != 1 || len(metadata.ids) != 1 {
			return nil, fmt.Errorf("несовместимый JAR %s предоставляет дополнительные идентификаторы", item.Name())
		}
		if replacement != "" {
			return nil, fmt.Errorf("в сборке найдены несколько несовместимых JAR для %s", modID)
		}
		replacement = item.Name()
	}
	if replacement == "" {
		return nil, nil
	}
	return []string{replacement}, nil
}

func validateOptimizationJarsReplacing(ctx context.Context, target Target, stage string, additions map[string]Installed, replacements []string) error {
	ignored := make(map[string]bool, len(replacements))
	for _, replacement := range replacements {
		ignored[strings.ToLower(replacement)] = true
	}
	return validateOptimizationJarsWithReplacements(ctx, target, stage, additions, ignored)
}

func validateOptimizationJars(ctx context.Context, target Target, stage string, additions map[string]Installed) error {
	return validateOptimizationJarsWithReplacements(ctx, target, stage, additions, nil)
}

func validateOptimizationJarsWithReplacements(ctx context.Context, target Target, stage string, additions map[string]Installed, replaced map[string]bool) error {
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
	primary := map[string]string{}
	for _, item := range local {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !item.Type().IsRegular() || !safeFilename(item.Name()) || strings.HasSuffix(strings.ToLower(item.Name()), disabledSuffix) || replaced[strings.ToLower(item.Name())] {
			continue
		}
		meta, err := rangeMetadata(filepath.Join(folder, item.Name()), target.Loader)
		if err != nil {
			continue
		}
		before[item.Name()] = meta
		for id := range meta.primary {
			primary[id] = item.Name()
		}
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
		for id := range metadata.primary {
			if previous := primary[id]; previous != "" {
				return fmt.Errorf("%s: мод %s уже есть в %s", file, id, previous)
			}
			primary[id] = file
		}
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
		version := strings.TrimSuffix(strings.TrimPrefix(target.LoaderVersion, target.Game+"-"), "-"+target.Game)
		if version != "" && !matchesAll(version, meta.runtime[loaderID]) {
			return fmt.Errorf("%s: JAR не подходит для загрузчика %s", file, version)
		}
		for id, rules := range meta.deps {
			if !satisfiesVersions(provided[id], rules) {
				return &optimizationDependencyError{file: file, id: id, rules: rules, versions: append([]string(nil), provided[id]...)}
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
