package workshop

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

var optimizationMarker = filepath.Join(".sintet", "optimization.json")

const optimizationProfile = "{\"javaFallback\":\"g1gc\"}\n"

type OptimizationPlan struct {
	Java     bool `json:"java"`
	Rollback bool `json:"rollback"`
}

type OptimizationReport struct {
	Installed int      `json:"installed"`
	Skipped   []string `json:"skipped"`
}

type optimizationMod struct {
	id, name string
}

var (
	sodium    = optimizationMod{"AANobbMI", "Sodium"}
	indium    = optimizationMod{"Orvt0mRa", "Indium"}
	embeddium = optimizationMod{"sk9rgfiA", "Embeddium"}
	lithium   = optimizationMod{"gvQqBUqZ", "Lithium"}
	ferrite   = optimizationMod{"uXXizFIs", "FerriteCore"}
	fabricAPI = optimizationMod{"P7dR8mSH", "Fabric API"}
	modernFix = optimizationMod{"nmDcB62a", "ModernFix"}
	immediate = optimizationMod{"5ZwdcRci", "ImmediatelyFast"}
	lux       = optimizationMod{"Ps1zyz6x", "ScalableLux"}
)

func (m *Manager) PrepareOptimization(ctx context.Context, target Target, tuneJava bool) (Plan, error) {
	return m.prepareOptimization(ctx, target, tuneJava, 0, "", nil)
}

func (m *Manager) PrepareSharedOptimization(ctx context.Context, target Target, version int, account string, blocked []string) (Plan, error) {
	return m.prepareOptimization(ctx, target, false, version, account, blocked)
}

func (m *Manager) prepareOptimization(ctx context.Context, target Target, tuneJava bool, draftVersion int, owner string, blocked []string) (Plan, error) {
	inventory, err := readOptimizationInventory(target.Directory)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Kind: "mods", Target: target, Entries: []PlanEntry{}, Warnings: []string{}, Created: time.Now(),
		DraftVersion: draftVersion, optimizationOwner: owner,
		optimizationSource: inventory.signature, Optimization: &OptimizationPlan{
			Java: tuneJava && !OptimizationEnabled(target.Directory), Rollback: canRollbackOptimization(target.Directory),
		}}
	for _, id := range blocked {
		inventory.mods[id] = true
	}
	if target.SharedID != "" {
		p.Target.Directory = ""
		p.Optimization.Rollback = false
		p.Warnings = append(p.Warnings, "Изменения сохранятся в общем черновике. Настройки Java останутся локальными.")
	}
	if target.Loader == "" || target.Loader == "vanilla" {
		p.Warnings = append(p.Warnings, "Для установки модов нужен загрузчик. Версия и загрузчик сборки сохранятся.")
	} else if workshopLoader(target.Loader) != "" {
		m.selectOptimizationMods(ctx, &p, inventory)
	}
	if !slices.ContainsFunc(p.Entries, func(entry PlanEntry) bool { return !entry.Installed }) && !p.Optimization.Java {
		return p, nil
	}
	return m.rememberPlan(p)
}

func (m *Manager) ApplyOptimization(ctx context.Context, id string, target Target, tuneJava bool, draftVersion int, owner string) (OptimizationReport, error) {
	var report OptimizationReport
	expected := target
	if target.SharedID != "" {
		expected.Directory = ""
	}
	m.mu.Lock()
	p, ok := m.plans[id]
	if !ok || p.Optimization == nil || time.Since(p.Created) > 10*time.Minute ||
		p.Target != expected || p.DraftVersion != draftVersion || p.optimizationOwner != owner || p.Optimization.Java && !tuneJava {
		m.mu.Unlock()
		return report, errors.New("сборка изменилась; проверь план оптимизации ещё раз")
	}
	if m.state.Busy {
		m.mu.Unlock()
		return report, errors.New("дождись завершения текущей операции")
	}
	delete(m.plans, id)
	previous := m.state
	m.state = InstallState{Busy: true, Maintenance: true, Total: len(p.Entries), Stage: "Подготовка модов"}
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.state = previous
		m.mu.Unlock()
	}()
	p.Target = target
	p.optimizationReport = &report
	if target.SharedID != "" {
		inventory, err := readOptimizationInventory(target.Directory)
		if err != nil {
			return report, err
		}
		p.optimizationSource = inventory.signature
	}
	err := m.install(ctx, p)
	return report, err
}

