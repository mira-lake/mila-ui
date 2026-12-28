package pathpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestDirectoryResultsStayWithRequestingPicker(t *testing.T) {
	const dir = "~/workspaces"
	start := func(name string) (*pathpicker.State, *ui.Tester, pathpicker.DirectoryResult) {
		t.Helper()
		state := pathpicker.NewState(dir)
		t.Cleanup(state.Close)
		var req pathpicker.LoadRequest
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				OnLoadDirectory: func(r pathpicker.LoadRequest) { req = r },
			})
		}, 780, 540)
		if req.RequestID == 0 || req.Path != dir {
			t.Fatalf("expected a load request for %q, got %+v", dir, req)
		}
		return state, tt, pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    pathpicker.LoadReady,
			Entries:   []pathpicker.Entry{{Name: name, IsDir: true}},
		}
	}
	a, viewA, resultA := start("alpha")
	b, viewB, resultB := start("beta")
	if resultB.RequestID <= resultA.RequestID {
		t.Fatalf("cross-instance directory RequestIDs must be strictly monotonic: A=%d B=%d", resultA.RequestID, resultB.RequestID)
	}

	if b.ApplyDirectoryResult(resultA) {
		t.Fatalf("picker B accepted picker A's directory result for %q (A ID %d, B ID %d)", dir, resultA.RequestID, resultB.RequestID)
	}
	if a.ApplyDirectoryResult(resultB) {
		t.Fatal("picker A accepted picker B's directory result")
	}
	if !a.ApplyDirectoryResult(resultA) || !b.ApplyDirectoryResult(resultB) {
		t.Fatal("a picker rejected its own directory result")
	}
	viewA.Frame()
	viewB.Frame()
	if !viewA.HasText("alpha") || viewA.HasText("beta") || !viewB.HasText("beta") || viewB.HasText("alpha") {
		t.Fatal("the pickers did not display their own directory entries")
	}
}

func TestCreateResultsStayWithRequestingPicker(t *testing.T) {
	const dir = "~/workspaces"
	start := func() (*pathpicker.State, *ui.Tester, pathpicker.CreateResult) {
		t.Helper()
		state := pathpicker.NewState(dir)
		t.Cleanup(state.Close)
		var req pathpicker.CreateRequest
		fs := newFakeFS()
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				OnLoadDirectory:   fs.load(state),
				OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
			})
		}, 780, 540)
		state.BeginCreateFolder("archive")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if req.RequestID == 0 || req.ParentPath != dir || req.FullPath != dir+"/archive" {
			t.Fatalf("expected a create request for %q, got %+v", dir+"/archive", req)
		}
		return state, tt, pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  req.ParentPath,
			CreatedPath: req.FullPath,
		}
	}
	a, viewA, resultA := start()
	b, viewB, resultB := start()
	if resultB.RequestID <= resultA.RequestID {
		t.Fatalf("cross-instance create RequestIDs must be strictly monotonic: A=%d B=%d", resultA.RequestID, resultB.RequestID)
	}

	if b.ApplyCreateResult(resultA) {
		t.Fatalf("picker B accepted picker A's create result for %q (A ID %d, B ID %d)", resultA.CreatedPath, resultA.RequestID, resultB.RequestID)
	}
	if a.ApplyCreateResult(resultB) {
		t.Fatal("picker A accepted picker B's create result")
	}
	bad := resultA
	bad.Entry = &pathpicker.Entry{Name: "archive", Path: "/other/archive"}
	if a.ApplyCreateResult(bad) {
		t.Fatal("accepted unrelated entry path")
	}
	if !a.ApplyCreateResult(resultA) || !b.ApplyCreateResult(resultB) {
		t.Fatal("a picker rejected its own create result")
	}
	viewA.Frame()
	viewB.Frame()
	if !viewA.HasText("archive") || viewA.HasText("Create") || !viewB.HasText("archive") || viewB.HasText("Create") {
		t.Fatal("the pickers did not replace the creation rows with the new folders")
	}
}

