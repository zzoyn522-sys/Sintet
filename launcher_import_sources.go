package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type launcherImportSource struct {
	ID            string `json:"id"`
	Launcher      string `json:"launcher"`
	Name          string `json:"name"`
	Game          string `json:"game"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"`
	Folder        string `json:"folder"`
	VersionOnly   bool   `json:"versionOnly,omitempty"`
	profileKey    string
	icon          string
	used          time.Time
}

var importGameID = regexp.MustCompile("^(?:[0-9]+(?:\\.[0-9]+){1,2}(?:-(?:snapshot|pre|rc)-?[0-9]+)?|[0-9]{2}w[0-9]{2}[a-z])$")
var importLoaderID = regexp.MustCompile("^[0-9][0-9A-Za-z._+\\-]{0,63}$")

func normalizeImportLoader(kind, game, version string) (string, string) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "vanilla" {
		return kind, ""
	}
	if kind != "fabric" && kind != "forge" && kind != "neoforge" && kind != "quilt" {
		return "", ""
	}
	version = strings.TrimSpace(version)
	version = strings.TrimPrefix(version, kind+"-")
	version = strings.TrimPrefix(version, game+"-")
	version = strings.TrimSuffix(version, "-"+game)
	if !importLoaderID.MatchString(version) {
		return "", ""
	}
	return kind, version
}

func importVersion(id, base string) (string, string, string) {
	for _, prefix := range []string{"fabric-loader-", "quilt-loader-", "fabric-", "quilt-", "neoforge-", "forge-"} {
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		kind := strings.SplitN(prefix, "-", 2)[0]
		version := strings.TrimPrefix(id, prefix)
		if base == "" {
			loader, possibleBase, ok := strings.Cut(version, "-")
			if ok && importGameID.MatchString(possibleBase) {
				version, base = loader, possibleBase
			} else if ok && importGameID.MatchString(loader) && kind == "forge" {
				version, base = possibleBase, loader
			}
		}
		kind, version = normalizeImportLoader(kind, base, version)
		return base, kind, version
	}
	for _, kind := range []string{"forge", "neoforge", "fabric", "quilt"} {
		game, version, ok := strings.Cut(id, "-"+kind+"-")
		if ok && importGameID.MatchString(game) {
			kind, version = normalizeImportLoader(kind, game, version)
			return game, kind, version
		}
	}
	if importGameID.MatchString(id) && base == "" {
		return id, "vanilla", ""
	}
	return "", "", ""
}

func importName(name, fallback string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	if utf8.RuneCountInString(name) < 2 {
		return fallback
	}
	return string([]rune(name)[:min(40, utf8.RuneCountInString(name))])
}

func readImportJSON(path string, value any) bool {
	if !regularImportFile(path) {
		return false
	}
	data, err := readLimitedFile(path, 4<<20)
	if err != nil {
		return false
	}
	if len(data) >= 2 && (bytes.HasPrefix(data, []byte{0xff, 0xfe}) || bytes.HasPrefix(data, []byte{0xfe, 0xff})) {
		var order binary.ByteOrder = binary.LittleEndian
		if data[0] == 0xfe {
			order = binary.BigEndian
		}
		encoded := data[2:]
		if len(encoded)%2 != 0 {
			return false
		}
		units := make([]uint16, len(encoded)/2)
		for i := range units {
			units[i] = order.Uint16(encoded[2*i:])
		}
		data = []byte(string(utf16.Decode(units)))
	}
	return json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), value) == nil
}

func importChildren(path string) []os.DirEntry {
	if !safeImportDir(path) {
		return nil
	}
	dir, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer dir.Close()
	entries, _ := dir.ReadDir(-1)
	return entries
}

