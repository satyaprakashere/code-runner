package builder

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/config"
)

func buildPython(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root != "" {
		fileToRun := filepath.Base(cfg.Filename)
		if cfg.IsDir {
			fileToRun = "main.py"
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "python3 "+fileToRun)
	}

	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), "python3 "+filepath.Base(cfg.Filename))
}

func findRekursionBinary() (string, error) {
	if envBin := os.Getenv("REKURSION_BIN"); envBin != "" {
		if fi, err := os.Stat(envBin); err == nil && fi.Mode()&0111 != 0 {
			return envBin, nil
		}
	}

	if p, err := os.Executable(); err == nil {
		_ = p
	}

	candidates := []string{"rekursion", "rekur"}
	for _, c := range candidates {
		if commandExists(c) {
			return c, nil
		}
	}

	usr, err := user.Current()
	var homePaths []string
	if err == nil {
		homePaths = append(homePaths, filepath.Join(usr.HomeDir, ".local", "bin", "rekursion"))
	}
	homePaths = append(homePaths, "/usr/local/bin/rekursion")

	for _, p := range homePaths {
		if fi, err := os.Stat(p); err == nil && fi.Mode()&0111 != 0 {
			return p, nil
		}
	}

	return "", fmt.Errorf("'rekursion' binary not found in PATH, ~/.local/bin, or /usr/local/bin")
}

var rekursionDialectExts = map[string]bool{
	".rek":       true,
	".rekursion": true,
	".vsk":       true,
	".vasuki":    true,
	".pad":       true,
	".padini":    true,
	".loki":      true,
	".qp":        true,
	".qpure":     true,
	".al":        true,
	".aloha":     true,
	".prakrit":   true,
	".prak":      true,
	".sa":        true,
	".awa":       true,
	".awadhi":    true,
	".rhtml":     true,
	".rcss":      true,
	".oden":      true,
}

func buildLoki(cfg *config.Config, extraArgs []string) error {
	lokiBin := ""
	usr, err := user.Current()
	if err == nil {
		homeLoki := filepath.Join(usr.HomeDir, ".local", "bin", "loki")
		if fi, err := os.Stat(homeLoki); err == nil && fi.Mode()&0111 != 0 {
			lokiBin = homeLoki
		}
	}
	if lokiBin == "" && commandExists("loki") {
		lokiBin = "loki"
	}

	var rekBin string
	if lokiBin == "" {
		rekBin, err = findRekursionBinary()
		if err != nil {
			return err
		}
	}

	root := cfg.ProjectRoot
	workingDir := root
	if workingDir == "" {
		workingDir = filepath.Dir(cfg.Filename)
	}

	// Check if WASM compilation requested
	isWasm := false
	for _, arg := range extraArgs {
		if arg == "-target:wasm" || arg == "--target=wasm" || arg == "--wasm" ||
			arg == "--aot" || arg == "-aot" {
			isWasm = true
			break
		}
	}

	if isWasm {
		if rekBin == "" {
			rekBin, err = findRekursionBinary()
			if err != nil {
				return err
			}
		}
		wasmOut := cfg.SuggestedOutputFile + ".wasm"
		cmdArgs := append([]string{"build", cfg.Filename, "-target:wasm", "-out:" + wasmOut}, extraArgs...)
		if err := runCmd("", rekBin, cmdArgs...); err != nil {
			return err
		}
		if commandExists("wasm3") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("wasm3 %q", wasmOut))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s wasm run %q", rekBin, cfg.Filename))
	}

	relFile := filepath.Base(cfg.Filename)
	if root != "" {
		if r, err := filepath.Rel(root, cfg.Filename); err == nil {
			relFile = r
		}
	}

	if lokiBin != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", lokiBin, relFile))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", rekBin, relFile))
}

