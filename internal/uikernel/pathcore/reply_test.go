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