func (m *Manager) selectOptimizationMods(ctx context.Context, p *Plan, inventory optimizationInventory) {
	renderer := sodium
	if p.Target.Loader == "forge" {
		renderer = embeddium
	}
	// On older Fabric, Indium pins the exact Sodium version it supports.
	legacyFabric := (p.Target.Loader == "fabric" || p.Target.Loader == "quilt") && oldFabricRenderer(p.Target.Game)
	if renderer == sodium && legacyFabric {
		renderer = indium
	}
	choices := []optimizationMod{lithium, ferrite, modernFix}
	if (p.Target.Loader == "fabric" || p.Target.Loader == "neoforge") &&
		!containsAnyMod(inventory, "starlight", "phosphor", "c2me", "scalablelux") {
		choices = append(choices, lux)
	}
	if !containsAnyMod(inventory, "optifine", "optifabric", "lunar", "lunarclient", "labymod", "vulkanmod", "canvas") {
		choices = append(choices, immediate)
	}
	if containsAnyMod(inventory, "sodium", "embeddium", "rubidium", "magnesium", "optifine", "optifabric",
		"vulkanmod", "canvas", "angelica", "oculus", "iris", "indium") {
		p.Warnings = append(p.Warnings, "Текущий рендерер и поддержка шейдеров сохранятся.")
	} else {
		choices = append([]optimizationMod{renderer}, choices...)
	}
	type candidate struct {
		entries []PlanEntry
		err     error
	}
	results := make([]candidate, len(choices))
	var lookups sync.WaitGroup
	for i, mod := range choices {
		if inventory.has(mod.id, strings.ToLower(mod.name)) || mod == ferrite && inventory.mods["hydrogen"] {
			continue
		}
		lookups.Go(func() {
			results[i].entries, results[i].err = m.resolveOptimizationCandidate(ctx, p.Target, mod, inventory)
		})
	}
	lookups.Wait()
	for i, mod := range choices {
		entries, err := results[i].entries, results[i].err
		switch {
		case err != nil:
			p.Warnings = append(p.Warnings, fmt.Sprintf("Не удалось безопасно подобрать %s.", mod.name))
		case len(entries) == 0:
			continue
		case !mergeOptimizationEntries(p, entries):
			p.Warnings = append(p.Warnings, fmt.Sprintf("%s пропущен из-за конфликта зависимостей.", mod.name))
		default:
			group := make([]string, 0, len(entries))
			for _, entry := range entries {
				if !entry.Installed {
					group = append(group, key(entry.Project.Provider, entry.Version.Project))
				}
			}
			p.optimizationGroups = append(p.optimizationGroups, group)
		}
	}
}

func (m *Manager) resolveOptimizationCandidate(ctx context.Context, target Target, mod optimizationMod, inventory optimizationInventory) ([]PlanEntry, error) {
	entries, err := m.optimizationEntries(ctx, target, mod, inventory)
	if err != nil || mod != indium || len(entries) == 0 || inventory.enabled["fabric-api"] || inventory.enabled["quilted_fabric_api"] {
		return entries, err
	}
	if target.Loader != "fabric" || inventory.has(fabricAPI.id, "fabric-api") {
		return nil, errors.New("нужен включённый Fabric API")
	}
	required, err := m.optimizationEntries(ctx, target, fabricAPI, inventory)
	if err != nil {
		return nil, err
	}
	if len(required) == 0 {
		return nil, errors.New("не удалось подобрать Fabric API для Indium")
	}
	return append(entries, required...), nil
}

func oldFabricRenderer(game string) bool {
	var major, minor, patch int
	if _, err := fmt.Sscanf(game, "%d.%d.%d", &major, &minor, &patch); err != nil {
		return major == 0 || major == 1 && minor <= 21
	}
	return major == 1 && (minor < 21 || minor == 21 && patch < 2)
}

