#!/usr/bin/env python3
"""Structural open-source, theme-boundary, and embedded-asset hygiene scanner."""

import argparse
from collections import defaultdict
import glob
import hashlib
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import subprocess
import sys

sys.dont_write_bytecode = True

ROOT = Path(__file__).resolve().parents[1]

LARGE_ASSET_THRESHOLD = 64 * 1024
ASSET_EXTENSIONS = frozenset({
    ".bin", ".br", ".gif", ".gz", ".jpeg", ".jpg", ".otf",
    ".pdf", ".png", ".svg", ".ttf", ".wasm", ".webp", ".woff", ".woff2", ".zip",
})
TEXT_EXTENSIONS = frozenset({
    ".go", ".md", ".py", ".sh", ".js", ".ts", ".json", ".yaml", ".yml", ".toml", ".txt", ".html", ".css",
})

# Purely structural patterns: zero literal blacklists or host-specific identifiers.
HOST_PATH_RE = re.compile(
    r"(?:/home/[A-Za-z0-9._-]+/|/Users/[A-Za-z0-9._-]+/|[A-Za-z]:\\Users\\[A-Za-z0-9._-]+\\)"
)

PRESET_BRANCH_PATTERNS = (
    ("preset equality comparison", re.compile(r"\.Preset\s*[!=]=\s*")),
    ("preset switch statement", re.compile(r"\bswitch\s+(?:[A-Za-z_][A-Za-z0-9_]*\.)?[Pp]reset\b")),
    ("preset string comparison", re.compile(r"\b[Pp]reset\s*[!=]=\s*\"")),
    ("PresetID literal conversion", re.compile(r"\bPresetID\s*\(\s*\"")),
    ("Preset constant branch", re.compile(r"(?:[!=]=|\bcase)\s+(?:theme\.)?Preset[A-Z][A-Za-z0-9_]*\b")),
)

TRACKING_LEAK_PATTERNS = (
    ("internal branch reference", re.compile(r"\b(?:[A-Z][a-z]+/)?rescue\d+\b")),
    ("internal scan-slice reference", re.compile(r"\b(?:(?:slice|scan)\s+)?S(?:0[1-9]|1[0-9])\b|\bS\d{2}\.md\b")),
    ("internal wave label", re.compile(r"\b(?:Wave\s+\d+[a-z]?|W\d+[a-z])\b")),
    ("internal ticket/scheme label", re.compile(r"\b[PC]\d+\s+#\d+\b|\bScheme\s+[A-Z]\b")),
)

FORBIDDEN_BUILD_TAG_RE = re.compile(r"^\s*//go:build\s+.*\b(debug|local|private|wip)\b")
GO_EMBED_RE = re.compile(r"^\s*//go:embed\s+(.+)$")


def list_repo_files(root):
    """Return tracked + non-ignored repo-relative POSIX paths."""
    git_dir = root / ".git"
    if git_dir.exists():
        proc = subprocess.run(
            ["git", "-C", str(root), "ls-files", "--cached", "--others", "--exclude-standard", "-z"],
            capture_output=True,
            check=True,
        )
        raw = proc.stdout.decode("utf-8", errors="surrogateescape")
        return sorted(p for p in raw.split("\x00") if p and (root / p).is_file())
    files = []
    for path in sorted(root.rglob("*")):
        if path.is_file() and ".git" not in path.parts:
            files.append(path.relative_to(root).as_posix())
    return files


def is_test_fixture(rel_path):
    parts = Path(rel_path).parts
    name = Path(rel_path).name
    if "testdata" in parts:
        return True
    if name.endswith("_test.go") or (name.startswith("test_") and name.endswith(".py")):
        return True
    return False


