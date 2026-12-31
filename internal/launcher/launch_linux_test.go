package launcher

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxMinecraftLaunchPlan(t *testing.T) {
	root := t.TempDir()
	service := New(root)
	var p Profile
	p.ID = "test"
	p.MainClass = "net.minecraft.client.main.Main"
	p.JavaVersion.MajorVersion = 21
	for _, platform := range []string{"windows", "linux"} {
		rule := Rule{Action: "allow"}
		rule.OS.Name = platform
		lib := Library{Name: "example:demo:1", Rules: []Rule{rule}, Natives: map[string]string{"linux": "natives-linux", "windows": "natives-windows"}}
		lib.Downloads.Artifact = File{Path: platform + ".jar"}
		lib.Downloads.Classifiers = map[string]File{"natives-linux": {Path: "native-linux.jar"}, "natives-windows": {Path: "native-win.jar"}}
		p.Libraries = append(p.Libraries, lib)
	}
	r, err := service.plan(context.Background(), p, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.NativeJars) != 1 || r.NativeJars[0] != "libraries/native-linux.jar" || len(r.Classpath) != 2 || filepath.Base(r.Classpath[0]) != "linux.jar" {
		t.Fatalf("bad plan: %+v", r)
	}
	r.ID = p.ID
	dir := filepath.Join(root, "runtime", "java-21", "jdk", "bin")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "java")
	if err := os.WriteFile(file, []byte("fixture"), 0755); err != nil {
		t.Fatal(err)
	}
	r.Java, err = service.ensureJava(context.Background(), 21)
	if err != nil || r.Java != file {
		t.Fatalf("java: %q %v", r.Java, err)
	}
	spec, err := service.buildLaunch(r, "LinuxPlayer", LaunchOptions{MemoryMB: 2048, Width: 1280, Height: 720})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Java != file || !strings.Contains(strings.Join(spec.Args, " "), strings.Join(r.Classpath, ":")) {
		t.Fatalf("bad args %+v", spec)
	}
}

// An optional local archive keeps the default test suite offline.
func TestLinuxTemurinRuntime(t *testing.T) {
	archive := os.Getenv("SINTET_TEST_JRE21")
	if archive == "" {
		t.Skip("set SINTET_TEST_JRE21 to a verified Linux x64 Temurin 21 JRE tar.gz")
	}
	root := t.TempDir()
	dest := filepath.Join(root, "runtime", "java-21")
	if err := os.MkdirAll(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err := extractJavaTar(t.Context(), archive, dest); err != nil {
		t.Fatal(err)
	}
	service := New(root)
	java, err := service.ensureJava(t.Context(), 21)
	if err != nil {
		t.Fatal(err)
	}
	// Use the JVM's version probe in place of a client JAR. This exercises
	// command construction and native execution without downloading the game.
	r := Receipt{ID: "probe", Java: java, Profile: Profile{MainClass: "-version"}, Classpath: []string{"a.jar", "b.jar"}}
	r.Profile.JavaVersion.MajorVersion = 21
	spec, err := service.buildLaunch(r, "LinuxPlayer", LaunchOptions{MemoryMB: 1024, MinMemoryMB: 512, Width: 1280, Height: 720})
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), spec.Java, spec.Args...).CombinedOutput()
	if err != nil || !strings.Contains(string(out), `version "21`) {
		t.Fatalf("JVM: %v %s", err, out)
	}
	t.Log(string(out))
}
