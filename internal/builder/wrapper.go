package builder

import (
	"fmt"
	"os"
	"path/filepath"
)

// CreateProjectWrapper creates an executable wrapper script that changes directory to workingDir
// and executes runCmd forwarding any additional CLI arguments.
func CreateProjectWrapper(outputFile, workingDir, runCmd string) error {
	dir := filepath.Dir(outputFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory for wrapper %s: %w", dir, err)
	}

	content := fmt.Sprintf(`#!/bin/bash
# CodeRunner Project/Interpreted Wrapper
cd %q
exec %s "$@"
`, workingDir, runCmd)

	if err := os.WriteFile(outputFile, []byte(content), 0755); err != nil {
		return fmt.Errorf("failed to write wrapper script %s: %w", outputFile, err)
	}

	return nil
}
