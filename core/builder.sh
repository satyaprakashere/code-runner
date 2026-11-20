#!/bin/bash
# This is a CodeRunner compile script. 
# ... (standard CodeRunner header truncated for brevity in replacement but kept in file)

# Resolve the real path of the script even if it's a symlink or an alias
SOURCE="${BASH_SOURCE[0]}"
while [ -h "$SOURCE" ]; do
  DIR="$( cd -P "$( dirname "$SOURCE" )" >/dev/null 2>&1 && pwd )"
  SOURCE="$(readlink "$SOURCE")"
  [[ $SOURCE != /* ]] && SOURCE="$DIR/$SOURCE"
done
SCRIPT_DIR="$( cd -P "$( dirname "$SOURCE" )" >/dev/null 2>&1 && pwd )"

source "$SCRIPT_DIR/utils.sh"

# Helper functions for each file type
build_go() {
    export GOEXPERIMENT=simd,arenas
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "go.mod")
    if [ -n "$project_root" ]; then
        (cd "$project_root" && go build .) || return $?
        create_project_wrapper "$project_root" "env GOEXPERIMENT=simd,arenas go run ."
    else
        go build -o "$CR_SUGGESTED_OUTPUT_FILE" "$CR_FILENAME" "$@" ${CR_DEBUGGING:+-gcflags "-N -l"}
    fi
}

build_odin() {
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "Makefile ols.json")}"
    if [ -n "$root" ]; then
        if [ -f "$root/Makefile" ]; then
            (cd "$root" && make) || return $?
            create_project_wrapper "$root" "make run"
        else
            odin build "$root" -out="$CR_SUGGESTED_OUTPUT_FILE" -show-timings "$@" || return $?
            create_project_wrapper "$root" "odin run ."
        fi
    else
        odin build "$CR_FILENAME" -file "${@:1}" -out="$CR_SUGGESTED_OUTPUT_FILE" || return $?
        # Ensure the output file exists for build_run.sh check
        touch "$CR_SUGGESTED_OUTPUT_FILE"
    fi
}

build_thor() {
    local thor_bin=""
    if [ -n "$THOR_BIN" ] && [ -x "$THOR_BIN" ]; then
        thor_bin="$THOR_BIN"
    elif command -v thor >/dev/null 2>&1; then
        thor_bin="$(command -v thor)"
    elif [ -x "$HOME/.local/bin/thor" ]; then
        thor_bin="$HOME/.local/bin/thor"
    else
        echo "Error: 'thor' binary not found at ~/.local/bin/thor or in PATH." >&2
        return 1
    fi

    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "Makefile ols.json thor.conf")}"
    if [ -n "$root" ]; then
        if [ -f "$root/Makefile" ]; then
            (cd "$root" && make) || return $?
            create_project_wrapper "$root" "make run"
        else
            "$thor_bin" build "$root" -out="$CR_SUGGESTED_OUTPUT_FILE" -show-timings "$@" || return $?
            create_project_wrapper "$root" "$thor_bin run ."
        fi
    else
        "$thor_bin" build "$CR_FILENAME" -file "${@:1}" -out="$CR_SUGGESTED_OUTPUT_FILE" ${CR_DEBUGGING:+-debug} || return $?
        touch "$CR_SUGGESTED_OUTPUT_FILE"
    fi
}

build_rust() {
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "Cargo.toml")}"
    if [ -n "$root" ]; then
        (cd "$root" && cargo build) || return $?
        create_project_wrapper "$root" "cargo run --quiet"
    else
        cratename="$(basename "$CR_SUGGESTED_OUTPUT_FILE" | sed 's/[[:blank:]]/_/g')"
        rustc -C opt-level=0 -C debuginfo=0 -o "$CR_SUGGESTED_OUTPUT_FILE" --crate-name "$cratename" "$CR_FILENAME" "$@" ${CR_DEBUGGING:+-g}
    fi
}

build_cpp() {
    clang++ -x c++ -lc++ -o "$CR_SUGGESTED_OUTPUT_FILE" -std=c++23 -Wall -Werror "$CR_FILENAME" "$@" \
        ${CR_DEBUGGING:+-g} -fno-caret-diagnostics -fno-diagnostics-show-option -fmessage-length=0
}

build_c() {
    clang -o "$CR_SUGGESTED_OUTPUT_FILE" -std=c23 -Wall -Werror "$CR_FILENAME" "$@" \
        ${CR_DEBUGGING:+-g} -fno-caret-diagnostics -fno-diagnostics-show-option -fmessage-length=0
}

build_swift() {
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "Package.swift")}"
    if [ -n "$root" ]; then
        (cd "$root" && swift build) || return $?
        create_project_wrapper "$root" "swift run"
    else
        xcrun -sdk macosx swiftc -Onone -o "$CR_SUGGESTED_OUTPUT_FILE" "$CR_FILENAME" "$@" ${CR_DEBUGGING:+-g}
    fi
}

build_zig() {
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "build.zig")}"
    if [ -n "$root" ]; then
        (cd "$root" && zig build "$@") || return $?
        create_project_wrapper "$root" "zig build run"
    else
        zig build-exe "$CR_FILENAME" -femit-bin="$CR_SUGGESTED_OUTPUT_FILE" "$@"
    fi
}

build_java() {
    # Java: handles both single-file and project-based (Maven/Gradle) builds
    project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "pom.xml build.gradle build.gradle.kts")
    if [ -n "$project_root" ]; then
        local package_name=$(grep -m 1 "^package " "$CR_FILENAME" | sed 's/package \(.*\);/\1/' | tr -d '[:space:]')
        local classname="$(basename "$CR_FILENAME" .java)"
        local full_classname="${package_name:+$package_name.}$classname"

        if [ -f "$project_root/pom.xml" ]; then
            (cd "$project_root" && mvn test-compile) || return $?
            if grep -q "quarkus" "$project_root/pom.xml"; then
                create_project_wrapper "$project_root" "mvn quarkus:dev"
            elif grep -q "spring-boot" "$project_root/pom.xml"; then
                create_project_wrapper "$project_root" "mvn spring-boot:run"
            elif grep -qE "public static void main\(" "$CR_FILENAME"; then
                create_project_wrapper "$project_root" "mvn exec:java -Dexec.mainClass=\"$full_classname\""
            else
                # Discovery fallback
                local discovered_main=$(discover_maven_main "$project_root")
                if [ -n "$discovered_main" ]; then
                    create_project_wrapper "$project_root" "mvn exec:java -Dexec.mainClass=\"$discovered_main\""
                else
                    create_project_wrapper "$project_root" "mvn exec:java"
                fi
            fi
        elif [ -f "$project_root/build.gradle" ] || [ -f "$project_root/build.gradle.kts" ]; then
            local gradlew="./gradlew"
            [ ! -f "$project_root/gradlew" ] && gradlew="gradle"
            (cd "$project_root" && $gradlew classes) || return $?
            create_project_wrapper "$project_root" "$gradlew run"
        fi
    else
        # Single-file javac with preview features and specific encoding
        local java_version=$(javac -version 2>&1 | sed -E 's/.* ([0-9]+).*/\1/' | head -n 1)
        local source_flag=""
        if [ -n "$java_version" ] && [ "$java_version" -gt 0 ] 2>/dev/null; then
            source_flag="--source $java_version"
        fi
        javac "$CR_FILENAME" -d "$(dirname "$CR_SUGGESTED_OUTPUT_FILE")" --enable-preview $source_flag --add-exports java.base/jdk.internal.vm=ALL-UNNAMED -encoding "${enc[$CR_ENCODING]:-UTF-8}" "$@" ${CR_DEBUGGING:+-g} || return $?
        local classpath="$(dirname "$CR_SUGGESTED_OUTPUT_FILE")"
        local package_name=$(grep -m 1 "^package " "$CR_FILENAME" | sed 's/package \(.*\);/\1/' | tr -d '[:space:]')
        local classname="$(basename "$CR_FILENAME" .java)"
        local full_classname="${package_name:+$package_name.}$classname"

        create_project_wrapper "$(dirname "$CR_FILENAME")" "java --enable-preview --add-exports java.base/jdk.internal.vm=ALL-UNNAMED --add-opens java.base/jdk.internal.vm=ALL-UNNAMED -cp \"$classpath\" \"$full_classname\""
    fi
}

build_kotlin() {
    # Kotlin: similar to Java, handles Maven/Gradle projects
    project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "pom.xml build.gradle build.gradle.kts")
    if [ -n "$project_root" ]; then
        local package_name=$(grep -m 1 "^package " "$CR_FILENAME" | sed 's/package \(.*\)/\1/' | tr -d '[:space:]')
        local base_name=$(basename "$CR_FILENAME" .kt)
        local first_letter=$(echo "${base_name:0:1}" | tr '[:lower:]' '[:upper:]')
        local class_name="${first_letter}${base_name:1}Kt"
        local full_classname="${package_name:+$package_name.}$class_name"

        if [ -f "$project_root/pom.xml" ]; then
            (cd "$project_root" && mvn test-compile) || return $?
            if grep -q "quarkus" "$project_root/pom.xml"; then
                create_project_wrapper "$project_root" "mvn quarkus:dev"
            elif grep -q "spring-boot" "$project_root/pom.xml"; then
                create_project_wrapper "$project_root" "mvn spring-boot:run"
            elif grep -qE "fun main\(" "$CR_FILENAME"; then
                create_project_wrapper "$project_root" "mvn exec:java -Dexec.mainClass=\"$full_classname\""
            else
                create_project_wrapper "$project_root" "mvn exec:java"
            fi
        elif [ -f "$project_root/build.gradle" ] || [ -f "$project_root/build.gradle.kts" ]; then
            local gradlew="./gradlew"
            [ ! -f "$project_root/gradlew" ] && gradlew="gradle"
            (cd "$project_root" && $gradlew classes) || return $?
            create_project_wrapper "$project_root" "$gradlew run"
        fi
    else
        # Single-file kotlinc with runtime included
        local jar_file="$CR_SUGGESTED_OUTPUT_FILE.jar"
        kotlinc "$CR_FILENAME" -include-runtime -d "$jar_file" "$@" || return $?
        create_project_wrapper "$(dirname "$CR_FILENAME")" "java -jar \"$jar_file\""
    fi
}

