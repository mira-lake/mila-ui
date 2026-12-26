package pathcore_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func TestDirectoryTrackerLifecycleAndGuards(t *testing.T) {
	var nilDir *pathcore.DirectoryTracker
	nilDir.InvalidateLoad()
	nilDir.Reset()
	nilDir.MarkCreatedDir("/a", true)
	if nilDir.LoadedCovers("/a", pathcore.StylePOSIX, false) ||
		nilDir.InFlightCovers("/a", pathcore.StylePOSIX, false) ||
		nilDir.NeedsLoad("/a", pathcore.StylePOSIX, false) ||
		nilDir.SeedFrom(pathcore.DirectoryTracker{}, "/a", pathcore.StylePOSIX, false) {
		t.Fatal("nil DirectoryTracker returned true")
	}
	if _, _, _, ok := nilDir.BeginRequest(1, "/a", pathcore.StylePOSIX, false, false); ok {
		t.Fatal("nil BeginRequest succeeded")
	}
	if out := nilDir.ApplyResult(pathcore.DirectoryResultInput{Path: "/a"}, "/a", pathcore.StylePOSIX); out.Accepted {
		t.Fatal("nil ApplyResult accepted")
	}

	var dt pathcore.DirectoryTracker
	if !dt.NeedsLoad("/work", pathcore.StylePOSIX, false) {
		t.Fatal("idle tracker should need load")
	}
	if _, _, _, ok := dt.BeginRequest(1, "   ", pathcore.StylePOSIX, false, false); ok {
		t.Fatal("blank directory BeginRequest should fail")
	}
	norm, same, retained, ok := dt.BeginRequest(10, "/work/", pathcore.StylePOSIX, false, false)
	if !ok || norm != "/work" || same || retained || dt.Status != pathcore.LoadLoading {
		t.Fatalf("BeginRequest = %q same=%v retained=%v ok=%v status=%v", norm, same, retained, ok, dt.Status)
	}
	if dt.NeedsLoad("/work", pathcore.StylePOSIX, false) {
		t.Fatal("in-flight non-hidden load should cover non-hidden request")
	}
	if !dt.NeedsLoad("/work", pathcore.StylePOSIX, true) {
		t.Fatal("in-flight non-hidden load must not cover hidden request")
	}

	// Mismatched RequestID or mismatched path is rejected.
	if out := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 99, Path: "/work"}, "/work", pathcore.StylePOSIX); out.Accepted {
		t.Fatal("mismatched RequestID was accepted")
	}
	if out := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 10, Path: "/other"}, "/work", pathcore.StylePOSIX); out.Accepted {
		t.Fatal("mismatched Path was accepted")
	}

	// Pathless matching reply adopts RequestedDir and normalizes LoadIdle -> LoadReady.
	out := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 10, Status: pathcore.LoadIdle}, "/work", pathcore.StylePOSIX)
	if !out.Accepted || out.NormPath != "/work" || out.Status != pathcore.LoadReady || dt.ActiveLoadReq != 0 || dt.LoadedDir != "/work" {
		t.Fatalf("ApplyResult = %+v, tracker=%+v", out, dt)
	}
	// Duplicate terminal packet is rejected.
	if dup := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 10, Path: "/work"}, "/work", pathcore.StylePOSIX); dup.Accepted {
		t.Fatal("duplicate terminal packet accepted")
	}

	// Refresh retains listing while LoadLoading packet keeps it intact.
	_, same, retained, ok = dt.BeginRequest(11, "/work", pathcore.StylePOSIX, true, false)
	if !ok || !same || !retained {
		t.Fatalf("refresh BeginRequest: same=%v retained=%v ok=%v", same, retained, ok)
	}
	loadingReply := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 11, Path: "/work", Status: pathcore.LoadLoading}, "/work", pathcore.StylePOSIX)
	if !loadingReply.Accepted || !loadingReply.KeepRetained || dt.ActiveLoadReq != 11 {
		t.Fatalf("retained loading reply = %+v, req=%d", loadingReply, dt.ActiveLoadReq)
	}

	// Terminal error clears active token and records trimmed message.
	errReply := dt.ApplyResult(pathcore.DirectoryResultInput{RequestID: 11, Path: "/work", Status: pathcore.LoadError, ErrorMessage: "  io fail  "}, "/work", pathcore.StylePOSIX)
	if !errReply.Accepted || dt.Status != pathcore.LoadError || dt.ErrorMessage != "io fail" || dt.ActiveLoadReq != 0 {
		t.Fatalf("error reply = %+v, tracker=%+v", errReply, dt)
	}

	// Host preload (RequestID == 0) marks LoadedIncludeHidden true; SeedFrom shares it.
	preload := dt.ApplyResult(pathcore.DirectoryResultInput{Path: "/work", Status: pathcore.LoadReady}, "", pathcore.StylePOSIX)
	if !preload.Accepted || !dt.LoadedIncludeHidden {
		t.Fatalf("preload failed: %+v, tracker=%+v", preload, dt)
	}
	var draft pathcore.DirectoryTracker
	if !draft.SeedFrom(dt, "/work", pathcore.StylePOSIX, true) || draft.Status != pathcore.LoadReady {
		t.Fatal("SeedFrom failed to reuse ready directory")
	}
	if draft.SeedFrom(dt, "/elsewhere", pathcore.StylePOSIX, false) || draft.Status != pathcore.LoadIdle {
		t.Fatal("SeedFrom should reset on mismatched dir")
	}

	// NormalizeEntryPath fills missing paths and normalizes explicit paths.
	if got := pathcore.NormalizeEntryPath("/work", "a", "", pathcore.StylePOSIX); got != "/work/a" {
		t.Fatalf("NormalizeEntryPath(missing) = %q, want /work/a", got)
	}
	if got := pathcore.NormalizeEntryPath("/work", "b", "/work//b/", pathcore.StylePOSIX); got != "/work/b" {
		t.Fatalf("NormalizeEntryPath(explicit) = %q, want /work/b", got)
	}
	if got := pathcore.NormalizeEntryPath("", "", "", pathcore.StylePOSIX); got != "" {
		t.Fatalf("NormalizeEntryPath(empty) = %q", got)
	}
}

