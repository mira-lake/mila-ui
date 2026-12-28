package pathpicker_test

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRelativeRootPathInputNavigationAndConfirm(t *testing.T) {
	t.Run("dialog confirm top level relative file", func(t *testing.T) {
		st := pathpicker.NewState(".")
		defer st.Close()
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			if req.Path == "." {
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      ".",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "readme.md", IsDir: false}},
				})
				return
			}
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: req.RequestID,
				Path:      req.Path,
				Status:    pathpicker.LoadNotFound,
			})
		}
		value := ui.NewSignal("")
		var confirmed []pathpicker.ConfirmEvent
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					Mode:            pathpicker.ModeFile,
					OnLoadDirectory: load,
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
				},
			})
		}, 820, 600)

		st.OpenDialog()
		tt.Frame()
		p := centerOf(t, tt, ui.RoleListItem, "readme.md")
		browserPress(tt, p, 1)
		browserPress(tt, p, 2)
		tt.Frame()

		if value.Peek() != "readme.md" {
			t.Fatalf("value = %q, want %q", value.Peek(), "readme.md")
		}
		if st.CurrentPath() != "." {
			t.Fatalf("CurrentPath = %q, want %q", st.CurrentPath(), ".")
		}
		if len(confirmed) != 1 || confirmed[0].Path != "readme.md" || confirmed[0].IsDir {
			t.Fatalf("confirmed = %+v", confirmed)
		}
		for _, p := range loads {
			if p != "." {
				t.Fatalf("unexpected load request %q in %v", p, loads)
			}
		}
		if ed, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid {
			t.Fatalf("editor invalid=%v, loads=%v", ed.Invalid, loads)
		}
	})

	t.Run("dialog confirm nested relative directory", func(t *testing.T) {
		st := pathpicker.NewState("work")
		defer st.Close()
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			switch req.Path {
			case "work":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "sub", IsDir: true}},
				})
			case "work/sub":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work/sub",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "child", IsDir: true}},
				})
			default:
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadNotFound,
				})
			}
		}
		value := ui.NewSignal("")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					Mode:            pathpicker.ModeDirectory,
					ConfirmLabel:    prop.Str("Choose"),
					OnLoadDirectory: load,
				},
			})
		}, 820, 600)

		st.OpenDialog()
		tt.Frame()
		p := centerOf(t, tt, ui.RoleListItem, "sub")
		browserPress(tt, p, 1)
		if err := tt.Click("Choose"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		if value.Peek() != "work/sub" {
			t.Fatalf("value = %q, want %q", value.Peek(), "work/sub")
		}
		if st.CurrentPath() != "work" {
			t.Fatalf("CurrentPath = %q, want %q (loads=%v)", st.CurrentPath(), "work", loads)
		}
		for _, path := range loads {
			if strings.Contains(path, "work/sub/work") {
				t.Fatalf("doubled relative load %q in %v", path, loads)
			}
		}
	})

	t.Run("completion tab drill keeps pending relative directory request", func(t *testing.T) {
		st := pathpicker.NewState("work")
		defer st.Close()
		st.ApplyDirectoryResult(pathpicker.DirectoryResult{
			Path:    "work",
			Status:  pathpicker.LoadReady,
			Entries: []pathpicker.Entry{{Name: "sub", IsDir: true}},
		})
		var loads []pathpicker.LoadRequest
		value := ui.NewSignal("su")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					OnLoadDirectory: func(req pathpicker.LoadRequest) {
						loads = append(loads, req)
					},
				},
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()

		if value.Peek() != "work/sub/" {
			t.Fatalf("value = %q, want %q", value.Peek(), "work/sub/")
		}
		if st.CurrentPath() != "work/sub" {
			t.Fatalf("CurrentPath = %q, want %q", st.CurrentPath(), "work/sub")
		}
		if len(loads) != 1 || loads[0].Path != "work/sub" {
			t.Fatalf("loads = %+v, want single request for work/sub", loads)
		}
		select {
		case <-loads[0].Done:
			t.Fatal("work/sub request was unexpectedly canceled by a doubled path resolution")
		default:
		}
	})

	t.Run("completion click confirm and clear filter do not double relative base", func(t *testing.T) {
		st := pathpicker.NewState("work")
		defer st.Close()
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			switch req.Path {
			case "work":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "sub", IsDir: true}},
				})
			case "work/sub":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work/sub",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "leaf", IsDir: true}},
				})
			default:
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadNotFound,
				})
			}
		}
		value := ui.NewSignal("")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					Mode:            pathpicker.ModeDirectory,
					OnLoadDirectory: load,
				},
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		tt.ClickAt(centerOf(t, tt, ui.RoleListItem, "sub"))
		tt.Frame()
		if value.Peek() != "work/sub" || st.CurrentPath() != "work" {
			t.Fatalf("after click confirm: value=%q current=%q loads=%v", value.Peek(), st.CurrentPath(), loads)
		}

		// Clear filter from a relative no-match state.
		value.Set("work/sub/missing")
		tt.Frame()
		focusOmnibar(t, tt)
		tt.Frame()
		if err := tt.Click("Clear filter"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if value.Peek() != "work/sub/" || st.CurrentPath() != "work/sub" {
			t.Fatalf("after clear filter: value=%q current=%q loads=%v", value.Peek(), st.CurrentPath(), loads)
		}
		for _, path := range loads {
			if strings.Contains(path, "work/sub/work") {
				t.Fatalf("doubled relative load %q in %v", path, loads)
			}
		}
	})
}

func TestCreateFolderEscapeClosesHelpTipFirst(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
	tt := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			CreatePolicy:      pathpicker.CreateExplicit,
			OnCreateDirectory: func(pathpicker.CreateRequest) {},
		})
	}, 780, 540)

	st.BeginCreateFolder("")
	tt.Frame()
	tt.Type("docs")
	tt.Frame()

	helpBtn, ok := tt.AccessByRole(ui.RoleButton, "Navigation & Shortcuts")
	if !ok {
		t.Fatal("missing help button")
	}
	tt.ClickAt(testkit.AccessCenter(helpBtn))
	tt.Frame()
	if !tt.HasText("Move selection") {
		t.Fatalf("help tip did not open: texts=%v", tt.Texts())
	}

	// First Escape must close HelpTip and preserve the inline folder draft.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Move selection") {
		t.Fatal("first Escape left HelpTip open")
	}
	draft, ok := tt.AccessByRole(ui.RoleTextField, "New Folder")
	if !ok || draft.Value != "docs" {
		t.Fatalf("first Escape destroyed inline draft: ok=%v draft=%+v", ok, draft)
	}

	// Second Escape closes the inline folder draft.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "New Folder"); ok {
		t.Fatal("second Escape did not cancel inline draft")
	}
}