build_scala() {
    # Scala: single-file compilation with scalac
    scalac "$CR_FILENAME" -d "$(dirname "$CR_SUGGESTED_OUTPUT_FILE")" "$@" || return $?
    local classpath="$(dirname "$CR_SUGGESTED_OUTPUT_FILE")"
    local class_name=$(basename "$CR_FILENAME" .scala)
    create_project_wrapper "$(dirname "$CR_FILENAME")" "scala --classpath \"$classpath\" --main-class \"$class_name\" --"
}

build_objc() {
    # Objective-C: compiled with ARC and Foundation framework
    clang -o "$CR_SUGGESTED_OUTPUT_FILE" -fobjc-arc -framework Foundation "$CR_FILENAME" "$@"
}

build_maven() {
    # Maven: project build/run from pom.xml
    local root="${project_root:-$(dirname "$CR_FILENAME")}"
    (cd "$root" && mvn test-compile) || return $?
    if grep -q "quarkus" "$root/pom.xml"; then
        create_project_wrapper "$root" "mvn quarkus:dev"
    elif grep -q "spring-boot" "$root/pom.xml"; then
        create_project_wrapper "$root" "mvn spring-boot:run"
    else
        local discovered_main=$(discover_maven_main "$root")
        if [ -n "$discovered_main" ]; then
            create_project_wrapper "$root" "mvn exec:java -Dexec.mainClass=\"$discovered_main\""
        else
            create_project_wrapper "$root" "mvn exec:java"
        fi
    fi
}