def lex_go_lines(text, *, mask_literals=False):
    """Yield (line_no, code_text, comments) for Go source using a single-pass lexer.

    Accurately handles interpreted strings ("..."), raw multi-line strings (`...`),
    rune literals ('...'), line comments (//...), and multi-line block comments
    (/*...*/), so comment tokens inside literals do not corrupt comment parsing
    and block comments never leak into code_text. When mask_literals is True,
    string/rune/raw literal delimiters are preserved while their interior content
    is omitted so code regexes never match literal text.
    """
    state = "code"  # "code", "string", "rune", "raw", "block_comment"
    escaped = False
    lineno = 1
    code_buf = []
    comment_buf = []
    comments = []
    i = 0
    n = len(text)

    def flush_line():
        nonlocal lineno
        if state == "block_comment" and comment_buf:
            comments.append("".join(comment_buf))
            comment_buf.clear()
        yield_item = (lineno, "".join(code_buf), list(comments))
        code_buf.clear()
        comments.clear()
        lineno += 1
        return yield_item

    while i < n:
        ch = text[i]
        if ch == "\r":
            i += 1
            continue
        if state == "code":
            if ch == "\n":
                yield flush_line()
                i += 1
            elif ch == '"':
                state = "string"
                escaped = False
                code_buf.append(ch)
                i += 1
            elif ch == "'":
                state = "rune"
                escaped = False
                code_buf.append(ch)
                i += 1
            elif ch == "`":
                state = "raw"
                code_buf.append(ch)
                i += 1
            elif ch == "/" and i + 1 < n and text[i + 1] == "/":
                end = text.find("\n", i)
                if end < 0:
                    end = n
                comments.append(text[i:end].rstrip("\r"))
                i = end
            elif ch == "/" and i + 1 < n and text[i + 1] == "*":
                state = "block_comment"
                comment_buf.append("/*")
                i += 2
            else:
                code_buf.append(ch)
                i += 1
        elif state == "string":
            if ch == "\n":
                state = "code"
                escaped = False
                yield flush_line()
                i += 1
            else:
                if escaped:
                    escaped = False
                    if not mask_literals:
                        code_buf.append(ch)
                elif ch == "\\":
                    escaped = True
                    if not mask_literals:
                        code_buf.append(ch)
                elif ch == '"':
                    code_buf.append(ch)
                    state = "code"
                elif not mask_literals:
                    code_buf.append(ch)
                i += 1
        elif state == "rune":
            if ch == "\n":
                state = "code"
                escaped = False
                yield flush_line()
                i += 1
            else:
                if escaped:
                    escaped = False
                    if not mask_literals:
                        code_buf.append(ch)
                elif ch == "\\":
                    escaped = True
                    if not mask_literals:
                        code_buf.append(ch)
                elif ch == "'":
                    code_buf.append(ch)
                    state = "code"
                elif not mask_literals:
                    code_buf.append(ch)
                i += 1
        elif state == "raw":
            if ch == "\n":
                yield flush_line()
                i += 1
            else:
                if ch == "`":
                    code_buf.append(ch)
                    state = "code"
                elif not mask_literals:
                    code_buf.append(ch)
                i += 1
        elif state == "block_comment":
            if ch == "\n":
                yield flush_line()
                i += 1
            elif ch == "*" and i + 1 < n and text[i + 1] == "/":
                comment_buf.append("*/")
                comments.append("".join(comment_buf))
                comment_buf.clear()
                # Preserve token separation when a block comment splits two tokens.
                code_buf.append(" ")
                state = "code"
                i += 2
            else:
                comment_buf.append(ch)
                i += 1

    if code_buf or comment_buf or comments:
        yield flush_line()


def strip_go_line_comment(line):
    """Return (code_part, comment_part) for a single Go source line."""
    for _, code, comments in lex_go_lines(line):
        return code, " ".join(comments)
    return line, ""


def iter_go_comments(text):
    """Yield (line_no, comment_text) for Go line and block comments."""
    for lineno, _, comments in lex_go_lines(text):
        for comment in comments:
            yield lineno, comment


