package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const divider = "----------------------------------------------------------------------"

// Run executes the compiled binary or project wrapper at outputFile, passing args,
// printing status headers/footers, and returning the exit code of the executed program.
func Run(outputFile string, args []string) (int, error) {
	if fi, err := os.Stat(outputFile); err != nil {
		return 1, fmt.Errorf("output file '%s' not found: %w", outputFile, err)
	} else if fi.IsDir() {
		return 1, fmt.Errorf("output '%s' is a directory; please re-build", outputFile)
	}

	// Ensure binary/wrapper is executable
	_ = os.Chmod(outputFile, 0755)

	displayName := filepath.Base(outputFile)
	if strings.HasSuffix(displayName, "_Project") {
		projName := strings.TrimSuffix(displayName, "_Project")
		fmt.Printf("Build successful. Running %s project...\n", projName)
	} else {
		fmt.Printf("Build successful. Running %s...\n", displayName)
	}

	fmt.Println(divider)

	cmd := exec.Command(outputFile, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	runErr := cmd.Run()

	fmt.Println(divider)

	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	fmt.Printf("Program exited with status %d\n", exitCode)
	return exitCode, runErr
}
