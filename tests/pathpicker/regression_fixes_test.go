package pathpicker_test

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerInlineRequestFlags(t *testing.T) {
	t.Run("PathInput inline completion and attached dialog", func(t *testing.T) {
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		fs := newFakeFS()
		var loadReqs []pathpicker.LoadRequest
		var createReqs []pathpicker.CreateRequest

		value := ui.NewSignal("~/workspaces/missing-inline/")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				Options: pathpicker.Options{
					CreatePolicy: pathpicker.CreateExplicit,
					HomePath:     prop.Str("~"),
					OnLoadDirectory: func(req pathpicker.LoadRequest) {
						loadReqs = append(loadReqs, req)
						fs.deliver(state, req)
					},
					OnCreateDirectory: func(req pathpicker.CreateRequest) {
						createReqs = append(createReqs, req)
						state.ApplyCreateResult(pathpicker.CreateResult{
							RequestID:   req.RequestID,
							ParentPath:  req.ParentPath,
							CreatedPath: req.FullPath,
						})
					},
				},
			})
		}, 820, 620)

		if len(loadReqs) == 0 || !loadReqs[0].Inline {
			t.Fatalf("PathInput initial load must set Inline=true, got %+v", loadReqs)
		}

		// Focus inline input to open completion popover showing LoadNotFound create action.
		focusOmnibar(t, tt)
		tt.Frame()
		createBtn, ok := tt.AccessByRole(ui.RoleButton, "Create folder \"missing-inline\"")
		if !ok || createBtn.Bounds.Empty() {
			t.Fatalf("missing inline create action in completion popover; texts=%v", tt.Texts())
		}
		tt.ClickAt(testkit.AccessCenter(createBtn))
		tt.Frame()
		if len(createReqs) != 1 || !createReqs[0].Inline {
			t.Fatalf("PathInput inline create must set Inline=true, got %+v", createReqs)
		}

		// Open the attached PathPickerDialog via Browse and verify its LoadRequest and CreateRequest have Inline=false.
		value.Set("~/workspaces/")
		tt.Frame()
		browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse")
		if !ok {
			t.Fatal("missing Browse button")
		}
		loadBefore := len(loadReqs)
		createBefore := len(createReqs)
		tt.ClickAt(testkit.AccessCenter(browseBtn))
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
			t.Fatal("Browse button did not open attached dialog")
		}
		// Trigger a directory load inside the attached dialog (Refresh).
		refreshBtn, ok := tt.AccessByRole(ui.RoleButton, "Refresh directory")
		if !ok || refreshBtn.Disabled {
			t.Fatalf("missing enabled Refresh button in dialog: %+v", refreshBtn)
		}
		tt.ClickAt(testkit.AccessCenter(refreshBtn))
		tt.Frame()
		dialogLoadFound := false
		for _, r := range loadReqs[loadBefore:] {
			if !r.Inline {
				dialogLoadFound = true
			}
		}
		if !dialogLoadFound {
			t.Fatalf("attached dialog load must set Inline=false, got %+v", loadReqs[loadBefore:])
		}

		// Trigger inline New Folder inside the attached dialog.
		newFolderBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
		if !ok || newFolderBtn.Disabled {
			t.Fatalf("missing enabled New Folder button in dialog: %+v", newFolderBtn)
		}
		tt.ClickAt(testkit.AccessCenter(newFolderBtn))
		tt.Frame()
		tt.Type("dialog-sub")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(createReqs) != createBefore+1 || createReqs[len(createReqs)-1].Inline {
			t.Fatalf("attached dialog create must set Inline=false, got %+v", createReqs[createBefore:])
		}
	})

	t.Run("Standalone Browser", func(t *testing.T) {
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		fs := newFakeFS()
		var loadReqs []pathpicker.LoadRequest
		var createReqs []pathpicker.CreateRequest

		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy: pathpicker.CreateExplicit,
				HomePath:     prop.Str("~"),
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					loadReqs = append(loadReqs, req)
					fs.deliver(state, req)
				},
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					createReqs = append(createReqs, req)
					state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   req.RequestID,
						ParentPath:  req.ParentPath,
						CreatedPath: req.FullPath,
					})
				},
			})
		}, 820, 620)

		if len(loadReqs) == 0 || loadReqs[0].Inline {
			t.Fatalf("standalone Browser load must set Inline=false, got %+v", loadReqs)
		}
		newFolderBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
		if !ok || newFolderBtn.Disabled {
			t.Fatalf("missing enabled New Folder button in Browser: %+v", newFolderBtn)
		}
		tt.ClickAt(testkit.AccessCenter(newFolderBtn))
		tt.Frame()
		tt.Type("browser-sub")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(createReqs) != 1 || createReqs[0].Inline {
			t.Fatalf("standalone Browser create must set Inline=false, got %+v", createReqs)
		}
	})
}

