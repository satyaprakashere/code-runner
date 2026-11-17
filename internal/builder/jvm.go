package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/satyaprakashere/code-runner/internal/config"
)

var packageRegex = regexp.MustCompile(`(?m)^\s*package\s+([a-zA-Z0-9_.]+)\s*;?`)

func extractJavaPackage(filePath string) string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	matches := packageRegex.FindSubmatch(content)
	if len(matches) > 1 {
		return strings.TrimSpace(string(matches[1]))
	}
	return ""
}

func fileContains(filePath, pattern string) bool {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}
	return strings.Contains(string(content), pattern)
}

func getJavaSourceFlag() string {
	out, err := runCmdOutput("", "javac", "-version")
	if err != nil {
		return ""
	}
	// "javac 21.0.1"
	re := regexp.MustCompile(`([0-9]+)`)
	m := re.FindString(out)
	if m != "" && m != "0" {
		return "--source " + m
	}
	return ""
}

func buildJava(cfg *config.Config, extraArgs []string) error {
	if cfg.ProjectRoot != "" {
		packageName := extractJavaPackage(cfg.Filename)
		className := strings.TrimSuffix(filepath.Base(cfg.Filename), ".java")
		fullClassName := className
		if packageName != "" {
			fullClassName = packageName + "." + className
		}

		pomPath := filepath.Join(cfg.ProjectRoot, "pom.xml")
		gradlePath := filepath.Join(cfg.ProjectRoot, "build.gradle")
		gradleKtsPath := filepath.Join(cfg.ProjectRoot, "build.gradle.kts")

		if _, err := os.Stat(pomPath); err == nil {
			if err := runCmd(cfg.ProjectRoot, "mvn", "test-compile"); err != nil {
				return err
			}
			if fileContains(pomPath, "quarkus") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn quarkus:dev")
			}
			if fileContains(pomPath, "spring-boot") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn spring-boot:run")
			}
			if fileContains(cfg.Filename, "public static void main(") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, fmt.Sprintf("mvn exec:java -Dexec.mainClass=%q", fullClassName))
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn exec:java")
		}

		if fileExists(gradlePath) || fileExists(gradleKtsPath) {
			gradlew := "./gradlew"
			if !fileExists(filepath.Join(cfg.ProjectRoot, "gradlew")) {
				gradlew = "gradle"
			}
			if err := runCmd(cfg.ProjectRoot, gradlew, "classes"); err != nil {
				return err
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, gradlew+" run")
		}
	}

	// Single file
	outDir := filepath.Dir(cfg.SuggestedOutputFile)
	_ = os.MkdirAll(outDir, 0755)

	encodingMap := map[string]string{
		"4":  "UTF-8",
		"0":  "MacRoman",
		"30": "UTF-16",
		"1":  "ISO-8859-1",
		"12": "GBK",
	}
	enc := encodingMap[cfg.Encoding]
	if enc == "" {
		enc = "UTF-8"
	}

	javacArgs := []string{cfg.Filename, "-d", outDir, "--enable-preview"}
	if srcFlag := getJavaSourceFlag(); srcFlag != "" {
		javacArgs = append(javacArgs, strings.Fields(srcFlag)...)
	}
	javacArgs = append(javacArgs, "--add-exports", "java.base/jdk.internal.vm=ALL-UNNAMED", "-encoding", enc)
	javacArgs = append(javacArgs, extraArgs...)
	if os.Getenv("CR_DEBUGGING") != "" {
		javacArgs = append(javacArgs, "-g")
	}

	if err := runCmd("", "javac", javacArgs...); err != nil {
		return err
	}

	packageName := extractJavaPackage(cfg.Filename)
	className := strings.TrimSuffix(filepath.Base(cfg.Filename), ".java")
	fullClassName := className
	if packageName != "" {
		fullClassName = packageName + "." + className
	}

	runCmdStr := fmt.Sprintf("java --enable-preview --add-exports java.base/jdk.internal.vm=ALL-UNNAMED --add-opens java.base/jdk.internal.vm=ALL-UNNAMED -cp %q %q", outDir, fullClassName)
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), runCmdStr)
}

