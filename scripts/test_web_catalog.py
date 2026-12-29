"""Tests for static gallery catalog and llms.txt rendering."""

from pathlib import Path
import re
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True

SCRIPTS_DIR = Path(__file__).resolve().parent
if str(SCRIPTS_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPTS_DIR))

import web_catalog

ROOT = SCRIPTS_DIR.parent


class WebCatalogTest(unittest.TestCase):
    def test_live_go_catalog_counts_uniqueness_links_and_hygiene(self):
        catalog = web_catalog.load_catalog(ROOT)
        modules = catalog["modules"]
        packages = catalog["packages"]
        forms = [form for mod in modules for form in mod["forms"]]
        self.assertGreater(len(modules), 50)
        self.assertGreater(len(forms), 200)
        self.assertGreater(len(packages), 50)

        codes = [form["code"] for form in forms]
        self.assertEqual(len(codes), len(set(codes)))
        slugs = [mod["slug"] for mod in modules]
        self.assertEqual(len(slugs), len(set(slugs)))
        for form in forms:
            self.assertTrue(form["name"], f"missing English name for {form['code']}")
            self.assertTrue(form["packages"], f"missing packages for {form['code']}")
            for pkg in form["packages"]:
                self.assertTrue(pkg.startswith(("ui/", "x/")), f"unexpected package {pkg} for {form['code']}")

        with tempfile.TemporaryDirectory() as tmp:
            public = Path(tmp)
            counts = web_catalog.write_catalog_artifacts(public, ROOT, site_url="https://ui.withmila.dev/")
            self.assertEqual(counts, {
                "forms": len(forms),
                "modules": len(modules),
                "packages": len(packages),
            })

            catalog_html = (public / "catalog.html").read_text(encoding="utf-8")
            llms_txt = (public / "llms.txt").read_text(encoding="utf-8")

            # No scripts, no share image tags, canonical points to /catalog.
            self.assertNotIn("<script", catalog_html.lower())
            self.assertNotIn("og:image", catalog_html)
            self.assertNotIn("twitter:image", catalog_html)
            self.assertIn('<link rel="canonical" href="https://ui.withmila.dev/catalog">', catalog_html)
            self.assertIn('<a href="./">Open Interactive Gallery (WebAssembly)</a>', catalog_html)
            self.assertIn('<a href="llms.txt">', catalog_html)

            # TOC anchors match rendered group headings.
            toc_targets = set(re.findall(r'href="#(group-[a-z0-9-]+)"', catalog_html))
            heading_ids = set(re.findall(r'<h2 id="(group-[a-z0-9-]+)"', catalog_html))
            self.assertTrue(toc_targets)
            self.assertEqual(toc_targets, heading_ids)

            # Every discovered module and sample forms link cleanly in both outputs.
            self.assertTrue(llms_txt.startswith("# Mila UI\n"))
            self.assertIn("https://ui.withmila.dev/catalog", llms_txt)
            for mod in (modules[0], modules[-1]):
                frag = web_catalog.module_fragment(mod["slug"])
                self.assertIn("./" + frag, catalog_html)
                self.assertIn("https://ui.withmila.dev/" + frag, llms_txt)
            for form in (forms[0], forms[len(forms) // 2], forms[-1]):
                frag = web_catalog.form_fragment(form["code"])
                self.assertIn("./" + frag, catalog_html)
                self.assertIn(form["packages"][0], catalog_html)
                self.assertIn("https://ui.withmila.dev/" + frag, llms_txt)
                self.assertIn(form["packages"][0], llms_txt)

            # No host or checkout paths leak into published outputs.
            for forbidden in (str(ROOT), "/home/", "/Users/", "file://"):
                self.assertNotIn(forbidden, catalog_html)
                self.assertNotIn(forbidden, llms_txt)

    def test_html_escaping_fragment_encoding_and_validation(self):
        payload = {
            "groups": ["Controls & <Inputs>"],
            "modules": [{
                "partition": "Core <UI>",
                "group": "Controls & <Inputs>",
                "name": 'Action "Buttons" & <Links>',
                "slug": "action buttons",
                "forms": [{
                    "code": 'Btn <1> & "A"',
                    "name": '<script>alert("xss")</script> & Primary',
                    "packages": ["ui/button"],
                }],
            }],
            "packages": [{
                "path": "ui/button",
                "summary": "Provides <button> & controls.",
            }],
        }
        rendered = web_catalog.render_catalog_html(payload, site_url="https://example.test/gallery/")
        self.assertNotIn("<script>", rendered)
        self.assertIn("&lt;script&gt;alert(&quot;xss&quot;)&lt;/script&gt; &amp; Primary", rendered)
        self.assertIn("Core &lt;UI&gt; · Controls &amp; &lt;Inputs&gt;", rendered)
        self.assertIn('href="./#components/Btn%20%3C1%3E%20%26%20%22A%22"', rendered)
        self.assertIn('href="./#components/module/action%20buttons"', rendered)

        dup = dict(payload, modules=[payload["modules"][0], payload["modules"][0]])
        with self.assertRaisesRegex(ValueError, "duplicate module slug"):
            web_catalog.validate_catalog(dup)


if __name__ == "__main__":
    unittest.main()
