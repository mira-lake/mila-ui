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

	for _, tc := range []struct {
		name, raw, wantErr string
	}{
		{"empty flow entry trailing comma", "---\npackages: [\"ui/button\", ]\n---\n\n# B\n", "empty list entry"},
		{"empty flow entry quoted", "---\npackages: [\"\"]\n---\n\n# B\n", "empty list entry"},
		{"empty block entry", "---\npackages:\n  -\n---\n\n# B\n", "empty list entry"},
		{"mismatched quotes flow", "---\npackages: [\"ui/button']\n---\n\n# B\n", "malformed quotes"},
		{"unclosed quote block", "---\npackages:\n  - \"ui/button\n---\n\n# B\n", "malformed quotes"},
		{"unknown key", "---\npackages: [\"ui/button\"]\nowner: test\n---\n\n# B\n", "unknown frontmatter key"},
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
