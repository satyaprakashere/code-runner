package builder

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/config"
	"github.com/satyaprakashere/code-runner/internal/detect"
)

func buildOdin(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root == "" {
		if r, ok := detect.FindProjectRoot(filepath.Dir(cfg.Filename), "Makefile", "ols.json"); ok {
			root = r
		}
	}

	if root != "" {
		if _, err := os.Stat(filepath.Join(root, "Makefile")); err == nil {
			if err := runCmd(root, "make"); err != nil {
				return err
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "make run")
		}
		args := []string{"build", root, "-out=" + cfg.SuggestedOutputFile, "-show-timings"}
		args = append(args, extraArgs...)
		if err := runCmd("", "odin", args...); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "odin run .")
	}

	args := []string{"build", cfg.Filename, "-file"}
	args = append(args, extraArgs...)
	args = append(args, "-out="+cfg.SuggestedOutputFile)
	if err := runCmd("", "odin", args...); err != nil {
		return err
	}
	if _, err := os.Stat(cfg.SuggestedOutputFile); os.IsNotExist(err) {
		_ = os.WriteFile(cfg.SuggestedOutputFile, []byte{}, 0755)
	}
	return nil
}

func findThorBinary() (string, error) {
	usr, err := user.Current()
	if err == nil {
		homeThor := filepath.Join(usr.HomeDir, ".local", "bin", "thor")
		if fi, err := os.Stat(homeThor); err == nil && fi.Mode()&0111 != 0 {
			return homeThor, nil
		}
	}

	if commandExists("thor") {
		return "thor", nil
	}

	return "", fmt.Errorf("'thor' binary not found at ~/.local/bin/thor or in PATH")
}

func buildThor(cfg *config.Config, extraArgs []string) error {
	thorBin, err := findThorBinary()
	if err != nil {
		return err
	}

	root := cfg.ProjectRoot
	if root == "" {
		if r, ok := detect.FindProjectRoot(filepath.Dir(cfg.Filename), "Makefile", "ols.json", "thor.conf"); ok {
			root = r
		}
	}

	if root != "" {
		if _, err := os.Stat(filepath.Join(root, "Makefile")); err == nil {
			if err := runCmd(root, "make"); err != nil {
				return err
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "make run")
		}
		args := []string{"build", root, "-out=" + cfg.SuggestedOutputFile, "-show-timings"}
		args = append(args, extraArgs...)
		if err := runCmd("", thorBin, args...); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, thorBin+" run .")
	}

	args := []string{"build", cfg.Filename, "-file"}
	args = append(args, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		args = append(args, "-debug")
	}
	args = append(args, "-out="+cfg.SuggestedOutputFile)
	if err := runCmd("", thorBin, args...); err != nil {
		return err
	}
	if _, err := os.Stat(cfg.SuggestedOutputFile); os.IsNotExist(err) {
		_ = os.WriteFile(cfg.SuggestedOutputFile, []byte{}, 0755)
	}
	return nil
}

func buildOCaml(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		if err := runCmd(root, "dune", "build"); err != nil {
			return err
		}

		baseName := filepath.Base(cfg.Filename)
		var exeTarget string
		if cfg.IsDir || baseName == "dune-project" || baseName == "dune" {
			// Find executable definition in dune files
			re := regexp.MustCompile(`\(name\s+([a-zA-Z0-9_-]+)`)
			_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					if info != nil && info.IsDir() && (info.Name() == "_build" || info.Name() == ".git") {
						return filepath.SkipDir
					}
					return nil
				}
				if info.Name() == "dune" {
					content, _ := os.ReadFile(path)
					matches := re.FindSubmatch(content)
					if len(matches) > 1 {
						exeName := string(matches[1])
						relDir, _ := filepath.Rel(root, filepath.Dir(path))
						if relDir == "." {
							exeTarget = fmt.Sprintf("./%s.exe", exeName)
						} else {
							exeTarget = fmt.Sprintf("./%s/%s.exe", relDir, exeName)
						}
						return filepath.SkipAll
					}
				}
				return nil
			})
			if exeTarget == "" {
				exeTarget = "./main.exe"
			}
		} else {
			relPath, err := filepath.Rel(root, cfg.Filename)
			if err != nil {
				relPath = baseName
			}
			relDir := filepath.Dir(relPath)
			rawBase := strings.TrimSuffix(baseName, ".ml")
			if relDir == "." {
				exeTarget = fmt.Sprintf("./%s.exe", rawBase)
			} else {
				exeTarget = fmt.Sprintf("./%s/%s.exe", relDir, rawBase)
			}
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "dune exec -- "+exeTarget)
	}

	// Single file
	tmpSource := filepath.Join(cfg.TmpDir, filepath.Base(cfg.Filename))
	if err := copyFile(cfg.Filename, tmpSource); err != nil {
		return err
	}
	args := []string{"-o", cfg.SuggestedOutputFile, tmpSource}
	args = append(args, extraArgs...)
	return runCmd("", "ocamlopt", args...)
}

