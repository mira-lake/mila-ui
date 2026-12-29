#!/usr/bin/env python3
"""Render the static HTML component catalog and llms.txt from Go catalog data."""

from __future__ import annotations

import html
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from urllib.parse import quote

sys.dont_write_bytecode = True

from build_job import active_job

DEFAULT_SITE_URL = "https://ui.withmila.dev/"
REPO_URL = "https://github.com/mira-lake/mila-ui"
WEBSITE_URL = "https://withmila.dev/"


def form_fragment(code: str) -> str:
    return "#components/" + quote(code, safe="-_.~")


def module_fragment(slug: str) -> str:
    return "#components/module/" + quote(slug, safe="-_.~")


def validate_catalog(payload: dict) -> dict[str, int]:
    """Validate exported Go catalog JSON and return form/module/package counts."""
    if not isinstance(payload, dict):
        raise ValueError("catalog payload must be a JSON object")
    groups = payload.get("groups")
    modules = payload.get("modules")
    packages = payload.get("packages")
    if not isinstance(groups, list) or not isinstance(modules, list) or not isinstance(packages, list):
        raise ValueError("catalog payload missing groups, modules, or packages list")
    seen_slugs: set[str] = set()
    seen_codes: set[str] = set()
    form_count = 0
    for mod in modules:
        slug = mod.get("slug", "")
        if not slug or slug in seen_slugs:
            raise ValueError(f"invalid or duplicate module slug: {slug!r}")
        seen_slugs.add(slug)
        if not mod.get("group") or not mod.get("name"):
            raise ValueError(f"module {slug!r} missing group or name")
        for form in mod.get("forms") or ():
            code = form.get("code", "")
            if not code or code in seen_codes:
                raise ValueError(f"invalid or duplicate form code: {code!r}")
            seen_codes.add(code)
            if not form.get("name") or not form.get("packages"):
                raise ValueError(f"form {code!r} missing name or packages")
            form_count += 1
    for pkg in packages:
        if not pkg.get("path"):
            raise ValueError("package entry missing path")
    return {"forms": form_count, "modules": len(modules), "packages": len(packages)}


def load_catalog(source_root: Path, *, env: dict[str, str] | None = None) -> dict:
    """Read the live component catalog from Go via cmd/mila-ui-mcp."""
    root = Path(source_root).resolve()
    run_env = dict(os.environ if env is None else env)
    for key in ("GOOS", "GOARCH"):
        run_env.pop(key, None)
    run_env["CGO_ENABLED"] = "0"
    run_env["GOWORK"] = str(root / "go.work") if (root / "go.work").is_file() else "off"
    command = ["go", "run", "./cmd/mila-ui-mcp", "--root", str(root), "--export-web-catalog"]
    if not active_job():
        command = [sys.executable, str(root / "scripts/build_job.py"), "--", *command]
    result = subprocess.run(
        command,
        cwd=root,
        env=run_env,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        check=False,
    )
    if result.returncode != 0:
        detail = result.stderr.strip() or f"exit status {result.returncode}"
        raise RuntimeError(f"failed to export Go component catalog: {detail}")
    payload = json.loads(result.stdout)
    validate_catalog(payload)
    return payload


def _normalize_site_url(site_url: str) -> str:
    return (site_url or DEFAULT_SITE_URL).rstrip("/") + "/"


def _slugify(text: str) -> str:
    return re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")


