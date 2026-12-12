# Run a local Oro mission

Use this experimental path to fix or check a small Go command. Oro reproduces the bug, waits for approval, runs the proposed commit in disposable Linux containers and compares the observed behavior with your examples. With model generation enabled it also seeks an independent review. The original checkout stays on its existing branch.

**Scope.** Use a trusted repository you control. Work from its root. The pinned tree can contain only ordinary root-level Go files and `go.mod`, up to 64 entries and 4 MiB of source. Include a passing test. The programs must compile offline without cgo, downloads or extra assets. Generation edits only `main.go` (up to 32 KiB) and the models see only that file and the objective. Keep secrets out of both. Use this route only for ordinary changes. Both models are Claude models, so it cannot provide cross-family review for high-risk work.

## Build and check your installation

From the Oro source directory, stage the embedded assets and build a separate binary. The examples use Bash, jq, Git, Go and Docker.

```bash
make stage-assets
go build -o ./oro ./cmd/oro
export ORO_BIN="$PWD/oro"
export ORO_FIXTURE="$PWD/internal/mission/testdata/catalog"
"$ORO_BIN" mission --help
bash scripts/ci/mission-replay.sh
```

Select a trusted local Docker context and a locally installed Go Alpine image. The example uses the profile and tag used in the development lab. Inspect the image ID before using it. Oro passes the immutable image ID to Docker with pulling disabled.

```bash
export ORO_MISSION_TEST_CONTEXT=colima-oro-factory
export ORO_MISSION_TEST_IMAGE="$(docker --context "$ORO_MISSION_TEST_CONTEXT" image inspect golang:1.26.10-alpine --format '{{.Id}}')"
printf '%s\n' "$ORO_MISSION_TEST_IMAGE"
bash scripts/ci/mission-catalog.sh
```

The catalog test creates disposable repositories. It expects the corrected commit to reach `awaiting_review` and an always-empty implementation to fail the nonempty check despite passing its repository tests. To also exercise generation with real Claude sessions, run `ORO_MISSION_LIVE=1 bash scripts/ci/mission-catalog.sh`. This sends the synthetic catalog example to Claude and uses the signed-in account. The test removes its temporary candidates on exit.

## Try a generated fix and keep the result

Create a disposable project from the same fixture. Save the proposal outside its working tree.

```bash
demo="$(mktemp -d)"
mkdir "$demo/catalog"
cp "$ORO_FIXTURE/base/"* "$demo/catalog/"
git -C "$demo/catalog" init -q
git -C "$demo/catalog" add .
git -C "$demo/catalog" -c user.name=Lab -c user.email=lab@example.org commit -qm base
pushd "$demo/catalog"
"$ORO_BIN" build 'Return [] for an empty JSON catalog. Preserve nonempty output, table output and errors.' \
  --base "$(git rev-parse HEAD)" --generate-main \
  --checks "$ORO_FIXTURE/checks.json" \
  --context "$ORO_MISSION_TEST_CONTEXT" --image "$ORO_MISSION_TEST_IMAGE" >"$demo/proposal.json"
jq '{id, revision, digest, state, plan, failures, blocker}' "$demo/proposal.json"
```

Read the [check file](../../internal/mission/testdata/catalog/checks.json) and proposal. Continue only if the state is `awaiting_decision` and the plan matches your intent. Approval binds this mission, its revision, the checkout, objective, model route, baseline evidence, environment and exact check definitions. The check inputs remain in the private journal.

**Model access.** Running this approved proposal sends the objective and committed `main.go` to Claude Sonnet 5.5. After the local checks pass, Claude Opus 5.5 receives the objective, original and candidate file in a separate session. The adapter requires a compatible authenticated Claude CLI, empty tool and MCP lists and matching model receipts. It cannot attest a particular reasoning effort. The roles use initial preferences. They have no measured performance ranking yet.

```bash
id="$(jq -er '.id' "$demo/proposal.json")"
"$ORO_BIN" mission approve "$id" --revision 1 --digest "$(jq -er '.digest' "$demo/proposal.json")"
"$ORO_BIN" mission run "$id" >"$demo/outcome.json"
"$ORO_BIN" mission status "$id" | jq '{state, failures, blocker, generated, candidate_evidence}'
```

If the state is `reviewed_local`, inspect the exact commit. The following commands create a patch outside the caller's checkout.

```bash
private="$(jq -er '.generated.directory' "$demo/outcome.json")"
commit="$(jq -er '.candidate_evidence.commit' "$demo/outcome.json")"
git -C "$private" show "$commit"
git -C "$private" diff "$commit^" "$commit" >"$demo/fix.patch"
popd
```

## Check an existing commit without a model

Replace `--generate-main` with `--candidate FULL_COMMIT_ID` at proposal time. Supply the full Git ID of each commit. Run the same approval and run commands from the same directory. No model receives your code. Success ends at `awaiting_review` because an externally supplied patch has no attested author.

The check file contains version 1 and 1–64 uniquely named probes. Each probe supplies argument strings, standard input, the expected base process result and the desired result. Include exact exit codes, stdout and stderr, including newlines. At least one expectation must change. Keep the complete JSON file within 65,536 bytes. A base mismatch refutes the reproduction. A candidate mismatch refutes the proposed fix.

## Interpret an outcome

Exit zero means Oro recorded or retrieved the state. Always inspect `.state`. A local decision never opens a PR, pushes a branch or changes a target ref.

| State | Next action |
|---|---|
| `awaiting_decision` | Inspect the proposal and approve its exact digest or start a new proposal. |
| `approved` | Start with `oro mission run ID`. |
| `blocked`, interrupted `reproducing` or `validating` | Resolve the reported prerequisite and use `oro mission resume ID`. Oro checks for retained containers before retrying. |
| Interrupted `implementing` or `reviewing` | Resume records an uncertain model outcome. Inspect retained work before starting a new proposal. Oro cannot safely infer whether the call finished. |
| `refuted` | Inspect the failed check IDs. Submit corrected inputs as a new proposal. A rerun cannot erase a known failure. |
| `needs_attention` | Inspect the blocker and retained candidate. The model invocation is never automatically repeated. |
| `awaiting_review` | Arrange review of the supplied commit. Use `oro mission verify ID` to repeat its local checks. |
| `reviewed_local` | Review the generated diff and evidence. Delivery remains a separate decision. |

State lives under the canonical Oro home in `missions/v1/<checkout-hash>/<id>/`. Keep this directory private and outside Git. It contains the SQLite snapshot history, private checks and any generated repository. Use the same checkout path and Oro home on restart. The recorded result describes the pinned commit at observation time. It makes no freshness claim about a moved branch.

The [design](../plans/2026-12-12-verified-software-factory-design.md) describes further stages, including remote delivery and benchmark qualification. Those stages remain outside this local workflow.
