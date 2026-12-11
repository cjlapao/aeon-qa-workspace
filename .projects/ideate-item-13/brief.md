Author: brainstormer (agent, ideate-item-13 lane). Date: 2026-12-11.

## Scope
Verify the already-present optional `--name` flag in `cmd/hello` matches the idea ("hello --name Ada prints hello Ada"), run the repo's checks, and record the outcome against roadmap item 13. Touches only `cmd/hello/main.go`, `cmd/hello/main_test.go`, and the roadmap record — expected code change: none.

## Out of scope
No new flags, no changes to greeting logic or output format, no README or docs work, no i18n or language fallback, and no `go build ./...` (repo rule: it writes a 2.4 MB binary into the root). The reason: the feature already exists and is tested; anything beyond verification would duplicate the in-review goals for roadmap items 10–12.

## Acceptance criteria
1. `go vet ./...` passes clean.
2. `go test -count=1 ./...` passes, including `TestGreet`, `TestRunPrintsHello`, `TestRunPrintsNamed`, and `TestRunFailsWhenTheWriteFails`.
3. The greeting is "hello\n" with no flag and "hello Ada\n" with `--name Ada`, exactly as the idea words it.
4. An empty `--name` behaves like no flag (prints "hello").
5. The verification result is recorded on roadmap item 13, and the overlap with the item 10–12 goals is resolved by a person (approve one, decline the duplicates).

## Constraints
Go standard library only (already true — no dependencies in `go.mod` beyond the module line); changes, if any, confined to `cmd/hello` and its tests; no new dependencies; existing behavior may not change; test runs must bypass the Go test cache (`-count=1`) per repo convention; never run `go build ./...`.

## Test plan
Each criterion is proven by the existing suite plus two commands: `go vet ./...` for criterion 1, and `go test -count=1 ./...` for criteria 2–4 (the tests drive `run` with an injected writer, so the compiled binary is never executed). No new tests are expected; add one only if verification finds a gap.

## Deliverables
A verification note recorded against roadmap item 13 (commands run, outputs, pass/fail) and the resolved disposition of the duplicate goals. No new files are expected to be created.