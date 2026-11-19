package builder

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/config"
)

func buildGo(cfg *config.Config, extraArgs []string) error {
	env := []string{"GOEXPERIMENT=simd,arenas"}
	if cfg.ProjectRoot != "" {
		if err := runCmdWithEnv(cfg.ProjectRoot, env, "go", "build", "."); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "env GOEXPERIMENT=simd,arenas go run .")
	}

	args := []string{"build", "-o", cfg.SuggestedOutputFile, cfg.Filename}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-gcflags", "-N -l")
	}
	return runCmdWithEnv("", env, "go", args...)
}

func buildRust(cfg *config.Config, extraArgs []string) error {
	if cfg.ProjectRoot != "" {
		if err := runCmd(cfg.ProjectRoot, "cargo", "build"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "cargo run --quiet")
	}

	cratename := strings.ReplaceAll(filepath.Base(cfg.SuggestedOutputFile), " ", "_")
	args := []string{"-C", "opt-level=0", "-C", "debuginfo=0", "-o", cfg.SuggestedOutputFile, "--crate-name", cratename, cfg.Filename}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-g")
	}
	return runCmd("", "rustc", args...)
}

func buildCpp(cfg *config.Config, extraArgs []string) error {
	args := []string{"-x", "c++", "-lc++", "-o", cfg.SuggestedOutputFile, "-std=c++23", "-Wall", "-Werror", cfg.Filename}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-g")
	}
	args = append(args, "-fno-caret-diagnostics", "-fno-diagnostics-show-option", "-fmessage-length=0")
	return runCmd("", "clang++", args...)
}

func buildC(cfg *config.Config, extraArgs []string) error {
	args := []string{"-o", cfg.SuggestedOutputFile, "-std=c23", "-Wall", "-Werror", cfg.Filename}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-g")
	}
	args = append(args, "-fno-caret-diagnostics", "-fno-diagnostics-show-option", "-fmessage-length=0")
	return runCmd("", "clang", args...)
}

func buildObjC(cfg *config.Config, extraArgs []string) error {
	args := []string{"-o", cfg.SuggestedOutputFile, "-fobjc-arc", "-framework", "Foundation", cfg.Filename}
	args = append(args, extraArgs...)
	return runCmd("", "clang", args...)
}

func buildZig(cfg *config.Config, extraArgs []string) error {
	if cfg.ProjectRoot != "" {
		args := append([]string{"build"}, extraArgs...)
		if err := runCmd(cfg.ProjectRoot, "zig", args...); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "zig build run")
	}

	args := []string{"build-exe", cfg.Filename, "-femit-bin=" + cfg.SuggestedOutputFile}
	args = append(args, extraArgs...)
	return runCmd("", "zig", args...)
}

func buildSwift(cfg *config.Config, extraArgs []string) error {
	if cfg.ProjectRoot != "" {
		if err := runCmd(cfg.ProjectRoot, "swift", "build"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "swift run")
	}

	args := []string{"-sdk", "macosx", "swiftc", "-Onone", "-o", cfg.SuggestedOutputFile, cfg.Filename}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-g")
	}
	return runCmd("", "xcrun", args...)
}
