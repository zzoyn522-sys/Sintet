package launcher

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestCustomJVMArguments(t *testing.T) {
	args, err := parseJVMArguments(`-XX:+UseSerialGC -Dtest="C:\Program Files\Java" --add-opens java.base/java.lang=ALL-UNNAMED`)
	want := []string{"-XX:+UseSerialGC", `-Dtest=C:\Program Files\Java`, "--add-opens=java.base/java.lang=ALL-UNNAMED"}
	if err != nil || !slices.Equal(args, want) {
		t.Fatalf("got %q, %v; want %q", args, err, want)
	}
	generated := []string{"-Xmx4096M", "-XX:+UseG1GC", "-Dother=true"}
	resolved := applyGlobalJVMArguments(generated, args)
	if !slices.Equal(resolved, append([]string{"-Xmx4096M", "-Dother=true"}, want...)) {
		t.Fatalf("wrong launch flags: %v", resolved)
	}
	for _, input := range []string{`-Dkey="unterminated`, "-jar evil.jar", "--add-opens", "-Xmx2G", "-XX:OnError=cmd", "@flags.txt"} {
		if _, err := parseJVMArguments(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestCheckCustomJVMArgumentsWithJava(t *testing.T) {
	java := os.Getenv("SINTET_TEST_JAVA")
	if java == "" {
		t.Skip("set SINTET_TEST_JAVA to a Java executable")
	}
	service := New(t.TempDir())
	check, err := service.CheckJVMArguments(context.Background(), "", java, "zgc", "-XX:+UseSerialGC -Dtest=\"two words\"")
	if err != nil || check.JavaVersion == "" {
		t.Fatalf("expected usable arguments, got %+v %v", check, err)
	}
	_, err = service.CheckJVMArguments(context.Background(), "", java, "", "-XX:+NoSuchSintetVMFlag")
	if err == nil || !strings.Contains(err.Error(), "NoSuchSintetVMFlag") {
		t.Fatalf("missing JVM error for unknown option: %v", err)
	}
}
