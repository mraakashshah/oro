# Run a local Oro mission

Use this experimental path to fix or check a small Go command. Oro reproduces the bug, waits for approval, runs the proposed commit in disposable Linux containers and compares the observed behavior with your examples. With model generation enabled it also seeks an independent review. The original checkout stays on its existing branch.

**Scope.** Use a trusted repository you control. Work from its root. The pinned tree can contain only ordinary Go files, nested Go packages and a root `go.mod`, up to 64 entries and 4 MiB of source. Include a passing test. The programs must compile offline without cgo, downloads or extra assets. Use `--generate-main` to share only the objective and `main.go`. Use `--generate-files main.go,units/convert.go` to share and edit specific existing Go implementation files. Each is limited to 32 KiB. An entire model prompt must fit in 80 KiB. Keep secrets out of both. Use this route only for ordinary changes. Both models are Claude models, so it cannot provide cross-family review for high-risk work.

## Choose a workflow

- [Draft alternatives from a public objective](mission-discover.md), then [plan concurrent tasks and check their combined result](mission-team.md). Review all generated expectations before granting execution.
- [Authorize one repair](mission-repair.md) if a first attempt fails its behavior checks. Without this flag a refutation stops work.
- [Test both model assignments](mission-shadow.md) and [assess a frozen benchmark](mission-qualification.md). Inspect the [paired rehearsal results](../reports/mission-2026-12-12/README.md).
- [Exercise crash recovery](mission-interrupt.md) or [inspect the standalone browser demonstration](mission-preview.md).
- [Publish or reconcile an authorized draft](mission-delivery.md). This requires a separate grant and credential.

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

The catalog test creates disposable repositories. It expects the corrected commit to reach `awaiting_review` and an always-empty implementation to fail the nonempty check despite passing its repository tests. It also rejects a no-op and a crash. Inspect the redacted `findings` map for `unchanged_behavior`, `unexpected_exit` or `output_mismatch`. To also exercise generation with real Claude sessions, run `ORO_MISSION_LIVE=1 bash scripts/ci/mission-catalog.sh`. This sends the synthetic catalog example to Claude and uses the signed-in account. The test removes its temporary candidates on exit.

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

## Understand routing and control an approved run

Read `plan.selection` before approval. Without paired observations, one-file work prefers Sonnet for implementation and Opus for review. Multiple files reverse those roles. These are experimental preferences. With `--cohort FILE`, the controller checks the registry, harness, domain, risk and paired observations. At least 30 distinct issue families enable comparison by Wilson lower bound. The cohort is an operator assertion. Keep the supporting evidence for audit. Never use a held-out evaluation to train preferences on those same cases.

Classify risk before starting. Pass `--risk high` for sensitive changes. The current same-family registry blocks them. The default assumes ordinary risk. Oro does not independently certify the classification.

Run these commands from the same checkout with the same Oro home. Use the full ID printed by the proposal.

```bash
oro mission pause "$id"
oro mission status "$id"
oro mission resume "$id"
```

Pause fences future work. Resume checks the recorded phase. Resume from a previously approved idle state restores approval and requires an explicit run. Use `oro mission cancel ID` to stop future execution. An already issued external effect may still need reconciliation. To replace a stable proposal before any publication attempt, repeat the full build command with `--revise ID --revision N --digest HEX` and changed inputs. Oro records the parent digest, reproduces the new base and requires a fresh approval. Keep the private journal and earlier candidate directories.

After independent review, run `oro mission proof ID`. Oro rebuilds the base and candidate, repeats the repository tests for the candidate and compares behavior, tree and artifact digests with the recorded results. This makes no model calls. A proof in progress temporarily disables publication. A changed observation refutes the result. An interrupted check remains at `proof_pending` until you rerun the proof command.

## Check an existing commit without a model

Replace `--generate-main` with `--candidate FULL_COMMIT_ID` at proposal time. Supply the full Git ID of each commit. Run the same approval and run commands from the same directory. No model receives your code. Success ends at `awaiting_review` because an externally supplied patch has no attested author.

The check file contains version 1 and 1–64 uniquely named probes. Each probe supplies argument strings, standard input, the expected base process result and the desired result. Include exact exit codes, stdout and stderr, including newlines. At least one expectation must change. Keep the complete JSON file within 65,536 bytes. A base mismatch refutes the reproduction. A candidate mismatch refutes the proposed fix.

## Test a package from a larger repository

Use `oro mission project-go` from the repository root when you need to test one self-contained Go package. Pick a directory under the root module that contains only regular Go files, including tests. Write a small trusted Go command outside the repository that calls the package through its normal API. The command will become `main.go`. Keep expected answers in a separate checks file. Both the package and adapter must build offline using the standard library and the selected package alone.

```bash
work=$(mktemp -d)
"$ORO_BIN" mission project-go --base "$(git rev-parse HEAD)" \
  --package internal/protocol --adapter "$adapter" \
  --output "$work/fixture" > "$work/source.json"
jq . "$work/source.json"
```

Check the reported source commit, file list and adapter SHA-256. The new private Git repository has a single commit containing the pinned root `go.mod`, the selected package and the adapter. Oro ignores working-copy edits. It refuses an existing destination, a destination inside the source repository, or symlinks in the selected package.