func (m *Manager) optimizationEntries(ctx context.Context, target Target, mod optimizationMod, inventory optimizationInventory) ([]PlanEntry, error) {
	versions, err := m.Client.Versions(ctx, "modrinth", mod.id, target.Game, target.Loader)
	if err != nil {
		return nil, err
	}
	for _, v := range versions {
		if v.Project != mod.id || v.Release != "release" || !v.Compatible(target.Game, target.Loader) || v.Hash == "" {
			continue
		}
		if mod == indium {
			pinned := false
			for _, d := range v.Dependencies {
				pinned = pinned || d.Kind == "required" && d.Project == sodium.id && d.Version != ""
			}
			if !pinned {
				continue
			}
		}
		// Reuse the catalog dependency resolver. The resulting sub-plan is
		// consumed here and is not itself used for installation.
		sub, err := m.resolveMod(ctx, "modrinth", mod.id, v.ID, target, 0, func(provider, id string) Installed {
			record := inventory.records[key(provider, id)]
			if installedFile(target.Directory, record) {
				return record
			}
			return Installed{}
		}, true)
		if err != nil {
			return nil, err
		}
		for _, entry := range sub.Entries {
			version := entry.Version
			if !entry.Installed && (version.Hash == "" || version.Release != "release" ||
				inventory.has(version.Project, strings.ToLower(entry.Project.Slug))) {
				return nil, errors.New("в сборке уже есть обязательная зависимость другой версии")
			}
		}
		return sub.Entries, nil
	}
	return nil, nil
}

func mergeOptimizationEntries(p *Plan, candidates []PlanEntry) bool {
	all := append(append([]PlanEntry(nil), p.Entries...), candidates...)
	chosen := map[string]PlanEntry{}
	for _, entry := range all {
		id := entry.Version.Project
		if prev, ok := chosen[id]; ok && prev.Version.ID != entry.Version.ID {
			return false
		}
		chosen[id] = entry
	}
	combined := make([]PlanEntry, 0, len(all))
	seen := make(map[string]bool, len(chosen))
	for _, entry := range all {
		for _, dep := range entry.Version.Dependencies {
			if dep.Kind == "incompatible" {
				if match, ok := chosen[dep.Project]; ok && (dep.Version == "" || dep.Version == match.Version.ID) {
					return false
				}
			}
		}
		if !seen[entry.Version.Project] {
			combined = append(combined, entry)
			seen[entry.Version.Project] = true
		}
	}
	p.Entries = combined
	return true
}

type optimizationInventory struct {
	signature string
	mods      map[string]bool
	enabled   map[string]bool
	records   map[string]Installed
}

func (i optimizationInventory) has(project, id string) bool {
	if i.mods[id] || i.mods["modrinth:"+project] {
		return true
	}
	record := i.records[key("modrinth", project)]
	return safeFilename(record.Filename) && (i.mods[strings.ToLower(record.Filename)] || i.mods[strings.ToLower(record.Filename+disabledSuffix)])
}

func containsAnyMod(inventory optimizationInventory, ids ...string) bool {
	for _, id := range ids {
		if inventory.mods[id] {
			return true
		}
	}
	return false
}

func readOptimizationInventory(root string) (optimizationInventory, error) {
	inventory := optimizationInventory{mods: map[string]bool{}, enabled: map[string]bool{}}
	signature := sha256.New()
	for _, rel := range []string{".sintet-mods.json", optimizationMarker} {
		path, err := checkedTxPath(root, rel)
		if err != nil {
			return inventory, err
		}
		sum, err := fileHash(path)
		if err != nil && !os.IsNotExist(err) {
			return inventory, err
		}
		fmt.Fprintln(signature, rel, sum)
	}
	var err error
	inventory.records, err = registry(root)
	if err != nil {
		return inventory, err
	}
	mods := filepath.Join(root, "mods")
	if err := localDirectory(mods); os.IsNotExist(err) {
		inventory.signature = fmt.Sprintf("%x", signature.Sum(nil))
		return inventory, nil
	} else if err != nil {
		return inventory, err
	}
	files, err := os.ReadDir(mods)
	if err != nil {
		return inventory, err
	}
	for _, f := range files {
		name := strings.ToLower(f.Name())
		if !safeFilename(strings.TrimSuffix(name, disabledSuffix)) {
			continue
		}
		info, err := f.Info()
		if err != nil {
			return inventory, err
		}
		if !info.Mode().IsRegular() {
			return inventory, errors.New("в папке модов найден небезопасный файл")
		}
		inventory.mods[name] = true
		fmt.Fprintln(signature, name, info.Size(), info.ModTime().UnixNano())
		for _, id := range modIDs(filepath.Join(mods, f.Name())) {
			id = strings.ToLower(id)
			inventory.mods[id] = true
			if !strings.HasSuffix(name, disabledSuffix) {
				inventory.enabled[id] = true
			}
		}
		if strings.Contains(name, "optifine") || strings.Contains(name, "optifabric") {
			inventory.mods["optifine"] = true
		}
	}
	inventory.signature = fmt.Sprintf("%x", signature.Sum(nil))
	return inventory, nil
}

