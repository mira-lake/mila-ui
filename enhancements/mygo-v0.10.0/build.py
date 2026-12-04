#!/usr/bin/env python3
"""Explicit offline MyGo enhancement for this library or a consuming Go module."""

from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import stat
import subprocess
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent
sys.dont_write_bytecode = True
if os.name == "posix":
    sys.path.insert(0, str(ROOT.parents[1] / "scripts"))
    import fcntl
    from build_cache import BuildCache
    from build_job import active_job, run_owned


def go_output(*args, env):
    return subprocess.check_output(["go", *args], env=env, text=True).strip()


def prepare_sdk_proxy(generated, manifest, cached, package, version, verified):
    # A versioned replacement gives shipped binaries a module identity without
    # recording a local SDK directory in Go build information.
    location = generated / "proxy" / package / "@v"
    location.mkdir(parents=True)
    (location / (version + ".mod")).write_bytes(cached["GoMod"])
    upstream_info = json.loads(cached["Info"])
    (location / (version + ".info")).write_text(json.dumps({"Version": version, "Time": upstream_info["Time"]}))
    original_prefix = manifest["module"] + "@" + manifest["version"] + "/"
    new_prefix = package + "@" + version + "/"
    derived = set(verified)
    with zipfile.ZipFile(cached["Zip"]) as original, zipfile.ZipFile(location / (version + ".zip"), "w") as output:
        for entry in original.infolist():
            if not entry.filename.startswith(original_prefix):
                raise ValueError("unexpected path in the official SDK archive")
            name = entry.filename[len(original_prefix):]
            if name in derived:
                data = verified[name]
                derived.remove(name)
            else:
                data = original.read(entry)
            output.writestr(zipfile.ZipInfo(new_prefix + name), data)
        # Entries with a null preimage are new files in the enhanced SDK.
        additions = {entry["path"] for entry in manifest["files"] if entry["before"] is None}
        if derived != additions:
            raise ValueError("patched files differ from the official SDK archive")
        for name in sorted(additions):
            output.writestr(zipfile.ZipInfo(new_prefix + name), verified[name])


def private_directory(path):
    if path.resolve() != path:
        raise PermissionError(f"unsafe SDK cache directory: {path}")
    path.mkdir(mode=0o700, parents=True, exist_ok=True)
    info = path.lstat()
    if (not stat.S_ISDIR(info.st_mode) or info.st_uid != os.getuid()
            or info.st_mode & 0o022):
        raise PermissionError(f"unsafe SDK cache directory: {path}")


@contextmanager
def cache_root(upstream):
    if os.name == "posix":
        root = Path(os.environ.get("MILA_ENHANCED_SDK_CACHE",
                                   BuildCache().root.parent / "enhanced-sdk")).absolute()
        try:
            if root.resolve().is_relative_to(upstream.resolve()):
                raise PermissionError("SDK cache overlaps upstream module cache")
            private_directory(root)
            with tempfile.TemporaryFile(dir=root):
                pass
        except OSError:
            pass
        else:
            yield root
            return
    with tempfile.TemporaryDirectory(prefix="mila-mygo-") as temporary:
        yield Path(temporary)


