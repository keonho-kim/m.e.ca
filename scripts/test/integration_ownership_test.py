# Purpose: Verify container and image cleanup on failed and interrupted integration runs.
# Pattern: End-to-end runner tests against private stateful command fixtures.
# Usage: python3 -B -m unittest discover -s scripts/test -p '*_test.py'.
# Related: scripts/test/integration.py, scripts/test/fixtures/integration-command.py.
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time
import unittest


class OwnershipTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = Path(self.temporary.name)
        self.script = Path(__file__).with_name("integration.py")
        fixture = Path(__file__).with_name("fixtures") / "integration-command.py"
        commands = self.root / "commands"
        commands.mkdir()
        for name in ("go", "docker"):
            path = commands / name
            path.write_text("#!" + sys.executable + "\n" + fixture.read_text())
            path.chmod(0o700)
        self.state = self.root / "state.json"
        self.original = {"containers": ["user-container"], "images": ["user-image"]}
        self.state.write_text(json.dumps(self.original))
        self.ready = self.root / "ready"
        self.environment = {
            **os.environ, "PATH": str(commands) + os.pathsep + os.environ["PATH"],
            "MECA_TEST_STATE": str(self.state), "MECA_TEST_READY": str(self.ready),
            "TMPDIR": str(self.root), "PYTHONDONTWRITEBYTECODE": "1",
        }

    def run_profile(self, profile, mode, number=None):
        process = subprocess.Popen(
            [sys.executable, "-B", str(self.script), profile],
            env={**self.environment, "MECA_TEST_MODE": mode},
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
        )
        try:
            if number is not None:
                deadline = time.monotonic() + 5
                while not self.ready.exists() and process.poll() is None:
                    if time.monotonic() >= deadline:
                        self.fail("Runner did not reach the owned resource")
                    time.sleep(0.02)
                if not self.ready.exists():
                    output, _ = process.communicate(timeout=5)
                    self.fail("Runner exited before readiness: " + output)
                process.send_signal(number)
            output, _ = process.communicate(timeout=12)
        finally:
            if process.poll() is None:
                process.kill()
                process.communicate()
        self.assertEqual(json.loads(self.state.read_text()), self.original, output)
        self.assertEqual(list(self.root.glob("meca-integration-*")), [], output)
        return process.returncode, output

    def test_container_failure_removes_owned_container_and_image(self):
        code, output = self.run_profile("linux", "fail")
        self.assertEqual(code, 1, output)

    def test_container_interrupts_remove_owned_container_and_image(self):
        for number in (signal.SIGINT, signal.SIGTERM):
            with self.subTest(signal=number):
                self.ready.unlink(missing_ok=True)
                code, output = self.run_profile("linux", "wait", number)
                self.assertEqual(code, 128 + number, output)


if __name__ == "__main__":
    unittest.main()