func buildKotlin(cfg *config.Config, extraArgs []string) error {
	if cfg.ProjectRoot != "" {
		packageName := extractJavaPackage(cfg.Filename)
		baseName := strings.TrimSuffix(filepath.Base(cfg.Filename), ".kt")
		className := strings.ToUpper(baseName[:1]) + baseName[1:] + "Kt"
		fullClassName := className
		if packageName != "" {
			fullClassName = packageName + "." + className
		}

		pomPath := filepath.Join(cfg.ProjectRoot, "pom.xml")
		if _, err := os.Stat(pomPath); err == nil {
			if err := runCmd(cfg.ProjectRoot, "mvn", "test-compile"); err != nil {
				return err
			}
			if fileContains(pomPath, "quarkus") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn quarkus:dev")
			}
			if fileContains(pomPath, "spring-boot") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn spring-boot:run")
			}
			if fileContains(cfg.Filename, "fun main(") {
				return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, fmt.Sprintf("mvn exec:java -Dexec.mainClass=%q", fullClassName))
			}
			return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, "mvn exec:java")
		}

		gradlew := "./gradlew"
		if _, err := os.Stat(filepath.Join(cfg.ProjectRoot, "gradlew")); err != nil {
			gradlew = "gradle"
		}
		if err := runCmd(cfg.ProjectRoot, gradlew, "classes"); err != nil {
			return err
		}
		return CreateProjectWrapper(cfg.SuggestedOutputFile, cfg.ProjectRoot, gradlew+" run")
	}

	jarFile := cfg.SuggestedOutputFile + ".jar"
	args := []string{cfg.Filename, "-include-runtime", "-d", jarFile}
	args = append(args, extraArgs...)
	if err := runCmd("", "kotlinc", args...); err != nil {
		return err
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), fmt.Sprintf("java -jar %q", jarFile))
}

func buildScala(cfg *config.Config, extraArgs []string) error {
	outDir := filepath.Dir(cfg.SuggestedOutputFile)
	_ = os.MkdirAll(outDir, 0755)

	args := []string{cfg.Filename, "-d", outDir}
	args = append(args, extraArgs...)
	if err := runCmd("", "scalac", args...); err != nil {
		return err
	}

	className := strings.TrimSuffix(filepath.Base(cfg.Filename), ".scala")
	cmd := fmt.Sprintf("scala --classpath %q --main-class %q --", outDir, className)
	return CreateProjectWrapper(cfg.SuggestedOutputFile, filepath.Dir(cfg.Filename), cmd)
}

func buildMaven(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root == "" {
		root = filepath.Dir(cfg.Filename)
	}

	if err := runCmd(root, "mvn", "test-compile"); err != nil {
		return err
	}

	pomPath := filepath.Join(root, "pom.xml")
	if fileContains(pomPath, "quarkus") {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "mvn quarkus:dev")
	}
	if fileContains(pomPath, "spring-boot") {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "mvn spring-boot:run")
	}

	// Try to discover main class in src/main/java
	discoveredMain := discoverMavenMain(root)
	if discoveredMain != "" {
		return CreateProjectWrapper(cfg.SuggestedOutputFile, root, fmt.Sprintf("mvn exec:java -Dexec.mainClass=%q", discoveredMain))
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, root, "mvn exec:java")
}

func discoverMavenMain(root string) string {
	srcDir := filepath.Join(root, "src", "main", "java")
	var found string
	_ = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".java") {
			return nil
		}
		if fileContains(path, "public static void main(") {
			pkg := extractJavaPackage(path)
			cls := strings.TrimSuffix(filepath.Base(path), ".java")
			if pkg != "" {
				found = pkg + "." + cls
			} else {
				found = cls
			}
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func buildGradle(cfg *config.Config, extraArgs []string) error {
	root := cfg.ProjectRoot
	if root == "" {
		root = filepath.Dir(cfg.Filename)
	}

	gradlew := "./gradlew"
	if _, err := os.Stat(filepath.Join(root, "gradlew")); err != nil {
		gradlew = "gradle"
	}

	if err := runCmd(root, gradlew, "classes"); err != nil {
		return err
	}
	return CreateProjectWrapper(cfg.SuggestedOutputFile, root, gradlew+" run")
}
