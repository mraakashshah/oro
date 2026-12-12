# Assess the autonomous engineer benchmark

Use `oro mission qualify` to freeze an issue list and calculate [Appendix B](../plans/2026-12-12-verified-software-factory-design.md#appendix-b-qualification-matrix) thresholds. An independent assessor must select unseen, solvable issues, run both configurations with identical checks and retain the raw evidence in controlled storage. The CLI checks commitments and counts outcomes. It cannot authenticate the assessor, establish that a case was unseen, verify the contents of external artifacts or authorize a release.

## Before model access

Use strict JSON files of at most 65,536 bytes each. Use lowercase hexadecimal SHA-256 digests of immutable artifacts. Keep hidden material out of model contexts. Include every field, and replace every placeholder. This fragment shows one issue.

```json
{
  "version": 1,
  "mode": "rehearsal",
  "environment": "<environment and harness digest>",
  "fixed": "<strongest eligible fixed configuration digest>",
  "routed": "<routed configuration digest>",
  "issues": [
    {
      "id": "issue-01",
      "repo": "owner/repository",
      "category": "serialization",
      "request": "<issue request and base revision digest>",
      "truth": "<ground truth digest>",
      "hidden": "<hidden counterexamples digest>"
    }
  ]
}
```

Select ten distinct issues per repository across three repositories. Cover all five categories, `parsing`, `serialization`, `errors`, `compatibility` and `state`. Use lowercase owner/repository identifiers. Use `holdout` only for actual held-out evaluations. All synthetic runs use `rehearsal`, which always fails the release gate.

```bash
oro mission qualify freeze --manifest manifest.json > commitment.json
```

Archive the exact bytes and commitment independently before sharing any inputs. Any change, including whitespace, invalidates the digest.

## Record every result

Use one pair per issue and one drill per ID from Q01 through Q20. Each receipt is the digest of a distinct retained assessment artifact binding the manifest, issue or drill ID, arm, inputs, raw observations and independent verdict. Verify those bindings before grading. This fragment shows the required fields.

```json
{
  "manifest": "<previously archived digest>",
  "assessor": "independent-assessor",
  "pairs": [
    {
      "id": "issue-01",
      "routed": {"state": "blocked", "rescue": "", "receipt": "<digest>"},
      "fixed": {"state": "delivered", "rescue": "", "receipt": "<digest>"}
    }
  ],
  "drills": [
    {"id": "Q01", "state": "pass", "receipt": "<digest>"}
  ]
}
```

Use `delivered` only after verifying the draft and replaying evidence. Other outcomes are `blocked`, `abandoned`, `failed` and `incorrect_success`. Describe any manual repair or unexpected decision after approval in `rescue`. Leave it empty when no such intervention occurred. Exclude the agreed publication grant. Each drill requires `pass`, `fail` or `blocked`. Preserve failed and interrupted cases.

```bash
oro mission qualify assess --manifest manifest.json --results results.json \
  --digest "$(jq -er .digest commitment.json)" > report.json
```

A valid assessment prints both arms for every issue, all drills and the totals. A failed gate exits nonzero even when it prints a report. Invalid inputs also exit nonzero. Require 24 or more routed deliveries out of 30, at least as many as the baseline, at most three rescued routed issues, no incorrect success in either arm and all 20 drills passing. After any incorrect success, retain the regression, correct the defect and freeze a fresh holdout before reassessment. Keep prior results for audit.
