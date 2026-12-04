# Project Memory & Lessons Learned

> **Agent Instruction:** Read this file before starting any task to avoid repeat mistakes.

Module `example.com/aeon-qa` (`cmd/hello`, `internal/greeting`, `internal/history`).
Harvested from the greeting-CLI loop (`loop-dmwu5np32ihy`) on 2026-11-16. There is no git remote and no
PR/issue tracker, so `Ref` cites the loop slug and the task that produced the finding.

> **Provenance correction (2026-11-17, loop `loop-dmwy0tcjntn9`, operator decision D3) — read this before
> trusting anything below.** The paragraph above and the rows dated 2026-11-16 credit a prior greeting-CLI
> loop (`loop-dmwu5np32ihy`) with shipped work. **No such work ever landed:** `internal/` did not exist, no
> `*_test.go` and no `README*` existed anywhere in the module, that loop's branch
> `feature/loop-dmwu5np32ihy` is byte-identical to `main` with zero commits of code, and the bug/decision
> ids it cites (`B1`–`B9`, `D4`–`D7`) exist in no tracker — there is no remote and `gh` is unauthenticated.
> Its *technical* claims were re-measured by the later loop and are accurate, so they are kept as written
> (per D3: correct, do not delete). Read those rows as **verified facts about Go and git**, never as evidence
> that a package, bug or gate already exists. `internal/greeting` + `internal/history` are the *current*
> loop's planned layout, not inherited reality. Rows dated 2026-11-17 cite `discovery.md`/`scratch/notes.md`
> sections instead of task ids where the finding was measured on this machine before code was written.

## Top-Level Patterns (High Priority)

- **Go standard library only.** No third-party dependency may be added. Nothing enforces this today — there is no `go.sum` and no CI check (bug B8) — so it is a review item on every change. `go list -deps ./cmd/hello` is the proof: every import must be a stdlib path.
- **The verification gate is `go vet ./... && go test ./...`**, meaningful only where `gofmt -l .` is empty. `go build ./...` is deliberately **excluded**: it writes a 2.4 MB unstripped `hello` ELF into the repository root every run (bug B5), and a gate that mutates the working tree is a gate people stop running. *Status: proposed and held for the operator's decision (T9) — not yet adopted.*
- **Never silently fall back on invalid input.** An unknown language or a dropped flag must error, list the supported set, and exit non-zero (operator D6). A CLI that answers in a language you did not ask for teaches you nothing — the tempting `default: English` is the bug.
- **Anchor build-artifact patterns in `.gitignore` with a leading `/`** (`/hello`, not `hello`). An unanchored name matches a same-named *directory* at any depth, which silently untracks `cmd/hello/`.
- **Treat a `graph` `not-found` as an index gap, not as "the call does not exist."** This project's index has no stdlib call edges; corroborate chains with `go build`/`go vet`/`go test`/`go list -deps` and report the `not-found` honestly rather than concluding absence.
- **Never record here a package, file, bug, gate or decision you have not verified exists.** A false-provenance entry sends the next agent hunting for code that was never written, or copying a design nobody validated; annotate a wrong claim rather than deleting true technical content.

## Technical Debt & Gotchas

