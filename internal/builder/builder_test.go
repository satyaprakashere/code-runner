package builder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/satyaprakashere/code-runner/internal/config"
)

func TestBuildUnknownFileType(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	dummyFile := filepath.Join(tempDir, "test.unknown")
	if err := os.WriteFile(dummyFile, []byte("something"), 0644); err != nil {
		t.Fatalf("failed to write dummy file: %v", err)
	}

	cfg, err := config.LoadConfig(dummyFile)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	_, err = Build(cfg, nil)
	if err == nil {
		t.Errorf("expected build to fail for unknown file type")
	}
}

func TestBuildShellScript(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	shFile := filepath.Join(tempDir, "hello.sh")
	if err := os.WriteFile(shFile, []byte("echo 'hello from script'\n"), 0755); err != nil {
		t.Fatalf("failed to write shell file: %v", err)
	}

	cfg, err := config.LoadConfig(shFile)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	outputPath, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Output wrapper should exist and be executable
	fi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("expected output file to exist: %v", err)
	}
	if fi.Mode()&0111 == 0 {
		t.Errorf("expected output wrapper to be executable")
	}

	// Read content of wrapper
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read wrapper: %v", err)
	}
	if !strings.Contains(string(content), "hello.sh") {
		t.Errorf("expected wrapper to execute hello.sh, got: %s", string(content))
	}
}

func TestBuildGoSingleFileAndCache(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	goFile := filepath.Join(tempDir, "main.go")
	code := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"ok\")\n}\n"
	if err := os.WriteFile(goFile, []byte(code), 0644); err != nil {
		t.Fatalf("failed to write go file: %v", err)
	}

	cfg, err := config.LoadConfig(goFile)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	outputPath, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("first Build failed: %v", err)
	}

	// Verify checksum file was written
	if _, err := os.Stat(cfg.ChecksumFile); err != nil {
		t.Errorf("expected checksum file to exist at %s", cfg.ChecksumFile)
	}

	// Modify the binary's timestamp
	initialFi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}

	// Second build: should be cached (no error, returns same path)
	secondPath, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("second Build failed: %v", err)
	}
	if secondPath != outputPath {
		t.Errorf("expected %s, got %s", outputPath, secondPath)
	}

	secondFi, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}
	if secondFi.ModTime() != initialFi.ModTime() {
		t.Errorf("expected file not to be recompiled on cache hit")
	}
}

func TestBuildGoProject(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	projDir := filepath.Join(tempDir, "sample-go-proj")
	srcDir := filepath.Join(projDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}

	goMod := filepath.Join(projDir, "go.mod")
	if err := os.WriteFile(goMod, []byte("module sample\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	mainGo := filepath.Join(projDir, "main.go")
	if err := os.WriteFile(mainGo, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatalf("failed to write main.go: %v", err)
	}

	cfg, err := config.LoadConfig(filepath.Join(srcDir, "main.go"))
	// Wait: srcDir doesn't have main.go, projDir does
	cfg, err = config.LoadConfig(mainGo)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.ProjectRoot != projDir {
		t.Fatalf("expected project root %s, got %s", projDir, cfg.ProjectRoot)
	}

	outputPath, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if !strings.HasSuffix(outputPath, "sample-go-proj_Project") {
		t.Errorf("expected output to end with sample-go-proj_Project, got: %s", outputPath)
	}
}