func buildErlang(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		if err := runCmd(root, "rebar3", "compile"); err != nil {
			return err
		}
		rebarConfig := filepath.Join(root, "rebar.config")
		if fileContains(rebarConfig, "escript_main_app") {
			if err := runCmd(root, "rebar3", "escriptize"); err != nil {
				return err
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "./_build/default/bin/"+filepath.Base(root))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "rebar3 shell")
	}

	file := filepath.Base(cfg.Filename)
	module := strings.TrimSuffix(strings.TrimSuffix(file, ".erl"), ".escript")

	hasModule := fileContains(cfg.Filename, "-module(")
	main0Re := regexp.MustCompile(`main\s*\(\s*\)`)
	main1Re := regexp.MustCompile(`main\s*\(\s*[^[:space:]\)]+\s*\)`)

	content, _ := os.ReadFile(cfg.Filename)
	if hasModule && main0Re.Match(content) && !main1Re.Match(content) {
		outDir := filepath.Dir(cfg.SuggestedOutputFile)
		_ = os.MkdirAll(outDir, 0755)
		if err := runCmd("", "erlc", "-o", outDir, cfg.Filename); err != nil {
			return err
		}
		cmd := fmt.Sprintf("erl -pa %q -noshell -s %s main -s init stop", outDir, module)
		return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), cmd)
	}

	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "escript "+file)
}

func buildElixir(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		if err := runCmd(root, "mix", "compile"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "mix run")
	}

	outDir := filepath.Dir(cfg.SuggestedOutputFile)
	_ = os.MkdirAll(outDir, 0755)
	if err := runCmd("", "elixirc", "-o", outDir, cfg.Filename); err != nil {
		return err
	}
	cmd := fmt.Sprintf("elixir -pa %s %s", outDir, filepath.Base(cfg.Filename))
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), cmd)
}

func buildGleam(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root == "" {
		return fmt.Errorf("Gleam project not found (gleam.toml missing)")
	}
	if err := runCmd(root, "gleam", "build"); err != nil {
		return err
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "gleam run")
}

func buildHaskell(cfg *config.Config, extraArgs []string) error {
	dir := filepath.Dir(cfg.Filename)
	if stackRoot, found := detect.FindProjectRoot(dir, "stack.yaml"); found {
		if err := runCmd(stackRoot, "stack", "build"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, stackRoot, "stack run")
	}
	if cabalRoot, found := detect.FindProjectRoot(dir, "cabal.project", "*.cabal"); found {
		if err := runCmd(cabalRoot, "cabal", "build"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cabalRoot, "cabal run")
	}

	// Standalone file: ghc wrapper
	argsStr := strings.Join(extraArgs, " ")
	runCmdStr := fmt.Sprintf("ghc %q -o %q -hidir=%q -odir=%q %s",
		filepath.Base(cfg.Filename), cfg.SuggestedOutputFile, cfg.TmpDir, cfg.TmpDir, argsStr)
	return CreateProjectWrapper(cfg.SuggestedOutputFile, dir, runCmdStr)
}

func buildClojure(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	filename := filepath.Base(cfg.Filename)

	if root != "" {
		if _, err := os.Stat(filepath.Join(root, "shadow-cljs.edn")); err == nil {
			cljsCmd := "shadow-cljs"
			if commandExists("npx") {
				cljsCmd = "npx shadow-cljs"
			}
			if fileContains(filepath.Join(root, "shadow-cljs.edn"), ":app") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, root, cljsCmd+" watch app")
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, cljsCmd+" watch")
		}
		if _, err := os.Stat(filepath.Join(root, "squint.edn")); err == nil {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "squint run")
		}
		if _, err := os.Stat(filepath.Join(root, "nbb.edn")); err == nil {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "nbb run")
		}
		if _, err := os.Stat(filepath.Join(root, "deps.edn")); err == nil {
			if cfg.IsDir || filename == "deps.edn" {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "clojure")
			}
			relPath, err := filepath.Rel(root, cfg.Filename)
			if err != nil {
				relPath = filename
			}
			if cfg.Language == "cljs" {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, root, fmt.Sprintf("clojure -M -m cljs.main %q", relPath))
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, fmt.Sprintf("clojure -M %q", relPath))
		}
		if _, err := os.Stat(filepath.Join(root, "project.clj")); err == nil {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "lein run")
		}
		if _, err := os.Stat(filepath.Join(root, "bb.edn")); err == nil {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "bb run")
		}
	}

	// Single file
	dirPath := filepath.Dir(cfg.Filename)
	if strings.HasSuffix(filename, ".cljs") {
		squintCmd := "squint"
		if !commandExists("squint") {
			home, _ := os.UserHomeDir()
			bunSquint := filepath.Join(home, ".bun", "bin", "squint")
			if _, err := os.Stat(bunSquint); err == nil {
				squintCmd = bunSquint
			} else {
				squintCmd = ""
			}
		}

		if squintCmd != "" {
			outDir := filepath.Join(cfg.TmpDir, "squint_out")
			_ = os.MkdirAll(outDir, 0755)
			if err := runCmd("", squintCmd, "compile", cfg.Filename, "--output-dir", outDir); err != nil {
				return err
			}
			jsFile := strings.TrimSuffix(filename, ".cljs") + ".mjs"
			return CreateProjectWrapper(cfg.SuggestedOutputFile, outDir, fmt.Sprintf("node %q", jsFile))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, fmt.Sprintf("clojure -M -cp . -m cljs.main %q", filename))
	}

	if commandExists("bb") {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, fmt.Sprintf("bb -cp . %q", filename))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, fmt.Sprintf("clojure -M -cp . %q", filename))
}

