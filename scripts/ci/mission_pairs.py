"""Freeze and run a private, local paired rehearsal. Never publishes changes."""

import argparse
import hashlib
import json
import os
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path


def encode(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":")).encode()


def sha(data):
    return hashlib.sha256(data).hexdigest()


def inside(root, name):
    root = root.resolve()
    path = (root / name).resolve()
    if not path.is_relative_to(root) or path == root:
        raise ValueError("path outside corpus")
    return path


def save(path, value):
    with path.open("xb") as f:
        f.write(encode(value))


def read(path):
    return json.loads(path.read_bytes())


def summarize(work, rows):
    summary = {"total": len(rows), "sonnet": 0, "opus": 0, "incomplete": [], "observations": []}
    for row in rows:
        key = row["id"]
        path = inside(work, key + ".json")
        if not path.exists():
            summary["incomplete"].append(key)
            continue
        (pair,) = read(path)["cohort"]["pairs"]
        if pair["family"] != key:
            raise ValueError("wrong family")
        for author in ("sonnet", "opus"):
            if pair[author] not in ("pass", "fail"):
                raise ValueError("missing outcome")
            summary[author] += int(pair[author] == "pass")
        summary["observations"].append(pair)
    return summary


def prepare(root, work, binary, rows, lab):
    manifest = {
        "version": 1,
        "mode": "rehearsal",
        "environment": sha(encode([lab, sha(binary.read_bytes()), sha(Path(__file__).read_bytes())])),
        "fixed": sha(b"claude-opus-5-5/claude-sonnet-5-5"),
        "routed": sha(b"single/cold_start/claude-sonnet-5-5/claude-opus-5-5"),
        "issues": [],
    }
    jobs = []
    for row in rows:
        key = row["id"]
        repo = inside(root, row["repo"])
        checks = inside(root, row["checks"]).read_bytes()
        truth = inside(root, row["truth"]).read_bytes()
        case = {
            "family": key,
            "objective": row["objective"],
            "base": row["base"],
            "files": ["main.go"],
            "checks": json.loads(checks)["checks"],
        }
        manifest["issues"].append(
            {
                "id": key,
                "repo": row["repo"],
                "category": row["category"],
                "request": sha(encode([row["base"], row["objective"]])),
                "hidden": sha(checks),
                "truth": sha(truth),
            }
        )
        jobs.append((key, repo, lab | {"cases": [case]}))
    path = work / "manifest.json"
    if not path.exists():
        save(path, manifest)
    if path.read_bytes() != encode(manifest):
        raise ValueError("corpus or harness changed")
    frozen = json.loads(subprocess.check_output([binary, "mission", "qualify", "freeze", "--manifest", path]))
    for key, repo, data in jobs:
        spec = inside(work, key + ".input")
        if not spec.exists():
            save(spec, data)
        if spec.read_bytes() != encode(data):
            raise ValueError("changed case")
        planned = json.loads(subprocess.check_output([binary, "mission", "shadow", "--file", spec], cwd=repo))
        approval = inside(work, key + ".approval")
        if not approval.exists():
            save(approval, planned)
        if planned != read(approval):
            raise ValueError("changed approval")
    return frozen, jobs


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("corpus", type=Path)
    parser.add_argument("work", type=Path)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--approve")
    parser.add_argument("--workers", type=int, choices=range(1, 5), default=2)
    args = parser.parse_args()
    root = args.corpus.resolve()
    work = args.work.resolve()
    binary = args.binary.resolve()
    os.umask(0o077)
    work.mkdir(exist_ok=True)
    os.environ["ORO_HOME"] = str(work / "home")
    rows = read(root / "index.json")
    lab = {"context": os.environ["ORO_MISSION_TEST_CONTEXT"], "image": os.environ["ORO_MISSION_TEST_IMAGE"]}
    frozen, jobs = prepare(root, work, binary, rows, lab)
    print(json.dumps(frozen), flush=True)
    if not args.approve:
        return
    if frozen["digest"] != args.approve or os.environ.get("ORO_MISSION_LIVE") != "1":
        raise SystemExit("exact commitment and ORO_MISSION_LIVE=1 required")

    def run(job):
        key, repo, _ = job
        try:
            save(work / (key + ".intent"), frozen)
        except FileExistsError:
            return
        digest = read(work / (key + ".approval"))["digest"]
        result = subprocess.run(
            [binary, "mission", "shadow", "--file", work / (key + ".input"), "--digest", digest],
            cwd=repo,
            capture_output=True,
        )
        if result.returncode:
            save(work / (key + ".error"), {"exit": result.returncode, "reason": result.stderr.decode(errors="replace")})
        else:
            save(work / (key + ".json"), json.loads(result.stdout))
        print(key, result.returncode, flush=True)

    with ThreadPoolExecutor(args.workers) as pool:
        list(pool.map(run, jobs))
    report = summarize(work, rows)
    print(json.dumps(report))
    if report["incomplete"]:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
