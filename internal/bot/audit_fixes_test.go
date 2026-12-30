package bot

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Regressão da auditoria: o edge-tts rodava sem timeout — um subprocesso
// travado segurava o worker para sempre.
func TestSynthesizeEdgeTTSRespectsTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake edge-tts precisa de /bin/sh")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "edge-tts"), []byte("#!/bin/sh\nexec sleep 5\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	prev := edgeTTSTimeout
	edgeTTSTimeout = 200 * time.Millisecond
	defer func() { edgeTTSTimeout = prev }()

	start := time.Now()
	if _, err := synthesizeEdgeTTS(t.TempDir(), "teste"); err == nil {
		t.Fatal("esperava erro de timeout, got nil")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("synthesizeEdgeTTS demorou %s; o timeout não foi aplicado", elapsed)
	}
}