def render_catalog_html(payload: dict, *, site_url: str = DEFAULT_SITE_URL) -> str:
    """Render a zero-JS, crawler-readable HTML catalog page grouped by module."""
    counts = validate_catalog(payload)
    base = _normalize_site_url(site_url)
    canonical = base + "catalog"
    title = "Mila UI — Component Catalog"
    description = (
        f"Plain-text catalog of {counts['forms']} Mila UI component forms across "
        f"{counts['modules']} modules and {counts['packages']} Go packages for MyGo."
    )
    esc = html.escape

    lines: list[str] = [
        "<!doctype html>",
        '<html lang="en">',
        "<head>",
        '<meta charset="utf-8">',
        '<meta name="viewport" content="width=device-width,initial-scale=1">',
        f"<title>{esc(title)}</title>",
        f'<meta name="description" content="{esc(description, quote=True)}">',
        f'<link rel="canonical" href="{esc(canonical, quote=True)}">',
        '<meta property="og:type" content="website">',
        '<meta property="og:site_name" content="Mila UI">',
        f'<meta property="og:title" content="{esc(title, quote=True)}">',
        f'<meta property="og:description" content="{esc(description, quote=True)}">',
        f'<meta property="og:url" content="{esc(canonical, quote=True)}">',
        '<meta name="twitter:card" content="summary">',
        f'<meta name="twitter:title" content="{esc(title, quote=True)}">',
        f'<meta name="twitter:description" content="{esc(description, quote=True)}">',
        "<style>",
        ":root{color-scheme:light dark;--bg:#f7f5f2;--card:#ffffff;--border:#e5e1d8;--ink:#1c1b19;--muted:#5c5850;--accent:#2563eb;--code-bg:#f0ede7}",
        "@media (prefers-color-scheme:dark){:root{--bg:#141416;--card:#1b1b1f;--border:#2b2b31;--ink:#ececef;--muted:#a0a0aa;--accent:#60a5fa;--code-bg:#24242a}}",
        "*{box-sizing:border-box}",
        'body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",system-ui,sans-serif}',
        "main{max-width:1040px;margin:0 auto;padding:32px 20px 64px}",
        "h1{margin:0 0 8px;font-size:28px;line-height:1.25;letter-spacing:-.02em}",
        "h2{margin:36px 0 8px;padding-bottom:6px;border-bottom:1px solid var(--border);font-size:20px;line-height:1.3}",
        "h3{margin:24px 0 8px;font-size:16px;line-height:1.35}",
        "p{margin:0 0 14px;color:var(--muted)}",
        "a{color:var(--accent);text-decoration:none}",
        "a:hover{text-decoration:underline}",
        ".nav-links{display:flex;flex-wrap:wrap;gap:14px;margin:16px 0 24px;font-size:14px}",
        ".toc{display:flex;flex-wrap:wrap;gap:8px 14px;padding:14px 16px;margin:0 0 28px;border:1px solid var(--border);border-radius:10px;background:var(--card);font-size:13px}",
        "table{width:100%;border-collapse:collapse;margin:0 0 18px;background:var(--card);border:1px solid var(--border);border-radius:8px;overflow:hidden;font-size:14px}",
        "th,td{padding:8px 12px;text-align:left;border-bottom:1px solid var(--border);vertical-align:top}",
        "tr:last-child td{border-bottom:none}",
        "th{font-size:12px;font-weight:600;color:var(--muted);text-transform:uppercase;letter-spacing:.03em}",
        "code{font:13px/1.4 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;background:var(--code-bg);padding:1px 5px;border-radius:4px}",
        "</style>",
        "</head>",
        "<body>",
        "<main>",
        "<header>",
        "<h1>Mila UI Component Catalog</h1>",
        f"<p>{esc(description)}</p>",
        '<nav class="nav-links" aria-label="Gallery links">'
        '<a href="./">Open Interactive Gallery (WebAssembly)</a>'
        '<a href="llms.txt">llms.txt (AI &amp; LLM index)</a>'
        f'<a href="{esc(WEBSITE_URL, quote=True)}">Website</a>'
        f'<a href="{esc(REPO_URL, quote=True)}">GitHub Repository</a>'
        "</nav>",
        '<nav class="toc" aria-label="Groups">',
    ]

    for group in payload["groups"]:
        lines.append(f'<a href="#group-{esc(_slugify(group), quote=True)}">{esc(group)}</a>')
    lines.extend(["</nav>", "</header>"])

    current_group = None
    for module in payload["modules"]:
        group = module["group"]
        if group != current_group:
            current_group = group
            group_id = "group-" + _slugify(current_group)
            part_prefix = f"{module.get('partition', '')} · " if module.get("partition") else ""
            lines.append(f'<h2 id="{esc(group_id, quote=True)}">{esc(part_prefix + current_group)}</h2>')
        mod_href = "./" + module_fragment(module["slug"])
        lines.append(f'<section id="module-{esc(_slugify(module["slug"]), quote=True)}">')
        lines.append(
            f'<h3>{esc(module["name"])} '
            f'<small>(<a href="{esc(mod_href, quote=True)}">Open module in gallery</a>)</small></h3>'
        )
        lines.append("<table>")
        lines.append("<thead><tr><th>Form</th><th>Form ID</th><th>Package</th><th>Gallery Link</th></tr></thead>")
        lines.append("<tbody>")
        for form in module["forms"]:
            pkg_html = ", ".join(f"<code>{esc(p)}</code>" for p in form["packages"])
            frag = form_fragment(form["code"])
            lines.append(
                "<tr>"
                f"<td>{esc(form['name'])}</td>"
                f"<td><code>{esc(form['code'])}</code></td>"
                f"<td>{pkg_html}</td>"
                f'<td><a href="{esc("./" + frag, quote=True)}">{esc(frag)}</a></td>'
                "</tr>"
            )
        lines.extend(["</tbody>", "</table>", "</section>"])

    lines.extend(["</main>", "</body>", "</html>", ""])
    return "\n".join(lines)


