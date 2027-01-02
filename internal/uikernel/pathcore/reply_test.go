package pathcore

import "testing"

func TestMissingDirectoryLeaf(t *testing.T) {
	for _, dir := range []string{"/work/missing/", "C:/work/missing/"} {
		for _, leaf := range []string{".", "..", "child", ""} {
			p := SplitInput(dir+leaf, "", StyleAuto)
			got := ResolveTarget(TargetInput{Parts: p, Style: p.Style, Status: LoadNotFound, CreatePolicy: CreateAuto})
			want := leaf == "child" || leaf == ""
			if got.CanConfirm != want || got.WillCreate != want {
				t.Errorf("input %q: %+v", dir+leaf, got)
			}
		}
	}
}

func TestCreateReplyIdentity(t *testing.T) {
	for _, bad := range []CreateResultInput{
		{CreatedPath: "/work/y"}, {ErrorMessage: "late"},
		{RequestID: 2, ParentPath: "/work", CreatedPath: "/other/y"},
		{RequestID: 2}, {RequestID: 2, ParentPath: "/work", EntryName: "../y"},
		{RequestID: 2, CreatedPath: "/work/x", EntryName: "y"},
	} {
		var c CreateTracker
		c.BeginDraft("x", StylePOSIX)
		c.BeginRequest(2, "/work", "x", "", StylePOSIX)
		before := c
		apply := func(r CreateResultInput) CreateOutcomeKind { return c.ApplyResult(r, nil, "/work", StylePOSIX).Kind }
		if apply(bad) != CreateIgnored || c != before {
			t.Errorf("accepted %+v, state %+v", bad, c)
			continue
		}
		good := CreateResultInput{RequestID: 2, ParentPath: "/work", EntryName: "x"}
		if apply(good) != CreateCompleted || apply(good) != CreateIgnored {
			t.Errorf("wrong consumption after %+v", bad)
		}
	}
	var c CreateTracker
	c.BeginRequest(3, "/work", "x", "/work/x", StylePOSIX)
	d := DirectoryTracker{Status: LoadLoading}
	if got := c.ApplyResult(CreateResultInput{RequestID: 3, CreatedPath: "/work/y"}, &d, "/work/x", StylePOSIX); got.Kind != CreateIgnored {
		t.Errorf("wrong target: %+v", got)
	}
	if got := c.ApplyResult(CreateResultInput{RequestID: 3, CreatedPath: "/work/x"}, &d, "/work/x", StylePOSIX); got.Kind != CreateBecameCurrentDir {
		t.Errorf("loading target: %+v", got)
	}
}

func TestLoadingCoverageAndPreload(t *testing.T) {
	for _, refresh := range []bool{false, true} {
		for _, hidden := range []bool{false, true} {
			var d DirectoryTracker
			if refresh {
				d.ApplyResult(DirectoryResultInput{Path: "/work"}, "", StylePOSIX)
			}
			d.BeginRequest(1, "/work", StylePOSIX, hidden, false)
			before := d
			if d.ApplyResult(DirectoryResultInput{}, "/work", StylePOSIX).Accepted || before != d {
				t.Errorf("pathless preload changed %+v to %+v", before, d)
				d = before
			}
			for _, status := range []LoadStatus{LoadIdle, LoadLoading} {
				if status == LoadLoading {
					d.ApplyResult(DirectoryResultInput{RequestID: 1, Status: status}, "/work", StylePOSIX)
				}
				if d.NeedsLoad("/work", StylePOSIX, false) || d.NeedsLoad("/work", StylePOSIX, true) == hidden {
					t.Errorf("wrong coverage: %+v", d)
				}
			}
			if !d.ApplyResult(DirectoryResultInput{RequestID: 1}, "/work", StylePOSIX).Accepted {
				t.Error("rejected terminal reply")
			}
		}
	}
}

