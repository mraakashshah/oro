"""Crash a disposable Oro controller at deterministic transport boundaries."""

import json
import os
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

ORO = Path(sys.argv.pop(1)).resolve() if __name__ == "__main__" else None


class Interrupt(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.repo = self.root / "project"
        self.repo.mkdir()
        self.env = dict(
            PATH=str(self.root),
            HOME=str(self.root),
            ORO_HOME=str(self.root / "state"),
            GIT_CONFIG_GLOBAL="/dev/null",
            GIT_CONFIG_NOSYSTEM="1",
        )
        (self.root / "git").symlink_to(shutil.which("git"))
        for name in ("docker", "claude"):
            stub = self.root / name
            stub.write_text(f"#!{sys.executable}\n" + Path(__file__).with_name("mission-interrupt-fake.py").read_text())
            stub.chmod(0o700)
        self.log = self.root / "effects"
        self.log.touch()
        self.git("init", "-q", "--template=")
        (self.repo / "go.mod").write_text("module lab\ngo 1.26\n")
        (self.repo / "main.go").write_text('package main\nfunc main(){println("before")}\n')
        self.git("add", ".")
        self.git("commit", "-qm", "base")
        self.base = self.git("rev-parse", "HEAD")
        (self.repo / "main.go").write_text('package main\nfunc main(){println("after")}\n')
        self.git("commit", "-qam", "fix")
        self.head = self.git("rev-parse", "HEAD")
        self.checks = self.root / "checks"
        self.checks.write_text(
            json.dumps(
                {
                    "version": 1,
                    "checks": [
                        {
                            "id": "result",
                            "args": [],
                            "stdin": "",
                            "base": {"exit": 0, "stdout": "before", "stderr": ""},
                            "want": {"exit": 0, "stdout": "after", "stderr": ""},
                        }
                    ],
                }
            )
        )

    def git(self, *args):
        return subprocess.check_output(
            ["git", "-c", "user.name=Lab", "-c", "user.email=lab@example.org", *args],
            cwd=self.repo,
            env=self.env,
            text=True,
        ).strip()

    def cli(self, *args, fail=False):
        p = subprocess.run([ORO, *args], env=self.env, cwd=self.repo, capture_output=True, timeout=15)
        self.assertEqual(p.returncode != 0, fail, (args, p.stdout, p.stderr))
        return p.stderr if fail else json.loads(p.stdout)

    def approve(self, generate=False):
        mode = ["--generate-main"] if generate else ["--candidate", self.head]
        proposal = self.cli(
            "build",
            "print after",
            "--context",
            "test",
            "--image",
            "sha256:" + "1" * 64,
            "--checks",
            self.checks,
            "--base",
            self.base,
            *mode,
        )
        self.assertEqual(proposal["state"], "awaiting_decision", proposal)
        self.mid = proposal["id"]
        args = ["mission", "approve", self.mid, "--revision", "1", "--digest", proposal["digest"]]
        approved = self.cli(*args)
        self.assertEqual(approved["state"], "approved")
        self.cli(*args, fail=True)
        self.assertEqual(self.action("status"), approved)
        self.log.write_text("")

    def action(self, action, **kwargs):
        return self.cli("mission", action, self.mid, **kwargs)

    @staticmethod
    def terminate(p):
        if p.poll() is None:
            os.killpg(p.pid, signal.SIGKILL)
            p.wait(timeout=5)

    def hold(self, point):
        (self.root / "hold").write_text(point)
        p = subprocess.Popen(
            [ORO, "mission", "run", self.mid],
            cwd=self.repo,
            env=self.env,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            start_new_session=True,
        )
        self.addCleanup(self.terminate, p)
        end = time.monotonic() + 10
        while not (self.root / "waiting").exists():
            if p.poll() is not None or time.monotonic() >= end:
                self.fail((point, self.action("status"), self.log.read_text()))
            time.sleep(0.01)
        return p

    def crash(self, point, phase):
        p = self.hold(point)
        self.assertEqual(self.action("status")["state"], phase)
        self.terminate(p)
        self.assertEqual(p.returncode, -signal.SIGKILL)
        (self.root / "hold").unlink()
        self.assertEqual(self.action("status")["state"], phase)

    def test_lost_receipt(self):
        self.approve()
        expected = self.action("run")
        self.assertEqual(expected["state"], "awaiting_review")
        effects = self.log.read_text().splitlines()
        self.assertEqual(effects, ["build", "test", "probe"])
        self.approve()
        self.crash("inspect-build", "validating")
        blocked = self.action("resume")
        self.assertEqual(blocked["state"], "blocked")
        self.assertIn("retained", blocked["blocker"])
        self.assertEqual(self.log.read_text().splitlines(), ["build"])
        (self.root / "container").unlink()
        restored = self.action("resume")
        self.assertEqual(restored["candidate_evidence"], expected["candidate_evidence"])
        self.assertEqual(restored["state"], "awaiting_review")
        self.action("resume", fail=True)
        self.assertEqual(self.log.read_text().splitlines(), ["build", *effects])

    def test_before_create(self):
        self.approve()
        self.crash("create", "validating")
        self.assertEqual(self.log.read_text(), "")
        self.assertEqual(self.action("resume")["state"], "awaiting_review")
        self.assertEqual(self.log.read_text().splitlines(), ["build", "test", "probe"])

    def control(self, action, state):
        self.approve()
        p = self.hold("inspect-build")
        self.action("resume", fail=True)
        stopped = self.action(action)
        self.assertEqual(stopped["state"], state)
        (self.root / "hold").unlink()
        self.assertNotEqual(p.wait(timeout=10), 0)
        self.assertEqual(stopped, self.action("status"))
        self.assertEqual(stopped, self.action(action))
        self.assertEqual(self.log.read_text().splitlines(), ["build"])

    def test_pause(self):
        self.control("pause", "paused")
        self.assertEqual(self.action("resume")["state"], "awaiting_review")

    def test_cancel(self):
        self.control("cancel", "cancelled")
        self.action("resume", fail=True)
        self.assertEqual(self.log.read_text().splitlines(), ["build"])

    def unknown_model(self, point, phase):
        self.approve(generate=True)
        self.crash(point, phase)
        effects = self.log.read_text()
        self.assertEqual(effects.splitlines().count(point), 1)
        s = self.action("resume")
        self.assertEqual(s["state"], "needs_attention")
        self.assertIn("unknown outcome", s["blocker"])
        self.action("resume", fail=True)
        self.assertEqual(self.log.read_text(), effects)

    def test_lost_response(self):
        self.approve()
        reader, writer = os.pipe()
        os.close(reader)
        with os.fdopen(writer, "wb") as pipe:
            result = subprocess.run(
                [ORO, "mission", "run", self.mid],
                env=self.env,
                cwd=self.repo,
                stdout=pipe,
                stderr=subprocess.PIPE,
                timeout=15,
            )
        self.assertNotEqual(result.returncode, 0)
        recovered = self.action("status")
        self.assertEqual(recovered["state"], "awaiting_review")
        self.action("run", fail=True)
        self.assertEqual(self.action("status"), recovered)
        self.assertEqual(self.log.read_text().splitlines(), ["build", "test", "probe"])

    def intercept_git(self):
        (self.root / "git").rename(self.root / "real-git")
        shutil.copy(self.root / "docker", self.root / "git")

    def test_before_model_intent(self):
        self.approve(generate=True)
        self.intercept_git()
        self.crash("read-base", "validating")
        self.assertEqual(self.log.read_text(), "")
        (self.root / "real-git").replace(self.root / "git")
        self.assertEqual(self.action("resume")["state"], "reviewed_local")
        self.assertEqual(self.log.read_text().splitlines(), ["author", "build", "test", "probe", "reviewer"])

    def test_unrecorded_commit(self):
        self.approve(generate=True)
        self.intercept_git()
        self.crash("sealed", "implementing")
        sealed = (self.root / "sealed").read_text()
        self.assertEqual(self.git("-C", sealed, "rev-parse", "HEAD^"), self.base)
        self.assertIn("after", self.git("-C", sealed, "show", "HEAD:main.go"))
        self.assertEqual(self.log.read_text().splitlines(), ["author"])
        status = self.action("resume")
        self.assertEqual(status["state"], "needs_attention")
        self.assertNotIn("generated", status)
        self.assertEqual(self.log.read_text().splitlines(), ["author"])

    def test_author(self):
        self.unknown_model("author", "implementing")

    def test_reviewer(self):
        self.unknown_model("reviewer", "reviewing")


if __name__ == "__main__":
    unittest.main()
