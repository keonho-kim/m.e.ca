# Purpose: Emulate Go and Docker command boundaries while preserving independently owned container resources.
# Pattern: Stateful executable fixture with explicit failure and interruption modes.
# Usage: Ownership tests copy this script to private go/docker executable paths.
# Related: scripts/test/integration_ownership_test.py, scripts/test/integration.py.
import json
import os
from pathlib import Path
import sys
import time


def selected(flag):
    return sys.argv[sys.argv.index(flag) + 1]


state_file = Path(os.environ["MECA_TEST_STATE"])
state = json.loads(state_file.read_text())
mode = os.environ.get("MECA_TEST_MODE", "pass")


def save():
    state_file.write_text(json.dumps(state))


def waiting():
    Path(os.environ["MECA_TEST_READY"]).write_text("ready")
    while True:
        time.sleep(0.05)


name = Path(sys.argv[0]).name
if name == "go":
    binary = Path(selected("-o"))
    binary.write_text("#!" + sys.executable + "\nraise SystemExit('Unexpected fixture execution')\n")
    binary.chmod(0o700)
elif name == "docker":
    operation = sys.argv[1]
    if operation == "version":
        print("linux/arm64")
    elif operation == "build":
        state["images"].append(selected("-t"))
        save()
    elif operation == "run":
        state["containers"].append(selected("--name"))
        save()
        if mode == "wait":
            waiting()
        raise SystemExit(2)
    elif operation == "rm":
        state["containers"].remove(sys.argv[-1])
        save()
    elif operation == "container":
        query = selected("--filter").removeprefix("name=^/").removesuffix("$")
        if query in state["containers"]:
            print(query)
    elif operation == "image" and sys.argv[2] == "ls":
        query = selected("--filter").removeprefix("reference=")
        if query in state["images"]:
            print(query)
    elif operation == "image" and sys.argv[2] == "rm":
        state["images"].remove(sys.argv[-1])
        save()
else:
    raise SystemExit("Unexpected fixture invocation: " + name)
