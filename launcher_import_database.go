package main

import "path/filepath"

func readModrinthImports(root string) []launcherImportSource {
	path := filepath.Join(root, "app.db")
	if !regularImportFile(path) {
		return nil
	}
	db, ok := openImportDatabase(path)
	if !ok {
		return nil
	}
	defer db.close()
	profiles := filepath.Join(root, "profiles")
	if rows := db.rows("SELECT custom_dir FROM settings LIMIT 1", 1, 1); len(rows) != 0 && safeImportDir(rows[0][0]) {
		profiles = filepath.Join(rows[0][0], "profiles")
	}
	rows := db.rows("SELECT i.path, i.name, c.game_version, c.loader, c.loader_version FROM instances i JOIN instance_content_sets c ON c.id=i.applied_content_set_id AND c.instance_id=i.id LIMIT 250", 5, 250)
	if len(rows) == 0 {
		rows = db.rows("SELECT path, name, game_version, loader, loader_version FROM profiles LIMIT 250", 5, 250)
	}
	sources := make([]launcherImportSource, 0, len(rows))
	for _, row := range rows {
		if !filepath.IsLocal(row[0]) || filepath.Clean(row[0]) == "." {
			continue
		}
		dir := filepath.Join(profiles, row[0])
		if sameLauncherPath(dir, profiles) || !pathWithin(profiles, dir) || !safeImportDir(dir) {
			continue
		}
		kind, version := normalizeImportLoader(row[3], row[2], row[4])
		sources = append(sources, launcherImportSource{Launcher: "modrinth", Name: row[1], Game: row[2], Loader: kind, LoaderVersion: version, Folder: dir, icon: filepath.Join(dir, "icon.png")})
	}
	return sources
}