func TestPathInputReadOnlyRejectsUndoRedo(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")
	readOnly := ui.NewSignal(false)
	fs := newFakeFS()
	var changes []string

	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, state, pathpicker.InputOptions{
			ReadOnly: readOnly.Get,
			Options: pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
			},
			OnChange: func(next string) { changes = append(changes, next) },
		})
	}, 780, 540)

	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("mila")
	tt.Frame()
	if value.Peek() != "~/workspaces/mila" {
		t.Fatalf("expected typed path, got %q", value.Peek())
	}

	changes = nil
	readOnly.Set(true)
	tt.Frame()

	// Undo and redo while ReadOnly must not mutate value, state, or invoke OnChange.
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()

	if value.Peek() != "~/workspaces/mila" || len(changes) != 0 {
		t.Fatalf("ReadOnly undo/redo mutated value=%q changes=%v", value.Peek(), changes)
	}
	cb, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok || cb.Value != "~/workspaces/mila" {
		t.Fatalf("ReadOnly undo/redo drifted editor value: %+v", cb)
	}
}

func TestBrowserDisabledOmnibarIconUsesDisabledColor(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	disabled := ui.NewSignal(false)
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := a.Tokens()

	tt := newEnTester(t, func() {
		theme.AdoptOptions(ui.NewSignal(a.Options))
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				pathpicker.Browser(state, pathpicker.Options{
					CreatePolicy:    pathpicker.CreateAuto,
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(state),
				})
			})
		})
	}, 780, 540)

	// Type a nonexistent path so WillCreate is active (Status.Info.Mark when enabled).
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("brand-new-dir")
	tt.Frame()

	cb, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok || cb.Bounds.Empty() {
		t.Fatalf("missing omnibar combobox: %+v", cb)
	}
	// Leading icon sits just to the left of the omnibar text input inside the frame.
	iconRect := ui.Rect{
		X: max(float32(0), cb.Bounds.X-26),
		Y: cb.Bounds.Y,
		W: 24,
		H: cb.Bounds.H,
	}
	countColor := func(target s.Color) int {
		img := tt.Image()
		want := color.RGBA{R: target.R, G: target.G, B: target.B, A: 255}
		hits := 0
		for y := int(iconRect.Y); y < int(iconRect.Y+iconRect.H); y++ {
			for x := int(iconRect.X); x < int(iconRect.X+iconRect.W); x++ {
				if img.RGBAAt(x, y) == want {
					hits++
				}
			}
		}
		return hits
	}

	if hits := countColor(tok.Status.Info.Mark); hits == 0 {
		t.Fatalf("enabled WillCreate omnibar leading icon missing Status.Info.Mark %v", tok.Status.Info.Mark)
	}

	disabled.Set(true)
	tt.Frame()
	tt.Frame()

	if hits := countColor(tok.Status.Info.Mark); hits != 0 {
		t.Fatalf("disabled omnibar leading icon still painted %d pixels in Status.Info.Mark", hits)
	}
	if hits := countColor(tok.Disabled.Icon); hits == 0 {
		t.Fatalf("disabled omnibar leading icon missing Disabled.Icon %v", tok.Disabled.Icon)
	}
}

