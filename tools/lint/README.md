# Lint policy

This module defines Testy's glint v1.0.4 linter. It replaces golangci-lint
v1.64.5, which was the version pinned in CI. Dependencies and Go 1.26.9 are
isolated from the library's module.

## Compatibility

- `golangci.DefaultAnalyzers` supplies errcheck, ineffassign, SA*, S*, and
  U1000. Exclude ST* and QF* (not enabled before); use the current vet suite
  plus the legacy optional vet checks, except fieldalignment. Keep the specific
  exception for shadowing `err` and the std-error-handling errcheck exclusion.
  Analyzer upgrades can change findings; there is no general default exclusion
  preset, matching the old policy.
- Use glint's gocritic adapter, disabling `ifElseChain`, and unparam adapter.
  Use native analyzers for asciicheck, errname, errorlint, exhaustive (default
  means exhaustive), paralleltest, and whitespace. `go vet` performs typechecking
  and includes tests. Glint does not impose the previous per-linter issue caps.
- Revive has no native adapter in this glint release; the local wrapper runs the
  exact enabled rule list and arguments from the prior config, with its 0.8
  confidence threshold. It reads files through the analysis pass and maps
  reported positions into the pass's file set. Revive's own partial typechecking
  has the same limitations as in the prior linter. Its diagnostics are reported
  without suggested fixes.
- The combined formatting analyzer runs gofmt, goimports (local import
  grouping, format-only), and gofumpt, and provides one whole-file suggested
  fix. Missing or unused imports are now compile errors rather than being
  auto-repaired by goimports; use gopls for that. Other analyzers only fix
  issues for which they expose suggested fixes.
- Gomodguard had no allow/block/version/replace restrictions configured, so
  there was no module policy to port. Nested tool modules are outside the
  root `./...`; they have their own tests. The old Nix/toolchain exclusions
  are obsolete (Nix was removed in #11; hidden directory trees are ignored
  by `go list ./...`). Generated-file handling may differ across native
  analyzers. The former 1-minute golangci-lint timeout has no glint equivalent.
- The `nolintlint` validator requires specific analyzer names and explanations,
  and detects unused suppressions. The four intentional interface comparisons
  formerly needed paired `staticcheck` directives; now only the comparison
  needs `SA4023` (the related assignment isn't a separate finding).

## Candidate project-specific analyzers

No AGENTS.md or similar agent rules are checked in. README/API docs and the
existing lint policy document the project's conventions (e.g. no testify,
parallel tests; those are already enforced). Three candidates from history:

1. **Print-like common.T.Error must not receive a format string.** In
   `139ba24` (#9), `t.Error("... %v", err)` printed the verb literally because
   the project interface intentionally exposes `Error(args ...any)` instead of
   `Errorf`. Use `inspect` and `pass.TypesInfo.Selections` to match calls to the
   specific `common.T.Error` method (and `MockT.Error`), then flag a constant
   first argument containing a real fmt verb when additional arguments exist.
   Exclude `%%`, dynamic strings, and unrelated Error methods. Test aliases,
   escaped percent signs, and the historical regression. Verify vet's printf
   analyzer does not already cover the interface before enabling.
2. **Preserve nil-vs-empty diagnostic values.** `87ae1cf` standardized formatting;
   `5d7cb65` switched to `%#v` because `%+v` obscures nil maps/slices. Match
   `fmt.Sprintf` immediately within `common.T.Error` in `check/`, flag `%v`
   and `%+v` (not arbitrary formatting in the rest of the codebase), and optionally
   suggest replacing the directive with `%#v` for non-string comparison values.
   Test width/flags/escaped percent and avoid blanket changes to string rendering.
3. **Typed arguments to testy Nil/NotNil should be nilable.** `94523a6` (#8)
   explicitly notes that the move to `any` cannot enforce nilability via Go's
   type system. Resolve calls to `check.Nil`, `check.NotNil`, `assert.Nil`, and
   `assert.NotNil` by package path and reject statically non-nilable types
   (including named scalar/struct/array types); allow nil, pointers, slices,
   maps, functions, interfaces, channels, unsafe.Pointer, and type parameters
   whose entire type set cannot be proven non-nilable. Since Testy itself
   tests non-nilable inputs intentionally, narrowly exempt those specific tests
   or scope the analyzer to Testy consumers. No autofix: the correct assertion
   depends on intent.

Each can be a small `*analysis.Analyzer` in this module (or `internal/` subpackage),
registered in the analyzer slice in `main.go` and tested with
`analysistest.Run` and testdata fixtures containing positive and negative cases.
These are proposals, not additional enforced policy.

## Timing assessment

Measured on Linux amd64 (2 logical CPUs) with the prior CI binary v1.64.5
(Go 1.24.0) and the built glint v1.0.4 binary (Go 1.26.9). Both checked
`./...`, including tests, without fixes. Each cache was primed; runs were
sequential with alternating order. For edits, a unique harmless source comment
was appended/replaced in `check/check.go`, `assert/assert.go`, or
`check/check_test.go` (two rounds), and both linters ran on that revision.
Only the necessary suppression spelling differed between tools; all measured
runs exited successfully. The edited files were restored afterwards.

Wall time, seconds (median and range):

| Workload | Runs per tool | golangci-lint | glint |
|---|---:|---:|---:|
| unchanged, warm | 5 | 0.973 (0.912–1.119) | 0.261 (0.150–0.290) |
| changed source, warm dependencies | 6 | 1.324 (1.200–1.562) | 2.469 (1.032–3.433) |

Glint was 3.7x faster for unchanged reruns, but 1.86x slower for this edit
workload. Edits to shared packages invalidate dependent analyses, and glint's
native gocritic adapter loads embedded rules in each uncached package process.
Test-only changes were substantially cheaper than changes to library packages.
The figures exclude building the linter, the old config verification step,
formatting/fixes, and CI actions/cache restoration; they measure lint execution,
not complete job duration. First dependency download and compilation of the
linter took about 58 seconds here; the first glint analysis took about 7 seconds
and identified the suppression discrepancies. These are observations, not
controlled cold-run comparisons.

Keep `bin/glint` built for fast direct/editor runs and cache both module sums
in CI (the test and lint jobs use separate Go toolchains). First-time CI setup
is likely slower than downloading the previous prebuilt binary; a warm CI cache
helps, but deployment on a new revision will resemble the edit workload better
than the unchanged workload. The migration's strongest value is extensible,
tested project-specific policy, rather than a general local or CI speed win.
