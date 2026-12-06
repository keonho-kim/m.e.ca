#!/usr/bin/env python3
# Purpose: Reproduce native browser, isolated Linux and embedded UI acceptance checks.
# Pattern: Verification composition root with scoped resources and signal cleanup.
# Usage: python3 scripts/test/integration.py all|native|linux|ui.
# Related: scripts/test/integration_process.py, scripts/test/integration_linux.py, .github/workflows/integration.yml.
import argparse
from contextlib import ExitStack
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True

from integration_linux import linux
from integration_process import Commands, Interrupted


def native(commands):
    home = commands.directory / "native-home"
    home.mkdir(mode=0o700)
    runtime = commands.compile("runtime", "./internal/tools/browser/runtime")
    descriptor = commands.directory / "browser.json"
    commands.tests(runtime, ["TestNativeRuntime"], {
        "HOME": str(home), "MECA_BROWSER_RUNTIME_STATE": str(commands.directory / "runtime"),
        "MECA_BROWSER_RUNTIME_DESCRIPTOR": str(descriptor),
    })
    paths = json.loads(descriptor.read_text())
    for path in (paths["Agent"], paths["Browser"]):
        if not Path(path).is_file() or not Path(path).resolve().is_relative_to(commands.directory.resolve()):
            raise ValueError("Runtime descriptor escaped its test directory")
    browser = commands.compile("browser", "./internal/tools/browser")
    commands.tests(browser, [
        "TestNativeBrowserCaptureLimit", "TestNativeBrowserLifetime", "TestNativeBrowserMemory",
        "TestNativeBrowser", "TestNativeWebFetch",
    ], {
        "HOME": str(home), "MECA_BROWSER_NATIVE_AGENT": paths["Agent"], "MECA_BROWSER_EXECUTABLE": paths["Browser"],
        "MECA_BROWSER_MEMORY_PROBE": "1", "MECA_TEST_NATIVE_WEBFETCH": "1",
    })


def ui(commands, resources):
    commands.run(["sh", "scripts/build-ui.sh"], timeout=600)
    webui = commands.repository / "webui"
    query = "import {chromium} from 'playwright'; console.log(chromium.executablePath())"
    browser = commands.run(["bun", "-e", query], cwd=webui, quiet=True).strip()
    sockets = resources.enter_context(tempfile.TemporaryDirectory(prefix="meca-ui-", dir="/tmp"))
    environment = {"PWTEST_SOCKETS_DIR": sockets}
    if not Path(browser).is_file():
        environment["PLAYWRIGHT_BROWSERS_PATH"] = str(commands.directory / "playwright")
        commands.run(["bun", "run", "--cwd", "webui", "playwright", "install", "--no-shell", "chromium"],
                     env=environment, timeout=600)
        browser = commands.run(["bun", "-e", query], cwd=webui, env=environment, quiet=True).strip()
    config = commands.directory / "playwright-cli.json"
    config.write_text(json.dumps({"browser": {"browserName": "chromium", "launchOptions": {
        "executablePath": browser, "headless": True,
    }}}))
    home = commands.directory / "ui-home"
    home.mkdir(mode=0o700)
    bootstrap = commands.compile("bootstrap", "./internal/config/bootstrap")
    commands.tests(bootstrap, ["TestUIDesignBrowserDiagnostics"], {
        **environment, "HOME": str(home), "PATH": str(webui / "node_modules/.bin") + os.pathsep + os.environ["PATH"],
        "MECA_UI_BROWSER_TEST": "1", "MECA_UI_BROWSER_CONFIG": str(config),
    })
    output = commands.run([
        "bun", "run", "--cwd", "webui", "test:e2e", "--project=chromium", "--forbid-only",
        "--grep", "external model references save through the existing settings screen",
        "--output", commands.directory / "ui-results",
    ], env={**environment, "MECA_UI_HOST": "1"}, timeout=300)
    if "1 passed" not in output or "skipped" in output:
        raise RuntimeError("The required embedded-UI host scenario did not run")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profile", choices=["all", "native", "linux", "ui"])
    args = parser.parse_args()
    if os.name != "posix":
        parser.error("Integration resource supervision requires macOS or Linux")
    interrupted = False

    def interrupt(number, _frame):
        nonlocal interrupted
        if not interrupted:
            interrupted = True
            raise Interrupted(number)

    for number in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(number, interrupt)
    try:
        with ExitStack() as resources:
            directory = Path(resources.enter_context(tempfile.TemporaryDirectory(prefix="meca-integration-")))
            print("Integration scratch:", directory, flush=True)
            commands = Commands(Path(__file__).resolve().parents[2], directory)
            try:
                if args.profile in ("all", "native"):
                    native(commands)
                if args.profile in ("all", "linux"):
                    linux(commands, resources)
                if args.profile in ("all", "ui"):
                    ui(commands, resources)
            finally:
                for number in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
                    signal.signal(number, signal.SIG_IGN)
        return 0
    except Interrupted as error:
        print("Integration interrupted; owned resources cleaned", file=sys.stderr)
        return 128 + error.number
    except (OSError, ValueError, RuntimeError, subprocess.SubprocessError) as error:
        print(error, file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