func importConfig(path string) map[string]string {
	if !regularImportFile(path) {
		return nil
	}
	data, err := readLimitedFile(path, 256<<10)
	if err != nil {
		return nil
	}
	config := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			config[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return config
}

func detectLauncherImports(roaming, home, documents, selected, target string) []launcherImportSource {
	var candidates []launcherImportSource
	seen := map[string]bool{}
	add := func(source launcherImportSource) {
		if !importGameID.MatchString(source.Game) || source.Loader == "" || !safeImportDir(source.Folder) ||
			pathWithin(target, source.Folder) {
			return
		}
		folder := launcherPathKey(source.Folder)
		key := folder
		if source.profileKey != "" {
			key += "\x00" + source.profileKey
		}
		if seen[key] {
			return
		}
		seen[key] = true
		source.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
		source.Name = importName(source.Name, "Minecraft "+source.Game)
		candidates = append(candidates, source)
	}
	scan := func(root, kind string) {
		if !safeImportDir(root) {
			return
		}
		parse := func(dir string) {
			switch kind {
			case "prism", "multimc":
				if candidate, ok := readPrismImport(dir, kind); ok {
					add(candidate)
				}
			case "curseforge":
				if candidate, ok := readCurseImport(dir); ok {
					add(candidate)
				}
			case "modrinth":
				for _, candidate := range readModrinthImports(dir) {
					add(candidate)
				}
				if candidate, ok := readModrinthProfile(dir); ok {
					add(candidate)
				}
			}
		}
		parse(root)
		if kind != "modrinth" {
			instances := root
			if !strings.EqualFold(filepath.Base(root), "instances") {
				instances = filepath.Join(root, "instances")
			}
			for _, entry := range importChildren(instances) {
				if entry.IsDir() {
					parse(filepath.Join(instances, entry.Name()))
				}
			}
		} else {
			profiles := root
			if !strings.EqualFold(filepath.Base(root), "profiles") {
				profiles = filepath.Join(root, "profiles")
			}
			for _, entry := range importChildren(profiles) {
				if entry.IsDir() {
					if candidate, ok := readModrinthProfile(filepath.Join(profiles, entry.Name())); ok {
						add(candidate)
					}
				}
			}
		}
	}
	scanPrism := func(root string) {
		scan(root, "prism")
		if config := importConfig(filepath.Join(root, "prismlauncher.cfg")); config["InstanceDir"] != "" {
			path := config["InstanceDir"]
			if !filepath.IsAbs(path) {
				path = filepath.Join(root, path)
			}
			if safeImportDir(path) {
				for _, entry := range importChildren(path) {
					if entry.IsDir() {
						if candidate, ok := readPrismImport(filepath.Join(path, entry.Name()), "prism"); ok {
							add(candidate)
						}
					}
				}
			}
		}
	}
	if selected != "" {
		if regularImportFile(filepath.Join(selected, "multimc.cfg")) ||
			regularImportFile(filepath.Join(filepath.Dir(selected), "multimc.cfg")) ||
			strings.EqualFold(filepath.Base(filepath.Dir(selected)), "instances") &&
				regularImportFile(filepath.Join(filepath.Dir(filepath.Dir(selected)), "multimc.cfg")) {
			scan(selected, "multimc")
		} else {
			scanPrism(selected)
		}
		scan(selected, "curseforge")
		scan(selected, "modrinth")
		if strings.EqualFold(filepath.Base(selected), "profiles") || strings.EqualFold(filepath.Base(filepath.Dir(selected)), "profiles") {
			directory := filepath.Dir(selected)
			if strings.EqualFold(filepath.Base(directory), "profiles") {
				directory = filepath.Dir(directory)
			}
			for _, candidate := range readModrinthImports(directory) {
				if pathWithin(selected, candidate.Folder) {
					add(candidate)
				}
			}
		}
		minecraft := selected
		if strings.EqualFold(filepath.Base(selected), "versions") {
			minecraft = filepath.Dir(selected)
		}
		addMinecraftImports(minecraft, minecraftImportBrand(minecraft, roaming), add, true)
		for _, name := range []string{".minecraft", "minecraft"} {
			folder := filepath.Join(selected, name)
			addMinecraftImports(folder, minecraftImportBrand(folder, roaming), add, false)
		}
	} else {
		if goruntime.GOOS == "linux" {
			for _, item := range linuxImportRoots(home, documents) {
				switch item.kind {
				case "prism":
					scanPrism(item.path)
				case "minecraft":
					addMinecraftImports(item.path, minecraftImportBrand(item.path, home), add, false)
				default:
					scan(item.path, item.kind)
				}
			}
		}
		scanPrism(filepath.Join(roaming, "PrismLauncher"))
		scanPrism(filepath.Join(home, "scoop", "persist", "prismlauncher"))
		for _, root := range []string{filepath.Join(roaming, "MultiMC"), filepath.Join(home, "MultiMC"), filepath.Join(home, "Desktop", "MultiMC"), filepath.Join(home, "Downloads", "MultiMC")} {
			scan(root, "multimc")
		}
		for _, root := range []string{os.Getenv("THESEUS_CONFIG_DIR"), filepath.Join(roaming, "ModrinthApp"), filepath.Join(roaming, "com.modrinth.theseus")} {
			scan(root, "modrinth")
		}
		for _, root := range []string{home, documents} {
			scan(filepath.Join(root, "curseforge", "minecraft"), "curseforge")
		}
		minecraft := filepath.Join(roaming, ".minecraft")
		addMinecraftImports(minecraft, minecraftImportBrand(minecraft, roaming), add, false)
		legacy := filepath.Join(roaming, ".tlauncher", "legacy", "Minecraft")
		addMinecraftImports(legacy, "legacy", add, false)
		addMinecraftImports(filepath.Join(legacy, "game"), "legacy", add, false)
		for _, client := range []struct{ kind, path string }{
			{"legacy", filepath.Join(roaming, ".tlauncher", "legacy.properties")},
			{"tlauncher", filepath.Join(roaming, ".tlauncher", "tlauncher-2.0.properties")},
		} {
			config := importConfig(client.path)
			if folder := config["minecraft.gamedir"]; folder != "" {
				folder = strings.ReplaceAll(folder, "\\:", ":")
				folder = strings.ReplaceAll(folder, "\\\\", "\\")
				addMinecraftImports(folder, client.kind, add, false)
			}
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].used.After(candidates[j].used) })
	return candidates
}