func TestInlineCreateResultPreservesBoundValue(t *testing.T) {
	t.Run("missing parent with child query keeps bound value", func(t *testing.T) {
		st := pathpicker.NewState("~/missing-parent")
		defer st.Close()
		var req pathpicker.CreateRequest
		var changes []string
		value := ui.NewSignal("~/missing-parent/child")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				OnChange: func(s string) { changes = append(changes, s) },
				Options: pathpicker.Options{
					CreatePolicy: pathpicker.CreateExplicit,
					OnLoadDirectory: func(r pathpicker.LoadRequest) {
						st.ApplyDirectoryResult(pathpicker.DirectoryResult{
							RequestID: r.RequestID,
							Path:      r.Path,
							Status:    pathpicker.LoadNotFound,
						})
					},
					OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
				},
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		if err := tt.Click(`Create folder "missing-parent"`); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if req.RequestID == 0 {
			t.Fatal("missing create request")
		}
		if !st.ApplyCreateResult(pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  "~",
			CreatedPath: "~/missing-parent",
		}) {
			t.Fatal("create result rejected")
		}
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok {
			t.Fatal("missing combobox")
		}
		if value.Peek() != "~/missing-parent/child" || ed.Value != "~/missing-parent/child" {
			t.Fatalf("bound value=%q editor=%q, want both ~/missing-parent/child", value.Peek(), ed.Value)
		}
		if len(changes) != 0 {
			t.Fatalf("unexpected OnChange calls %v", changes)
		}
	})

	t.Run("delayed missing dir reply after host edits value in same directory", func(t *testing.T) {
		st := pathpicker.NewState("/missing")
		defer st.Close()
		var req pathpicker.CreateRequest
		var confirmed []pathpicker.ConfirmEvent
		value := ui.NewSignal("/missing/")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					CreatePolicy: pathpicker.CreateExplicit,
					OnLoadDirectory: func(r pathpicker.LoadRequest) {
						st.ApplyDirectoryResult(pathpicker.DirectoryResult{
							RequestID: r.RequestID,
							Path:      r.Path,
							Status:    pathpicker.LoadNotFound,
						})
					},
					OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
					OnConfirm:         func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
				},
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		if err := tt.Click(`Create folder "missing"`); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if req.RequestID == 0 {
			t.Fatal("missing create request")
		}

		// Host updates value to a child query in the same directory before reply arrives.
		value.Set("/missing/new")
		tt.Frame()
		if ed, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Value != "/missing/new" {
			t.Fatalf("editor did not adopt host value: %+v", ed)
		}

		if !st.ApplyCreateResult(pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  "/",
			CreatedPath: "/missing",
		}) {
			t.Fatal("create result rejected")
		}
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || ed.Value != "/missing/new" || value.Peek() != "/missing/new" {
			t.Fatalf("stale create reply overwrote input: value=%q editor=%q", value.Peek(), ed.Value)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(confirmed) != 0 {
			t.Fatalf("pressing Enter on nonexistent /missing/new confirmed stale directory: %+v", confirmed)
		}
	})

	t.Run("browser delayed missing dir reply preserves in-flight omnibar edit", func(t *testing.T) {
		st := pathpicker.NewState("/missing")
		defer st.Close()
		var req pathpicker.CreateRequest
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				CreatePolicy: pathpicker.CreateExplicit,
				OnLoadDirectory: func(r pathpicker.LoadRequest) {
					st.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: r.RequestID,
						Path:      r.Path,
						Status:    pathpicker.LoadNotFound,
					})
				},
				OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
			})
		}, 820, 600)

		if err := tt.Click(`Create folder "missing"`); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyEnd)
		tt.Type("new")
		tt.Frame()

		if !st.ApplyCreateResult(pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  "/",
			CreatedPath: "/missing",
		}) {
			t.Fatal("create result rejected")
		}
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || ed.Value != "/missing/new" {
			t.Fatalf("delayed create reply overwrote browser omnibar edit: %+v", ed)
		}
	})

	t.Run("unsolicited child insert in inline input keeps bound value", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "app", IsDir: true})
		value := ui.NewSignal("/work/app")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{})
		}, 820, 600)

		if !st.ApplyCreateResult(pathpicker.CreateResult{
			ParentPath:  "/work",
			CreatedPath: "/work/newdir",
		}) {
			t.Fatal("unsolicited create result rejected")
		}
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || ed.Value != "/work/app" || value.Peek() != "/work/app" {
			t.Fatalf("unsolicited insert drifted inline input: value=%q editor=%q", value.Peek(), ed.Value)
		}
	})
}

