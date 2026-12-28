#!/usr/bin/env python3
"""Generate and verify docs/overview.md and the overview block in README.md.

Structural counts (toolchain/SDK versions, public package counts, Gallery forms
and modules, example packages, visual baselines, and architecture gates) are
checked strictly on every `--check` run. Fast-changing and expensive snapshot
metrics (code line counts, test counts, and Wasm/native binary sizes) are
validated for presence, formatting, and monotonic/delta consistency on
`--check`, and refreshed atomically together via `--refresh-metrics`.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import datetime
from decimal import Decimal, ROUND_HALF_UP
import io
import json
import os
from pathlib import Path, PurePosixPath
import posixpath
import re
import stat
import subprocess
import sys
import tempfile
import zipfile

sys.dont_write_bytecode = True

SCRIPTS_DIR = Path(__file__).resolve().parent
if str(SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPTS_DIR))

import size_gate
import wasm_build

ROOT = wasm_build.ROOT
README_REL = Path("README.md")
OVERVIEW_REL = Path("docs/overview.md")
PROBE_EMPTY_REL = Path("scripts/testdata/sizeprobe/probe_empty/main.go")

README_START_MARKER = "<!-- overview:start -->"
README_END_MARKER = "<!-- overview:end -->"

SIZE_TIERS = (
    (
        "probe_empty",
        "Empty MyGo app (`probe_empty`)",
        "Empty MyGo app",
        "Minimal MyGo window with zero Mila UI imports ([source](../scripts/testdata/sizeprobe/probe_empty/main.go))",
    ),
    (
        "probe_core",
        "Everyday app (`probe_core`)",
        "Everyday app (`probe_core`)",
        "Core controls: theme, prop, button, input, textarea, checkbox, toggle, badge, divider, card, menu, picker, popover, tabs ([source](../scripts/testdata/sizeprobe/probe_core/main.go))",
    ),
    (
        "probe_workspace",
        "Workbench app (`probe_workspace`)",
        "Workbench app (`probe_workspace`)",
        "Rich workbench: code editor, diff viewer, file tree, Markdown reader, command palette, settings, split layout, tree table, `x/composer`, `x/sidebar` ([source](../scripts/testdata/sizeprobe/probe_workspace/main.go))",
    ),
    (
        "gallery",
        "Component Gallery (`cmd/gallery`, demo only)",
        "Component Gallery (`cmd/gallery`, demo only)",
        "All {gallery_forms} forms, embedded guides, bundled demo examples and fonts — **demo only, not representative of consumer app size** ([source](../cmd/gallery))",
    ),
)

REPRESENTATIVE_BENCHMARKS = (
    ("tests/table", "BenchmarkTableUnadoptedScroll", "Unadopted data table viewport scroll"),
    ("tests/table", "BenchmarkPaginationRepeatedRender", "Repeated pagination bar render"),
    ("tests/picker", "BenchmarkMultiSelectOpenPopupSelection", "Multi-select popup filtering and selection"),
    ("tests/treetable", "BenchmarkTreeTableScroll10000", "10,000-row hierarchical tree table scroll"),
    ("tests/markdown", "BenchmarkMarkdownReaderCached", "Cached Markdown document render"),
    ("tests/codeeditor", "BenchmarkCodeEditorReading", "10,000-line code editor viewport read"),
    ("tests/diffviewer", "BenchmarkDiffViewerReading", "10,000-line diff viewer viewport read"),
    ("tests/chart", "BenchmarkLineChartHoverScrub", "4,096-point line chart hover scrubbing"),
    ("tests/x/sidebar", "BenchmarkSidebarBuild", "300-node workspace sidebar construction"),
    ("tests/x/composer", "BenchmarkDraftSlotSwitch", "Composer draft slot switching"),
)

CODE_ROOT_DIRS = ("ui", "x", "internal", "cmd", "examples", "tests")
_SKIP_WALK_DIRS = frozenset({".git", "vendor", "node_modules"})
_VCS_DIRS = frozenset({".bzr", ".git", ".hg", ".svn"})
_GENERATED_HEADER_RE = re.compile(r"^// Code generated .* DO NOT EDIT\.$", re.M)
_TEST_FUNC_RE = re.compile(r"^func Test\w+\(", re.M)
_BENCH_FUNC_RE = re.compile(r"^func (Benchmark\w+)\(", re.M)
_CONST_STR_RE = re.compile(
    r'^\s*(?:(?:const|var)\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*(?:string\s*)?=\s*"([^"]+)"',
    re.M,
)

_SNAPSHOT_HEADER_RE = re.compile(
    r"^Metrics snapshot: `(?P<date>\d{4}-\d{2}-\d{2})` "
    r"\(commit `(?P<commit>[0-9a-f]{7,40})`, native target `(?P<platform>[a-z0-9]+/[a-z0-9]+)`\)\.$",
    re.M,
)
_TWO_SIG_FIG_RE = re.compile(r"^~(?:[1-9]\.[0-9][kM]|[1-9][0-9]0?[kM]|[1-9][0-9]0?|[1-9])$")
_TWO_SIG_FIG_SIZE_RE = re.compile(r"^~(?:[1-9]\.[0-9]|[1-9][0-9]0?|[1-9]) (?:B|KiB|MiB|GiB)$")
_MIB_RE = re.compile(r"^(?P<val>\d+\.\d{2}) MiB$")
_DELTA_MIB_RE = re.compile(r"^\+(?P<val>\d+\.\d{2}) MiB$")
_DELTA_TOLERANCE_MIB = 0.015


@dataclass(frozen=True)
class StructuralMetrics:
    go_version: str
    mygo_version: str
    ui_packages: int
    x_packages: int
    gallery_forms: int
    gallery_modules: int
    gallery_groups: int
    gallery_partitions: int
    example_packages: int
    standalone_app_examples: int
    visual_baselines: int
    visual_scenes: int
    arch_gate_tests: int
    arch_gate_suites: int


@dataclass(frozen=True)
class TierSize:
    wasm_gzip: str
    wasm_delta: str
    native_bin: str
    native_delta: str


@dataclass(frozen=True)
class SnapshotMetrics:
    snapshot_date: str
    snapshot_commit: str
    native_platform: str
    lib_prod_loc: str
    repo_prod_loc: str
    test_loc: str
    test_count: str
    module_zip_size: str
    tiers: dict[str, TierSize]


def round_two_sig_figs(count: int) -> int:
    """Round a positive integer to two significant figures (half-up)."""
    if isinstance(count, bool) or not isinstance(count, int) or count <= 0:
        raise ValueError(f"count must be a positive integer, got {count!r}")
    if count < 100:
        return count
    digits = len(str(count))
    unit = 10 ** (digits - 2)
    scaled = (Decimal(count) / Decimal(unit)).quantize(Decimal("1"), rounding=ROUND_HALF_UP)
    return int(scaled) * unit


def format_two_sig_figs(count: int) -> str:
    """Format a positive count with two significant figures and `~` prefix."""
    rounded = round_two_sig_figs(count)
    if rounded >= 1_000_000:
        if rounded < 10_000_000:
            return f"~{rounded / 1_000_000:.1f}M"
        return f"~{rounded // 1_000_000}M"
    if rounded >= 1_000:
        if rounded < 10_000:
            return f"~{rounded / 1_000:.1f}k"
        return f"~{rounded // 1_000}k"
    return f"~{rounded}"


def format_two_sig_figs_bytes(num_bytes: int) -> str:
    """Format a positive byte count in binary units with two significant figures and `~` prefix."""
    if isinstance(num_bytes, bool) or not isinstance(num_bytes, int) or num_bytes <= 0:
        raise ValueError(f"byte count must be a positive integer, got {num_bytes!r}")
    units = ((1024**3, "GiB"), (1024**2, "MiB"), (1024, "KiB"))
    for idx, (unit_bytes, suffix) in enumerate(units):
        if num_bytes >= unit_bytes:
            val = Decimal(num_bytes) / Decimal(unit_bytes)
            if val < Decimal("9.95"):
                rounded = val.quantize(Decimal("0.1"), rounding=ROUND_HALF_UP)
                return f"~{rounded:.1f} {suffix}"
            if idx > 0 and val >= Decimal("995"):
                next_unit, next_suffix = units[idx - 1]
                next_val = (Decimal(num_bytes) / Decimal(next_unit)).quantize(Decimal("0.1"), rounding=ROUND_HALF_UP)
                return f"~{next_val:.1f} {next_suffix}"
            rounded_int = round_two_sig_figs(int(val.quantize(Decimal("1"), rounding=ROUND_HALF_UP)))
            return f"~{rounded_int} {suffix}"
    if num_bytes >= 995:
        return "~1.0 KiB"
    return f"~{round_two_sig_figs(num_bytes)} B"


def _parse_root_module_path(root: Path) -> str:
    go_mod = (Path(root) / "go.mod").read_text(encoding="utf-8")
    match = re.search(r"^\s*module\s+(\S+)", go_mod, re.M)
    if not match:
        raise RuntimeError(f"missing module directive in {root / 'go.mod'}")
    return match.group(1).strip('"')


def _is_regular_file(path: Path) -> bool:
    """Return True if path exists as a regular file without following symlinks."""
    try:
        return stat.S_ISREG(path.lstat().st_mode)
    except OSError:
        return False


def _discover_nested_module_dirs(regular_rel_paths: list[str]) -> set[str]:
    """Find directories below root that contain a regular go.mod file (case-folded)."""
    nested: set[str] = set()
    for rel in regular_rel_paths:
        dir_rel, base = posixpath.split(rel)
        if dir_rel and base.casefold() == "go.mod":
            nested.add(dir_rel)
    return nested


def _in_nested_module(rel: str, nested_dirs: set[str]) -> bool:
    """Return True if rel lies inside any nested module directory."""
    cur = rel
    while True:
        parent, _ = posixpath.split(cur)
        if not parent:
            return False
        if parent in nested_dirs:
            return True
        cur = parent


def _is_vendored_package(rel: str) -> bool:
    """Match Go x/mod/zip.isVendoredPackage for a repo-relative POSIX path."""
    if rel == "vendor/modules.txt":
        return True
    if rel.startswith("vendor/"):
        idx = len("vendor/")
    else:
        pos = rel.find("/vendor/")
        if pos < 0:
            return False
        idx = pos + len("/vendor/")
    return "/" in rel[idx:]


def _list_tracked_repo_files(root: Path, *, runner=subprocess.run) -> list[str]:
    """List Git-tracked repo-relative POSIX paths (or all walked files if no .git exists)."""
    root_resolved = Path(root).resolve()
    if (root_resolved / ".git").exists():
        proc = runner(
            ["git", "-C", str(root_resolved), "ls-files", "--cached", "-z"],
            capture_output=True,
            check=True,
        )
        raw = proc.stdout if isinstance(proc.stdout, str) else proc.stdout.decode("utf-8", errors="surrogateescape")
        return sorted(p for p in raw.split("\x00") if p)
    files: list[str] = []
    for current, dirs, names in os.walk(root_resolved):
        dirs[:] = sorted(d for d in dirs if d not in _VCS_DIRS)
        for name in sorted(names):
            full = Path(current) / name
            files.append(full.relative_to(root_resolved).as_posix())
    return sorted(files)


def measure_module_zip_bytes(root: Path, *, runner=subprocess.run) -> int:
    """Measure the root Go module .zip size using tracked regular files and go.mod boundaries."""
    root_resolved = Path(root).resolve()
    module_path = _parse_root_module_path(root_resolved)
    tracked = _list_tracked_repo_files(root_resolved, runner=runner)

    regular_files: list[tuple[str, Path]] = []
    for rel in tracked:
        parts = PurePosixPath(rel).parts
        if not parts or any(part in _VCS_DIRS for part in parts):
            continue
        full = root_resolved / rel
        if not _is_regular_file(full):
            continue
        regular_files.append((rel, full))

    nested_dirs = _discover_nested_module_dirs([rel for rel, _ in regular_files])

    prefix = f"{module_path}@v0.0.0/"
    buf = io.BytesIO()
    included = 0
    with zipfile.ZipFile(buf, "w") as zf:
        for rel, full in regular_files:
            if _is_vendored_package(rel):
                continue
            if _in_nested_module(rel, nested_dirs):
                continue
            if rel == ".hg_archival.txt":
                continue
            info = zipfile.ZipInfo(prefix + rel, date_time=(1980, 1, 1, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            zf.writestr(info, full.read_bytes(), compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)
            included += 1
    if included == 0:
        raise RuntimeError(f"root module zip under {root_resolved} contained zero files")
    return buf.tell()


def format_mib_delta(cur_bytes: int, prev_bytes: int) -> str:
    """Format a non-negative size delta in MiB from exact byte counts."""
    delta = cur_bytes - prev_bytes
    if delta < 0:
        raise ValueError(f"size tier shrank by {-delta} bytes ({cur_bytes} < {prev_bytes})")
    return f"+{delta / (1024 * 1024):.2f} MiB"


def discover_module_roots(root: Path) -> list[Path]:
    """Find all Go module roots inside root, skipping hidden/testdata/vendor trees."""
    root_resolved = Path(root).resolve()
    modules: list[Path] = []
    for current, dirs, files in os.walk(root_resolved):
        dirs[:] = sorted(
            d for d in dirs
            if d not in _SKIP_WALK_DIRS and d != "testdata" and not d.startswith(".")
        )
        if "go.mod" in files:
            modules.append(Path(current))
    modules.sort(key=lambda p: (len(p.parts), p.as_posix()))
    return modules


def _nearest_owning_module(target: Path, modules: list[Path]) -> Path | None:
    best: Path | None = None
    for mod in modules:
        try:
            target.relative_to(mod)
        except ValueError:
            continue
        if best is None or len(mod.parts) > len(best.parts):
            best = mod
    return best


def list_go_packages(root: Path, subdir: str, *, runner=subprocess.run) -> list[str]:
    """List Go packages under subdir across root and any nested go.mod submodules."""
    root_resolved = Path(root).resolve()
    target = (root_resolved / subdir).resolve()
    if not target.is_dir():
        return []
    modules = discover_module_roots(root_resolved)
    queries: list[tuple[Path, str]] = []
    owner = _nearest_owning_module(target, modules)
    if owner is not None:
        rel = target.relative_to(owner).as_posix()
        pattern = "./..." if rel == "." else f"./{rel}/..."
        queries.append((owner, pattern))
    for mod in modules:
        if mod == target or mod == owner:
            continue
        try:
            mod.relative_to(target)
        except ValueError:
            continue
        queries.append((mod, "./..."))

    env = dict(os.environ, CGO_ENABLED="0", GOWORK="off")
    env.pop("GOFLAGS", None)
    packages: set[str] = set()
    for mod_dir, pattern in queries:
        proc = runner(
            ["go", "list", "-f", "{{.Dir}}", pattern],
            cwd=mod_dir,
            env=env,
            capture_output=True,
            text=True,
            check=True,
        )
        for line in proc.stdout.splitlines():
            line = line.strip()
            if not line:
                continue
            pkg_dir = Path(line).resolve()
            try:
                rel_to_target = pkg_dir.relative_to(target)
            except ValueError:
                continue
            if "testdata" in rel_to_target.parts:
                continue
            packages.add(pkg_dir.relative_to(root_resolved).as_posix())
    return sorted(packages)


def _strip_go_comments_line(line: str) -> str:
    in_str = False
    escaped = False
    for idx, ch in enumerate(line):
        if in_str:
            if escaped:
                escaped = False
            elif ch == "\\":
                escaped = True
            elif ch == '"':
                in_str = False
        else:
            if ch == '"':
                in_str = True
            elif ch == "/" and idx + 1 < len(line) and line[idx + 1] == "/":
                return line[:idx]
    return line


def _read_gallery_string_constants(gallery_dir: Path) -> dict[str, str]:
    constants: dict[str, str] = {}
    for path in sorted(gallery_dir.glob("*.go")):
        if path.name.endswith("_test.go") or "_gen" in path.name:
            continue
        text = path.read_text(encoding="utf-8")
        for match in _CONST_STR_RE.finditer(text):
            constants[match.group(1)] = match.group(2)
    return constants


def parse_gallery_catalog(root: Path) -> dict[str, int]:
    """Parse Gallery partitions, groups, modules, and forms directly from Go sources."""
    gallery_dir = Path(root) / "internal/gallery"
    org_path = gallery_dir / "catalog_organization.go"
    entries_path = gallery_dir / "catalog_entries.go"
    if not org_path.is_file() or not entries_path.is_file():
        raise RuntimeError(f"missing Gallery catalog sources under {gallery_dir}")

    constants = _read_gallery_string_constants(gallery_dir)
    org_text = org_path.read_text(encoding="utf-8")

    part_match = re.search(r"var catalogPartitions = \[\]catalogPartition\{(.*?)\n\}", org_text, re.S)
    if not part_match:
        raise RuntimeError("catalog_organization.go: missing catalogPartitions declaration")
    part_body = part_match.group(1)
    partitions = re.findall(r'\bid:\s*"([^"]+)"', part_body)
    groups: list[str] = []
    for block in re.finditer(r"groups:\s*\[\]string\{(.*?)\}", part_body, re.S):
        groups.extend(re.findall(r'"([^"]+)"', block.group(1)))
    if not partitions or not groups:
        raise RuntimeError("catalog_organization.go: empty catalogPartitions or groups")

    mod_match = re.search(r"var catalogModules = \[\]catalogModule\{(.*?)\n\}", org_text, re.S)
    if not mod_match:
        raise RuntimeError("catalog_organization.go: missing catalogModules declaration")
    mod_body = mod_match.group(1)

    modules = 0
    codes: list[str] = []
    for raw_line in mod_body.splitlines():
        line = _strip_go_comments_line(raw_line).strip()
        if not line.startswith("{"):
            continue
        modules += 1
        fields_match = re.search(r"strings\.Fields\((.*)\)\s*\}", line)
        if not fields_match:
            raise RuntimeError(f"catalog_organization.go: unsupported module entry: {line!r}")
        expr = fields_match.group(1)
        tokens = re.findall(r'"([^"]*)"|([A-Za-z_][A-Za-z0-9_]*)', expr)
        for literal, ident in tokens:
            if literal:
                codes.extend(literal.split())
            elif ident:
                if ident not in constants:
                    raise RuntimeError(f"catalog_organization.go: unresolved form code constant {ident!r}")
                codes.extend(constants[ident].split())

    if len(codes) != len(set(codes)):
        raise RuntimeError("catalog_organization.go: duplicate form codes detected")

    entries_text = entries_path.read_text(encoding="utf-8")
    entries_block = re.search(
        r"var catalogEntries = organizeCatalog\(\[\]\*CatalogEntry\{(.*?)\n\}\)",
        entries_text,
        re.S,
    )
    if not entries_block:
        raise RuntimeError("catalog_entries.go: missing catalogEntries declaration")
    block_text = entries_block.group(1)
    registered = (
        len(re.findall(r"\bcatalogIdentity\(", block_text))
        + len(re.findall(r'^\s*\{ID:\s*"', block_text, re.M))
    )
    if registered != len(codes):
        raise RuntimeError(
            f"Gallery catalog mismatch: catalog_entries.go has {registered} registrations, "
            f"catalog_organization.go lists {len(codes)} form codes"
        )

    return {
        "forms": len(codes),
        "modules": modules,
        "groups": len(groups),
        "partitions": len(partitions),
    }


def count_visual_baselines(root: Path) -> tuple[int, int]:
    """Count visual regression PNG baselines and distinct scenes under tests/visual/testdata."""
    testdata = Path(root) / "tests/visual/testdata"
    if not testdata.is_dir():
        raise RuntimeError(f"missing visual baseline directory: {testdata}")
    pngs = sorted(p.name for p in testdata.iterdir() if p.is_file() and p.suffix == ".png")
    if not pngs:
        raise RuntimeError(f"no visual baseline PNG files found in {testdata}")
    scenes = {re.sub(r"-(?:light|dark|oled)\.png$", "", name) for name in pngs}
    return len(pngs), len(scenes)


def count_architecture_gates(root: Path) -> tuple[int, int]:
    """Count top-level Test* gate functions and gate suites in tests/architecture."""
    arch_dir = Path(root) / "tests/architecture"
    if not arch_dir.is_dir():
        raise RuntimeError(f"missing architecture test directory: {arch_dir}")
    suites = 0
    tests = 0
    for path in sorted(arch_dir.glob("*_test.go")):
        if path.name.endswith("_fixtures_test.go"):
            continue
        count = len(_TEST_FUNC_RE.findall(path.read_text(encoding="utf-8")))
        if count > 0:
            suites += 1
            tests += count
    if suites == 0 or tests == 0:
        raise RuntimeError(f"no architecture gate tests found in {arch_dir}")
    return tests, suites


def verify_representative_benchmarks(root: Path) -> list[str]:
    """Verify every representative benchmark exists in its repository test directory."""
    missing: list[str] = []
    cache: dict[str, set[str]] = {}
    for pkg_dir, bench_name, _ in REPRESENTATIVE_BENCHMARKS:
        found = cache.get(pkg_dir)
        if found is None:
            found = set()
            directory = Path(root) / pkg_dir
            if directory.is_dir():
                for path in sorted(directory.glob("*_test.go")):
                    found.update(_BENCH_FUNC_RE.findall(path.read_text(encoding="utf-8")))
            cache[pkg_dir] = found
        if bench_name not in found:
            missing.append(f"{pkg_dir}: {bench_name}")
    return missing


def collect_structural_metrics(root: Path, *, runner=subprocess.run) -> StructuralMetrics:
    """Collect all exact structural and catalog metrics across all repo modules."""
    go_mod = (Path(root) / "go.mod").read_text(encoding="utf-8")
    go_version, mygo_version = size_gate.parse_go_mod_versions(go_mod)
    ui_pkgs = list_go_packages(root, "ui", runner=runner)
    x_pkgs = list_go_packages(root, "x", runner=runner)
    example_pkgs = list_go_packages(root, "examples", runner=runner)
    app_examples = list_go_packages(root, "examples/apps", runner=runner)
    gallery = parse_gallery_catalog(root)
    visual_baselines, visual_scenes = count_visual_baselines(root)
    arch_gate_tests, arch_gate_suites = count_architecture_gates(root)
    return StructuralMetrics(
        go_version=go_version,
        mygo_version=mygo_version,
        ui_packages=len(ui_pkgs),
        x_packages=len(x_pkgs),
        gallery_forms=gallery["forms"],
        gallery_modules=gallery["modules"],
        gallery_groups=gallery["groups"],
        gallery_partitions=gallery["partitions"],
        example_packages=len(example_pkgs),
        standalone_app_examples=len(app_examples),
        visual_baselines=visual_baselines,
        visual_scenes=visual_scenes,
        arch_gate_tests=arch_gate_tests,
        arch_gate_suites=arch_gate_suites,
    )


def _is_generated_go(text: str) -> bool:
    return bool(_GENERATED_HEADER_RE.search(text[:512]))


def count_code_and_tests(root: Path) -> dict[str, int]:
    """Count hand-authored production LOC, test LOC, and Test* functions across all modules."""
    root_resolved = Path(root).resolve()
    lib_prod_loc = 0
    repo_prod_loc = 0
    test_loc = 0
    test_count = 0

    for top in CODE_ROOT_DIRS:
        base = root_resolved / top
        if not base.is_dir():
            continue
        for current, dirs, files in os.walk(base):
            rel_dir = Path(current).relative_to(root_resolved)
            dirs[:] = sorted(
                d for d in dirs
                if d not in _SKIP_WALK_DIRS and not d.startswith(".")
            )
            in_testdata = "testdata" in rel_dir.parts
            in_private_tests = (
                in_testdata
                and top == "tests"
                and len(rel_dir.parts) >= 4
                and rel_dir.parts[-2:] == ("testdata", "private")
            )
            if in_testdata and not in_private_tests:
                # Allow descending into tests/**/testdata only to reach testdata/private.
                if top == "tests" and rel_dir.parts[-1] == "testdata":
                    dirs[:] = [d for d in dirs if d == "private"]
                else:
                    dirs[:] = []
                continue

            for filename in sorted(files):
                if not filename.endswith(".go"):
                    continue
                path = Path(current) / filename
                text = path.read_text(encoding="utf-8")
                lines = len(text.splitlines())
                if filename.endswith("_test.go"):
                    test_loc += lines
                    test_count += len(_TEST_FUNC_RE.findall(text))
                elif not in_testdata and top != "tests":
                    if _is_generated_go(text):
                        continue
                    repo_prod_loc += lines
                    if (
                        top in ("ui", "x")
                        or (top == "internal" and len(rel_dir.parts) >= 2 and rel_dir.parts[1] in ("uikernel", "uishared"))
                    ):
                        lib_prod_loc += lines

    return {
        "lib_prod_loc": lib_prod_loc,
        "repo_prod_loc": repo_prod_loc,
        "test_loc": test_loc,
        "test_count": test_count,
    }


def resolve_go_target(root: Path, target_rel: str) -> tuple[Path, str]:
    """Locate the owning go.mod directory and relative package target for a repo path."""
    root_resolved = Path(root).resolve()
    target_dir = (root_resolved / target_rel).resolve()
    if not target_dir.is_dir():
        raise RuntimeError(f"Go target directory not found: {target_dir}")
    modules = discover_module_roots(root_resolved)
    owner = _nearest_owning_module(target_dir, modules)
    if owner is None:
        raise RuntimeError(f"no owning go.mod found for {target_rel}")
    rel = target_dir.relative_to(owner).as_posix()
    return owner, "." if rel == "." else f"./{rel}"


def native_build_env(base_env=None) -> dict[str, str]:
    """Construct a clean native desktop Go build environment."""
    env = dict(os.environ if base_env is None else base_env)
    env.pop("GOOS", None)
    env.pop("GOARCH", None)
    env.update(CGO_ENABLED="0", GOWORK="off")
    return env


def host_go_platform(root: Path, *, runner=subprocess.run) -> str:
    """Return host `<GOOS>/<GOARCH>` for native desktop builds."""
    env = native_build_env()
    proc = runner(
        ["go", "env", "GOOS", "GOARCH"],
        cwd=root,
        env=env,
        capture_output=True,
        text=True,
        check=True,
    )
    parts = [ln.strip() for ln in proc.stdout.splitlines() if ln.strip()]
    if len(parts) != 2:
        raise RuntimeError(f"unexpected `go env GOOS GOARCH` output: {proc.stdout!r}")
    return f"{parts[0]}/{parts[1]}"


def build_native_binary(
    target: str,
    output: Path,
    *,
    cwd: Path,
    mode: str = "selective",
    mod_mode: str = "readonly",
    runner=subprocess.run,
) -> int:
    """Compile a native desktop binary using the exact same flags as Wasm builds."""
    env = native_build_env()
    wasm_build.validate_goflags(env)
    flags = wasm_build._wasm_compile_flags(mode=mode, mod_mode=mod_mode)
    args = ["go", "build", *flags, "-o", str(output), str(target)]
    runner(args, cwd=cwd, env=env, check=True)
    return Path(output).stat().st_size


def _measure_external_probe_wasm(
    root: Path,
    name: str,
    source: Path,
    *,
    forbidden_symbols=None,
    runner=subprocess.run,
) -> int:
    """Build one external probe to Wasm and return deterministic gzip-6 bytes."""
    if root == size_gate.ROOT and name in size_gate.PROFILES:
        metrics = size_gate.build_profile(
            name,
            mode="selective",
            repo_root=root,
            runner=runner,
            forbidden_symbols=forbidden_symbols,
        )
        return metrics["gzip6_bytes"]
    with tempfile.TemporaryDirectory(prefix=f"mila-overview-{name}-", dir=os.environ.get("TMPDIR")) as tmp:
        work = Path(tmp)
        target = size_gate.prepare_external_probe_module(work, name, source, repo_root=root)
        wasm = wasm_build.build_wasm(
            target,
            work / f"{name}.wasm",
            cwd=work,
            mode="selective",
            mod_mode="mod",
            runner=runner,
        )
        return wasm_build.measure_wasm(wasm)["gzip6_bytes"]


def _measure_external_probe_native(root: Path, name: str, source: Path, *, runner=subprocess.run) -> int:
    """Build one external probe to a native desktop binary and return raw executable bytes."""
    with tempfile.TemporaryDirectory(prefix=f"mila-overview-native-{name}-", dir=os.environ.get("TMPDIR")) as tmp:
        work = Path(tmp)
        target = size_gate.prepare_external_probe_module(work, name, source, repo_root=root)
        return build_native_binary(
            target,
            work / f"{name}.bin",
            cwd=work,
            mode="selective",
            mod_mode="mod",
            runner=runner,
        )


def measure_size_tiers(root: Path, *, runner=subprocess.run) -> tuple[str, dict[str, TierSize]]:
    """Measure all four size tiers for Wasm (gzip-6) and native desktop using identical flags."""
    root_resolved = Path(root).resolve()
    platform = host_go_platform(root_resolved, runner=runner)
    budget = size_gate.load_budget(root_resolved / "scripts/size_budget.json")
    probe_sources = {
        "probe_empty": root_resolved / PROBE_EMPTY_REL,
        "probe_core": root_resolved / "scripts/testdata/sizeprobe/probe_core/main.go",
        "probe_workspace": root_resolved / "scripts/testdata/sizeprobe/probe_workspace/main.go",
    }

    raw_measurements: dict[str, tuple[int, int]] = {}
    for name in ("probe_empty", "probe_core", "probe_workspace"):
        source = probe_sources[name]
        if not source.is_file():
            raise RuntimeError(f"missing size probe source: {source}")
        forbidden = budget.get("profiles", {}).get(name, {}).get("forbidden_symbols")
        wasm_gzip6 = _measure_external_probe_wasm(
            root_resolved,
            name,
            source,
            forbidden_symbols=forbidden,
            runner=runner,
        )
        native_bytes = _measure_external_probe_native(
            root_resolved,
            name,
            source,
            runner=runner,
        )
        raw_measurements[name] = (wasm_gzip6, native_bytes)

    gallery_cwd, gallery_target = resolve_go_target(root_resolved, "cmd/gallery")
    if root_resolved == size_gate.ROOT and gallery_cwd == root_resolved and gallery_target == "./cmd/gallery":
        gallery_wasm = size_gate.build_profile(
            "gallery",
            mode="selective",
            repo_root=root_resolved,
            runner=runner,
        )["gzip6_bytes"]
    else:
        with tempfile.TemporaryDirectory(prefix="mila-overview-gallery-wasm-", dir=os.environ.get("TMPDIR")) as tmp:
            work = Path(tmp)
            wasm = wasm_build.build_wasm(
                gallery_target,
                work / "gallery.wasm",
                cwd=gallery_cwd,
                mode="selective",
                mod_mode="readonly",
                runner=runner,
            )
            gallery_wasm = wasm_build.measure_wasm(wasm)["gzip6_bytes"]

    with tempfile.TemporaryDirectory(prefix="mila-overview-gallery-native-", dir=os.environ.get("TMPDIR")) as tmp:
        work = Path(tmp)
        gallery_native = build_native_binary(
            gallery_target,
            work / "gallery.bin",
            cwd=gallery_cwd,
            mode="selective",
            mod_mode="readonly",
            runner=runner,
        )
    raw_measurements["gallery"] = (gallery_wasm, gallery_native)

    tiers: dict[str, TierSize] = {}
    prev_wasm: int | None = None
    prev_native: int | None = None
    for key, _, _, _ in SIZE_TIERS:
        wasm_bytes, native_bytes = raw_measurements[key]
        if prev_wasm is None or prev_native is None:
            wasm_delta = "—"
            native_delta = "—"
        else:
            wasm_delta = format_mib_delta(wasm_bytes, prev_wasm)
            native_delta = format_mib_delta(native_bytes, prev_native)
        tiers[key] = TierSize(
            wasm_gzip=size_gate.format_mib(wasm_bytes),
            wasm_delta=wasm_delta,
            native_bin=size_gate.format_mib(native_bytes),
            native_delta=native_delta,
        )
        prev_wasm, prev_native = wasm_bytes, native_bytes

    return platform, tiers


def git_short_head(root: Path, *, runner=subprocess.run) -> str:
    """Return the 7-character lowercase HEAD commit SHA."""
    proc = runner(
        ["git", "-C", str(root), "rev-parse", "--short=7", "HEAD"],
        capture_output=True,
        text=True,
        check=True,
    )
    sha = proc.stdout.strip().lower()
    if not re.fullmatch(r"[0-9a-f]{7,40}", sha):
        raise RuntimeError(f"unexpected git HEAD SHA: {sha!r}")
    return sha


def _parse_mib_value(text: str, *, allow_delta: bool = False) -> float:
    pattern = _DELTA_MIB_RE if allow_delta else _MIB_RE
    match = pattern.fullmatch(text.strip())
    if not match:
        kind = "delta MiB (+X.XX MiB)" if allow_delta else "size MiB (X.XX MiB)"
        raise ValueError(f"invalid {kind} value: {text!r}")
    val = float(match.group("val"))
    if not allow_delta and val <= 0:
        raise ValueError(f"size must be positive: {text!r}")
    return val


def validate_snapshot_metrics(snapshot: SnapshotMetrics) -> None:
    """Validate format, date, commit SHA, rounding, and tier monotonicity/deltas."""
    try:
        datetime.date.fromisoformat(snapshot.snapshot_date)
    except ValueError as error:
        raise ValueError(f"invalid snapshot date {snapshot.snapshot_date!r}: {error}") from error
    if not re.fullmatch(r"[0-9a-f]{7,40}", snapshot.snapshot_commit):
        raise ValueError(f"invalid snapshot commit SHA: {snapshot.snapshot_commit!r}")
    if not re.fullmatch(r"[a-z0-9]+/[a-z0-9]+", snapshot.native_platform):
        raise ValueError(f"invalid native platform: {snapshot.native_platform!r}")
    for field_name in ("lib_prod_loc", "repo_prod_loc", "test_loc", "test_count"):
        value = getattr(snapshot, field_name)
        if not _TWO_SIG_FIG_RE.fullmatch(value):
            raise ValueError(f"{field_name} must use two significant figures (e.g. ~120k), got {value!r}")
    if not _TWO_SIG_FIG_SIZE_RE.fullmatch(snapshot.module_zip_size):
        raise ValueError(
            f"module_zip_size must use two significant figures with a binary unit (e.g. ~8.3 MiB), "
            f"got {snapshot.module_zip_size!r}"
        )

    expected_keys = [key for key, _, _, _ in SIZE_TIERS]
    if list(snapshot.tiers.keys()) != expected_keys:
        raise ValueError(f"size tiers mismatch: expected {expected_keys}, got {list(snapshot.tiers.keys())}")

    prev_wasm: float | None = None
    prev_native: float | None = None
    for idx, key in enumerate(expected_keys):
        row = snapshot.tiers[key]
        wasm_val = _parse_mib_value(row.wasm_gzip)
        native_val = _parse_mib_value(row.native_bin)
        if idx == 0:
            if row.wasm_delta != "—" or row.native_delta != "—":
                raise ValueError(f"{key} baseline deltas must be '—', got {row.wasm_delta!r} / {row.native_delta!r}")
        else:
            assert prev_wasm is not None and prev_native is not None
            wasm_delta = _parse_mib_value(row.wasm_delta, allow_delta=True)
            native_delta = _parse_mib_value(row.native_delta, allow_delta=True)
            if wasm_val < prev_wasm:
                raise ValueError(f"{key} Wasm size ({wasm_val:.2f} MiB) is smaller than previous tier ({prev_wasm:.2f} MiB)")
            if native_val < prev_native:
                raise ValueError(f"{key} native size ({native_val:.2f} MiB) is smaller than previous tier ({prev_native:.2f} MiB)")
            if abs((wasm_val - prev_wasm) - wasm_delta) > _DELTA_TOLERANCE_MIB:
                raise ValueError(
                    f"{key} Wasm delta {row.wasm_delta!r} disagrees with {wasm_val:.2f} - {prev_wasm:.2f}"
                )
            if abs((native_val - prev_native) - native_delta) > _DELTA_TOLERANCE_MIB:
                raise ValueError(
                    f"{key} native delta {row.native_delta!r} disagrees with {native_val:.2f} - {prev_native:.2f}"
                )
        prev_wasm, prev_native = wasm_val, native_val


def parse_overview_snapshot(overview_text: str) -> SnapshotMetrics:
    """Extract and validate snapshot metrics from an existing docs/overview.md."""
    header = _SNAPSHOT_HEADER_RE.search(overview_text)
    if not header:
        raise ValueError("docs/overview.md is missing a valid Metrics snapshot header line")

    def extract_scale_value(row_label: str, suffix: str = "") -> str:
        pattern = re.compile(
            rf"^\|\s*{re.escape(row_label)}\s*\|\s*`([^`]+)`{re.escape(suffix)}\s*\|",
            re.M,
        )
        match = pattern.search(overview_text)
        if not match:
            raise ValueError(f"docs/overview.md is missing scale metric row: {row_label}")
        return match.group(1)

    lib_prod_loc = extract_scale_value("Production Go code (library)", " lines")
    repo_prod_loc = extract_scale_value("Production Go code (repository)", " lines")
    test_loc = extract_scale_value("Test Go code", " lines")
    test_count = extract_scale_value("Go test functions")

    tiers: dict[str, TierSize] = {}
    for key, label, _, _ in SIZE_TIERS:
        row_re = re.compile(
            rf"^\|\s*{re.escape(label)}\s*\|[^|]+\|\s*`([^`]+)`\s*\|\s*([^|\s][^|]*?)\s*\|\s*`([^`]+)`\s*\|\s*([^|\s][^|]*?)\s*\|$",
            re.M,
        )
        match = row_re.search(overview_text)
        if not match:
            raise ValueError(f"docs/overview.md is missing size tier row: {label}")
        wasm_delta = match.group(2).strip().strip("`")
        native_delta = match.group(4).strip().strip("`")
        tiers[key] = TierSize(
            wasm_gzip=match.group(1).strip(),
            wasm_delta=wasm_delta,
            native_bin=match.group(3).strip(),
            native_delta=native_delta,
        )

    zip_match = re.search(
        r"^- \*\*Module download archive \(`\.zip`\)\*\*: `([^`]+)`",
        overview_text,
        re.M,
    )
    if not zip_match:
        raise ValueError("docs/overview.md is missing a valid Module download archive (.zip) size line")
    module_zip_size = zip_match.group(1).strip()

    snapshot = SnapshotMetrics(
        snapshot_date=header.group("date"),
        snapshot_commit=header.group("commit"),
        native_platform=header.group("platform"),
        lib_prod_loc=lib_prod_loc,
        repo_prod_loc=repo_prod_loc,
        test_loc=test_loc,
        test_count=test_count,
        module_zip_size=module_zip_size,
        tiers=tiers,
    )
    validate_snapshot_metrics(snapshot)
    return snapshot


def _format_delta_cell(delta: str) -> str:
    return "—" if delta == "—" else f"`{delta}`"


def render_overview_doc(structural: StructuralMetrics, snapshot: SnapshotMetrics) -> str:
    """Render the full docs/overview.md document."""
    validate_snapshot_metrics(snapshot)
    snap_tag = f"snapshot `{snapshot.snapshot_date}`, commit `{snapshot.snapshot_commit}`"
    sdk_qualifier = "beta SDK" if "-beta" in structural.mygo_version else "SDK"

    tier_rows = []
    for key, label, _, scope_tmpl in SIZE_TIERS:
        tier = snapshot.tiers[key]
        scope = scope_tmpl.format(gallery_forms=structural.gallery_forms)
        tier_rows.append(
            f"| {label} | {scope} | `{tier.wasm_gzip}` | {_format_delta_cell(tier.wasm_delta)} "
            f"| `{tier.native_bin}` | {_format_delta_cell(tier.native_delta)} |"
        )

    bench_rows = [
        f"| `{name}` | `{pkg}` | {desc} |"
        for pkg, name, desc in REPRESENTATIVE_BENCHMARKS
    ]

    lines = [
        "# Repository Overview",
        "",
        "<!-- Generated by scripts/generate-overview.py. Run `python3 scripts/generate-overview.py` to sync structural counts, or `python3 scripts/generate-overview.py --refresh-metrics` to refresh code, test, and binary size measurements. -->",
        "",
        "Mila UI is an open-source native desktop and WebAssembly UI component library for MyGo, designed around caller-owned state, native keyboard and accessibility metadata, and enforced architecture and size gates.",
        "",
        f"Metrics snapshot: `{snapshot.snapshot_date}` (commit `{snapshot.snapshot_commit}`, native target `{snapshot.native_platform}`).",
        "",
        "## Scale and Maturity",
        "",
        "Structural counts (packages, Gallery forms, examples, visual baselines, architecture gates, and toolchain versions) are checked strictly on every gate run. Code line counts, test counts, and binary footprints are refreshed explicitly before releases and reported to two significant figures.",
        "",
        "| Metric | Value | Scope / Source |",
        "| --- | --- | --- |",
        f"| Public `ui/*` packages | `{structural.ui_packages}` | Stable controls, theme tokens, motion, and embedded icons under [`ui/`](../ui) |",
        f"| Experimental `x/*` packages | `{structural.x_packages}` | Experimental domain widgets and workbench shells under [`x/`](../x) |",
        f"| Gallery forms & modules | `{structural.gallery_forms}` forms / `{structural.gallery_modules}` modules | `{structural.gallery_groups}` functional groups across `{structural.gallery_partitions}` partitions in [`internal/gallery/catalog_organization.go`](../internal/gallery/catalog_organization.go) |",
        f"| Example packages | `{structural.example_packages}` (`{structural.standalone_app_examples}` standalone apps) | Compilable component examples and runnable apps under [`examples/`](../examples) |",
        f"| Production Go code (library) | `{snapshot.lib_prod_loc}` lines | Hand-authored non-test `.go` under `ui/`, `x/`, `internal/uikernel/`, and `internal/uishared/` ({snap_tag}) |",
        f"| Production Go code (repository) | `{snapshot.repo_prod_loc}` lines | Hand-authored non-test `.go` across the repository, excluding `// Code generated` files and `testdata/` ({snap_tag}) |",
        f"| Test Go code | `{snapshot.test_loc}` lines | All `*_test.go` files across `ui/`, `x/`, `internal/`, `cmd/`, `examples/`, and `tests/` (including `tests/**/testdata/private`; {snap_tag}) |",
        f"| Go test functions | `{snapshot.test_count}` | Top-level `Test*` functions across all `*_test.go` files under `ui/`, `x/`, `internal/`, `cmd/`, `examples/`, and `tests/` (including `tests/**/testdata/private`; {snap_tag}) |",
        f"| Visual regression baselines | `{structural.visual_baselines}` PNGs (`{structural.visual_scenes}` scenes) | Golden captures across Light, Dark, and OLED Black appearances in [`tests/visual/testdata`](../tests/visual/testdata) |",
        f"| Architecture gates | `{structural.arch_gate_tests}` tests (`{structural.arch_gate_suites}` suites) | Package DAG, API, theme, lifetime, and ratchet contracts in [`tests/architecture`](../tests/architecture) (excluding `*_fixtures_test.go`) |",
        "| Supported platforms | Linux, macOS, Windows, WebAssembly | Native desktop (`CGO_ENABLED=0`) and browser (`GOOS=js GOARCH=wasm`) |",
        f"| Go toolchain minimum | `{structural.go_version}` | Declared in [`go.mod`](../go.mod) |",
        f"| Pinned MyGo SDK | `{structural.mygo_version}` | Direct requirement in [`go.mod`](../go.mod) ({sdk_qualifier}) |",
        "| Stability tiers | Pre-1.0 | Pre-1.0: `ui/*` evolves cautiously with semantic versioning discipline; `x/*` is experimental ([`x/README.md`](../x/README.md)) |",
        "",
        "## Binary and Wasm Footprint",
        "",
        "**You pay only for the packages you import.** Go links only reachable packages and symbols. An application importing core `ui/*` controls does not pay for the code editor, Markdown parser, syntax grammars, charts, `x/*` domain shells, or Gallery demo assets.",
        "",
        f"Both columns below use identical compilation flags (`-trimpath`, `-tags=mygo_noinspector`, `-ldflags=\"-s -w\"`, and the shared selective `-gcflags` policy in [`scripts/wasm_build.py`](../scripts/wasm_build.py)) with `CGO_ENABLED=0` and `GOWORK=off`. Wasm sizes report deterministic gzip-6 compressed bytes; native sizes report the stripped executable on `{snapshot.native_platform}`. Each delta is relative to the preceding tier.",
        "",
        f"| Tier | Scope | Wasm (gzip-6) | Wasm Delta | Native Binary (`{snapshot.native_platform}`) | Native Delta |",
        "| --- | --- | ---: | ---: | ---: | ---: |",
        *tier_rows,
        "",
        f"- **Module download archive (`.zip`)**: `{snapshot.module_zip_size}` — root module archive measured from tracked regular files using deflate level 6 under the Go module zip prefix (`<module>@v0.0.0/`), excluding nested `go.mod` submodule directories, symbolic links, vendored packages, and root `vendor/modules.txt` (reported to two significant figures in binary units). Refreshed atomically with code and binary metrics via `python3 scripts/generate-overview.py --refresh-metrics`.",
        "",
        "### Reproducing size measurements",
        "",
        "```sh",
        "# Check Wasm probe profiles and forbidden-symbol reachability gates",
        "python3 scripts/size_gate.py --profile all",
        "",
        "# Refresh all snapshot metrics (code lines, test counts, Wasm gzip-6, and native desktop sizes)",
        "python3 scripts/generate-overview.py --refresh-metrics",
        "",
        "# Verify document structure and structural counts without recompiling binaries",
        "python3 scripts/generate-overview.py --check",
        "```",
        "",
        "## Quality Signals",
        "",
        "### Automated verification gates",
        "",
        "The repository gate ([`scripts/check.sh`](../scripts/check.sh)) combines fast pre-push verification with a full `official` suite:",
        "",
        "- **Hygiene, locale, and SDK integrity**: Python script unit tests (`scripts/test_*.py`), bilingual terminology and catalog validation (`scripts/check-locales.py`), structural open-source/theme/embed scanning (`scripts/check-hygiene.py --strict`), `gofmt`, and checksum verification of the pinned MyGo SDK (`scripts/check-sdk.py`).",
        "- **Generated asset drift checks**: `scripts/generate-agent-guides.py --check`, `scripts/generate-skill-index.py --check`, `scripts/generate-overview.py --check`, and `scripts/generate-gallery-examples.py --check`.",
        "- **Size and reachability gates**: `scripts/size_gate.py --profile probe` verifies Wasm probe footprints and linker `-dumpdep` reachability so core consumers do not pull in virtualized table, Go parser, or shader-compiler code.",
        "- **Contract and runtime tests**: `go vet`, black-box component suites plus private-overlay tests (`scripts/private_tests.py`), the `tests/architecture` contract and downward-only ratchet suite, `go tool mygo vet .`, and native Gallery compilation. Full `official` mode additionally runs `scripts/check-doc-examples.py`, visual baseline regression (`tests/visual`), sharded Gallery tests, Gallery Wasm build, and Node Wasm tests.",
        "",
        "### Accessibility and localization",
        "",
        "- **Native semantics**: Component tests exercise native accessibility names, roles, values, states, focus order, and keyboard interaction through MyGo's headless `ui.Tester`.",
        "- **Bilingual UI catalogs**: Shared component messages and Gallery copy ship in both `en` and `zh-Hans`, validated against [`scripts/locale_glossary.json`](../scripts/locale_glossary.json).",
        "- **Appearance and motion preferences**: Built-in Light, Dark, and OLED Black modes with High Contrast support and scoped reduced motion via `motion.Reduced()`.",
        "",
        "### Representative performance benchmarks",
        "",
        "Run any benchmark locally with `CGO_ENABLED=0 go test -run=^$ -bench='^<Name>$' -benchmem ./<package>` (or compare Wasm allocations under default vs selective compilation with `python3 scripts/size_gate.py --bench-allocs`):",
        "",
        "| Benchmark | Package | Workload |",
        "| --- | --- | --- |",
        *bench_rows,
        "",
        "### Known limitations",
        "",
        f"- **MyGo SDK is still in beta**: Mila UI currently targets `github.com/egoist/mygo {structural.mygo_version}`; upstream pre-1.0 SDK revisions may require coordinated updates.",
        "- **Pre-1.0 API stability**: Prior to `1.0`, exported APIs may still adjust; `ui/*` follows careful semantic evolution, while `x/*` packages are experimental ([`x/README.md`](../x/README.md)).",
        "- **Web screen-reader limitation**: The pinned MyGo Web backend renders to a canvas and leaves `UpdateAccessibility` unimplemented ([Web accessibility support](architecture/publish-web.md#web-accessibility-support)). Applications requiring browser screen-reader access need an accessible host interface.",
        "- **Desktop assistive technology validation**: Automated checks verify the native semantic tree and keyboard behavior via `ui.Tester`, not live OS screen-reader bridges; validate assistive technology behavior on each target desktop platform.",
        "- **Linux-oriented check wrappers**: `scripts/build_job.py` and `scripts/check.sh` target Linux development hosts; on macOS and Windows, run standard `CGO_ENABLED=0 go test` and `go build` commands directly.",
        "",
        "## Entry Points for AI Agents",
        "",
        "| Entry Point | Location / Command | Best Used For |",
        "| --- | --- | --- |",
        "| **Mila UI Skill** | [`.agents/skills/mila-ui/SKILL.md`](../.agents/skills/mila-ui/SKILL.md) | Choosing controls from decision trees, applying five-channel API and theme rules, and loading per-component guides progressively. |",
        "| **Local MCP Server** | `go run ./cmd/mila-ui-mcp` ([`cmd/mila-ui-mcp`](../cmd/mila-ui-mcp)) | Querying live exported Go APIs (`get_component_api`), component guides (`get_component_guide`), theme tokens (`list_theme_tokens`), and Gallery snippets (`get_component_example`) with only the Go standard library. |",
        "| **Catalog Index** | [`.agents/skills/mila-ui/references/catalog-index.md`](../.agents/skills/mila-ui/references/catalog-index.md) | Scanning every public `ui/*` and `x/*` package, key exported symbols, Gallery form code ranges, and guide paths in a single generated table. |",
        "| **Gallery Form Codes** | [Live Gallery](https://ui.withmila.dev/) (`#components/<Code>`) or `CGO_ENABLED=0 go run ./cmd/gallery` | Jumping straight to an interactive variant by stable form code (for example `Button-01` or `ShellLayout-01`), searching pasted codes/links in Gallery or `⌘K`/`Ctrl+K`, or resolving codes via MCP `search_components`. |",
        "",
    ]
    return "\n".join(lines)


def render_readme_overview(structural: StructuralMetrics, snapshot: SnapshotMetrics) -> str:
    """Render the auto-generated overview block embedded near the top of README.md."""
    validate_snapshot_metrics(snapshot)
    empty = snapshot.tiers["probe_empty"]
    core = snapshot.tiers["probe_core"]
    ws = snapshot.tiers["probe_workspace"]
    gallery = snapshot.tiers["gallery"]

    lines = [
        README_START_MARKER,
        "## Repository Overview",
        "",
        "<!-- Generated by scripts/generate-overview.py. Do not edit between overview markers manually. -->",
        "",
        f"Snapshot: {snapshot.snapshot_date} ({snapshot.native_platform}). See [docs/overview.md](docs/overview.md) for methodology, quality gates, benchmarks, and limitations.",
        "",
        f"- **Scale**: {structural.ui_packages} `ui/*` packages, {structural.x_packages} experimental `x/*` packages, {structural.gallery_forms} Gallery forms, {snapshot.lib_prod_loc} lines of library Go, {snapshot.test_count} tests.",
        f"- **Footprint**: pay only for what you import (root module zip: {snapshot.module_zip_size}).",
        "",
        f"| Tier | Wasm (gzip-6) | Native ({snapshot.native_platform}) |",
        "| --- | ---: | ---: |",
        f"| Empty MyGo app | {empty.wasm_gzip} | {empty.native_bin} |",
        f"| Everyday app | {core.wasm_gzip} | {core.native_bin} |",
        f"| Workbench app | {ws.wasm_gzip} | {ws.native_bin} |",
        f"| Component Gallery (demo only) | {gallery.wasm_gzip} | {gallery.native_bin} |",
        "",
        f"- **Toolchain & stability**: Go {structural.go_version}+, pinned MyGo {structural.mygo_version}. Pre-1.0: `ui/*` evolves cautiously; `x/*` is experimental.",
        "- **For AI agents**: [Mila UI Skill](.agents/skills/mila-ui/SKILL.md), [Catalog Index](.agents/skills/mila-ui/references/catalog-index.md), local MCP (`go run ./cmd/mila-ui-mcp`), Gallery form codes (`#components/<Code>`).",
        README_END_MARKER,
    ]
    return "\n".join(lines)


def update_readme_marked_section(readme_text: str, block: str) -> str:
    """Replace the unique marker-delimited overview section inside README.md."""
    start_count = readme_text.count(README_START_MARKER)
    end_count = readme_text.count(README_END_MARKER)
    if start_count != 1 or end_count != 1:
        raise ValueError(
            f"README.md must contain exactly one {README_START_MARKER!r} and one {README_END_MARKER!r} "
            f"(found {start_count} start, {end_count} end)"
        )
    start_idx = readme_text.index(README_START_MARKER)
    end_idx = readme_text.index(README_END_MARKER)
    if end_idx < start_idx:
        raise ValueError("README.md overview end marker appears before start marker")
    end_idx += len(README_END_MARKER)
    return readme_text[:start_idx] + block + readme_text[end_idx:]


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument(
        "--check",
        action="store_true",
        help="verify docs/overview.md and README.md structure, snapshot formats, and structural counts without rebuilding binaries",
    )
    mode.add_argument(
        "--refresh-metrics",
        action="store_true",
        help="atomically re-measure code/test counts and all four Wasm and native binary size tiers, then update docs/overview.md and README.md",
    )
    parser.add_argument(
        "--root",
        type=Path,
        default=ROOT,
        help="repository root path (default: current checkout)",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="print collected structural and snapshot metrics as JSON",
    )
    return parser.parse_args(argv)


def _today_iso() -> str:
    return datetime.date.today().isoformat()


def run(
    root: Path,
    *,
    check: bool = False,
    refresh_metrics: bool = False,
    runner=subprocess.run,
    date_provider=_today_iso,
) -> tuple[int, dict]:
    """Execute generation or verification and return (exit_code, metrics_payload)."""
    root_resolved = Path(root).resolve()
    overview_path = root_resolved / OVERVIEW_REL
    readme_path = root_resolved / README_REL

    missing_benchmarks = verify_representative_benchmarks(root_resolved)
    if missing_benchmarks:
        raise RuntimeError(
            "representative benchmark(s) missing from repository: " + ", ".join(missing_benchmarks)
        )

    structural = collect_structural_metrics(root_resolved, runner=runner)

    existing_snapshot: SnapshotMetrics | None = None
    if overview_path.is_file() and (check or not refresh_metrics):
        existing_snapshot = parse_overview_snapshot(overview_path.read_text(encoding="utf-8"))

    if refresh_metrics:
        counts = count_code_and_tests(root_resolved)
        platform, tiers = measure_size_tiers(root_resolved, runner=runner)
        module_zip_bytes = measure_module_zip_bytes(root_resolved, runner=runner)
        snapshot = SnapshotMetrics(
            snapshot_date=date_provider(),
            snapshot_commit=git_short_head(root_resolved, runner=runner),
            native_platform=platform,
            lib_prod_loc=format_two_sig_figs(counts["lib_prod_loc"]),
            repo_prod_loc=format_two_sig_figs(counts["repo_prod_loc"]),
            test_loc=format_two_sig_figs(counts["test_loc"]),
            test_count=format_two_sig_figs(counts["test_count"]),
            module_zip_size=format_two_sig_figs_bytes(module_zip_bytes),
            tiers=tiers,
        )
    else:
        if existing_snapshot is None:
            raise RuntimeError(
                f"{OVERVIEW_REL} is missing. Run `python3 scripts/generate-overview.py --refresh-metrics`."
            )
        snapshot = existing_snapshot

    expected_overview = render_overview_doc(structural, snapshot)
    if not readme_path.is_file():
        raise RuntimeError(f"missing {README_REL}")
    readme_text = readme_path.read_text(encoding="utf-8")
    expected_readme = update_readme_marked_section(
        readme_text,
        render_readme_overview(structural, snapshot),
    )

    payload = {
        "structural": structural.__dict__,
        "snapshot": {
            "snapshot_date": snapshot.snapshot_date,
            "snapshot_commit": snapshot.snapshot_commit,
            "native_platform": snapshot.native_platform,
            "lib_prod_loc": snapshot.lib_prod_loc,
            "repo_prod_loc": snapshot.repo_prod_loc,
            "test_loc": snapshot.test_loc,
            "test_count": snapshot.test_count,
            "module_zip_size": snapshot.module_zip_size,
            "tiers": {k: v.__dict__ for k, v in snapshot.tiers.items()},
        },
    }

    if check:
        problems: list[str] = []
        if not overview_path.is_file() or overview_path.read_text(encoding="utf-8") != expected_overview:
            problems.append(f"{OVERVIEW_REL} is out of date")
        if readme_text != expected_readme:
            problems.append(f"{README_REL} overview section is out of date")
        if problems:
            print(
                "; ".join(problems) + ". Run `python3 scripts/generate-overview.py`.",
                file=sys.stderr,
            )
            return 1, payload
        return 0, payload

    overview_path.parent.mkdir(parents=True, exist_ok=True)
    overview_path.write_text(expected_overview, encoding="utf-8")
    readme_path.write_text(expected_readme, encoding="utf-8")
    return 0, payload


def main(argv=None) -> int:
    args = parse_args(argv)
    if args.refresh_metrics:
        owned = wasm_build.ensure_build_job(__file__, argv)
        if owned is not None:
            return owned
    code, payload = run(
        args.root,
        check=args.check,
        refresh_metrics=args.refresh_metrics,
    )
    if args.json:
        print(json.dumps(payload, indent=2))
    return code


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        print(str(error), file=sys.stderr)
        sys.exit(1)
