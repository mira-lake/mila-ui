package pathcore

import (
	"strings"
	"testing"
)

func TestEditableAnchors(t *testing.T) {
	for _, tc := range []struct {
		raw, dir, query, target string
		trailing                bool
	}{
		{"", "", "", "", false}, {"text", "", "text", "text", false},
		{"/a/b/..", "/a/b", "..", "/a", false}, {"/a/..", "/a", "..", "/", false},
		{"/a/../", "/", "", "/", true}, {"/.", "/", ".", "/", false},
		{"C:/a/..", `C:\a`, "..", `C:\`, false}, {"~/a/..", "~/a", "..", "~", false},
		{"C:", `C:\`, "", `C:\`, true}, {"~", "~", "", "~", false},
		{`\\srv\share`, `\\srv\share`, "", `\\srv\share`, false},
		{`\\srv\share\..`, `\\srv\share`, "..", `\\srv\share`, false},
	} {
		p := SplitInput(tc.raw, "", StyleAuto)
		if p.Dir != tc.dir || p.Query != tc.query || p.FullTarget != tc.target || p.HasTrailingSep != tc.trailing {
			t.Errorf("SplitInput(%q) = %+v, want %+v", tc.raw, p, tc)
		}
	}
}

func TestWindowsSegmentSpelling(t *testing.T) {
	const target = `C:\K\ data`
	for _, raw := range []string{"C:/K/ data", " data"} {
		p := SplitInput(raw, `C:\K`, StyleWindows)
		entered := SplitInput(raw+"/", `C:\K`, StyleWindows)
		if p.Query != " data" || p.FullTarget != target || entered.Dir != target {
			t.Errorf("editing %+v, entered %+v, want %q", p, entered, target)
		}
	}
	for _, home := range []string{"", `C:\k`} {
		crumbs := Breadcrumbs(target+`\child`, home, StyleWindows)
		if len(crumbs) < 2 || !EqualPath(crumbs[len(crumbs)-2].Path, target, StyleWindows) || !EqualPath(crumbs[len(crumbs)-1].Path, target+`\child`, StyleWindows) {
			t.Errorf("home %q: %+v", home, crumbs)
		}
	}
	if got := Normalize("C:/log /sub /", StyleWindows); got != `C:\log\sub` || Normalize(got, StyleWindows) != got {
		t.Errorf("inconsistent normalization: %q", got)
	}
	var c FilterCache
	c.SetEntries(2, StyleWindows, func(i int) EntryDescriptor { return EntryDescriptor{Name: []string{"data", " data"}[i]} })
	if got := c.FindSiblingIndex(" data", StyleWindows); got != 1 {
		t.Errorf("sibling index = %d, want 1", got)
	}
}

func TestRootRoundTrip(t *testing.T) {
	for _, tc := range []struct{ root, path, relative string }{
		{`\`, `\\srv\share\dir`, `\\srv\share\dir`}, {`\`, `\dir`, "dir"},
		{`\\SRV\share`, `\\srv\share\dir`, "dir"},
		{"/repo", "/repo/~/f", "./~/f"}, {"/repo", "/repo/C:/f", "./C:/f"},
		{`C:\root`, `C:\root\ foo`, " foo"},
	} {
		rel := RelativeToRoot(tc.root, tc.path, StyleAuto)
		if rel != tc.relative || Normalize(rel, StyleAuto) != rel || !EqualPath(JoinRoot(tc.root, rel, StyleAuto), tc.path, StyleAuto) {
			t.Errorf("relative to %q: %q -> %q, want %q", tc.root, tc.path, rel, tc.relative)
		}
	}
	if got := CompactHome(`\\srv\share\dir`, `\`, StyleWindows); got != `\\srv\share\dir` {
		t.Errorf("collapsed UNC to %q", got)
	}
}

func TestWindowsNamesAndPrefixes(t *testing.T) {
	for _, name := range []string{"COM¹", "com²", "LPT³.txt", "CONIN$", "conout$", "NUL .txt", "x.", "x "} {
		if got := ValidateEntryName(name, nil, StyleWindows); got != NameReserved {
			t.Errorf("%q: got %v, want reserved", name, got)
		}
	}
	for _, name := range []string{"COM10", "LPT⁴", "CONSOLE", "\tfoo", "foo\n"} {
		if got := ValidateEntryName(name, nil, StyleWindows); got != NameOK {
			t.Errorf("%q: got %v, want allowed", name, got)
		}
	}
	if ValidateEntryName("foo\tbar", nil, StyleWindows) != NameInvalidChars {
		t.Error("accepted embedded control character")
	}
	for _, pair := range [][2]string{{"Σ", "ς"}, {"İ", "i"}, {"K", "k"}} {
		child := NormalizeDrillPrefix(pair[0]+"/child", StyleWindows)
		prefix := NormalizeDrillPrefix(pair[1]+"/", StyleWindows)
		if strings.HasPrefix(child, prefix) != EqualPath(pair[0], pair[1], StyleWindows) {
			t.Errorf("membership disagrees for %q", pair)
		}
	}
}
