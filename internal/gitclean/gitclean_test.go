package gitclean

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runCommand(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	return cmd.Run()
}

func setupTestRepo(t *testing.T) string {
	t.Helper()
	tempDir := t.TempDir()

	if err := runCommand(tempDir, "git", "init", "-b", "main"); err != nil {
		t.Fatalf("git init failed: %v", err)
	}
	_ = runCommand(tempDir, "git", "config", "user.name", "Tester")
	_ = runCommand(tempDir, "git", "config", "user.email", "tester@example.com")

	// Create 5 commits on main
	for i := 1; i <= 5; i++ {
		file := filepath.Join(tempDir, "file.txt")
		_ = os.WriteFile(file, []byte(strings.Repeat("data", i*1000)), 0644)
		_ = runCommand(tempDir, "git", "add", "file.txt")
		_ = runCommand(tempDir, "git", "commit", "-m", "commit on main")
	}

	// Create feature branch with 2 commits
	_ = runCommand(tempDir, "git", "checkout", "-b", "feature")
	_ = os.WriteFile(filepath.Join(tempDir, "feat.txt"), []byte("feat content"), 0644)
	_ = runCommand(tempDir, "git", "add", "feat.txt")
	_ = runCommand(tempDir, "git", "commit", "-m", "feat commit")

	// Create dev branch
	_ = runCommand(tempDir, "git", "checkout", "-b", "dev")
	_ = os.WriteFile(filepath.Join(tempDir, "dev.txt"), []byte("dev content"), 0644)
	_ = runCommand(tempDir, "git", "add", "dev.txt")
	_ = runCommand(tempDir, "git", "commit", "-m", "dev commit")

	// Back to main
	_ = runCommand(tempDir, "git", "checkout", "main")

	return tempDir
}

func TestCleanRepo(t *testing.T) {
	repoDir := setupTestRepo(t)

	// Clean repo
	opts := Options{
		Force: true,
	}

	res, err := CleanRepo(repoDir, opts)
	if err != nil {
		t.Fatalf("CleanRepo failed: %v", err)
	}

	if res.PrimaryBranch != "main" {
		t.Errorf("expected primary branch 'main', got '%s'", res.PrimaryBranch)
	}

	if len(res.DeletedBranches) != 2 {
		t.Errorf("expected 2 deleted branches, got %v", res.DeletedBranches)
	}

	if res.CommitCountAfter != 1 {
		t.Errorf("expected commit count 1, got %d", res.CommitCountAfter)
	}

	if !res.IsShallow {
		t.Errorf("expected repository to be shallow")
	}

	// Verify only main exists in git branch
	out, err := gitCmd(repoDir, "branch")
	if err != nil {
		t.Fatalf("git branch failed: %v", err)
	}
	branches := strings.Fields(out)
	if len(branches) != 2 || branches[0] != "*" || branches[1] != "main" {
		t.Errorf("expected only '* main', got: %v", branches)
	}
}

func TestCleanRepoDirtyTree(t *testing.T) {
	repoDir := setupTestRepo(t)

	// Make dirty
	_ = os.WriteFile(filepath.Join(repoDir, "dirty.txt"), []byte("dirty"), 0644)

	res, err := CleanRepo(repoDir, Options{Force: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Skipped {
		t.Errorf("expected repo to be skipped when dirty and Force is false")
	}
}

func TestFindGitRepos(t *testing.T) {
	tempDir := t.TempDir()

	repo1 := filepath.Join(tempDir, "proj1")
	repo2 := filepath.Join(tempDir, "sub", "proj2")
	_ = os.MkdirAll(repo1, 0755)
	_ = os.MkdirAll(repo2, 0755)

	_ = runCommand(repo1, "git", "init", "-b", "main")
	_ = runCommand(repo2, "git", "init", "-b", "main")

	repos, err := FindGitRepos(tempDir)
	if err != nil {
		t.Fatalf("FindGitRepos failed: %v", err)
	}

	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d: %v", len(repos), repos)
	}
}