func TestFooterCancelButtonIdentityAndCreatePendingDisable(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	var pendingCreate pathpicker.CreateRequest
	cancels := 0
	confirms := 0
	modeSig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	tt := newEnTester(t, func() {
		theme.AdoptOptions(modeSig)
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateExplicit,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					pendingCreate = req
				},
				OnConfirm: func(pathpicker.ConfirmEvent) { confirms++ },
				OnCancel:  func() { cancels++ },
			})
		})
	}, 780, 540)

	// Move keyboard focus onto the Cancel button.
	for range len(tt.AccessAll()) + 4 {
		if tt.Focused("Cancel") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Cancel") {
		t.Fatal("failed to focus Cancel button")
	}

	// Change target via state mutation and switch themes;
	// Cancel button must keep its identity and keyboard focus (no footer remount).
	state.SetPath("~/workspaces/mila-ui")
	tt.Frame()
	if !tt.Focused("Cancel") {
		t.Fatal("target change remounted Cancel button and dropped its focus")
	}

	modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt.Frame()
	modeSig.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt.Frame()
	if !tt.Focused("Cancel") {
		t.Fatal("theme switch remounted Cancel button and dropped its focus")
	}

	// Verify Cancel button still fires after target + theme changes.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if cancels != 1 {
		t.Fatalf("Cancel button did not fire after target and theme changes: cancels=%d", cancels)
	}

	// Start an in-flight folder creation and verify Confirm CTA becomes disabled while Pending.
	newFolderBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
	if !ok {
		t.Fatal("missing New Folder button")
	}
	tt.ClickAt(testkit.AccessCenter(newFolderBtn))
	tt.Frame()
	tt.Type("pending-dir")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if pendingCreate.RequestID == 0 {
		t.Fatal("expected pending create request")
	}

	confirmBtn, ok := tt.AccessByRole(ui.RoleButton, "Select \"mila-ui\"")
	if !ok {
		confirmBtn, ok = tt.AccessByRole(ui.RoleButton, "Select \"workspaces\"")
	}
	if !ok {
		t.Fatalf("missing confirm button; buttons=%+v", tt.AccessAll())
	}
	if !confirmBtn.Disabled {
		t.Fatalf("confirm CTA must be disabled while create.Pending is true: %+v", confirmBtn)
	}
	tt.ClickAt(testkit.AccessCenter(confirmBtn))
	tt.Frame()
	if confirms != 0 {
		t.Fatalf("confirm CTA fired while create.Pending was true: confirms=%d", confirms)
	}
}

func TestPathInputNoTransientStatusFlashOnValueTransition(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	value := ui.NewSignal("~/workspaces/missing-dir")

	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, state, pathpicker.InputOptions{
			Options: pathpicker.Options{
				CreatePolicy:    pathpicker.CreateAuto,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
			},
		})
	}, 780, 540)

	// Starting at a nonexistent path under CreateAuto shows the Create tag.
	if !tt.HasText("Create") {
		t.Fatalf("expected Create badge for nonexistent path, texts=%v", tt.Texts())
	}

	// Clear value to "", then transition directly to an existing directory.
	value.Set("")
	tt.Frame()
	if tt.HasText("Create") {
		t.Fatalf("empty value should not display Create badge, texts=%v", tt.Texts())
	}

	// Track whether "Create" badge ever appears during the transition from "" -> existing directory.
	value.Set("~/workspaces/mila-ui")
	tt.Frame()
	if tt.HasText("Create") {
		t.Fatalf("existing path flashed or retained Create badge, texts=%v", tt.Texts())
	}
}

