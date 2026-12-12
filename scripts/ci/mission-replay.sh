#!/usr/bin/env bash
set -euo pipefail

export LC_ALL=C GOPROXY=off
tmp=$(mktemp -d "${TMPDIR:-/tmp}/mission-replay.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT

make stage-assets
go test -race -count=1 -timeout=5m -json \
	-run '^(TestReplay|TestMissionReplay)' ./internal/mission/policy ./cmd/oro |
	tee "$tmp/events" |
	jq -r 'if .Action == "output" or .Action == "build-output" then .Output | rtrimstr("\n")
         elif .Action == "fail" and .Test then "FAIL \(.Package) \(.Test)"
         else empty end'

{
	printf 'oro/internal/mission/policy TestReplay%s\n' Author Corpus Decode Evidence Keys NoBacktracking Select Wire
	printf 'oro/cmd/oro TestMissionReplay%s\n' File Root Binary
	printf 'oro/cmd/oro TestMissionReplayBinary/%s\n' \
		valid ordinary tie no-author no-critic moved forged incomplete defect duplicate malformed empty
} | sort >"$tmp/expected"

jq -r 'select(.Action == "pass" and .Test) | "\(.Package) \(.Test)"' "$tmp/events" |
	grep -Fxf "$tmp/expected" |
	sort >"$tmp/passed"
diff -u "$tmp/expected" "$tmp/passed"
