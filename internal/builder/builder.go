package builder

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/cache"
	"github.com/satyaprakashere/code-runner/internal/config"
)

// Build builds the target described by cfg with optional extra build flags.
// It checks the checksum cache to skip rebuilds when applicable, and records
// the new checksum upon a successful build.
func Build(cfg *config.Config, extraArgs []string) (string, error) {
	// 1. Check cached build
	if !cfg.IsDir {
		if cache.CheckChecksum(cfg.Filename, cfg.ChecksumFile, cfg.SuggestedOutputFile) {
			return cfg.SuggestedOutputFile, nil
		}
	}

	// 2. Dispatch build command
	var err error
	if cfg.IsDir {
		err = buildDirectory(cfg, extraArgs)
	} else {
		err = buildFile(cfg, extraArgs)
	}

	if err != nil {
		return "", err
	}

	// 3. Update checksum cache for single file on success
	if !cfg.IsDir {
		_ = cache.WriteChecksum(cfg.Filename, cfg.ChecksumFile)
	}

	return cfg.SuggestedOutputFile, nil
}

func buildDirectory(cfg *config.Config, extraArgs []string) error {
	switch cfg.Language {
	case "go":
		return buildGo(cfg, extraArgs)
	case "rs":
		return buildRust(cfg, extraArgs)
	case "zig":
		return buildZig(cfg, extraArgs)
	case "clj":
		return buildClojure(cfg, extraArgs)
	case "maven":
		return buildMaven(cfg, extraArgs)
	case "gradle":
		return buildGradle(cfg, extraArgs)
	case "js", "ts", "bun", "deno":
		return buildNodeJS(cfg, extraArgs)
	case "py":
		return buildPython(cfg, extraArgs)
	case "ex":
		return buildElixir(cfg, extraArgs)
	case "swift":
		return buildSwift(cfg, extraArgs)
	case "odin":
		return buildOdin(cfg, extraArgs)
	case "thor":
		return buildThor(cfg, extraArgs)
	case "ocaml":
		return buildOCaml(cfg, extraArgs)
	case "loki":
		return buildLoki(cfg, extraArgs)
	case "vsk", "vasuki", "pad", "padini":
		return buildVasuki(cfg, extraArgs)
	case "rek", "rekursion", "qp", "qpure", "al", "aloha", "prakrit", "prak", "sa", "awa", "awadhi", "rhtml", "rcss", "oden":
		return buildRekursion(cfg, extraArgs)
	default:
		return fmt.Errorf("no project build command defined for directory: %s", cfg.Filename)
	}
}

func buildFile(cfg *config.Config, extraArgs []string) error {
	base := filepath.Base(cfg.Filename)
	ext := strings.ToLower(filepath.Ext(cfg.Filename))

	switch {
	case ext == ".go":
		return buildGo(cfg, extraArgs)
	case ext == ".odin":
		return buildOdin(cfg, extraArgs)
	case ext == ".thor":
		return buildThor(cfg, extraArgs)
	case ext == ".rs":
		return buildRust(cfg, extraArgs)
	case ext == ".cpp" || ext == ".cc" || ext == ".cxx":
		return buildCpp(cfg, extraArgs)
	case ext == ".c":
		return buildC(cfg, extraArgs)
	case ext == ".swift" || base == "Package.swift":
		return buildSwift(cfg, extraArgs)
	case ext == ".zig":
		return buildZig(cfg, extraArgs)
	case ext == ".java":
		return buildJava(cfg, extraArgs)
	case ext == ".kt":
		return buildKotlin(cfg, extraArgs)
	case ext == ".scala":
		return buildScala(cfg, extraArgs)
	case ext == ".m":
		return buildObjC(cfg, extraArgs)
	case ext == ".gleam":
		return buildGleam(cfg, extraArgs)
	case ext == ".ml" || ext == ".mli" || base == "dune-project" || base == "dune":
		return buildOCaml(cfg, extraArgs)
	case ext == ".ex" || ext == ".exs" || base == "mix.exs":
		return buildElixir(cfg, extraArgs)
	case ext == ".erl" || ext == ".escript" || base == "rebar.config":
		return buildErlang(cfg, extraArgs)
	case ext == ".hs" || ext == ".lhs":
		return buildHaskell(cfg, extraArgs)
	case ext == ".clj" || ext == ".cljs" || ext == ".cljc" || ext == ".edn" ||
		base == "deps.edn" || base == "project.clj" || base == "bb.edn" ||
		base == "nbb.edn" || base == "shadow-cljs.edn" || base == "squint.edn":
		return buildClojure(cfg, extraArgs)
	case base == "pom.xml":
		return buildMaven(cfg, extraArgs)
	case base == "build.gradle" || base == "build.gradle.kts":
		return buildGradle(cfg, extraArgs)
	case ext == ".js" || ext == ".jsx" || ext == ".ts" || ext == ".tsx" ||
		ext == ".mjs" || ext == ".cjs" || ext == ".mts" || ext == ".cts" ||
		base == "package.json" || base == "deno.json" || base == "deno.jsonc" ||
		base == "bunfig.toml" || base == "bun.lock" || base == "bun.lockb" ||
		strings.HasPrefix(base, "vite.config.") || strings.HasPrefix(base, "next.config."):
		return buildNodeJS(cfg, extraArgs)
	case ext == ".py" || base == "pyproject.toml":
		return buildPython(cfg, extraArgs)
	case ext == ".cs" || strings.HasSuffix(base, ".csproj") || strings.HasSuffix(base, ".sln"):
		return buildDotnet(cfg, extraArgs)
	case ext == ".rb" || base == "Gemfile":
		return buildRuby(cfg, extraArgs)
	case ext == ".php" || base == "composer.json":
		return buildPHP(cfg, extraArgs)
	case ext == ".mojo" || base == "mojoproject.toml":
		return buildMojo(cfg, extraArgs)
	case ext == ".dart" || base == "pubspec.yaml":
		return buildDart(cfg, extraArgs)
	case ext == ".lua":
		return buildLua(cfg, extraArgs)
	case ext == ".r" || ext == ".R":
		return buildR(cfg, extraArgs)
	case ext == ".pl":
		return buildPerl(cfg, extraArgs)
	case ext == ".tex":
		return buildLaTeX(cfg, extraArgs)
	case ext == ".loki":
		return buildLoki(cfg, extraArgs)
	case ext == ".vsk" || ext == ".vasuki" || ext == ".pad" || ext == ".padini":
		return buildVasuki(cfg, extraArgs)
	case ext == ".rek" || ext == ".rekursion" || rekursionDialectExts[ext] || base == "rekursion.conf":
		return buildRekursion(cfg, extraArgs)
	case ext == ".nim" || strings.HasSuffix(base, ".nimble"):
		return buildNim(cfg, extraArgs)
	case base == "Makefile":
		return buildMake(cfg, extraArgs)
	case base == "CMakeLists.txt":
		return buildCMake(cfg, extraArgs)
	case ext == ".sh" || ext == ".fish" || ext == ".zsh":
		return buildShell(cfg, extraArgs)
	default:
		return fmt.Errorf("no build command defined for this file type: %s", cfg.Filename)
	}
}
