#!/usr/bin/env bash
set -euo pipefail

export LC_ALL=C
tmp=$(mktemp -d "${TMPDIR:-/tmp}/mission-mutants.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
revision=$(git rev-parse --verify HEAD)
printf 'Testing mission replay at %s\n' "$revision"
git archive "$revision" >"$tmp/source.tar"

extract() {
	mkdir "$tmp/$1"
	tar -xf "$tmp/source.tar" -C "$tmp/$1"
}

run_gate() {
	(cd "$tmp/$1" && bash scripts/ci/mission-replay.sh)
}

mutant() {
	local name=$1 file=$2 edit=$3 test=$4 symptom=$5
	local src="$tmp/$name/$file" log="$tmp/$name.log"
	extract "$name"
	sed "$edit" "$src" >"$src.mutated"
	if cmp -s "$src" "$src.mutated"; then
		echo "$name mutation did not apply" >&2
		exit 1
	fi
	mv "$src.mutated" "$src"
	if run_gate "$name" >"$log" 2>&1; then
		echo "$name survived" >&2
		exit 1
	fi

	# Only accept a failure of the specific binary case with the predicted output.
	if ! awk -v test="TestMissionReplayBinary/$test" -v symptom="$symptom" '
		/^=== RUN/ { active = ($3 == test) }
		active && /exit [01], stdout/ {
			sub(/, want exit .*/, "")
			if ($0 ~ symptom) observed = 1
		}
		$0 == "FAIL oro/cmd/oro " test { failed = 1 }
		END { exit !(observed && failed) }
	' "$log"; then
		cat "$log" >&2
		echo "$name failed without the expected $test regression" >&2
		exit 1
	fi
	echo "Rejected $name via $test"
}

extract clean
run_gate clean
policy=internal/mission/policy
mutant registration cmd/oro/root.go '/newMissionCmd(),/d' valid 'unknown command'
mutant self-review "$policy/select.go" 's/p.ID != author.ID \&\& //' ordinary 'reviewer.*editor'
mutant stale "$policy/evaluate.go" 's/o.Candidate != candidate/false/' moved 'would_pass'
mutant ignored "$policy/evaluate.go" 's/return "failed"/return ""/' defect 'would_pass'
run_gate clean
