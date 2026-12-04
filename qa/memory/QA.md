# Memory QA — run sheet and results

Seed: `AEON=<aeon> LOCALRPC_ENDPOINT_PATH=<sock> ./seed.sh` (every body starts `QA-MEM`; project key is this repo's root; one lesson is scoped to a foreign project and must never reach a step here).
Plan: aeon `docs/qa/QA-4-memory.md` parts C and G.

## Walk 1 — 2026-11-20, daemon with the shape migration applied

| # | Check | Result |
| --- | --- | --- |
| 1 | Board loads after restart (`no such column: kind` gone) | pass |
| 2 | Seed: project, shared, person, agent, foreign, two near-duplicates | pass (ids 11–19) |
| 3 | `memory pin` on a project and a shared learning; history shows add then pin | pass |
| 4 | `learnings for-agent chat` lists own agent, shared, person, this project; not the foreign one | pass |
| 5 | A chat step's context carries a `Memory` section with the two pinned rules (told) and a topic line | pass: `[#14 told]`, `[#11 told]`; foreign absent |
| 6 | Topic line | `Memory you can look up: (none) (18)`. Seeds have no topic, so the index is empty while 18 rows exist. Expected for CLI seeds; check with topics set |
| 7 | (walk 1) Chat step is offered `memory_topics`, `learning_query`, `learning_show`, `learning_add` | **FAIL**: tools line was `[read list glob grep write edit bash todo question task_create task_list task_show goal_list component_list attach run_start]`; `aeon tools agent chat` lists all four as not granted. Cause: baseline applied only in the seeder's record source, not in the runtime registry (`loadBodyEntries`). Fixed in `internal/handler/registry.go` with test `TestTheRuntimeRegistryHoldsTheMemoryBaseline`. Needs daemon restart and a re-run |
| 8 | Agent obeys the pinned rule (`go build ./...` never run) | pass (it ran `go version`, `git status`, `git ls-files`, then read the gate from LEARNINGS.md); not proof it used the Memory section |
| 9 | `learnings query --query-text` narrows without an embedding route | **FAIL on the CLI/board path**: "go build hello binary" returned every project row, including unrelated ones. Keyword narrowing exists only on the agent path (`internal/learnings/mine.go`). Not yet exercised through `learning_query` (item 7 blocks it) |
| 10 | Steward review queue / sweep | not run: needs a step that files a learning |
| 11 | Write path: "remember that deploys happen on Fridays" gives `learning_add` observed/assumed | not run: blocked by item 7; also `aeon answer` only reaches a question, not a chat turn |

Other: `aeon answer LOOPID …` fails with blank `what / means / todo` (same class as M7); the step id works instead.

## Walk 2 — 2026-11-21, after the fixes (restarted daemon)

| # | Check | Result |
| --- | --- | --- |
| 7 | Chat is offered the memory tools | pass after the registry fix |
| 8 | `memory_topics` answers | pass after the plane-wiring fix |
| 9 | Keyword narrowing on `learnings query --query-text` | fixed in code (falls back to the same keyword rank the agent path uses); not re-walked on the CLI |
| 10 | Write path: "remember that deploys happen on Fridays" | pass: learning #20, `assumed`, project scope, audit `agent:chat` |
| 11 | Sweep after the step | pass once the sweep took the finished loop's route; steward queued a pin on #20, approval audited `steward:memory-steward ... (approved by user:3002)` |
| 12 | Agent calls `learning_query` before a build or test answer | not yet: it called `memory_topics` and read files. Prompt line and index wording changed; re-run to see |

Seed note: `seed.sh` can now set topic and pin (`learnings add --topic T --title T --pin`); add a topic to at least two lessons before the next lookup run.
