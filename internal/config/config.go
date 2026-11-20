package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/detect"
)

// Config holds all path and environment configuration for a single build/run.
type Config struct {
	Filename            string
	IsDir               bool
	Language            string
	ProjectRoot         string
	TmpDir              string
	UnsavedDir          string
	Encoding            string
	SuggestedOutputFile string
	ChecksumFile        string
}

// LoadConfig initializes Config from a filename (or directory) and environment variables.
func LoadConfig(targetFile string) (*Config, error) {
	if targetFile == "" {
		return nil, fmt.Errorf("no target file or directory provided")
	}

	absPath, err := filepath.Abs(targetFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve absolute path for %s: %w", targetFile, err)
	}

	fi, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("target '%s' not found: %w", targetFile, err)
	}

	tmpDir := os.Getenv("CR_TMPDIR")
	if tmpDir == "" {
		tmpDir = "/tmp"
	}
	unsavedDir := os.Getenv("CR_UNSAVED_DIR")
	if unsavedDir == "" {
		unsavedDir = tmpDir
	}
	encoding := os.Getenv("CR_ENCODING")
	if encoding == "" {
		encoding = "4" // UTF-8
	}

	cfg := &Config{
		Filename:   absPath,
		IsDir:      fi.IsDir(),
		TmpDir:     tmpDir,
		UnsavedDir: unsavedDir,
		Encoding:   encoding,
	}

	cfg.resolveLanguageAndRoot()
	cfg.resolveOutputPaths()

	return cfg, nil
}