func TestBatchedEditAndKeyUsesFreshSession(t *testing.T) {
	t.Run("tab after batched replace drills into matching folder", func(t *testing.T) {
		st := loadedWork(t,
			pathpicker.Entry{Name: "alpha", IsDir: true},
			pathpicker.Entry{Name: "beta", IsDir: true},
			pathpicker.Entry{Name: "gamma", IsDir: true},
		)
		var ctx *ui.Context
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(ui.Cmd, ui.KeyA)
		ctx.Post(func() {
			tt.TextInputState().Client.ReplaceText(nil, "/work/g")
			tt.Key(0, ui.KeyTab)
		})
		tt.Frame()
		if st.CurrentPath() != "/work/gamma" {
			t.Fatalf("CurrentPath = %q, want %q", st.CurrentPath(), "/work/gamma")
		}
	})

	t.Run("down after batched replace steps inside filtered matches", func(t *testing.T) {
		st := loadedWork(t,
			pathpicker.Entry{Name: "alpha", IsDir: true},
			pathpicker.Entry{Name: "gamma1", IsDir: true},
			pathpicker.Entry{Name: "gamma2", IsDir: true},
		)
		var ctx *ui.Context
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(ui.Cmd, ui.KeyA)
		ctx.Post(func() {
			tt.TextInputState().Client.ReplaceText(nil, "/work/g")
			tt.Key(0, ui.KeyDown)
		})
		tt.Frame()
		if st.SelectedPath() != "/work/gamma2" {
			t.Fatalf("SelectedPath = %q, want %q", st.SelectedPath(), "/work/gamma2")
		}
	})

	t.Run("backspace after batched replace steps up to parent", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var ctx *ui.Context
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(ui.Cmd, ui.KeyA)
		ctx.Post(func() {
			tt.TextInputState().Client.ReplaceText(nil, "/work/alpha/")
			tt.Key(0, ui.KeyBackspace)
		})
		tt.Frame()
		ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
		if !ok || st.CurrentPath() != "/work" || ed.Value != "/work/" {
			t.Fatalf("CurrentPath = %q, editor = %q, want /work and /work/", st.CurrentPath(), ed.Value)
		}
	})

	t.Run("submit after batched edit uses view refreshed by flush", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		deliverSub := ui.NewSignal(false)
		var ctx *ui.Context
		var confirms []string
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			ui.Watch(deliverSub.Get, func(ready, _ bool) {
				if ready {
					st.ApplyDirectoryResult(pathpicker.DirectoryResult{
						Path:    "/work/alpha",
						Status:  pathpicker.LoadReady,
						Entries: []pathpicker.Entry{{Name: "target", IsDir: true}},
					})
				}
			})
			pathpicker.Browser(st, pathpicker.Options{
				OnConfirm: func(ev pathpicker.ConfirmEvent) {
					confirms = append(confirms, ev.Path)
				},
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(ui.Cmd, ui.KeyA)
		ctx.Post(func() {
			deliverSub.Set(true)
			tt.TextInputState().Client.ReplaceText(nil, "/work/alpha/tar")
			tt.Key(0, ui.KeyEnter)
		})
		tt.Frame()
		if len(confirms) != 1 || confirms[0] != "/work/alpha/target" {
			t.Fatalf("confirms = %v, want [/work/alpha/target]", confirms)
		}
	})
}

func TestLocalDirectionOverrideAndLogicalNavigationPadding(t *testing.T) {
	t.Run("local RTL override survives view refresh", func(t *testing.T) {
		renderBrowser := func(windowDir, localDir ui.Direction, triggerRefresh bool) (crumbRemounted bool, confirmPixels []color.RGBA, rowBarOnRight bool) {
			st := loadedWork(t,
				pathpicker.Entry{Name: "alpha", IsDir: true},
				pathpicker.Entry{Name: "beta", IsDir: true},
			)
			tt := newEnTester(t, func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					col := ui.Column().Style(s.Size(s.Fill))
					if localDir != 0 {
						col.Direction(localDir)
					}
					col.Children(func() {
						pathpicker.Browser(st, pathpicker.Options{
							ConfirmLabel: prop.Str("Choose"),
						})
					})
				})
			}, 780, 540)
			if windowDir == ui.RightToLeft {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			crumbBefore, ok := tt.AccessByRole(ui.RoleButton, "work")
			if !ok {
				t.Fatalf("missing breadcrumb button: %+v", tt.AccessAll())
			}
			if triggerRefresh {
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyDown)
				tt.Frame()
			}
			crumbAfter, ok := tt.AccessByRole(ui.RoleButton, "work")
			if !ok {
				t.Fatalf("missing breadcrumb button after refresh")
			}
			crumbRemounted = crumbAfter.ID != crumbBefore.ID

			confirmBtn, ok := tt.AccessByRole(ui.RoleButton, "Choose")
			if !ok {
				t.Fatalf("missing Choose button")
			}
			img := tt.Image()
			for y := int(confirmBtn.Bounds.Y); y < int(confirmBtn.Bounds.Y+confirmBtn.Bounds.H); y++ {
				for x := int(confirmBtn.Bounds.X); x < int(confirmBtn.Bounds.X+confirmBtn.Bounds.W); x++ {
					confirmPixels = append(confirmPixels, img.RGBAAt(x, y))
				}
			}

			if triggerRefresh {
				row, ok := tt.AccessByRole(ui.RoleListItem, "alpha")
				if !ok {
					t.Fatalf("missing alpha row")
				}
				// Compare accent selection-bar pixel presence on left edge vs right edge of row.
				leftDiff, rightDiff := 0, 0
				midY := int(row.Bounds.Y + row.Bounds.H/2)
				bg := img.RGBAAt(int(row.Bounds.X+row.Bounds.W/2), midY)
				for dx := 0; dx < 8; dx++ {
					if img.RGBAAt(int(row.Bounds.X)+dx, midY) != bg {
						leftDiff++
					}
					if img.RGBAAt(int(row.Bounds.X+row.Bounds.W)-1-dx, midY) != bg {
						rightDiff++
					}
				}
				rowBarOnRight = rightDiff > leftDiff
			}
			return
		}

		_, windowRTLConfirm, windowRTLBarRight := renderBrowser(ui.RightToLeft, 0, true)
		remounted, localRTLConfirm, localRTLBarRight := renderBrowser(ui.LeftToRight, ui.RightToLeft, true)

		if remounted {
			t.Fatal("local RTL breadcrumb bar remounted on view refresh")
		}
		if !slices.Equal(localRTLConfirm, windowRTLConfirm) {
			t.Fatal("local RTL confirm button diverged from window RTL after view refresh")
		}
		if !windowRTLBarRight || !localRTLBarRight {
			t.Fatalf("selection bar expected on right edge in RTL: windowRTL=%v localRTL=%v", windowRTLBarRight, localRTLBarRight)
		}
	})

	t.Run("RTL navigation uses logical start and end padding", func(t *testing.T) {
		measureNavStartGap := func(dir ui.Direction) float32 {
			st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
			tt := newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{})
			}, 780, 540)
			tt.SetDirection(dir)
			tt.Frame()
			nav, ok := tt.AccessByRole(ui.RoleNavigation, "Path breadcrumb")
			if !ok {
				t.Fatal("missing breadcrumb navigation")
			}
			list, ok := tt.AccessByRole(ui.RoleList, "/work")
			if !ok {
				t.Fatal("missing directory list")
			}
			// In LTR, start edge is list.Bounds.X; in RTL, start edge is list.Bounds.X+list.Bounds.W.
			if dir == ui.RightToLeft {
				return (list.Bounds.X + list.Bounds.W) - (nav.Bounds.X + nav.Bounds.W)
			}
			return nav.Bounds.X - list.Bounds.X
		}
		ltrGap := measureNavStartGap(ui.LeftToRight)
		rtlGap := measureNavStartGap(ui.RightToLeft)
		if ltrGap != rtlGap {
			t.Fatalf("breadcrumb start padding asymmetric across directions: LTR=%v RTL=%v", ltrGap, rtlGap)
		}
	})
}

