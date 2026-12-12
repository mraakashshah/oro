# Authorize one behavior repair

Add `--repair` to a generated [local mission](verified-missions.md) at proposal time. Use either `--generate-main` or `--generate-files`. Review the exact source scope and confirm `plan.repair` is true before approving the digest. The flag cannot be used with a supplied commit. Shadow evaluation always measures the first submission.

After a full set of behavioral probes refutes a generated change, Oro keeps the failed commit and evidence. A fresh session of the same author receives the approved objective, original source, failed versions of the approved files and a diagnostic category. The category identifies a mismatch in exit status, standard output or standard error and whether previously working behavior regressed. The prompt excludes hidden inputs, check names, observed streams and expected values.

The replacement must change the failed tree. Oro seals it against the original base in a separate directory, reruns all candidate checks and requires an independent review. A repeated tree, reused session or uncertain model response stops the run. A second refutation requires independent diagnosis and changed inputs. Build errors, incomplete observations and negative reviews do not trigger a second author call.

Inspect the result in the original project directory.

```bash
oro mission status "$id" | jq '{state, blocker, failed_attempt, generated, candidate_evidence}'
```

`failed_attempt` records the first commit, failed observations, diagnostic and signature. Keep this record private. The current commit and observations are in `generated` and `candidate_evidence`. Only the current commit can reach `reviewed_local`. Publication requires a separate grant.
