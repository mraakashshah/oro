#!/usr/bin/env bash
# Run from the Oro root. The browser and server each receive an isolated page.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cp -R internal/mission/testdata/preview "$tmp/preview"
probe=(uv run --no-project scripts/ci/mission-preview.py "$tmp/preview")
digest=$("${probe[@]}" --digest)
for policy in single multiple; do
	"${probe[@]}" --approve "$digest" --membership "$policy" --out "$tmp/$policy"
	jq -e --arg policy "$policy" --arg digest "$digest" '
        (.rollback|length)==2 and all(.rollback[]; .passed and .restored=="visible" and .replay=="used") and
		.passed and .membership==$policy and .fixture==$digest and
		([.checks[].width]|unique)==[375,1280] and
		([.checks[].actor]|unique)==["admin","guest","member"] and
		([.checks[]|select(.case=="existing")|.result]|unique)==
		[if $policy=="single" then "conflict" else "joined" end]
	' "$tmp/$policy/report.json"
	test -s "$tmp/$policy/375-expired.png"
	grep -q "Accept invitation" "$tmp/$policy/1280-expired.aria"
done
# Break the service contract while retaining the UI's local expiry warning.
sed 's/return "expired";/token = "fresh";/' "$tmp/preview/service.js" >"$tmp/changed"
mv "$tmp/changed" "$tmp/preview/service.js"
if "${probe[@]}" --approve "$digest" --membership single --out "$tmp/stale"; then exit 1; fi
test ! -e "$tmp/stale"
mutant=$("${probe[@]}" --digest)
if "${probe[@]}" --approve "$mutant" --membership single --out "$tmp/bad"; then exit 1; fi
jq -e '.passed==false and any(.checks[]; .case=="expired" and .result=="joined" and .message=="Invitation expired" and .passed==false)' "$tmp/bad/report.json"
