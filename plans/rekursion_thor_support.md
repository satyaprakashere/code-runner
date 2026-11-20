# Plan & Gap Analysis: Rekursion Family and Thor Build & Run Support

## Executive Summary
This document outlines the architecture, gap analysis, and implementation roadmap for providing first-class build and run support for the Rekursion family of languages (Rekursion, Loki, and Vasuki) and Thor in `dotfiles/shell/build-scripts`. Frigga is intentionally excluded for now per specification.

---

## Gap Analysis

| Language / Dialect | Current State | Required State |
| :--- | :--- | :--- |
| **Thor (`.thor`)** | Lumped into generic `build_rekursion` as an interpreted dialect | Dedicated `build_thor` compiling natively using `~/.local/bin/thor` (an Odin lang modification) with `-file -out=` and project detection (`thor.conf`, `Makefile`, `ols.json`) |
| **Rekursion (`.rek`, `.rekursion`)** | Mixed in large case statement with all polyglot dialects | Explicit `build_rekursion` handling `.rek`, `.rekursion`, `rekursion.conf` projects, and WASM compilation |
| **Loki (`.loki`)** | Bundled in dialect list without specific toolchain fallback | Dedicated `build_loki` checking for `loki` binary or fallback to `rekursion` runtime; supports WASM compilation |
| **Vasuki (`.vsk`, `.vasuki`, `.pad`, `.padini`)** | Bundled in dialect list | Dedicated `build_vasuki` checking for `vasuki`/`vsk` binary or fallback to `rekursion` runtime; supports WASM compilation |
| **Frigga (`.fri`, `.frigga`)** | Active in generic rekursion handler | Excluded ("leave frigga for now") |

---

## Architecture & Implementation Details

### 1. Thor Implementation
- **Binary resolution**: Preference given to `~/.local/bin/thor`, falling back to `thor` in `$PATH`.
- **Single file execution**:
  `"$thor_bin" build "$CR_FILENAME" -file "${@:1}" -out="$CR_SUGGESTED_OUTPUT_FILE" ${CR_DEBUGGING:+-debug}`
- **Project / Directory execution**:
  - Root markers: `thor.conf`, `Makefile`, `ols.json`.
  - If `Makefile` is present: `make` and wrapper `make run`.
  - Otherwise: `"$thor_bin" build "$root" -out="$CR_SUGGESTED_OUTPUT_FILE" -show-timings "$@"` and wrapper `"$thor_bin" run .`.

### 2. Rekursion Family Implementation
- **Rekursion (`.rek`, `.rekursion`)**:
  - Binary resolution: `REKURSION_BIN` -> `~/.local/bin/rekursion` -> `rekursion` / `rekur` in `$PATH`.
  - Project markers: `rekursion.conf`.
  - Single file: runs `"$rek_bin" "$rel_file"` (or WASM build if `-target:wasm`).
- **Loki (`.loki`)**:
  - Checks for `loki` in `~/.local/bin` / `$PATH`, fallback to `rekursion`.
  - Project markers: `rekursion.conf`.
  - Supports script execution wrapper and `-target:wasm` AOT.
- **Vasuki (`.vsk`, `.vasuki`, `.pad`, `.padini`)**:
  - Checks for `vasuki` or `vsk` in `~/.local/bin` / `$PATH`, fallback to `rekursion`.
  - Project markers: `rekursion.conf`.
  - Supports script execution wrapper and `-target:wasm` AOT.
- **Frigga (`.fri`, `.frigga`)**:
  - Removed from active routing until explicit support is requested.

### 3. Dual Implementation Parity
- **Shell implementation**: Update `core/builder.sh` and `core/utils.sh`.
- **Go implementation**: Update `internal/builder/others.go` (`buildThor`), `internal/builder/rekursion.go` (`buildRekursion`, `buildLoki`, `buildVasuki`), `internal/builder/builder.go`, and `internal/config/config.go`.
- Rebuild Go binaries into `out/`.

### 4. Verification & Testing
- Unit and integration tests in `tests/builder.bats`.
- Direct execution test on real `.thor`, `.rek`, `.loki`, and `.vsk` files.
