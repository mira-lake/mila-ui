"""Shared Wasm build flags, selective -l helper, compression, and path checks."""

import gzip
import hashlib
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import sys

sys.dont_write_bytecode = True
from build_job import active_job, run_owned

ROOT = Path(__file__).resolve().parents[1]

WASM_BASE_FLAGS = (
    "-trimpath",
    "-tags=mygo_noinspector",
    "-ldflags=-s -w",
)

# Selective -l disables compiler inlining on declarative UI assembly packages
# and cold high-level MyGo UI subpackages while leaving inlining enabled on
# hot core runtime/UI/layout/rendering/graphics/reactive packages so frame
# throughput and heap allocations stay unchanged (0 extra allocs/op).
SELECTIVE_NOINLINE_PACKAGES = (
    "github.com/mira-lake/mila-ui/...",
    "github.com/egoist/mygo/ui/chart",
    "github.com/egoist/mygo/ui/editor",
    "github.com/egoist/mygo/ui/markdown",
    "github.com/egoist/mygo/ui/markdown/parser",
    "github.com/egoist/mygo/ui/richtext",
    "github.com/egoist/mygo/ui/shader",
    "github.com/egoist/mygo/ui/syntax",
)

# Go evaluates repeated -gcflags left-to-right (latest match wins), so these
# overrides keep inlining enabled on hot Mila UI packages.
SELECTIVE_INLINE_OVERRIDES = (
    "github.com/mira-lake/mila-ui/internal/uikernel/...",
    "github.com/mira-lake/mila-ui/ui/theme",
    "github.com/mira-lake/mila-ui/ui/motion",
    "github.com/mira-lake/mila-ui/ui/prop",
)

VALID_MODES = ("selective", "default")
GZIP_BUDGET_LEVEL = 6
BROTLI_DEFAULT_QUALITY = 11

_ABSOLUTE_REPLACEMENT_RE = re.compile(rb"(?:^|\n)=>\t(?:/|[A-Za-z]:[\\/]|\\\\)")


def selective_gcflags(
    packages=SELECTIVE_NOINLINE_PACKAGES,
    overrides=SELECTIVE_INLINE_OVERRIDES,
):
    """Return targeted -gcflags arguments for selective -l Wasm compilation."""
    flags = [f"-gcflags={pkg}=-l" for pkg in packages]
    flags.extend(f"-gcflags={pkg}=" for pkg in overrides)
    return flags


def validate_goflags(env):
    """Reject GOFLAGS overrides that bypass the checkout's go.mod or sources."""
    for flag in shlex.split(env.get("GOFLAGS", "")):
        name = flag.lstrip("-").split("=", 1)[0]
        if name in ("modfile", "overlay"):
            raise RuntimeError(
                "Web builds require the checkout sources and go.mod without -modfile or -overlay"
            )


def wasm_build_env(base_env=None, *, go_binary=None):
    """Construct the clean js/wasm build environment."""
    env = dict(os.environ if base_env is None else base_env)
    env.update(GOOS="js", GOARCH="wasm", CGO_ENABLED="0", GOWORK="off")
    if go_binary:
        env["PATH"] = str(Path(go_binary).parent) + os.pathsep + env.get("PATH", "")
    return env


def wasm_build_args(
    target,
    output,
    *,
    mode="selective",
    mod_mode="readonly",
    extra_flags=(),
    noinline_packages=SELECTIVE_NOINLINE_PACKAGES,
    inline_overrides=SELECTIVE_INLINE_OVERRIDES,
):
    """Build the canonical `go build` command line for js/wasm targets."""
    if mode not in VALID_MODES:
        raise ValueError(f"unsupported Wasm build mode {mode!r}; expected one of {VALID_MODES}")
    args = ["go", "build"]
    if mod_mode:
        args.append(f"-mod={mod_mode}")
    args.extend(WASM_BASE_FLAGS)
    if mode == "selective":
        args.extend(selective_gcflags(noinline_packages, inline_overrides))
    args.extend(extra_flags)
    args.extend(["-o", str(output), str(target)])
    return args


def check_wasm_module_paths(wasm):
    """Verify compiled Wasm BuildInfo contains no absolute replacement paths."""
    if _ABSOLUTE_REPLACEMENT_RE.search(wasm):
        raise RuntimeError("Wasm build information contains an absolute replacement path")


def compress_gzip(data, level=GZIP_BUDGET_LEVEL):
    """Deterministically gzip-compress data with mtime=0 (canonical default level 6)."""
    return gzip.compress(data, compresslevel=level, mtime=0)


def brotli_backend():
    """Return 'python', 'cli', or None describing available Brotli support."""
    try:
        import brotli  # noqa: F401
        return "python"
    except ImportError:
        pass
    if shutil.which("brotli"):
        return "cli"
    return None


def compress_brotli(data, quality=BROTLI_DEFAULT_QUALITY):
    """Compress bytes with Brotli if available, else return None gracefully."""
    try:
        import brotli

        return brotli.compress(data, quality=quality)
    except Exception:
        pass
    cli = shutil.which("brotli")
    if not cli:
        return None
    try:
        result = subprocess.run(
            [cli, "-q", str(quality), "-c"],
            input=data,
            capture_output=True,
            check=True,
        )
    except (OSError, subprocess.CalledProcessError):
        return None
    if result.returncode != 0:
        return None
    return result.stdout


def measure_wasm(wasm, *, include_brotli=False, brotli_quality=BROTLI_DEFAULT_QUALITY):
    """Measure deterministic raw, gzip-6, sha256, and optional Brotli sizes."""
    gzip6 = compress_gzip(wasm, level=GZIP_BUDGET_LEVEL)
    metrics = {
        "raw_bytes": len(wasm),
        "gzip6_bytes": len(gzip6),
        "sha256": hashlib.sha256(wasm).hexdigest(),
    }
    if include_brotli:
        br = compress_brotli(wasm, quality=brotli_quality)
        metrics["brotli_bytes"] = len(br) if br is not None else None
        metrics["brotli_available"] = br is not None
    return metrics


def build_wasm(
    target,
    output,
    *,
    cwd=ROOT,
    env=None,
    mode="selective",
    mod_mode="readonly",
    extra_flags=(),
    check_paths=True,
    runner=subprocess.run,
    noinline_packages=SELECTIVE_NOINLINE_PACKAGES,
    inline_overrides=SELECTIVE_INLINE_OVERRIDES,
):
    """Compile a Go js/wasm binary with shared flags and verify module paths."""
    output_path = Path(output)
    build_env = wasm_build_env(env)
    args = wasm_build_args(
        target,
        output_path,
        mode=mode,
        mod_mode=mod_mode,
        extra_flags=extra_flags,
        noinline_packages=noinline_packages,
        inline_overrides=inline_overrides,
    )
    runner(args, cwd=cwd, env=build_env, check=True)
    wasm = output_path.read_bytes()
    if check_paths:
        check_wasm_module_paths(wasm)
    return wasm


def ensure_build_job(script_path, argv=None):
    """Re-exec under build_job.py if not already inside an owned build job."""
    if active_job():
        return None
    args = list(sys.argv[1:] if argv is None else argv)
    return run_owned([sys.executable, str(Path(script_path).resolve()), *args])