func readPrismImport(dir, kind string) (launcherImportSource, bool) {
	var pack struct {
		Components []struct{ UID, Version string }
	}
	if !safeImportDir(dir) || !readImportJSON(filepath.Join(dir, "mmc-pack.json"), &pack) {
		return launcherImportSource{}, false
	}
	cfg := importConfig(filepath.Join(dir, "instance.cfg"))
	result := launcherImportSource{Launcher: kind, Name: cfg["name"], Loader: "vanilla"}
	if cfg == nil {
		return result, false
	}
	loaderVersion := ""
	for _, component := range pack.Components {
		switch component.UID {
		case "net.minecraft":
			result.Game = component.Version
		case "net.fabricmc.fabric-loader":
			result.Loader, loaderVersion = "fabric", component.Version
		case "net.minecraftforge":
			result.Loader, loaderVersion = "forge", component.Version
		case "net.neoforged":
			result.Loader, loaderVersion = "neoforge", component.Version
		case "org.quiltmc.quilt-loader":
			result.Loader, loaderVersion = "quilt", component.Version
		case "com.mumfrey.liteloader":
			return result, false
		}
	}
	result.Loader, result.LoaderVersion = normalizeImportLoader(result.Loader, result.Game, loaderVersion)
	for _, folder := range []string{".minecraft", "minecraft"} {
		if path := filepath.Join(dir, folder); safeImportDir(path) {
			result.Folder = path
			break
		}
	}
	if cfg["iconKey"] != "" && filepath.Base(cfg["iconKey"]) == cfg["iconKey"] {
		result.icon = filepath.Join(filepath.Dir(filepath.Dir(dir)), "icons", cfg["iconKey"]+".png")
	}
	if result.Name == "" {
		result.Name = filepath.Base(dir)
	}
	return result, result.Folder != ""
}

func readCurseImport(dir string) (launcherImportSource, bool) {
	var data struct {
		Name, GameVersion, ProfileImagePath string
		BaseModLoader                       *struct{ Name string }
	}
	if !safeImportDir(dir) || !readImportJSON(filepath.Join(dir, "minecraftinstance.json"), &data) {
		return launcherImportSource{}, false
	}
	result := launcherImportSource{Launcher: "curseforge", Name: data.Name, Game: data.GameVersion, Loader: "vanilla", Folder: dir}
	if data.BaseModLoader != nil {
		kind, version, ok := strings.Cut(data.BaseModLoader.Name, "-")
		if !ok {
			return result, false
		}
		result.Loader, result.LoaderVersion = normalizeImportLoader(kind, result.Game, version)
	}
	if data.ProfileImagePath != "" {
		path := data.ProfileImagePath
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		if pathWithin(dir, path) {
			result.icon = path
		}
	}
	return result, true
}

