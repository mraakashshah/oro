import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

import mission_pairs as pairs


class PairedRuns(unittest.TestCase):
    def test_report(self):
        with TemporaryDirectory() as tmp:
            work = Path(tmp)
            rows = [{"id": "first"}, {"id": "second"}]
            result = pairs.summarize(work, rows)
            self.assertEqual(result["incomplete"], ["first", "second"])
            pairs.save(
                work / "first.json", {"cohort": {"pairs": [{"family": "first", "sonnet": "fail", "opus": "pass"}]}}
            )
            result = pairs.summarize(work, rows)
            self.assertEqual((result["total"], result["opus"], result["sonnet"]), (2, 1, 0))
            self.assertEqual(result["incomplete"], ["second"])
            self.assertNotIn("cohort", result)
            with self.assertRaises(FileExistsError):
                pairs.save(work / "first.json", {})

    def test_paths(self):
        root = Path("/private/lab")
        with self.assertRaises(ValueError):
            pairs.inside(root, "../other")
