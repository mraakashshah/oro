# Plan and check a team change

Use `oro mission team` for a trusted offline Go CLI with two or more disjoint implementation tasks. You supply the task graph, alternatives, objectives and private acceptance checks. Oro schedules independent work concurrently, preserves one journal per child and reruns all checks against a private combined commit. Your checkout stays unchanged.

## Test the integration gate

Build Oro and select a trusted Docker context and pinned image as described in [local missions](verified-missions.md). From the Oro source tree run the following command with both `ORO_MISSION_TEST_CONTEXT` and `ORO_MISSION_TEST_IMAGE` exported.

```bash
go test -race -count=1 -v ./internal/mission/team -run '^TestTeamIntegration$'
```

Require a PASS for the named test. Missing lab variables cause a skip. The fixture makes two real commits and verifies each in isolation. Each produces the correct individual field. A joint check expects a space but the command uses a comma. The first run must report `refuted` for the pair. The same commits with the comma requirement must reach `awaiting_review`.

## Describe the work

Save a private JSON file outside Git, with all fields present. Keep it within 65,536 bytes. Every probe uses the [local check format](../../internal/mission/testdata/catalog/checks.json). The following Bash example builds a plan for the two-field CLI in [the fixture](../../internal/mission/team/run_test.go). Replace the environment variables, files, objectives and probes with your repository's equivalents. Start in its root.

```bash
spec="$(mktemp)"
jq -n --arg base "$(git rev-parse HEAD)" --arg context "$ORO_MISSION_TEST_CONTEXT" \
  --arg image "$ORO_MISSION_TEST_IMAGE" '
  def output($value): {exit:0, stdout:$value, stderr:""};
  def probe($id;$value): {id:$id, args:[$id], stdin:"", base:output(""), want:output($value)};
  def task($id;$value): {
    id:$id, files:[($id+".go")], candidate:"", needs:[],
    objective:("Return "+$value+" for "+$id), checks:[probe($id;$value)]
  };
  {
    version:1, objective:"Format both fields", base:$base, context:$context, image:$image,
    tasks:[task("left";"a"),task("right";"b")], joint:[],
    decisions:[{
      question:"Which separator should the pair use?", answer:"",
      options:[
        {id:"comma",claim:"Use a comma",probe:probe("pair";"a,b")},
        {id:"space",claim:"Use a space",probe:probe("pair";"a b")}
      ]
    }]
  }' >"$spec"
oro mission team plan --file "$spec"
```

An empty answer returns `awaiting_decision` without an approval digest. Choose an option ID in the file and plan again. Its claim goes to each task and its probe joins the final suite. With no decisions, provide at least one `joint` probe. Every joint invocation must differ from the individual ones. Give each probe a unique ID. Each task must specify at least one behavior change.

Use 2–16 tasks. Assign existing Go implementation files to exactly one task each. Name prerequisite task IDs in `needs`. Tasks in a wave share an immutable base and integrate in sorted ID order. Subsequent waves start on the cumulative result. Child base expectations must also hold on the original base for joint reproduction. Resolve overlaps by consolidating changes into a single task or revising the graph.

A nonempty `candidate` must be a full commit ID for a direct child of the assigned base. Use supplied commits only in the initial wave. An empty string requests model generation. For generated work, approval allows a fresh scope critic to see the goals, claims, task IDs, dependencies and paths. Each author and reviewer also sees its assigned source. For fully generated plans a fresh integration reviewer sees every approved source before and after integration. Planning rejects a combination where every available reviewer also authored a task. Keep private probes and secrets out of public objectives. Supplied-only plans run without model calls.

## Approve and inspect

Review the exact file, approved source paths, expected outputs, selected choices and the returned task order. Only proceed if you authorize the model calls and local execution. Replanning after any byte change requires a new approval.

```bash
oro mission team plan --file "$spec"
oro mission team run --file "$spec" --digest "$approved_digest"
oro mission team status --digest "$approved_digest"
```

Use the same checkout and Oro home for status. Inspect `state`, `children`, `joint` and `blocker` even when the command exits successfully. A blocked check or refused scope critique requires investigation. A refuted joint check requires a new plan or fix. Review the combined `commit` in `directory` at `awaiting_review`. The controller leaves supplied or mixed work at `awaiting_review`. Fully generated work can reach `reviewed_local` only after the independent integration review. The team command cannot publish the combined diff. Run `ORO_MISSION_LIVE=1 bash scripts/ci/mission-team-live.sh` from the Oro root with the lab variables exported to exercise the synthetic two-task example through live Claude sessions.

Each digest starts at most once in its local state directory. After a crash, inspect the last checkpoint and retained work manually. The team controller does not resume in-flight waves or retry provider calls. Never delete a journal to bypass an uncertain result.
