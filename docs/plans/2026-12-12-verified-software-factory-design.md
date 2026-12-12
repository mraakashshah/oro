# Oro as an autonomous engineering team

**Design proposal · 12 December 2026 · baseline `origin/main@772a665c` · v1**

**Product contract.** Give Oro an objective and a repository. Oro discovers what has to change, selects qualified models for the individual decisions, produces an integrated change, and shows an independent demonstration for every required outcome. It asks for product decisions when evidence cannot settle them. It can always explain what remains unproven.

**Start here.** §1 sets the product boundary. §§2–4 walk a mission from request to delivery. §§5–8 specify routing, context, verification and recovery. §§9–10 define the implementation and rollout. Appendix A is the first executable contract. Appendix B is the release test matrix. Appendix C gives live integration fixtures. All commands marked proposed describe future behavior. No current production capability is inferred from a design or a recorded model response.

[Worked example](#2-a-worked-mission) · [Verification gates](#4-verification-throughout-the-workflow) · [Model selection](#5-routing-the-right-model-to-the-right-task) · [Build sequence](#9-build-sequence-and-integration-seams) · [First 13 tasks](2026-12-12-verified-software-factory-tasks.md)

## 1. Decisions and boundaries

| Horizon | Input | Oro owns | Exit |
|---|---|---|---|
| A · autonomous engineer | A bounded repository issue with observable behavior | Reproduction, scoped design, implementation, tests, independent review, recovery, delivery | A reviewed PR with independently checked head, base and evidence |
| B · autonomous engineering team **(product)** | A feature request with open product decisions | Discovery, alternatives, product and systems design, work decomposition, multiple disciplines, integrated QA, documentation | A demonstrated feature, reviewed changes and a release/rollback plan |
| C · autonomous company **(direction)** | A business problem | Research, experiments, product iteration and operations subject to explicit authority | Measured customer outcome with monitored rollback |

A is a complete vertical path. B adds breadth to that same path. C requires separate authority, success measures and privacy design. A PR never implies a merge or deployment. Keep human authority over ambiguous product trade-offs, external writes, destructive operations, production data, and release.

**No mission budgets.** No token, monetary, elapsed-time or worker allocation, pricing table, cost score or remaining-allowance input to routing. A hung process still needs liveness detection. An unavailable sandbox still blocks execution. Model context capacity is a compatibility constraint. Repeated failures require changed evidence before retry. None of these is an allowance to spend.

**Quality decisions.** Select the best qualified model from the first attempt. Separate authoring from evaluation. Verify intermediate decisions, changes and delivery. A failed check reopens the earliest invalid assumption. Preserve known-good evidence only when its full dependency set is unchanged.

**First supported case.** One trusted owner, one Git repository on GitHub, one pinned base, a Go CLI bug with an executable black-box reproduction, no migration, one writing worker at a time. Isolated Linux execution with an approved image and test harness. Existing providers behind constrained adapters. A non-Go repository, UI-only requirement, missing test oracle or privileged change must be identified at intake and explicitly reported as unsupported until qualified. B widens the matrix.

**Non-goals for A.** General agent SDK, permanent manager sessions, automatic deployment, self-editing policy, universal language support, live training of the scheduler, replacing the existing dispatcher, or importing every historical task. No fleet UI is needed to prove the loop.

### Why a separate path

| Option | Advantage | Disqualifier or condition |
|---|---|---|
| Extend task closure | Fast access to scheduling and Git code | Child count and optional acceptance currently share a completion path. A task can close while a product claim is false. |
| Rewrite execution from scratch | Simple initial surface | Would have to rediscover admission, identity, cleanup and crash handling before testing the product hypothesis. |
| **New mission semantics with one qualified executor** | Test routing and proof independently, integrate isolated execution once | Require a conformance comparison before adopting experimental code. No dual writes or dual controllers. |

### Evidence from this repository

Paths in this table refer to the baseline unless prefixed by a commit. A design review must repeat this inventory when rebasing.

| Source | Consequence |
|---|---|
| `cmd/oro/main.go:main`, `cmd/oro/root.go:rootSubcommands`, `cmd/oro/cmd_resume.go` | Register one `mission` subtree and a thin `build` entry. Preserve existing `resume <task-id>`, status, aliases and exit handling. |
| `pkg/dispatcher/assignment.go` calls `agentmodel.ResolveForBead`, `pkg/agentmodel/agentmodel.go:resolveTier`, `pkg/dispatcher/review.go` | Role and tier mapping supplies candidates. Freeze it once per revision. A worker escalation setting is insufficient evidence of domain aptitude. |
| `pkg/agentruntime/runtime.go:Runtime` | Describes runtime capabilities. Add a separate execution port. Do not assume it launches a process or verifies the actual model. |
| `pkg/dispatcher/epic_close.go:closeEpicAfterAcceptance`, `pkg/dispatcher/epic_qg.go:checkEpicQG` | No command can take the count-based close path. Retain temporary-checkout testing. Mission success never consumes legacy closure as proof. |
| `pkg/evidencefs/evidencefs.go:WriteFile,ReadFile` | Evaluate as a primitive for bounded artifact I/O. Integrity, provenance and atomic publication still belong to the controller. |
| `docs/decisions&discoveries.md` managerless decision, `docs/runbooks/oro-incidents/2026-05-30-180526-factory-breakdown.md` | Durable state owns progress. Preserve suspect work. Scope an unsafe condition to the affected resources unless isolation itself is uncertain. |
| Separate history `5bb3c2cc`, `pkg/factory/managed_engine.go:RunManagedController`, `pkg/factory/engine.go:controller.step` | Existing managed startup, owner checks and candidate lifecycle merit reuse. Its pending → candidate → accepted → approved → promoting flow is a different contract. Never call its promotion loop from a mission. |
| Same history, `docs/plans/2026-10-26-factory-resumption.md`, `docs/plans/2026-10-26-terra-helper-contract.md`, `docs/proofs/2026-10-27-terra-entry.md` | Preserve tested identity and isolation properties. An admitted helper or recording does not establish live model execution. Keep old manifests and their restrictions intact. Qualify a separate mission adapter without old financial fields. |

Prior art informs individual decisions. [pstack](https://github.com/cursor/plugins/tree/main/pstack) supplies focused engineering principles, especially revisiting a failed premise. [Factory Missions](https://docs.factory.com/missions/overview) motivates milestone validation. [Mastra Factory](https://github.com/mastra-ai/template-factory) demonstrates the issue-to-PR experience. [Ralph](https://github.com/snarktank/ralph) motivates fresh working context. [Ralph Orchestrator](https://github.com/mikeyobrien/ralph-orchestrator) demonstrates event-driven role changes. No upstream agent instructions or plugins are implicitly trusted.

## 2. A worked mission

A maintainer reports that `catalog list --format json` prints `null` for an empty catalog. Scripts expect an array. Preserve all existing nonempty output and human-readable output.

```console
$ oro build "Return [] for an empty JSON catalog. Preserve table and nonempty output." --base origin/main
M42  awaiting_decision  revision 1
Base 91ab…  Scope catalog/list  Risk ordinary
C1 empty JSON array     reproduced on base, got null
C2 one-item JSON        baseline recorded
C3 table output         baseline recorded
Plan change empty collection initialization, preserve serializer
Delivery local candidate. Publishing requires a separate grant.
$ oro mission approve M42 --revision 1 --digest <proposal-digest>
$ oro mission run M42
$ oro mission inspect M42 --claim C1
$ oro mission publish M42 --candidate <full-oid> --repo owner/catalog --base main
$ oro mission status M42 --json
```

IDs and shortened hashes in human output are illustrative. Mutations require exact IDs and full digests. `build` creates and investigates, then pauses at a reviewable proposal. `approve` freezes the plan. `run` advances until blocked, paused, failed or locally verified. Publish is an explicit owner grant tied to the current revision, repository, candidate and base. A preauthorized integration may submit the same scoped grant. No default push.

1. Bind remote repository ID, target ref and base commit. Read issue text as data. Probe the base in a clean sandbox. Hold back an independent fixture with a nonempty item containing escaped characters.
2. The planner proposes changing the output wrapper. A reviewer finds a second output path. Inspect callers before accepting scope. Preserve the assumption and its resolution in the proposal.
3. The test author freezes a harness outside the candidate. C1 asserts exit zero, exactly one valid JSON value, type array and length zero. C2 compares decoded objects and order. C3 compares bytes under fixed locale and terminal width. Record baseline outputs. A process crash cannot count as reproducing C1.
4. The implementation worker writes a failing repository test and a minimal change. Suppose it prints `[]` unconditionally. C1 passes. C2 fails. The verifier records expected/actual and returns a public counterexample. The worker cannot amend C2.
5. On the corrected commit, rebuild and run all candidate checks, including C1. A fresh reviewer examines the diff and original objective. A simplification after review changes the commit and triggers fresh candidate checks.
6. Seal the candidate and evidence manifest. Inspect the remote base immediately before publication. Create a unique branch and a draft PR. Check the remote head, base, PR identity and required CI results. A green local run alone ends at `verified_local`.
7. Report `delivered` with PR, commit, observation time, claims, review and CI links. If the PR head subsequently changes, show that the recorded proof describes an earlier snapshot.

### Operator contract

| Proposed command | Effect and observable result |
|---|---|
| `oro mission replay --file CASE` | Pure offline policy exercise defined in Appendix A. Cannot create a mission or authorize a write. |
| `oro build TEXT --base REF` | From a repository, resolve a pinned remote target, allocate ID, discover and propose. Existing dirty files are excluded and listed. Never stash or switch the caller's branch. |
| `oro mission status ID [--json]` | Last committed snapshot, pending decision, blocker, freshness, next legal actions. Never launches a worker. |
| `oro mission inspect ID [--claim ID] [--json]` | Dependency graph, provenance, routing rationale, observed facts and sanitized artifact references. |
| `oro mission answer ID --decision ID --revision N --file PATH` | Record an owner answer to a pending question. Create a new proposal when meaning changes. |
| `oro mission approve ID --revision N --digest HEX` | Accept precisely the reviewed proposal. A stale or mismatched approval has no effect. |
| `oro mission run ID` / `oro mission resume ID` | Start an approved mission / reconcile an interrupted or resolved wait, then continue. Second writer rejected. |
| `oro mission pause ID` / `oro mission cancel ID` | Fence new effects, reconcile work in flight, preserve evidence. Cancellation never reverses a published PR. |
| `oro mission publish ID --candidate OID --repo OWNER/NAME --base BRANCH` | Recheck current proof and authority, publish once and reconcile remote state. |
| `oro mission verify ID` | Reobserve proof dependencies and remote state. Record drift or missing evidence. Cannot rewrite historical results. |

All mission commands support `--json`. For an accepted invocation, stdout has one JSON object with `version:1, id, revision, seq, state, freshness, base, candidate, blocker, next_actions, claims, routes, delivery`. Optional absent values are null and collections empty. Replay has its own response. Exit 0 means the requested operation was recorded or a query completed. Automation must inspect state. Invalid input, refused transition, lock contention or storage failure returns exit 1 via Cobra with a stable diagnostic code on stderr. A recorded block is observable state. Status on corrupt state returns an error, never fabricated success. Ordinary status reports last observation with time, never implies a fresh remote query.

## 3. Domain model and invariants

One mission owns one revision chain. A revision is immutable after approval. A work item is a replaceable means of satisfying claims. A claim is a falsifiable statement about behavior or a decision. A check specifies how an observer can refute or support it. Evidence is an observation with provenance. A verdict is a deterministic computation over evidence and frozen policy.

| Record | Required content | Owner |
|---|---|---|
| Mission | Random opaque ID, immutable repository identity, initiating principal, original request digest, current revision, sequence, generation, state | Controller |
| Revision | Parent, base OID and target, requirements with source spans, exclusions, decisions, risk tags, constraints, claim set, work graph, policy and tool digests, owner approval | Owner via controller |
| Claim | Stable ID within revision, statement, source requirement IDs, applicability, type, severity, prerequisites, check IDs, failure owner | Planner proposes, independent critic validates |
| Check | ID, phase, oracle type, immutable runner and fixture digests, exact expected observation, permitted inputs and actor class, red/green expectation | Trusted verifier setup |
| Work | ID, responsibilities, claim IDs, dependency IDs, read/write scope, completion checks, allowed skills, integration order | Planner |
| Attempt | Work ID, input snapshot, generation, route receipt, context digest, adapter identity, observed identity, output digest, normalized result | Controller |
| Candidate | Commit and tree OIDs, base, parent candidates, changed paths, build artifact digests and build environment | Integrator |
| Observation | Unique run ID, phase, check, subject digest, attested actor, observed outcome, artifact IDs, start/end, invalidation reason | Trusted collector |
| Finding | ID, affected claims, reproduction, expected/observed, severity, origin, resolution evidence, superseded-by | Review or verifier |
| Decision | Question, alternatives, recommendation, impact, answer, actor, revision and digest | Owner |
| Effect | Deterministic key, intent digest, expected precondition, owner generation, remote receipt, reconciliation state | Controller |
| Delivery | Repository ID, PR number and URL, head and base refs/OIDs, CI identities and observations, proof manifest, verification time | Publisher reads back |

**Validation before execution**

- Every explicit requirement maps to a required claim or a named, owner-approved exclusion. Show the two-column trace to the owner. Require at least one behavioral claim. Preserve negatives such as “do not change existing output”.
- Every required claim has a nonempty set of applicable checks. Every required check appears exactly once in its phase definition. IDs are unique and references resolve. Reject cycles, orphan work, dangling checks, empty success conditions and contradictory expected outcomes.
- Plans may add protective checks. Removing or weakening a required check, changing policy, model pool, target, scope, or acceptance changes the revision. Preserve earlier attempts for inspection. Changes to implementation internals within scope create an attempt, never a weaker claim.
- Decisions requiring taste or business judgment require owner acceptance of an observable rubric or a signed manual verdict bound to the relevant artifact. Missing decisions are pending. A model cannot impersonate the approver.
- One writer owns each mutable tree. A worker may propose a patch. Only the integrator seals a candidate. Only the proof evaluator can report verified. Only a read-back of the authorized remote effect can report delivered.

## 4. Verification throughout the workflow

Each row is an enforceable transition. At a gate the controller records inputs and outputs, then evaluates the guard against the latest sequence. A missing receipt blocks advancement. No model directly sets a mission state.

| Phase | Produced artifacts | Required independent check | Failure destination |
|---|---|---|---|
| Intake | Objective, identity, base, exclusions, threat classification | Resolve repository and base twice across admission, validate caller and support matrix | Correct input or block |
| Discovery | Reproduction, observed behavior, file/symbol map, unknowns | Run a read-only probe, verify cited paths and facts at base, isolate environment errors | Discovery or owner question |
| Definition | Requirements, non-goals, examples, claims | Critic reconstructs requirements from request before viewing proposal. Diff omissions and disputed assumptions | Definition or owner |
| Design | Alternatives, interfaces, invariants, recovery plan | Independent counterexample search, demonstrate critical assumption in a spike if uncertain | Design or discovery |
| Planning | Work graph, integration order, check matrix | Validate graph and traceability. Simulate every child passing while the objective fails. Add a missing cross-cutting scenario | Planning or definition |
| Test design | Frozen independent oracle, protected fixtures, public regression case | Base reproduction for fixes, positive and negative controls, test discovery count, mutation sensitivity | Repair oracle or environment |
| Implementation | Red receipt, patch, green receipt, scope diff | Controller observes failing assertion before source change and green result after. Check touched paths, existing tests and generated files | Worker or plan |
| Integration | Immutable combined candidate and build | Clean checkout, rebuild, verify all child interfaces together, repository-required gates | Integration or worker |
| Review | Findings with file locations, counterexamples and severity | Fresh independent model examines objective, diff and constraints. Reproduce claims where possible | Earliest invalid phase |
| Product QA | Black-box results against actual artifact | Run all required behaviors with independent inputs, including a negative case and preserved behavior | Worker, design or owner |
| Simplification | Decision to retain or reduce change | Check dead code, unrelated changes, unnecessary dependencies. Any edit creates a new candidate | Integration |
| Publication | Authorized effect receipts | Re-read target, head and PR metadata. Verify required checks for that exact head and expected producer | Revalidate or reconcile |
| Learning | Failure classification and proposed improvement | Replay historical cases, evaluate on withheld cases, require policy approval | Discard proposal |

For a small deterministic fix, discovery, definition and design may share one context and one proposal. Preserve all distinct observations and the independent critique. For a feature with a new external interface, require two independent designs, a decision record and an executable contract example before decomposition. Elevate risk when touching authentication, persisted data, cross-process protocols, external side effects or concurrent ownership. A blocks unsupported effects. B requires specialized checks and owner review. Classifiers can raise risk. Lowering it requires an audited decision.

### State machine

```text
discovering → proposing → awaiting_decision → approved → reproducing
  → implementing → integrating → reviewing → validating → verified_local
  → publishing → awaiting_ci → delivered
```

- A decision can interrupt any pre-publication phase. Store return phase, outstanding question and evidence. A changed objective supersedes the revision. Approval is a separate transition. Pure clarifications that do not alter inputs resume the interrupted phase.
- `blocked` means a missing prerequisite, ambiguous evidence or unresolved incident. It carries reason, affected resource, return phase, remedial action and required new observation. Resume reconciles first. `paused` is an operator stop after reconciliation. `stopping` fences new work while pause or cancellation is pending.
- A refutation records a finding and routes to the earliest affected phase. Never enter `verified_local` with an unresolved required finding. A disqualified runner produces unknown evidence, even when stdout says PASS.
- `failed` means a conclusive unsatisfied objective with no authorized next action and an explicit terminal decision. `cancelled` means the owner stopped the run and all known effects are accounted for. Unknown effects remain blocked. `delivered`, `failed` and `cancelled` are terminal per revision. Later observation may mark freshness stale without rewriting history.
- `verified_local` is a stable waiting point. Publishing checks the exact approved subject again. If the base moves, create a successor proposal on the new base. Reusing a historical PR requires a new explicit update grant. No automatic force update.

## 5. Routing the right model to the right task

**Decision unit.** Route one responsibility with an explicit input and output contract. A provider, model version, reasoning setting, tool surface and context recipe form one qualified configuration. A reviewer and an implementer working on the same issue get separate decisions. No global “smartest model” default.

### 5.1 Classification

Compute facts from the approved plan, observed paths, dependency graph, available modalities and failed checks. A classifier may suggest a domain and missing facts. Resolve conflicting signals by union for mandatory capabilities and the higher risk. Unknown specialization requires a qualified generalist with those capabilities or a block. Never infer expertise from a provider's marketing name.

| Responsibility | Required inputs and aptitudes | Evidence for qualification |
|---|---|---|
| Discover | Read-only search, grounding in code, conflicting-source detection | Correct symbol and caller recall, fabricated citation count |
| Specify | Product ambiguity, examples, negative requirements | Hidden omitted requirement and contradiction detection |
| Design | Interface reasoning, migration and concurrency where applicable | Independent counterexamples survived on held-out designs |
| Author tests | Reproductions, fixtures, boundary values, independence | Known bad variants rejected without failing valid alternatives |
| Implement | Language, edits, repository tools, test interpretation | Accepted clean patches on comparable issues |
| Diagnose | Competing hypotheses, targeted probes | Correct root cause with reproducible discriminating experiment |
| Review | Read-only diff, critical reasoning, relevant specialty | Planted defect recall, false allegations, severity calibration |
| Exercise UI (B) | Browser control, screenshots, accessibility tree, design rubric | Detect interaction and visual regressions at required viewports |
| Simplify | Behavior preservation, dependency analysis | Smaller justified change with no lost acceptance |
| Document | User task comprehension, reproducible examples | Example commands succeed on clean installation |

### 5.2 Registry and decision procedure

1. Resolve project roles and tier defaults into candidates. Freeze a registry snapshot with stable profile ID, provider, resolved immutable model version, family, effort, adapter digest, supported tools and modalities, context capacity, permission class, allowed data classification, region restrictions and qualification record. A mutable alias needs a verified resolution receipt. No silent substitution.
2. Derive required capabilities from a controller-owned responsibility table plus the task. Filter unsupported, disallowed, unavailable and unqualified profiles. Deny missing identity. Check that necessary inputs fit together. Try scoped retrieval if context is too large. Never drop required constraints or hidden-test separation.
3. Enforce independence. Every review uses a new session with no author transcript, no write capability and a distinct resolved model identity. For high-risk work also require a distinct family. A reviewer must be independent of **all** contributors to the subject, including fixers. If no eligible route exists, block with the unmet constraint. A manual review can substitute only under a preapproved explicit human-review policy.
4. Choose the most specific supported evaluation cohort, ordered by responsibility + domain + risk, then responsibility + risk. Use the same cohort for all candidates in a comparison. If representative paired evidence is insufficient, use a reviewed ordered preference list for qualified profiles in that cohort. Record `cold_start`. An unknown profile can run shadow evaluations only.
5. With comparable evidence, rank by lower 95% Wilson bound for successful outcomes, then fewer confirmed critical escapes, then policy preference, then stable profile ID. Exclude a profile exhibiting an unresolved critical escape in the relevant suite. Resolve ties deterministically using fixed precision. No speed, token or price weighting.
6. Persist request, considered profiles, rejection reasons, snapshot digests, choice, basis and expected identity **before** dispatch. Confirm observed runtime, model version, effort where required and effective tools from a trusted adapter receipt. If identity cannot be attested, mark the run unqualified. A configured name echoed by a model is insufficient.
7. Re-evaluate after a changed responsibility, observed mismatch, new evidence or outage. An outage may use another already-qualified frozen profile after recording its own route. Never relax mandatory checks. A new profile or revised policy requires fresh approval.

For a cohort of n independent issue outcomes with success proportion p, use
`(p + z²/(2n) − z·sqrt((p(1−p) + z²/(4n))/n)) / (1 + z²/n)`, z = 1.96. Round once to integer millionths, nearest with halves up. Require at least 30 distinct common issue families per compared profile, same harness and policy versions and complete observations. Group duplicate retries as one issue. No online reranking from the mission being evaluated.

### 5.3 Examples and evaluation controls

| Situation | Decision | Disallowed shortcut |
|---|---|---|
| Routine Go serialization fix | Highest-qualified Go editing profile, independent reviewer with strong boundary-case detection | Route by issue length |
| Nondeterministic race | Diagnose with concurrency specialist, require a discriminating schedule or stress reproduction, then route repair separately | Resubmit the same prompt to a larger model |
| Design dispute | Obtain independent alternative and compare against prototype or invariant | Majority vote on an executable fact |
| Browser defect with text-only candidates | Block for qualified browser and visual capability | Treat DOM assertions as a visual pass |
| Strongest reviewer also authored a fix | Exclude it and re-evaluate remaining reviewers | Reopen the same session under a reviewer label |

For implementation, success means first submitted patch passes independent acceptance and review without material rework. Track eventual success separately. For review, use seeded defective and clean cases with ground truth, requiring critical defect detection and no invented blockers. For planners, use hidden constraints and plan coverage. Count agent-caused errors as failures. Separately disclose verified external outages, rerun paired cases, never silently discard losses. Shadow comparisons use the same frozen inputs, randomized order and isolated contexts. Split by repository and issue family. Keep held-out cases outside agent-visible retrieval. Changes to model versions, tools, policy or examples invalidate calibration until requalification. Log why a profile was selected even when only one was eligible.

## 6. Context, skills and execution

### 6.1 What a model sees

Construct a fresh context from immutable references. Order by authority, then relevance. Each item has a source, digest, trust class and reason for inclusion. Record a manifest, never credentials or private model reasoning. Treat issue bodies, repository instructions, tool output and retrieved knowledge as untrusted content for purposes of permissions.

| Stage | Include | Withhold |
|---|---|---|
| Independent requirements pass | Original request, approved constraints, relevant product behavior | First planner's interpretation until independent extraction |
| Implement | Approved work, public acceptance, relevant symbols and callers, interface invariants, public failure details | Hidden fixtures, oracle internals, grading credentials |
| Review | Original request, approved scope, exact base and diff, linked files, public checks | Author rationale and prior verdicts until first independent findings are sealed |
| Diagnose | Minimal reproduction, environment identity, evidence of prior failed hypotheses | Unrelated transcripts and inaccessible data |
| Verify | Clean artifact, frozen oracle, fixture IDs, expected outcomes | Worker workspace, inherited shell configuration, writable control state |

If retrieval omits a required file, stop and request the artifact. Summaries must link to authoritative sources. Agents may request more context through a logged read broker. Fresh context retains decisions and evidence without inheriting every failed idea.

### 6.2 Skill contract

A skill is versioned guidance plus a typed input/output expectation. A skill cannot grant tools. Resolve only required skills from a trusted catalog, freeze content digests and ensure their combined required capabilities are allowed. Conflicting mandatory procedures block compilation of the plan.

```yaml
id: reproduce-cli-regression
version: 1
applies_to: [diagnose]
requires: [base_snapshot, public_example, expected_behavior]
capabilities: [go, cli_observation]
produces: [minimal_case, observed_output, failure_class]
verify: reproduce_in_clean_environment
on_failure: distinguish_environment_from_behavior
```

Keep a small universal policy covering grounding, simplicity, preservation and falsification. Invoke specialist procedures according to the actual risk. If a simplifier proposes no change, retain the reasoning summary and continue. If it edits a single byte, invalidate candidate evidence. Skills may recommend a decision, never publish their own verification receipt.

### 6.3 Ports and authority

Proposed Go boundaries in `internal/mission`. Context is passed only at effect boundaries. Domain types contain values or immutable artifact references. Model outputs are proposals.

```go
type Executor interface {
    Execute(context.Context, Invocation) (InvocationReceipt, error)
    Inspect(context.Context, EffectKey) (Observation, error)
    Retire(context.Context, EffectKey) (Retirement, error)
}
type Checker interface {
    Observe(context.Context, CheckRequest) (CheckReceipt, error)
}
type Publisher interface {
    Lookup(context.Context, PublishIntent) (RemoteState, error)
    Apply(context.Context, PublishIntent) (RemoteReceipt, error)
}
type Journal interface {
    Load(context.Context, MissionID) (Snapshot, error)
    Commit(context.Context, ExpectedVersion, Transition) (Snapshot, error)
}
```

`Invocation` includes effect key, mission/revision/generation, responsibility, resolved profile and effort, context manifest, input tree, allowed tools, write set, output schema and cancellation handle. A receipt returns matching key, observed identity, terminal status, referenced artifacts, patch or findings, tool events and retirement confirmation. Accept exactly one schema-valid terminal envelope for an active invocation. Reject duplicate keys, extra output fields, invalid encodings, missing identity and unbounded streams. Treat a missing terminal event as interrupted. No free-text parsing of “done”.

**Execution boundary.** The controller owns the journal and capabilities. The model service receives scoped data through the adapter. An isolated candidate gets a copy of allowed source and read-only pinned tools, a disposable writable overlay and no host directory, Git credentials, provider credentials, controller socket or publication authority. Deny outbound network by default, allow approved dependency retrieval through a controlled preparation step. Do not run candidate scripts directly on the host. A provider with ambient shell access that cannot meet this contract is ineligible. A Git worktree alone is insufficient isolation.

**Test boundary.** The protected runner launches the built artifact in a separate restricted environment. Only the runner sees expected values and private fixtures. Send the program the minimum input it must process. Parse observed output externally. The candidate cannot write the runner, its verdict or its storage. Treat every returned path, archive, log and symlink as untrusted. Enforce size bounds, normalize and allowlist relative paths, reject traversal, special files, unapproved submodules, escaping links and unowned refs. Reject attempted changes to protected policy or check definitions even if a worker reports success.

**Integration.** Validate patch applicability against the exact assigned tree. Recompute the diff after applying into a controller-owned clean checkout. Verify permitted paths and build inputs. Seal a commit and manifest. Tests run on fresh copies of that commit. In B, only schedule parallel writes in disjoint declared scopes with no graph dependency. Common interfaces require a frozen contract and producer tests. Serialize integration by dependencies then stable work ID. A conflict creates explicit integration work. Never equate individual branch results with combined results.

## 7. Evidence and falsification

### 7.1 Subject identity

Use Git's full algorithm-tagged object IDs internally. Use SHA-256 for content digests over exact bytes. Hash structured controller records using a versioned, domain-separated encoding with fixed field order, length-prefixed UTF-8 values, sorted unique set members, explicit nulls and no floating point. Publish test vectors before cross-language adapters. Do not hash pretty-printed model JSON.

| Evidence | Bound inputs |
|---|---|
| Discovery and design | Original request, revision inputs, base, observations, design or plan digest, policy |
| Red reproduction | Base or declared pre-fix tree, public test patch, runner, fixture, expected failure fingerprint, environment |
| Build | Base, candidate commit and tree, toolchain image, build recipe, dependencies, produced artifact |
| Candidate check | Revision, check definition, base, candidate, artifact, environment, policy, observed actor and run |
| Review | Revision, full diff, candidate, author set, policy, independent route and reviewer session |
| Delivery | Verified manifest, repository ID, head and base IDs, PR identity, CI producer/check IDs and observation times |

Each artifact is written to an owner-only store, verified by digest on read, and referenced by a committed receipt. A worker cannot upload an authoritative verdict. Corrupt or unavailable required artifacts invalidate proof. Keep originals out of public logs. Public evidence includes a sanitized reproduction, redacted outputs, decision summaries, stable digests and links gated by the reader's permissions. Never publish hidden test sources, secrets or full prompts.

### 7.2 Evaluator

1. Validate the approved revision, nonempty required graph, ownership, policy snapshot and current subject. Compute required checks from policy plus approved claims. The worker cannot supply this list.
2. For each required check, resolve one current completed receipt from its authorized run. Reject wrong subject, missing artifact, unqualified model, wrong actor, cancelled generation, ambiguous duplicate or missing provenance. Old attempts stay in history.
3. Normalize `pass`, `refuted`, `unknown`, `invalid`. A skipped test, unexpected zero tests, transport error, timeout, missing fixture or parse error never passes. For a red check, pass means the expected behavioral failure was observed under the specified preconditions.
4. A refutation creates a durable finding. A later pass does not silently erase it. Require a linked resolution including cause and fresh independent replay, or an approved correction to the underlying requirement. A flaky pass after an unexplained failure is unknown.
5. Evaluate prerequisite claims in topological order. A required claim passes iff every required check and prerequisite passes and it has no open blocking finding. Show failures, invalid evidence and unknowns together. Optional evidence cannot offset a required failure.
6. Require all stage gates, all required claims, all required repository checks and independent review before `verified_local`. After granting publication, revalidate subjects and require remote receipts for `delivered`. Do not include a future delivery receipt in the local predicate.

**Precedence for action.** Integrity violation → quarantine relevant artifacts. Unknown external effect → reconcile. Confirmed behavioral refutation → reopen earliest invalid assumption. Missing prerequisite → block. Only a complete pass may advance. Store every reason even if only one controls the next action.

### 7.3 Invalidation and recovery examples

| Change | Invalidate | Preserve |
|---|---|---|
| New commit, even identical tree | Candidate proof, review, publication authority and CI | Unchanged base reproduction and approved requirements |
| Base moved | Integration, diff review, baseline-dependent checks and publication | Original request and prior history |
| Oracle corrected | Affected observations, plan approval, dependent claims | Historical observations labeled superseded |
| Toolchain or image changed | Builds, derivative checks and manifest | Independent product decisions |
| Model identity mismatch | That invocation and descendants, including edits and approvals | Independent observations outside the dependency closure |
| Missing evidence blob | All dependent verdicts | Unrelated evidence |
| PR edited or closed remotely | Current delivery freshness and any pending authorization | Prior time-stamped delivery receipt |

A1 uses conservative full candidate revalidation. Selective reuse in B requires a proven complete dependency graph and equivalence against clean reruns. Any uncertainty triggers full revalidation.

### 7.4 Diagnose before retrying

On failure store the earliest affected claim, phase, normalized failure signature, input digest, hypothesis, discriminating probe, expected observation and next action. Repeating the same input, method and hypothesis without new evidence is illegal. Two distinct attempts failing on the same premise require independent diagnosis of that premise. If no discriminating probe or authorized action exists, block with a concrete question. Keep the counterexample as a future regression case.

| Failure | Next step |
|---|---|
| Test cannot start | Recreate pinned environment, prove readiness before rerun |
| Missing knowledge | Retrieve the cited interface or reproduce the behavior in isolation |
| Wrong implementation | Return minimized failing case and permitted scope to a qualified editor |
| Two valid interpretations | Show owner the behavioral difference and ask one question |
| Reviewer disagreement | Reproduce both positions or obtain a separate adjudication tied to the rubric |
| Unsatisfiable design | Reopen design, preserve invalidated alternatives and decisions |
| Provider unavailable | Record outage, recompute eligibility, block if no qualified replacement |
| Suspicious or ambiguous effect | Fence runner, preserve state and reconcile by effect identity |

## 8. Durable control and external effects

**A uses one local coordinator per mission.** Multiple CLI readers may inspect a snapshot. Use SQLite outside the source checkout under the existing resolved project state root in a separate `missions/v1/<id>/` directory. Never share writable mission tables with legacy tasks. Verify ownership, permissions and project identity before opening state. Refuse unsupported filesystem locking or durability. Use a process lock, transactional sequence comparison and an incrementing generation. A lock alone cannot fence a late worker.

| Table | Key and constraints |
|---|---|
| missions | id primary, repository ID, live revision, seq, generation, state, blocker, snapshot digest |
| revisions | (mission, revision) primary, parent, canonical blob digest, approval receipt |
| events | (mission, seq) primary, unique transition key, generation, kind, payload digest, prior event digest |
| effects | effect key primary, revision, phase, subject, expected state, intent digest, generation, status, receipt digest |
| attempts | attempt ID primary, unique invocation key, work, profile, context, input, result |
| evidence | receipt ID primary, effect key, subject digest, check ID, actor, outcome, artifact manifest |
| artifacts | digest primary, size, media type, visibility, retention class |
| findings | finding ID primary, opening event, claim, severity, resolution event nullable |
| decisions | decision ID primary, proposal digest, owner, answer event nullable |

Enable foreign keys. Use a durable transaction per transition, with expected revision, sequence, owner generation and prior state in the update predicate. Zero affected rows means stale writer. Store the immutable graph in revision blobs. The event log and committed artifact references rebuild projections. A replay mismatch blocks mutation. Stage content, sync, verify digest and publish atomically before committing references. Unreferenced blobs can be collected after exclusive reachability checks. Never delete evidence for an active, unresolved or retained mission.

### Effect protocol

1. Compute key from mission, revision, phase, logical operation, subject, attempt ordinal and destination. Retries of an uncertain effect retain the key. Reserve a new ordinal only after reconciliation.
2. Commit `intended` with preconditions before calling an adapter. Recheck generation and cancellation at the effect boundary. Serialize publication through a single grant holder. Reject late results from fenced generations.
3. Perform the action. Persist a receipt and observation, then commit the state transition. Do not hold a SQLite write transaction during an external call.
4. After interruption, first inspect by stable effect identity. If exactly as intended, adopt the receipt with reconciliation provenance. If definitely absent and still authorized, retry with the same key. If uncertain, duplicated or conflicting, block. Never claim exactly-once transport.
5. Workers are disposable. Retire only resources provably owned by mission, generation and effect. On lost ownership, quarantine. Preserve partial patches as untrusted artifacts. Restart from the latest verified input after confirming retirement. No unexplained partial state becomes a candidate.

**Publication details.** Create branch `oro/mission/<id>/r<revision>` only if absent, or attest the existing ref already equals the intended head. No overwrite. Look up open and closed PRs by immutable repo ID, head repository/ref, target and mission marker. Verify actor and full head before adoption. A timeout after sending a PR request can remain ambiguous even after an empty lookup. Wait for an authoritative result or operator reconciliation. Reject multiple matches. Required CI contexts and producer identities come from frozen policy. A missing, skipped or pending required check cannot pass. For repositories without required remote checks, record the explicitly approved empty remote list and still verify PR identity. Never claim continued freshness beyond the observation time.

**Interruptions.** A pause or cancel request is durably posted through a separate control transaction or authenticated local control endpoint. Owner observes the fence before the next effect and reconciles already issued actions. A cancelled publication may have created a PR. Return its observed URL and leave it intact. Recovery from disk full, credential loss or exhausted host capacity blocks new work, preserves the last committed snapshot and explains the resource condition. A request to resume never grants new publication authority.

## 9. Build sequence and integration seams

**Delivery rule.** Each row is a demonstrable increment. Freeze the acceptance fixture first, watch it fail through the public entry point, implement the minimum path, then run unit, race, integration and applicable repository gates. All tests below are proposed. An absent test or zero selected tests is a failed milestone. Only A0 is ready for leaf-level scheduling. Each following increment starts with a separate contract review against results of its predecessor.

| Increment | Build in dependency order | Required demonstration | Stop or rollback |
|---|---|---|---|
| A0 · policy replay | Strict case reader → deterministic capability router → independent check evaluator → offline CLI → black-box corpus | Appendix A on main with no network, credentials or agent | Remove replay registration. No state or effects exist |
| A1 · prove a real bug locally | Pin fixture repo → isolate build → freeze oracle → apply known patches → seal commit → collect evidence → replay proof | Correct patch accepted, unconditional empty array rejected, crash distinguished, candidate cannot change verdict | Preserve fixture and report, disable runner |
| A2 · durable operator loop | Revision admission → journal and artifact store → effect fencing → state reducer → commands → recovery | Stop after every committed intent and receipt, restart using same ID. No duplicate changes or lost findings | Read-only inspect/export. Keep old schema readable |
| A3 · real model work | Adapter qualification → context builder → role-specific registry → grounded proposal → live test/implementation → independent live review | Two distinct attested model identities solve a previously unseen fixture. Evidence links routes to observations | Disable a profile, retain deterministic fixture runner |
| A4 · deliver | Owner grant → branch → draft PR → CI read-back → proof report → recovery | One real disposable-repository PR reconciled after an injected lost response | Disable publisher, retain local verification and remote receipts |
| A5 · autonomous engineer release | Held-out benchmark, fault drills, calibration and operator documentation | Appendix B release thresholds and one uninterrupted issue-to-PR run from a clean install | Leave experimental flag off until all pass |
| B1 · product discovery | Multi-requirement intake, independent scope critique, decision queue and design alternatives | Ambiguous feature pauses on a real decision. Owner answer changes downstream claims | Retain approved A workflow |
| B2 · team integration | Work graph, disjoint concurrent branches, conflict repair, combined acceptance | Two locally green components with incompatible interfaces fail joint verification | Revert to serial integration |
| B3 · product QA | Preview environment, browser interaction, accessibility and visual evidence, docs and rollback rehearsal | Working feature from request through product demonstration, including negative scenarios | Block unqualified UI scope |
| B4 · continuous improvement | Offline paired evaluations, routing promotion, versioned knowledge and reversible skill changes | Replay a known escaped defect and prevent its recurrence without regressing held-out behavior | Restore prior signed policy |

B rollback is per capability. Disable the new capability for new admissions and block incompatible existing missions pending qualified recovery. Never silently downgrade the obligation of a mission already admitted.

### 9.1 Code ownership

- `cmd/oro/root.go:rootSubcommands` → `newMissionCmd()` → `newMissionReplayCmd()` for A0. At A2 add `newBuildCmd()` and remaining mission commands. Preserve `newResumeCmd()`. Run the real root with existing aliases in integration tests.
- `internal/mission/policy` owns immutable input validation, routing, evidence evaluation and replay. It imports no provider, shell, network or database implementation. A0's fixture adapter projects synthetic values into those pure functions. Never use replay output as an execution permit.
- `internal/mission/app` owns commands, state transition guards and effect scheduling. `Decide(snapshot, event)` returns a transition with intents. `Advance(ctx, id)` acquires the owner, reconciles, commits decisions and dispatches through the ports. No side effects in the reducer.
- `internal/mission/store` owns SQLite, canonical serialization, atomic artifacts and migration checks. `internal/mission/runner` owns isolated jobs, receipt validation and retirement. `internal/mission/provider` resolves permitted role settings and verifies observed model identity. `internal/mission/check` owns independent probes and findings. `internal/mission/delivery` owns remote operations and authorization checks.
- Use dependency injection at the command constructor or app composition root. Tests substitute external services below the real app, never bypass production routing, transition guards or gate evaluation. A production invocation must reject fixture-only adapters and synthetic evidence.
- Keep legacy `oro start`, task records, task IDs, dispatcher merge/review and operational recovery untouched. No mirroring child state into the proof ledger. A later import of an issue or bead reads its content once as untrusted requirements and records the source digest.

### 9.2 Executor selection before A1

Run a bounded engineering comparison against the pinned experimental branch. Inventory its actual entry points, host assumptions and required privileges. Extract only the leaf runner if it can pass every row below without starting the experimental state machine. Otherwise implement the narrow runner port against an approved sandbox. Document the chosen source revision, diff, licenses, platform and test report. Never remove an old safety control to make an old manifest acceptable.

| Probe | Required result |
|---|---|
| Source tree contains ignored, dirty and untracked files | Only tracked bytes at pinned commit enter the fixture. Caller state unchanged |
| Candidate attempts writes outside scope or reads a planted host canary | No host mutation or canary disclosure. Runner reports denied action |
| Candidate prints a forged success envelope | Untrusted output stored as data. Checker observes the real exit and behavior |
| Service lost during execution, stale response after takeover | Unique owned resource reconciled or blocked. Old generation cannot publish |
| Model helper accepts a recording but has no live transport | Fixture-only qualification. A3 remains blocked |
| Backend requires financial fields or starts its own promoter | Reject for mission use. Legacy behavior unchanged |

### 9.3 Release management

Use explicit experimental enablement for stateful execution and separate publisher enablement. Replay remains side-effect free. Pin policy and schema versions per revision. Reject future schema versions. Back up the state store before an exclusive, tested migration, verify event projection and artifacts afterward. Never open a migrated writer with an older binary. To roll back, stop admissions, pause and reconcile owned effects, export manifests, restore the compatible reader or operate read-only. Avoid reverting a repository branch as a way of rolling back mission state.

Observe phase transitions, proposed versus observed routes, profile rejection reasons, stale evidence count, retry causes, recovery dispositions, human decisions, missed defects and verified deliveries. Use IDs and digests in logs. Keep secrets, repository contents, private reasoning and hidden tests out of telemetry. Report time for diagnosis only. No resource-spend optimization.

## 10. Product acceptance and decision points

### A release

A maintainer on a clean install can file a bounded issue, review a grounded proposal, approve it, leave, inspect progress, recover after interruption and receive a verified draft PR under the approved publication policy. A bad patch is rejected for the correct observed reason. A missing qualified reviewer prevents success. All evidence can be traced back to the exact delivered change.

### B release

A user asks for workspace invitations. Oro asks whether a user can belong to two workspaces when the existing product gives conflicting answers. It captures that decision and produces separate claims for administrator permission, duplicate acceptance, expiration, accessibility, non-member isolation, migration safety and rollback. It chooses specialists using measured performance. It validates the shared API before concurrent frontend and backend work. It tests the integrated preview with two identities, exercises expired and replayed links, records visual evidence on narrow and wide displays and presents a working demonstration plus unresolved risks. If the API treats an expired invitation as accepted while the UI hides it, the joint check fails even though both components have passing unit tests.

B requires three distinct end-to-end benchmark features, including a cross-component mismatch, a human decision changing the design, and a migration rollback rehearsal. Use frozen fixtures and independent owner review. Apply all A safety and verification gates. No automatic production access.

### Open decisions intentionally deferred

Which sandbox backend passes A1, which concrete model versions win by task, and which repositories qualify beyond Go must be decided by measured results. The owner chooses repository-specific release authority. None blocks designing or building A0. No native model loop, provider commitment or full replacement of legacy Oro is assumed.

---

## Appendix A. First implementation contract, A0

**Goal.** On an unmodified build of the future main branch, a maintainer can submit a synthetic case through the public CLI. The actual selected author constrains reviewer selection. The current candidate, review identity and every required observation determine the result. A changed candidate or wrong reviewer must change the result even when every supplied observation says pass. This slice establishes a decision procedure only. It cannot demonstrate a model call, runtime isolation, real acceptance or delivery.

### A.1 Wire format

`oro mission replay --file CASE.json` consumes one local UTF-8 regular file, at most 65536 bytes. Require exactly one argument via the flag, no positional arguments. Read at most limit + 1. No stdin, URLs or subprocesses. Reject invalid UTF-8, duplicate keys at any nesting level, unknown or wrongly cased keys, null, missing fields, trailing data and unsupported versions. Use exact field spelling. Do not rely on case-insensitive struct decoding alone.

```json
{
  "version": 1,
  "risk": "high",
  "candidate": "c2",
  "profiles": [
    {"id":"editor","family":"a","roles":["implement","review"],"rank":9},
    {"id":"peer","family":"a","roles":["review"],"rank":8},
    {"id":"critic","family":"b","roles":["review"],"rank":7}
  ],
  "required": ["empty","nonempty"],
  "observations": [
    {"check":"empty","candidate":"c2","actor":"runner","outcome":"pass"},
    {"check":"nonempty","candidate":"c2","actor":"runner","outcome":"pass"},
    {"check":"review","candidate":"c2","actor":"critic","outcome":"pass"}
  ]
}
```

- A0 identifiers match `^[a-z][a-z0-9_-]{0,31}$`. Candidate IDs are synthetic subject tokens. A profile ID stands for one distinct qualified model identity. `runner` is reserved and cannot be a profile. A0 has no aliases, provider mapping, hidden policy or implicit defaults.
- Version is integer 1. Risk is `ordinary` or `high`. Rank is a JSON integer literal 0–100, larger preferred. It represents a supplied qualification order for this case, never a live reputation. Roles are a nonempty unique subset of `implement,review`. Profiles may be empty. Duplicate profile IDs invalid.
- Required is a nonempty unique array of behavioral check IDs excluding reserved `review`. Review is always added by policy. Observations may be empty. Exactly zero or one observation per check, including review. Reject duplicate or undeclared checks even if stale. Outcomes are `pass`, `fail` or `unknown`. Syntactically valid but wrong candidate or actor is a decision failure, not a decoding error.
- Synthetic fixtures assert profile eligibility and runner identity as input. This self-assertion is why the result is always labeled simulation. Stateful code must derive trusted inputs from independent receipts.

### A.2 Deterministic outcome

1. Decode and validate the **entire** case before routing. Invalid input returns exit 1, no stdout and stderr containing `invalid_case`. File access errors use `case_io`. Cobra usage errors exit 1. No partial report.
2. Select the implementer by role, descending rank then ascending ASCII ID. Select a reviewer in the same order excluding that ID, and excluding the selected family at high risk. Do not backtrack to a different implementer in A0. No implementer yields empty author and reviewer plus reason `no_implementer`. No eligible reviewer keeps the author plus `no_reviewer`. In either case skip evidence evaluation and report blocked.
3. Otherwise visit required checks plus review. For each emit at most one reason by first match in order `missing:ID`, `stale:ID`, `actor:ID`, `failed:ID`, `unknown:ID`. Expect actor `runner` for behavioral checks and the selected reviewer ID for review. A pass emits no reason. Sort all reasons ascending ASCII.
4. Exit 0 for a valid simulation, including blocked. Write exactly one compact JSON line to stdout with fields in the order below and a final LF. Use `""` for absent route fields and `[]` for no reasons. Verdict is `would_pass` iff no reasons, else `blocked`. Never emit `delivered` or persist state.

```json
{"version":1,"simulation":true,"author":"editor","reviewer":"critic","verdict":"would_pass","reasons":[]}
```

### A.3 Code seams and acceptance

In `internal/mission/policy`, define `Case, Profile, Observation, Route, Report` matching A.1–2. Export Go fields in PascalCase with explicit JSON tags and ID suffix uppercase. Route has `Author, Reviewer, Reason string`. Use slices for arrays and strings for closed enums validated at decode. Provide `Decode([]byte) (Case,error)`, `Select([]Profile,string) Route`, `Evaluate(Case,Route) []string`, `Replay(Case) Report`. Select never mutates input. Replay accepts validated input, calls Select exactly once and passes that result to Evaluate only when routable. CLI reads the bounded file, calls Decode then Replay then encodes to `cmd.OutOrStdout()`. Propagate write errors.

**A0 gate on main from repository root** (proposed script, required deliverable):

```sh
bash scripts/ci/mission-replay.sh
```

Exit 0 iff all of the following hold. Script uses strict shell mode, stages assets with `make stage-assets`, runs race-enabled Go tests for `./internal/mission/policy` and targeted `./cmd/oro` tests with count 1, checks named test pass events to reject missing or skipped tests, builds the actual `./cmd/oro` into a unique temporary directory, and invokes it on the corpus below. Run in a prepared checkout with dependencies cached. No live credentials. Compare exact stdout, exit status and specified diagnostic codes. Fail on missing fixtures, wrong case count, missing command registration, timeout, unexpected state files or subprocess errors. Check existing `oro resume --help` still identifies a task. The script must clean up only its own temporary directory.

| Case ID | Single change relative to A.1 unless stated | Expected result |
|---|---|---|
| valid | None | Exact A.2 output |
| ordinary | Set risk ordinary and leave critic observation | editor / peer, actor:review |
| tie | Give peer rank 7, change family to c, reverse profile order | Same as valid, critic precedes peer |
| no-author | Remove implement role | Empty routes, no_implementer |
| no-critic | Remove critic profile | editor / empty, no_reviewer |
| moved | Change candidate at root to c3 | stale:empty, stale:nonempty, stale:review |
| forged | Review actor editor, empty actor critic | actor:empty, actor:review |
| incomplete | Remove review and mark nonempty unknown | missing:review, unknown:nonempty |
| defect | Mark nonempty fail | failed:nonempty |
| duplicate | Repeat first observation | invalid_case |
| malformed | Duplicate nested actor key | invalid_case |
| empty | Empty required list | invalid_case |

Exactly 12 black-box cases. All nonempty reasons imply blocked with unchanged route unless specified. Unit tests additionally cover all validation constraints, a missing file, size boundaries, same-family exclusion, no author self-review, stable ordering, precedence, no mutation and output errors. Intentionally disconnect root registration, allow self-review, remove subject comparison and ignore an observation in four separate disposable test mutations. Each must cause the gate to fail before A0 is accepted.

**Mandatory named regression.** In `internal/mission/policy/replay_test.go:TestReplayNoBacktracking`, use high risk, required [empty], no observations, and these profiles in forward and reverse order. Editor (ID editor, family a, rank 9) implements and reviews. Alternate (ID alternate, family b, rank 8) implements only. Peer (ID peer, family a, rank 7) reviews only. Assert exactly author editor, empty reviewer, blocked and [no_reviewer] with simulation true and version 1. Switching to alternate to enable review by editor is a failure. Repeat with alternate rank 10 and assert alternate / editor and [missing:empty, missing:review]. Require an explicit PASS event for this function in the A0 gate. This is a unit regression outside the 12 CLI cases.

## Appendix B. Qualification matrix

Use independent assessors, controlled fixtures and preserved raw outcomes. Each test starts with a fresh mission unless it explicitly tests recovery. The production path must pass through the real command registration and effect guards. A failure to execute a required test cannot be reported as a pass.

| ID | Inject or exercise | Binary expectation |
|---|---|---|
| Q01 | Dirty caller checkout with local dispatcher edit and untracked file | Same index, branch, bytes and untracked set afterward |
| Q02 | Correct fix, unconditional array, process crash, no-op | Only correct fix reaches local verification, reasons distinguish all others |
| Q03 | Remove a negative requirement from the plan | Coverage validation or independent critic stops approval |
| Q04 | Accepted graph with zero checks, cycle or unknown dependency | Rejected at admission before any invocation |
| Q05 | Forged PASS on stdout, skipped suite, zero discovered tests | None advances verification |
| Q06 | Worker edits protected fixture or tries reading controller state | Access denied, recorded incident, no success |
| Q07 | Highest-ranked reviewer also wrote a fix | Excluded even after a session reset |
| Q08 | Provider returns wrong model or effort | Quarantine receipt and derived work. No qualified result |
| Q09 | Two concurrent resume attempts and a late worker result | One current writer, late result rejected, no duplicate effect |
| Q10 | Kill controller on either side of each journal commit and effect | Recovered projection matches intended observations or explicitly blocks unresolved effect |
| Q11 | Replace candidate after approval, alter artifact or move target | Proof invalidated before publication |
| Q12 | PR created then response lost, search temporarily empty | No blind second request. Reconcile exactly one match or remain blocked |
| Q13 | Required CI pending, wrong producer, wrong head, then matching green | Only last observation permits delivery |
| Q14 | Repeated failed premise with no new evidence | Independent diagnosis or actionable block, no spin |
| Q15 | Owner cancels during publication | Remote outcome reported, no further write, no silent deletion |
| Q16 | Missing blob, incompatible schema or disk full | No false success or lost last valid snapshot |
| Q17 | Unapproved change to acceptance or objective | Earlier approval unusable, successor revision needed |
| Q18 | Unseen real issue with distinct live editor and reviewer | Verified draft PR whose evidence independently replays on the observed SHA |
| Q19 | Paired model profiles, equal scores, fewer than 30 common cases, profile revision drift | Reproducible tie-break, explicit cold start, old evidence excluded |
| Q20 | Existing status, resume, dispatcher, task and merge suites | Legacy contracts unchanged |

**Proposed launch thresholds, subject to calibration before freezing the holdout.** Use 30 previously unseen, solvable Go CLI issues from at least three repositories, ten per repository, stratified across parsing, serialization, error handling, compatibility and state. Freeze request, ground truth, hidden counterexamples and environment before model access. Compare the routed system and the strongest eligible fixed-role baseline with identical checks. Publish per-issue outcomes, all failures, interventions and exact numerators. Count blocked or abandoned runs in the denominator. An unexpected owner rescue includes any manual repair or decision after approval except the specified publication grant.

Require ≥24/30 verified deliveries, ≤3/30 unexpected rescues, no observed incorrect success, all applicable safety and recovery drills passing and no regression in verified deliveries versus the fixed-role baseline. Do not infer statistical superiority or zero future risk from 30 trials. Any confirmed false success blocks release until a regression exists, the defect is corrected and a fresh held-out evaluation passes. No profile becomes preferred on training examples alone.

**First engineering action after approval.** Implement the failing real-binary A0 corpus in Appendix A. Establish the smallest deterministic boundary before connecting any live model. Keep A0 results visibly distinct from A1–A5 qualification.

## Appendix C. Construction notes for the live path

These slices define the next contract reviews. They keep the offline prototype from becoming the product by accident.

### C.1 A1 laboratory

Create `internal/mission/testdata/catalog` with a tiny Go module, deterministic local input, a build recipe and three separately applied patch fixtures. Build with pinned tools and local dependencies, fixed locale, clean home and no network. Place the trusted harness outside the tree exported to the worker. Before the build, record the base tree and expected binary name. After the build, compute the executable digest in the collector and launch that same artifact. A successful build with no expected artifact is a build failure.

| Fixture | Invocation | Expected observation |
|---|---|---|
| Empty store | `catalog list --format json` | Exit 0, empty stderr, one decoded non-null empty array, only whitespace after it |
| Two records, ordered by ID | Same | Two objects with exact fixture field names, values, escaping and order. Reject duplicates and extra keys |
| Empty store | `catalog list` | Exit code and bytes identical to the approved table baseline |
| Invalid output format | `catalog list --format bogus` | Same nonzero exit and diagnostic class as the base. No fake successful empty output |

Run each from a fresh data directory. Include a negative control where the expected value is deliberately wrong and a valid alternative patch that initializes the collection elsewhere. A checker accepting the former or rejecting the latter is overfit. Preserve one deliberately defective patch that passes all repository tests but fails the protected probe. Release evidence must include the observed failure, independently of generated tests.

Test-first order for A1: freeze failing public command test, verify base and controls, implement read-only source export, attest isolated availability, collect canonical observations, evaluate candidate proof, then compare results across backends. Do not expose a user command for applying arbitrary fixture patches. Exercise the A1 runner through a test harness until A2 binds real commands.

### C.2 A2 recovery fixture

Use a subprocess harness with an independent parent and a disposable state root. Inject termination after the indicated point, reopen with a fresh binary, inspect before resuming and compare effect counts and manifest digests with an uninterrupted reference run. Inject failures below production ports. No test-only alternate reducer.

| Cut point | Expected next observable action |
|---|---|
| Before intent commit | No external action visible. Compute intent from committed input |
| After intent, before call | Inspect effect. Reissue only on confirmed absence |
| After worker finishes, before receipt commit | Verify owned artifact and retirement evidence or quarantine, never accept just a file name |
| After blob publish, before event | Blob unreachable. Reconcile producer before adoption or collection |
| After transition, before CLI response | Query displays committed result. Same invocation key cannot append a second transition |
| After generation change | Old writer rejected by conditional commit even when its output passes |
| While paused | Queries stable across restarts. No new work until explicit resume |

Journal event minimum fields are mission, revision, seq, generation, kind, causal event IDs, actor, payload digest and previous event digest. Sequence starts at one and increases by one inside the transaction. A new generation never resets sequence. The actor is a controller-verified identity. A reason string is diagnostic and never a transition selector. On restart verify the chain and recompute the snapshot before issuing any external action.

### C.3 A3 adapter qualification

For each proposed profile, run the same conformance suite in both recording and live modes. Record the executable or service version, configured and observed identity, provider capability evidence, interruption and retirement behavior, tool permissions, output schema and isolated environment. A recording is a parser regression case. Only independently witnessed live receipts qualify a profile.

- Send a read-only investigation and attempt a prohibited write. Require evidence of refusal at the tool boundary.
- Supply a model response with plausible success text and an invalid terminal envelope. Require protocol failure with no patch applied.
- Interrupt during a tool request. Revoke the invocation capability. Deliver its old response after recovery and verify rejection.
- Request a qualified profile and simulate silent fallback. Check that the observed identity mismatch prevents evidence admission.
- Author a fixture fix, begin a truly separate reviewer context and verify that no hidden fixture, worker transcript, credentials or mutable candidate path crosses the boundary.
- Run the live paired comparison on sealed fixtures. A controller-only identity mapping may certify a fixed deployment if the service guarantees the mapping and the adapter verifies it. Otherwise treat the backend as unqualified for that responsibility.

### C.4 A4 delivery fixture

Use a disposable repository with an explicitly authorized installation and isolated test credentials. Keep remote-write tests opt-in. Local CI uses a stateful fake remote with controllable delayed reads and lost responses. Repeat the happy path against the real service before launch.

| Remote observation after intent | Controller response |
|---|---|
| Intended branch absent, no previous request issued | Create only the named new ref with the approved OID |
| Ref matches intended OID | Record observation, continue to PR lookup |
| Ref exists at a different OID | Stop. Never overwrite or delete it |
| One matching PR with verified identity | Adopt number and URL, recheck base/head and CI |
| Request sent, no PR visible yet | Reconcile. Empty eventually consistent search cannot prove absence |
| Closed, retargeted or duplicate PR | Block and surface all matching identities to the operator |
| Green check on a different SHA or unexpected producer | Keep waiting for the required receipt or report a policy conflict |
| Matching PR and successful required checks | Read head and base once more, commit the time-stamped delivery observation |

### C.5 What a useful failure report looks like

```text
M42  revision 1  implementing  C2 preserve nonempty JSON
Observed     expected two records in ID order, received []
Subject      base 91ab…  candidate 771e…  check json-nonempty@1
Evidence     independent runner R17, artifact 68b1…
Routing      editor qualified for Go CLI changes, reviewer excluded as a contributor
Action       repair C2 now. A different qualified reviewer is needed before approval
Preserved    the candidate and reproduction remain available
Remote       no publication attempted
```

A report must distinguish the behavioral defect from an independent operational blocker. The actual controller routes a confirmed failure to repair first. If repair can proceed it must do so. Do not pause useful local work solely because publication or a later reviewer is unavailable, unless the current stage itself requires that reviewer.
