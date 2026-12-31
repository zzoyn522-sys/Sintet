package workshop

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestOptimizationPlansAndRollsBackOnlyItsChanges(t *testing.T) {
	for _, changeAfterInstall := range []bool{false, true} {
		name := "rollback"
		if changeAfterInstall {
			name = "protect newer inventory"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			mods := filepath.Join(root, "mods")
			if err := os.Mkdir(mods, 0755); err != nil {
				t.Fatal(err)
			}
			optifine := filepath.Join(mods, "OptiFine_1.21.4.jar")
			if err := os.WriteFile(optifine, testJar(t, "optifine"), 0644); err != nil {
				t.Fatal(err)
			}
			options := filepath.Join(root, "options.txt")
			originalOptions := []byte("fullscreen:true\nrenderDistance:20\n")
			if err := os.WriteFile(options, originalOptions, 0644); err != nil {
				t.Fatal(err)
			}

			jar := sintedotTestMod(t, "fabric", "lithium", "1.0.0", "mixinextras", `">=0.4"`)
			digest := sha512.Sum512(jar)
			dependency := sintedotTestMod(t, "fabric", "fabric-api", "2.0.0", "", "")
			depDigest := sha512.Sum512(dependency)
			mixinextras := sintedotTestMod(t, "fabric", "mixinextras", "0.5.0", "", "")
			mixinDigest := sha512.Sum512(mixinextras)
			mixinextrasOld := sintedotTestMod(t, "fabric", "mixinextras", "0.3.0", "", "")
			if err := os.WriteFile(filepath.Join(mods, "mixinextras-legacy.jar"), mixinextrasOld, 0644); err != nil {
				t.Fatal(err)
			}
			var downloads, dependencyDownloads, mixinDownloads atomic.Int32
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				version := map[string]any{"id": "lithium-stable", "project_id": lithium.id, "version_type": "release",
					"name": "Lithium", "game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"},
					"dependencies": []any{map[string]string{"project_id": fabricAPI.id, "dependency_type": "required"}},
					"files": []any{map[string]any{"filename": "lithium.jar", "url": server.URL + "/download", "size": len(jar),
						"primary": true, "hashes": map[string]string{"sha512": hex.EncodeToString(digest[:])}}}}
				switch r.URL.Path {
				case "/project/" + lithium.id + "/version":
					beta := map[string]any{"id": "lithium-beta", "project_id": lithium.id, "version_type": "beta"}
					_ = json.NewEncoder(w).Encode([]any{beta, version})
				case "/version/lithium-stable":
					_ = json.NewEncoder(w).Encode(version)
				case "/project/" + lithium.id:
					_ = json.NewEncoder(w).Encode(map[string]string{"id": lithium.id, "title": "Lithium", "slug": "lithium"})
				case "/project/" + fabricAPI.id + "/version":
					release := map[string]any{"id": "api-stable", "project_id": fabricAPI.id, "version_type": "release",
						"name": "Fabric API", "game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"},
						"files": []any{map[string]any{"filename": "fabric-api.jar", "url": server.URL + "/dependency", "size": len(dependency),
							"primary": true, "hashes": map[string]string{"sha512": hex.EncodeToString(depDigest[:])}}}}
					beta := map[string]any{"id": "api-beta", "project_id": fabricAPI.id, "version_type": "beta",
						"game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"}, "files": release["files"]}
					_ = json.NewEncoder(w).Encode([]any{beta, release})
				case "/project/" + fabricAPI.id:
					_ = json.NewEncoder(w).Encode(map[string]string{"id": fabricAPI.id, "title": "Fabric API", "slug": "fabric-api"})
				case "/search":
					_ = json.NewEncoder(w).Encode(map[string]any{"total_hits": 1, "hits": []any{map[string]any{
						"project_id": "mixinextras-project", "title": "MixinExtras", "slug": "mixinextras", "categories": []string{"fabric"},
					}}})
				case "/project/mixinextras-project/version":
					_ = json.NewEncoder(w).Encode([]any{map[string]any{"id": "mixinextras-stable", "project_id": "mixinextras-project",
						"version_type": "release", "name": "MixinExtras", "game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"},
						"files": []any{map[string]any{"filename": "mixinextras.jar", "url": server.URL + "/mixinextras",
							"size": len(mixinextras), "primary": true, "hashes": map[string]string{"sha512": hex.EncodeToString(mixinDigest[:])}}}}})
				case "/project/mixinextras-project":
					_ = json.NewEncoder(w).Encode(map[string]string{"id": "mixinextras-project", "title": "MixinExtras", "slug": "mixinextras"})
				case "/version/mixinextras-stable":
					_ = json.NewEncoder(w).Encode(map[string]any{"id": "mixinextras-stable", "project_id": "mixinextras-project",
						"version_type": "release", "name": "MixinExtras", "game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"},
						"files": []any{map[string]any{"filename": "mixinextras.jar", "url": server.URL + "/mixinextras",
							"size": len(mixinextras), "primary": true, "hashes": map[string]string{"sha512": hex.EncodeToString(mixinDigest[:])}}}})
				case "/project/" + ferrite.id + "/version", "/project/" + modernFix.id + "/version", "/project/" + lux.id + "/version":
					_, _ = w.Write([]byte("[]"))
				case "/download":
					downloads.Add(1)
					_, _ = w.Write(jar)
				case "/dependency":
					dependencyDownloads.Add(1)
					_, _ = w.Write(dependency)
				case "/mixinextras":
					mixinDownloads.Add(1)
					_, _ = w.Write(mixinextras)
				default:
					t.Errorf("unexpected catalogue request %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := New("")
			client.Modrinth = server.URL
			manager := NewManager(client)
			manager.OptimizationCacheDir = t.TempDir()
			target := Target{ID: "build-test", Game: "1.21.4", Loader: "fabric", Directory: root}
			plan, err := manager.PrepareOptimization(t.Context(), target, true)
			if err != nil || plan.ID == "" || len(plan.Entries) != 2 || plan.Entries[0].Version.ID != "lithium-stable" ||
				plan.Entries[1].Version.ID != "api-stable" || !plan.Optimization.Java {
				t.Fatalf("unexpected plan: %+v, %v", plan, err)
			}
			installed := filepath.Join(mods, "lithium.jar")
			if _, err := os.Stat(installed); !os.IsNotExist(err) || OptimizationEnabled(root) {
				t.Fatal("preview modified the build")
			}
			if _, err := manager.ApplyOptimization(t.Context(), plan.ID, target, true, 0, ""); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(installed); err != nil || !bytes.Equal(data, jar) || !OptimizationEnabled(root) {
				t.Fatal("approved changes did not apply", err)
			}
			if data, err := os.ReadFile(filepath.Join(mods, "fabric-api.jar")); err != nil || !bytes.Equal(data, dependency) {
				t.Fatal("required dependency did not install", err)
			}
			if data, err := os.ReadFile(filepath.Join(mods, "mixinextras.jar")); err != nil || !bytes.Equal(data, mixinextras) {
				t.Fatal("JAR-declared dependency was not resolved", err)
			}
			emptyPlan, err := manager.PrepareOptimization(t.Context(), target, true)
			if err != nil || emptyPlan.ID != "" || !emptyPlan.Optimization.Rollback {
				t.Fatalf("optimization should be up to date: %+v, %v", emptyPlan, err)
			}
			if data, err := os.ReadFile(options); err != nil || !bytes.Equal(data, originalOptions) {
				t.Fatal("graphics settings changed", err)
			}
			if changeAfterInstall {
				if err := os.WriteFile(filepath.Join(root, ".sintet-mods.json"), []byte("{}"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := RollbackOptimization(root); err == nil {
					t.Fatal("rollback would overwrite a changed registry")
				}
				return
			}
			if err := RollbackOptimization(root); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(installed); !os.IsNotExist(err) || OptimizationEnabled(root) {
				t.Fatal("optimization files survived rollback")
			}
			if data, err := os.ReadFile(filepath.Join(mods, "mixinextras-legacy.jar")); err != nil || !bytes.Equal(data, mixinextrasOld) {
				t.Fatal("rollback did not restore the replaced dependency", err)
			}
			if _, err := os.Stat(optifine); err != nil {
				t.Fatal("rollback removed an existing mod", err)
			}
			plan, err = manager.PrepareOptimization(t.Context(), target, true)
			if err != nil {
				t.Fatal(err)
			}
			// Corrupt just the dependency at the expected size. Only that file should be fetched again.
			depCache := filepath.Join(manager.OptimizationCacheDir, hex.EncodeToString(depDigest[:])+".jar")
			if err := os.WriteFile(depCache, make([]byte, len(dependency)), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := manager.ApplyOptimization(t.Context(), plan.ID, target, true, 0, ""); err != nil {
				t.Fatal(err)
			}
			if downloads.Load() != 1 || dependencyDownloads.Load() != 2 || mixinDownloads.Load() != 1 {
				t.Fatalf("unexpected network requests: mod=%d catalog-dependency=%d JAR-dependency=%d", downloads.Load(), dependencyDownloads.Load(), mixinDownloads.Load())
			}
			if data, err := os.ReadFile(depCache); err != nil || !bytes.Equal(data, dependency) {
				t.Fatal("invalid cache entry was not replaced", err)
			}
		})
	}
}

