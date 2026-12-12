"""Transport simulator. Receives inert bytes and never executes a supplied command."""

import json
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).parent
CONTAINER = ROOT / "container"
IDENTITY = "a" * 64


def wait(point):
    hold = ROOT / "hold"
    if hold.exists() and hold.read_text() == point:
        (ROOT / "waiting").touch()
        deadline = time.monotonic() + 15
        while hold.exists():
            if time.monotonic() > deadline:
                raise TimeoutError(point)
            time.sleep(0.01)


def log(effect):
    with (ROOT / "effects").open("a") as out:
        print(effect, file=out)


def docker(context, args):
    if context != ["--context", "test"]:
        raise ValueError(context)
    command = args[0]
    if command == "create":
        wait("create")
        script = args[args.index("-ec") + 1]
        mode = "build" if "go -C src build" in script else "test" if "go -C src test" in script else "probe"
        with CONTAINER.open("x") as out:
            out.write(mode)
        print(IDENTITY)
    elif command == "ps":
        if CONTAINER.exists():
            print(IDENTITY)
    elif command == "rm":
        CONTAINER.unlink()
    elif command == "inspect":
        wait("inspect-" + CONTAINER.read_text())
        print("exited 0 false")
    elif command == "start":
        mode = CONTAINER.read_text()
        log(mode)
        payload = sys.stdin.buffer.read()
        if mode == "test":
            print('{"Action":"pass","Test":"TestDemo"}')
        else:
            sys.stdout.write("after" if b"after" in payload else "before")
    else:
        raise ValueError(command)


def model(args):
    sys.stdin.buffer.read()
    name = args[args.index("--model") + 1]
    role = {"claude-sonnet-5-5": "author", "claude-opus-5-5": "reviewer"}[name]
    log(role)
    text = 'package main\nfunc main(){println("after")}\n' if role == "author" else "YES"
    for event in [
        dict(type="system", subtype="init", model=name, tools=[], mcp_servers=[]),
        dict(type="assistant", message=dict(model=name, content=[dict(type="text", text=text)])),
        dict(type="result", subtype="success", is_error=False, result=text, modelUsage={name: {}}),
    ]:
        print(json.dumps(event | {"session_id": role}), flush=True)
    wait(role)


if __name__ == "__main__":
    program = Path(__file__).name
    if program == "git":
        args = sys.argv[1:]
        command = args
        while command[0] == "-c":
            command = command[2:]
        if command[0] == "cat-file":
            wait("read-base")
        subprocess.run([(ROOT / "real-git").resolve(), *args], check=True)
        if command[0] == "commit":
            (ROOT / "sealed").write_text(str(Path.cwd()))
            wait("sealed")
    elif program == "docker":
        docker(sys.argv[1:3], sys.argv[3:])
    elif program == "claude":
        model(sys.argv[1:])
    else:
        raise SystemExit("Launch through mission-interrupt.py")
