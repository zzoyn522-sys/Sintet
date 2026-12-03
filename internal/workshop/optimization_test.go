package workshop

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

			jar := testJar(t, "lithium")
			digest := sha512.Sum512(jar)
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				version := map[string]any{"id": "lithium-stable", "project_id": lithium.id, "version_type": "release",
					"name": "Lithium", "game_versions": []string{"1.21.4"}, "loaders": []string{"fabric"},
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
				case "/project/" + ferrite.id + "/version", "/project/" + modernFix.id + "/version", "/project/" + lux.id + "/version":
					_, _ = w.Write([]byte("[]"))
				case "/download":
					_, _ = w.Write(jar)
				default:
					t.Errorf("unexpected catalogue request %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			client := New("")
			client.Modrinth = server.URL
			manager := NewManager(client)
			target := Target{ID: "build-test", Game: "1.21.4", Loader: "fabric", Directory: root}
			plan, err := manager.PrepareOptimization(t.Context(), target, true)
			if err != nil || plan.ID == "" || len(plan.Entries) != 1 || plan.Entries[0].Version.ID != "lithium-stable" || !plan.Optimization.Java {
				t.Fatalf("unexpected plan: %+v, %v", plan, err)
			}
			installed := filepath.Join(mods, "lithium.jar")
			if _, err := os.Stat(installed); !os.IsNotExist(err) || OptimizationEnabled(root) {
				t.Fatal("preview modified the build")
			}
			if err := manager.ApplyOptimization(t.Context(), plan.ID, target, true); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(installed); err != nil || !bytes.Equal(data, jar) || !OptimizationEnabled(root) {
				t.Fatal("approved changes did not apply", err)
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
			if _, err := os.Stat(optifine); err != nil {
				t.Fatal("rollback removed an existing mod", err)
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

func TestOptimizationKeepsVerifiedGroupsAndWaitsForStartup(t *testing.T) {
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
	accepted, err := selectVerifiedOptimization(t.Context(), plan, stage, map[string]Installed{
		"good": {Filename: "good.jar"}, "bad": {Filename: "bad.jar"},
	})
	if err != nil || len(accepted) != 1 || accepted["good"].Filename == "" || len(report.Skipped) != 1 {
		t.Fatalf("independent optimization was lost: %+v, %+v, %v", accepted, report, err)
	}
	manager := NewManager(New(""))
	target.Loader = "vanilla"
	preview, err := manager.PrepareOptimization(t.Context(), target, true)
	if err != nil {
		t.Fatal(err)
	}
	refused := errors.New("did not reach title screen")
	_, err = manager.ApplyOptimizationChecked(t.Context(), preview.ID, target, true, 0, "",
		func(context.Context, Target, string, map[string]Installed, bool) error { return refused })
	if !errors.Is(err, refused) || OptimizationEnabled(root) || canRollbackOptimization(root) {
		t.Fatalf("the failed launch committed changes: %v", err)
	}
}
