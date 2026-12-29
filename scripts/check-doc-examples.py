#!/usr/bin/env python3
"""Compile complete Go fences, standalone app examples, and static doc contracts."""

import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from build_job import active_job, run_owned


ROOT = Path(__file__).resolve().parents[1]

_GO_FENCE_RE = re.compile(r"^```go[^\n]*\n(.*?)^```\s*$", re.M | re.S)
_ANY_FENCE_RE = re.compile(r"^```.*?^```\s*$", re.M | re.S)
_PACKAGE_RE = re.compile(r"^package\s+\w+", re.M)
_IMPORT_LINE_RE = re.compile(r'^\s*(?:([A-Za-z_]\w*)\s+)?"([^"]+)"', re.M)
_SELECTOR_RE = re.compile(r"(?<![A-Za-z0-9_.])([a-z][a-z0-9_]*)\.([A-Z][A-Za-z0-9_]*)")
_CROSS_PKG_RE = re.compile(r"`((?:ui|x)/[a-z0-9]+)`\s*\(([^)\n]+)\)")
_INLINE_SPAN_RE = re.compile(r"`([^`\n]+)`")
_UNQUAL_MEMBER_RE = re.compile(r"(?<![A-Za-z0-9_.])([A-Z][A-Za-z0-9_]*)\.([A-Z][A-Za-z0-9_]*)")
_FIELD_VALUE_RE = re.compile(r"\b([A-Z][A-Za-z0-9_]*)\s*:\s*([^,;)}]+)")
_FUNC_FIELD_RE = re.compile(r"^(?:func\s*\(|prop\.(?:Bool|Text|Int|Float32|Float64)\b)")
_STATIC_RHS_RE = re.compile(
    r'^(?:true|false|\[\][A-Za-z0-9_.*]+|"[^"]*"|\d+(?:\.\d+)?|&\s*[A-Za-z0-9_.]+\{'
    r"|(?:s|style)\.Palette\.[A-Za-z0-9_.]+|(?:s|style)\.Hex\(|theme\.TintPercent\()"
)
_GO_TOKEN_RE = re.compile(r'"(?:\\.|[^"\\])*"|`[^`]*`|//[^\n]*|/\*.*?\*/', re.S)
_STRUCT_LIT_RE = re.compile(r"(?<![A-Za-z0-9_.])([a-z][a-z0-9_]*)\.([A-Z]\w*)\s*\{")
_STRING_VALUE_READER_RE = re.compile(r"\bui\.StringValue\b[^.\n]*\bui\.Reader\[string\]")
_GET_METHOD_HINT_RE = re.compile(r"(?:\.Get\b|\bGet\s+method\b)")