| Date | Category | Insight / Lesson | Ref |
|---|---|---|---|
| 2026-11-16 | Go | `flag` stops parsing at the first non-flag argument, so `hello Alice -lang=es` yields `lang=en` and leaves `-lang=es` in `flag.Args()` — reject any leading-dash leftover in `flag.Args()` with exit 1 instead of accepting it. | loop-dmwu5np32ihy / T6 |
| 2026-11-16 | Go | `flag.CommandLine` is `ExitOnError`, so a malformed flag exits **2** before your code runs; raise your own input errors as exit **1** via your own `os.Exit`, and reserve exit 0 for `-h`/`-help`. | loop-dmwu5np32ihy / T6 |
| 2026-11-16 | Tooling | When a review diff or a clone is unexpectedly missing source, run `git check-ignore -v <path>` before anything else — `hello` in `.gitignore` matched the directory `cmd/hello` so all Go source was untracked while `go build ./...` kept passing, because the symptom is an empty diff, not a broken build. | loop-dmwu5np32ihy / T1 (D7, bug B1) |
| 2026-11-16 | Go | In `history.Append`, `Load` and decode fully **before** taking the truncating `os.OpenFile`; a missing file reads as empty history with exit 0, a damaged one must fail naming the path and never be overwritten. | loop-dmwu5np32ihy / T5 (D5) |
| 2026-11-16 | Go | Resolve the history path lazily at first use, never in `init()` or in a flag default: `os.UserConfigDir()` errors when `$HOME` is unset or `XDG_CONFIG_HOME` is relative, and calling it at init turns that into a panic for a user who never asked for history. Honour the path-override flag **before** touching either function. | loop-dmwu5np32ihy / T5 (D4); widened by loop-dmwy0tcjntn9 / discovery §3.3 |
| 2026-11-16 | Go | Review every stdlib symbol against the `go 1.22` directive in `go.mod` (toolchain is `go1.26.6`): `go build` rejects only **language-level** too-new features via `-lang`, so a too-new *library* API (`slices.Collect`) builds clean and is caught solely by `go vet`'s `stdversion` check — never treat a green build as proof of version conformance. | loop-dmwu5np32ihy / T9 (bug B9); corrected by loop-dmwy0tcjntn9 / discovery §3.4 |
| 2026-11-16 | Process | State explicitly in a task spec when a dependency edge is sequencing-only rather than a code dependency, or a reader infers a coupling that is not there and a reviewer hunts for it. | loop-dmwu5np32ihy / plan (T4→T5, T8→T9) |
| 2026-11-17 | Go | Put CLI logic in `run(args []string, stdout, stderr io.Writer) int` and parse with `flag.NewFlagSet(..., flag.ContinueOnError)`, leaving `main` as `os.Exit(run(...))` — `flag.ExitOnError` in `main` hands your exit codes to the `flag` package and makes the behaviour untestable without a subprocess. | loop-dmwy0tcjntn9 / T6 (notes L3) |
| 2026-11-17 | Go | Render CLI JSON with `json.Encoder` + `SetEscapeHTML(false)` (stdlib `json.Marshal` rewrites `<`, `>`, `&` into `\u003c`-style escapes), and assert non-ASCII output on the **decoded** value — `strings.Contains(out, "こんにちは")` passes even when the bytes were mangled, so it looks like coverage and proves nothing. | loop-dmwy0tcjntn9 / T4 (notes L5, discovery §3.2) |
| 2026-11-17 | Tooling | Never assert an exit code from `go run` — it masks the child's status (it reported rc=1 for every case, including a clean `-h`); build to a path **outside** the repository (`go build -o /tmp/hello ./cmd/hello`) and check exit codes against that binary. | loop-dmwy0tcjntn9 / T6, T8 (notes L6, discovery §3) |
| 2026-11-17 | Testing | Treat a `[no test files]` line as a gate failure whenever every package is expected to have tests: `go test ./...` exits **0** with zero test files, so a green gate can mean nothing was ever run. | loop-dmwy0tcjntn9 / T8 (notes L8, bug B-f) |
| 2026-11-17 | Testing | Never let a test write the real per-user history path — pass the path-override flag pointed at `t.TempDir()`, and treat a test that reaches the default-path writer as a defect even when it passes, because on a developer machine it silently edits that person's real history file. | loop-dmwy0tcjntn9 / T5 (discovery risk 4) |
| 2026-11-17 | Architecture | Prefer a boolean flag (`-history`) over a subcommand for a stdlib `flag` CLI: `flag` stops parsing at the first non-flag argument, so `hello history` needs hand-rolled argv parsing and a second code path to test (operator D2). | loop-dmwy0tcjntn9 / T6 (operator D2, discovery §3.1) |
| 2026-11-17 | Process | Verify tracked-ness and existence directly (`git ls-files`, `git check-ignore -v`, `find`) before believing a diff is empty or a file "does not exist" — this module's `LEARNINGS.md` was itself untracked while two stray root files were tracked, so the ignore rules encoded the opposite of the intended priority. | loop-dmwy0tcjntn9 / T1 (bugs B-d, B-l) |