func TestBreadcrumbBarPreservesHeldPressAcrossAsyncLoadComplete(t *testing.T) {
	t.Run("browser ancestor breadcrumb survives async load ready", func(t *testing.T) {
		fs := newFakeFS()
		fs.deferL = true
		st := pathpicker.NewState("~/workspaces/mila-ui")
		defer st.Close()
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(st),
			})
		}, 780, 540)

		if len(fs.reqs) != 1 || fs.reqs[0].Path != "~/workspaces/mila-ui" {
			t.Fatalf("expected initial pending load, got %+v", fs.reqs)
		}
		crumb, ok := tt.AccessByRole(ui.RoleButton, "workspaces")
		if !ok || crumb.Disabled {
			t.Fatalf("expected enabled workspaces breadcrumb while loading: ok=%v btn=%+v", ok, crumb)
		}
		p := testkit.AccessCenter(crumb)
		tt.PressButton(p, 0, 1)

		// Deliver async load while breadcrumb is still held down.
		if !fs.deliver(st, fs.reqs[0]) {
			t.Fatal("failed to deliver initial load")
		}
		tt.Frame()

		crumbAfter, ok := tt.AccessByRole(ui.RoleButton, "workspaces")
		if !ok || crumbAfter.ID != crumb.ID {
			t.Fatalf("breadcrumb button remounted during async load completion: before=%d after=%d", crumb.ID, crumbAfter.ID)
		}

		tt.ReleaseButton(p, 0)
		tt.Frame()
		if st.CurrentPath() != "~/workspaces" {
			t.Fatalf("held breadcrumb click was dropped: CurrentPath=%q, want ~/workspaces", st.CurrentPath())
		}
	})

	t.Run("attached dialog dotfiles toggle survives async load ready", func(t *testing.T) {
		fs := newFakeFS()
		fs.deferL = true
		st := pathpicker.NewState("~/workspaces/mila-ui")
		defer st.Close()
		value := ui.NewSignal("~/workspaces/mila-ui/")
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(st),
				},
			})
		}, 820, 620)

		st.OpenDialog()
		tt.Frame()
		tt.Frame()
		if len(fs.reqs) < 2 {
			t.Fatalf("expected dialog load request, got %+v", fs.reqs)
		}
		toggle, ok := tt.AccessByRole(ui.RoleButton, "Show hidden items")
		if !ok || toggle.Disabled {
			t.Fatalf("expected enabled dotfiles toggle while loading: ok=%v btn=%+v", ok, toggle)
		}
		p := testkit.AccessCenter(toggle)
		tt.PressButton(p, 0, 1)

		// Deliver dialog's async load while dotfiles toggle is held down.
		if !fs.deliver(st, fs.reqs[len(fs.reqs)-1]) {
			t.Fatal("failed to deliver dialog load")
		}
		tt.Frame()

		toggleAfter, ok := tt.AccessByRole(ui.RoleButton, "Show hidden items")
		if !ok || toggleAfter.ID != toggle.ID {
			t.Fatalf("dotfiles toggle remounted during async load: before=%+v after=%+v", toggle, toggleAfter)
		}

		tt.ReleaseButton(p, 0)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Hide dotfiles"); !ok {
			t.Fatalf("held dotfiles toggle click in attached dialog was dropped after async load completion; before=%+v after=%+v texts=%v", toggle, toggleAfter, tt.Texts())
		}
	})
}

func TestPreloadedDialogRoutesZeroRequestIDDirectoryResult(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	value := ui.NewSignal("~/workspaces/")
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{})
	}, 820, 620)

	st.OpenDialog()
	tt.Frame()

	// Navigate inside the preloaded dialog to a subdirectory and push RequestID 0 results.
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("sub/")
	tt.Frame()

	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path:    "~/workspaces/sub",
		Status:  pathpicker.LoadReady,
		Entries: []pathpicker.Entry{{Name: "docs", IsDir: true}},
	}) {
		t.Fatal("preloaded zero-RequestID result rejected")
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "docs"); !ok {
		t.Fatalf("preloaded dialog did not receive zero-RequestID entries: texts=%v", tt.Texts())
	}
}

func TestPreloadedDialogDirectoryConfirmSeedsParentSnapshot(t *testing.T) {
	st := pathpicker.NewState("/a")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path:    "/a",
		Status:  pathpicker.LoadReady,
		Entries: []pathpicker.Entry{{Name: "b", IsDir: true}},
	})
	value := ui.NewSignal("/a/")
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{
			Options: pathpicker.Options{
				Mode:         pathpicker.ModeDirectory,
				ConfirmLabel: prop.Str("Choose"),
			},
		})
	}, 820, 620)

	st.OpenDialog()
	tt.Frame()

	// Enter /a/b inside the preloaded dialog and supply its entries.
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("b/")
	tt.Frame()
	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path:    "/a/b",
		Status:  pathpicker.LoadReady,
		Entries: []pathpicker.Entry{{Name: "sub", IsDir: true}},
	}) {
		t.Fatal("preloaded /a/b entries rejected")
	}
	tt.Frame()

	// Select and confirm /a/b/sub.
	p := centerOf(t, tt, ui.RoleListItem, "sub")
	browserPress(tt, p, 1)
	if err := tt.Click("Choose"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if value.Peek() != "/a/b/sub" {
		t.Fatalf("value = %q, want /a/b/sub", value.Peek())
	}

	// Reopening completion in PathInput must still have /a/b's preloaded snapshot.
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "sub"); !ok {
		t.Fatalf("parent snapshot /a/b was dropped after preloaded directory confirm: texts=%v", tt.Texts())
	}
}

func TestCompletionPressRejectsDirectoryToFileMutation(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "item", IsDir: true})
	value := ui.NewSignal("/work/")
	var confirms []pathpicker.ConfirmEvent
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{
			Options: pathpicker.Options{
				Mode:      pathpicker.ModeFile,
				OnConfirm: func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
			},
		})
	}, 780, 540)

	focusOmnibar(t, tt)
	tt.Frame()

	p := centerOf(t, tt, ui.RoleListItem, "item")
	tt.PressButton(p, 0, 1)

	// Replace the directory with a selectable file of the same normalized path before release.
	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path:    "/work",
		Status:  pathpicker.LoadReady,
		Entries: []pathpicker.Entry{{Name: "item", IsDir: false}},
	}) {
		t.Fatal("replacement listing rejected")
	}
	tt.Frame()

	tt.ReleaseButton(p, 0)
	tt.Frame()

	if len(confirms) != 0 || value.Peek() != "/work/" {
		t.Fatalf("directory-to-file mutation confirmed unexpectedly: confirms=%+v value=%q", confirms, value.Peek())
	}
}