func (c *Config) resolveLanguageAndRoot() {
	base := filepath.Base(c.Filename)
	dir := filepath.Dir(c.Filename)

	if c.IsDir {
		c.ProjectRoot = c.Filename
		// Infer language from marker files inside the directory
		markers := []struct {
			file string
			lang string
		}{
			{"go.mod", "go"},
			{"Cargo.toml", "rs"},
			{"deps.edn", "clj"},
			{"project.clj", "clj"},
			{"shadow-cljs.edn", "clj"},
			{"bb.edn", "clj"},
			{"pom.xml", "maven"},
			{"build.gradle", "gradle"},
			{"build.gradle.kts", "gradle"},
			{"package.json", "js"},
			{"deno.json", "js"},
			{"deno.jsonc", "js"},
			{"bunfig.toml", "js"},
			{"build.zig", "zig"},
			{"mix.exs", "ex"},
			{"pyproject.toml", "py"},
			{"requirements.txt", "py"},
			{"Package.swift", "swift"},
			{"thor.conf", "thor"},
			{"Makefile", "odin"},
			{"dune-project", "ocaml"},
			{"dune", "ocaml"},
			{"rekursion.conf", "rek"},
		}

		for _, m := range markers {
			if _, err := os.Stat(filepath.Join(c.Filename, m.file)); err == nil {
				c.Language = m.lang
				return
			}
		}
		c.Language = "unknown"
		return
	}

	// For files:
	ext := strings.TrimPrefix(filepath.Ext(c.Filename), ".")
	c.Language = strings.ToLower(ext)

	// Check if the filename itself is a known project marker
	knownProjectMarkers := map[string]string{
		"Makefile":         "make",
		"CMakeLists.txt":   "cmake",
		"pom.xml":          "maven",
		"build.gradle":     "gradle",
		"build.gradle.kts": "gradle",
		"package.json":     "js",
		"deno.json":        "js",
		"deno.jsonc":       "js",
		"bunfig.toml":      "js",
		"bun.lock":         "js",
		"bun.lockb":        "js",
		"Cargo.toml":       "rs",
		"deps.edn":         "clj",
		"project.clj":      "clj",
		"bb.edn":           "clj",
		"shadow-cljs.edn":  "clj",
		"nbb.edn":          "clj",
		"squint.edn":       "clj",
		"rebar.config":     "erl",
		"dune-project":     "ocaml",
		"dune":             "ocaml",
		"thor.conf":        "thor",
		"rekursion.conf":   "rek",
		"Package.swift":    "swift",
		"mix.exs":          "ex",
		"pyproject.toml":   "py",
		"requirements.txt": "py",
		"Gemfile":          "rb",
		"composer.json":    "php",
		"mojoproject.toml": "mojo",
		"pixi.toml":        "mojo",
		"pubspec.yaml":     "dart",
		"gleam.toml":       "gleam",
	}

	if lang, ok := knownProjectMarkers[base]; ok {
		c.Language = lang
		c.ProjectRoot = dir
		return
	}

	// Upward project root detection based on language extension
	var searchMarkers []string
	switch c.Language {
	case "go", "mod":
		searchMarkers = []string{"go.mod"}
	case "rs", "toml":
		searchMarkers = []string{"Cargo.toml"}
	case "zig":
		searchMarkers = []string{"build.zig"}
	case "java", "kt", "xml", "gradle", "kts":
		searchMarkers = []string{"pom.xml", "build.gradle", "build.gradle.kts"}
	case "js", "jsx", "ts", "tsx", "mjs", "cjs", "mts", "cts":
		searchMarkers = []string{"package.json", "deno.json", "deno.jsonc", "bunfig.toml"}
	case "clj", "cljs", "cljc", "edn":
		searchMarkers = []string{"deps.edn", "project.clj", "bb.edn", "shadow-cljs.edn", "nbb.edn", "squint.edn"}
	case "swift":
		searchMarkers = []string{"Package.swift"}
	case "ocaml", "ml", "mli":
		searchMarkers = []string{"dune-project", "dune"}
	case "nim", "nimble":
		searchMarkers = []string{"*.nimble"}
	case "erl", "config":
		searchMarkers = []string{"rebar.config"}
	case "ex", "exs":
		searchMarkers = []string{"mix.exs"}
	case "py":
		searchMarkers = []string{"pyproject.toml", "requirements.txt"}
	case "cs", "csproj", "sln":
		searchMarkers = []string{"*.csproj", "*.sln"}
	case "rb":
		searchMarkers = []string{"Gemfile"}
	case "php":
		searchMarkers = []string{"composer.json", "artisan"}
	case "mojo":
		searchMarkers = []string{"mojoproject.toml", "pixi.toml"}
	case "dart":
		searchMarkers = []string{"pubspec.yaml"}
	case "gleam":
		searchMarkers = []string{"gleam.toml"}
	case "odin":
		searchMarkers = []string{"Makefile", "ols.json"}
	case "thor":
		searchMarkers = []string{"thor.conf", "Makefile", "ols.json"}
	case "hs", "lhs":
		searchMarkers = []string{"stack.yaml", "cabal.project", "*.cabal"}
	case "loki", "vsk", "vasuki", "pad", "padini":
		searchMarkers = []string{"rekursion.conf"}
	case "rek", "rekursion", "qp", "qpure", "al", "aloha", "prakrit", "prak", "sa", "awa", "awadhi", "rhtml", "rcss", "oden", "conf":
		searchMarkers = []string{"rekursion.conf"}
	}

	if len(searchMarkers) > 0 {
		if root, found := detect.FindProjectRoot(dir, searchMarkers...); found {
			c.ProjectRoot = root
		}
	}
}

func (c *Config) resolveOutputPaths() {
	codeRunnerDir := filepath.Join(c.TmpDir, "CodeRunner")
	_ = os.MkdirAll(codeRunnerDir, 0755)

	if c.ProjectRoot != "" {
		dirName := filepath.Base(c.ProjectRoot)
		c.SuggestedOutputFile = filepath.Join(codeRunnerDir, fmt.Sprintf("%s_Project", dirName))
	} else {
		cleanBase := strings.ReplaceAll(filepath.Base(c.Filename), ".", "_")
		c.SuggestedOutputFile = filepath.Join(codeRunnerDir, cleanBase)
	}

	c.ChecksumFile = c.SuggestedOutputFile + ".sha256"
}
