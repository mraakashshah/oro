# Draft a team change from a public objective

Use `oro mission discover` from a trusted Go project. The first call previews disclosure locally. The second sends your objective, requirements, exclusions and pinned source files to two fresh Sonnet design sessions and an independent Opus critic. The critic also receives both proposed designs. Keep private checks, credentials and customer data out of these inputs. Use ordinary-risk changes only.

Prepare a request outside the checkout. This example assumes the two-field command described in [team execution](mission-team.md) and a pinned Docker image.

```bash
work=$(mktemp -d)
jq -n --arg base "$(git rev-parse HEAD)" --arg context "$ORO_MISSION_TEST_CONTEXT" \
  --arg image "$ORO_MISSION_TEST_IMAGE" '{
    objective:"Set both string constants used by the existing two-field command.",
    requirements:["left must be a","right must be b","Preserve the existing comma separator for pair"],
    exclusions:["Changes to the main command or existing error behavior"],
    files:["left.go","right.go"], base:$base, context:$context, image:$image
  }' > "$work/request.json"
oro mission discover --file "$work/request.json" > "$work/disclosure.json"
jq . "$work/disclosure.json"
```

Inspect the listed files at the specified commit. If you authorize these three model calls, use the returned digest. Each invocation with a digest starts new calls. Keep the resulting private report.

```bash
oro mission discover --file "$work/request.json" \
  --digest "$(jq -er .digest "$work/disclosure.json")" > "$work/designs.json"
jq . "$work/designs.json"
```

The critic recommends design 1 or 2. A zero recommendation returns `needs_attention`. Revisit the objective or file selection in that case. At `awaiting_owner_review`, compare both designs. The following example extracts the recommended draft.

```bash
jq -e 'select(.state=="awaiting_owner_review") | .designs[.critique.recommend-1].spec' \
  "$work/designs.json" > "$work/plan.json"
oro mission team plan --file "$work/plan.json"
```

Each draft task owns one approved existing Go file. The controller preserves the objective, requirements, exclusions, environment and base. Designers can propose probes and decision options. Review the expected outputs against the actual CLI, add independent private checks and answer outstanding decisions in the extracted file. Rerun team planning after edits. Generated probe expectations are hypotheses. The discovery digest grants no execution or publication authority. Follow the [team runbook](mission-team.md) for separate plan approval.
