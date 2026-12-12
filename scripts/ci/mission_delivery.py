"""Opt-in GitHub delivery probe for the private, disposable catalog fixture only."""

import argparse
import fcntl
import json
import os
import re
import subprocess
import sys
import tempfile
from dataclasses import asdict, dataclass
from datetime import UTC, datetime
from pathlib import Path


class BlockedError(Exception):
    pass


def require(condition, message):
    if not condition:
        raise BlockedError(message)


@dataclass(frozen=True)
class Grant:
    repo: str
    repo_id: int
    base: str
    head: str
    mission: str
    digest: str
    actor: int

    @property
    def branch(self):
        return f"oro/{self.mission}"

    @property
    def marker(self):
        return f"<!-- oro {self.mission} {self.digest} {self.head} -->"

    def identify(self, pulls):
        numbers = [pr["number"] for pr in pulls]
        require(len(numbers) == 1, f"expected one PR, observed {numbers}")
        pr = pulls[0]
        for side, ref, sha in (("base", "main", self.base), ("head", self.branch, self.head)):
            branch = pr[side]
            require(
                branch["ref"] == ref and branch["sha"] == sha and (branch["repo"] or {}).get("id") == self.repo_id,
                f"{side} mismatch on PR {numbers}",
            )
        require(
            pr["draft"] is True
            and pr["state"] == "open"
            and pr["user"]["id"] == self.actor
            and self.marker in (pr["body"] or "")
            and pr["html_url"] == f"https://github.com/{self.repo}/pull/{pr['number']}",
            f"unexpected PR {numbers}",
        )
        return pr


