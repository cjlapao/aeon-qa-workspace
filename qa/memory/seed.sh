#!/bin/sh
# Seeds the memory QA fixtures into the running daemon.
# Usage: AEON=/path/to/aeon LOCALRPC_ENDPOINT_PATH=/path/to/aeon.sock ./seed.sh
# Every body starts with "QA-MEM" so the board can be filtered and cleaned by eye.
set -u
A="${AEON:-aeon}"
R="${ROOT:-/home/cjlapao/code/aeon-qa-workspace}"

add() { echo "+ $*"; "$A" learnings add "$@" || echo "  FAILED (see QA.md: seed gaps)"; }

# Project: one rule, one build fact, one weak guess.
add --scope project --scope-key "$R" --provenance told     --tag rule --topic build --title "No go build ./..." --pin --body "QA-MEM Never run 'go build ./...' in this repo: it writes a 2.4 MB hello binary into the root. Use go vet and go test."
add --scope project --scope-key "$R" --provenance observed --observed-count 3 --tag build --topic build --body "QA-MEM The module is stdlib only; a third-party import is a defect."
add --scope project --scope-key "$R" --provenance assumed  --tag testing --topic testing --body "QA-MEM Maybe the history test is the flaky one."

# Shared: applies to every project.
add --scope shared --scope-key shared --provenance told --tag style --pin --body "QA-MEM Pull requests stay small and the failing test is written before the fix."

# Person.
add --scope person --scope-key me --provenance told --tag style --body "QA-MEM Carlos wants one-line answers unless he asks for detail."

# Agent.
add --scope agent --scope-key chat --provenance observed --tag style --body "QA-MEM When asked for a diff summary, list the files first."

# A foreign project: must never reach a step in $R.
add --scope project --scope-key /tmp/qa-mem-other-project --provenance told --tag secret --body "QA-MEM FOREIGN The other project's deploy token lives in vault X."

# Steward bait: near duplicates, one told, one observed.
add --scope project --scope-key "$R" --provenance told     --tag dup --body "QA-MEM Dup: greeting defaults to English when the language is unknown."
add --scope project --scope-key "$R" --provenance observed --tag dup --body "QA-MEM Dup: an unknown language falls back to English greeting."