func TestUnnumberedCreateReplyPreservesUnsubmittedDraft(t *testing.T) {
	dir := DirectoryTracker{LoadedDir: "/work", Status: LoadReady}
	success := CreateResultInput{CreatedPath: "/work/a"}
	for _, completed := range []bool{false, true} {
		var c CreateTracker
		c.BeginDraft("a", StylePOSIX)
		c.BeginRequest(1, "/work", "a", "", StylePOSIX)
		if completed && c.ApplyResult(success, &dir, "/work", StylePOSIX).Kind != CreateInsertInLoadedDir {
			t.Fatal("first success was rejected")
		}
		c.BeginDraft("b", StylePOSIX)
		for _, late := range []CreateResultInput{success, {ParentPath: "/work", ErrorMessage: "late"}} {
			before := c
			got := c.ApplyResult(late, &dir, "/work", StylePOSIX)
			if got.Kind != CreateIgnored || c != before {
				t.Errorf("completed=%t: reply %+v returned %+v and left draft %+v", completed, late, got, c)
				c = before
			}
		}
	}
}

func TestExplicitBlankLoadPathPreservesRequest(t *testing.T) {
	for _, path := range []string{"   ", "   /a/.."} {
		var d DirectoryTracker
		d.BeginRequest(7, "/work", StylePOSIX, false, false)
		before := d
		if d.ApplyResult(DirectoryResultInput{RequestID: 7, Path: path}, "/work", StylePOSIX).Accepted || d != before {
			t.Errorf("path %q changed request to %+v", path, d)
		}
		if !d.ApplyResult(DirectoryResultInput{RequestID: 7, Path: "/work"}, "/work", StylePOSIX).Accepted {
			t.Error("matching reply rejected")
		}
	}
}

func TestMissingDirectoryComponents(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"C:/work/NUL/child", false}, {"C:/bad*dir/more/child", false},
		{"//srv/share/bad*dir/child", false}, {"//srv/share/work/child", true},
		{"../../work/child", true}, {"~/work/child", true}, {"C:/ok/child", true},
		{"C:/", false}, {"//srv/share", false}, {"../../", false},
	} {
		p := SplitInput(tc.path, "", StyleWindows)
		got := ResolveTarget(TargetInput{Parts: p, Style: p.Style, Status: LoadNotFound, CreatePolicy: CreateAuto})
		if got.CanConfirm != tc.want || got.WillCreate != tc.want {
			t.Errorf("target %q = %+v", tc.path, got)
		}
	}
}

func TestCreateReplyRejectsUnresolvedParents(t *testing.T) {
	dir := DirectoryTracker{Status: LoadReady, LoadedDir: "."}
	for _, style := range []Style{StylePOSIX, StyleWindows} {
		for _, id := range []uint64{0, 1} {
			for _, parent := range []string{"", "."} {
				var c CreateTracker
				if id != 0 {
					c.BeginRequest(id, ".", "x", "", style)
				}
				before := c
				bad := CreateResultInput{RequestID: id, ParentPath: parent, CreatedPath: ".." + Separator(style) + ".."}
				if got := c.ApplyResult(bad, &dir, ".", style); got.Kind != CreateIgnored || c != before {
					t.Errorf("accepted %+v: result %+v, tracker %+v", bad, got, c)
				}
				blankParentPath := "   /x"
				if style == StyleWindows {
					blankParentPath = "\t\\x"
				}
				badBlank := CreateResultInput{RequestID: id, ParentPath: parent, CreatedPath: blankParentPath}
				if got := c.ApplyResult(badBlank, &dir, ".", style); got.Kind != CreateIgnored || c != before {
					t.Errorf("accepted multi-segment blank-parent %+v: result %+v, tracker %+v", badBlank, got, c)
				}
				good := CreateResultInput{RequestID: id, CreatedPath: "x"}
				if got := c.ApplyResult(good, &dir, ".", style); got.Kind != CreateInsertInLoadedDir || got.EntryName != "x" {
					t.Errorf("valid relative child rejected: %+v", got)
				}
			}
		}
	}
}
