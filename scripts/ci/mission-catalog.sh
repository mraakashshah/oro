#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C GOPROXY=off
: "${ORO_MISSION_TEST_CONTEXT:?set an explicit trusted Docker context}"
: "${ORO_MISSION_TEST_IMAGE:?set a pinned local Linux Go image ID}"

tmp=$(mktemp -d "${TMPDIR:-/tmp}/mission-catalog.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
tmp=$(realpath "$tmp")
fixture="$PWD/internal/mission/testdata/catalog"
make stage-assets
go build -o "$tmp/oro" ./cmd/oro

unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR ORO_PROJECT ORO_DB_PATH
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export ORO_HOME="$tmp/home"
mkdir -m 700 "$ORO_HOME"
export PATH="$tmp:$PATH"

snapshot() {
	git symbolic-ref HEAD
	git rev-parse HEAD
	git ls-files --stage
	git status --porcelain --untracked-files=all
	git hash-object main.go main_test.go go.mod note
}

exercise() (
	local variant=$1 expected=$2 base candidate proposal id digest status
	mkdir "$tmp/$variant"
	cd "$tmp/$variant"
	cp "$fixture/base/"* .
	git init -q
	git config user.email lab@example.org
	git config user.name Lab
	git add .
	git commit -qm base
	base=$(git rev-parse HEAD)
	if [[ $variant == live ]]; then
		test "$(shasum -a 256 main.go | cut -d' ' -f1)" = 9e6a1489b734ecfc629549c766ebae01100330dd477f228afd675b25947f763c
		proposal=$(oro build 'Make catalog list --format json emit [] instead of null for an empty catalog. Preserve all nonempty results, table output and errors.' --base "$base" --generate-main --checks "$fixture/checks.json" --context "$ORO_MISSION_TEST_CONTEXT" --image "$ORO_MISSION_TEST_IMAGE")
		id=$(jq -er '.id' <<<"$proposal")
		digest=$(jq -er '.digest' <<<"$proposal")
		oro mission approve "$id" --revision 1 --digest "$digest" | jq -e '.state=="approved"' >/dev/null
		oro mission run "$id" >"$tmp/outcome"
		oro mission status "$id" >"$tmp/saved"
		cmp "$tmp/outcome" "$tmp/saved"
		jq -e '
			.state=="reviewed_local" and .generated.author=="claude-sonnet-5-5"
			and .generated.reviewer=="claude-opus-5-5" and .generated.commit==.candidate_evidence.commit
			and (.generated.author_session|length)>0 and (.generated.review_session|length)>0
			and .generated.author_session!=.generated.review_session
			and (.candidate_evidence.results|keys)==["bogus","empty","nonempty","table"] and .failures==[]
			or error("Live mission did not pass: \(.state) \(.blocker)")' "$tmp/saved" >/dev/null
		local private
		private=$(jq -er '.generated.directory' "$tmp/saved")
		test "$(git -C "$private" rev-parse HEAD)" = "$(jq -er '.candidate_evidence.commit' "$tmp/saved")"
		test "$(git -C "$private" rev-parse HEAD^)" = "$base"
		test "$(git -C "$private" diff --name-only HEAD^ HEAD)" = main.go
		test -z "$(gofmt -l "$private/main.go")"
		test "$(git rev-parse HEAD)" = "$base"
		test -z "$(git status --porcelain)"
		echo 'Live model patch independently tested and reviewed, original checkout unchanged'
		return
	fi
	case "$variant" in
	crash)
		sed '/var rows /i\
        if len(data) == 0 && len(args) == 3 { panic("fixture") }
' main.go >changed
		mv changed main.go
		;;
	noop) : ;;
	*) git apply "$fixture/$variant.patch" ;;
	esac
	git commit --allow-empty -qam "$variant"
	candidate=$(git rev-parse HEAD)

	printf 'invalid unstaged Go source\n' >>main.go
	printf '// staged change\n' >>main_test.go
	git add main_test.go
	printf 'untracked\n' >note
	snapshot >"$tmp/before"

	proposal=$(oro build 'Return an empty JSON array for empty catalogs and preserve all other output' \
		--base "$base" --candidate "$candidate" --checks "$fixture/checks.json" \
		--context "$ORO_MISSION_TEST_CONTEXT" --image "$ORO_MISSION_TEST_IMAGE")
	jq -e '.state == "awaiting_decision" and .revision == 1' <<<"$proposal" >/dev/null
	id=$(jq -er '.id | select(type == "string" and length > 0)' <<<"$proposal")
	digest=$(jq -er '.digest | select(type == "string" and length > 0)' <<<"$proposal")
	if oro mission approve "$id" --revision 1 --digest "$(printf '%064d' 0)" >"$tmp/stale" 2>"$tmp/reason"; then
		echo "Accepted a stale approval" >&2
		exit 1
	else
		status=$?
		[[ $status == 1 && ! -s "$tmp/stale" && -s "$tmp/reason" ]]
	fi
	oro mission status "$id" | jq -e '.state == "awaiting_decision"' >/dev/null
	oro mission approve "$id" --revision 1 --digest "$digest" | jq -e '.state == "approved"' >/dev/null
	for action in run status inspect; do
		oro mission "$action" "$id" | jq -es --arg id "$id" --arg state "$expected" --arg variant "$variant" '
			length == 1 and (.[0] | .id == $id and .state == $state
				and (if $variant=="noop" then .findings.empty=="unchanged_behavior"
                 elif $variant=="crash" then .findings.empty=="unexpected_exit"
                 elif $variant=="always-empty" then .findings.nonempty=="output_mismatch"
                 else .failures==[] end))
			or error("unexpected mission result: \(.)")' >/dev/null
	done
	snapshot >"$tmp/after"
	diff -u "$tmp/before" "$tmp/after"
	echo "$variant: $expected, approval bound to digest, dirty checkout intact"
)

exercise correct awaiting_review
exercise always-empty refuted
exercise noop refuted
exercise crash refuted

if [[ ${ORO_MISSION_LIVE:-} == 1 ]]; then exercise live reviewed_local; fi
