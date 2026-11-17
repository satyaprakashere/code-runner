package runner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunner(t *testing.T) {
	tempDir := t.TempDir()

	scriptPath := filepath.Join(tempDir, "test_bin")
	scriptContent := "#!/bin/sh\necho 'running test'\nexit 0\n"
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to write script: %v", err)
	}

	exitCode, err := Run(scriptPath, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exitCode != 0 {
		t.Errorf("expected exitCode 0, got %d", exitCode)
	}

	// Test non-zero exit code
	failScript := filepath.Join(tempDir, "fail_bin")
	failContent := "#!/bin/sh\nexit 42\n"
	if err := os.WriteFile(failScript, []byte(failContent), 0755); err != nil {
		t.Fatalf("failed to write fail script: %v", err)
	}

	exitCode, _ = Run(failScript, nil)
	if exitCode != 42 {
		t.Errorf("expected exitCode 42, got %d", exitCode)
	}
}