func TestEmptyInputAndClearedOmnibarHideWillCreateStyling(t *testing.T) {
	t.Run("empty PathInput with missing default dir has no create border", func(t *testing.T) {
		st := pathpicker.NewState("/missing")
		defer st.Close()
		st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
		var frame ui.Element
		tt := newEnTester(t, func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				frame = pathpicker.PathInput(ui.NewSignal(""), st, pathpicker.InputOptions{
					Options: pathpicker.Options{CreatePolicy: pathpicker.CreateAuto},
				})
			})
		}, 780, 540)

		readBorder := func() []color.RGBA {
			b := frame.LayoutBounds()
			img := tt.Image()
			var out []color.RGBA
			for x := int(b.X); x < int(b.X+b.W); x++ {
				out = append(out, img.RGBAAt(x, int(b.Y)))
			}
			return out
		}
		missingBorder := readBorder()
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadReady}) {
			t.Fatal("ready update rejected")
		}
		tt.Frame()
		readyBorder := readBorder()
		if !slices.Equal(missingBorder, readyBorder) {
			t.Fatal("empty PathInput under CreateAuto painted a create-state border for missing default directory")
		}
	})

	t.Run("cleared Browser omnibar under CreateAuto clears create icon and border", func(t *testing.T) {
		st := pathpicker.NewState("/missing")
		defer st.Close()
		st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
		tt := newEnTester(t, func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				pathpicker.Browser(st, pathpicker.Options{CreatePolicy: pathpicker.CreateAuto})
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()

		readIconAndEdge := func() []color.RGBA {
			t.Helper()
			ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
			if !ok || ed.Value != "" {
				t.Fatalf("expected cleared omnibar, got %+v", ed)
			}
			img := tt.Image()
			var pixels []color.RGBA
			for y := int(ed.Bounds.Y); y < int(ed.Bounds.Y+ed.Bounds.H); y++ {
				for x := max(0, int(ed.Bounds.X)-24); x < int(ed.Bounds.X); x++ {
					pixels = append(pixels, img.RGBAAt(x, y))
				}
			}
			return pixels
		}
		whileMissing := readIconAndEdge()
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadReady}) {
			t.Fatal("ready update rejected")
		}
		tt.Frame()
		if !slices.Equal(whileMissing, readIconAndEdge()) {
			t.Fatal("cleared Browser omnibar under CreateAuto still rendered create-state icon or border")
		}
	})
}

func TestDisabledBrowserTitleAndFooterIconsDesaturate(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
	disabled := ui.NewSignal(false)
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := a.Tokens()

	tt := newEnTester(t, func() {
		theme.AdoptOptions(ui.NewSignal(a.Options))
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				pathpicker.Browser(st, pathpicker.Options{
					Title:    prop.Str("Projects"),
					IconTint: theme.TintPercent(100),
				})
			})
		})
	}, 780, 540)

	heading, ok := tt.AccessNamed("Projects")
	if !ok {
		t.Fatal("missing Projects heading")
	}
	targetLbl, ok := tt.AccessNamed("Target")
	if !ok {
		t.Fatal("missing footer Target label")
	}
	titleIconRect := ui.Rect{X: max(float32(0), heading.Bounds.X-30), Y: heading.Bounds.Y - 4, W: 28, H: heading.Bounds.H + 8}
	footerIconRect := ui.Rect{X: max(float32(0), targetLbl.Bounds.X-34), Y: targetLbl.Bounds.Y - 4, W: 30, H: 36}

	countColor := func(r ui.Rect, target s.Color) int {
		img := tt.Image()
		want := color.RGBA{R: target.R, G: target.G, B: target.B, A: 255}
		hits := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if img.RGBAAt(x, y) == want {
					hits++
				}
			}
		}
		return hits
	}
	countChromatic := func(r ui.Rect) int {
		img := tt.Image()
		hits := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				mx := max(c.R, max(c.G, c.B))
				mn := min(c.R, min(c.G, c.B))
				if int(mx)-int(mn) > 25 {
					hits++
				}
			}
		}
		return hits
	}

	if countColor(titleIconRect, tok.Accent.Blue.Text) == 0 {
		t.Fatal("enabled Browser title icon missing Accent.Blue.Text")
	}
	if countChromatic(footerIconRect) == 0 {
		t.Fatal("enabled Browser footer folder icon expected vivid chromatic pixels at IconTint 100%")
	}

	disabled.Set(true)
	tt.Frame()
	tt.Frame()

	if hits := countColor(titleIconRect, tok.Accent.Blue.Text); hits != 0 {
		t.Errorf("disabled Browser title icon still painted %d pixels in Accent.Blue.Text", hits)
	}
	if hits := countColor(titleIconRect, tok.Disabled.Icon); hits == 0 {
		t.Errorf("disabled Browser title icon missing Disabled.Icon")
	}
	if hits := countChromatic(footerIconRect); hits != 0 {
		t.Errorf("disabled Browser footer icon still painted %d chromatic pixels", hits)
	}
}

func TestDuplicatePathsAllowKeyboardNavigationPastSecondRow(t *testing.T) {
	t.Run("two selectable duplicate paths advance to third entry", func(t *testing.T) {
		st := loadedWork(t,
			pathpicker.Entry{Name: "a", Path: "/work/a", IsDir: true},
			pathpicker.Entry{Name: "a", Path: "/work/a", IsDir: true},
			pathpicker.Entry{Name: "b", Path: "/work/b", IsDir: true},
		)
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/a" {
			t.Fatalf("1st Down SelectedPath = %q, want /work/a", st.SelectedPath())
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/a" {
			t.Fatalf("2nd Down SelectedPath = %q, want /work/a", st.SelectedPath())
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/b" {
			t.Fatalf("3rd Down SelectedPath = %q, want /work/b", st.SelectedPath())
		}
	})

	t.Run("disabled first duplicate does not clear selectable second duplicate", func(t *testing.T) {
		st := loadedWork(t,
			pathpicker.Entry{Name: "a", Path: "/work/a", IsDir: true, Disabled: true},
			pathpicker.Entry{Name: "a", Path: "/work/a", IsDir: true},
			pathpicker.Entry{Name: "b", Path: "/work/b", IsDir: true},
		)
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/a" {
			t.Fatalf("1st Down SelectedPath = %q, want /work/a", st.SelectedPath())
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/b" {
			t.Fatalf("2nd Down SelectedPath = %q, want /work/b", st.SelectedPath())
		}
	})
}