func TestCreateAndRefreshReceiptsPreserveConfirmedFolder(t *testing.T) {
	for _, tc := range []struct {
		name         string
		refreshFirst bool
	}{
		{name: "create before refresh"},
		{name: "refresh before create", refreshFirst: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const dir = "/projects"
			state := pathpicker.NewState(dir)
			defer state.Close()
			siblings := []pathpicker.Entry{{Name: "existing", IsDir: true}}
			state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: dir, Entries: siblings})
			var loads []pathpicker.LoadRequest
			load := func(req pathpicker.LoadRequest) { loads = append(loads, req) }
			var create pathpicker.CreateRequest
			tt := newEnTester(t, func() {
				pathpicker.Browser(state, pathpicker.Options{
					OnLoadDirectory:   load,
					OnCreateDirectory: func(req pathpicker.CreateRequest) { create = req },
				})
			}, 780, 540)
			state.BeginCreateFolder("archive")
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if create.RequestID == 0 {
				t.Fatal("inline row did not request creation")
			}
			if tc.refreshFirst {
				state.Refresh(load)
			} else if err := tt.Click("Refresh directory"); err != nil {
				t.Fatal(err)
			}
			if len(loads) != 1 || !loads[0].Refresh {
				t.Fatalf("expected one refresh, got %+v", loads)
			}
			stale := pathpicker.DirectoryResult{RequestID: loads[0].RequestID, Path: dir, Entries: siblings}
			unrelated := stale
			unrelated.Path = "/elsewhere"
			if state.ApplyDirectoryResult(unrelated) {
				t.Fatal("accepted a refresh reply for an unrelated directory")
			}
			if tc.refreshFirst && !state.ApplyDirectoryResult(stale) {
				t.Fatal("refresh was rejected before creation completed")
			}
			if !state.ApplyCreateResult(pathpicker.CreateResult{
				RequestID: create.RequestID, ParentPath: dir, CreatedPath: create.FullPath,
			}) {
				t.Fatal("creation receipt was rejected")
			}

			checkListing := func(sibling string) {
				t.Helper()
				tt.Frame()
				row, ok := tt.AccessByRole(ui.RoleListItem, "archive")
				if !ok || !row.Selected || !tt.HasText(sibling) {
					t.Fatalf("expected selected archive beside %q, texts=%v", sibling, tt.Texts())
				}
			}
			checkListing("existing")
			if !tc.refreshFirst {
				if state.ApplyDirectoryResult(stale) {
					t.Fatal("accepted the refresh issued before the create receipt")
				}
				if len(loads) != 2 || !loads[1].Refresh || loads[1].RequestID == loads[0].RequestID {
					t.Fatalf("expected a fresh sibling read, got %+v", loads)
				}
				if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: loads[1].RequestID, Path: dir,
					Entries: []pathpicker.Entry{{Name: "new-sibling", IsDir: true}, {Name: "archive", IsDir: true}},
				}) {
					t.Fatal("the new refresh was rejected")
				}
				checkListing("new-sibling")
			}
		})
	}
}

