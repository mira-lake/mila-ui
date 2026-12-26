package catalogref

import (
	"slices"
	"strings"
	"testing"
)

func TestParseGuideFrontmatterForms(t *testing.T) {
	flow := "---\npackages: [\"ui/card\", 'ui/list']\nextended: true\n---\n\n# Thread Info\n\nBody.\n"
	meta, body, err := ParseGuide("thread-info", []byte(flow))
	if err != nil {
		t.Fatalf("flow list failed: %v", err)
	}
	if !slices.Equal(meta.Packages, []string{"ui/card", "ui/list"}) || !meta.Extended || body != "# Thread Info\n\nBody." {
		t.Fatalf("flow list parsed unexpectedly: %+v %q", meta, body)
	}

	block := "---\npackages:\n  - ui/card\n  - \"ui/list\"\nextended: false\n---\n\n# Thread Info\n\nBody.\n"
	meta, body, err = ParseGuide("thread-info", []byte(block))
	if err != nil {
		t.Fatalf("block list failed: %v", err)
	}
	if !slices.Equal(meta.Packages, []string{"ui/card", "ui/list"}) || meta.Extended || body != "# Thread Info\n\nBody." {
		t.Fatalf("block list parsed unexpectedly: %+v %q", meta, body)
	}

	xPkg := "---\npackages: [\"x/session\", \"x/sidebar\"]\n---\n\n# Session\n\nBody.\n"
	meta, body, err = ParseGuide("session-status", []byte(xPkg))
	if err != nil {
		t.Fatalf("x/ package list failed: %v", err)
	}
	if !slices.Equal(meta.Packages, []string{"x/session", "x/sidebar"}) || meta.Extended || body != "# Session\n\nBody." {
		t.Fatalf("x/ package list parsed unexpectedly: %+v %q", meta, body)
	}

	for _, tc := range []struct {
		name, raw, wantErr string
	}{
		{"missing space after packages", "---\npackages:[ui/card]\n---\nBody.", "invalid frontmatter line"},
		{"missing space after extended", "---\npackages: [ui/card]\nextended:true\n---\nBody.", "invalid frontmatter line"},
		{"indentation after comment", "---\npackages:\n  - ui/card\n  # details\n   - ui/list\n---\nBody.", "inconsistent packages list indentation"},
		{"empty flow entry trailing comma", "---\npackages: [\"ui/button\", ]\n---\n\n# B\n", "empty list entry"},
		{"empty flow entry quoted", "---\npackages: [\"\"]\n---\n\n# B\n", "empty list entry"},
		{"empty block entry", "---\npackages:\n  -\n---\n\n# B\n", "empty list entry"},
		{"mismatched quotes flow", "---\npackages: [\"ui/button']\n---\n\n# B\n", "malformed quotes"},
		{"unclosed quote block", "---\npackages:\n  - \"ui/button\n---\n\n# B\n", "malformed quotes"},
		{"unknown key", "---\npackages: [\"ui/button\"]\nowner: test\n---\n\n# B\n", "unknown frontmatter key"},
		{"indented key", "---\npackages: [ui/button]\n  extended: true\n---\n\n# B\n", "indented frontmatter key"},
		{"inconsistent indentation", "---\npackages:\n  - ui/button\n   - ui/list\n---\n\n# B\n", "inconsistent packages list indentation"},
		{"tab indentation", "---\npackages:\n\t- ui/button\n---\n\n# B\n", "inconsistent packages list indentation"},
		{"duplicate packages", "---\npackages: [\"ui/button\", \"ui/button\"]\n---\n\n# B\n", "repeats package"},
		{"non-ui package", "---\npackages: [\"internal/gallery\"]\n---\n\n# B\n", "invalid package"},
		{"crlf rejected", "---\r\npackages: [\"ui/button\"]\r\n---\r\n\r\n# B\r\n", "LF line endings"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := ParseGuide("button", []byte(tc.raw)); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("got err=%v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestParseGuideRejectsInvalidPackageIdentifiers(t *testing.T) {
	for _, pkg := range []string{"ui/a:b", "ui/Back", "ui/abc/../back", "ui/a-b", "ui/2back", "ui/for", "ui/_", "ui/a ", "ui/a b", "x/Back", "x/a-b", "x/for", "x/_", "x/"} {
		t.Run(pkg, func(t *testing.T) {
			raw := "---\npackages: [\"" + pkg + "\"]\n---\n\nBody.\n"
			if _, _, err := ParseGuide("fixture", []byte(raw)); err == nil {
				t.Fatalf("accepted invalid package path %q", pkg)
			}
		})
	}
}

func TestParseRegisteredGuide(t *testing.T) {
	raw := []byte("---\npackages: [ui/icons/brands, ui/icons]\nextended: true\n---\n\nBody.\n")
	meta, body, err := ParseRegisteredGuide("icons", raw)
	if err != nil || !slices.Equal(meta.Packages, []string{"ui/icons/brands", "ui/icons"}) || !meta.Extended || body != "Body." {
		t.Fatalf("registered guide parsed as %+v, %q, %v", meta, body, err)
	}

	for _, tc := range []struct {
		slug, wantErr string
	}{
		{"button", "want canonical packages"},
		{"fixture", "is not registered"},
	} {
		if _, _, err := ParseRegisteredGuide(tc.slug, raw); err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("ParseRegisteredGuide(%q) error = %v, want %q", tc.slug, err, tc.wantErr)
		}
	}
	if _, _, err := ParseGuide("fixture", raw); err != nil {
		t.Errorf("generic parser rejected valid fixture: %v", err)
	}
}

func TestGuideBlockListSpacing(t *testing.T) {
	for _, gap := range []string{"", "  # details"} {
		raw := "---\npackages:\n  - ui/card\n" + gap + "\n  - ui/list\nextended:\ttrue\n---\nBody."
		meta, _, err := ParseGuide("card", []byte(raw))
		if err != nil || !meta.Extended || !slices.Equal(meta.Packages, []string{"ui/card", "ui/list"}) {
			t.Errorf("list with %q separator = %+v, %v", gap, meta, err)
		}
	}
}
