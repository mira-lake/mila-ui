#!/usr/bin/env python3
"""Explicit offline MyGo enhancement for this library or a consuming Go module."""

import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
if os.name == "posix":
    sys.path.insert(0, str(ROOT.parents[1] / "scripts"))
    from build_job import active_job, run_owned


def go_output(*args, env):
    return subprocess.check_output(["go", *args], env=env, text=True).strip()


def prepare_sdk_proxy(generated, manifest, cached):
    # A versioned replacement gives shipped binaries a module identity without
    # recording a local SDK directory in Go build information.
    package = "github.com/mira-lake/mila-ui/enhancements/mygo"
    digest = hashlib.sha256((ROOT / "manifest.json").read_bytes()).hexdigest()[:16]
    version = manifest["version"] + "-mila-" + digest
    location = generated / "proxy" / package / "@v"
    location.mkdir(parents=True)
    (location / (version + ".mod")).write_bytes(Path(cached["GoMod"]).read_bytes())
    upstream_info = json.loads(Path(cached["Info"]).read_text())
    (location / (version + ".info")).write_text(json.dumps({"Version": version, "Time": upstream_info["Time"]}))
    original_prefix = manifest["module"] + "@" + manifest["version"] + "/"
    new_prefix = package + "@" + version + "/"
    derived = {entry["path"] for entry in manifest["files"]}
    with zipfile.ZipFile(cached["Zip"]) as original, zipfile.ZipFile(location / (version + ".zip"), "w") as output:
        for entry in original.infolist():
            if not entry.filename.startswith(original_prefix):
                raise ValueError("unexpected path in the official SDK archive")
            name = entry.filename[len(original_prefix):]
            if name in derived:
                data = (ROOT / "testdata" / "sdk" / name).read_bytes()
                derived.remove(name)
            else:
                data = original.read(entry)
            output.writestr(new_prefix + name, data)
        # Entries with a null preimage are new files in the enhanced SDK.
        additions = {entry["path"] for entry in manifest["files"] if entry["before"] is None}
        if derived != additions:
            raise ValueError("patched files differ from the official SDK archive")
        for name in sorted(additions):
            output.writestr(new_prefix + name, (ROOT / "testdata" / "sdk" / name).read_bytes())
    return package, version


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
        raise SystemExit(f"requires unmodified official MyGo {manifest['version']}; SDK replace rejected")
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
        official = manifest["module"] + "@" + manifest["version"]
        cached = json.loads(go_output("mod", "download", "-json", official, env=env))
        package, version = prepare_sdk_proxy(generated, manifest, cached)
        upstream_proxy = Path(go_output("env", "GOMODCACHE", env=env)) / "cache" / "download"
        env.update(GOMODCACHE=str(generated / "module-cache"), GONOPROXY="none",
                   GOPROXY=(generated / "proxy").as_uri() + "," + upstream_proxy.as_uri())

        modfile = generated / "consumer.mod"
        modfile.write_bytes(module.read_bytes())
        if module.with_suffix(".sum").is_file():
            modfile.with_suffix(".sum").write_bytes(module.with_suffix(".sum").read_bytes())
        # Go resolves caller-local replacements from the original module root,
        # even when the alternate modfile lives in the job directory.
        subprocess.run(["go", "mod", "edit", "-modfile", str(modfile), "-replace",
                        manifest["module"] + "=" + package + "@" + version], env=env, check=True)
        # Populate the temporary sum file for callers using -mod=readonly.
        subprocess.run(["go", "mod", "download", "-modfile", str(modfile), manifest["module"]], env=env, check=True)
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
