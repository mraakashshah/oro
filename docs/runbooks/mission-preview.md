# Check a workspace invitation preview

Use this standalone QA harness with a trusted copy of the invitation fixture. It runs an HTML client and an in-memory JavaScript service in separate offline Chrome contexts. Playwright intercepts the client's API request and supplies the simulated identity. No application server, account or production credentials are needed.

From the Oro root, install Chrome and make `uv` available. The first run fetches the pinned Playwright package. The regression script also needs Bash and jq.

```bash
bash scripts/ci/mission-preview-test.sh
```

This checks two membership decisions, refuses approval of changed inputs and introduces a service defect that accepts an expired invitation while the client still displays the expiry warning. A successful test run includes an expected digest error for the stale approval.

## Retain evidence for one decision

Review `index.html` and `service.js` before approving their combined digest. Use only trusted files. The digest detects changes between review and execution. It does not authenticate an author or isolate arbitrary code from the host.

```bash
fixture=internal/mission/testdata/preview
uv run --no-project scripts/ci/mission-preview.py "$fixture" --digest
```

Set `approved` to the reviewed digest. Choose `single` to reject a second workspace membership or `multiple` to allow it. Use a fresh output directory.

```bash
out="$(mktemp -d)/evidence"
uv run --no-project scripts/ci/mission-preview.py "$fixture" \
  --approve "${approved:?supply reviewed digest}" --membership single --out "$out"
jq '.checks[] | select(.passed == false)' "$out/report.json"
```

Require a successful exit and a true `passed` verdict. The report records the decision, fixture and harness digests, browser version, observed service responses, expected and observed status messages, and screenshot and accessibility snapshot hashes. Inspect the PNG and ARIA files for each action at widths of 375 and 1280 pixels. A browser interruption can leave a partial report with a false verdict.

The checks cover keyboard activation, accessible labels, visible status messages, horizontal overflow, invitation creation rights, expiration, replay and membership isolation. They do not establish full accessibility compliance, production authentication, persistence, migration safety or readiness to publish a mission.

The fixture also rehearses reversing a membership schema change. It imports per-workspace lists into a per-actor map, exercises invitations and exports the old format including consumed tokens. A fresh page reloads that export. The harness checks membership visibility, rejection of a reused invitation and exact preservation of the expected workspace lists and token ledger. Inspect the `rollback` array and `*-legacy.json` artifacts. This rehearsal covers the fixture's JSON representation only.