build_gradle() {
    # Gradle: project build/run from build.gradle
    local root="${project_root:-$(dirname "$CR_FILENAME")}"
    local gradlew="./gradlew"
    [ ! -f "$root/gradlew" ] && gradlew="gradle"
    (cd "$root" && $gradlew classes) || return $?
    create_project_wrapper "$root" "$gradlew run"
}

build_gleam() {
    # Gleam: project-based build using gleam.toml
    project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "gleam.toml")
    if [ -n "$project_root" ]; then
        (cd "$project_root" && gleam build) || return $?
        create_project_wrapper "$project_root" "gleam run"
    else
        echo "Error: Gleam project not found (gleam.toml missing)." >&2
        exit 1
    fi
}

build_ocaml() {
    # OCaml: support Dune projects and single files via ocamlopt
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "dune-project")}"
    if [ -n "$root" ]; then
        (cd "$root" && dune build) || return $?
        local filename=$(basename "$CR_FILENAME")
        local exe_target=""
        if [ "$CR_IS_DIR" = true ] || [[ "$filename" == "dune-project" || "$filename" == "dune" ]]; then
            # Search for the first executable definition in dune files, excluding build and git dirs
            local dune_file
            while IFS= read -r -d '' dune_file; do
                local exe_name=$(grep -E '\(name\s+' "$dune_file" 2>/dev/null | sed -nE 's/.*\(name[[:space:]]+([a-zA-Z0-9_-]+).*/\1/p' | head -n 1)
                if [ -n "$exe_name" ]; then
                    local dune_dir=$(dirname "$dune_file")
                    local rel_dune_dir=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$dune_dir" "$root")
                    if [ "$rel_dune_dir" = "." ]; then
                        exe_target="./${exe_name}.exe"
                    else
                        exe_target="./${rel_dune_dir}/${exe_name}.exe"
                    fi
                    break
                fi
            done < <(find "$root" -name _build -prune -o -name .git -prune -o -name "dune" -print0 2>/dev/null)
            if [ -z "$exe_target" ]; then
                exe_target="./main.exe"
            fi
        else
            local rel_path=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$CR_FILENAME" "$root")
            local rel_dir=$(dirname "$rel_path")
            local base_name=$(basename "$CR_FILENAME" .ml)
            if [ "$rel_dir" = "." ]; then
                exe_target="./${base_name}.exe"
            else
                exe_target="./${rel_dir}/${base_name}.exe"
            fi
        fi
        create_project_wrapper "$root" "dune exec -- $exe_target"
    else
        # Single-file compilation using ocamlopt
        # Copy to CR_TMPDIR first so ocamlopt writes intermediate files (.cmi, .cmx, .o) there
        local tmp_source="$CR_TMPDIR/$(basename "$CR_FILENAME")"
        cp "$CR_FILENAME" "$tmp_source"
        #ocamlc -o "$CR_SUGGESTED_OUTPUT_FILE" "$tmp_source" "$@"
        ocamlopt -o "$CR_SUGGESTED_OUTPUT_FILE" "$tmp_source" "$@"
    fi
}

build_erlang() {
    # Erlang: support rebar3 projects and standalone escripts/files
    project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "rebar.config")
    if [ -n "$project_root" ]; then
        (cd "$project_root" && rebar3 compile) || return $?
        # If there's an escriptize config, use the generated escript
        if grep -q "escript_main_app" "$project_root/rebar.config"; then
            (cd "$project_root" && rebar3 escriptize) || return $?
            create_project_wrapper "$project_root" "./_build/default/bin/$(basename "$project_root")"
        else
            create_project_wrapper "$project_root" "rebar3 shell"
        fi
    else
        # Standalone: use escript if it has main/1 or no module declaration
        # Otherwise, compile and run main/0 via erl -s
        local file=$(basename "$CR_FILENAME")
        local module=${file%.erl}
        module=${module%.escript}
        
        if grep -q "^-module(" "$CR_FILENAME" && grep -qE "main\s*\(\s*\)" "$CR_FILENAME" && ! grep -qE "main\s*\(\s*[^[:space:]\)]+\s*\)" "$CR_FILENAME"; then
            local out_dir="$(dirname "$CR_SUGGESTED_OUTPUT_FILE")"
            mkdir -p "$out_dir"
            erlc -o "$out_dir" "$CR_FILENAME" || return $?
            create_project_wrapper "$(dirname "$CR_FILENAME")" "erl -pa \"$out_dir\" -noshell -s $module main -s init stop"
        else
            create_project_wrapper "$(dirname "$CR_FILENAME")" "escript $file"
        fi
    fi
}

build_elixir() {
    # Elixir: check for mix.exs project root
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "mix.exs")}"
    if [ -n "$root" ]; then
        (cd "$root" && mix compile) || return $?
        create_project_wrapper "$root" "mix run"
    else
        # Single-file elixirc with wrapper execution
        local out_dir="$(dirname "$CR_SUGGESTED_OUTPUT_FILE")"
        mkdir -p "$out_dir"
        elixirc -o "$out_dir" "$CR_FILENAME" || return $?
        create_project_wrapper "$(dirname "$CR_FILENAME")" "elixir -pa $out_dir $(basename "$CR_FILENAME")"
    fi
}

