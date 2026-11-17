package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/gitclean"
)

func main() {
	dryRun := flag.Bool("n", false, "Dry run preview without deleting")
	flag.BoolVar(dryRun, "dry-run", false, "Dry run preview without deleting")

	force := flag.Bool("f", false, "Force cleanup even if working tree is dirty")
	flag.BoolVar(force, "force", false, "Force cleanup even if working tree is dirty")

	verbose := flag.Bool("v", false, "Verbose output showing details")
	flag.BoolVar(verbose, "verbose", false, "Verbose output showing details")

	recursive := flag.Bool("r", false, "Scan directory recursively for all git repositories")
	flag.BoolVar(recursive, "recursive", false, "Scan directory recursively for all git repositories")

	preferredBranch := flag.String("b", "", "Preferred primary branch to keep (default: main or master)")
	flag.StringVar(preferredBranch, "branch", "", "Preferred primary branch to keep (default: main or master)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Universal Git Cleaner\n")
		fmt.Fprintf(os.Stderr, "Cleans git objects except the main/master branch with history only up to depth 1.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  gitclean [options] [path...]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  gitclean                # Clean current git repository\n")
		fmt.Fprintf(os.Stderr, "  gitclean -n             # Preview changes for current repository\n")
		fmt.Fprintf(os.Stderr, "  gitclean -r ~/projects  # Recursively clean all git repos in ~/projects\n")
	}

	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"."}
	}

	opts := gitclean.Options{
		DryRun:          *dryRun,
		Force:           *force,
		Verbose:         *verbose,
		PreferredBranch: *preferredBranch,
		PruneTags:       true,
	}

	var targets []string
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: invalid path '%s': %v\n", p, err)
			continue
		}

		if gitclean.IsGitRepo(abs) && !*recursive {
			targets = append(targets, abs)
		} else {
			// Find git repos under directory
			found, err := gitclean.FindGitRepos(abs)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error searching '%s': %v\n", abs, err)
				continue
			}
			targets = append(targets, found...)
		}
	}

	if len(targets) == 0 {
		fmt.Println("No git repositories found.")
		return
	}

	if *dryRun {
		fmt.Printf("🔍 [DRY RUN] Previewing git cleanup for %d repository(ies):\n\n", len(targets))
	} else {
		fmt.Printf("🧹 Cleaning git objects for %d repository(ies) (depth 1, main/master only):\n\n", len(targets))
	}

	var totalInitial, totalFinal, totalSaved int64
	cleanedCount := 0

	for _, repo := range targets {
		res, err := gitclean.CleanRepo(repo, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ [%s] Error: %v\n", filepath.Base(repo), err)
			continue
		}

		if res.Skipped {
			fmt.Printf("⚠️  [%s] Skipped: %s\n", filepath.Base(repo), res.SkipReason)
			continue
		}

		cleanedCount++
		totalInitial += res.InitialSize
		totalFinal += res.FinalSize
		totalSaved += res.BytesSaved

		action := "Cleaned"
		if *dryRun {
			action = "Would clean"
		}

		fmt.Printf("✓ [%s] %s (Branch: %s | Depth: %d -> %d | Size: %s -> %s | Saved: %s)\n",
			filepath.Base(repo),
			action,
			res.PrimaryBranch,
			res.CommitCountBefore,
			res.CommitCountAfter,
			gitclean.FormatBytes(res.InitialSize),
			gitclean.FormatBytes(res.FinalSize),
			gitclean.FormatBytes(res.BytesSaved),
		)

		if *verbose {
			if len(res.DeletedBranches) > 0 {
				fmt.Printf("    Deleted branches: %s\n", strings.Join(res.DeletedBranches, ", "))
			}
			if len(res.PrunedTags) > 0 {
				fmt.Printf("    Pruned tags: %s\n", strings.Join(res.PrunedTags, ", "))
			}
		}
	}

	fmt.Printf("\nSummary: %d cleaned, Initial: %s, Final: %s, Total saved: %s\n",
		cleanedCount,
		gitclean.FormatBytes(totalInitial),
		gitclean.FormatBytes(totalFinal),
		gitclean.FormatBytes(totalSaved),
	)
}