def _index_public_packages(root: Path):
    pkg_exports = {}
    pkg_rel_exports = {}
    pkg_by_name = {}
    pkg_struct_fields = {}
    pkg_struct_embeds = {}
    pkg_type_methods = {}
    pkg_type_aliases = {}

    for base in ("ui", "x"):
        base_dir = root / base
        if not base_dir.is_dir():
            continue
        for pdir in sorted(p for p in base_dir.iterdir() if p.is_dir()):
            rel = f"{base}/{pdir.name}"
            go_files = [f for f in sorted(pdir.glob("*.go")) if not f.name.endswith("_test.go")]
            if not go_files:
                continue
            pkg_name = None
            exports = set()
            structs = {}
            embeds = {}
            methods = {}
            aliases = {}
            for gf in go_files:
                text = gf.read_text(encoding="utf-8")
                if pkg_name is None:
                    m = re.search(r"^package\s+(\w+)", text, re.M)
                    if m:
                        pkg_name = m.group(1)
                for m in re.finditer(r"^func\s+([A-Z]\w*)\b", text, re.M):
                    exports.add(m.group(1))
                for m in re.finditer(
                    r"^func\s*\(\s*(?:[A-Za-z_]\w*\s+)?\*?([A-Z]\w*)(?:\[[^\]]+\])?\s*\)\s+([A-Z]\w*)\b",
                    text,
                    re.M,
                ):
                    methods.setdefault(m.group(1), set()).add(m.group(2))
                for m in re.finditer(
                    r"^type\s+([A-Z]\w*)(?:\[[^\]]+\])?\s*=\s*(?:([a-z]\w*)\.)?([A-Z]\w*)",
                    text,
                    re.M,
                ):
                    exports.add(m.group(1))
                    aliases[m.group(1)] = (m.group(2), m.group(3))
                for m in re.finditer(
                    r"^type\s+([A-Z]\w*)(?:\[[^\]]+\])?\s+(?:struct\s*\{(.*?)^\}|(\S+))",
                    text,
                    re.M | re.S,
                ):
                    tname = m.group(1)
                    exports.add(tname)
                    if m.group(2) is not None:
                        fmap = structs.setdefault(tname, {})
                        elist = embeds.setdefault(tname, [])
                        for line in m.group(2).splitlines():
                            line = re.sub(r"//.*", "", line).strip()
                            if not line:
                                continue
                            fm = re.match(r"^([A-Z]\w*(?:\s*,\s*[A-Z]\w*)*)\s+(.+)$", line)
                            if fm:
                                ftype = fm.group(2).strip()
                                for fn in fm.group(1).split(","):
                                    fmap[fn.strip()] = ftype
                            else:
                                em = re.match(r"^\*?([A-Za-z_]\w*(?:\.[A-Z]\w*)?)$", line)
                                if em:
                                    elist.append(em.group(1))
                for m in re.finditer(r"^(?:const|var)\s+([A-Z]\w*)\b", text, re.M):
                    exports.add(m.group(1))
                for m in re.finditer(r"^(?:const|var)\s*\((.*?)^\)", text, re.M | re.S):
                    for line in m.group(1).splitlines():
                        line = re.sub(r"//.*", "", line).strip()
                        vm = re.match(r"^([A-Z]\w*)\b", line)
                        if vm:
                            exports.add(vm.group(1))
            if pkg_name:
                pkg_exports.setdefault(pkg_name, set()).update(exports)
                pkg_by_name.setdefault(pkg_name, []).append(rel)
                pkg_rel_exports[rel] = exports
                pkg_struct_fields[rel] = structs
                pkg_struct_embeds[rel] = embeds
                pkg_type_methods[rel] = methods
                pkg_type_aliases[rel] = aliases

    return (
        pkg_exports,
        pkg_rel_exports,
        pkg_by_name,
        pkg_struct_fields,
        pkg_struct_embeds,
        pkg_type_methods,
        pkg_type_aliases,
    )


def _strip_go_comments_and_strings(src: str) -> str:
    def _replace(match):
        tok = match.group(0)
        if tok[0] in ('"', "`"):
            return '""'
        return "\n" * tok.count("\n")

    return _GO_TOKEN_RE.sub(_replace, src)


def _iter_struct_literals(clean: str):
    for m in _STRUCT_LIT_RE.finditer(clean):
        pkg, typ = m.group(1), m.group(2)
        start = m.end()
        depth = 1
        i = start
        while i < len(clean) and depth > 0:
            if clean[i] == "{":
                depth += 1
            elif clean[i] == "}":
                depth -= 1
            i += 1
        if depth == 0:
            yield pkg, typ, clean[start : i - 1]


def _top_level_struct_fields(body: str):
    fields = []
    depth = 0
    cur = []
    for ch in body:
        if ch in "([{":
            depth += 1
            cur.append(ch)
        elif ch in ")]}":
            depth -= 1
            cur.append(ch)
        elif ch in ",\n" and depth == 0:
            part = "".join(cur).strip()
            if part:
                m = re.match(r"^([A-Z]\w*)\s*:\s*(.+)$", part, re.S)
                if m:
                    fields.append((m.group(1), m.group(2).strip()))
            cur = []
        else:
            cur.append(ch)
    part = "".join(cur).strip()
    if part:
        m = re.match(r"^([A-Z]\w*)\s*:\s*(.+)$", part, re.S)
        if m:
            fields.append((m.group(1), m.group(2).strip()))
    return fields


def _has_struct_member(rel, tname, member, struct_fields, struct_embeds, type_methods, type_aliases, depth=0):
    if depth > 4:
        return True
    if member in struct_fields.get(rel, {}).get(tname, {}):
        return True
    if member in type_methods.get(rel, {}).get(tname, set()):
        return True
    for emb in struct_embeds.get(rel, {}).get(tname, []):
        if emb.rsplit(".", 1)[-1] == member:
            return True
        if "." in emb:
            return True
        if _has_struct_member(rel, emb, member, struct_fields, struct_embeds, type_methods, type_aliases, depth + 1):
            return True
    if tname in type_aliases.get(rel, {}):
        return True
    return False


