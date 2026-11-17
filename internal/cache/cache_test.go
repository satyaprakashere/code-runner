package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCacheChecksum(t *testing.T) {
	tempDir := t.TempDir()

	srcFile := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(srcFile, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatalf("failed to write src file: %v", err)
	}

	checksumFile := filepath.Join(tempDir, "main_go.sha256")
	outputFile := filepath.Join(tempDir, "main_go")

	// Output doesn't exist yet, should return false
	if CheckChecksum(srcFile, checksumFile, outputFile) {
		t.Errorf("expected CheckChecksum to return false when output file does not exist")
	}

	// Create mock output file
	if err := os.WriteFile(outputFile, []byte("binary content"), 0755); err != nil {
		t.Fatalf("failed to write output file: %v", err)
	}

	// Write checksum
	if err := WriteChecksum(srcFile, checksumFile); err != nil {
		t.Fatalf("failed to write checksum: %v", err)
	}

	// Now it should match
	if !CheckChecksum(srcFile, checksumFile, outputFile) {
		t.Errorf("expected CheckChecksum to return true")
	}

	// Modify source file -> checksum should now fail
	if err := os.WriteFile(srcFile, []byte("package main\n// modified\n"), 0644); err != nil {
		t.Fatalf("failed to modify src file: %v", err)
	}
	if CheckChecksum(srcFile, checksumFile, outputFile) {
		t.Errorf("expected CheckChecksum to return false after modifying source")
	}
}
