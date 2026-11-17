package gitclean

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Options holds configuration for git repository cleaning.
type Options struct {
	DryRun          bool
	Force           bool
	Verbose         bool
	PreferredBranch string
	PruneTags       bool
}

// Result holds statistics and actions performed during cleaning.
type Result struct {
	RepoPath          string
	PrimaryBranch     string
	DeletedBranches   []string
	PrunedTags        []string
	InitialSize       int64
	FinalSize         int64
	CommitCountBefore int
	CommitCountAfter  int
	IsShallow         bool
	BytesSaved        int64
	Skipped           bool
	SkipReason        string
}

// IsGitRepo checks if a directory contains a .git repository.
func IsGitRepo(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, ".git"))
	if err == nil {
		return fi.IsDir() || fi.Mode().IsRegular() // regular file in case of git worktree / submodule
	}
	return false
}

// FindGitRepos finds all Git repository roots under startDir.
func FindGitRepos(startDir string) ([]string, error) {
	var repos []string

	err := filepath.WalkDir(startDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" {
				repos = append(repos, filepath.Dir(path))
				return filepath.SkipDir
			}
			// Skip hidden vendor / node_modules caches
			if name == "node_modules" || name == ".cache" || name == "target" || name == "vendor" {
				return filepath.SkipDir
			}
		}
		return nil
	})

	return repos, err
}

// CleanRepo cleans git objects in the repository at repoPath:
// - Keeps only main or master (or preferred branch).
// - Deletes all other local branches and stashes.
// - Sets git history depth to 1 (.git/shallow).
// - Prunes unreachable objects, reflog, and repacks aggressively.
func CleanRepo(repoPath string, opts Options) (*Result, error) {
	absPath, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, err
	}

	res := &Result{
		RepoPath: absPath,
	}

	// 1. Verify it's a git repo
	out, err := gitCmd(absPath, "rev-parse", "--is-inside-work-tree")
	if err != nil || strings.TrimSpace(out) != "true" {
		return nil, fmt.Errorf("'%s' is not a git repository", absPath)
	}

	// 2. Measure initial .git size
	gitDir, err := gitCmd(absPath, "rev-parse", "--git-dir")
	if err != nil {
		return nil, fmt.Errorf("failed to get git directory: %w", err)
	}
	gitDir = strings.TrimSpace(gitDir)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(absPath, gitDir)
	}

	res.InitialSize = getDirSize(gitDir)

	// 3. Check for uncommitted changes
	status, err := gitCmd(absPath, "status", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("failed to check git status: %w", err)
	}
	if strings.TrimSpace(status) != "" && !opts.Force && !opts.DryRun {
		res.Skipped = true
		res.SkipReason = "working tree has uncommitted changes (use --force to override)"
		return res, nil
	}

	// 4. Identify primary branch (main or master)
	branchesOut, err := gitCmd(absPath, "for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, fmt.Errorf("failed to list local branches: %w", err)
	}
	branches := strings.Fields(branchesOut)
	if len(branches) == 0 {
		res.Skipped = true
		res.SkipReason = "no local branches found"
		return res, nil
	}

	primaryBranch := choosePrimaryBranch(branches, opts.PreferredBranch)
	res.PrimaryBranch = primaryBranch

	// Initial commit count on primary branch
	countOut, _ := gitCmd(absPath, "rev-list", "--count", primaryBranch)
	fmt.Sscanf(strings.TrimSpace(countOut), "%d", &res.CommitCountBefore)

	// Determine branches to delete
	for _, b := range branches {
		if b != primaryBranch {
			res.DeletedBranches = append(res.DeletedBranches, b)
		}
	}

	// Tags to prune
	tagsOut, _ := gitCmd(absPath, "tag")
	allTags := strings.Fields(tagsOut)
	headSHA, _ := gitCmd(absPath, "rev-parse", primaryBranch)
	headSHA = strings.TrimSpace(headSHA)

	for _, t := range allTags {
		tSHA, _ := gitCmd(absPath, "rev-list", "-n", "1", t)
		if strings.TrimSpace(tSHA) != headSHA {
			res.PrunedTags = append(res.PrunedTags, t)
		}
	}

	if opts.DryRun {
		res.CommitCountAfter = 1
		res.FinalSize = res.InitialSize // preview
		res.BytesSaved = 0
		res.IsShallow = true
		return res, nil
	}

	// 5. Checkout primary branch
	if _, err := gitCmd(absPath, "checkout", primaryBranch); err != nil {
		return nil, fmt.Errorf("failed to checkout '%s': %w", primaryBranch, err)
	}

	// 6. Delete other local branches
	for _, b := range res.DeletedBranches {
		_, _ = gitCmd(absPath, "branch", "-D", b)
	}

	// 7. Clear stashes
	_, _ = gitCmd(absPath, "stash", "clear")

	// 8. Prune tags not on HEAD
	for _, t := range res.PrunedTags {
		_, _ = gitCmd(absPath, "tag", "-d", t)
	}

	// 9. Shallow history to depth 1
	shallowFile := filepath.Join(gitDir, "shallow")
	if err := os.WriteFile(shallowFile, []byte(headSHA+"\n"), 0644); err != nil {
		return nil, fmt.Errorf("failed to write shallow boundary: %w", err)
	}

	// 10. Expire reflogs & worktrees
	_, _ = gitCmd(absPath, "reflog", "expire", "--expire=now", "--all")

	// 11. Prune and repack aggressively
	_, _ = gitCmd(absPath, "prune", "--expire=now")
	_, _ = gitCmd(absPath, "repack", "-a", "-d", "-f", "--depth=1", "--window=1")
	_, _ = gitCmd(absPath, "prune-packed")
	_, _ = gitCmd(absPath, "gc", "--prune=now")

	// 12. Final stats
	res.FinalSize = getDirSize(gitDir)
	if res.InitialSize > res.FinalSize {
		res.BytesSaved = res.InitialSize - res.FinalSize
	}
	res.CommitCountAfter = 1

	isShallowOut, _ := gitCmd(absPath, "rev-parse", "--is-shallow-repository")
	res.IsShallow = strings.TrimSpace(isShallowOut) == "true"

	return res, nil
}

func choosePrimaryBranch(branches []string, preferred string) string {
	if preferred != "" {
		for _, b := range branches {
			if b == preferred {
				return b
			}
		}
	}

	hasMain := false
	hasMaster := false
	for _, b := range branches {
		if b == "main" {
			hasMain = true
		} else if b == "master" {
			hasMaster = true
		}
	}

	if hasMain {
		return "main"
	}
	if hasMaster {
		return "master"
	}
	return branches[0]
}

func gitCmd(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	err := cmd.Run()
	if err != nil {
		return stdout.String(), fmt.Errorf("git %v failed: %s (%w)", args, strings.TrimSpace(stderr.String()), err)
	}
	return stdout.String(), nil
}

func getDirSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				total += fi.Size()
			}
		}
		return nil
	})
	return total
}

// FormatBytes formats byte count into human-readable string (KB, MB, GB).
func FormatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