func TestFilteredExactMatchScrollsIntoView(t *testing.T) {
	entries := make([]pathpicker.Entry, 0, 21)
	for i := 1; i <= 20; i++ {
		entries = append(entries, pathpicker.Entry{Name: fmt.Sprintf("doc-%02d", i), IsDir: true})
	}
	entries = append(entries, pathpicker.Entry{Name: "doc", IsDir: false})
	st := loadedWork(t, entries...)

	tt := newEnTester(t, func() {
		pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{
			MaxSuggestions: 2,
			Options: pathpicker.Options{
				Mode: pathpicker.ModeFile,
			},
		})
	}, 780, 540)

	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("doc")
	tt.Frame()
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleListItem, "doc")
	if !ok || !row.Selected || row.Offscreen || row.Bounds.H < 20 {
		t.Fatalf("exact filtered match 'doc' not scrolled into view: ok=%v row=%+v selected=%q", ok, row, st.SelectedPath())
	}
}

func TestDrillButtonsHaveDistinctAccessibleNames(t *testing.T) {
	for _, surface := range []string{"completion", "dialog", "browser"} {
		t.Run(surface, func(t *testing.T) {
			st := loadedWork(t,
				pathpicker.Entry{Name: "alpha", IsDir: true},
				pathpicker.Entry{Name: "beta", IsDir: true},
			)
			tt := newEnTester(t, func() {
				if surface == "browser" {
					pathpicker.Browser(st, pathpicker.Options{})
					return
				}
				pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{})
			}, 780, 540)

			switch surface {
			case "completion":
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyDown) // highlight alpha so active Tab variant is also exercised
				tt.Frame()
			case "dialog":
				st.OpenDialog()
				tt.Frame()
			}

			alphaBtn, okA := tt.AccessByRole(ui.RoleButton, "Open directory alpha")
			betaBtn, okB := tt.AccessByRole(ui.RoleButton, "Open directory beta")
			if !okA || !okB || alphaBtn.ID == betaBtn.ID {
				t.Fatalf("expected distinct drill buttons for alpha/beta: okA=%v okB=%v all=%+v", okA, okB, tt.AccessAll())
			}
		})
	}
}

func TestRelativeRootPathInputRemountAndRollback(t *testing.T) {
	t.Run("remount preserves host relative base", func(t *testing.T) {
		st := pathpicker.NewState("/work")
		defer st.Close()
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			if req.Path == "/work/sub" {
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "/work/sub",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "leaf", IsDir: true}},
				})
				return
			}
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: req.RequestID,
				Path:      req.Path,
				Status:    pathpicker.LoadNotFound,
			})
		}
		show := ui.NewSignal(true)
		value := ui.NewSignal("sub/")
		tt := newEnTester(t, func() {
			ui.Show(show, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{
					Options: pathpicker.Options{OnLoadDirectory: load},
				})
			})
		}, 820, 600)

		if st.CurrentPath() != "/work/sub" {
			t.Fatalf("initial CurrentPath = %q, want /work/sub", st.CurrentPath())
		}

		show.Set(false)
		tt.Frame()
		show.Set(true)
		tt.Frame()
		tt.Frame()

		if st.CurrentPath() != "/work/sub" {
			t.Fatalf("after remount CurrentPath = %q, want /work/sub (loads=%v)", st.CurrentPath(), loads)
		}
		if len(loads) != 1 || loads[0] != "/work/sub" {
			t.Fatalf("unexpected loads after same-value remount: %v", loads)
		}
		focusOmnibar(t, tt)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleListItem, "leaf"); !ok {
			t.Fatalf("lost /work/sub snapshot after same-value remount: texts=%v", tt.Texts())
		}
	})

	t.Run("remount after tab drill preserves dot relative base", func(t *testing.T) {
		st := pathpicker.NewState("work")
		defer st.Close()
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			switch req.Path {
			case "work":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "sub", IsDir: true}},
				})
			case "work/sub":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "work/sub",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "leaf", IsDir: true}},
				})
			default:
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadNotFound,
				})
			}
		}
		show := ui.NewSignal(true)
		value := ui.NewSignal("su")
		tt := newEnTester(t, func() {
			ui.Show(show, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{
					Options: pathpicker.Options{OnLoadDirectory: load},
				})
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if value.Peek() != "work/sub/" || st.CurrentPath() != "work/sub" {
			t.Fatalf("after Tab: value=%q current=%q", value.Peek(), st.CurrentPath())
		}

		show.Set(false)
		tt.Frame()
		show.Set(true)
		tt.Frame()
		tt.Frame()

		if st.CurrentPath() != "work/sub" {
			t.Fatalf("after remount CurrentPath = %q, want work/sub (loads=%v)", st.CurrentPath(), loads)
		}
		for _, p := range loads {
			if strings.Contains(p, "work/sub/work") {
				t.Fatalf("doubled relative load %q in %v", p, loads)
			}
		}
	})

	t.Run("sync disable rollback preserves relative base", func(t *testing.T) {
		st := pathpicker.NewState("/work")
		defer st.Close()
		var root ui.Element
		var loads []string
		load := func(req pathpicker.LoadRequest) {
			loads = append(loads, req.Path)
			switch req.Path {
			case "/work/sub":
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "/work/sub",
					Status:    pathpicker.LoadReady,
					Entries:   []pathpicker.Entry{{Name: "alpha", IsDir: true}},
				})
			case "/work/sub/alpha":
				root.Disabled(true)
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      "/work/sub/alpha",
					Status:    pathpicker.LoadNotFound,
				})
			default:
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadNotFound,
				})
			}
		}
		value := ui.NewSignal("sub/a")
		tt := newEnTester(t, func() {
			root = pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{OnLoadDirectory: load},
			})
		}, 820, 600)

		if st.CurrentPath() != "/work/sub" {
			t.Fatalf("initial CurrentPath = %q, want /work/sub", st.CurrentPath())
		}
		focusOmnibar(t, tt)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()

		if st.CurrentPath() != "/work/sub" || value.Peek() != "sub/a" {
			t.Fatalf("after rollback: current=%q value=%q loads=%v", st.CurrentPath(), value.Peek(), loads)
		}
		root.Disabled(false)
		tt.Frame()
		tt.Frame()
		if st.CurrentPath() != "/work/sub" {
			t.Fatalf("after re-enable: current=%q loads=%v", st.CurrentPath(), loads)
		}
		for _, p := range loads {
			if strings.Contains(p, "/work/sub/sub") {
				t.Fatalf("doubled relative load %q after rollback in %v", p, loads)
			}
		}
	})
}

