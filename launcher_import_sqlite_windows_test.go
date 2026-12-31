package main

import (
	"golang.org/x/sys/windows"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestLauncherImportReadsModrinthDatabaseWithoutTouchingAccounts(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "profiles", "Fabric Pack")
	importFixtureFile(t, dir, "mods/example.jar", "test mod")
	dll := windows.NewLazySystemDLL("winsqlite3.dll")
	if err := dll.Load(); err != nil {
		t.Skip("Windows SQLite is unavailable", err)
	}
	path, _ := windows.BytePtrFromString(filepath.Join(root, "app.db"))
	var db uintptr
	open, _, _ := dll.NewProc("sqlite3_open_v2").Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&db)), 6, 0)
	if open != 0 {
		t.Fatalf("could not create test database: %d", open)
	}
	sql, _ := windows.BytePtrFromString("CREATE TABLE instances(id TEXT, path TEXT, name TEXT, applied_content_set_id TEXT);" +
		"CREATE TABLE instance_content_sets(id TEXT, instance_id TEXT, game_version TEXT, loader TEXT, loader_version TEXT);" +
		"INSERT INTO instances VALUES ('one','Fabric Pack','Modrinth Fabric','content');" +
		"INSERT INTO instance_content_sets VALUES ('content','one','1.21.1','fabric','0.16.14');")
	result, _, _ := dll.NewProc("sqlite3_exec").Call(db, uintptr(unsafe.Pointer(sql)), 0, 0, 0)
	dll.NewProc("sqlite3_close").Call(db)
	if result != 0 {
		t.Fatalf("could not prepare test database: %d", result)
	}
	sources := readModrinthImports(root)
	if len(sources) != 1 || sources[0].Name != "Modrinth Fabric" || sources[0].Folder != dir ||
		sources[0].Loader != "fabric" || sources[0].LoaderVersion != "0.16.14" {
		t.Fatalf("unexpected Modrinth profiles: %+v", sources)
	}
}