func checkOptimizationSource(p Plan) error {
	inventory, err := readOptimizationInventory(p.Target.Directory)
	if err != nil {
		return err
	}
	if inventory.signature != p.optimizationSource {
		return errors.New("сборка изменилась; проверь план оптимизации ещё раз")
	}
	return nil
}

func commitOptimization(plan Plan, stage string, records, additions map[string]Installed) error {
	root := plan.Target.Directory
	txFiles := make([]sintedotTxFile, 0, len(additions)+2)
	replacements := make(map[string]bool, len(plan.optimizationRemovals))
	for _, filename := range plan.optimizationRemovals {
		replacements[strings.ToLower(filename)] = true
	}
	for key, mod := range additions {
		if old := records[key]; safeFilename(old.Filename) {
			for _, name := range []string{old.Filename, old.Filename + disabledSuffix} {
				if replacements[strings.ToLower(old.Filename)] && strings.EqualFold(name, old.Filename) {
					continue
				}
				if err := localNameAvailable(filepath.Join(root, "mods", name)); err != nil {
					return err
				}
			}
		}
		if err := localNameAvailable(filepath.Join(root, "mods", mod.Filename+disabledSuffix)); err != nil {
			return err
		}
		rel := filepath.Join("mods", mod.Filename)
		if err := os.MkdirAll(filepath.Dir(filepath.Join(stage, rel)), 0700); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(stage, mod.Filename), filepath.Join(stage, rel)); err != nil {
			return err
		}
		txFiles = append(txFiles, sintedotTxFile{Path: rel, Replacement: true, NewOnly: !replacements[strings.ToLower(mod.Filename)], AppliedHash: mod.Hash})
		records[key] = mod
	}
	for _, filename := range plan.optimizationRemovals {
		if hasInstalledFilename(additions, filename) {
			continue
		}
		txFiles = append(txFiles, sintedotTxFile{Path: filepath.Join("mods", filename)})
	}
	if len(additions) != 0 {
		data, err := json.MarshalIndent(records, "", "  ")
		if err != nil {
			return err
		}
		const rel = ".sintet-mods.json"
		if err := os.WriteFile(filepath.Join(stage, rel), data, 0600); err != nil {
			return err
		}
		txFiles = append(txFiles, sintedotTxFile{Path: rel, Replacement: true, AppliedHash: fmt.Sprintf("%x", sha256.Sum256(data))})
	}
	marker := []byte(optimizationProfile)
	if !plan.Optimization.Java && !OptimizationEnabled(root) {
		marker = []byte("{}\n")
	}
	if err := os.MkdirAll(filepath.Join(stage, ".sintet"), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, optimizationMarker), marker, 0600); err != nil {
		return err
	}
	txFiles = append(txFiles, sintedotTxFile{Path: optimizationMarker, Replacement: true, AppliedHash: fmt.Sprintf("%x", sha256.Sum256(marker))})
	if err := checkOptimizationSource(plan); err != nil {
		return err
	}
	_, err := applySintedotTx(root, stage, txFiles)
	return err
}

func hasInstalledFilename(additions map[string]Installed, filename string) bool {
	for _, mod := range additions {
		if strings.EqualFold(mod.Filename, filename) {
			return true
		}
	}
	return false
}

func OptimizationEnabled(root string) bool {
	path, err := checkedTxPath(root, optimizationMarker)
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() != int64(len(optimizationProfile)) {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && string(data) == optimizationProfile
}

func canRollbackOptimization(root string) bool {
	tx, err := loadSintedotTx(root)
	if err != nil || tx.Status != "committed" && tx.Status != "rolling_back" {
		return false
	}
	for _, file := range tx.Files {
		if file.Path == optimizationMarker {
			return true
		}
	}
	return false
}

func RollbackOptimization(root string) error {
	if !canRollbackOptimization(root) {
		return errors.New("нет завершённой оптимизации для отката")
	}
	return RollbackSintedot(root)
}