func TestBatchedListingChangeWithUnchangedText(t *testing.T) {
	t.Run("tab does not drill removed directory", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var ctx *ui.Context
		var loads []string
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					loads = append(loads, req.Path)
				},
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if st.SelectedPath() != "/work/alpha" {
			t.Fatalf("initial SelectedPath = %q, want /work/alpha", st.SelectedPath())
		}

		loads = nil
		ctx.Post(func() {
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				Path:    "/work",
				Status:  pathpicker.LoadReady,
				Entries: []pathpicker.Entry{{Name: "beta", IsDir: true}},
			})
			tt.Key(0, ui.KeyTab)
		})
		tt.Frame()

		if st.CurrentPath() != "/work" {
			t.Fatalf("Tab drilled into removed directory: CurrentPath=%q loads=%v", st.CurrentPath(), loads)
		}
		if len(loads) != 0 {
			t.Fatalf("unexpected load requests for removed directory: %v", loads)
		}
	})

	t.Run("down steps inside replaced listing", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var ctx *ui.Context
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		focusOmnibar(t, tt)
		ctx.Post(func() {
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				Path:   "/work",
				Status: pathpicker.LoadReady,
				Entries: []pathpicker.Entry{
					{Name: "gamma", IsDir: true},
					{Name: "delta", IsDir: true},
				},
			})
			tt.Key(0, ui.KeyDown)
		})
		tt.Frame()

		// Alphabetical sort puts delta before gamma; first Down must land on delta.
		if st.SelectedPath() != "/work/delta" {
			t.Fatalf("Down SelectedPath = %q, want /work/delta", st.SelectedPath())
		}
	})

	t.Run("slash does not drill removed directory", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var ctx *ui.Context
		var loads []string
		tt := newEnTester(t, func() {
			ctx = ui.Current()
			pathpicker.Browser(st, pathpicker.Options{
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					loads = append(loads, req.Path)
				},
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyEnd)
		tt.Type("al")
		tt.Frame()
		if st.SelectedPath() != "/work/alpha" {
			t.Fatalf("initial SelectedPath = %q, want /work/alpha", st.SelectedPath())
		}

		loads = nil
		ctx.Post(func() {
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				Path:    "/work",
				Status:  pathpicker.LoadReady,
				Entries: []pathpicker.Entry{{Name: "beta", IsDir: true}},
			})
			tt.Type("/")
		})
		tt.Frame()

		if st.CurrentPath() != "/work/al" {
			t.Fatalf("typed slash resolved to %q, want literal /work/al (loads=%v)", st.CurrentPath(), loads)
		}
		for _, p := range loads {
			if p == "/work/alpha" {
				t.Fatalf("unexpected load request for removed /work/alpha: %v", loads)
			}
		}
	})
}

func TestPreloadedSameDirectoryLoadingToReadyUpdatesParentAndDialog(t *testing.T) {
	for _, tc := range []struct {
		name          string
		initialStatus pathpicker.LoadStatus
		confirmSub    bool
	}{
		{"loading_then_cancel", pathpicker.LoadLoading, false},
		{"loading_then_confirm", pathpicker.LoadLoading, true},
		{"notfound_then_cancel", pathpicker.LoadNotFound, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := pathpicker.NewState("/work")
			defer st.Close()
			if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				Path:   "/work",
				Status: tc.initialStatus,
			}) {
				t.Fatal("initial preloaded status rejected")
			}
			value := ui.NewSignal("/work/")
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{
					Options: pathpicker.Options{
						Mode:         pathpicker.ModeDirectory,
						ConfirmLabel: prop.Str("Choose"),
					},
				})
			}, 820, 620)

			st.OpenDialog()
			tt.Frame()

			if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
				Path:    "/work",
				Status:  pathpicker.LoadReady,
				Entries: []pathpicker.Entry{{Name: "sub", IsDir: true}},
			}) {
				t.Fatal("same-directory LoadReady rejected")
			}
			tt.Frame()

			if tc.confirmSub {
				p := centerOf(t, tt, ui.RoleListItem, "sub")
				browserPress(tt, p, 1)
				if err := tt.Click("Choose"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := tt.Click("Cancel"); err != nil {
					t.Fatal(err)
				}
			}
			tt.Frame()
			tt.Frame()

			if tc.confirmSub {
				if value.Peek() != "/work/sub" {
					t.Fatalf("value = %q, want /work/sub", value.Peek())
				}
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyDown)
			} else {
				focusOmnibar(t, tt)
			}
			tt.Frame()

			if ed, ok := tt.AccessByRole(ui.RoleComboBox, ""); !ok || ed.Invalid {
				t.Fatalf("parent combobox remained invalid after same-directory Ready: %+v", ed)
			}
			if _, ok := tt.AccessByRole(ui.RoleListItem, "sub"); !ok {
				t.Fatalf("parent PathInput did not receive same-directory Ready snapshot: texts=%v", tt.Texts())
			}
		})
	}
}