def scan_host_paths(root, rel_paths):
    findings = []
    for rel in rel_paths:
        if rel.startswith("licenses/") or is_test_fixture(rel):
            continue
        if Path(rel).suffix.lower() not in TEXT_EXTENSIONS:
            continue
        try:
            text = (root / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue
        for lineno, line in enumerate(text.splitlines(), 1):
            match = HOST_PATH_RE.search(line)
            if match:
                findings.append({
                    "rule": "absolute_host_path",
                    "severity": "error",
                    "path": rel,
                    "line": lineno,
                    "message": f"leaked absolute host path prefix {match.group(0)!r}",
                    "snippet": line.strip()[:160],
                })
    return findings


def scan_preset_branching(root, rel_paths):
    findings = []
    for rel in rel_paths:
        if not rel.endswith(".go") or rel.endswith("_test.go"):
            continue
        if not (
            rel.startswith("ui/")
            or rel.startswith("x/")
            or rel.startswith("internal/uikernel/")
            or rel.startswith("internal/uishared/")
        ):
            continue
        if rel.startswith("ui/theme/"):
            continue
        try:
            text = (root / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue
        for lineno, code, _ in lex_go_lines(text, mask_literals=True):
            if not code.strip():
                continue
            for label, pattern in PRESET_BRANCH_PATTERNS:
                if pattern.search(code):
                    findings.append({
                        "rule": "preset_branching",
                        "severity": "error",
                        "path": rel,
                        "line": lineno,
                        "message": f"theme preset branching ({label}) outside ui/theme/",
                        "snippet": code.strip()[:160],
                    })
                    break
    return findings


def resolve_embed_patterns(root, go_rel, raw_patterns):
    """Expand a //go:embed directive's patterns to repo-relative file paths."""
    base_dir = (root / go_rel).parent
    matched = []
    # Respect simple quoted or whitespace-separated go:embed tokens.
    tokens = re.findall(r'"([^"]+)"|`([^`]+)`|(\S+)', raw_patterns)
    for parts in tokens:
        pattern = next(p for p in parts if p)
        if pattern.startswith("all:"):
            pattern = pattern[4:]
        abs_pattern = str(base_dir / pattern)
        for hit in sorted(glob.glob(abs_pattern, recursive=False)):
            hit_path = Path(hit)
            if hit_path.is_file():
                matched.append(hit_path.relative_to(root).as_posix())
            elif hit_path.is_dir():
                for child in sorted(hit_path.rglob("*")):
                    if child.is_file():
                        matched.append(child.relative_to(root).as_posix())
    return matched


def collect_manifest_owned_assets(root, rel_paths):
    """Collect asset paths explicitly listed in manifest.json files."""
    owned = set()
    for rel in rel_paths:
        if Path(rel).name != "manifest.json":
            continue
        try:
            data = json.loads((root / rel).read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        base_dir = (root / rel).parent
        items = data if isinstance(data, list) else (data.get("assets", []) if isinstance(data, dict) else [])
        for item in items:
            if not isinstance(item, dict):
                continue
            file_name = item.get("file")
            if not isinstance(file_name, str) or not file_name:
                continue
            for candidate in (base_dir / file_name, base_dir / "assets" / file_name):
                if candidate.is_file():
                    owned.add(candidate.relative_to(root).as_posix())
    return owned


_MD_FENCE_RE = re.compile(
    r"^[ ]{0,3}(?:(`{3,})[^`\n]*\n.*?(?:^[ ]{0,3}\1`*[ \t]*$|\Z)"
    r"|(~{3,})[^\n]*\n.*?(?:^[ ]{0,3}\2~*[ \t]*$|\Z))",
    re.M | re.S,
)
_MD_INLINE_CODE_RE = re.compile(r"(`+)(?:(?!\1).)*?\1", re.S)
_HTML_COMMENT_RE = re.compile(r"<!--.*?-->", re.S)
_MD_INLINE_LINK_RE = re.compile(r"!?\[[^\[\]\n]*\]\(([^)\s]+)(?:\s+(?:\"[^\"]*\"|'[^']*'))?\)")


class _ImageTagParser(HTMLParser):
    CDATA_CONTENT_ELEMENTS = ()

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.sources = set()

    def handle_starttag(self, tag, attrs):
        if tag.lower() not in ("img", "source"):
            return
        for name, value in attrs:
            if not value:
                continue
            key = name.lower()
            if key == "src":
                self.sources.add(value.strip())
            elif key == "srcset":
                for part in value.split(","):
                    token = part.strip().split()[0] if part.strip() else ""
                    if token:
                        self.sources.add(token)

    handle_startendtag = handle_starttag


def collect_readme_referenced_assets(root, rel_paths):
    """Collect .github/assets/ files explicitly referenced by README.md."""
    owned = set()
    if "README.md" not in rel_paths:
        return owned
    try:
        text = (root / "README.md").read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError):
        return owned
    cleaned = _MD_FENCE_RE.sub("", text)
    cleaned = _MD_INLINE_CODE_RE.sub("", cleaned)
    cleaned = _HTML_COMMENT_RE.sub("", cleaned)
    parser = _ImageTagParser()
    parser.feed(cleaned)
    parser.close()
    candidates = set(parser.sources)
    for match in _MD_INLINE_LINK_RE.finditer(cleaned):
        candidates.add(match.group(1))
    root_resolved = root.resolve()
    for raw in candidates:
        if "://" in raw or raw.startswith("#"):
            continue
        clean = raw.split("#", 1)[0].split("?", 1)[0]
        while clean.startswith("./"):
            clean = clean[2:]
        if not clean.startswith(".github/assets/"):
            continue
        candidate = (root / clean).resolve()
        try:
            rel = candidate.relative_to(root_resolved).as_posix()
        except ValueError:
            continue
        if rel.startswith(".github/assets/") and candidate.is_file():
            owned.add(rel)
    return owned


def scan_embeds_and_assets(root, rel_paths):
    findings = []
    embedded_files = {}  # asset_rel -> list of (go_rel, lineno)
    for rel in rel_paths:
        if not rel.endswith(".go") or is_test_fixture(rel):
            continue
        try:
            text = (root / rel).read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue
        for lineno, line in enumerate(text.splitlines(), 1):
            match = GO_EMBED_RE.match(line)
            if not match:
                continue
            for asset_rel in resolve_embed_patterns(root, rel, match.group(1)):
                embedded_files.setdefault(asset_rel, []).append((rel, lineno))

    by_digest = defaultdict(list)
    for asset_rel in sorted(embedded_files):
        asset_path = root / asset_rel
        try:
            data = asset_path.read_bytes()
        except OSError:
            continue
        if not data:
            continue
        digest = hashlib.sha256(data).hexdigest()
        by_digest[digest].append(asset_rel)

    for digest, paths in sorted(by_digest.items()):
        if len(paths) < 2:
            continue
        primary = paths[0]
        for dup in paths[1:]:
            owner_go, owner_line = embedded_files[dup][0]
            findings.append({
                "rule": "duplicate_embed_payload",
                "severity": "error",
                "path": dup,
                "line": owner_line,
                "message": f"duplicate //go:embed payload (sha256:{digest[:12]}) matches {primary} (embedded by {owner_go})",
                "snippet": dup,
            })

    manifest_owned = collect_manifest_owned_assets(root, rel_paths)
    readme_owned = collect_readme_referenced_assets(root, rel_paths)
    for rel in rel_paths:
        if rel.startswith("licenses/") or is_test_fixture(rel):
            continue
        if Path(rel).suffix.lower() not in ASSET_EXTENSIONS:
            continue
        if rel in embedded_files or rel in manifest_owned or rel in readme_owned:
            continue
        # Icon source SVGs are inputs to cmd/icon-gen rather than //go:embed assets.
        if rel.startswith("ui/icons/") and "/svg/" in ("/" + rel):
            continue
        try:
            size = (root / rel).stat().st_size
        except OSError:
            continue
        if size >= LARGE_ASSET_THRESHOLD:
            findings.append({
                "rule": "orphaned_large_asset",
                "severity": "warning",
                "path": rel,
                "line": 1,
                "message": f"unowned large non-code asset ({size} bytes) not referenced by //go:embed or manifest.json",
                "snippet": rel,
            })
    return findings


def scan_tracking_and_build_tags(root, rel_paths):
    findings = []
    synthetic_self = frozenset({
        "scripts/check-hygiene.py",
        "scripts/test_check_hygiene.py",
    })
    for rel in rel_paths:
        if rel.startswith("licenses/") or rel in synthetic_self or "testdata" in Path(rel).parts:
            continue
        suffix = Path(rel).suffix.lower()
        if suffix == ".go":
            try:
                text = (root / rel).read_text(encoding="utf-8")
            except (OSError, UnicodeDecodeError):
                continue
            for lineno, line in enumerate(text.splitlines(), 1):
                match = FORBIDDEN_BUILD_TAG_RE.match(line)
                if match:
                    findings.append({
                        "rule": "forbidden_build_tag",
                        "severity": "error",
                        "path": rel,
                        "line": lineno,
                        "message": f"forbidden build tag {match.group(1)!r}",
                        "snippet": line.strip()[:160],
                    })
            for lineno, comment in iter_go_comments(text):
                for label, pattern in TRACKING_LEAK_PATTERNS:
                    match = pattern.search(comment)
                    if match:
                        findings.append({
                            "rule": "internal_tracking_leak",
                            "severity": "error",
                            "path": rel,
                            "line": lineno,
                            "message": f"{label} {match.group(0)!r} in Go comment",
                            "snippet": comment.strip()[:160],
                        })
                        break
        elif suffix == ".py":
            try:
                text = (root / rel).read_text(encoding="utf-8")
            except (OSError, UnicodeDecodeError):
                continue
            for lineno, line in enumerate(text.splitlines(), 1):
                for label, pattern in TRACKING_LEAK_PATTERNS:
                    match = pattern.search(line)
                    if match:
                        findings.append({
                            "rule": "internal_tracking_leak",
                            "severity": "error",
                            "path": rel,
                            "line": lineno,
                            "message": f"{label} {match.group(0)!r} in Python script",
                            "snippet": line.strip()[:160],
                        })
                        break
        elif suffix == ".md" and (
            rel in ("README.md", "CONTRIBUTING.md")
            or rel.startswith("docs/")
            or rel.startswith(".agents/")
        ):
            try:
                text = (root / rel).read_text(encoding="utf-8")
            except (OSError, UnicodeDecodeError):
                continue
            for lineno, line in enumerate(text.splitlines(), 1):
                for label, pattern in TRACKING_LEAK_PATTERNS:
                    match = pattern.search(line)
                    if match:
                        findings.append({
                            "rule": "internal_tracking_leak",
                            "severity": "error",
                            "path": rel,
                            "line": lineno,
                            "message": f"{label} {match.group(0)!r} in public documentation",
                            "snippet": line.strip()[:160],
                        })
                        break
    return findings


def scan_repository(root=ROOT):
    root = Path(root).resolve()
    rel_paths = list_repo_files(root)
    findings = []
    findings.extend(scan_host_paths(root, rel_paths))
    findings.extend(scan_preset_branching(root, rel_paths))
    findings.extend(scan_embeds_and_assets(root, rel_paths))
    findings.extend(scan_tracking_and_build_tags(root, rel_paths))
    findings.sort(key=lambda item: (item["rule"], item["path"], item["line"]))
    summary = defaultdict(int)
    for item in findings:
        summary[item["rule"]] += 1
    return {
        "files_scanned": len(rel_paths),
        "finding_count": len(findings),
        "ok": len(findings) == 0,
        "summary": dict(sorted(summary.items())),
        "findings": findings,
    }


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=ROOT, help="repository root to scan")
    parser.add_argument("--json", action="store_true", help="emit structured JSON output")
    parser.add_argument(
        "--strict",
        action="store_true",
        help="exit with code 1 if any hygiene finding is reported",
    )
    return parser.parse_args(argv)


def main(argv=None):
    args = parse_args(argv)
    report = scan_repository(args.root)
    if args.json:
        print(json.dumps(report, indent=2))
    else:
        print(
            f"Scanned {report['files_scanned']} files: {report['finding_count']} finding(s)"
        )
        for item in report["findings"]:
            print(
                f"[{item['severity']}] {item['rule']} {item['path']}:{item['line']}: {item['message']}"
            )
    if args.strict and report["finding_count"] > 0:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