def initialize(directory, populate):
    if os.name != "posix":
        directory.mkdir(parents=True)
        populate()
        return
    private_directory(directory)
    # The directory inode is stable across failed or concurrent initializations.
    fd = os.open(directory, os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        stamp = directory / ".ready"
        if not stamp.exists():
            for staging in directory.glob(".proxy-staging-*"):
                if staging.is_symlink():
                    staging.unlink()
                else:
                    shutil.rmtree(staging)
            for pending in directory.glob(".ready-pending-*"):
                pending.unlink()
            populate()
            with tempfile.NamedTemporaryFile(dir=directory, prefix=".ready-pending-", delete=False) as ready:
                pending = Path(ready.name)
            pending.replace(stamp)
    finally:
        os.close(fd)


def cache_key(*parts):
    return hashlib.sha256(b"".join(parts)).hexdigest()[:24]


def main():
    if os.name == "posix" and not active_job():
        return run_owned([sys.executable, str(Path(__file__).resolve()), *sys.argv[1:]])
    args = sys.argv[1:]
    if not args or args[0] not in {"build", "test", "vet", "tool", "list"}:
        raise SystemExit("usage: python3 build.py build|test|vet|tool|list [Go arguments]")
    env = dict(os.environ, GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local", CGO_ENABLED="0")
    manifest_bytes = (ROOT / "manifest.json").read_bytes()
    manifest = json.loads(manifest_bytes)
    sdk = json.loads(go_output("list", "-m", "-json", manifest["module"], env=env))
    if sdk.get("Version") != manifest["version"] or sdk.get("Replace"):
        raise SystemExit(f"requires unmodified official MyGo {manifest['version']}; SDK replace rejected")
    source = Path(sdk["Dir"])
    # Verify all named inputs before generating anything or invoking the compiler.
    verified = {}
    for entry in manifest["files"]:
        path = Path(entry["path"])
        if path.is_absolute() or ".." in path.parts or entry["path"] in verified:
            raise SystemExit("invalid manifest path: " + str(path))
        original = source / path
        actual = hashlib.sha256(original.read_bytes()).hexdigest() if original.is_file() else None
        if actual != entry["before"]:
            raise SystemExit("SDK preimage mismatch: " + str(path))
        derived = ROOT / "testdata" / "sdk" / path
        verified[entry["path"]] = derived.read_bytes()
        if hashlib.sha256(verified[entry["path"]]).hexdigest() != entry["after"]:
            raise SystemExit("SDK derived checksum mismatch: " + str(path))

    module = Path(go_output("env", "GOMOD", env=env))
    if not module.is_file():
        raise SystemExit("run from a Go module directory")
    upstream = Path(go_output("env", "GOMODCACHE", env=env))
    archive = Path(sdk["GoMod"]).with_suffix(".zip")
    cached = {"GoMod": Path(sdk["GoMod"]).read_bytes(), "Zip": archive,
              "Info": archive.with_suffix(".info").read_bytes()}
    with archive.open("rb") as stream:
        archive_hash = hashlib.file_digest(stream, "sha256").digest()
    with cache_root(upstream) as root:
        generated = root / cache_key(manifest_bytes, archive_hash, hashlib.sha256(cached["GoMod"]).digest(),
                                     hashlib.sha256(cached["Info"]).digest())
        package = "github.com/mira-lake/mila-ui/enhancements/mygo"
        version = manifest["version"] + "-mila-" + hashlib.sha256(manifest_bytes).hexdigest()[:16]

        module_cache = generated / "module-cache"

        def populate_proxy():
            module_cache.mkdir(mode=0o700, exist_ok=True)
            proxy = generated / "proxy"
            if not proxy.exists():
                with tempfile.TemporaryDirectory(dir=generated, prefix=".proxy-staging-") as staging:
                    prepare_sdk_proxy(Path(staging), manifest, cached, package, version, verified)
                    (Path(staging) / "proxy").rename(proxy)

        initialize(generated, populate_proxy)
        if module_cache.is_symlink():
            raise ValueError(f"unsafe SDK module cache: {module_cache}")
        env.update(GOMODCACHE=str(module_cache), GONOPROXY="none",
                   GOPROXY=(generated / "proxy").as_uri() + "," + (upstream / "cache/download").as_uri())
        mod_bytes = module.read_bytes()
        sumfile = module.with_suffix(".sum")
        sum_bytes = sumfile.read_bytes() if sumfile.is_file() else b""
        consumer = generated / "consumers" / cache_key(os.fsencode(module.parent), mod_bytes, sum_bytes)
        modfile = consumer / "consumer.mod"

        def populate_consumer():
            modfile.write_bytes(mod_bytes)
            modfile.with_suffix(".sum").write_bytes(sum_bytes)
            # Go resolves caller-local replacements from the original module root.
            subprocess.run(["go", "mod", "edit", "-modfile", str(modfile), "-replace",
                            manifest["module"] + "=" + package + "@" + version], env=env, check=True)
            subprocess.run(["go", "mod", "download", "-modfile", str(modfile), manifest["module"]],
                           env=env, check=True)

        initialize(consumer, populate_consumer)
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
