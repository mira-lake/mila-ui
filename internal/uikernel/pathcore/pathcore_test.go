package pathcore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDetectAndNormalizePaths(t *testing.T) {
	cases := []struct {
		raw   string
		style Style
		want  string
	}{
		{"/", StylePOSIX, "/"},
		{"/a/..", StylePOSIX, "/"},
		{"a/..", StylePOSIX, "."},
		{"///opt//services/./api/", StylePOSIX, "/opt/services/api"},
		{"/opt/services/../work", StylePOSIX, "/opt/work"},
		{"/../../etc", StylePOSIX, "/etc"},
		{"~", StylePOSIX, "~"},
		{"~/", StylePOSIX, "~"},
		{"~/workspaces//mila-ui/", StylePOSIX, "~/workspaces/mila-ui"},
		{"~/../..", StylePOSIX, "~"},
		{`c:\Projects\mila-ui\`, StyleAuto, `C:\Projects\mila-ui`},
		{`C:/Projects/a/../b`, StyleAuto, `C:\Projects\b`},
		{`C:\..\..\`, StyleWindows, `C:\`},
		{`C:`, StyleWindows, `C:\`},
		{`.\C:`, StyleWindows, `C:\`},
		{`dir\..\c:`, StyleWindows, `C:\`},
		{`.\c:\child`, StyleWindows, `C:\child`},
		{"   /a/..", StylePOSIX, ""},
		{`\`, StyleWindows, `\`},
		{`\a\..`, StyleWindows, `\`},
		{`~\a\..`, StyleWindows, "~"},
		{`a\..`, StyleWindows, "."},
		{`\\`, StyleWindows, `\\`},
		{`\\fileserver\`, StyleWindows, `\\fileserver`},
		{`\\fileserver\share\team\..\docs\`, StyleAuto, `\\fileserver\share\docs`},
		{`\\fileserver\share\..`, StyleWindows, `\\fileserver\share`},
	}
	for _, tc := range cases {
		if got := Normalize(tc.raw, tc.style); got != tc.want {
			t.Errorf("Normalize(%q, %v) = %q, want %q", tc.raw, tc.style, got, tc.want)
		}
	}
}

func TestCollapsedDriveAndSpaceBreadcrumbs(t *testing.T) {
	for _, raw := range []string{`.\C:`, `dir\..\c:`, `.\c:\child`} {
		segs := Breadcrumbs(raw, "", StyleWindows)
		if len(segs) == 0 || !segs[0].IsRoot || segs[0].Path != `C:\` || segs[len(segs)-1].Path != Normalize(raw, StyleWindows) {
			t.Errorf("drive breadcrumbs for %q = %+v", raw, segs)
		}
	}
	want := []Segment{{Label: "a", Path: "   /a"}}
	if got := Breadcrumbs("   /a", "", StylePOSIX); !slices.Equal(got, want) {
		t.Errorf("space directory breadcrumbs = %+v, want %+v", got, want)
	}
	wantAbs := []Segment{{Label: "/", Path: "/", IsRoot: true}, {Label: "   ", Path: "/   "}, {Label: "a", Path: "/   /a"}}
	if got := Breadcrumbs("/   /a", "", StylePOSIX); !slices.Equal(got, wantAbs) {
		t.Errorf("absolute space directory breadcrumbs = %+v, want %+v", got, wantAbs)
	}
}

func TestWindowsFoldedSuffixUsesTargetBoundaries(t *testing.T) {
	for _, tc := range []struct{ path, parent, tail string }{
		{`C:\K\子\file`, `C:\K`, `子\file`}, {`C:\K\子\file`, `C:\K`, `子\file`},
		{`C:\Key`, `C:\K`, ""},
	} {
		got, ok := trimPathPrefix(Normalize(tc.path, StyleWindows), Normalize(tc.parent, StyleWindows), StyleWindows)
		if got != tc.tail || ok != (tc.tail != "") {
			t.Errorf("suffix of %q below %q = %q, %t", tc.path, tc.parent, got, ok)
		}
	}
}

func FuzzPathContracts(f *testing.F) {
	f.Add("   /a/..", "a")
	f.Add("\u00a0/", "a")
	f.Add("./\u00a0", "a")
	f.Add("C:/ dir / child", "child")
	f.Add("/repo/~/child", "~")
	f.Add(`.\c:\K\子`, "k")
	f.Add(`\\srv\share\..\文`, "文")
	f.Fuzz(func(t *testing.T, raw, query string) {
		if len(raw)+len(query) > 512 {
			return
		}
		for _, style := range []Style{StylePOSIX, StyleWindows} {
			norm := Normalize(raw, style)
			crumbs := Breadcrumbs(raw, "", style)
			root := "/"
			if style == StyleWindows {
				root = `C:\`
			}
			if again := Normalize(norm, style); norm != again {
				t.Fatalf("style %d: %q normalized to %q then %q", style, raw, norm, again)
			}
			if (len(crumbs) == 0) != (norm == "") || len(crumbs) > 0 && crumbs[len(crumbs)-1].Path != norm {
				t.Fatalf("style %d: breadcrumbs %+v for %q, want tail %q", style, crumbs, raw, norm)
			}
			parent := Join(root, raw, style)
			child := Join(parent, "leaf", style)
			if tail, ok := trimPathPrefix(child, parent, style); !ok || Join(parent, tail, style) != child {
				t.Fatalf("style %d: suffix %q below %q did not restore %q", style, tail, parent, child)
			}
		}
		_, spans, _ := fuzzyMatchPreparedInto(raw, "", prepareQuery(query), nil)
		prev, n := 0, utf8.RuneCountInString(raw)
		for _, s := range spans {
			if s.Start < prev || s.Start >= s.End || s.End > n {
				t.Fatalf("unordered or out-of-range spans %+v for %q", spans, raw)
			}
			prev = s.End
		}
	})
}

func TestParentAndRoots(t *testing.T) {
	cases := []struct {
		raw     string
		style   Style
		parent  string
		canGoUp bool
	}{
		{"/opt/services/api", StylePOSIX, "/opt/services", true},
		{"/opt", StylePOSIX, "/", true},
		{"/", StylePOSIX, "/", false},
		{"~/workspaces/app", StylePOSIX, "~/workspaces", true},
		{"~/workspaces", StylePOSIX, "~", true},
		{"~", StylePOSIX, "~", false},
		{`C:\Projects\app`, StyleWindows, `C:\Projects`, true},
		{`C:\Projects`, StyleWindows, `C:\`, true},
		{`C:\`, StyleWindows, `C:\`, false},
		{`\\srv\share\a`, StyleWindows, `\\srv\share`, true},
		{`\\srv\share`, StyleWindows, `\\srv\share`, false},
	}
	for _, tc := range cases {
		parent, ok := Parent(tc.raw, tc.style)
		if parent != tc.parent || ok != tc.canGoUp {
			t.Errorf("Parent(%q) = (%q, %v), want (%q, %v)", tc.raw, parent, ok, tc.parent, tc.canGoUp)
		}
		if IsRoot(tc.raw, tc.style) == tc.canGoUp {
			t.Errorf("IsRoot(%q) = %v, expected %v", tc.raw, !tc.canGoUp, !tc.canGoUp)
		}
	}
}

func TestSplitInput(t *testing.T) {
	p := SplitInput("~/workspaces/mila-ui/", "~/workspaces", StylePOSIX)
	if p.Dir != "~/workspaces/mila-ui" || p.Query != "" || !p.HasTrailingSep || p.FullTarget != "~/workspaces/mila-ui" {
		t.Fatalf("unexpected trailing slash split: %+v", p)
	}

	p = SplitInput("~/workspaces/mila-ui/pa", "~/workspaces/mila-ui", StylePOSIX)
	if p.Dir != "~/workspaces/mila-ui" || p.Query != "pa" || p.HasTrailingSep || p.FullTarget != "~/workspaces/mila-ui/pa" {
		t.Fatalf("unexpected filter split: %+v", p)
	}

	p = SplitInput(".env", "~/workspaces/mila-ui", StylePOSIX)
	if p.Dir != "~/workspaces/mila-ui" || p.Query != ".env" || !p.IsRelative || p.FullTarget != "~/workspaces/mila-ui/.env" {
		t.Fatalf("unexpected relative filter split: %+v", p)
	}

	p = SplitInput(`D:\Work\mi`, `D:\Work`, StyleAuto)
	if p.Style != StyleWindows || p.Dir != `D:\Work` || p.Query != "mi" || p.FullTarget != `D:\Work\mi` {
		t.Fatalf("unexpected Windows split: %+v", p)
	}

	p = SplitInput("/", "/opt", StylePOSIX)
	if p.Dir != "/" || p.Query != "" || !p.HasTrailingSep {
		t.Fatalf("unexpected root split: %+v", p)
	}
}

func TestBreadcrumbsAndHomeCollapsing(t *testing.T) {
	segs := Breadcrumbs("/opt/dev/workspaces/mila-ui", "/opt/dev", StylePOSIX)
	wantLabels := []string{"~", "workspaces", "mila-ui"}
	wantPaths := []string{"/opt/dev", "/opt/dev/workspaces", "/opt/dev/workspaces/mila-ui"}
	if len(segs) != len(wantLabels) {
		t.Fatalf("got %d segments: %+v", len(segs), segs)
	}
	for i := range segs {
		if segs[i].Label != wantLabels[i] || segs[i].Path != wantPaths[i] {
			t.Errorf("seg[%d] = %+v, want label=%q path=%q", i, segs[i], wantLabels[i], wantPaths[i])
		}
	}
	if !segs[0].IsHome {
		t.Error("expected first collapsed segment to be marked IsHome")
	}

	winSegs := Breadcrumbs(`C:\Work\alpha\ui`, "", StyleWindows)
	if len(winSegs) != 4 || winSegs[0].Label != `C:\` || !winSegs[0].IsRoot || winSegs[3].Path != `C:\Work\alpha\ui` {
		t.Fatalf("unexpected Windows breadcrumbs: %+v", winSegs)
	}
}

func TestFuzzyMatchAndSpans(t *testing.T) {
	scoreExact, spansExact, ok := fuzzyMatchPreparedInto("pathpicker", "", prepareQuery("pathpicker"), nil)
	if !ok || scoreExact < 900 || !slices.Equal(spansExact, []MatchSpan{{0, 10}}) {
		t.Fatalf("exact match failed: score=%d spans=%v ok=%v", scoreExact, spansExact, ok)
	}

	scorePrefix, _, ok := fuzzyMatchPreparedInto("pathpicker", "", prepareQuery("path"), nil)
	scoreSub, spansSub, ok2 := fuzzyMatchPreparedInto("my-path-picker", "", prepareQuery("pp"), nil)
	if !ok || !ok2 || scorePrefix <= scoreSub {
		t.Fatalf("ranking broken: prefix=%d sub=%d", scorePrefix, scoreSub)
	}
	if len(spansSub) == 0 {
		t.Fatalf("expected non-empty fuzzy spans for 'pp' in 'my-path-picker'")
	}

	if _, _, matched := fuzzyMatchPreparedInto("README.md", "", prepareQuery("xyz"), nil); matched {
		t.Fatal("unexpected match for non-matching query")
	}
}

func TestHiddenAndFilterAndSort(t *testing.T) {
	entries := []EntryDescriptor{
		{Name: "README.md", IsDir: false},
		{Name: ".git", IsDir: true},
		{Name: "ui", IsDir: true, Favorite: true},
		{Name: "cmd", IsDir: true},
		{Name: "go.mod", IsDir: false},
	}
	readAt := func(i int) EntryDescriptor { return entries[i] }
	idx := BuildEntryIndex(len(entries), StylePOSIX, readAt)

	// Directory mode hiding files and dotfiles.
	got, hidden, _ := filterIndex(idx, "", FilterOptions{}, StylePOSIX, nil, readAt)
	if hidden != 1 || len(got) != 2 || got[0].Index != 2 || got[1].Index != 3 {
		t.Fatalf("dir mode default = %+v (hidden=%d)", got, hidden)
	}

	// Leading dot query reveals dotfiles temporarily.
	got, hidden, _ = filterIndex(idx, "", FilterOptions{Query: ".g"}, StylePOSIX, nil, readAt)
	if hidden != 0 || len(got) != 1 || got[0].Index != 1 {
		t.Fatalf("leading dot reveal failed: %+v (hidden=%d)", got, hidden)
	}

	// Directory mode with context files places files after folders as non-selectable context rows.
	got, _, _ = filterIndex(idx, "", FilterOptions{ShowFilesInDirectoryMode: true}, StylePOSIX, nil, readAt)
	if len(got) != 4 || !got[0].Selectable || !got[1].Selectable || got[2].Selectable || !got[2].ContextRow {
		t.Fatalf("context files ordering wrong: %+v", got)
	}

	// File mode with extension filter keeps folders for browsing and filters files.
	got, _, _ = filterIndex(idx, "", FilterOptions{FileMode: true, AllowedExtensions: []string{"md"}}, StylePOSIX, nil, readAt)
	if len(got) != 3 || got[2].Index != 0 || !got[2].Selectable {
		t.Fatalf("file mode extension filter failed: %+v", got)
	}
}

func TestValidateEntryName(t *testing.T) {
	existing := []string{"docs", "UI"}
	if p := ValidateEntryName("   ", existing, StylePOSIX); p != NameEmpty {
		t.Fatalf("empty got %v", p)
	}
	if p := ValidateEntryName("..", existing, StylePOSIX); p != NameDotSegment {
		t.Fatalf("dot got %v", p)
	}
	if p := ValidateEntryName("a/b", existing, StylePOSIX); p != NameInvalidChars {
		t.Fatalf("slash got %v", p)
	}
	if p := ValidateEntryName("docs", existing, StylePOSIX); p != NameDuplicate {
		t.Fatalf("dup posix got %v", p)
	}
	if p := ValidateEntryName("ui", existing, StyleWindows); p != NameDuplicate {
		t.Fatalf("case-insensitive dup windows got %v", p)
	}
	if p := ValidateEntryName("CON", existing, StyleWindows); p != NameReserved {
		t.Fatalf("reserved windows got %v", p)
	}
	if p := ValidateEntryName("feature-1", existing, StylePOSIX); p != NameOK {
		t.Fatalf("valid name failed: %v", p)
	}
}

func TestTrimPathPrefixAndCompactSize(t *testing.T) {
	tail, ok := trimPathPrefix(Normalize("~/workspaces/new-app/sub", StylePOSIX), Normalize("~/workspaces", StylePOSIX), StylePOSIX)
	if !ok || tail != "new-app/sub" {
		t.Fatalf("trimPathPrefix = (%q, %v)", tail, ok)
	}
	if got := FormatCompactSize(512); got != "512 B" {
		t.Errorf("FormatCompactSize(512) = %q", got)
	}
	if got := FormatCompactSize(14540); got != "14.2 KB" {
		t.Errorf("FormatCompactSize(14540) = %q", got)
	}
	if got := FormatCompactSize(150 * 1024); got != "150 KB" {
		t.Errorf("FormatCompactSize(150 KB) = %q", got)
	}
	if got := FormatCompactSize(5 * 1024 * 1024); got != "5.0 MB" {
		t.Errorf("FormatCompactSize(5 MB) = %q", got)
	}
	if got := FormatCompactSize(200 * 1024 * 1024); got != "200 MB" {
		t.Errorf("FormatCompactSize(200 MB) = %q", got)
	}
	if got := FormatCompactSize(3 * 1024 * 1024 * 1024); got != "3.0 GB" {
		t.Errorf("FormatCompactSize(3 GB) = %q", got)
	}
}

func TestSplitInputRelativeAndTrailingSeparator(t *testing.T) {
	p := SplitInput("sub/a", "/work", StylePOSIX)
	if p.Dir != "/work/sub" || p.Query != "a" || p.FullTarget != "/work/sub/a" || !p.IsRelative || p.HasTrailingSep {
		t.Fatalf("SplitInput(sub/a, /work) = %+v", p)
	}

	p = SplitInput("sub/", "/work", StylePOSIX)
	if p.Dir != "/work/sub" || p.Query != "" || p.FullTarget != "/work/sub" || !p.IsRelative || !p.HasTrailingSep {
		t.Fatalf("SplitInput(sub/, /work) = %+v", p)
	}

	p = SplitInput("../other/", "/work/a", StylePOSIX)
	if p.Dir != "/work/other" || p.Query != "" || p.FullTarget != "/work/other" || !p.IsRelative || !p.HasTrailingSep {
		t.Fatalf("SplitInput(../other/, /work/a) = %+v", p)
	}

	p = SplitInput(`sub\`, `C:\Work`, StyleWindows)
	if p.Dir != `C:\Work\sub` || p.Query != "" || p.FullTarget != `C:\Work\sub` || !p.IsRelative || !p.HasTrailingSep {
		t.Fatalf("SplitInput(sub\\, C:\\Work) = %+v", p)
	}
}

func TestPOSIXTrailingSpacePreservation(t *testing.T) {
	if got := Normalize("/dir/log ", StylePOSIX); got != "/dir/log " {
		t.Fatalf("Normalize POSIX trailing space = %q, want %q", got, "/dir/log ")
	}
	if got := Join("/dir", "log", StylePOSIX); got != "/dir/log" {
		t.Fatalf("Join log = %q", got)
	}
	if got := Join("/dir", "log ", StylePOSIX); got != "/dir/log " {
		t.Fatalf("Join 'log ' = %q, want %q", got, "/dir/log ")
	}
	if EqualPath("/dir/log", "/dir/log ", StylePOSIX) {
		t.Fatal("POSIX paths '/dir/log' and '/dir/log ' must not collide")
	}
	if got := BaseName("/dir/log ", StylePOSIX); got != "log " {
		t.Fatalf("BaseName('/dir/log ') = %q, want %q", got, "log ")
	}
	p := SplitInput("/dir/log ", "/dir", StylePOSIX)
	if p.Dir != "/dir" || p.Query != "log " || p.FullTarget != "/dir/log " {
		t.Fatalf("SplitInput('/dir/log ') = %+v", p)
	}
	if prob := ValidateEntryName("log ", []string{"log"}, StylePOSIX); prob != NameOK {
		t.Fatalf("POSIX 'log ' should not collide with 'log', got %v", prob)
	}
	if prob := ValidateEntryName("log ", []string{"log"}, StyleWindows); prob != NameReserved {
		t.Fatalf("Windows trailing space should remain NameReserved, got %v", prob)
	}
	if score, _, ok := fuzzyMatchPreparedInto("log ", "", prepareQuery("log "), nil); !ok || score != 1000 {
		t.Fatalf("fuzzyMatchPreparedInto('log ', 'log ') = (%d, %v)", score, ok)
	}
	if _, _, ok := fuzzyMatchPreparedInto("log", "", prepareQuery("log "), nil); ok {
		t.Fatal("fuzzyMatchPreparedInto('log', 'log ') should not match")
	}
}

func BenchmarkFilterAndSort10k(b *testing.B) {
	entries := make([]EntryDescriptor, 10000)
	for i := range entries {
		entries[i] = EntryDescriptor{
			Name:  fmt.Sprintf("service-%05d", i),
			IsDir: true,
		}
	}
	readAt := func(i int) EntryDescriptor { return entries[i] }
	idx := BuildEntryIndex(len(entries), StylePOSIX, readAt)
	b.Run("EmptyQuery", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got, _, _ := filterIndex(idx, "", FilterOptions{}, StylePOSIX, nil, readAt)
			if len(got) != 10000 {
				b.Fatalf("got %d", len(got))
			}
		}
	})
	b.Run("FuzzyQuery", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got, _, _ := filterIndex(idx, "", FilterOptions{Query: "srv999"}, StylePOSIX, nil, readAt)
			if len(got) == 0 {
				b.Fatal("expected matches")
			}
		}
	})
}

func TestUnicodeMatchKeepsOriginalRuneIndices(t *testing.T) {
	for _, cached := range []string{"", "i\u0307_x"} {
		_, spans, ok := fuzzyMatchPreparedInto("İ_X", cached, prepareQuery("x"), nil)
		if !ok || !slices.Equal(spans, []MatchSpan{{Start: 2, End: 3}}) {
			t.Fatalf("cached %q: spans %v, matched %v", cached, spans, ok)
		}
	}
	if _, _, ok := fuzzyMatchPreparedInto("istanbul", "", prepareQuery("İST"), nil); !ok {
		t.Fatal("dotted query did not match")
	}
}

func TestWindowsRootRelativeBreadcrumbs(t *testing.T) {
	want := []Segment{{Label: `\`, Path: `\`, IsRoot: true}, {Label: "foo", Path: `\foo`}, {Label: "bar", Path: `\foo\bar`}}
	if got := Breadcrumbs(`\foo\bar`, "", StyleWindows); !slices.Equal(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestNormalizePOSIXFastPathAndUnicodeParity(t *testing.T) {
	cases := []struct {
		raw       string
		style     Style
		wantNorm  string
		wantTrail string
	}{
		{"/", StylePOSIX, "/", "/"},
		{"//", StylePOSIX, "/", "/"},
		{"///", StylePOSIX, "/", "/"},
		{"~", StylePOSIX, "~", "~/"},
		{"~/", StylePOSIX, "~", "~/"},
		{"~//", StylePOSIX, "~", "~/"},
		{"~/a", StylePOSIX, "~/a", "~/a/"},
		{"~/a/", StylePOSIX, "~/a", "~/a/"},
		{"~foo", StylePOSIX, "~foo", "~foo/"},
		{"~foo/", StylePOSIX, "~foo", "~foo/"},
		{"~ ", StylePOSIX, "~ ", "~ /"},
		{".", StylePOSIX, ".", "./"},
		{"..", StylePOSIX, "..", "../"},
		{"...", StylePOSIX, "...", ".../"},
		{".hidden", StylePOSIX, ".hidden", ".hidden/"},
		{"./a", StylePOSIX, "a", "a/"},
		{"a/./b", StylePOSIX, "a/b", "a/b/"},
		{"a/../b", StylePOSIX, "b", "b/"},
		{"../a", StylePOSIX, "../a", "../a/"},
		{"/../a", StylePOSIX, "/a", "/a/"},
		{"src/FiLe-0000.Go", StylePOSIX, "src/FiLe-0000.Go", "src/FiLe-0000.Go/"},
		{"src/FiLe-0000.Go/", StylePOSIX, "src/FiLe-0000.Go", "src/FiLe-0000.Go/"},
		{"/dir/log ", StylePOSIX, "/dir/log ", "/dir/log /"},
		{" /a", StylePOSIX, " /a", " /a/"},
		{"a /b ", StylePOSIX, "a /b ", "a /b /"},
		{"   ", StylePOSIX, "", ""},
		{" /", StylePOSIX, "", ""},
		{"/ ", StylePOSIX, "/ ", "/ /"},
		{"src/文件.go", StylePOSIX, "src/文件.go", "src/文件.go/"},
		{"/目录/İ_X", StylePOSIX, "/目录/İ_X", "/目录/İ_X/"},
		{"~/日本語/テスト/", StylePOSIX, "~/日本語/テスト", "~/日本語/テスト/"},
		{"dir/Ärger/file ", StylePOSIX, "dir/Ärger/file ", "dir/Ärger/file /"},
		{`C:\Work\file.go`, StyleWindows, `C:\Work\file.go`, `C:\Work\file.go\`},
		{`c:/work/sub/`, StyleWindows, `C:\work\sub`, `C:\work\sub\`},
		{`\\server\share\dir\..\leaf`, StyleWindows, `\\server\share\leaf`, `\\server\share\leaf\`},
		{`C:\dir\log `, StyleWindows, `C:\dir\log`, `C:\dir\log\`},
	}
	for _, tc := range cases {
		if got := Normalize(tc.raw, tc.style); got != tc.wantNorm {
			t.Errorf("Normalize(%q, %v) = %q, want %q", tc.raw, tc.style, got, tc.wantNorm)
		}
		if got := WithTrailingSep(tc.raw, tc.style); got != tc.wantTrail {
			t.Errorf("WithTrailingSep(%q, %v) = %q, want %q", tc.raw, tc.style, got, tc.wantTrail)
		}
	}

	// Canonical POSIX paths must normalize with zero heap allocations.
	for _, raw := range []string{"/", "~", "src/FiLe-0000.Go", "/dir/log ", "~/a/b", "src/文件.go", "src/sub/"} {
		if allocs := testing.AllocsPerRun(50, func() {
			if Normalize(raw, StylePOSIX) == "" {
				t.Fatal("unexpected empty normalize")
			}
		}); allocs != 0 {
			t.Errorf("Normalize(%q, StylePOSIX) allocs = %.0f, want 0", raw, allocs)
		}
	}
	for _, raw := range []string{"/", "src/sub/", "~/a/", "src/文件/"} {
		if allocs := testing.AllocsPerRun(50, func() {
			if WithTrailingSep(raw, StylePOSIX) == "" {
				t.Fatal("unexpected empty WithTrailingSep")
			}
		}); allocs != 0 {
			t.Errorf("WithTrailingSep(%q, StylePOSIX) allocs = %.0f, want 0", raw, allocs)
		}
	}
}

func BenchmarkEmptyQuery(b *testing.B) {
	entries := make([]EntryDescriptor, 10000)
	for i := range entries {
		name := fmt.Sprintf("entry-%05d.txt", i)
		if i%100 == 0 {
			name += ".go"
		}
		entries[i] = EntryDescriptor{Name: name, Hidden: i%2 == 1}
	}
	readAt := func(i int) EntryDescriptor { return entries[i] }
	idx := BuildEntryIndex(len(entries), StylePOSIX, readAt)
	for _, tc := range []struct {
		name string
		opts FilterOptions
		want int
	}{
		{"All", FilterOptions{FileMode: true, ShowHidden: true}, 10000},
		{"Filtered", FilterOptions{FileMode: true, AllowedExtensions: []string{"go"}}, 100},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				rows, _, _ := filterIndex(idx, "", tc.opts, StylePOSIX, nil, readAt)
				if len(rows) != tc.want {
					b.Fatal(len(rows))
				}
			}
		})
	}
}

func TestJoinRootAndRelativeToRoot(t *testing.T) {
	joinCases := []struct {
		root, raw string
		style     Style
		want      string
	}{
		{"/workspace/demo", "", StyleAuto, ""},
		{"", "docs/guide.md", StyleAuto, "docs/guide.md"},
		{"/workspace/demo", "docs/guide.md", StyleAuto, "/workspace/demo/docs/guide.md"},
		{"/workspace/demo/", "docs/./guide.md", StyleAuto, "/workspace/demo/docs/guide.md"},
		{"/workspace/demo", "/other/file.go", StyleAuto, "/other/file.go"},
		{"/workspace/demo", "~/notes.md", StyleAuto, "~/notes.md"},
		{`C:\Work\Repo`, `src\main.go`, StyleAuto, `C:\Work\Repo\src\main.go`},
		{`C:\Work\Repo`, `D:\Other\main.go`, StyleAuto, `D:\Other\main.go`},
		{`\\server\share`, `dir\leaf.txt`, StyleAuto, `\\server\share\dir\leaf.txt`},
	}
	for _, tc := range joinCases {
		if got := JoinRoot(tc.root, tc.raw, tc.style); got != tc.want {
			t.Errorf("JoinRoot(%q, %q, %v) = %q, want %q", tc.root, tc.raw, tc.style, got, tc.want)
		}
	}

	relCases := []struct {
		root, raw string
		style     Style
		want      string
	}{
		{"/workspace/demo", "", StyleAuto, ""},
		{"", "/workspace/demo/a.go", StyleAuto, "/workspace/demo/a.go"},
		{"/workspace/demo", "docs/guide.md", StyleAuto, "docs/guide.md"},
		{"/workspace/demo", "/workspace/demo/docs/guide.md", StyleAuto, "docs/guide.md"},
		{"/workspace/demo/", "/workspace/demo/docs/./guide.md", StyleAuto, "docs/guide.md"},
		{"/workspace/demo", "/workspace/demo", StyleAuto, "/workspace/demo"},
		{"/workspace/demo", "/workspace/demo-other/a.go", StyleAuto, "/workspace/demo-other/a.go"},
		{"/", "/a/b.go", StyleAuto, "a/b.go"},
		{"/", "/", StyleAuto, "/"},
		{`C:\Work\Repo`, `c:\work\repo\src\main.go`, StyleAuto, `src\main.go`},
		{`C:\Work\Repo`, `c:\work\repo`, StyleAuto, `c:\work\repo`},
		{`C:\Work\Repo`, `C:\Work\Repo2\main.go`, StyleAuto, `C:\Work\Repo2\main.go`},
		{`C:\`, `c:\src\main.go`, StyleAuto, `src\main.go`},
		{`C:\`, `C:\`, StyleAuto, `C:\`},
		{`\\Server\Share`, `\\server\share\pkg\a.go`, StyleAuto, `pkg\a.go`},
	}
	for _, tc := range relCases {
		if got := RelativeToRoot(tc.root, tc.raw, tc.style); got != tc.want {
			t.Errorf("RelativeToRoot(%q, %q, %v) = %q, want %q", tc.root, tc.raw, tc.style, got, tc.want)
		}
	}
}

func TestFuzzyMatchUnicodeZeroAllocations(t *testing.T) {
	pqMiss := prepareQuery("zzz")
	pqHit := prepareQuery("doc")
	var spanBuf [8]MatchSpan

	if allocs := testing.AllocsPerRun(100, func() {
		_, _, ok := fuzzyMatchPreparedInto("文档_document.go", "", pqMiss, spanBuf[:0])
		if ok {
			t.Fatal("unexpected match")
		}
	}); allocs != 0 {
		t.Fatalf("unicode non-match allocated %.2f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		_, spans, ok := fuzzyMatchPreparedInto("文档_d_o_c.go", "", pqHit, spanBuf[:0])
		if !ok || len(spans) == 0 {
			t.Fatal("expected fuzzy subsequence match")
		}
	}); allocs != 0 {
		t.Fatalf("unicode fuzzy subsequence match allocated %.2f times/op, want 0", allocs)
	}

	t.Run("unicode_query_ascii_name", func(t *testing.T) {
		name := strings.Repeat("k", 80)
		if _, _, ok := fuzzyMatchPreparedInto(name, name, prepareQuery("K"), nil); !ok {
			t.Fatal("Kelvin sign should match k")
		}
		query := prepareQuery("文")
		if allocs := testing.AllocsPerRun(50, func() {
			if _, _, ok := fuzzyMatchPreparedInto(name, name, query, nil); ok {
				t.Fatal("unexpected match")
			}
		}); allocs != 0 {
			t.Fatalf("ASCII miss allocated %.2f times/op", allocs)
		}
	})

	// Long ASCII query (>32 bytes) against cached Unicode names must reuse
	// prepared query runes with zero per-candidate heap allocations.
	t.Run("long_ascii_query_cached_unicode", func(t *testing.T) {
		pqLong := prepareQuery(strings.Repeat("a", 64))
		names := []string{"文档甲.go", "文档乙.go", "项目说明.md", "配置文件.json"}
		if allocs := testing.AllocsPerRun(100, func() {
			for _, name := range names {
				if _, _, ok := fuzzyMatchPreparedInto(name, name, pqLong, spanBuf[:0]); ok {
					t.Fatal("unexpected long query match")
				}
			}
		}); allocs != 0 {
			t.Fatalf("long ASCII query against cached Unicode names allocated %.2f times/op, want 0", allocs)
		}
	})

	// Long Unicode name (>128 runes) with cached lowercase falls back to a
	// single conversion per string rather than repeated slice growth.
	t.Run("long_unicode_name_single_conversion", func(t *testing.T) {
		pqLong := prepareQuery(strings.Repeat("a", 64))
		longName := strings.Repeat("中文文件名", 30) + ".go"
		if allocs := testing.AllocsPerRun(50, func() {
			if _, _, ok := fuzzyMatchPreparedInto(longName, longName, pqLong, spanBuf[:0]); ok {
				t.Fatal("unexpected match on long Unicode name")
			}
		}); allocs > 2 {
			t.Fatalf("long Unicode name (>128 runes) allocated %.2f times/op, want <= 2", allocs)
		}
	})
}

func TestLongContiguousPriority(t *testing.T) {
	for _, unit := range []string{"a", "文"} {
		q := strings.Repeat(unit, 64)
		name := "x" + q + "-" + q
		for _, lower := range []string{"", name} {
			score, spans, ok := fuzzyMatchPreparedInto(name, lower, prepareQuery(q), nil)
			if !ok || score != 560 || !slices.Equal(spans, []MatchSpan{{66, 130}}) {
				t.Errorf("boundary for %q = %d, %v, %t", unit, score, spans, ok)
			}
		}
		if _, _, ok := fuzzyMatchPreparedInto(name, name, prepareQuery(q+"z"), nil); ok {
			t.Errorf("unexpected match for %q", unit)
		}
	}
}