func TestDelayedChildCreateReplyPreservesNewOmnibarQuery(t *testing.T) {
	for _, surface := range []string{"browser", "attached_dialog"} {
		t.Run(surface, func(t *testing.T) {
			st := loadedWork(t,
				pathpicker.Entry{Name: "alpha", IsDir: true},
				pathpicker.Entry{Name: "beta", IsDir: true},
			)
			var req pathpicker.CreateRequest
			var confirms []pathpicker.ConfirmEvent
			value := ui.NewSignal("/work/")
			tt := newEnTester(t, func() {
				opts := pathpicker.Options{
					CreatePolicy:      pathpicker.CreateExplicit,
					OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
					OnConfirm:         func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
				}
				if surface == "browser" {
					pathpicker.Browser(st, opts)
					return
				}
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: opts})
			}, 820, 620)

			if surface == "attached_dialog" {
				st.OpenDialog()
				tt.Frame()
			}
			if err := tt.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Type("docs")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if req.RequestID == 0 || req.FullPath != "/work/docs" {
				t.Fatalf("unexpected create request: %+v", req)
			}

			// While creation is pending, user focuses omnibar and filters for another sibling.
			focusOmnibar(t, tt)
			tt.Key(0, ui.KeyEnd)
			tt.Type("beta")
			tt.Frame()

			if !st.ApplyCreateResult(pathpicker.CreateResult{
				RequestID:   req.RequestID,
				ParentPath:  "/work",
				CreatedPath: "/work/docs",
			}) {
				t.Fatal("delayed child create result rejected")
			}
			tt.Frame()

			ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
			if !ok || ed.Value != "/work/beta" {
				t.Fatalf("delayed child create overwrote omnibar query: editor=%q, want /work/beta", ed.Value)
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if len(confirms) != 1 || confirms[0].Path != "/work/beta" {
				t.Fatalf("Enter confirmed %+v, want /work/beta", confirms)
			}
		})
	}
}

func TestRowActivationAfterRightClickAndCancel(t *testing.T) {
	t.Run("completion row activates after right click and canceled press", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		value := ui.NewSignal("/work/")
		var confirmed []pathpicker.ConfirmEvent
		tt := newEnTester(t, func() {
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Options: pathpicker.Options{
					OnConfirm: func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
				},
			})
		}, 820, 600)

		focusOmnibar(t, tt)
		tt.Frame()
		p := centerOf(t, tt, ui.RoleListItem, "alpha")

		tt.RightClickAt(p)
		tt.Frame()
		if len(confirmed) != 0 || value.Peek() != "/work/" {
			t.Fatalf("right click activated completion: confirms=%v value=%q", confirmed, value.Peek())
		}

		tt.PressButton(p, 0, 1)
		tt.CancelPress()
		tt.Frame()
		if len(confirmed) != 0 || value.Peek() != "/work/" {
			t.Fatalf("canceled press activated completion: confirms=%v value=%q", confirmed, value.Peek())
		}

		tt.ClickAt(p)
		tt.Frame()
		if len(confirmed) != 1 || confirmed[0].Path != "/work/alpha" || value.Peek() != "/work/alpha" {
			t.Fatalf("subsequent click failed after right click and cancel: confirms=%v value=%q", confirmed, value.Peek())
		}
	})

	t.Run("browser row activates after right click and canceled press", func(t *testing.T) {
		st := loadedWork(t,
			pathpicker.Entry{Name: "alpha", IsDir: true},
			pathpicker.Entry{Name: "beta", IsDir: true},
		)
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{})
		}, 780, 540)

		p := centerOf(t, tt, ui.RoleListItem, "beta")
		tt.RightClickAt(p)
		tt.Frame()
		if st.SelectedPath() == "/work/beta" {
			t.Fatalf("right click selected row: %q", st.SelectedPath())
		}

		tt.PressButton(p, 0, 1)
		tt.CancelPress()
		tt.Frame()
		if st.SelectedPath() == "/work/beta" {
			t.Fatalf("canceled press selected row: %q", st.SelectedPath())
		}

		tt.ClickAt(p)
		tt.Frame()
		if st.SelectedPath() != "/work/beta" {
			t.Fatalf("subsequent click did not select row: %q", st.SelectedPath())
		}
	})
}

func TestCreateResultRefreshReentryPreservesCloseAndSetPath(t *testing.T) {
	t.Run("close during restarted refresh", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var req pathpicker.CreateRequest
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				CreatePolicy:      pathpicker.CreateExplicit,
				OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
			})
		}, 780, 540)

		if err := tt.Click("New Folder"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type("docs")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if req.RequestID == 0 || req.FullPath != "/work/docs" {
			t.Fatalf("unexpected create request: %+v", req)
		}

		refreshCalls := 0
		st.Refresh(func(pathpicker.LoadRequest) {
			refreshCalls++
			if refreshCalls == 2 {
				st.Close()
			}
		})
		if refreshCalls != 1 {
			t.Fatalf("expected 1 initial refresh call, got %d", refreshCalls)
		}

		if !st.ApplyCreateResult(pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  "/work",
			CreatedPath: "/work/docs",
		}) {
			t.Fatal("create result rejected during retained refresh")
		}
		if refreshCalls != 2 {
			t.Fatalf("expected restarted refresh callback, got %d calls", refreshCalls)
		}
		if st.SelectedPath() != st.CurrentPath() {
			t.Fatalf("closed state retained stale child selection: SelectedPath=%q CurrentPath=%q", st.SelectedPath(), st.CurrentPath())
		}
		tt.Frame()
		if st.SelectedPath() != st.CurrentPath() {
			t.Fatalf("closed state after frame retained stale child selection: SelectedPath=%q CurrentPath=%q", st.SelectedPath(), st.CurrentPath())
		}
	})

	t.Run("set path during restarted refresh", func(t *testing.T) {
		st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
		var req pathpicker.CreateRequest
		tt := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				CreatePolicy:      pathpicker.CreateExplicit,
				OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
			})
		}, 780, 540)

		if err := tt.Click("New Folder"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type("docs")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if req.RequestID == 0 || req.FullPath != "/work/docs" {
			t.Fatalf("unexpected create request: %+v", req)
		}

		refreshCalls := 0
		st.Refresh(func(pathpicker.LoadRequest) {
			refreshCalls++
			if refreshCalls == 2 {
				st.SetPath("/other")
			}
		})
		if refreshCalls != 1 {
			t.Fatalf("expected 1 initial refresh call, got %d", refreshCalls)
		}

		if !st.ApplyCreateResult(pathpicker.CreateResult{
			RequestID:   req.RequestID,
			ParentPath:  "/work",
			CreatedPath: "/work/docs",
		}) {
			t.Fatal("create result rejected during retained refresh")
		}
		if refreshCalls != 2 {
			t.Fatalf("expected restarted refresh callback, got %d calls", refreshCalls)
		}
		if st.CurrentPath() != "/other" || st.SelectedPath() != "/other" {
			t.Fatalf("after SetPath reentry: CurrentPath=%q SelectedPath=%q, want both /other", st.CurrentPath(), st.SelectedPath())
		}
		tt.Frame()
		if st.CurrentPath() != "/other" || st.SelectedPath() != "/other" {
			t.Fatalf("after frame: CurrentPath=%q SelectedPath=%q, want both /other", st.CurrentPath(), st.SelectedPath())
		}
	})
}
