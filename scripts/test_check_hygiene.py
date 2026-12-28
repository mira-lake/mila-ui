"""Unit tests for check-hygiene.py."""

import importlib.util
import io
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True

SCRIPTS_DIR = Path(__file__).resolve().parent


def load_script(module_name, filename):
    spec = importlib.util.spec_from_file_location(module_name, SCRIPTS_DIR / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


hygiene = load_script("check_hygiene", "check-hygiene.py")


class CheckHygieneTest(unittest.TestCase):
    def write_files(self, root, mapping):
        for rel, content in mapping.items():
            path = root / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            if isinstance(content, bytes):
                path.write_bytes(content)
            else:
                path.write_text(content, encoding="utf-8")

    def test_detects_host_paths_but_skips_test_fixtures(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/sample/view.go": 'package sample\nconst p = "/Users/alice/project"\n',
                "x/session/view.go": 'package session\nconst p = "/home/bob/project"\n',
                "tests/sample/sample_test.go": 'package sample_test\nconst fixture = "/home/dev/work"\n',
                "tests/x/session/session_test.go": 'package session_test\nconst fixture = "/home/dev/work"\n',
                "docs/guide.md": "clean documentation\n",
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("absolute_host_path", "ui/sample/view.go"),
                ("absolute_host_path", "x/session/view.go"),
            ])

    def test_detects_preset_branching_outside_ui_theme_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/theme/presets.go": 'package theme\nfunc ok(p PresetID) bool { return p == PresetMoon }\n',
                "ui/button/button.go": 'package button\n// tok.Preset == "x" comment is ignored\n/* tok.Preset == "block" */\nfunc bad(tok Tok) bool { return tok.Preset == "dark" }\n',
                "x/session/session.go": 'package session\n// tok.Preset == "x" comment is ignored\nfunc bad(tok Tok) bool { return tok.Preset == "dark" }\n',
                "x/session/session_test.go": 'package session\nfunc ignored(tok Tok) bool { return tok.Preset == "dark" }\n',
                "internal/uikernel/core/p.go": 'package core\nfunc f(preset string) { switch preset { default: } }\n',
                "internal/uishared/helper/p.go": 'package helper\nfunc f(tok Tok) bool { return tok.Preset == "dark" }\n',
            })
            report = hygiene.scan_repository(root)
            found = [(f["rule"], f["path"], f["line"]) for f in report["findings"]]
            self.assertEqual(found, [
                ("preset_branching", "internal/uikernel/core/p.go", 2),
                ("preset_branching", "internal/uishared/helper/p.go", 2),
                ("preset_branching", "ui/button/button.go", 4),
                ("preset_branching", "x/session/session.go", 3),
            ])

    def test_go_lexer_handles_comment_tokens_in_strings_and_multiline_literals(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/demo/lex.go": (
                    "package demo\n"
                    'const openComment = "/*"\n'
                    'const fakeLeak = "Wave 9z"\n'
                    "const rawMulti = `\n"
                    "/* not a block comment\n"
                    "Wave 9z inside raw string\n"
                    "`\n"
                    "const runeSlash = '/'\n"
                    "/*\n"
                    "tok.Preset == \"ignored-in-block\"\n"
                    "Wave 9z real leak in block comment\n"
                    "*/\n"
                    'func ok() bool { return openComment != "" }\n'
                ),
            })
            report = hygiene.scan_repository(root)
            found = [(f["rule"], f["path"], f["line"]) for f in report["findings"]]
            self.assertEqual(found, [
                ("internal_tracking_leak", "ui/demo/lex.go", 11),
            ])

    def test_preset_branching_ignores_string_literals_but_keeps_quote_patterns(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "internal/uishared/helper/strings.go": (
                    "package helper\n"
                    'const msg = "switch preset to dark"\n'
                    'const esc = "quote \\"switch preset\\" inside"\n'
                    "const raw = `\n"
                    "switch preset\n"
                    "tok.Preset == \"dark\"\n"
                    "`\n"
                    'func realStringCmp(preset string) bool { return preset == "dark" }\n'
                    'func realConv() any { return PresetID("moon") }\n'
                ),
            })
            report = hygiene.scan_repository(root)
            found = [(f["rule"], f["path"], f["line"]) for f in report["findings"]]
            self.assertEqual(found, [
                ("preset_branching", "internal/uishared/helper/strings.go", 8),
                ("preset_branching", "internal/uishared/helper/strings.go", 9),
            ])

    def test_detects_duplicate_embeds_and_orphaned_large_assets(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            payload = b"duplicate-embedded-bytes" * 40
            big_orphan = b"\x00" * (70 * 1024)
            big_manifest = b"\x01" * (70 * 1024)
            self.write_files(root, {
                "ui/a/embed.go": "package a\n//go:embed a.txt\nvar a []byte\n",
                "ui/a/a.txt": payload,
                "ui/b/embed.go": "package b\n//go:embed b.txt\nvar b []byte\n",
                "ui/b/b.txt": payload,
                "x/c/embed.go": "package c\n//go:embed c.txt\nvar c []byte\n",
                "x/c/c.txt": payload,
                "assets/unused.png": big_orphan,
                "fonts/manifest.json": json.dumps([{"file": "font.woff2"}]),
                "fonts/assets/font.woff2": big_manifest,
                "README.md": (
                    '<picture>\n'
                    '  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.webp">\n'
                    '  <img alt="Banner" src=".github/assets/banner-light.webp">\n'
                    '</picture>\n'
                ),
                ".github/assets/banner-light.webp": b"\x02" * (70 * 1024),
                ".github/assets/banner-dark.webp": b"\x03" * (70 * 1024),
                ".github/assets/unused.webp": b"\x04" * (70 * 1024),
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("duplicate_embed_payload", "ui/b/b.txt"),
                ("duplicate_embed_payload", "x/c/c.txt"),
                ("orphaned_large_asset", ".github/assets/unused.webp"),
                ("orphaned_large_asset", "assets/unused.png"),
            ])

    def test_readme_asset_allowlist_ignores_comments_code_and_plain_text(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            big = b"\x05" * (70 * 1024)
            self.write_files(root, {
                "README.md": (
                    '<!-- <img src=".github/assets/in-comment-img.webp"> -->\n'
                    '<!-- <source srcset=".github/assets/in-comment-source.webp"> -->\n'
                    "<!-- ![Comment](.github/assets/in-comment-md.webp) -->\n"
                    "```html\n"
                    '<img src=".github/assets/in-fenced-bt.webp">\n'
                    "```\n"
                    "~~~markdown\n"
                    "![Fenced](.github/assets/in-fenced-tilde.webp)\n"
                    "~~~\n"
                    'Inline `<img src=".github/assets/in-inline-1.webp">` and '
                    '``<source srcset=".github/assets/in-inline-2.webp">`` and '
                    "`![Inline](.github/assets/in-inline-md.webp)`.\n\n"
                    'Plain text: <div src=".github/assets/in-div.webp"></div> '
                    'src=".github/assets/bare-src.webp" '
                    "](.github/assets/malformed-md.webp)\n\n"
                    "<picture>\n"
                    '  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.webp">\n'
                    '  <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.webp">\n'
                    '  <img alt="Mila UI" src=".github/assets/banner-light.webp">\n'
                    "</picture>\n"
                    '<img srcset=".github/assets/retina-1x.webp 1x, .github/assets/retina-2x.webp 2x">\n'
                    '![Inline MD](.github/assets/md-inline.webp "title")\n'
                    "[Link MD](.github/assets/md-link.webp)\n"
                ),
                # Must be flagged as orphaned:
                ".github/assets/in-comment-img.webp": big,
                ".github/assets/in-comment-source.webp": big,
                ".github/assets/in-comment-md.webp": big,
                ".github/assets/in-fenced-bt.webp": big,
                ".github/assets/in-fenced-tilde.webp": big,
                ".github/assets/in-inline-1.webp": big,
                ".github/assets/in-inline-2.webp": big,
                ".github/assets/in-inline-md.webp": big,
                ".github/assets/in-div.webp": big,
                ".github/assets/bare-src.webp": big,
                ".github/assets/malformed-md.webp": big,
                # Must be allowlisted:
                ".github/assets/banner-dark.webp": big,
                ".github/assets/banner-light.webp": big,
                ".github/assets/retina-1x.webp": big,
                ".github/assets/retina-2x.webp": big,
                ".github/assets/md-inline.webp": big,
                ".github/assets/md-link.webp": big,
            })
            report = hygiene.scan_repository(root)
            orphans = [f["path"] for f in report["findings"] if f["rule"] == "orphaned_large_asset"]
            self.assertEqual(orphans, sorted([
                ".github/assets/bare-src.webp",
                ".github/assets/in-comment-img.webp",
                ".github/assets/in-comment-md.webp",
                ".github/assets/in-comment-source.webp",
                ".github/assets/in-div.webp",
                ".github/assets/in-fenced-bt.webp",
                ".github/assets/in-fenced-tilde.webp",
                ".github/assets/in-inline-1.webp",
                ".github/assets/in-inline-2.webp",
                ".github/assets/in-inline-md.webp",
                ".github/assets/malformed-md.webp",
            ]))

    def test_detects_tracking_leaks_and_forbidden_build_tags(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {
                "ui/demo/demo.go": (
                    "//go:build debug\n"
                    "package demo\n"
                    "// See slice S09 for notes.\n"
                    "// See Example/rescue99 for notes.\n"
                    "func Demo() {}\n"
                ),
                "x/demo/demo.go": (
                    "//go:build wip\n"
                    "package demo\n"
                    "// See Scheme Z for notes.\n"
                    "func Demo() {}\n"
                ),
                "docs/overview.md": "Notes from Wave 9z and P9 #4.\n",
                "ui/clean/clean.go": "package clean\n// Demo renders a clean widget.\nfunc Demo() {}\n",
                "x/clean/clean.go": "package clean\n// Demo renders a clean widget.\nfunc Demo() {}\n",
            })
            report = hygiene.scan_repository(root)
            rules = [(f["rule"], f["path"], f["line"]) for f in report["findings"]]
            self.assertEqual(rules, [
                ("forbidden_build_tag", "ui/demo/demo.go", 1),
                ("forbidden_build_tag", "x/demo/demo.go", 1),
                ("internal_tracking_leak", "docs/overview.md", 1),
                ("internal_tracking_leak", "ui/demo/demo.go", 3),
                ("internal_tracking_leak", "ui/demo/demo.go", 4),
                ("internal_tracking_leak", "x/demo/demo.go", 3),
            ])
            by_line = {f["line"]: f["message"] for f in report["findings"] if f["path"] == "ui/demo/demo.go"}
            self.assertIn("internal scan-slice reference", by_line[3])
            self.assertIn("internal branch reference", by_line[4])

    def test_cli_strict_exit_code(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.write_files(root, {"ui/bad/bad.go": 'package bad\nvar x = "/Users/alice/x"\n'})
            with patch("sys.stdout", new_callable=io.StringIO):
                self.assertEqual(hygiene.main(["--root", str(root), "--json"]), 0)
                self.assertEqual(hygiene.main(["--root", str(root), "--json", "--strict"]), 1)


if __name__ == "__main__":
    unittest.main()