func TestCreateTrackerAndUpsertEntry(t *testing.T) {
	var nilCreate *pathcore.CreateTracker
	nilCreate.Invalidate(true)
	nilCreate.BeginDraft("x", pathcore.StylePOSIX)
	if out := nilCreate.ApplyResult(pathcore.CreateResultInput{}, nil, "/p", pathcore.StylePOSIX); out.Kind != pathcore.CreateIgnored {
		t.Fatal("nil CreateTracker should ignore")
	}

	if pathcore.CreationName(" a ", pathcore.StylePOSIX) != " a " || pathcore.CreationName(" a ", pathcore.StyleWindows) != "a" {
		t.Fatal("CreationName style handling failed")
	}
	planChild := pathcore.PlanCreateTarget("/projects", " sub ", "", pathcore.StylePOSIX)
	if planChild.FullPath != "/projects/ sub " || planChild.TargetDir != "" {
		t.Fatalf("child plan = %+v", planChild)
	}
	planTarget := pathcore.PlanCreateTarget("/projects", "missing", "/projects/missing/", pathcore.StylePOSIX)
	if planTarget.FullPath != "/projects/missing" || planTarget.TargetDir != "/projects/missing" {
		t.Fatalf("target plan = %+v", planTarget)
	}

	var dir pathcore.DirectoryTracker
	dir.ApplyResult(pathcore.DirectoryResultInput{Path: "/projects", Status: pathcore.LoadReady}, "/projects", pathcore.StylePOSIX)
	var ct pathcore.CreateTracker
	ct.BeginDraft("archive", pathcore.StylePOSIX)
	if !ct.Open || ct.Draft != "archive" {
		t.Fatalf("BeginDraft = %+v", ct)
	}
	plan := ct.BeginRequest(7, "/projects", "archive", "", pathcore.StylePOSIX)
	if plan.FullPath != "/projects/archive" || !ct.Pending || ct.ActiveReq != 7 {
		t.Fatalf("BeginRequest = %+v, tracker=%+v", plan, ct)
	}

	// Wrong RequestID or parent ignored.
	if out := ct.ApplyResult(pathcore.CreateResultInput{RequestID: 8, ParentPath: "/projects", CreatedPath: "/projects/archive"}, &dir, "/projects", pathcore.StylePOSIX); out.Kind != pathcore.CreateIgnored {
		t.Fatalf("mismatched req got %v", out.Kind)
	}
	if out := ct.ApplyResult(pathcore.CreateResultInput{RequestID: 7, ParentPath: "/other", CreatedPath: "/other/archive"}, &dir, "/projects", pathcore.StylePOSIX); out.Kind != pathcore.CreateIgnored {
		t.Fatalf("mismatched parent got %v", out.Kind)
	}

	// Error response clears pending but keeps draft open.
	out := ct.ApplyResult(pathcore.CreateResultInput{RequestID: 7, ParentPath: "/projects", ErrorMessage: "  exists  "}, &dir, "/projects", pathcore.StylePOSIX)
	if out.Kind != pathcore.CreateError || out.ErrorMessage != "exists" || !ct.Open || ct.Pending || ct.Error != "exists" {
		t.Fatalf("error outcome = %+v, tracker=%+v", out, ct)
	}

	// Retained refresh + successful create flags RetainedParent and InsertInLoadedDir.
	dir.BeginRequest(20, "/projects", pathcore.StylePOSIX, false, false)
	ct.BeginRequest(8, "/projects", "archive", "", pathcore.StylePOSIX)
	out = ct.ApplyResult(pathcore.CreateResultInput{RequestID: 8, ParentPath: "/projects", EntryName: "archive"}, &dir, "/projects", pathcore.StylePOSIX)
	if out.Kind != pathcore.CreateInsertInLoadedDir || !out.RetainedParent || out.CreatedPath != "/projects/archive" || ct.Open {
		t.Fatalf("insert outcome = %+v, tracker=%+v", out, ct)
	}

	// Missing current dir promoted to LoadReady via CreateBecameCurrentDir.
	dir.BeginRequest(21, "/projects/newdir", pathcore.StylePOSIX, false, false)
	if got := dir.ApplyResult(pathcore.DirectoryResultInput{RequestID: 21, Path: "/projects/newdir", Status: pathcore.LoadNotFound}, "/projects/newdir", pathcore.StylePOSIX); !got.Accepted || dir.Status != pathcore.LoadNotFound {
		t.Fatalf("missing directory reply = %+v", got)
	}
	ct.BeginRequest(9, "/projects", "newdir", "/projects/newdir", pathcore.StylePOSIX)
	out = ct.ApplyResult(pathcore.CreateResultInput{RequestID: 9, ParentPath: "/projects", CreatedPath: "/projects/newdir"}, &dir, "/projects/newdir", pathcore.StylePOSIX)
	if out.Kind != pathcore.CreateBecameCurrentDir {
		t.Fatalf("became current outcome = %+v", out)
	}
	dir.MarkCreatedDir(out.CreatedPath, true)
	if dir.Status != pathcore.LoadReady || dir.LoadedDir != "/projects/newdir" {
		t.Fatalf("MarkCreatedDir tracker = %+v", dir)
	}

	// Host-only RequestID == 0 create completes outside loaded dir when loadedDir differs.
	out = ct.ApplyResult(pathcore.CreateResultInput{ParentPath: "/projects/newdir", CreatedPath: "/projects/newdir/child"}, &dir, "/projects/newdir", pathcore.StylePOSIX)
	if out.Kind != pathcore.CreateInsertInLoadedDir {
		t.Fatalf("host-only insert got %+v", out)
	}
	dir.LoadedDir = "/elsewhere"
	out = ct.ApplyResult(pathcore.CreateResultInput{ParentPath: "/projects/newdir", CreatedPath: "/projects/newdir/child2"}, &dir, "/projects/newdir", pathcore.StylePOSIX)
	if out.Kind != pathcore.CreateCompleted {
		t.Fatalf("outside loaded dir got %+v", out)
	}

	// FindEqualPathIndex locates equal-path entries case-insensitively on Windows.
	orig := []struct{ path string }{{path: `C:\work\Alpha`}}
	if idx := pathcore.FindEqualPathIndex(len(orig), func(i int) string { return orig[i].path }, `C:\work\alpha`, pathcore.StyleWindows); idx != 0 {
		t.Fatalf("FindEqualPathIndex(match) = %d, want 0", idx)
	}
	if idx := pathcore.FindEqualPathIndex(len(orig), func(i int) string { return orig[i].path }, `C:\work\beta`, pathcore.StyleWindows); idx != -1 {
		t.Fatalf("FindEqualPathIndex(miss) = %d, want -1", idx)
	}
	if idx := pathcore.FindEqualPathIndex(0, nil, `C:\work\alpha`, pathcore.StyleWindows); idx != -1 {
		t.Fatalf("FindEqualPathIndex(empty) = %d, want -1", idx)
	}
}