Run the usual `oro build` workflow in `"$work/fixture"` with `--base "$(jq -er .base "$work/source.json")"`. For a supplied fix, apply and commit the patch there and pass its new commit as `--candidate`. Limit any generated changes to the implementation files. Inspect the final diff to ensure tests and adapter stayed unchanged.

This experiment verifies the isolated package only. The fixture has a different history from the original repository. Port the reviewed implementation diff to the original base in a clean worktree and run its integration tests before delivery. Never publish a fixture commit as a repository fix.

## Interpret an outcome

Exit zero means Oro recorded or retrieved the state. Always inspect `.state`. A local decision never opens a PR, pushes a branch or changes a target ref.

| State | Next action |
|---|---|
| `awaiting_decision` | Inspect the proposal and approve its exact digest or start a new proposal. |
| `paused` | Resume only after checking the prior state. |
| `proof_pending` | Resolve runner availability and repeat the proof command. |
| `stopping` | Reconcile an outstanding publication with its original grant. |
| `cancelled` | No new work. Preserve any existing remote receipts. |
| `approved` | Start with `oro mission run ID`. |
| `blocked`, interrupted `reproducing` or `validating` | Resolve the reported prerequisite and use `oro mission resume ID`. Oro checks for retained containers before retrying. |
| Interrupted `implementing` or `reviewing` | Resume records an uncertain model outcome. Inspect retained work before starting a new proposal. Oro cannot safely infer whether the call finished. |
| `refuted` | Inspect the failed check IDs. Submit corrected inputs as a new proposal. A rerun cannot erase a known failure. |
| `needs_attention` | Inspect the blocker and retained candidate. The model invocation is never automatically repeated. |
| `awaiting_review` | Arrange review of the supplied commit. Use `oro mission verify ID` to repeat its local checks. |
| `reviewed_local` | Review the generated diff and evidence. Delivery remains a separate decision. |

State lives under the canonical Oro home in `missions/v1/<checkout-hash>/<id>/`. Keep this directory private and outside Git. It contains the SQLite snapshot history, private checks and any generated repository. Use the same checkout path and Oro home on restart. The recorded result describes the pinned commit at observation time. It makes no freshness claim about a moved branch.

The [design](../plans/2026-12-12-verified-software-factory-design.md) describes further stages, including remote delivery and benchmark qualification. Those stages remain outside this local workflow.

## Test delivery with the synthetic catalog

This older Python harness exercises a separate catalog-only publication path. For the native command use [draft delivery](mission-delivery.md). The local mission stays at `reviewed_local`. A separate file records delivery. Run the offline controls from the Oro root with Python 3.11 or newer.

```bash
python3 -m unittest discover -s scripts/ci -p test_mission_delivery.py
```

For a live test, continue the generated example in the same Bash shell. Use an isolated test account with GitHub CLI and SSH access to an empty private repository named `oro-catalog-<suffix>` under that account. Set `repo` to the full owner/name and `rid` to the approved numeric ID. Inspect both commits including author metadata. Keep the mission JSON private. It contains paths and model session IDs.

```bash
root="$PWD"
export PATH="$root:$PATH"
base="$(jq -er '.baseline.commit' "$demo/outcome.json")"
digest="$(jq -er '.digest' "$demo/outcome.json")"
git -C "$private" log --format=full --stat "$commit"
```

Proceed only with permission to publish the exact commits, open a draft and post a result. The initial push requires an absent main branch. Keep one state file in a private directory throughout recovery. Starting with another file loses the record of writes already attempted.

```bash
: "${repo:?set owner/oro-catalog-suffix}" "${rid:?set repository ID}"
test "$(gh api "repos/$repo" --jq 'select(.private)|.id')" = "$rid" &&
  git -C "$demo/catalog" push --force-with-lease=refs/heads/main: "git@github.com:$repo.git" "${base}:refs/heads/main"
publish_catalog() (
  pushd "$demo/catalog" >/dev/null || exit 1
  python3 "$root/scripts/ci/mission_delivery.py" --publish --repo "$repo" --repo-id "$rid" \
    --base "$base" --head "$commit" --mission "$id" --digest "$digest" \
    --state "$demo/delivery.json" "$@"
)
publish_catalog --lose-response
publish_catalog
```

The first call deliberately stops after requesting a PR. The second should find one draft and wait for the status. Inspect the receipt and remote before continuing. Leave unexpected branches and PRs intact. An empty search after a request cannot rule out a delayed write.

Fetch the branch into a new clone and check its exact commit in Docker. Publish success only if the checks pass. This status reports a local run under the owner's identity. It provides no evidence of hosted CI.

```bash
git clone --single-branch --branch main "git@github.com:$repo.git" "$demo/remote" &&
  git -C "$demo/remote" fetch origin "refs/heads/oro/$id" &&
  test "$(git -C "$demo/remote" rev-parse FETCH_HEAD)" = "$commit" &&
  bash scripts/ci/mission-recheck.sh "$demo/remote" "$base" "$commit" >"$demo/recheck.json" &&
  gh api "repos/$repo/statuses/$commit" -f state=success -f context=oro/catalog \
    -f description='Catalog tests and four behavior checks passed in local Docker'
publish_catalog
```

Inspect the final receipt and PR URL. Repeat `publish_catalog` with the same grant to recheck the remote. The harness never merges, closes or deletes remote resources.