func TestOptimizationRejectsUnresolvedJarDependency(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "mods"), 0755); err != nil {
		t.Fatal(err)
	}
	target := Target{Directory: root, Game: "1.21.4", Loader: "fabric", LoaderVersion: "0.14.0"}
	file := "optimize.jar"
	if err := os.WriteFile(filepath.Join(stage, file), sintedotTestMod(t, "fabric", "optimize", "1.0.0", "fabricloader", `">=0.16"`), 0644); err != nil {
		t.Fatal(err)
	}
	mods := map[string]Installed{"optimize": {Filename: file}}
	if err := validateOptimizationJars(t.Context(), target, stage, mods); err == nil {
		t.Fatal("accepted a mod requiring a newer loader")
	}
	target.LoaderVersion = "0.16.0"
	if err := validateOptimizationJars(t.Context(), target, stage, mods); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, file), sintedotTestMod(t, "fabric", "optimize", "1.0.0", "requiredmod", `">=2"`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := validateOptimizationJars(t.Context(), target, stage, mods); err == nil {
		t.Fatal("accepted a missing dependency")
	}
	if err := os.WriteFile(filepath.Join(root, "mods", "dependency.jar"), sintedotTestMod(t, "fabric", "requiredmod", "2.1.0", "", ""), 0644); err != nil {
		t.Fatal(err)
	}
	if err := validateOptimizationJars(t.Context(), target, stage, mods); err != nil {
		t.Fatal(err)
	}
}

