package detect

import (
	"os"
	"path/filepath"
	"strings"
)

// FindProjectRoot searches upward from startDir for any file or directory
// matching one of the given markers (which can include glob patterns like "*.csproj").
// It returns the directory where the first match is found, or empty string and false.
func FindProjectRoot(startDir string, markers ...string) (string, bool) {
	if startDir == "" {
		return "", false
	}

	absDir, err := filepath.Abs(startDir)
	if err != nil {
		absDir = startDir
	}

	current := absDir
	for {
		if current == "" || current == "/" || current == "." {
			break
		}

		for _, marker := range markers {
			// marker may contain space-separated markers if passed like "pom.xml build.gradle"
			subMarkers := strings.Fields(marker)
			for _, m := range subMarkers {
				if matchMarker(current, m) {
					return current, true
				}
			}
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return "", false
}

func matchMarker(dir, marker string) bool {
	if strings.Contains(marker, "*") {
		matches, err := filepath.Glob(filepath.Join(dir, marker))
		return err == nil && len(matches) > 0
	}

	target := filepath.Join(dir, marker)
	_, err := os.Stat(target)
	return err == nil
}
