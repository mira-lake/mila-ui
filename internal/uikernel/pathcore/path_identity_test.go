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
	for _, q := range []string{" data", " data "} {
		if got := c.FindSiblingIndex(q, StyleWindows); got != 1 {
			t.Errorf("sibling index for %q = %d, want 1", q, got)
		}
	}
}

func TestRootRoundTrip(t *testing.T) {
	for _, tc := range []struct{ root, path, relative string }{
		{`\`, `\\srv\share\dir`, `\\srv\share\dir`}, {`\`, `\dir`, "dir"},
		{`\\SRV\share`, `\\srv\share\dir`, "dir"},
		{"/repo", "/repo/ C:/f", "./ C:/f"},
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

func TestLowercaseDrillPrefixes(t *testing.T) {
	for _, dir := range []string{"Über", "Été", "Σ", "Папка"} {
		prefix := NormalizeDrillPrefix(strings.ToLower(dir)+"/", StyleWindows)
		child := NormalizeDrillPrefix(dir+`\doc.md`, StyleWindows)
		if rest, ok := strings.CutPrefix(strings.ToLower(child), prefix); !ok || rest != "doc.md" {
			t.Errorf("prefix %q did not match %q", prefix, child)
		}
	}
}

func TestPOSIXDriveSpelling(t *testing.T) {
	for _, raw := range []string{"C:/f", "C:/f/", "./C:/f", "C://f", "C:/a/../f", "C:", "./C:"} {
		want := "./C:/f"
		if strings.HasSuffix(raw, ":") {
			want = "./C:"
		}
		if key := CanonicalPathKey(raw, StylePOSIX); key != want || !EqualPath(raw, want, StylePOSIX) || WithTrailingSep(raw, StylePOSIX) != want+"/" {
			t.Errorf("%q: key %q, want %q", raw, key, want)
		}
	}
	if parent, ok := Parent("C:/f", StylePOSIX); !ok || parent != "./C:" {
		t.Errorf("parent = %q, %t", parent, ok)
	}
}

func TestWindowsUnicodeSpaces(t *testing.T) {
	for _, suffix := range []string{"\u3000", "\u00a0"} {
		const root = `C:\work`
		if got := Normalize(root+"/"+suffix, StyleWindows); got != root+"\\"+suffix {
			t.Errorf("changed anchored whitespace component to %q", got)
		}
		name := "report" + suffix
		path := root + `\` + name
		p := SplitInput(path, "", StyleWindows)
		if p.Query != name || p.FullTarget != path || Join(root, name, StyleWindows) != path || EqualPath(path, root+`\report`, StyleWindows) {
			t.Errorf("changed spelling of %q: %+v", path, p)
		}
		crumbs := Breadcrumbs(path+`\leaf`, "", StyleWindows)
		if len(crumbs) != 4 || crumbs[2].Path != path {
			t.Errorf("crumbs for %q: %+v", path, crumbs)
		}
		var c FilterCache
		read := func(int) EntryDescriptor { return EntryDescriptor{Name: "a.go" + suffix} }
		c.SetEntries(1, StyleWindows, read)
		rows, _ := c.Filter(root, FilterOptions{FileMode: true, AllowedExtensions: []string{"go"}}, StyleWindows, 0, nil, read)
		if len(rows) != 0 {
			t.Errorf("unexpected extension match with suffix %q", suffix)
		}
	}
}

func TestWindowsCreationSpelling(t *testing.T) {
	for _, name := range []string{"CONIN$.txt", "conout$.log", "CONıN$"} {
		if got := ValidateEntryName(name, nil, StyleWindows); got != NameOK {
			t.Errorf("%q: got %v", name, got)
		}
	}
	if ValidateEntryName(" CON", nil, StyleWindows) != NameReserved {
		t.Error("inline draft must validate trimmed name")
	}
	for _, status := range []LoadStatus{LoadReady, LoadNotFound} {
		p := SplitInput(`C:\work\ CON`, "", StyleWindows)
		got := ResolveTarget(TargetInput{Parts: p, Style: p.Style, Status: status, CreatePolicy: CreateAuto})
		if !got.CanConfirm || !got.WillCreate || got.Name != " CON" || got.Path != p.FullTarget {
			t.Errorf("status %d: %+v", status, got)
		}
	}
}

func TestPOSIXBackslashLeaf(t *testing.T) {
	const name = "a\\b"
	path := Join("/work", name, StylePOSIX)
	parts := SplitInput(path, "", StylePOSIX)
	if path != "/work/"+name || Normalize(path, StylePOSIX) != path || parts.Query != name {
		t.Fatalf("backslash lost in path %q or split %+v", path, parts)
	}
	if got := ValidateEntryName(name, nil, StylePOSIX); got != NameOK {
		t.Errorf("POSIX validation = %v, want NameOK", got)
	}
	if got := ValidateEntryName(name, nil, StyleWindows); got != NameInvalidChars {
		t.Errorf("Windows validation = %v, want NameInvalidChars", got)
	}
	for _, status := range []LoadStatus{LoadReady, LoadNotFound} {
		got := ResolveTarget(TargetInput{Parts: parts, Style: StylePOSIX, Status: status, CreatePolicy: CreateAuto})
		if !got.WillCreate || got.Path != path {
			t.Errorf("status %d: auto creation = %+v", status, got)
		}
	}
}

func TestWindowsSiblingTrailingSpaces(t *testing.T) {
	names := []string{" log", "log\u00a0", "LOG  "}
	var c FilterCache
	c.SetEntries(len(names), StyleWindows, func(i int) EntryDescriptor { return EntryDescriptor{Name: names[i]} })
	if got := ValidateEntryName("log", names[:2], StyleWindows); got != NameOK {
		t.Errorf("leading or non-ASCII space collapsed: %v", got)
	}
	if got := ValidateEntryName("log", names, StyleWindows); got != NameDuplicate {
		t.Errorf("Windows duplicate = %v, want NameDuplicate", got)
	}
	for _, q := range []string{"log", "Log "} {
		if got := c.FindSiblingIndex(q, StyleWindows); got != 2 {
			t.Errorf("sibling %q = %d, want 2", q, got)
		}
	}
	if got := c.FindSiblingIndex("LOG", StylePOSIX); got != -1 {
		t.Errorf("POSIX sibling = %d, want -1", got)
	}
	var tracker CreateTracker
	tracker.BeginRequest(1, "C:/base", "log", "", StyleWindows)
	reply := tracker.ApplyResult(CreateResultInput{RequestID: 1, CreatedPath: "C:/base/log", EntryName: names[2]}, nil, "C:/base", StyleWindows)
	if reply.Kind != CreateCompleted {
		t.Errorf("creation reply = %+v", reply)
	}
}

func TestParentStopsAtUnresolvedSteps(t *testing.T) {
	for _, style := range []Style{StylePOSIX, StyleWindows} {
		parent := Normalize("../../", style)
		if got, ok := Parent(parent, style); ok || got != parent {
			t.Errorf("parent of %q = %q, %t", parent, got, ok)
		}
		if got, ok := Parent("../../child", style); !ok || got != parent {
			t.Errorf("child below %q returned %q, %t", parent, got, ok)
		}
	}
}

func TestRevealHiddenWindowsPathAfterRefresh(t *testing.T) {
	for _, path := range []string{"C:/work/.Cache", ""} {
		entries := []EntryDescriptor{{Name: ".Cache", Path: path, IsDir: true}, {Name: "visible", IsDir: true}}
		read := func(i int) EntryDescriptor { return entries[i] }
		for _, n := range []int{1, 2} {
			var cache FilterCache
			cache.SetEntries(n, StyleWindows, read)
			opts := FilterOptions{RevealPath: "C:/Work/.cache"}
			rows, hidden := cache.Filter("C:/work", opts, StyleWindows, 0, nil, read)
			if len(rows) != n || hidden != 0 {
				t.Errorf("path=%q count=%d: visible=%d hidden=%d", path, n, len(rows), hidden)
			}
			if _, hidden := cache.Filter("C:/work", opts, StylePOSIX, 0, nil, read); hidden != 1 {
				t.Error("POSIX reveal ignored case")
			}
		}
	}
}

func TestParentNormalizesDriveHintAndRejectsBlankParent(t *testing.T) {
	// POSIX parent resembling a Windows drive must keep protective "./" spelling.
	parent, changed := Parent("C: /a", StylePOSIX)
	if !changed || parent != "./C: " || Normalize(parent, StylePOSIX) != parent {
		t.Fatalf("Parent(\"C: /a\", StylePOSIX) = (%q, %v), want (\"./C: \", true)", parent, changed)
	}
	parts := SplitInput("C: /a", "", StylePOSIX)
	if parts.Dir != "./C: " || parts.Query != "a" || parts.FullTarget != "C: /a" {
		t.Fatalf("SplitInput(\"C: /a\", \"\", StylePOSIX) = %+v", parts)
	}

	// Paths whose parent prefix is whitespace-only cannot step up to a blank path.
	for _, tc := range []struct {
		raw   string
		style Style
	}{
		{"   /a", StylePOSIX},
		{"\t\\a", StyleWindows},
	} {
		p, ok := Parent(tc.raw, tc.style)
		if ok || p != tc.raw || Normalize(p, tc.style) != p {
			t.Fatalf("Parent(%q, %v) = (%q, %v), want (%q, false)", tc.raw, tc.style, p, ok, tc.raw)
		}
		sp := SplitInput(tc.raw, "", tc.style)
		if sp.Dir != "" {
			t.Fatalf("SplitInput(%q, \"\", %v).Dir = %q, want empty", tc.raw, tc.style, sp.Dir)
		}
		if _, _, stepped := StepUpSegment(tc.raw+Separator(tc.style), tc.style, false); stepped {
			t.Fatalf("StepUpSegment(%q, allowEmptyRoot=false) unexpectedly stepped into blank parent", tc.raw)
		}
	}
}

func TestJoinRootUsesRootStyleForPOSIXBackslashChild(t *testing.T) {
	const root = "/repo"
	const full = `/repo/\foo`
	rel := RelativeToRoot(root, full, StyleAuto)
	if rel != `\foo` {
		t.Fatalf("RelativeToRoot(%q, %q, StyleAuto) = %q, want %q", root, full, rel, `\foo`)
	}
	if got := JoinRoot(root, rel, StyleAuto); got != full {
		t.Fatalf("JoinRoot(%q, %q, StyleAuto) = %q, want %q", root, rel, got, full)
	}
}

func TestJoinRootAutoPreservesExplicitWindowsAnchorsAndDisambiguatesPOSIXUNC(t *testing.T) {
	// StyleAuto: explicit Windows drive/UNC/home absolute paths must pass through unchanged even with POSIX roots.
	for _, root := range []string{"/repo", "~/repo", "~"} {
		for _, ext := range []string{`C:\foo`, `C:/foo`, `\\srv\share`, `~\a\b`} {
			if got := JoinRoot(root, ext, StyleAuto); got != ext {
				t.Errorf("JoinRoot(%q, %q, StyleAuto) = %q, want %q", root, ext, got, ext)
			}
			if got := RelativeToRoot(root, ext, StyleAuto); got != ext {
				t.Errorf("RelativeToRoot(%q, %q, StyleAuto) = %q, want %q", root, ext, got, ext)
			}
		}
	}
	// Reverse direction: Windows root with POSIX absolute path stays unchanged.
	for _, ext := range []string{"/foo", "~/foo"} {
		if got := JoinRoot(`C:\repo`, ext, StyleAuto); got != ext {
			t.Errorf("JoinRoot(C:\\repo, %q, StyleAuto) = %q, want %q", ext, got, ext)
		}
		if got := RelativeToRoot(`C:\repo`, ext, StyleAuto); got != ext {
			t.Errorf("RelativeToRoot(C:\\repo, %q, StyleAuto) = %q, want %q", ext, got, ext)
		}
	}
	// Explicit StylePOSIX is never overridden by Windows anchor rules.
	for _, child := range []string{`C:\foo`, `C:/foo`, `\\srv\share`, `~\a\b`} {
		want := "/repo/" + child
		if got := JoinRoot("/repo", child, StylePOSIX); got != want {
			t.Errorf("JoinRoot(/repo, %q, StylePOSIX) = %q, want %q", child, got, want)
		}
	}
	// Literal UNC-like and Windows-home-like children under POSIX roots are disambiguated
	// with "./", remain stable under Normalize(rel, StyleAuto), and round-trip via JoinRoot.
	for _, tc := range []struct {
		root, full, wantRel string
	}{
		{"/repo", `/repo/\\srv\share`, `./\\srv\share`},
		{"/repo", `/repo/\\foo`, `./\\foo`},
		{"/repo", `/repo/~\a\b`, `./~\a\b`},
		{"/repo", `/repo/~/a\b`, `./~/a\b`},
		{"~/repo", `~/repo/\\srv\share`, `./\\srv\share`},
		{"~/repo", `~/repo/~\a\b`, `./~\a\b`},
		{"~", `~/\\srv\share`, `./\\srv\share`},
		{"~", `~/~\a\b`, `./~\a\b`},
	} {
		rel := RelativeToRoot(tc.root, tc.full, StyleAuto)
		if rel != tc.wantRel {
			t.Errorf("RelativeToRoot(%q, %q, StyleAuto) = %q, want %q", tc.root, tc.full, rel, tc.wantRel)
		}
		normRel := Normalize(rel, StyleAuto)
		if normRel != rel {
			t.Errorf("Normalize(%q, StyleAuto) = %q, want stable %q", rel, normRel, rel)
		}
		if got := JoinRoot(tc.root, normRel, StyleAuto); got != tc.full {
			t.Errorf("JoinRoot(%q, %q, StyleAuto) = %q, want %q", tc.root, normRel, got, tc.full)
		}
	}
	// Plain mixed-separator Windows relative paths still detect as Windows.
	if got := DetectStyle(`./a\b`); got != StyleWindows {
		t.Errorf("DetectStyle(\"./a\\\\b\") = %v, want StyleWindows", got)
	}
	if got := Normalize(" /../\\\\srv\\share", StyleAuto); got != `./\\srv\share` || Normalize(got, StyleAuto) != got {
		t.Errorf("Normalize(\" /../\\\\\\\\srv\\\\share\", StyleAuto) = %q (re-norm=%q), want stable ./\\\\srv\\share", got, Normalize(got, StyleAuto))
	}
}

func TestBareHomeRootRoundTrip(t *testing.T) {
	// Bare "~" root keeps POSIX home semantics under StyleAuto.
	for _, tc := range []struct {
		root, full, wantRel string
	}{
		{"~", `~/\foo`, `\foo`},
		{"~", `~/a\b`, `a\b`},
		{"~/repo", `~/repo/\foo`, `\foo`},
		{"~/repo", `~/repo/a\b`, `a\b`},
	} {
		rel := RelativeToRoot(tc.root, tc.full, StyleAuto)
		if rel != tc.wantRel {
			t.Errorf("RelativeToRoot(%q, %q, StyleAuto) = %q, want %q", tc.root, tc.full, rel, tc.wantRel)
		}
		if got := JoinRoot(tc.root, rel, StyleAuto); got != tc.full {
			t.Errorf("JoinRoot(%q, %q, StyleAuto) = %q, want %q", tc.root, rel, got, tc.full)
		}
	}
	// Explicit StyleWindows keeps Windows home semantics.
	if rel := RelativeToRoot("~", `~\a\b`, StyleWindows); rel != `a\b` {
		t.Fatalf("RelativeToRoot(~, ~\\a\\b, StyleWindows) = %q, want a\\b", rel)
	}
	if got := JoinRoot("~", `a\b`, StyleWindows); got != `~\a\b` {
		t.Fatalf("JoinRoot(~, a\\b, StyleWindows) = %q, want ~\\a\\b", got)
	}
}

func TestBreadcrumbsProtectRelativePrefixAndSkipBlankAncestors(t *testing.T) {
	// POSIX "C: /a": first breadcrumb keeps display label "C: " and protects target path as "./C: ".
	full := Breadcrumbs("C: /a", "", StylePOSIX)
	if len(full) != 2 || full[0].Label != "C: " || full[0].Path != "./C: " || full[1].Label != "a" || full[1].Path != "C: /a" {
		t.Fatalf("Breadcrumbs(\"C: /a\") = %+v", full)
	}
	if got := Normalize(full[0].Path, StyleAuto); got != "./C: " {
		t.Fatalf("Normalize(first.Path, StyleAuto) = %q, want ./C: ", got)
	}
	deepDrive := "C: /a/b/c/d/e"
	compactDrive := CompactBreadcrumbs(deepDrive, "", StylePOSIX)
	if len(compactDrive) != 6 || compactDrive[0].Label != "C: " || compactDrive[0].Path != "./C: " ||
		compactDrive[1] != (Segment{}) || compactDrive[5].Label != "e" || compactDrive[5].Path != deepDrive {
		t.Fatalf("CompactBreadcrumbs(%q) = %+v", deepDrive, compactDrive)
	}

	// Whitespace-only leading relative ancestors are omitted in both full and compact forms.
	for _, tc := range []struct {
		raw, deep, wantFirst, wantDeepLast string
		style                              Style
	}{
		{"   /a", "   /a/b/c/d/e/f", "   /a", "   /a/b/c/d/e/f", StylePOSIX},
		{"\t\\a", "\t\\a\\b\\c\\d\\e\\f", "\t\\a", "\t\\a\\b\\c\\d\\e\\f", StyleWindows},
	} {
		segs := Breadcrumbs(tc.raw, "", tc.style)
		if len(segs) != 1 || segs[0].Label != "a" || segs[0].Path != tc.wantFirst {
			t.Fatalf("Breadcrumbs(%q, %v) = %+v, want single segment a -> %q", tc.raw, tc.style, segs, tc.wantFirst)
		}
		comp := CompactBreadcrumbs(tc.deep, "", tc.style)
		if len(comp) != 6 || comp[0].Label != "a" || comp[0].Path != tc.wantFirst ||
			comp[1] != (Segment{}) || comp[5].Label != "f" || comp[5].Path != tc.wantDeepLast {
			t.Fatalf("CompactBreadcrumbs(%q, %v) = %+v", tc.deep, tc.style, comp)
		}
		for i, seg := range comp {
			if i == 1 {
				continue
			}
			if Normalize(seg.Path, tc.style) != seg.Path {
				t.Fatalf("compact[%d].Path=%q not normalized", i, seg.Path)
			}
		}
	}
}
