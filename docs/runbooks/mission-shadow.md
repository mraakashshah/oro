# Compare two Go editing assignments

Use `oro mission shadow` for ordinary, owner-authorized Go CLI evaluation cases. Each case runs twice with fresh contexts. Sonnet writes and Opus reviews one attempt. They switch roles for the other. Oro randomizes the order. Only the selected Go files and objective go to the models. Keep secrets out of both.

Use a trusted checkout, a pinned local Docker image, and an external private Oro home as in [local missions](verified-missions.md). From the checkout root, prepare a private JSON manifest outside Git. Replace the context, image and commit below with the exact sandbox and Git IDs.

```json
{
  "context":"lab",
  "image":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "cases":[{
    "family":"empty-list",
    "objective":"Print an empty JSON array for an empty catalog.",
    "base":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
    "files":["main.go"],
    "checks":[{
      "id":"empty","args":["list","--format","json"],"stdin":"[]",
      "base":{"exit":0,"stdout":"null\n","stderr":""},
      "want":{"exit":0,"stdout":"[]\n","stderr":""}
    }]
  }]
}
```

Provide one case per independent issue family. Never count repeated attempts as separate families. Use lowercase letters, digits, underscores and hyphens in family IDs. Keep all cases in the same domain, either single-file or multi-file. The CLI accepts up to 65,536 manifest bytes. Include preservation checks and counterexamples in real evaluations.

```bash
oro mission shadow --file "$manifest"
```

Review the manifest, source scope, registry, families and digest before authorizing any calls. Only the following command runs the experiment. Keep its output private.

```bash
oro mission shadow --file "$manifest" --digest "${approved:?review the digest}" > "$report" &&
  jq -e '.cohort' "$report" > "$cohort"
```

The v2 registry asks reviewers to classify rejections. Inspect `runs[].review_finding` for `correctness`, `regression`, `scope`, `safety` or `unclear`. A bare rejection records `unspecified`. Other unexpected responses block scoring. A category records the reviewer's judgment and still needs investigation. Previously approved v1 missions retain the binary prompt. Collect a fresh cohort for v2. Do not relabel earlier results.

A pass requires both the behavior checks and independent review. A refutation counts as a failure. Incomplete observations, provider outages and baseline drift block the whole export. Each approved digest runs at most once per checkout and Oro home. Preserve private journals under the project's mission root in `shadow/<first 32 digest characters>/`. After interruption, inspect retained work before preparing a new experiment. These missions cannot be published through the normal publisher.

Review issue independence, environment, model versions and any critical escapes before using `oro build --cohort "$cohort"`. The cohort file is trusted owner input. No automatic promotion occurs. Fewer than 30 paired families retain cold-start preferences. To roll back a preference, propose a new mission without that cohort. These measurements do not certify release or establish a causal model advantage.