func buildVasuki(cfg *config.Config, extraArgs []string) error {
	vskBin := ""
	usr, err := user.Current()
	if err == nil {
		for _, name := range []string{"vasuki", "vsk"} {
			p := filepath.Join(usr.HomeDir, ".local", "bin", name)
			if fi, err := os.Stat(p); err == nil && fi.Mode()&0111 != 0 {
				vskBin = p
				break
			}
		}
	}
	if vskBin == "" {
		if commandExists("vasuki") {
			vskBin = "vasuki"
		} else if commandExists("vsk") {
			vskBin = "vsk"
		}
	}

	var rekBin string
	if vskBin == "" {
		rekBin, err = findRekursionBinary()
		if err != nil {
			return err
		}
	}

	root := cfg.ProjectRoot
	workingDir := root
	if workingDir == "" {
		workingDir = filepath.Dir(cfg.Filename)
	}

	// Check if WASM compilation requested
	isWasm := false
	for _, arg := range extraArgs {
		if arg == "-target:wasm" || arg == "--target=wasm" || arg == "--wasm" ||
			arg == "--aot" || arg == "-aot" {
			isWasm = true
			break
		}
	}

	if isWasm {
		if rekBin == "" {
			rekBin, err = findRekursionBinary()
			if err != nil {
				return err
			}
		}
		wasmOut := cfg.SuggestedOutputFile + ".wasm"
		cmdArgs := append([]string{"build", cfg.Filename, "-target:wasm", "-out:" + wasmOut}, extraArgs...)
		if err := runCmd("", rekBin, cmdArgs...); err != nil {
			return err
		}
		if commandExists("wasm3") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("wasm3 %q", wasmOut))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s wasm run %q", rekBin, cfg.Filename))
	}

	relFile := filepath.Base(cfg.Filename)
	if root != "" {
		if r, err := filepath.Rel(root, cfg.Filename); err == nil {
			relFile = r
		}
	}

	if vskBin != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", vskBin, relFile))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", rekBin, relFile))
}

func buildRekursion(cfg *config.Config, extraArgs []string) error {
	rekBin, err := findRekursionBinary()
	if err != nil {
		return err
	}

	root := cfg.ProjectRoot
	workingDir := root
	if workingDir == "" {
		workingDir = filepath.Dir(cfg.Filename)
	}

	baseName := filepath.Base(cfg.Filename)
	if cfg.IsDir || baseName == "rekursion.conf" {
		entryCandidates := []string{
			"main.rek", "app.rek", "main.loki", "index.rhtml", "App.rhtml",
			"main.vsk", "main.pad", "core.rek",
		}
		var entryFile string
		for _, candidate := range entryCandidates {
			if _, err := os.Stat(filepath.Join(workingDir, candidate)); err == nil {
				entryFile = candidate
				break
			}
		}

		if entryFile == "" {
			// Scan top 2 levels for matching Rekursion dialect files
			_ = filepath.Walk(workingDir, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(workingDir, path)
				if strings.Count(rel, string(filepath.Separator)) > 2 {
					return nil
				}
				ext := strings.ToLower(filepath.Ext(path))
				if rekursionDialectExts[ext] {
					entryFile = rel
					return filepath.SkipAll
				}
				return nil
			})
		}

		if entryFile == "" {
			return fmt.Errorf("no Rekursion entrypoint found in '%s'", workingDir)
		}

		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", rekBin, entryFile))
	}

	// Check if WASM compilation requested
	isWasm := false
	for _, arg := range extraArgs {
		if arg == "-target:wasm" || arg == "--target=wasm" || arg == "--wasm" ||
			arg == "-target=wasm" || arg == "--aot" || arg == "-aot" {
			isWasm = true
			break
		}
	}

	if isWasm {
		wasmOut := cfg.SuggestedOutputFile + ".wasm"
		cmdArgs := append([]string{"build", cfg.Filename, "-target:wasm", "-out:" + wasmOut}, extraArgs...)
		if err := runCmd("", rekBin, cmdArgs...); err != nil {
			return err
		}
		if commandExists("wasm3") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("wasm3 %q", wasmOut))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s wasm run %q", rekBin, cfg.Filename))
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(cfg.Filename), "."))
	relFile := baseName
	if root != "" {
		if r, err := filepath.Rel(root, cfg.Filename); err == nil {
			relFile = r
		}
	}

	switch ext {
	case "oden":
		if commandExists("oden") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("oden run %q", relFile))
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s oden run %q", rekBin, relFile))
	case "qp", "qpure":
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s qpure run %q", rekBin, relFile))
	default:
		return CreateProjectWrapper(cfg.SuggestedOutputFile, workingDir, fmt.Sprintf("%s %q", rekBin, relFile))
	}
}