func TestOptimizationKeepsVerifiedGroups(t *testing.T) {
	root, stage := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "mods"), 0755); err != nil {
		t.Fatal(err)
	}
	target := Target{Directory: root, Game: "1.21.4", Loader: "fabric"}
	files := map[string][]byte{
		"good.jar": testJar(t, "good"),
		"bad.jar":  sintedotTestMod(t, "fabric", "bad", "1.0", "missing", `"*"`),
	}
	for file, data := range files {
		if err := os.WriteFile(filepath.Join(stage, file), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	report := &OptimizationReport{}
	plan := Plan{Target: target, Optimization: &OptimizationPlan{}, optimizationReport: report,
		optimizationGroups: [][]string{{"bad"}, {"good"}}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			_, _ = w.Write([]byte(`{"total_hits":0,"hits":[]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	manager := NewManager(New(""))
	manager.Client.Modrinth = server.URL
	accepted, _, err := manager.selectVerifiedOptimization(t.Context(), plan, stage, map[string]Installed{
		"good": {Filename: "good.jar"}, "bad": {Filename: "bad.jar"},
	})
	if err != nil || len(accepted) != 1 || accepted["good"].Filename == "" || len(report.Skipped) != 1 {
		t.Fatalf("independent optimization was lost: %+v, %+v, %v", accepted, report, err)
	}
}