build_haskell() {
    # Haskell: handles Stack, Cabal, and standalone GHC builds
    project_root_stack=$(find_project_root "$(dirname "$CR_FILENAME")" "stack.yaml")
    project_root_cabal=$(find_project_root "$(dirname "$CR_FILENAME")" "cabal.project")

    # If no cabal.project, look for .cabal files manually
    if [ -z "$project_root_cabal" ]; then
        local current_dir="$(dirname "$CR_FILENAME")"
        while [[ "$current_dir" != "/" ]]; do
            if ls "$current_dir"/*.cabal &>/dev/null; then
                project_root_cabal="$current_dir"
                break
            fi
            current_dir="$(dirname "$current_dir")"
        done
    fi

    if [ -n "$project_root_stack" ]; then
        (cd "$project_root_stack" && stack build) || return $?
        create_project_wrapper "$project_root_stack" "stack run"
    elif [ -n "$project_root_cabal" ]; then
        (cd "$project_root_cabal" && cabal build) || return $?
        create_project_wrapper "$project_root_cabal" "cabal run"
    else
        # Standalone file: use runghc through a wrapper
        create_project_wrapper "$(dirname "$CR_FILENAME")" "ghc $(basename "$CR_FILENAME") -o "$CR_SUGGESTED_OUTPUT_FILE" -hidir="$CR_TMPDIR" -odir="$CR_TMPDIR" "$@" "
    fi
}

build_nodejs() {
    # JavaScript / TypeScript / Node / Bun / Deno / Vite / Next.js
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "package.json deno.json deno.jsonc bunfig.toml")}"

    # Check for Deno project or deno config
    if [ -n "$root" ] && ([ -f "$root/deno.json" ] || [ -f "$root/deno.jsonc" ]); then
        if [ "$CR_IS_DIR" = true ] || [[ "$(basename "$CR_FILENAME")" =~ ^(deno\.json|deno\.jsonc)$ ]]; then
            create_project_wrapper "$root" "deno task start 2>/dev/null || deno run main.ts"
        else
            local rel_file=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$CR_FILENAME" "$root" 2>/dev/null || basename "$CR_FILENAME")
            create_project_wrapper "$root" "deno run -A \"$rel_file\""
        fi
        return 0
    fi

    # Check for package.json project or bunfig.toml project
    if [ -n "$root" ] && ([ -f "$root/package.json" ] || [ -f "$root/bunfig.toml" ]); then
        # Detect package manager
        local pm="npm"
        if [ -f "$root/bun.lock" ] || [ -f "$root/bun.lockb" ] || [ -f "$root/bunfig.toml" ]; then
            pm="bun"
        elif [ -f "$root/pnpm-lock.yaml" ]; then
            pm="pnpm"
        elif [ -f "$root/yarn.lock" ]; then
            pm="yarn"
        elif [ -f "$root/package-lock.json" ]; then
            pm="npm"
        fi

        # If package.json exists, inspect scripts
        if [ -f "$root/package.json" ]; then
            # Precedence of run scripts: dev (for Vite/Next/frontend apps), start, run, build
            local run_script=""
            if grep -q '"dev":' "$root/package.json"; then
                run_script="dev"
            elif grep -q '"start":' "$root/package.json"; then
                run_script="start"
            elif grep -q '"preview":' "$root/package.json"; then
                run_script="preview"
            elif grep -q '"build":' "$root/package.json"; then
                run_script="build"
            fi

            # If user targeted project root, package.json, or vite.config, use package manager script
            local base_name="$(basename "$CR_FILENAME")"
            if [ "$CR_IS_DIR" = true ] || [[ "$base_name" =~ ^(package\.json|bunfig\.toml|vite\.config\.(js|ts|mjs|cjs)|next\.config\.(js|ts|mjs|cjs))$ ]] || [ -n "$run_script" ]; then
                case "$pm" in
                    bun)
                        if [ -n "$run_script" ]; then
                            create_project_wrapper "$root" "bun run $run_script"
                        elif [ -f "$root/index.ts" ] || [ -f "$root/index.js" ] || [ -f "$root/src/index.ts" ] || [ -f "$root/src/index.js" ]; then
                            create_project_wrapper "$root" "bun run ."
                        else
                            create_project_wrapper "$root" "bun start"
                        fi
                        ;;
                    pnpm)
                        if [ "$run_script" = "start" ]; then
                            create_project_wrapper "$root" "pnpm start"
                        elif [ -n "$run_script" ]; then
                            create_project_wrapper "$root" "pnpm run $run_script"
                        else
                            create_project_wrapper "$root" "pnpm start"
                        fi
                        ;;
                    yarn)
                        if [ -n "$run_script" ]; then
                            create_project_wrapper "$root" "yarn $run_script"
                        else
                            create_project_wrapper "$root" "yarn start"
                        fi
                        ;;
                    *)
                        if [ "$run_script" = "start" ]; then
                            create_project_wrapper "$root" "npm start"
                        elif [ -n "$run_script" ]; then
                            create_project_wrapper "$root" "npm run $run_script"
                        else
                            create_project_wrapper "$root" "npm start"
                        fi
                        ;;
                esac
                return 0
            fi

            # Running a specific file inside the project
            local rel_file=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$CR_FILENAME" "$root" 2>/dev/null || basename "$CR_FILENAME")
            if [ "$pm" = "bun" ] && command -v bun >/dev/null 2>&1; then
                create_project_wrapper "$root" "bun run $rel_file"
            elif [[ "$CR_FILENAME" =~ \.(ts|tsx|mts|cts)$ ]]; then
                if command -v tsx >/dev/null 2>&1; then
                    create_project_wrapper "$root" "tsx $rel_file"
                else
                    create_project_wrapper "$root" "npx tsx $rel_file"
                fi
            else
                create_project_wrapper "$root" "node $rel_file"
            fi
            return 0
        elif [ -f "$root/bunfig.toml" ]; then
            # Bun project without package.json
            local rel_file=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$CR_FILENAME" "$root" 2>/dev/null || basename "$CR_FILENAME")
            create_project_wrapper "$root" "bun run $rel_file"
            return 0
        fi
    fi

    # Standalone single file execution (no project root found)
    local target_file="$(basename "$CR_FILENAME")"
    local dir_path="$(dirname "$CR_FILENAME")"

    if [[ "$CR_FILENAME" =~ \.(ts|tsx|mts|cts)$ ]]; then
        if command -v deno >/dev/null 2>&1; then
            create_project_wrapper "$dir_path" "deno run -A $target_file"
        elif command -v tsx >/dev/null 2>&1; then
            create_project_wrapper "$dir_path" "tsx $target_file"
        else
            create_project_wrapper "$dir_path" "npx tsx $target_file"
        fi
    else
        create_project_wrapper "$dir_path" "node $target_file"
    fi
}

build_python() {
    # Python: support project markers and standalone files
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "pyproject.toml requirements.txt")}"
    if [ -n "$root" ]; then
        local file_to_run="$(basename "$CR_FILENAME")"
        [ "$CR_IS_DIR" = true ] && file_to_run="main.py" # Default guess for directory
        create_project_wrapper "$root" "python3 $file_to_run"
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "python3 $(basename "$CR_FILENAME")"
    fi
}

build_latex() {
    create_project_wrapper "$(dirname "$CR_FILENAME")" "tectonic $(basename "$CR_FILENAME")"
}

build_dotnet() {
    # C# / .NET: support project-based build/run
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "*.csproj *.sln")
    if [ -n "$project_root" ]; then
        (cd "$project_root" && dotnet build) || return $?
        create_project_wrapper "$project_root" "dotnet run"
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "dotnet run"
    fi
}

build_ruby() {
    # Ruby: support Gemfile and standalone files
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "Gemfile")
    if [ -n "$project_root" ]; then
        create_project_wrapper "$project_root" "bundle exec ruby $(basename "$CR_FILENAME")"
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "ruby $(basename "$CR_FILENAME")"
    fi
}

build_php() {
    # PHP: support Laravel Artisan and standalone files
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "composer.json artisan")
    if [ -n "$project_root" ]; then
        if [ -f "$project_root/artisan" ]; then
            create_project_wrapper "$project_root" "php artisan serve"
        else
            create_project_wrapper "$project_root" "php $(basename "$CR_FILENAME")"
        fi
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "php $(basename "$CR_FILENAME")"
    fi
}

build_mojo() {
    # Mojo: handles single-file build, magic projects, and pixi projects
    project_root_pixi=$(find_project_root "$(dirname "$CR_FILENAME")" "pixi.toml")
    project_root_magic=$(find_project_root "$(dirname "$CR_FILENAME")" "mojoproject.toml")

    if [ -n "$project_root_pixi" ] && command -v pixi >/dev/null 2>&1; then
        (cd "$project_root_pixi" && SDKROOT=$(xcrun --show-sdk-path) && pixi run mojo build -o "${CR_SUGGESTED_OUTPUT_FILE}_bin" "$CR_FILENAME" "$@") || return $?
        create_project_wrapper "$project_root_pixi" "pixi run \"${CR_SUGGESTED_OUTPUT_FILE}_bin\""
    elif [ -n "$project_root_magic" ] && command -v magic >/dev/null 2>&1; then
        create_project_wrapper "$project_root_magic" "magic run mojo $(basename "$CR_FILENAME")"
    else
        export SDKROOT=$(xcrun --show-sdk-path 2>/dev/null)
        if command -v mojo >/dev/null 2>&1; then
            mojo build -o "$CR_SUGGESTED_OUTPUT_FILE" "$CR_FILENAME" "$@"
        elif command -v pixi >/dev/null 2>&1; then
            pixi run mojo build -o "$CR_SUGGESTED_OUTPUT_FILE" "$CR_FILENAME" "$@"
        else
            echo "Error: Neither 'mojo' nor 'pixi' found in PATH." >&2
            return 1
        fi
    fi
}

build_dart() {
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "pubspec.yaml")
    if [ -n "$project_root" ]; then
        create_project_wrapper "$project_root" "dart run"
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "dart run $(basename "$CR_FILENAME")"
    fi
}

build_lua() {
    create_project_wrapper "$(dirname "$CR_FILENAME")" "lua $(basename "$CR_FILENAME")"
}

build_r() {
    create_project_wrapper "$(dirname "$CR_FILENAME")" "Rscript $(basename "$CR_FILENAME")"
}

build_perl() {
    create_project_wrapper "$(dirname "$CR_FILENAME")" "perl $(basename "$CR_FILENAME")"
}

build_nim() {
    local project_root=$(find_project_root "$(dirname "$CR_FILENAME")" "*.nimble")
    if [ -n "$project_root" ]; then
        create_project_wrapper "$project_root" "nimble run"
    else
        create_project_wrapper "$(dirname "$CR_FILENAME")" "nim c -r $(basename "$CR_FILENAME")"
    fi
}

build_make() {
    local project_root=$(dirname "$CR_FILENAME")
    (cd "$project_root" && make) || return $?
    create_project_wrapper "$project_root" "make run"
}

build_cmake() {
    local project_root=$(dirname "$CR_FILENAME")
    (cd "$project_root" && cmake -B build && cmake --build build) || return $?
    echo "Warning: CMake run command might vary. Attempting 'make run' from build dir..." >&2
    create_project_wrapper "$project_root" "cd build && make run"
}

build_shell() {
    # Shell: run using the appropriate shell
    local shell="bash"
    [[ "$CR_FILENAME" == *.fish ]] && shell="fish"
    [[ "$CR_FILENAME" == *.zsh ]] && shell="zsh"
    create_project_wrapper "$(dirname "$CR_FILENAME")" "$shell $(basename "$CR_FILENAME")"
}

build_clojure() {
    # Clojure/CLJS: handles deps.edn, project.clj, bb.edn, shadow-cljs.edn, nbb.edn, and squint.edn
    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "deps.edn project.clj bb.edn shadow-cljs.edn nbb.edn squint.edn")}"
    local filename=$(basename "$CR_FILENAME")

    if [ -n "$root" ]; then
        if [ -f "$root/shadow-cljs.edn" ]; then
            # shadow-cljs project: prefer npx if available
            local cljs_cmd="shadow-cljs"
            command -v npx >/dev/null 2>&1 && cljs_cmd="npx shadow-cljs"

            # Default to watch mode for the first build found (often :app)
            if grep -q ":app" "$root/shadow-cljs.edn"; then
                create_project_wrapper "$root" "$cljs_cmd watch app"
            else
                create_project_wrapper "$root" "$cljs_cmd watch"
            fi
        elif [ -f "$root/squint.edn" ]; then
            create_project_wrapper "$root" "squint run"
        elif [ -f "$root/nbb.edn" ]; then
            create_project_wrapper "$root" "nbb run"
        elif [ -f "$root/deps.edn" ]; then
            # If it's a directory or the filename itself is deps.edn, just run clojure
            if [ "$CR_IS_DIR" = true ] || [[ "$filename" == "deps.edn" ]]; then
                create_project_wrapper "$root" "clojure"
            else
                # Run the specific file within the project context
                local rel_path=$(python3 -c "import os, sys; print(os.path.relpath(sys.argv[1], sys.argv[2]))" "$CR_FILENAME" "$root")
                if [[ "$LANGUAGE" == "cljs" ]]; then
                    create_project_wrapper "$root" "clojure -M -m cljs.main \"$rel_path\""
                else
                    create_project_wrapper "$root" "clojure -M \"$rel_path\""
                fi
            fi
        elif [ -f "$root/project.clj" ]; then
            create_project_wrapper "$root" "lein run"
        elif [ -f "$root/bb.edn" ]; then
            create_project_wrapper "$root" "bb run"
        fi
    else
        # Single file
        if [[ "$(basename "$CR_FILENAME")" == *.cljs ]]; then
             local squint_cmd="squint"
             if ! command -v squint >/dev/null 2>&1; then
                 if [ -x "$HOME/.bun/bin/squint" ]; then
                     squint_cmd="$HOME/.bun/bin/squint"
                 else
                     squint_cmd=""
                 fi
             fi

             if [ -n "$squint_cmd" ]; then
                 # Compile to a temporary directory to avoid cluttering the source dir
                 local out_dir="$CR_TMPDIR/squint_out"
                 mkdir -p "$out_dir"
                 $squint_cmd compile "$CR_FILENAME" --output-dir "$out_dir"
                 local js_file="${filename%.cljs}.mjs"
                 create_project_wrapper "$out_dir" "node \"$js_file\""
             else
                 # ClojureScript single file fallback: use clojure -M -m cljs.main
                 create_project_wrapper "$(dirname "$CR_FILENAME")" "clojure -M -cp . -m cljs.main \"$(basename "$CR_FILENAME")\""
             fi
        else
             # Clojure single file (prefer bb if available, fallback to clojure)
             if command -v bb >/dev/null 2>&1; then
                 create_project_wrapper "$(dirname "$CR_FILENAME")" "bb -cp . \"$(basename "$CR_FILENAME")\""
             else
                 create_project_wrapper "$(dirname "$CR_FILENAME")" "clojure -M -cp . \"$(basename "$CR_FILENAME")\""
             fi
        fi
    fi
}

get_rekursion_binary() {
    if [ -n "$REKURSION_BIN" ] && [ -x "$REKURSION_BIN" ]; then
        echo "$REKURSION_BIN"
    elif command -v rekursion >/dev/null 2>&1; then
        command -v rekursion
    elif command -v rekur >/dev/null 2>&1; then
        command -v rekur
    elif [ -x "$HOME/.local/bin/rekursion" ]; then
        echo "$HOME/.local/bin/rekursion"
    elif [ -x "/usr/local/bin/rekursion" ]; then
        echo "/usr/local/bin/rekursion"
    else
        echo "Error: 'rekursion' binary not found in PATH, ~/.local/bin, or /usr/local/bin." >&2
        return 1
    fi
}

build_loki() {
    local loki_bin=""
    if command -v loki >/dev/null 2>&1; then
        loki_bin="$(command -v loki)"
    elif [ -x "$HOME/.local/bin/loki" ]; then
        loki_bin="$HOME/.local/bin/loki"
    fi

    local rek_bin=""
    if [ -z "$loki_bin" ]; then
        rek_bin=$(get_rekursion_binary) || return $?
    fi

    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "rekursion.conf")}"
    local working_dir="${root:-$(dirname "$CR_FILENAME")}"

    # Check if AOT/WASM compilation is requested via flags
    local is_wasm=false
    for arg in "$@"; do
        if [[ "$arg" == "-target:wasm" || "$arg" == "--target=wasm" || "$arg" == "--wasm" || "$arg" == "--aot" || "$arg" == "-aot" ]]; then
            is_wasm=true
            break
        fi
    done

    if [ "$is_wasm" = true ]; then
        [ -z "$rek_bin" ] && rek_bin=$(get_rekursion_binary) || return $?
        local wasm_out="${CR_SUGGESTED_OUTPUT_FILE}.wasm"
        "$rek_bin" build "$CR_FILENAME" -target:wasm -out:"$wasm_out" "$@" || return $?
        if command -v wasm3 >/dev/null 2>&1; then
            create_project_wrapper "$working_dir" "wasm3 \"$wasm_out\""
        else
            create_project_wrapper "$working_dir" "$rek_bin wasm run \"$CR_FILENAME\""
        fi
        return 0
    fi

    local rel_file
    if [ -n "$root" ]; then
        rel_file="${CR_FILENAME#$root/}"
    else
        rel_file="$(basename "$CR_FILENAME")"
    fi

    if [ -n "$loki_bin" ]; then
        create_project_wrapper "$working_dir" "$loki_bin \"$rel_file\""
    else
        create_project_wrapper "$working_dir" "$rek_bin \"$rel_file\""
    fi
}

build_vasuki() {
    local vsk_bin=""
    if command -v vasuki >/dev/null 2>&1; then
        vsk_bin="$(command -v vasuki)"
    elif command -v vsk >/dev/null 2>&1; then
        vsk_bin="$(command -v vsk)"
    elif [ -x "$HOME/.local/bin/vasuki" ]; then
        vsk_bin="$HOME/.local/bin/vasuki"
    elif [ -x "$HOME/.local/bin/vsk" ]; then
        vsk_bin="$HOME/.local/bin/vsk"
    fi

    local rek_bin=""
    if [ -z "$vsk_bin" ]; then
        rek_bin=$(get_rekursion_binary) || return $?
    fi

    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "rekursion.conf")}"
    local working_dir="${root:-$(dirname "$CR_FILENAME")}"

    # Check if AOT/WASM compilation is requested via flags
    local is_wasm=false
    for arg in "$@"; do
        if [[ "$arg" == "-target:wasm" || "$arg" == "--target=wasm" || "$arg" == "--wasm" || "$arg" == "--aot" || "$arg" == "-aot" ]]; then
            is_wasm=true
            break
        fi
    done

    if [ "$is_wasm" = true ]; then
        [ -z "$rek_bin" ] && rek_bin=$(get_rekursion_binary) || return $?
        local wasm_out="${CR_SUGGESTED_OUTPUT_FILE}.wasm"
        "$rek_bin" build "$CR_FILENAME" -target:wasm -out:"$wasm_out" "$@" || return $?
        if command -v wasm3 >/dev/null 2>&1; then
            create_project_wrapper "$working_dir" "wasm3 \"$wasm_out\""
        else
            create_project_wrapper "$working_dir" "$rek_bin wasm run \"$CR_FILENAME\""
        fi
        return 0
    fi

    local rel_file
    if [ -n "$root" ]; then
        rel_file="${CR_FILENAME#$root/}"
    else
        rel_file="$(basename "$CR_FILENAME")"
    fi

    if [ -n "$vsk_bin" ]; then
        create_project_wrapper "$working_dir" "$vsk_bin \"$rel_file\""
    else
        create_project_wrapper "$working_dir" "$rek_bin \"$rel_file\""
    fi
}

build_rekursion() {
    local rek_bin
    rek_bin=$(get_rekursion_binary) || return $?

    local root="${project_root:-$(find_project_root "$(dirname "$CR_FILENAME")" "rekursion.conf")}"
    local working_dir="${root:-$(dirname "$CR_FILENAME")}"

    # Handle directory build or direct rekursion.conf target
    if [ "$CR_IS_DIR" = true ] || [ "$(basename "$CR_FILENAME")" = "rekursion.conf" ]; then
        local entry_file=""
        for candidate in main.rek app.rek main.loki index.rhtml App.rhtml main.vsk main.pad core.rek; do
            if [ -f "$working_dir/$candidate" ]; then
                entry_file="$candidate"
                break
            fi
        done

        if [ -z "$entry_file" ]; then
            # Scan top 2 levels for matching Rekursion family files
            entry_file=$(find "$working_dir" -maxdepth 2 -type f \( \
                -name "*.rek" -o -name "*.rekursion" -o \
                -name "*.vsk" -o -name "*.vasuki" -o \
                -name "*.pad" -o -name "*.padini" -o -name "*.loki" -o \
                -name "*.qp" -o -name "*.qpure" -o -name "*.al" -o -name "*.aloha" -o \
                -name "*.prakrit" -o -name "*.prak" -o -name "*.sa" -o \
                -name "*.awa" -o -name "*.awadhi" -o -name "*.rhtml" -o \
                -name "*.rcss" -o -name "*.oden" \) 2>/dev/null | head -n 1)
            if [ -n "$entry_file" ]; then
                entry_file="${entry_file#$working_dir/}"
            fi
        fi

        if [ -z "$entry_file" ]; then
            echo "Error: No Rekursion entrypoint found in '$working_dir'." >&2
            return 1
        fi

        create_project_wrapper "$working_dir" "$rek_bin \"$entry_file\""
        return 0
    fi

    # Check if AOT/WASM compilation is requested via flags
    local is_wasm=false
    for arg in "$@"; do
        if [[ "$arg" == "-target:wasm" || "$arg" == "--target=wasm" || "$arg" == "--wasm" || "$arg" == "--aot" || "$arg" == "-aot" ]]; then
            is_wasm=true
            break
        fi
    done

    if [ "$is_wasm" = true ]; then
        local wasm_out="${CR_SUGGESTED_OUTPUT_FILE}.wasm"
        "$rek_bin" build "$CR_FILENAME" -target:wasm -out:"$wasm_out" "$@" || return $?
        if command -v wasm3 >/dev/null 2>&1; then
            create_project_wrapper "$working_dir" "wasm3 \"$wasm_out\""
        else
            create_project_wrapper "$working_dir" "$rek_bin wasm run \"$CR_FILENAME\""
        fi
        return 0
    fi

    # Dialect-specific executions
    local ext="${CR_FILENAME##*.}"
    local rel_file
    if [ -n "$root" ]; then
        rel_file="${CR_FILENAME#$root/}"
    else
        rel_file="$(basename "$CR_FILENAME")"
    fi

    case "$ext" in
        oden)
            if command -v oden >/dev/null 2>&1; then
                create_project_wrapper "$working_dir" "oden run \"$rel_file\""
            else
                create_project_wrapper "$working_dir" "$rek_bin oden run \"$rel_file\""
            fi
            ;;
        qp|qpure)
            create_project_wrapper "$working_dir" "$rek_bin qpure run \"$rel_file\""
            ;;
        *)
            create_project_wrapper "$working_dir" "$rek_bin \"$rel_file\""
            ;;
    esac
}

build_command() {
    if [ "$CR_IS_DIR" = true ]; then
        case "$LANGUAGE" in
            go)     build_go "$@" ;;
            rs)     build_rust "$@" ;;
            zig)    build_zig "$@" ;;
            clj)    build_clojure "$@" ;;
            maven)  build_maven "$@" ;;
            gradle) build_gradle "$@" ;;
            js|ts|jsx|tsx|mjs|cjs|mts|cts|bun|deno) build_nodejs "$@" ;;
            py)     build_python "$@" ;;
            ex)     build_elixir "$@" ;;
            swift)  build_swift "$@" ;;
            odin)   build_odin "$@" ;;
            thor)   build_thor "$@" ;;
            ocaml)  build_ocaml "$@" ;;
            loki)   build_loki "$@" ;;
            vsk|vasuki|pad|padini) build_vasuki "$@" ;;
            rek|rekursion|qp|qpure|al|aloha|prakrit|prak|sa|awa|awadhi|rhtml|rcss|oden) build_rekursion "$@" ;;
            *)      echo "No project build command defined for directory: $CR_FILENAME"; exit 1 ;;
        esac
        return
    fi

    case "$CR_FILENAME" in
        *.go)    build_go "$@" ;;
        *.odin)  build_odin "$@" ;;
        *.thor)  build_thor "$@" ;;
        *.rs)    build_rust "$@" ;;
        *.cpp)   build_cpp "$@" ;;
        *.c)     build_c "$@" ;;
        *.swift|Package.swift|*/Package.swift) build_swift "$@" ;;
        *.zig)   build_zig "$@" ;;
        *.java)  build_java "$@" ;;
        *.kt)    build_kotlin "$@" ;;
        *.scala) build_scala "$@" ;;
        *.m)     build_objc "$@" ;;
        *.gleam) build_gleam "$@" ;;
        *.ml|*.mli|dune-project|*/dune-project|dune|*/dune) build_ocaml "$@" ;;
        *.ex|*.exs|mix.exs|*/mix.exs) build_elixir "$@" ;;
        *.erl|*.escript|rebar.config|*/rebar.config) build_erlang "$@" ;;
        *.hs|*.lhs) build_haskell "$@" ;;
        *.clj|*.cljs|*.cljc|*.edn|deps.edn|*/deps.edn|project.clj|*/project.clj|bb.edn|*/bb.edn|nbb.edn|*/nbb.edn|squint.edn|*/squint.edn) build_clojure "$@" ;;
        pom.xml|*/pom.xml) build_maven "$@" ;;
        build.gradle|*/build.gradle|build.gradle.kts|*/build.gradle.kts) build_gradle "$@" ;;
        *.js|*.jsx|*.ts|*.tsx|*.mjs|*.cjs|*.mts|*.cts|package.json|*/package.json|deno.json|*/deno.json|deno.jsonc|*/deno.jsonc|bunfig.toml|*/bunfig.toml|bun.lock|*/bun.lock|bun.lockb|*/bun.lockb|vite.config.*|*/vite.config.*|next.config.*|*/next.config.*) build_nodejs "$@" ;;
        *.py|pyproject.toml|*/pyproject.toml) build_python "$@" ;;
        *.cs|*.csproj|*/BUILD_ARTIFACT.csproj|*.sln|*/BUILD_ARTIFACT.sln) build_dotnet "$@" ;;
        *.rb|Gemfile|*/Gemfile) build_ruby "$@" ;;
        *.php|composer.json|*/composer.json) build_php "$@" ;;
        *.mojo|mojoproject.toml|*/mojoproject.toml) build_mojo "$@" ;;
        *.dart|pubspec.yaml|*/pubspec.yaml) build_dart "$@" ;;
        *.lua) build_lua "$@" ;;
        *.r|*.R) build_r "$@" ;;
        *.pl) build_perl "$@" ;;
        *.tex) build_latex "$@" ;;
        *.loki) build_loki "$@" ;;
        *.vsk|*.vasuki|*.pad|*.padini) build_vasuki "$@" ;;
        *.rek|*.rekursion|*.qp|*.qpure|*.al|*.aloha|*.prakrit|*.prak|*.sa|*.awa|*.awadhi|*.rhtml|*.rcss|*.oden|rekursion.conf|*/rekursion.conf) build_rekursion "$@" ;;
        *.nim|*.nimble|*/\*.nimble) build_nim "$@" ;;
        Makefile|*/Makefile) build_make "$@" ;;
        CMakeLists.txt|*/CMakeLists.txt) build_cmake "$@" ;;
        *.sh|*.fish|*.zsh) build_shell "$@" ;;
        *)      echo "No build command defined for this file type: $CR_FILENAME"; exit 1 ;;
    esac
}

# 1. Initialize CodeRunner environment and output paths
init_cr

# 2. Handle unsaved files (copy to temp if needed)
handle_unsaved

# 3. Check if the file matches a previous successful build (checksum)
check_checksum

# 4. Run the language-specific build command
build_command "$@"
status=$?

# 5. Post-build cleanup and output the result path for build_run.sh
post_build $status
