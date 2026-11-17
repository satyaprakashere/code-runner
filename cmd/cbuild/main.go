package main

import (
	"fmt"
	"os"

	"github.com/satyaprakashere/code-runner/internal/builder"
	"github.com/satyaprakashere/code-runner/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <source_file_or_dir> [additional_flags...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s main.go\n", os.Args[0])
		os.Exit(1)
	}

	target := os.Args[1]
	extraArgs := os.Args[2:]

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

	// CodeRunner contract: human message on stderr, output binary path on stdout
	fmt.Fprintln(os.Stderr, "Build successful")
	fmt.Println(outputPath)
}
