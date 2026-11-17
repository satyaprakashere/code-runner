package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/satyaprakashere/code-runner/internal/builder"
	"github.com/satyaprakashere/code-runner/internal/config"
	"github.com/satyaprakashere/code-runner/internal/runner"
)

func printUsage() {
	fmt.Fprintf(os.Stderr, "Universal Code Builder and Runner (Go Edition)\n\n")
	fmt.Fprintf(os.Stderr, "Usage:\n")
	fmt.Fprintf(os.Stderr, "  code-runner run <file_or_dir> [args...]\n")
	fmt.Fprintf(os.Stderr, "  code-runner build <file_or_dir> [flags...]\n\n")
	fmt.Fprintf(os.Stderr, "Or symlink/rename this binary to 'crun', 'run', 'cbuild', or 'build'.\n")
	os.Exit(1)
}

func main() {
	invokedAs := filepath.Base(os.Args[0])

	switch invokedAs {
	case "crun", "run":
		handleRun(os.Args[1:])
		return
	case "cbuild", "build":
		handleBuild(os.Args[1:])
		return
	}

	if len(os.Args) < 2 {
		printUsage()
	}

	switch os.Args[1] {
	case "run":
		handleRun(os.Args[2:])
	case "build":
		handleBuild(os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
	default:
		// Default to running if first argument is a file/dir
		handleRun(os.Args[1:])
	}
}

func handleRun(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: crun <source_file_or_dir> [args...]")
		os.Exit(1)
	}

	target := args[0]
	runArgs := args[1:]

	cfg, err := config.LoadConfig(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	outputPath, err := builder.Build(cfg, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Build failed: %v\n", err)
		os.Exit(1)
	}

	exitCode, _ := runner.Run(outputPath, runArgs)
	os.Exit(exitCode)
}

func handleBuild(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: cbuild <source_file_or_dir> [flags...]")
		os.Exit(1)
	}

	target := args[0]
	extraArgs := args[1:]

	cfg, err := config.LoadConfig(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	outputPath, err := builder.Build(cfg, extraArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Build failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Build successful")
	fmt.Println(outputPath)
}