def _infer_doc_packages(path: Path, raw: str, known_rels) -> list[str]:
    slug_pkg = path.stem.replace("-", "")
    inferred = []
    for rel in re.findall(r"\[[^\]]*Implementation[^\]]*\]\(\.\./\.\./((?:ui|x)/[a-z0-9]+)", raw):
        if rel in known_rels and rel not in inferred:
            inferred.append(rel)
    for base in ("ui", "x"):
        cand = f"{base}/{slug_pkg}"
        if cand in known_rels and cand not in inferred:
            inferred.append(cand)
    front_match = re.match(r"^---\s*\n(.*?)\n---", raw, re.S)
    if front_match:
        for rel in re.findall(r'"((?:ui|x)/[a-z0-9]+)"', front_match.group(1)):
            if rel in known_rels and rel not in inferred:
                inferred.append(rel)
    if not inferred:
        for rel in re.findall(r"github\.com/mira-lake/mila-ui/((?:ui|x)/[a-z0-9]+)", raw):
            if rel in known_rels and rel not in inferred:
                inferred.append(rel)
    return inferred


def check_static_docs(root: Path) -> list[str]:
    """Validate fragment imports and prose API contracts across docs and Skill guides."""
    (
        pkg_exports,
        pkg_rel_exports,
        pkg_by_name,
        pkg_struct_fields,
        pkg_struct_embeds,
        pkg_type_methods,
        pkg_type_aliases,
    ) = _index_public_packages(root)
    if not pkg_rel_exports:
        return []

    errors = []
    doc_paths = []
    readme = root / "README.md"
    if readme.is_file():
        doc_paths.append(readme)
    docs_dir = root / "docs"
    if docs_dir.is_dir():
        doc_paths.extend(sorted(docs_dir.rglob("*.md")))

    skill_dir = root / ".agents/skills/mila-ui/references/components"
    skill_paths = sorted(skill_dir.glob("*.md")) if skill_dir.is_dir() else []

    # 1. Missing page-level imports in contextual Go fragments.
    for path in doc_paths:
        raw = path.read_text(encoding="utf-8")
        rel_path = path.relative_to(root).as_posix()
        page_imports = {}
        has_page_imports = False
        for idx, match in enumerate(_GO_FENCE_RE.finditer(raw), 1):
            src = match.group(1)
            if _PACKAGE_RE.search(src):
                continue
            block_imports = {}
            for im in _IMPORT_LINE_RE.finditer(src):
                alias, ipath = im.group(1), im.group(2)
                local = alias if alias else ipath.rsplit("/", 1)[-1]
                block_imports[local] = ipath
            is_import_only = bool(re.match(r"^\s*import\s*(\(|\")", src)) and not re.search(
                r"\b(func|type|var|const)\b", src
            )
            if is_import_only:
                page_imports.update(block_imports)
                has_page_imports = True
                continue
            if not has_page_imports:
                continue
            active_imports = dict(page_imports)
            active_imports.update(block_imports)
            clean = _strip_go_comments_and_strings(src)
            local_decls = set(re.findall(r"\b([a-z]\w*)\s*:=", clean))
            local_decls.update(re.findall(r"\bvar\s+([a-z]\w*)\b", clean))
            for pm in re.finditer(r"\bfunc\s*(?:\w+)?\s*\(([^)]*)\)", clean):
                for part in pm.group(1).split(","):
                    tokens = part.strip().split()
                    if len(tokens) >= 1 and re.match(r"^[a-z]\w*$", tokens[0]):
                        local_decls.add(tokens[0])
            reported = set()
            for sm in _SELECTOR_RE.finditer(clean):
                qual, sym = sm.group(1), sm.group(2)
                if qual in active_imports or qual in local_decls:
                    continue
                if qual in pkg_exports and sym in pkg_exports[qual] and qual not in reported:
                    reported.add(qual)
                    errors.append(
                        f"{rel_path} Go fence {idx}: uses {qual}.{sym} without importing package {qual}"
                    )
            for pkg, typ, body in _iter_struct_literals(clean):
                rels = [r for r in pkg_by_name.get(pkg, []) if typ in pkg_struct_fields.get(r, {})]
                if len(rels) != 1:
                    continue
                pkg_rel = rels[0]
                for fn, rhs in _top_level_struct_fields(body):
                    if not _has_struct_member(
                        pkg_rel,
                        typ,
                        fn,
                        pkg_struct_fields,
                        pkg_struct_embeds,
                        pkg_type_methods,
                        pkg_type_aliases,
                    ):
                        errors.append(
                            f"{rel_path} Go fence {idx}: unknown field `{fn}` in `{pkg}.{typ}`"
                        )
                    else:
                        ft = pkg_struct_fields[pkg_rel][typ].get(fn)
                        if ft and _FUNC_FIELD_RE.match(ft) and _STATIC_RHS_RE.match(rhs):
                            errors.append(
                                f"{rel_path} Go fence {idx}: `{pkg}.{typ}.{fn}` assigns static value `{rhs}` to getter field ({ft})"
                            )

    # 2. Cross-package references `ui/<pkg>` (`Symbol`) or `x/<pkg>` (`Symbol`).
    for path in [*doc_paths, *skill_paths]:
        raw = path.read_text(encoding="utf-8")
        rel_path = path.relative_to(root).as_posix()
        prose = _ANY_FENCE_RE.sub("", raw)
        for m in _CROSS_PKG_RE.finditer(prose):
            pkg_rel, inside = m.group(1), m.group(2)
            if pkg_rel not in pkg_rel_exports:
                continue
            for sm in re.finditer(r"`([A-Z][A-Za-z0-9_]*)`", inside):
                sym = sm.group(1)
                if sym not in pkg_rel_exports[pkg_rel]:
                    errors.append(
                        f"{rel_path}: references unknown symbol `{sym}` under `{pkg_rel}`"
                    )

    # 3. Unqualified Type.Member references in docs/components/*.md.
    comp_docs = sorted((root / "docs/components").glob("*.md")) if (root / "docs/components").is_dir() else []
    for path in comp_docs:
        raw = path.read_text(encoding="utf-8")
        rel_path = path.relative_to(root).as_posix()
        rels = _infer_doc_packages(path, raw, pkg_rel_exports)
        if not rels:
            continue
        prose = _ANY_FENCE_RE.sub("", raw)
        seen = set()
        for span in _INLINE_SPAN_RE.findall(prose):
            for m in _UNQUAL_MEMBER_RE.finditer(span):
                tname, member = m.group(1), m.group(2)
                matched = [r for r in rels if tname in pkg_struct_fields.get(r, {})]
                if not matched:
                    continue
                if not any(
                    _has_struct_member(
                        r,
                        tname,
                        member,
                        pkg_struct_fields,
                        pkg_struct_embeds,
                        pkg_type_methods,
                        pkg_type_aliases,
                    )
                    for r in matched
                ):
                    key = f"{tname}.{member}"
                    if key not in seen:
                        seen.add(key)
                        errors.append(
                            f"{rel_path}: `{key}` has no exported field or method in {', '.join(matched)}"
                        )

    # 4. Function/getter fields documented with non-function static values or types.
    for path in [*comp_docs, *skill_paths]:
        raw = path.read_text(encoding="utf-8")
        rel_path = path.relative_to(root).as_posix()
        rels = _infer_doc_packages(path, raw, pkg_rel_exports)
        if not rels:
            continue
        field_types = {}
        for r in rels:
            for fmap in pkg_struct_fields.get(r, {}).values():
                for fn, ft in fmap.items():
                    field_types.setdefault(fn, set()).add(ft)
        prose = _ANY_FENCE_RE.sub("", raw)
        seen = set()
        for span in _INLINE_SPAN_RE.findall(prose):
            for m in _FIELD_VALUE_RE.finditer(span):
                fn, rhs = m.group(1), m.group(2).strip()
                ftypes = field_types.get(fn)
                if not ftypes:
                    continue
                if all(_FUNC_FIELD_RE.match(ft) for ft in ftypes) and _STATIC_RHS_RE.match(rhs):
                    key = f"{fn}: {rhs}"
                    if key not in seen:
                        seen.add(key)
                        errors.append(
                            f"{rel_path}: `{key}` assigns a static value/type to getter field `{fn}` ({', '.join(sorted(ftypes))})"
                        )

    # 5. Claiming ui.Reader[string] satisfies ui.StringValue without passing .Get.
    for path in [*doc_paths, *skill_paths]:
        raw = path.read_text(encoding="utf-8")
        rel_path = path.relative_to(root).as_posix()
        prose = _ANY_FENCE_RE.sub("", raw)
        for lineno, line in enumerate(prose.splitlines(), 1):
            m = _STRING_VALUE_READER_RE.search(line)
            if m and not _GET_METHOD_HINT_RE.search(line):
                errors.append(
                    f"{rel_path}:{lineno}: ui.Reader[string] does not satisfy ui.StringValue (pass .Get)"
                )

    return errors