def save(path, record):
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as out:
        out.write(json.dumps(record, sort_keys=True).encode())
        out.flush()
        os.fsync(out.fileno())
    os.replace(out.name, path)
    fd = os.open(path.parent, os.O_RDONLY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def publish(g, remote, path, lose=False):
    with path.with_name(path.name + ".lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        record = json.loads(path.read_text()) if path.exists() else {"grant": asdict(g), "phase": "new"}
        require(record["grant"] == asdict(g), "different grant")

        def checkpoint(phase, **fields):
            record.update(phase=phase, **fields)
            save(path, record)

        observed = remote.observe()
        if observed is None:
            require(record["phase"] == "new", "branch pending or deleted")
            checkpoint("pushing")
            remote.push()
            observed = remote.observe()
        require(observed == g.head, "branch mismatch or pending")
        pulls = remote.pulls()
        if not pulls:
            require(record["phase"] in ("new", "pushing"), "PR pending or deleted")
            require(remote.observe() == g.head, "head changed")
            checkpoint("creating")
            remote.create()
            if lose:
                raise BlockedError("lost creation response (injected)")
            pulls = remote.pulls()
        pr = g.identify(pulls)
        require(record.get("number", pr["number"]) == pr["number"], "PR identity changed")
        if record["phase"] != "delivered":
            checkpoint("awaiting_ci", number=pr["number"], url=pr["html_url"])
        check = next((s for s in remote.checks() if s["context"] == "oro/catalog"), None)
        require(
            check and check["sha"] == g.head and check["creator"]["id"] == g.actor and check["state"] == "success",
            "CI pending or invalid",
        )
        require(
            g.identify(remote.pulls())["number"] == record["number"] and remote.observe() == g.head,
            "remote changed during verification",
        )
        checkpoint("delivered", status=check, observed_at=datetime.now(UTC).isoformat())
        return record


def run(*args, data=None):
    return subprocess.check_output(args, input=data, text=True, timeout=60).strip()


def api(path, body=None):
    args = ["gh", "api", "--hostname", "github.com", path]
    if body is None:
        return json.loads(run(*args))
    return json.loads(run(*args, "--method", "POST", "--input", "-", data=json.dumps(body)))


class GitHub:
    def __init__(self, grant, directory):
        self.g = grant
        self.directory = directory
        self.root = f"repos/{grant.repo}"

    def observe(self):
        repo = api(self.root)
        require(
            repo["private"] is True
            and repo["id"] == self.g.repo_id
            and repo["full_name"] == self.g.repo
            and repo["owner"]["id"] == self.g.actor,
            "repository mismatch",
        )
        require(api(self.root + "/git/ref/heads/main")["object"]["sha"] == self.g.base, "base moved")
        refs = api(self.root + "/git/matching-refs/heads/" + self.g.branch)
        return next((r["object"]["sha"] for r in refs if r["ref"] == "refs/heads/" + self.g.branch), None)

    def push(self):
        ref = "refs/heads/" + self.g.branch
        run(
            "git",
            "-C",
            self.directory,
            "-c",
            "core.hooksPath=/dev/null",
            "push",
            "--no-follow-tags",
            f"--force-with-lease={ref}:",
            f"git@github.com:{self.g.repo}.git",
            f"{self.g.head}:{ref}",
        )

    def pulls(self):
        owner = self.g.repo.split("/")[0]
        pulls = api(f"{self.root}/pulls?state=all&head={owner}:{self.g.branch}&per_page=100")
        require(len(pulls) < 100, "too many matching PRs")
        return pulls

    def create(self):
        api(
            self.root + "/pulls",
            {
                "title": "fix(catalog): emit an empty JSON array for an empty list",
                "draft": True,
                "head": self.g.branch,
                "base": "main",
                "body": "## Why\nThe empty catalog returns null. Consumers expect an array.\n\n"
                "## What changed\nInitialize the result slice before appending items.\n\n"
                "## Scope\nDisposable Oro delivery test. Leave this draft unmerged.\n\n"
                "## Verification\nIsolated catalog checks and independent review passed.\n\n" + self.g.marker,
            },
        )

    def checks(self):
        statuses = api(f"{self.root}/commits/{self.g.head}/statuses?per_page=100")
        for status in statuses:
            status.setdefault("sha", status["url"].split("/")[-1])
        return statuses


def candidate(g, status):
    require(
        status["state"] == "reviewed_local"
        and status["id"] == g.mission
        and status["revision"] == 1
        and status["digest"] == g.digest
        and status["plan"]["base"] == g.base
        and not status["failures"],
        "mission mismatch",
    )
    generated = status["generated"]
    evidence = status["candidate_evidence"]
    baseline = status["baseline"]
    require(
        generated["author"] == "claude-sonnet-5-5"
        and generated["reviewer"] == "claude-opus-5-5"
        and generated["author_session"]
        and generated["review_session"]
        and generated["author_session"] != generated["review_session"],
        "missing independent review",
    )
    require(
        generated["commit"] == evidence["commit"] == g.head
        and baseline["commit"] == g.base
        and not evidence["failures"]
        and not baseline["failures"]
        and set(evidence["results"]) == {"bogus", "empty", "nonempty", "table"},
        "proof mismatch",
    )
    directory = generated["directory"]

    def git(*args):
        return run("git", "--no-replace-objects", "-C", directory, *args)

    require(
        git("rev-parse", "HEAD") == g.head
        and git("rev-parse", "HEAD^{tree}") == evidence["tree"]
        and git("rev-parse", g.base + "^{tree}") == baseline["tree"] == "b3e49f52b9898a179e3a206f0d71576a767d553f"
        and git("diff", "--name-only", g.base, g.head) == "main.go",
        "unexpected fixture",
    )
    for oid, expected in ((g.base, []), (g.head, ["parent " + g.base])):
        header = git("cat-file", "commit", oid).split("\n\n", 1)[0]
        require([line for line in header.splitlines() if line.startswith("parent ")] == expected, "unexpected parents")
    return directory


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("repo", "base", "head", "mission", "digest"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--repo-id", required=True, type=int)
    parser.add_argument("--state", required=True, type=Path)
    parser.add_argument("--publish", required=True, action="store_true")
    parser.add_argument("--lose-response", action="store_true")
    args = parser.parse_args()
    require(
        args.state.is_absolute()
        and re.fullmatch(r"[A-Za-z0-9-]+/oro-catalog-[A-Za-z0-9-]+", args.repo)
        and args.repo_id > 0,
        "expected absolute state path and private disposable catalog repository",
    )
    for value, size in ((args.base, 40), (args.head, 40), (args.mission, 32), (args.digest, 64)):
        require(len(value) == size and re.fullmatch("[0-9a-f]+", value), "expected exact lowercase hex identifiers")
    status = json.loads(run("oro", "mission", "status", args.mission))
    g = Grant(args.repo, args.repo_id, args.base, args.head, args.mission, args.digest, api("user")["id"])
    remote = GitHub(g, candidate(g, status))
    print(json.dumps(publish(g, remote, args.state, args.lose_response)))


if __name__ == "__main__":
    try:
        main()
    except (BlockedError, OSError, subprocess.SubprocessError, ValueError, KeyError, TypeError) as error:
        print(f"Delivery blocked: {error}", file=sys.stderr)
        sys.exit(2)