func buildDotnet(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		if err := runCmd(root, "dotnet", "build"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "dotnet run")
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "dotnet run")
}

func buildRuby(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "bundle exec ruby "+filepath.Base(cfg.Filename))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "ruby "+filepath.Base(cfg.Filename))
}

func buildPHP(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		if _, err := os.Stat(filepath.Join(root, "artisan")); err == nil {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "php artisan serve")
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "php "+filepath.Base(cfg.Filename))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "php "+filepath.Base(cfg.Filename))
}

func buildMojo(cfg *config.Config, extraArgs []string) error {
	dir := filepath.Dir(cfg.Filename)
	pixiRoot, hasPixi := detect.FindProjectRoot(dir, "pixi.toml")
	magicRoot, hasMagic := detect.FindProjectRoot(dir, "mojoproject.toml")

	if hasPixi && commandExists("pixi") {
		binOut := cfg.SuggestedOutputFile + "_bin"
		args := []string{"run", "mojo", "build", "-o", binOut, cfg.Filename}
		args = append(args, extraArgs...)
		if err := runCmd(pixiRoot, "pixi", args...); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, pixiRoot, fmt.Sprintf("pixi run %q", binOut))
	}

	if hasMagic && commandExists("magic") {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, magicRoot, "magic run mojo "+filepath.Base(cfg.Filename))
	}

	if commandExists("mojo") {
		args := []string{"build", "-o", cfg.SuggestedOutputFile, cfg.Filename}
		args = append(args, extraArgs...)
		return runCmd("", "mojo", args...)
	} else if commandExists("pixi") {
		args := []string{"run", "mojo", "build", "-o", cfg.SuggestedOutputFile, cfg.Filename}
		args = append(args, extraArgs...)
		return runCmd("", "pixi", args...)
	}

	return fmt.Errorf("neither 'mojo' nor 'pixi' found in PATH")
}

func buildDart(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "dart run")
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "dart run "+filepath.Base(cfg.Filename))
}

func buildLua(cfg *config.Config, extraArgs []string) error {
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "lua "+filepath.Base(cfg.Filename))
}

func buildR(cfg *config.Config, extraArgs []string) error {
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "Rscript "+filepath.Base(cfg.Filename))
}

func buildPerl(cfg *config.Config, extraArgs []string) error {
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "perl "+filepath.Base(cfg.Filename))
}

func buildLaTeX(cfg *config.Config, extraArgs []string) error {
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "tectonic "+filepath.Base(cfg.Filename))
}

func buildNim(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "nimble run")
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "nim c -r "+filepath.Base(cfg.Filename))
}

func buildMake(cfg *config.Config, extraArgs []string) error {
	root := filepath.Dir(cfg.Filename)
	if err := runCmd(root, "make"); err != nil {
		return err
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "make run")
}

func buildCMake(cfg *config.Config, extraArgs []string) error {
	root := filepath.Dir(cfg.Filename)
	if err := runCmd(root, "cmake", "-B", "build"); err != nil {
		return err
	}
	if err := runCmd(root, "cmake", "--build", "build"); err != nil {
		return err
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "cd build && make run")
}

func buildShell(cfg *config.Config, extraArgs []string) error {
	sh := "bash"
	if strings.HasSuffix(cfg.Filename, ".fish") {
		sh = "fish"
	} else if strings.HasSuffix(cfg.Filename, ".zsh") {
		sh = "zsh"
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), sh+" "+filepath.Base(cfg.Filename))
}