def main():
    args = sys.argv[1:]
    # Retain optional "official" positional argument for backward compatibility
    # with existing callers, docs, and verifier tests.
    if args and args != ["official"]:
        raise SystemExit(f"unsupported arguments: {' '.join(args)}\nusage: check-doc-examples.py [official]")
    if not active_job():
        return run_owned([sys.executable, str(Path(__file__).resolve()), *args])

    static_errors = check_static_docs(ROOT)
    if static_errors:
        for err in static_errors:
            print(f"Doc contract error: {err}", file=sys.stderr)
        return 1

    module = (ROOT / "go.mod").read_text()
    go_version_match = re.search(r"^go\s+(\S+)$", module, re.M)
    mygo_version_match = re.search(
        r"^[ \t]*(?:require[ \t]+)?github\.com/egoist/mygo[ \t]+(v\S+)[ \t]*(?://.*)?$", module, re.M)
    if not go_version_match:
        raise SystemExit("go.mod must declare a Go version")
    if not mygo_version_match:
        raise SystemExit("go.mod must pin the MyGo SDK")
    go_version = go_version_match.group(1)
    mygo_version = mygo_version_match.group(1)

    complete = []
    fragments = 0
    for path in [ROOT / "README.md", *sorted((ROOT / "docs").rglob("*.md"))]:
        for index, match in enumerate(re.finditer(r"^```go\s*\n(.*?)^```\s*$", path.read_text(), re.M | re.S), 1):
            source = match.group(1)
            if not re.search(r"^package\s+\w+", source, re.M):
                fragments += 1
                continue
            complete.append((path, index, {"example.go": source}))
    if not any(path == ROOT / "README.md" for path, _, _ in complete):
        raise SystemExit("README must contain a complete, compilable consumer example")
    apps_root = ROOT / "examples/apps"
    if apps_root.is_dir():
        for app_dir in sorted(p for p in apps_root.iterdir() if p.is_dir()):
            go_files = sorted(app_dir.glob("*.go"))
            if not go_files:
                continue
            files = {go_file.name: go_file.read_text() for go_file in go_files}
            complete.append((app_dir, None, files))

    with tempfile.TemporaryDirectory(prefix="mila-doc-examples-", dir=os.environ.get("TMPDIR")) as temporary:
        work = Path(temporary)
        (work / "go.mod").write_text(
            f"module example.test/mila-ui-docs\n\ngo {go_version}\n\n"
            "require (\n github.com/mira-lake/mila-ui v0.0.0\n"
            f" github.com/egoist/mygo {mygo_version}\n)\n\n"
            f'replace github.com/mira-lake/mila-ui => "{ROOT}"\n'
        )
        (work / "go.sum").write_bytes((ROOT / "go.sum").read_bytes())
        consumer = work / "consumer"
        consumer.mkdir()
        (consumer / "consumer_test.go").write_bytes((ROOT / "scripts/testdata/consumer_test.go").read_bytes())
        for number, (path, index, files) in enumerate(complete):
            target = work / f"example{number:03}"
            target.mkdir()
            for filename, source in files.items():
                (target / filename).write_text(source)
            fence = f" Go fence {index}" if index is not None else ""
            print(f"Compile {path.relative_to(ROOT)}{fence}", flush=True)
        result = subprocess.run(
            ["go", "test", "-count=1", "-timeout=5m", "-mod=mod", "./..."], cwd=work,
            env=dict(os.environ, CGO_ENABLED="0", GOWORK="off"),
        )
        if result.returncode == 0:
            print(f"{len(complete)} complete examples; {fragments} contextual fragments require their documented host state", flush=True)
            print("Public composition smoke executed in an independent consumer module", flush=True)
        return result.returncode


if __name__ == "__main__":
    sys.exit(main())
