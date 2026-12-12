# Oro paired CLI rehearsal, 12 December 2026

All 30 issues completed both assignments. Of 60 generated changes, all 60 matched the hidden CLI probes and 59 passed independent review. The experiment made no remote deliveries. **A5 remains unqualified.**

| Author | Reviewer | Stockroom | Postdesk | Trailmap | Local acceptance |
|---|---|---:|---:|---:|---:|
| Claude Sonnet 5.5 | Claude Opus 5.5 | 10/10 | 10/10 | 10/10 | 30/30 |
| Claude Opus 5.5 | Claude Sonnet 5.5 | 9/10 | 10/10 | 10/10 | 29/30 |

The Sonnet reviewer rejected the Opus change to `stockroom-distinct`. The reviewer protocol records only a binary verdict. The cause remains unknown. The first-attempt result stands. One disagreement cannot establish which assignment is better. Reversing both roles also changes who judged the work.

## Procedure

A separate author prepared three small synthetic repositories with ten issues each, two per category per repository. The author checked the behavior of original and reference binaries against 91 probes before the experiment. The input set was frozen before access by either live model. Each model saw a public objective and a pinned file. Private expected values and reference fixes stayed outside the prompts.

The binary built at `19597bac` ran the two assignments in random order for each issue in separate journals. Single-file routing used its cold-start Sonnet preference. The comparison used Opus as a fixed author. Neither assignment was empirically established as the strongest eligible baseline. The runner used an offline Go Alpine image with a prebuilt standard library cache copied to each disposable container. Repair was disabled. No issue was dropped, retried or manually fixed.

The audit recomputed the journal hash chains, checked the baseline, request and check-file commitments, matched observed stream hashes and exit codes to the expected results, and checked that the 120 reported provider session IDs were distinct. These observations are local. The [manifest](manifest.json) preserves exact commitment bytes. The [results](results.json) give the candidate and final journal digest for each assignment. Private raw material stays with the operator. The report cannot establish correctness beyond these checks or support a release claim.

## Run a fresh rehearsal

Use three new trusted repositories. Keep them and the oracle files under a private corpus directory. Create `index.json` as an array of 30 objects, each with a distinct lower-case `id`, relative `repo` in owner/name form, `category`, full `base` commit, public `objective`, private `checks` path and reference `truth` path. Both paths are relative to the corpus. Verify the original and reference behaviors first. The harness selects `main.go` only. Set the [lab variables](../../runbooks/verified-missions.md) and use an absolute private work directory outside all repositories.

```bash
python3 scripts/ci/mission_pairs.py "$corpus" "$work" --binary ./oro
```

Review the manifest, each request and the approved source before using the returned digest. Run the approved experiment with the same binary and inputs.

```bash
ORO_MISSION_LIVE=1 python3 scripts/ci/mission_pairs.py "$corpus" "$work" \
  --binary ./oro --approve "$digest" --workers 2
```

An intent file forbids repeating an uncertain call in the same directory. Investigate any incomplete observation. Never remove it from the denominator. Keep the experiment separate from a release holdout. See [release assessment](../../runbooks/mission-qualification.md).

## Verification boundaries

The following is a map to the available evidence for [Appendix B](../../plans/2026-12-12-verified-software-factory-design.md). It is not a signed qualification record.

| Drill | Exercise and remaining limits |
|---|---|
| Q01 | `mission-catalog.sh` snapshots staged, unstaged and untracked changes. The primary Oro checkout was separately checked by digest. |
| Q02 | The same binary exercise accepts a correct supplied patch for review. It distinguishes a no-op, an unconditional array and a crashing program by observed output or exit. |
| Q03 | The discovery request preserves owner exclusions. The critic may still miss a negative requirement. Semantic coverage is unqualified. |
| Q04 | Team planning rejects empty checks, conflicting file owners, cycles and unknown prerequisites. |
| Q05 | Runner tests cover a forged success message, no discovered tests and a failing nested package. |
| Q06 | The Docker test checks host canary isolation, no socket and a read-only root. General incident attribution remains open. |
| Q07 | Policy tests exclude self-review. Team planning blocks a reviewer who would also contribute to the integrated change. |
| Q08 | Adapter tests reject wrong model and session envelopes. Reasoning effort and cross-family independence remain unqualified. |
| Q09 | Contending resumes and a late worker are exercised with real journal transactions. |
| Q10 | [Nine process interruption drills](../../runbooks/mission-interrupt.md) cover selected cuts with simulated transports. Coverage of every production boundary remains open. |
| Q11 | Evidence replay fences publication before checking the artifact again. The fake remote rejects moved refs. |
| Q12 | The original catalog-only harness recovered a lost response in a real private repository. The native controller uses simulated remote failures for regression tests. |
| Q13 | The native fake remote tests the check producer, SHA and conclusion. Hosted CI qualification remains open. |
| Q14 | One authorized repair must produce a new tree. Another behavior failure stops execution. Automated independent diagnosis remains open. |
| Q15 | The cancellation tests exercise delayed observations and read-only reconciliation. Live cancellation remains unqualified. |
| Q16 | Journal tests exercise corruption and schema rejection. Exhaustive disk and blob failure drills remain open. |
| Q17 | Successor revisions require new inputs, fresh baseline evidence and a new approval. |
| Q18 | A live two-file change passed local review and replay. There is no verified native issue-to-PR delivery in this rehearsal. |
| Q19 | Paired policy tests cover equal scores, duplicate families, stale versions, critical escapes and cold start. The real paired rehearsal was supplied to a new unapproved proposal to verify selection. |
| Q20 | Retain the CLI and legacy test results separately. The rehearsal does not establish legacy compatibility. |
