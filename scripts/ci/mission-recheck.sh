#!/usr/bin/env bash
# Run from the Oro root against a clean, separately fetched catalog clone.
set -euo pipefail
export LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_NO_REPLACE_OBJECTS=1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR ORO_PROJECT ORO_DB_PATH
: "${ORO_MISSION_TEST_CONTEXT:?set a trusted Docker context}"
: "${ORO_MISSION_TEST_IMAGE:?set a pinned local Go image ID}"
if [[ $# != 3 || ! $2 =~ ^[0-9a-f]{40}$ || ! $3 =~ ^[0-9a-f]{40}$ ]]; then
	echo "usage: $0 CLONE BASE_SHA HEAD_SHA" >&2
	exit 2
fi
checks="$PWD/internal/mission/testdata/catalog/checks.json"
base=$2
head=$3
tmp=$(mktemp -d "${TMPDIR:-/tmp}/mission-recheck.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
export ORO_HOME="$tmp/home"
mkdir -m 700 "$ORO_HOME"

pushd "$1" >/dev/null
dirty=$(git status --porcelain)
[[ -z $dirty && -z $(git rev-parse --show-prefix) ]]
[[ $(git rev-parse "$base^{tree}") == b3e49f52b9898a179e3a206f0d71576a767d553f ]]
[[ $(git rev-list --parents -1 "$head") == "$head $base" ]]
[[ $(git diff --name-only "$base" "$head") == main.go ]]

proposal=$(oro build 'Return [] for an empty catalog and preserve other output' \
	--base "$base" --candidate "$head" --checks "$checks" \
	--context "$ORO_MISSION_TEST_CONTEXT" --image "$ORO_MISSION_TEST_IMAGE")
id=$(jq -er 'select(.state=="awaiting_decision" and .revision==1) | .id' <<<"$proposal")
digest=$(jq -er '.digest' <<<"$proposal")
oro mission approve "$id" --revision 1 --digest "$digest" | jq -e '.state=="approved"' >/dev/null
oro mission run "$id" | jq -es --arg base "$base" --arg head "$head" '
	def passed($oid): .commit == $oid and .failures == []
		and (.results|keys) == ["bogus","empty","nonempty","table"];
	if length == 1 and (.[0] | .state == "awaiting_review" and .failures == []
		and (.baseline | passed($base)) and (.candidate_evidence | passed($head)))
	then .[0] | {state, baseline, candidate_evidence}
	else error("catalog verification failed: \(.[0].state) \(.[0].failures)") end'