func TestResolveTargetMatrix(t *testing.T) {
	// Blocked while loading / permission denied / error.
	for _, st := range []pathcore.LoadStatus{pathcore.LoadLoading, pathcore.LoadPermissionDenied, pathcore.LoadError} {
		got := pathcore.ResolveTarget(pathcore.TargetInput{
			Status: st, Style: pathcore.StylePOSIX,
			Parts: pathcore.InputParts{Dir: "/p", FullTarget: "/p"},
		})
		if got.CanConfirm || got.NotFound || got.WillCreate {
			t.Fatalf("status %v unexpectedly confirmable/flagged: %+v", st, got)
		}
	}

	// LoadNotFound under CreateAuto vs CreateExplicit.
	autoMissing := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadNotFound, CreatePolicy: pathcore.CreateAuto, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p/new", FullTarget: "/p/new"},
	})
	if !autoMissing.CanConfirm || !autoMissing.WillCreate || !autoMissing.IsDir {
		t.Fatalf("CreateAuto LoadNotFound = %+v", autoMissing)
	}
	explicitMissing := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadNotFound, CreatePolicy: pathcore.CreateExplicit, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p/new", FullTarget: "/p/new"},
	})
	if explicitMissing.CanConfirm || !explicitMissing.NotFound {
		t.Fatalf("CreateExplicit LoadNotFound = %+v", explicitMissing)
	}

	// Active row: directory mode confirms; file mode drills folders and confirms files.
	dirActive := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, HasActive: true,
		ActivePath: "/p/sub", ActiveName: "sub", ActiveIsDir: true, ActiveSelectable: true,
	})
	if !dirActive.CanConfirm || !dirActive.IsDir || dirActive.EnterDrills {
		t.Fatalf("dirActive = %+v", dirActive)
	}
	fileActiveDir := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, FileMode: true, HasActive: true,
		ActivePath: "/p/sub", ActiveName: "sub", ActiveIsDir: true, ActiveSelectable: true,
	})
	if fileActiveDir.CanConfirm || !fileActiveDir.EnterDrills || fileActiveDir.DrillPath != "/p/sub" {
		t.Fatalf("fileActiveDir = %+v", fileActiveDir)
	}
	fileActiveFile := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, FileMode: true, HasActive: true,
		ActivePath: "/p/a.go", ActiveName: "a.go", ActiveIsDir: false, ActiveSelectable: true,
	})
	if !fileActiveFile.CanConfirm || fileActiveFile.IsDir {
		t.Fatalf("fileActiveFile = %+v", fileActiveFile)
	}

	// Empty query targets current dir in ModeDirectory, non-confirmable in ModeFile.
	emptyDir := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p"},
	})
	if !emptyDir.CanConfirm || emptyDir.Path != "/p" {
		t.Fatalf("emptyDir = %+v", emptyDir)
	}
	emptyFile := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, FileMode: true, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p"},
	})
	if emptyFile.CanConfirm {
		t.Fatalf("emptyFile should not confirm: %+v", emptyFile)
	}

	// Existing unfiltered sibling blocks WillCreate and NotFound.
	sibling := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, CreatePolicy: pathcore.CreateAuto, Style: pathcore.StylePOSIX,
		Parts:              pathcore.InputParts{Dir: "/p", Query: "locked", FullTarget: "/p/locked"},
		HasExistingSibling: true, ExistingName: "locked", ExistingIsDir: true,
	})
	if sibling.CanConfirm || sibling.WillCreate || sibling.NotFound {
		t.Fatalf("existing sibling = %+v", sibling)
	}

	// Non-existent typed name under CreateAuto vs invalid name.
	newTyped := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, CreatePolicy: pathcore.CreateAuto, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p", Query: "fresh", FullTarget: "/p/fresh"},
	})
	if !newTyped.CanConfirm || !newTyped.WillCreate || newTyped.Name != "fresh" {
		t.Fatalf("newTyped = %+v", newTyped)
	}
	badTyped := pathcore.ResolveTarget(pathcore.TargetInput{
		Status: pathcore.LoadReady, CreatePolicy: pathcore.CreateAuto, Style: pathcore.StylePOSIX,
		Parts: pathcore.InputParts{Dir: "/p", Query: "..", FullTarget: "/"},
	})
	if badTyped.CanConfirm || badTyped.WillCreate || !badTyped.NotFound {
		t.Fatalf("badTyped = %+v", badTyped)
	}
}
