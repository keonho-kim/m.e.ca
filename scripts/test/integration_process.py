# Purpose: Run integration commands with joined cancellation and reject missing or skipped acceptance cases.
# Pattern: Owned Unix subprocess adapter and explicit test-result gate.
# Usage: Integration profiles share Commands for compilation, execution and bounded cleanup.
# Related: scripts/test/integration.py, scripts/test/integration_linux.py.
import os
from pathlib import Path
import re
import signal
import subprocess
import tempfile
import time


class Interrupted(Exception):
    def __init__(self, number):
        self.number = number


def signal_group(pid, number):
    try:
        os.killpg(pid, number)
    except ProcessLookupError:
        pass


def stop_process(process, grace=35):
    if process.poll() is None:
        try:
            process.send_signal(signal.SIGINT)
        except ProcessLookupError:
            pass
        try:
            process.wait(timeout=grace)
        except subprocess.TimeoutExpired:
            signal_group(process.pid, signal.SIGTERM)
            try:
                process.wait(timeout=3)
            except subprocess.TimeoutExpired:
                signal_group(process.pid, signal.SIGKILL)
                process.wait()
    # A compiler or CLI child can outlive its leader. Stop only this owned group.
    signal_group(process.pid, signal.SIGTERM)
    deadline = time.monotonic() + 3
    while True:
        try:
            os.killpg(process.pid, 0)
        except ProcessLookupError:
            return
        if time.monotonic() >= deadline:
            signal_group(process.pid, signal.SIGKILL)
            return
        time.sleep(0.02)


class Commands:
    def __init__(self, repository, directory):
        self.repository = Path(repository)
        self.directory = Path(directory)
        self.temporary = self.directory / "tmp"
        self.temporary.mkdir()

    def run(self, args, *, env=None, cwd=None, timeout=180, quiet=False, check=True):
        args = [str(arg) for arg in args]
        environment = {**os.environ, "TMPDIR": str(self.temporary), **(env or {})}
        if not quiet:
            print("Running:", " ".join(args), flush=True)
        with tempfile.TemporaryFile(dir=self.directory) as output:
            process = subprocess.Popen(
                args, cwd=cwd or self.repository, env=environment,
                stdout=output, stderr=subprocess.STDOUT, start_new_session=True,
            )
            try:
                code = process.wait(timeout=timeout)
            except BaseException:
                stop_process(process)
                raise
            output.seek(0)
            text = output.read().decode("utf-8", errors="replace")
        if not quiet:
            print(text, end="", flush=True)
        if check and code != 0:
            stop_process(process)
            raise RuntimeError(f"Command exited {code}: {args}\n{text[-8192:]}")
        return text

    def compile(self, name, package):
        binary = self.directory / (name + ".test")
        self.run(["go", "test", "-c", "-tags=godbus_no_tcp", "-o", binary, package], timeout=300)
        return binary

    def tests(self, binary, names, env=None, timeout=660):
        output = self.run([
            binary, "-test.v", "-test.timeout=10m",
            "-test.run=^(" + "|".join(names) + ")$",
        ], env=env, timeout=timeout)
        require_passes(output, names)


def require_passes(output, names):
    if re.search(r"^\s*--- (SKIP|FAIL):", output, re.MULTILINE):
        raise RuntimeError("Required integration coverage failed or was skipped")
    missing = [name for name in names if not re.search(
        r"^--- PASS: " + re.escape(name) + r" \(", output, re.MULTILINE
    )]
    if missing:
        raise RuntimeError("Required integration cases did not run: " + ", ".join(missing))