func TestPathInputReadOnlyBlocksBrowseDialogAndLiveToggle(t *testing.T) {
	t.Run("initial ReadOnly disables Browse while keeping input focusable and copyable", func(t *testing.T) {
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		fs := newFakeFS()
		value := ui.NewSignal("~/workspaces/mila-ui")
		var changes []string
		var confirms []pathpicker.ConfirmEvent

		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				ReadOnly: prop.True,
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(state),
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
				},
				OnChange: func(next string) { changes = append(changes, next) },
			})
		}, 820, 620)

		browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse")
		if !ok {
			t.Fatal("missing Browse button")
		}
		if !browseBtn.Disabled {
			t.Fatalf("Browse button must be disabled when ReadOnly is true: %+v", browseBtn)
		}
		tt.ClickAt(testkit.AccessCenter(browseBtn))
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
			t.Fatal("clicking Browse opened dialog while ReadOnly is true")
		}

		// Programmatic OpenDialog must also stay closed under ReadOnly.
		state.OpenDialog()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
			t.Fatal("programmatic OpenDialog mounted dialog while ReadOnly is true")
		}

		// Main input stays focusable and copyable per InputOptions.ReadOnly contract.
		focusOmnibar(t, tt)
		tt.Frame()
		cb, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || !cb.Focused {
			t.Fatalf("ReadOnly main input must remain focusable: %+v", cb)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		tt.Frame()
		if got := tt.Clipboard(); got != "~/workspaces/mila-ui" {
			t.Fatalf("ReadOnly copy = %q, want %q", got, "~/workspaces/mila-ui")
		}
		if value.Peek() != "~/workspaces/mila-ui" || len(changes) != 0 || len(confirms) != 0 {
			t.Fatalf("ReadOnly state mutated: value=%q changes=%v confirms=%v", value.Peek(), changes, confirms)
		}
	})

	t.Run("toggling ReadOnly true while Browse dialog is open blocks confirm and closes dialog", func(t *testing.T) {
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		fs := newFakeFS()
		value := ui.NewSignal("~/workspaces/notes")
		readOnly := ui.NewSignal(false)
		var changes []string
		var confirms []pathpicker.ConfirmEvent
		var creates []pathpicker.CreateRequest

		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				ReadOnly: readOnly.Get,
				Options: pathpicker.Options{
					CreatePolicy:    pathpicker.CreateExplicit,
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(state),
					OnCreateDirectory: func(req pathpicker.CreateRequest) {
						creates = append(creates, req)
					},
					OnConfirm: func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
				},
				OnChange: func(next string) { changes = append(changes, next) },
			})
		}, 820, 620)

		openBrowse := func() ui.AccessInfo {
			t.Helper()
			browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse")
			if !ok || browseBtn.Disabled {
				t.Fatalf("missing enabled Browse button: %+v", browseBtn)
			}
			tt.ClickAt(testkit.AccessCenter(browseBtn))
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, ""); !ok {
				t.Fatal("Browse button did not open dialog")
			}
			confirmBtn, ok := tt.AccessByRole(ui.RoleButton, "Select \"notes\"")
			if !ok {
				confirmBtn, ok = tt.AccessByRole(ui.RoleButton, "Select \"workspaces\"")
			}
			if !ok {
				t.Fatalf("missing confirm button in open dialog; access=%+v", tt.AccessAll())
			}
			return confirmBtn
		}

		// Case 1: toggle ReadOnly synchronously before clicking Confirm (no intermediate frame).
		confirmBtn := openBrowse()
		readOnly.Set(true)
		tt.ClickAt(testkit.AccessCenter(confirmBtn))
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
			t.Fatal("attached browse dialog remained open after ReadOnly toggled to true")
		}
		if value.Peek() != "~/workspaces/notes" || len(changes) != 0 || len(confirms) != 0 || len(creates) != 0 {
			t.Fatalf("confirm bypassed ReadOnly toggle: value=%q changes=%v confirms=%v creates=%v",
				value.Peek(), changes, confirms, creates)
		}

		// Case 2: toggle ReadOnly to false, reopen dialog, select another directory, then
		// toggle ReadOnly to true and flush; dialog must close without mutating value.
		readOnly.Set(false)
		tt.Frame()
		openBrowse()
		if row, ok := tt.AccessByRole(ui.RoleOption, "mila-ui"); ok {
			tt.ClickAt(testkit.AccessCenter(row))
			tt.Frame()
		}
		readOnly.Set(true)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDialog, ""); ok {
			t.Fatal("attached browse dialog did not close when ReadOnly became true")
		}
		if browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse"); !ok || !browseBtn.Disabled {
			t.Fatalf("Browse button must be disabled after ReadOnly became true: %+v", browseBtn)
		}
		if value.Peek() != "~/workspaces/notes" || len(changes) != 0 || len(confirms) != 0 || len(creates) != 0 {
			t.Fatalf("ReadOnly toggle mutated value: value=%q changes=%v confirms=%v creates=%v",
				value.Peek(), changes, confirms, creates)
		}
	})
}

func TestEmptyBrowserOmnibarClearsMissingIcon(t *testing.T) {
	st := pathpicker.NewState("/missing")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
	tt := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{}) }, 780, 540)
	tt.SetReduceMotion(true)
	focusOmnibar(t, tt)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	readIcon := func() []color.RGBA {
		t.Helper()
		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || ed.Value != "" || ed.Invalid {
			t.Fatalf("empty field value=%q invalid=%t", ed.Value, ed.Invalid)
		}
		img := tt.Image()
		var pixels []color.RGBA
		for y := int(ed.Bounds.Y); y < int(ed.Bounds.Y+ed.Bounds.H); y++ {
			for x := int(ed.Bounds.X) - 24; x < int(ed.Bounds.X)-2; x++ {
				pixels = append(pixels, img.RGBAAt(x, y))
			}
		}
		return pixels
	}
	missing := readIcon()
	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadReady}) {
		t.Fatal("update rejected")
	}
	tt.Frame()
	if !slices.Equal(missing, readIcon()) {
		t.Fatal("empty omnibar shows a missing-directory icon")
	}
}
