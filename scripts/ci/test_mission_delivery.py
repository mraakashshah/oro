"""Run with python3 -m unittest discover -s scripts/ci -p test_mission_delivery.py."""

import json
import tempfile
import unittest
from pathlib import Path

import mission_delivery as md


class Fake:
    def __init__(self, grant):
        self.g = grant
        self.refs = {"main": grant.base}
        self.prs = []
        self.statuses = []
        self.writes = []

    def observe(self):
        return self.refs.get(self.g.branch)

    def push(self):
        self.writes.append("push")
        self.refs[self.g.branch] = self.g.head

    def pulls(self):
        return self.prs

    def create(self):
        self.writes.append("create")
        self.prs.append(
            {
                "head": {"ref": self.g.branch, "repo": {"id": 1}, "sha": self.g.head},
                "base": {"ref": "main", "repo": {"id": 1}, "sha": self.g.base},
                "draft": True,
                "user": {"id": 2},
                "number": 3,
                "state": "open",
                "body": self.g.marker,
                "html_url": "https://github.com/lab/oro-catalog-test/pull/3",
            }
        )

    def checks(self):
        return self.statuses


class DeliveryTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.state = Path(tmp.name) / "receipt"
        self.g = md.Grant("lab/oro-catalog-test", 1, "a" * 40, "b" * 40, "c" * 32, "d" * 64, 2)
        self.remote = Fake(self.g)
        self.green = {"id": 42, "sha": self.g.head, "creator": {"id": 2}, "state": "success", "context": "oro/catalog"}

    def deliver(self, lose=False):
        return md.publish(self.g, self.remote, self.state, lose)

    def test_lost_response_and_delayed_visibility(self):
        with self.assertRaisesRegex(md.BlockedError, "lost"):
            self.deliver(True)
        self.assertEqual(json.loads(self.state.read_text())["phase"], "creating")
        pr = self.remote.prs.pop()
        with self.assertRaisesRegex(md.BlockedError, "pending"):
            self.deliver()
        self.remote.prs.append(pr)
        with self.assertRaisesRegex(md.BlockedError, "CI"):
            self.deliver()
        self.remote.statuses = [self.green]
        for _ in range(2):
            receipt = self.deliver()
            self.assertEqual(receipt["phase"], "delivered")
            self.assertEqual(receipt["number"], 3)
        self.assertEqual(self.remote.writes, ["push", "create"])

    def test_uncertain_push(self):
        self.remote.push = lambda: self.remote.writes.append("push")
        for _ in range(2):
            with self.assertRaises(md.BlockedError):
                self.deliver()
        self.assertEqual(self.remote.writes, ["push"])

    def test_other_branch(self):
        self.remote.refs[self.g.branch] = "e" * 40
        with self.assertRaises(md.BlockedError):
            self.deliver()
        self.assertFalse(self.remote.writes)

    def test_bad_pr(self):
        self.remote.push()
        self.remote.create()
        self.remote.statuses = [self.green]
        pr = self.remote.prs[0]
        for change in (
            {"state": "closed"},
            {"draft": False},
            {"user": {"id": 4}},
            {"body": ""},
            {"base": dict(pr["base"], ref="trunk")},
            {"head": dict(pr["head"], repo={"id": 9})},
        ):
            self.remote.prs = [pr | change]
            with self.assertRaises(md.BlockedError):
                self.deliver()
        self.remote.prs = [pr, pr]
        with self.assertRaises(md.BlockedError):
            self.deliver()

    def test_ci_and_moved_head(self):
        for change in ({"sha": "e" * 40}, {"creator": {"id": 9}}, {"state": "failure"}):
            self.remote.statuses = [self.green | change, self.green]
            with self.assertRaisesRegex(md.BlockedError, "CI"):
                self.deliver()

        def move():
            self.remote.refs[self.g.branch] = "e" * 40
            return [self.green]

        self.remote.checks = move
        with self.assertRaises(md.BlockedError):
            self.deliver()

    def test_mismatched_grant(self):
        with self.assertRaises(md.BlockedError):
            self.deliver()
        self.g = md.Grant(self.g.repo, 1, self.g.base, self.g.head, self.g.mission, "e" * 64, 2)
        with self.assertRaisesRegex(md.BlockedError, "grant"):
            self.deliver()

    def test_unreviewed(self):
        with self.assertRaises(md.BlockedError):
            md.candidate(self.g, {"state": "awaiting_review"})
