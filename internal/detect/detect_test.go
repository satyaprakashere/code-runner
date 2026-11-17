package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindProjectRoot(t *testing.T) {
	tempDir := t.TempDir()

	// Structure:
	// tempDir/
	//   my-app/
	//     go.mod
	//     src/
	//       main.go
	//       nested/
	appDir := filepath.Join(tempDir, "my-app")
	srcDir := filepath.Join(appDir, "src", "nested")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}

	goModPath := filepath.Join(appDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module my-app\n"), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	root, found := FindProjectRoot(srcDir, "go.mod")
	if !found {
		t.Fatalf("expected to find project root, got none")
	}
	if root != appDir {
		t.Errorf("expected %s, got %s", appDir, root)
	}

	// Test multiple space-separated markers
	root, found = FindProjectRoot(srcDir, "Cargo.toml go.mod")
	if !found || root != appDir {
		t.Errorf("expected %s, got %s (found: %v)", appDir, root, found)
	}

	// Test glob pattern
	nimblePath := filepath.Join(appDir, "app.nimble")
	if err := os.WriteFile(nimblePath, []byte(""), 0644); err != nil {
		t.Fatalf("failed to write app.nimble: %v", err)
	}
	root, found = FindProjectRoot(srcDir, "*.nimble")
	if !found || root != appDir {
		t.Errorf("expected %s for glob *.nimble, got %s (found: %v)", appDir, root, found)
	}

	// Test non-existent marker
	_, found = FindProjectRoot(srcDir, "nonexistent.file")
	if found {
		t.Errorf("expected not found for nonexistent marker")
	}
}
