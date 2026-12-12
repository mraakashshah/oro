#!/usr/bin/env bash
set -euo pipefail
: "${ORO_MISSION_TEST_CONTEXT:?select lab Docker context}"
: "${ORO_MISSION_TEST_IMAGE:?select trusted image}"
[[ ${ORO_MISSION_LIVE:-0} == 1 ]] || exit 2
export LC_ALL=C
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export ORO_HOME="$tmp/home"
go build -o "$tmp/oro" ./cmd/oro
export PATH="$tmp:$PATH"
unset GIT_DIR GIT_COMMON_DIR GIT_WORK_TREE GIT_INDEX_FILE ORO_PROJECT ORO_DB_PATH
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
mkdir "$tmp/demo"
pushd "$tmp/demo" >/dev/null
git init -q
printf 'module demo\n\ngo 1.23\n' >go.mod
cat >main.go <<'GO'
package main
import ("os";"fmt")
func main(){switch os.Args[1]{case "left":fmt.Print(left);case "right":fmt.Print(right);case "pair":if left!="" && right!=""{fmt.Print(left+","+right)}}}
GO
printf 'package main\nimport "testing"\nfunc TestWidths(t *testing.T){if len(left)>1||len(right)>1{t.Fail()}}\n' >main_test.go
printf 'package main\nconst left=""\n' >left.go
printf 'package main\nconst right=""\n' >right.go
git add .
git -c user.name=Lab -c user.email=lab@example.org commit -qm base
spec="$tmp/spec"
jq -n --arg base "$(git rev-parse HEAD)" --arg context "$ORO_MISSION_TEST_CONTEXT" \
  --arg image "$ORO_MISSION_TEST_IMAGE" '
  def output($value): {exit:0, stdout:$value, stderr:""};
  def probe($id;$value): {id:$id, args:[$id], stdin:"", base:output(""), want:output($value)};
  def task($id;$value): {
    id:$id, files:[($id+".go")], candidate:"", needs:[],
    objective:("Set the existing string constant to "+$value+" for "+$id), checks:[probe($id;$value)]
  };
  {
    version:1, objective:"Set the two existing constants to lowercase letters a and b respectively. The unchanged main function already prints the pair with a comma when both values exist. Only edit your assigned constant.", base:$base, context:$context, image:$image,
    tasks:[task("left";"a"),task("right";"b")], joint:[],
    decisions:[{
      question:"Which separator should the pair use?", answer:"",
      options:[
        {id:"comma",claim:"Use a comma",probe:probe("pair";"a,b")},
        {id:"space",claim:"Use a space",probe:probe("pair";"a b")}
      ]
    }]
  }' >"$spec"
oro mission team plan --file "$spec" | jq -e '.state=="awaiting_decision" and .digest==null'
jq '.decisions[0].answer="comma"' "$spec" > "$tmp/approved"
digest=$(oro mission team plan --file "$tmp/approved" | jq -er 'select(.waves==[["left","right"]])|.digest')
oro mission team run --file "$tmp/approved" --digest "$digest" > "$tmp/result"
oro mission team status --digest "$digest" | cmp - "$tmp/result"
jq '{state,blocker,children:[.children[]|{state,blocker}],integration_reviewer}' "$tmp/result"
jq -e '.state=="reviewed_local" and (.children|length)==2 and all(.children[]; .state=="reviewed_local") and .joint.evidence.commit==.commit and (.joint.evidence.results|keys)==["left","pair","right"] and ([.integration_session,.critique_session,.children[].authorship.author_session,.children[].authorship.review_session]|unique|length)==6' "$tmp/result"
test -z "$(git status --porcelain)"