def render_llms_txt(payload: dict, *, site_url: str = DEFAULT_SITE_URL) -> str:
    """Render llms.txt summarizing Mila UI packages and every gallery form."""
    counts = validate_catalog(payload)
    base = _normalize_site_url(site_url)
    lines: list[str] = [
        "# Mila UI",
        "",
        (
            f"> Native desktop and WebAssembly UI components for MyGo, written in Go. "
            f"{counts['packages']} public packages (`ui/*` and experimental `x/*`) and "
            f"{counts['forms']} interactive gallery forms across {counts['modules']} modules."
        ),
        "",
        "## Links",
        "",
        f"- [Interactive Gallery]({base}): Live MyGo WebAssembly component browser",
        f"- [Component Catalog (HTML)]({base}catalog): Zero-JavaScript directory of all modules, forms, IDs, packages, and gallery links",
        f"- [Website]({WEBSITE_URL}): Project homepage",
        f"- [Repository]({REPO_URL}): Go source, documentation, and local MCP server (`go run ./cmd/mila-ui-mcp`)",
        f"- Direct form URL pattern: `{base}#components/<FormID>`",
        f"- Direct module URL pattern: `{base}#components/module/<module-slug>`",
        "",
        f"## Public Packages ({counts['packages']})",
        "",
    ]
    for pkg in payload["packages"]:
        summary = pkg.get("summary", "")
        lines.append(f"- `{pkg['path']}`: {summary}" if summary else f"- `{pkg['path']}`")

    lines.extend([
        "",
        f"## Gallery Forms by Module ({counts['forms']} forms, {counts['modules']} modules)",
        "",
    ])
    current_group = None
    for module in payload["modules"]:
        group = module["group"]
        if group != current_group:
            current_group = group
            part_prefix = f"{module.get('partition', '')} / " if module.get("partition") else ""
            lines.extend([f"### {part_prefix}{current_group}", ""])
        lines.append(f"#### {module['name']} ({base}{module_fragment(module['slug'])})")
        for form in module["forms"]:
            pkgs = ", ".join(f"`{p}`" for p in form["packages"])
            lines.append(f"- {form['name']} (`{form['code']}`) — {pkgs} — {base}{form_fragment(form['code'])}")
        lines.append("")

    return "\n".join(lines)


def write_catalog_artifacts(
    public_dir: Path,
    source_root: Path,
    *,
    site_url: str = DEFAULT_SITE_URL,
    env: dict[str, str] | None = None,
) -> dict[str, int]:
    """Generate catalog.html and llms.txt from live Go catalog data into public_dir."""
    payload = load_catalog(source_root, env=env)
    counts = validate_catalog(payload)
    public_dir = Path(public_dir)
    (public_dir / "catalog.html").write_text(render_catalog_html(payload, site_url=site_url), encoding="utf-8")
    (public_dir / "llms.txt").write_text(render_llms_txt(payload, site_url=site_url), encoding="utf-8")
    return counts
