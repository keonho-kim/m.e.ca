#!/usr/bin/env python3
# Purpose: Keep the shared randomized verification entry point aligned with every product fuzz target.
# Pattern: Verification manifest contract test.
# Usage: python3 -B -m unittest discover -s scripts/test -p '*_test.py' -v.
# Related: scripts/test/fuzz.sh, .github/workflows/contracts.yml, docs/development.md.
from pathlib import Path
import re
import unittest


class FuzzTargetsTests(unittest.TestCase):
    def test_every_product_fuzz_target_has_one_shared_runner_entry(self):
        root = Path(__file__).resolve().parents[2]
        entries = re.findall(r"^(\./\S+)\s+(Fuzz\w+)$", (root / "scripts/test/fuzz.sh").read_text(), re.M)
        defined = set()
        for directory in ("cmd", "internal", "scripts"):
            for path in (root / directory).rglob("*_test.go"):
                if "testdata" in path.relative_to(root).parts:
                    continue
                for name in re.findall(r"^func (Fuzz\w+)\(", path.read_text(), re.M):
                    defined.add(("./" + str(path.parent.relative_to(root)), name))
        registered = set(entries)
        self.assertEqual(len(entries), len(registered), "duplicate fuzz runner entries")
        self.assertEqual(defined - registered, set(), "fuzz targets missing from the shared runner")
        self.assertEqual(registered - defined, set(), "shared runner references a removed fuzz target")


if __name__ == "__main__":
    unittest.main()
