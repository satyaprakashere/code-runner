package builder

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/config"
)

var tsExtRegex = regexp.MustCompile(`\.(ts|tsx|mts|cts)$`)

type packageJSON struct {
	Scripts map[string]string `json:"scripts"`
}

func parsePackageScripts(pkgPath string) map[string]string {
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return nil
	}
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}
	return pkg.Scripts
}

func buildNodeJS(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot

	// 1. Deno project or deno config
	if root != "" {
		denoJSON := filepath.Join(root, "deno.json")
		denoJSONC := filepath.Join(root, "deno.jsonc")
		if fileExists(denoJSON) || fileExists(denoJSONC) {
			baseName := filepath.Base(cfg.Filename)
			if cfg.IsDir || baseName == "deno.json" || baseName == "deno.jsonc" {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "deno task start 2>/dev/null || deno run main.ts")
			}
			relFile, err := filepath.Rel(root, cfg.Filename)
			if err != nil {
				relFile = baseName
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, root, fmt.Sprintf("deno run -A %q", relFile))
		}
	}

	// 2. Package.json project or bunfig.toml project
	if root != "" {
		pkgPath := filepath.Join(root, "package.json")
		bunfigPath := filepath.Join(root, "bunfig.toml")

		hasPkg := fileExists(pkgPath)
		hasBunfig := fileExists(bunfigPath)

		if hasPkg || hasBunfig {
			// Detect package manager
			pm := "npm"
			if fileExists(filepath.Join(root, "bun.lock")) ||
				fileExists(filepath.Join(root, "bun.lockb")) || hasBunfig {
				pm = "bun"
			} else if fileExists(filepath.Join(root, "pnpm-lock.yaml")) {
				pm = "pnpm"
			} else if fileExists(filepath.Join(root, "yarn.lock")) {
				pm = "yarn"
			}

			if hasPkg {
				scripts := parsePackageScripts(pkgPath)
				var runScript string
				if _, ok := scripts["dev"]; ok {
					runScript = "dev"
				} else if _, ok := scripts["start"]; ok {
					runScript = "start"
				} else if _, ok := scripts["preview"]; ok {
					runScript = "preview"
				} else if _, ok := scripts["build"]; ok {
					runScript = "build"
				}

				baseName := filepath.Base(cfg.Filename)
				isConfigOrRoot := cfg.IsDir ||
					baseName == "package.json" ||
					baseName == "bunfig.toml" ||
					strings.HasPrefix(baseName, "vite.config.") ||
					strings.HasPrefix(baseName, "next.config.")

				if isConfigOrRoot || runScript != "" {
					var cmd string
					switch pm {
					case "bun":
						if runScript != "" {
							cmd = "bun run " + runScript
						} else if fileExists(filepath.Join(root, "index.ts")) ||
							fileExists(filepath.Join(root, "index.js")) ||
							fileExists(filepath.Join(root, "src", "index.ts")) ||
							fileExists(filepath.Join(root, "src", "index.js")) {
							cmd = "bun run ."
						} else {
							cmd = "bun start"
						}
					case "pnpm":
						if runScript == "start" {
							cmd = "pnpm start"
						} else if runScript != "" {
							cmd = "pnpm run " + runScript
						} else {
							cmd = "pnpm start"
						}
					case "yarn":
						if runScript != "" {
							cmd = "yarn " + runScript
						} else {
							cmd = "yarn start"
						}
					default: // npm
						if runScript == "start" {
							cmd = "npm start"
						} else if runScript != "" {
							cmd = "npm run " + runScript
						} else {
							cmd = "npm start"
						}
					}
					return CreateProjectWrapper(cfg.SuggestedOutputFile, root, cmd)
				}

				// Running a specific file inside the project
				relFile, err := filepath.Rel(root, cfg.Filename)
				if err != nil {
					relFile = baseName
				}

				if pm == "bun" && commandExists("bun") {
					return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "bun run "+relFile)
				} else if tsExtRegex.MatchString(cfg.Filename) {
					if commandExists("tsx") {
						return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "tsx "+relFile)
					}
					return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "npx tsx "+relFile)
				} else {
					return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "node "+relFile)
				}
			} else if hasBunfig {
				relFile, err := filepath.Rel(root, cfg.Filename)
				if err != nil {
					relFile = filepath.Base(cfg.Filename)
				}
				return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "bun run "+relFile)
			}
		}
	}

	// 3. Standalone single file execution (no project root found)
	targetFile := filepath.Base(cfg.Filename)
	dirPath := filepath.Dir(cfg.Filename)

	if tsExtRegex.MatchString(cfg.Filename) {
		if commandExists("deno") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, "deno run -A "+targetFile)
		} else if commandExists("tsx") {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, "tsx "+targetFile)
		} else {
			return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, "npx tsx "+targetFile)
		}
	}

	return CreateProjectWrapper(cfg.SuggestedOutputFile, dirPath, "node "+targetFile)
}
