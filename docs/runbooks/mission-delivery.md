# Publish an Oro draft

Use this experimental command only for reviewed generated commits in a private GitHub.com repository. It sends the sealed Git commit and a short verification summary. It never merges or updates a branch. The local mission remains separate from its delivery receipt.

From the original project directory, inspect `oro mission status ID` and the generated commit including author metadata. Require `reviewed_local`. Verify the repository ID and name, publishing user ID, target branch and current base commit independently. Inspect the repository's required checks and each expected GitHub App ID. Approve a grant file in an owner-private directory outside the project. Replace every example value below.

```json
{
  "version": 1,
  "mission": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "revision": 1,
  "digest": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "repo": "owner/app",
  "repo_id": 22,
  "actor_id": 11,
  "base": "main",
  "base_oid": "cccccccccccccccccccccccccccccccccccccccc",
  "candidate": "dddddddddddddddddddddddddddddddddddddddd",
  "checks": [{"name": "tests", "app_id": 33}]
}
```

The digest comes from the approved proposal. Use the full generated commit for candidate. The grant freezes the complete check policy. Oro cannot infer branch rules. Use an explicit empty array only when no remote checks are required. Only successful GitHub check runs on the exact candidate SHA qualify. Commit statuses and merge-commit checks do not qualify.

Use a dedicated, repository-scoped GitHub user token with contents and pull request write access and checks read access. Supply it through `ORO_PUBLISH_TOKEN` only for this invocation. Avoid exporting credentials to workers. Git uses HTTPS with redirects disabled.

```bash
oro mission publish ID --grant /absolute/path/to/grant.json
```

Oro creates `oro/mission/<id>/r<revision>` only when absent and opens one draft. It records intents and receipts in a separate SQLite journal under the private mission directory at `delivery/<id>/journal.db`. Preserve this directory. Rerun the same command and grant to reconcile delayed writes or pending checks. Never remove the journal to retry an uncertain operation. A missing ref or PR after a write intent needs operator investigation. A changed target needs a new proposal. A closed, edited or duplicate draft can block publication. A cancelled mission can still report a draft URL.

Only exit zero with phase `delivered` indicates a successful observation. The timestamp describes a historical snapshot. Later ref changes, failed checks or credential loss can invalidate freshness. The receipt binds the local proof by digest and includes the repository, PR URL, commits, checks and their producers.

## Recover a cancellation

Check `oro mission status ID` for the latest recorded `delivery` phase, branch and URL. This lookup needs no token and cannot establish remote freshness. Cancellation fences writes. If the state is `stopping`, repeat the publication command with the same grant and credential. It can read the remote and record a discovered draft. A reconciled cancellation exits nonzero. Confirm the new state with status. A delayed or absent result may leave the mission stopping. Never delete a receipt or start a second publication to resolve uncertainty.