func TestPathInputRoutesBrowseDialogResults(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hostOnly bool
	}{
		{name: "matching request"},
		{name: "zero request ID", hostOnly: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const dir = "~/workspaces"
			state := pathpicker.NewState(dir)
			defer state.Close()
			value := ui.NewSignal(dir + "/")
			var loads []pathpicker.LoadRequest
			var create pathpicker.CreateRequest
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{
					Options: pathpicker.Options{
						OnLoadDirectory:   func(r pathpicker.LoadRequest) { loads = append(loads, r) },
						OnCreateDirectory: func(r pathpicker.CreateRequest) { create = r },
					},
				})
			}, 840, 620)

			if err := tt.Click("Browse"); err != nil {
				t.Fatal(err)
			}
			if len(loads) != 2 || loads[0].Path != dir || loads[1].Path != dir {
				t.Fatalf("expected parent and dialog load requests for %q, got %+v", dir, loads)
			}
			parent, draft := loads[0], loads[1]
			if parent.RequestID == 0 || draft.RequestID == 0 || draft.RequestID <= parent.RequestID {
				t.Fatalf("parent and dialog need strictly monotonic non-zero load IDs, got parent=%d draft=%d", parent.RequestID, draft.RequestID)
			}
			if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: parent.RequestID,
				Path:      parent.Path,
				Status:    pathpicker.LoadReady,
				Entries:   []pathpicker.Entry{{Name: "parent-entry", IsDir: true}},
			}) {
				t.Fatal("open dialog prevented delivery of the parent's own load result")
			}
			if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: draft.RequestID,
				Path:      draft.Path,
				Status:    pathpicker.LoadLoading,
			}) {
				t.Fatal("parent did not forward the dialog's in-progress load result")
			}
			tt.Frame()
			if !tt.HasText("Loading directory") || tt.HasText("parent-entry") {
				t.Fatal("dialog should remain loading after delivery of the parent's entries")
			}

			loaded := pathpicker.DirectoryResult{
				RequestID: draft.RequestID,
				Path:      draft.Path,
				Status:    pathpicker.LoadReady,
				Entries:   []pathpicker.Entry{{Name: "dialog-entry", IsDir: true}},
			}
			if tc.hostOnly {
				loaded.RequestID = 0
			}
			if !state.ApplyDirectoryResult(loaded) {
				t.Fatal("parent did not forward the dialog's terminal load result")
			}
			tt.Frame()
			if !tt.HasText("dialog-entry") || tt.HasText("parent-entry") {
				t.Fatal("dialog did not display its own directory entries")
			}
			loaded.RequestID = draft.RequestID
			if state.ApplyDirectoryResult(loaded) {
				t.Fatal("dialog accepted a duplicate terminal load result")
			}

			if err := tt.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			tt.Type("archive")
			tt.Key(0, ui.KeyEnter)
			if create.RequestID == 0 || create.RequestID <= draft.RequestID || create.FullPath != dir+"/archive" {
				t.Fatalf("expected a monotonic new-folder request from the dialog after draft=%d, got %+v", draft.RequestID, create)
			}
			created := pathpicker.CreateResult{
				RequestID:   create.RequestID,
				ParentPath:  create.ParentPath,
				CreatedPath: create.FullPath,
			}
			if tc.hostOnly {
				created.RequestID = 0
			}
			if !state.ApplyCreateResult(created) {
				t.Fatal("parent did not forward the dialog's create result")
			}
			tt.Frame()
			if !tt.HasText("archive") || tt.HasText("Create") || value.Peek() != dir+"/" {
				t.Fatal("dialog did not display the new folder without changing the form value")
			}
			created.RequestID = create.RequestID
			if state.ApplyCreateResult(created) {
				t.Fatal("dialog accepted a duplicate create result")
			}
			if tc.hostOnly {
				created.RequestID = 0
				if err := tt.Click("New Folder"); err != nil {
					t.Fatal(err)
				}
				tt.Type("reports")
				before, ok := tt.AccessByRole(ui.RoleListItem, "archive")
				if !ok || !before.Selected {
					t.Fatal("new folder lost selection before stale reply")
				}
				if state.ApplyCreateResult(created) || state.ApplyCreateResult(pathpicker.CreateResult{ParentPath: dir, ErrorMessage: "late"}) {
					t.Fatal("unsubmitted draft accepted a stale create reply")
				}
				tt.Frame()
				after, ok := tt.AccessByRole(ui.RoleListItem, "archive")
				if !ok || !after.Selected || !tt.HasText("Create") || value.Peek() != dir+"/" {
					t.Fatal("stale reply changed selection, changed the form or dismissed the draft")
				}
				tt.Key(0, ui.KeyEnter)
				if create.FullPath != dir+"/reports" {
					t.Fatalf("draft changed after stale reply: %+v", create)
				}
			}
		})
	}
}

func TestPathlessReceiptAndSpacedFolderName(t *testing.T) {
	const dir = "/projects"
	const name = " archive "
	state := pathpicker.NewState(dir)
	defer state.Close()
	var loads int
	var req pathpicker.CreateRequest
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) {
			loads++
			if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: r.RequestID, Entries: []pathpicker.Entry{{Name: "readme", IsDir: true}}}) {
				t.Fatal("receipt refused")
			}
		}, OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r }})
	}, 780, 540)
	tt.Frame()
	if loads != 1 || !tt.HasText("readme") {
		t.Fatalf("loads=%d, directory contents missing or reloaded", loads)
	}
	state.BeginCreateFolder(name)
	tt.Frame()
	if loads != 1 {
		t.Fatalf("opening the creation row triggered another directory load: got %d loads", loads)
	}
	tt.Key(0, ui.KeyEnter)
	if req.Name != name || req.FullPath != dir+"/"+name {
		t.Fatalf("created %#v", req)
	}
}

func TestBrowserReloadsDirectoryWhenReturningBeforeReceipt(t *testing.T) {
	const a, b = "/a", "/b"
	fs := newFakeFS()
	fs.deferL = true
	fs.dirs[a] = []pathpicker.Entry{{Name: "first", IsDir: true}}
	s := pathpicker.NewState(a)
	defer s.Close()
	tt := newEnTester(t, func() { pathpicker.Browser(s, pathpicker.Options{OnLoadDirectory: fs.load(s)}) }, 780, 540)
	if len(fs.reqs) != 1 || !fs.deliver(s, fs.reqs[0]) {
		t.Fatal("missing initial request")
	}
	tt.Frame()
	s.SetPath(b)
	tt.Frame()
	s.SetPath(a)
	tt.Frame()
	if len(fs.reqs) != 3 || fs.reqs[1].Path != b || fs.reqs[2].Path != a || fs.reqs[1].RequestID == fs.reqs[2].RequestID {
		t.Fatalf("requests = %+v", fs.reqs)
	}
	fs.dirs[a][0].Name = "returned"
	if fs.deliver(s, fs.reqs[1]) || !fs.deliver(s, fs.reqs[2]) {
		t.Fatal("incorrect receipt ownership")
	}
	tt.Frame()
	if !tt.HasText("returned") {
		t.Fatal("returned snapshot is missing")
	}
}

