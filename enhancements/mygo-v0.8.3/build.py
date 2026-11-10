#!/usr/bin/env python3
"""Explicit offline MyGo enhancement for this library or a consuming Go module."""

import hashlib
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
if os.name == "posix":
    sys.path.insert(0, str(ROOT.parents[1] / "scripts"))
    from build_job import active_job, run_owned


def go_output(*args, env):
    return subprocess.check_output(["go", *args], env=env, text=True).strip()


def main():
    if os.name == "posix" and not active_job():
        return run_owned([sys.executable, str(Path(__file__).resolve()), *sys.argv[1:]])
    args = sys.argv[1:]
    if not args or args[0] not in {"build", "test", "vet", "tool", "list"}:
        raise SystemExit("usage: python3 build.py build|test|vet|tool|list [Go arguments]")
    env = dict(os.environ, GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local", CGO_ENABLED="0")
    manifest = json.loads((ROOT / "manifest.json").read_text())
    sdk = json.loads(go_output("list", "-m", "-json", manifest["module"], env=env))
    if sdk.get("Version") != manifest["version"] or sdk.get("Replace"):
        raise SystemExit("requires unmodified official MyGo v0.8.3; SDK replace rejected")
    source = Path(sdk["Dir"])
    # Verify all named inputs before generating anything or invoking the compiler.
    for entry in manifest["files"]:
        path = Path(entry["path"])
        if path.is_absolute() or ".." in path.parts:
            raise SystemExit("invalid manifest path: " + str(path))
        original = source / path
        actual = hashlib.sha256(original.read_bytes()).hexdigest() if original.is_file() else None
        if actual != entry["before"]:
            raise SystemExit("SDK preimage mismatch: " + str(path))
        derived = ROOT / "testdata" / "sdk" / path
        if hashlib.sha256(derived.read_bytes()).hexdigest() != entry["after"]:
            raise SystemExit("SDK derived checksum mismatch: " + str(path))

    module = Path(go_output("env", "GOMOD", env=env))
    if not module.is_file():
        raise SystemExit("run from a Go module directory")
    with tempfile.TemporaryDirectory(prefix="mila-mygo-") as temporary:
        generated = Path(temporary)
        projection = generated / "sdk"
        # Go disallows overlays in GOMODCACHE. Unchanged sources are symlinks;
        # only named modifications and embed resources are ordinary files.
        for original in source.rglob("*"):
            target = projection / original.relative_to(source)
            if original.is_dir():
                target.mkdir(parents=True, exist_ok=True)
                continue
            target.parent.mkdir(parents=True, exist_ok=True)
            if original.name == "go.mod" or original.suffix in {
                ".json", ".js", ".glsl", ".hlsl", ".metal", ".bin", ".html", ".css", ".svg"
            }:
                target.write_bytes(original.read_bytes())
            else:
                target.symlink_to(original)
        for entry in manifest["files"]:
            target = projection / entry["path"]
            target.parent.mkdir(parents=True, exist_ok=True)
            if target.is_symlink():
                target.unlink()
            target.write_bytes((ROOT / "testdata" / "sdk" / entry["path"]).read_bytes())

        modfile = generated / "consumer.mod"
        modfile.write_bytes(module.read_bytes())
        if module.with_suffix(".sum").is_file():
            modfile.with_suffix(".sum").write_bytes(module.with_suffix(".sum").read_bytes())
        # Generated modfiles have another directory. Preserve every caller-local
        # replace, not just this library's development replace.
        data = json.loads(go_output("mod", "edit", "-json", env=env))
        for replacement in data.get("Replace") or []:
            new, old = replacement["New"], replacement["Old"]
            if not new.get("Version"):
                key = old["Path"] + ("@" + old["Version"] if old.get("Version") else "")
                subprocess.run(["go", "mod", "edit", "-modfile", str(modfile), "-replace", key + "=" + str(Path(new["Path"]).resolve())], env=env, check=True)
        subprocess.run(["go", "mod", "edit", "-modfile", str(modfile), "-replace", manifest["module"] + "=" + str(projection)], env=env, check=True)
        # GOFLAGS also reaches the MyGo analyzer and its child Go commands.
        flags = shlex.split(env.get("GOFLAGS", ""))
        tags = []
        retained = []
        for flag in flags:
            if flag.startswith("-tags="):
                tags.extend(flag.split("=", 1)[1].replace(",", " ").split())
            elif flag.startswith(("-modfile=", "-overlay=")):
                raise SystemExit("existing -modfile/-overlay cannot be combined with this enhancement")
            else:
                retained.append(flag)
        # An explicit -tags takes precedence over GOFLAGS; extend it in place.
        for index, flag in enumerate(args):
            if flag == "-tags" and index + 1 < len(args):
                args[index + 1] += ",mila_enhanced"
            elif flag.startswith("-tags="):
                args[index] += ",mila_enhanced"
        env["GOFLAGS"] = shlex.join([*retained, "-modfile=" + str(modfile), "-tags=" + ",".join(dict.fromkeys([*tags, "mila_enhanced"]))])
        return subprocess.call(["go", *args], env=env)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, subprocess.CalledProcessError, ValueError) as error:
        raise SystemExit(str(error))
