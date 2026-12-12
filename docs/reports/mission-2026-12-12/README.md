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
