package pathcore

import "testing"

func TestStepSelectableIndex(t *testing.T) {
	odd := func(i int) bool { return i%2 == 1 }
	for _, tt := range []struct {
		count, current, delta int
		selectable            func(int) bool
		want                  int
	}{
		{5, -1, 1, odd, 1}, {5, -1, -1, odd, 3},
		{5, 3, 1, odd, 1}, {5, 1, -1, odd, 3},
		{5, 1, 0, odd, -1}, {1, 0, 1, odd, -1},
		{0, 1, 1, nil, -1}, {2, 1, 1, nil, 0},
	} {
		if got := StepSelectableIndex(tt.count, tt.current, tt.delta, tt.selectable); got != tt.want {
			t.Errorf("StepSelectableIndex(%d, %d, %d) = %d, want %d", tt.count, tt.current, tt.delta, got, tt.want)
		}
	}
	if n := testing.AllocsPerRun(100, func() { StepSelectableIndex(5, 1, 1, odd) }); n != 0 {
		t.Errorf("selectable step allocated %g times", n)
	}
}

func TestDetectInsertedDrillChar(t *testing.T) {
	for _, tt := range []struct {
		prev, cur string
		caret     int
		style     Style
		greater   bool
		want      rune
	}{
		{"@ui\nline 2", "@ui/\nline 2", 4, StylePOSIX, true, '/'},
		{"@中\nline 2", "@中>\nline 2", 5, StylePOSIX, true, '>'},
		{"中", "", 0, StylePOSIX, true, 0},
		{"x", "x/", 0, StylePOSIX, true, 0},
		{"x", "x/", 3, StylePOSIX, true, 0},
		{"x", "y/", 2, StylePOSIX, true, 0},
		{"x", "xc/", 3, StylePOSIX, true, 0},
		{"x", "x>", 2, StylePOSIX, false, 0},
		{"x", "x>", 2, StylePOSIX, true, '>'},
		{"x", "x\\", 2, StylePOSIX, true, 0},
		{"x", "x\\", 2, StyleWindows, true, '\\'},
	} {
		ch, ok := DetectInsertedDrillChar(tt.prev, tt.cur, tt.caret, tt.style, tt.greater)
		if ch != tt.want || ok != (tt.want != 0) {
			t.Errorf("insertion from %q to %q at %d = %q, %t, want %q", tt.prev, tt.cur, tt.caret, ch, ok, tt.want)
		}
	}
}

func TestStepUpSegment(t *testing.T) {
	for _, tt := range []struct {
		in, parent, exited string
		allowEmpty         bool
	}{
		{"/a/b/", "/a/", "/a/b", false},
		{"ui/composer/", "ui/", "ui/composer", true},
		{"ui/", "", "ui", true},
		{"ui/", "", "", false},
		{"../", "", "", true},
		{"../a/", "../", "../a", false},
		{"@d:", "", "", true},
		{"d:", "", "", true},
		{"/", "", "", true},
		{"~/", "", "", true},
		{"\\", "", "", true},
		{"C:\\", "", "", true},
		{"\\\\srv", "", "", true},
		{"\\\\srv\\share\\", "", "", true},
		{"\\\\srv\\share\\folder\\", "\\\\srv\\share\\", "\\\\srv\\share\\folder", false},
		{"c:/A/b/", "C:\\A\\", "C:\\A\\b", false},
	} {
		parent, exited, ok := StepUpSegment(tt.in, StyleAuto, tt.allowEmpty)
		if parent != tt.parent || exited != tt.exited || ok != (tt.exited != "") {
			t.Errorf("step up from %q = (%q, %q, %t), want (%q, %q, %t)", tt.in, parent, exited, ok, tt.parent, tt.exited, tt.exited != "")
		}
	}

	// Multi-segment paths with blank leading ancestors must not step out to an empty root.
	for _, tc := range []struct {
		raw   string
		style Style
	}{
		{"   /a/", StylePOSIX},
		{"\t\\a\\", StyleWindows},
	} {
		if parent, exited, ok := StepUpSegment(tc.raw, tc.style, true); ok || parent != "" || exited != "" {
			t.Errorf("StepUpSegment(%q, %v, true) = (%q, %q, %t), want (\"\", \"\", false)", tc.raw, tc.style, parent, exited, ok)
		}
	}
	// Single relative segment still steps out to empty root when allowed.
	if parent, exited, ok := StepUpSegment("leaf/", StylePOSIX, true); !ok || parent != "" || exited != "leaf" {
		t.Errorf("StepUpSegment(\"leaf/\", StylePOSIX, true) = (%q, %q, %t), want (\"\", \"leaf\", true)", parent, exited, ok)
	}
}

func TestHiddenLeaf(t *testing.T) {
	for path, want := range map[string]bool{
		".git/": true, ".git/config": false, ".git/.cache": true,
		"C:\\.git\\config": false, "C:/.git/.cache/": true, "../": false,
	} {
		if got := IsHiddenLeaf(path, StyleAuto); got != want {
			t.Errorf("IsHiddenLeaf(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestNormalizeDrillPrefix(t *testing.T) {
	for raw, want := range map[string]string{
		"": "", "Dir/../SRC/": "SRC/", "src": "src",
		"D:/Work/SRC/": "d:\\work\\src\\", "Ui\\Composer\\": "ui\\composer\\",
		"\\\\Srv\\Share\\": "\\\\srv\\share\\",
	} {
		if got := NormalizeDrillPrefix(raw, StyleAuto); got != want {
			t.Errorf("NormalizeDrillPrefix(%q) = %q, want %q", raw, got, want)
		}
	}
}