func TestRefreshAndRetryPreserveAutoRevealedHidden(t *testing.T) {
	const dir = "/projects"

	t.Run("refresh button and State.Refresh", func(t *testing.T) {
		for _, viaMethod := range []bool{false, true} {
			name := "button"
			if viaMethod {
				name = "method"
			}
			t.Run(name, func(t *testing.T) {
				state := pathpicker.NewState(dir)
				defer state.Close()
				var loads []pathpicker.LoadRequest
				load := func(req pathpicker.LoadRequest) { loads = append(loads, req) }

				tt := newEnTester(t, func() {
					pathpicker.Browser(state, pathpicker.Options{
						Mode:            pathpicker.ModeFile,
						OnLoadDirectory: load,
					})
				}, 780, 540)

				state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: loads[0].RequestID, Path: dir, Status: pathpicker.LoadReady,
					Entries: []pathpicker.Entry{{Name: "readme.md"}},
				})
				tt.Frame()

				focusOmnibar(t, tt)
				tt.Type(".env")
				tt.Frame()
				if len(loads) != 2 || !loads[1].IncludeHidden {
					t.Fatalf("dot query did not trigger IncludeHidden load: %+v", loads)
				}
				state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: loads[1].RequestID, Path: dir, Status: pathpicker.LoadReady,
					Entries: []pathpicker.Entry{{Name: ".env"}, {Name: "readme.md"}},
				})
				tt.Frame()

				loads = nil
				if viaMethod {
					state.Refresh(load)
				} else if err := tt.Click("Refresh directory"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if len(loads) != 1 || !loads[0].Refresh || !loads[0].IncludeHidden {
					t.Fatalf("refresh lost auto-revealed IncludeHidden: %+v", loads)
				}
				state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: loads[0].RequestID, Path: dir, Status: pathpicker.LoadReady,
					Entries: []pathpicker.Entry{{Name: ".env"}, {Name: "readme.md"}},
				})
				tt.Frame()
				if len(loads) != 1 || !tt.HasText(".env") {
					t.Fatalf("refresh triggered duplicate load or dropped .env: loads=%+v", loads)
				}
			})
		}
	})

	for _, tc := range []struct {
		name   string
		status pathpicker.LoadStatus
	}{
		{"error", pathpicker.LoadError},
		{"permission denied", pathpicker.LoadPermissionDenied},
	} {
		t.Run("retry "+tc.name, func(t *testing.T) {
			state := pathpicker.NewState(dir)
			defer state.Close()
			var loads []pathpicker.LoadRequest
			load := func(req pathpicker.LoadRequest) { loads = append(loads, req) }

			tt := newEnTester(t, func() {
				pathpicker.Browser(state, pathpicker.Options{
					Mode:            pathpicker.ModeFile,
					OnLoadDirectory: load,
				})
			}, 780, 540)

			state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: loads[0].RequestID, Path: dir, Status: pathpicker.LoadReady,
				Entries: []pathpicker.Entry{{Name: "readme.md"}},
			})
			tt.Frame()

			focusOmnibar(t, tt)
			tt.Type(".env")
			tt.Frame()
			state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: loads[1].RequestID, Path: dir, Status: tc.status,
			})
			tt.Frame()

			loads = nil
			if err := tt.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if len(loads) != 1 || !loads[0].Refresh || !loads[0].IncludeHidden {
				t.Fatalf("retry lost auto-revealed IncludeHidden: %+v", loads)
			}
			state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: loads[0].RequestID, Path: dir, Status: pathpicker.LoadReady,
				Entries: []pathpicker.Entry{{Name: ".env"}, {Name: "readme.md"}},
			})
			tt.Frame()
			if len(loads) != 1 || !tt.HasText(".env") {
				t.Fatalf("retry triggered duplicate load or dropped .env: loads=%+v", loads)
			}
		})
	}
}

func TestMissingDirectoryDotQuery(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	var confirmed bool
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			CreatePolicy:    pathpicker.CreateAuto,
			OnLoadDirectory: fs.load(state),
			OnConfirm:       func(pathpicker.ConfirmEvent) { confirmed = true },
		})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Type("missing/..")
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/missing" || !tt.HasText("Path does not exist") || tt.HasText("Path does not exist yet — confirming will create it") || tt.HasText("Create & Select") {
		t.Errorf("dot query in %q: %v", state.CurrentPath(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if confirmed {
		t.Error("confirmed an unresolved dot segment")
	}
}
