package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigSingleFile(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	srcFile := filepath.Join(tempDir, "test.go")
	if err := os.WriteFile(srcFile, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	cfg, err := LoadConfig(srcFile)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	expectedOutput := filepath.Join(tempDir, "CodeRunner", "test_go")
	if cfg.SuggestedOutputFile != expectedOutput {
		t.Errorf("expected SuggestedOutputFile %s, got %s", expectedOutput, cfg.SuggestedOutputFile)
	}
	if cfg.ChecksumFile != expectedOutput+".sha256" {
		t.Errorf("expected ChecksumFile %s.sha256, got %s", expectedOutput, cfg.ChecksumFile)
	}
	if cfg.Language != "go" {
		t.Errorf("expected Language 'go', got '%s'", cfg.Language)
	}
}

func TestConfigProject(t *testing.T) {
	tempDir := t.TempDir()
	t.Setenv("CR_TMPDIR", tempDir)

	projectDir := filepath.Join(tempDir, "my-app")
	srcDir := filepath.Join(projectDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}

	goMod := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goMod, []byte("module my-app\n"), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	mainGo := filepath.Join(srcDir, "main.go")
	if err := os.WriteFile(mainGo, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("failed to write main.go: %v", err)
	}

	cfg, err := LoadConfig(mainGo)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	expectedOutput := filepath.Join(tempDir, "CodeRunner", "my-app_Project")
	if cfg.SuggestedOutputFile != expectedOutput {
		t.Errorf("expected SuggestedOutputFile %s, got %s", expectedOutput, cfg.SuggestedOutputFile)
	}
	if cfg.ProjectRoot != projectDir {
		t.Errorf("expected ProjectRoot %s, got %s", projectDir, cfg.ProjectRoot)
	}
}
