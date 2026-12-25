package main

import (
	"strings"
	"testing"
)

func TestPixIrisSelectionPreservesUnrelatedPreferences(t *testing.T) {
	original := []byte("# Iris\r\nshaderPack=old.zip\r\nenableShaders=false\r\ncolorSpace=DCI_P3\r\n")
	selected := string(withPixShaderSelection(original, "Лёд shaders.zip", true))
	if !strings.Contains(selected, "shaderPack=\\u041b\\u0451\\u0434\\u0020shaders.zip") ||
		!strings.Contains(selected, "enableShaders=true") ||
		!strings.Contains(selected, "colorSpace=DCI_P3") || strings.Contains(selected, "old.zip") {
		t.Fatalf("unexpected Iris options: %q", selected)
	}
	off := string(withPixShaderSelection(original, "", false))
	if !strings.Contains(off, "shaderPack=old.zip") || !strings.Contains(off, "enableShaders=false") {
		t.Fatalf("turning shaders off lost the chosen pack: %q", off)
	}
}