func readModrinthProfile(dir string) (launcherImportSource, bool) {
	var data struct {
		Name, Loader string
		Game         string          `json:"game_version"`
		Version      json.RawMessage `json:"loader_version"`
		Metadata     *struct {
			Name, Loader string
			Game         string          `json:"game_version"`
			Version      json.RawMessage `json:"loader_version"`
		}
	}
	if !safeImportDir(dir) || !readImportJSON(filepath.Join(dir, "profile.json"), &data) {
		return launcherImportSource{}, false
	}
	if data.Metadata != nil {
		data.Name, data.Loader, data.Game, data.Version = data.Metadata.Name, data.Metadata.Loader, data.Metadata.Game, data.Metadata.Version
	}
	var version string
	if json.Unmarshal(data.Version, &version) != nil {
		var loader struct{ ID string }
		if json.Unmarshal(data.Version, &loader) == nil {
			version = loader.ID
		}
	}
	kind, version := normalizeImportLoader(data.Loader, data.Game, version)
	return launcherImportSource{Launcher: "modrinth", Name: data.Name, Game: data.Game, Loader: kind, LoaderVersion: version, Folder: dir, icon: filepath.Join(dir, "icon.png")}, true
}

func minecraftImportBrand(dir, roaming string) string {
	if regularImportFile(filepath.Join(dir, "TLauncherProfiles.json")) || regularImportFile(filepath.Join(dir, "tlauncher-2.0.properties")) {
		return "tlauncher"
	}
	legacy := regularImportFile(filepath.Join(roaming, ".tlauncher", "legacy.properties"))
	tlauncher := regularImportFile(filepath.Join(roaming, ".tlauncher", "tlauncher-2.0.properties"))
	if !sameLauncherPath(dir, filepath.Join(roaming, ".minecraft")) || legacy == tlauncher {
		return "minecraft"
	}
	if legacy {
		return "legacy"
	}
	return "tlauncher"
}

func readMinecraftImportVersion(path, id string) (game, loader, version string, used time.Time) {
	var metadata struct {
		InheritsFrom string
		Jar          string
		Libraries    []struct{ Name string }
	}
	if !readImportJSON(path, &metadata) {
		return
	}
	game, loader, version = importVersion(id, metadata.InheritsFrom)
	if loader == "" {
		base := metadata.InheritsFrom
		if !importGameID.MatchString(base) {
			base = metadata.Jar
		}
		if importGameID.MatchString(base) {
			for _, library := range metadata.Libraries {
				pieces := strings.Split(library.Name, ":")
				if len(pieces) < 3 {
					continue
				}
				switch pieces[0] + ":" + pieces[1] {
				case "net.minecraftforge:forge":
					loader = "forge"
				case "net.neoforged:neoforge":
					loader = "neoforge"
				case "net.fabricmc:fabric-loader":
					loader = "fabric"
				case "org.quiltmc:quilt-loader":
					loader = "quilt"
				default:
					continue
				}
				game = base
				loader, version = normalizeImportLoader(loader, base, pieces[2])
				break
			}
		}
	}
	if info, err := os.Stat(path); err == nil {
		used = info.ModTime()
	}
	return
}

