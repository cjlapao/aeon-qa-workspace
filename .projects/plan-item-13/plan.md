## Understanding

### What we understood
Roadmap item 13's brief (doc-4add6f0fb007896e9bf73c0385d089c4) asks us to verify that the "already-present optional `--name` flag in `cmd/hello`" matches the idea — `hello --name Ada` prints `hello Ada` — run the repo's checks, and record the outcome. The brief's premise, however, is factually wrong in this checkout: I read `cmd/hello/main.go` (22 lines) and `cmd/hello/main_test.go` directly, and the program parses no arguments at all (the package comment literally says "takes no arguments"; `run(w io.Writer)` unconditionally writes `"hello\n"`), and a grep across the whole workspace finds no `--name`, no `greet`, no `TestGreet` and no `TestRunPrintsNamed` anywhere — those two files are the only Go code in the repo (`go.mod`: `example.com/aeon-qa`, go 1.22, no dependencies). So there is no flag to verify. What is really being asked underneath the literal wording is the brief's acceptance criteria as an end state: no flag prints `hello`, `--name Ada` prints `hello Ada`, an empty `--name` behaves like no flag, `go vet ./...` and `go test -count=1 ./...` pass, and the result is recorded on item 13. The reading I rejected: planning a pure-verification task — it would fail on arrival because the thing it verifies does not exist. The brief's own test plan authorizes this pivot ("add one only if verification finds a gap"): the gap is the whole feature, so the plan minimally implements it, confined to `cmd/hello` exactly as the brief's constraints allow. I also note the brief mentions overlap with in-review goals for roadmap items 10–12; resolving that overlap is a person's act (approve/decline), not code, and no plan task can do it — T3 hands it to a person explicitly.

### How we will do it
A three-task linear chain, all in `cmd/hello`, Go standard library only, stdlib `flag` package. T1 adds the flag at the existing test seam: a pure `greet(w io.Writer, name string) int` helper plus `run(w io.Writer, args []string) int` backed by `flag.NewFlagSet("hello", flag.ContinueOnError)`, and adapts the two existing tests to the new `run` signature so the suite stays green after every task. T2 adds the tests the brief names — `TestGreet` (table-driven over empty and `Ada`), `TestRunPrintsNamed`, plus the empty-`--name` case — so criteria 2–4 are all proven by named tests. T3 runs the repo's checks (`go vet ./...`, `go test -count=1 ./...`; never `go build ./...`, which the brief forbids because it writes a 2.4 MB binary into the root) and files a verification note document recording commands, outputs and pass/fail, with the items 10–12 duplicate disposition explicitly deferred to a person. The order is forced: the new tests need T1's signature (T1 → T2), and the note needs a green run to record (T2 → T3). Design decisions: keep behaviour in the injectable-writer seam so tests never execute the compiled binary (the existing convention); empty name handled in `greet` so criterion 4 holds at both helper and CLI level; flag-parse errors exit 2 while write failures keep exit code 1 (the existing `TestRunFailsWhenTheWriteFails` pins that). Alternative rejected: a hand-rolled argument loop instead of `flag` — `flag` is stdlib, handles both `-name` and `--name`, and is less code.

### What you will have at the end
`hello` grows the optional `--name` flag the idea always described: no flag prints `hello`, `--name Ada` prints `hello Ada`, `--name ""` prints `hello`. You can see it with `go run ./cmd/hello --name Ada` (the only build path allowed — `go build ./...` stays forbidden), and with `go vet ./...` clean and `go test -count=1 ./...` passing, including `TestGreet`, `TestRunPrintsHello`, `TestRunPrintsNamed` and `TestRunFailsWhenTheWriteFails`. A verification note document is filed against item 13 recording exactly what was run and its outputs. What will still NOT be true: the overlap with the in-review goals of roadmap items 10–12 is not resolved by this plan — a person must approve one and decline the duplicates, and T3's note says so rather than pretending the code decided it.

## Objective
Deliver the `--name` greeting feature for `cmd/hello` that roadmap item 13's acceptance criteria describe, by closing the gap between the brief's false "already-present" premise and the actual argument-less code: implement the flag at the existing test seam, prove all four named tests pass under `go test -count=1 ./...`, keep `go vet ./...` clean, and record the verification outcome against item 13 with the duplicate-goal disposition handed to a person. All changes are confined to `cmd/hello/main.go` and `cmd/hello/main_test.go`; standard library only; existing behaviour for the no-flag case is preserved exactly.

goal: Roadmap item 13 — the `--name` greeting flag exists in `cmd/hello`, its behaviour matches the idea, and the verification outcome is recorded.
outcome: `go run ./cmd/hello --name Ada` prints `hello Ada`; no flag prints `hello`; `--name ""` prints `hello`; `go vet ./...` and `go test -count=1 ./...` pass with the four brief-named tests; a verification note is filed against item 13.
deliverables: `--name` flag implementation in cmd/hello/main.go; four-test suite in cmd/hello/main_test.go; verification note document recorded against roadmap item 13.
in_scope: cmd/hello/main.go; cmd/hello/main_test.go; go vet ./... and go test -count=1 ./... runs; verification note document.
out_of_scope: new flags beyond --name; changes to greeting output format for the no-flag case; README/docs work; i18n; go build ./... (forbidden repo rule); resolving the items 10–12 goal overlap (a person's decision).
task_count: 3

Tech tags in use: go
## Test suite: hello-command

T1 — Add the optional `--name` flag to `cmd/hello` at the injectable-writer seam
- engineer: golang-engineer-loop
- tech: go
- depends_on: []
- est_changed_lines: 45
- detail: tasks/T1.md
- success_criteria: `go test -count=1 ./cmd/hello/` passes with the two adapted existing tests; no-flag output is exactly "hello\n"; write failure still returns exit code 1; no new dependencies in go.mod.
- files_expected: cmd/hello/main.go, cmd/hello/main_test.go

T2 — Add the brief-named tests: TestGreet, TestRunPrintsNamed, and the empty-name case
- engineer: golang-engineer-loop
- tech: go
- depends_on: [T1]
- est_changed_lines: 40
- detail: tasks/T2.md
- success_criteria: `go test -count=1 ./cmd/hello/` passes with TestGreet, TestRunPrintsHello, TestRunPrintsNamed and TestRunFailsWhenTheWriteFails all present and passing; `--name Ada` yields "hello Ada\n"; `--name ""` yields "hello\n".
- files_expected: cmd/hello/main_test.go

T3 — Run the repo's checks and record the verification outcome against item 13
- engineer: golang-engineer-loop
- tech: go
- depends_on: [T2]
- est_changed_lines: 0
- detail: tasks/T3.md
- success_criteria: `go vet ./...` exits 0; `go test -count=1 ./...` exits 0 with all four named tests passing; `go build ./...` was never run; a verification note document is filed against roadmap item 13 with commands, outputs and the person-deferred duplicate-goal disposition.
- files_expected: []