func addMinecraftImports(dir, kind string, add func(launcherImportSource), manual bool) {
	if !safeImportDir(dir) {
		return
	}
	type version struct {
		id, game, kind, loader string
		used                   time.Time
	}
	versions := map[string]version{}
	if manual {
		id := filepath.Base(dir)
		game, loader, loaderVersion, used := readMinecraftImportVersion(filepath.Join(dir, id+".json"), id)
		add(launcherImportSource{Launcher: kind, Name: id, Game: game, Loader: loader, LoaderVersion: loaderVersion, Folder: dir, used: used})
	}
	versionsDir := filepath.Join(dir, "versions")
	for _, entry := range importChildren(versionsDir) {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		folder := filepath.Join(versionsDir, id)
		game, loader, loaderVersion, used := readMinecraftImportVersion(filepath.Join(folder, id+".json"), id)
		if loader == "" || !importGameID.MatchString(game) {
			continue
		}
		versions[id] = version{id, game, loader, loaderVersion, used}
	}
	byVersion := func(id string) version {
		if v, ok := versions[id]; ok {
			return v
		}
		game, loader, loaderVersion := importVersion(id, "")
		return version{id, game, loader, loaderVersion, time.Time{}}
	}
	profileCandidates := []launcherImportSource{}
	importedVersion := map[string]bool{}
	profileIDs := map[string]bool{}
	for _, filename := range []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json", "TLauncherProfiles.json"} {
		var profiles struct {
			Profiles map[string]struct {
				Name, GameDir, LastVersionID string
				LastUsed                     time.Time
			}
		}
		if !readImportJSON(filepath.Join(dir, filename), &profiles) {
			continue
		}
		for id, profile := range profiles.Profiles {
			v := byVersion(profile.LastVersionID)
			path := dir
			if profile.GameDir != "" {
				path = profile.GameDir
				if !filepath.IsAbs(path) {
					path = filepath.Join(dir, path)
				}
			}
			path = filepath.Clean(path)
			if profileIDs[id] || v.kind == "" || !safeImportDir(path) {
				continue
			}
			profileIDs[id] = true
			if sameLauncherPath(path, filepath.Join(versionsDir, v.id)) || sameLauncherPath(path, dir) && !hasImportContent(filepath.Join(versionsDir, v.id)) {
				importedVersion[v.id] = true
			}
			profileCandidates = append(profileCandidates, launcherImportSource{Launcher: kind, Name: profile.Name, Game: v.game, Loader: v.kind, LoaderVersion: v.loader, Folder: path, used: profile.LastUsed, profileKey: id})
		}
	}
	sort.Slice(profileCandidates, func(i, j int) bool {
		a, b := profileCandidates[i], profileCandidates[j]
		if a.used.Equal(b.used) {
			return a.profileKey < b.profileKey
		}
		return a.used.After(b.used)
	})
	profileFolders := map[string]bool{}
	for _, profile := range profileCandidates {
		folder := launcherPathKey(profile.Folder)
		if profileFolders[folder] {
			profile.VersionOnly = true
		} else {
			// Keep the first profile's old folder-based ID for existing imports.
			profileFolders[folder] = true
			profile.profileKey = ""
		}
		add(profile)
	}
	sorted := make([]version, 0, len(versions))
	for _, v := range versions {
		sorted = append(sorted, v)
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].used.Equal(sorted[j].used) {
			return sorted[i].id < sorted[j].id
		}
		return sorted[i].used.After(sorted[j].used)
	})
	if len(sorted) > 0 && !profileFolders[launcherPathKey(dir)] && hasImportContent(dir) {
		v := sorted[0]
		add(launcherImportSource{Launcher: kind, Game: v.game, Loader: v.kind, LoaderVersion: v.loader, Folder: dir, used: v.used})
		if !hasImportContent(filepath.Join(versionsDir, v.id)) {
			importedVersion[v.id] = true
		}
	}
	for _, entry := range importChildren(filepath.Join(dir, "home")) {
		path := filepath.Join(dir, "home", entry.Name())
		if !entry.IsDir() || !hasImportContent(path) {
			continue
		}
		label := strings.ToLower(entry.Name())
		for _, v := range sorted {
			major, rest, dotted := strings.Cut(v.game, ".")
			family := v.game
			if dotted {
				minor, _, _ := strings.Cut(rest, ".")
				family = major + "." + minor
			}
			if label == strings.ToLower(v.id) || label == v.game || label == family && v.kind == "vanilla" || label == v.kind+"-"+family || label == v.kind+"-"+v.game {
				add(launcherImportSource{Launcher: kind, Name: entry.Name(), Game: v.game, Loader: v.kind, LoaderVersion: v.loader, Folder: path, used: v.used})
				importedVersion[v.id] = true
				break
			}
		}
	}
	for _, v := range sorted {
		folder := filepath.Join(versionsDir, v.id)
		if !importedVersion[v.id] {
			add(launcherImportSource{Launcher: kind, Name: v.id, Game: v.game, Loader: v.kind, LoaderVersion: v.loader, Folder: folder, used: v.used, VersionOnly: !hasImportContent(folder)})
		}
	}
}

func hasImportContent(dir string) bool {
	if !safeImportDir(dir) {
		return false
	}
	for _, name := range importFolders {
		if len(importChildren(filepath.Join(dir, name))) != 0 {
			return true
		}
	}
	for _, name := range importRootFiles {
		if regularImportFile(filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}
