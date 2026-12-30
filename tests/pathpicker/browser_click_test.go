package pathpicker_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func browserPress(t *ui.Tester, p ui.Point, count int) {
	t.PressButton(p, 0, count)
	t.Advance(25 * time.Millisecond)
	t.Frame()
	t.ReleaseButton(p, 0)
	t.Advance(45 * time.Millisecond)
}

func TestBrowserDoubleClickKeepsRowAndEditor(t *testing.T) {
	for _, dialog := range []bool{false, true} {
		t.Run(fmt.Sprintf("dialog=%t", dialog), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			fs := newFakeFS()
			open := ui.NewSignal(true)
			var confirms, favorites int
			h := newEnTester(t, func() {
				o := pathpicker.Options{
					OnLoadDirectory:  fs.load(st),
					OnConfirm:        func(pathpicker.ConfirmEvent) { confirms++ },
					OnToggleFavorite: func(string, bool) { favorites++ },
				}
				if dialog {
					pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: o})
				} else {
					pathpicker.Browser(st, o)
				}
			}, 800, 600)
			row, ok := h.AccessByRole(ui.RoleListItem, "backend-api")
			if !ok {
				t.Fatal("missing directory")
			}
			// The action strip must not take over the trailing edge of the
			// hit target when hover or selection reveals its controls.
			p := ui.Point{X: row.Bounds.X + row.Bounds.W - 5, Y: row.Bounds.Y + row.Bounds.H/2}
			h.MoveTo(p)
			browserPress(h, p, 1)
			selected, ok := h.AccessByRole(ui.RoleListItem, "backend-api")
			if !ok || !selected.Selected || selected.Bounds != row.Bounds || len(fs.reqs) != 1 || favorites != 0 || confirms != 0 {
				t.Fatalf("first click moved or activated the target: before=%+v after=%+v requests=%v favorites=%d confirms=%d", row, selected, fs.reqs, favorites, confirms)
			}
			fs.deferL = true
			h.PressButton(p, 0, 2)
			h.Advance(25 * time.Millisecond)
			h.Frame()
			if len(fs.reqs) != 1 {
				t.Fatal("drilled before release")
			}
			h.ReleaseButton(p, 0)
			if len(fs.reqs) != 2 || fs.reqs[1].Path != "~/workspaces/backend-api" || favorites != 0 || confirms != 0 || !open.Peek() {
				t.Fatalf("double click: requests=%v favorites=%d confirms=%d open=%t", fs.reqs, favorites, confirms, open.Peek())
			}
			if ed, ok := h.AccessByRole(ui.RoleComboBox, ""); !ok || !ed.Focused {
				t.Fatal("editor lost focus during load")
			}
			h.Key(0, ui.KeyBackspace)
			if len(fs.reqs) != 3 || fs.reqs[2].Path != "~/workspaces" || fs.deliver(st, fs.reqs[1]) || !fs.deliver(st, fs.reqs[2]) {
				t.Fatalf("parent load did not supersede child: %v", fs.reqs)
			}
			h.Frame()
			if st.SelectedPath() != "~/workspaces/backend-api" {
				t.Fatalf("parent restored %q", st.SelectedPath())
			}
			h.Key(0, ui.KeyUp)
			h.Key(0, ui.KeyTab)
			if st.CurrentPath() != "~/workspaces/mila-ui" || len(fs.reqs) != 4 || !fs.deliver(st, fs.reqs[3]) {
				t.Fatalf("keyboard drill after pointer navigation: %v", fs.reqs)
			}
			h.Frame()
			if ed, ok := h.AccessByRole(ui.RoleComboBox, ""); !ok || !ed.Focused || !h.HasText("docs") || confirms != 0 || !open.Peek() {
				t.Fatal("lost keyboard focus, listing or open state")
			}
		})
	}
}

func TestBrowserDoubleClickFileAndContext(t *testing.T) {
	for _, mode := range []pathpicker.Mode{pathpicker.ModeDirectory, pathpicker.ModeFile} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			fs := newFakeFS()
			open := ui.NewSignal(true)
			var got []pathpicker.ConfirmEvent
			h := newEnTester(t, func() {
				pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: pathpicker.Options{
					Mode: mode, ShowFilesInDirectoryMode: true, OnLoadDirectory: fs.load(st),
					OnConfirm: func(ev pathpicker.ConfirmEvent) { got = append(got, ev) },
				}})
			}, 800, 600)
			p := centerOf(t, h, ui.RoleListItem, "README.md")
			browserPress(h, p, 1)
			h.PressButton(p, 0, 2)
			h.Advance(25 * time.Millisecond)
			h.CancelPress()
			if !open.Peek() || len(got) != 0 {
				t.Fatal("canceled click confirmed a file")
			}
			browserPress(h, p, 1)
			if !open.Peek() || len(got) != 0 {
				t.Fatal("single click confirmed a file")
			}
			browserPress(h, p, 2)
			if mode == pathpicker.ModeFile {
				if open.Peek() || len(got) != 1 || got[0].Path != "~/workspaces/README.md" || got[0].IsDir {
					t.Fatalf("file confirmation %v, open=%t", got, open.Peek())
				}
			} else if !open.Peek() || len(got) != 0 || st.SelectedPath() != "~/workspaces" {
				t.Fatal("context file activated")
			}
			if len(fs.reqs) != 1 {
				t.Fatal("file requested a directory")
			}
		})
	}
}

func TestBrowserDoubleClickDuringCreation(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	fs := newFakeFS()
	var req pathpicker.CreateRequest
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st), OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r }})
	}, 800, 600)
	st.BeginCreateFolder("fresh")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if req.RequestID == 0 {
		t.Fatal("missing create request")
	}
	p := centerOf(t, h, ui.RoleListItem, "mila-ui")
	browserPress(h, p, 1)
	browserPress(h, p, 2)
	if len(fs.reqs) != 1 || st.SelectedPath() != "~/workspaces" || !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, CreatedPath: req.FullPath}) {
		t.Fatal("directory click interrupted creation")
	}
	h.Frame()
	if st.SelectedPath() != req.FullPath {
		t.Fatal("created folder not selected")
	}
}

func TestBrowserDoubleClickRequiresTwoReleases(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	fs := newFakeFS()
	h := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)}) }, 800, 600)
	p := centerOf(t, h, ui.RoleListItem, "mila-ui")
	browserPress(h, p, 1)
	h.PressButton(p, 0, 1)
	h.CancelPress()
	browserPress(h, p, 2)
	if len(fs.reqs) != 1 || st.SelectedPath() != "~/workspaces/mila-ui" {
		t.Fatal("a canceled first press counted toward a double click")
	}
}

func TestBrowserSecondReleaseRevalidatesListing(t *testing.T) {
	for _, change := range []string{"listing", "unmount", "disable"} {
		t.Run(change, func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			fs := newFakeFS()
			mounted := ui.NewSignal(true)
			var interrupt bool
			h := newEnTester(t, func() {
				ui.Show(mounted, func() {
					root := pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)})
					root.ObserveInput(func(e ui.InputEvent) {
						if !interrupt || e.Kind != ui.InputPointerUp {
							return
						}
						interrupt = false
						switch change {
						case "listing":
							if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{
								Path:    "~/workspaces",
								Status:  pathpicker.LoadReady,
								Entries: []pathpicker.Entry{{Name: "replacement", IsDir: true}},
							}) {
								t.Fatal("replacement listing was rejected")
							}
						case "unmount":
							mounted.Set(false)
						case "disable":
							root.Disabled(true)
						}
					})
				})
			}, 800, 600)
			p := centerOf(t, h, ui.RoleListItem, "mila-ui")
			browserPress(h, p, 1)
			if got := st.SelectedPath(); got != "~/workspaces/mila-ui" {
				t.Fatalf("first click selected %q", got)
			}
			interrupt = true
			browserPress(h, p, 2)
			if interrupt || len(fs.reqs) != 1 || st.CurrentPath() != "~/workspaces" {
				t.Fatalf("release used an obsolete directory row: %v", fs.reqs)
			}
			if change == "listing" && st.SelectedPath() != "~/workspaces" {
				t.Fatalf("release left a removed row selected: %q", st.SelectedPath())
			}
		})
	}
}

func TestBrowserDoubleClickRejectsStolenCapture(t *testing.T) {
	for _, button := range []int{1, 2} {
		t.Run(fmt.Sprint(button), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			fs := newFakeFS()
			h := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)}) }, 800, 600)
			a := centerOf(t, h, ui.RoleListItem, "mila-ui")
			b := centerOf(t, h, ui.RoleListItem, "backend-api")
			browserPress(h, a, 1)
			h.PressButton(a, 0, 2)
			h.PressButton(b, button, 1)
			h.ReleaseButton(b, 0)
			h.ReleaseButton(b, button)
			if len(fs.reqs) != 1 || st.SelectedPath() != "~/workspaces/mila-ui" {
				t.Fatal("capture transfer activated a row")
			}
			browserPress(h, a, 1)
			browserPress(h, a, 2)
			if len(fs.reqs) != 2 || st.CurrentPath() != "~/workspaces/mila-ui" {
				t.Fatal("fresh pair did not enter folder")
			}
		})
	}
}

func TestBrowserDisabledReenabledReleaseDoesNotSelectOrConfirm(t *testing.T) {
	t.Run("ancestor-disable-unselected-row", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces")
		defer st.Close()
		fs := newFakeFS()
		ancDis := ui.NewSignal(false)
		h := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(ancDis).Children(func() {
				pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)})
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleListItem, "backend-api")
		h.PressButton(p, 0, 1)
		ancDis.Set(true)
		h.Frame()
		ancDis.Set(false)
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.SelectedPath(); got != "~/workspaces" {
			t.Fatalf("stale release selected row: %q", got)
		}

		browserPress(h, p, 1)
		h.Frame()
		if got := st.SelectedPath(); got != "~/workspaces/backend-api" {
			t.Fatalf("fresh click selected %q, want ~/workspaces/backend-api", got)
		}
	})

	t.Run("ancestor-disable-second-press-file-confirm", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces")
		defer st.Close()
		fs := newFakeFS()
		ancDis := ui.NewSignal(false)
		var confirms []pathpicker.ConfirmEvent
		h := newEnTester(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(ancDis).Children(func() {
				pathpicker.Browser(st, pathpicker.Options{
					Mode:            pathpicker.ModeFile,
					OnLoadDirectory: fs.load(st),
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
				})
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleListItem, "README.md")
		browserPress(h, p, 1)
		if got := st.SelectedPath(); got != "~/workspaces/README.md" {
			t.Fatalf("first click selected %q", got)
		}
		h.PressButton(p, 0, 2)
		ancDis.Set(true)
		h.Frame()
		ancDis.Set(false)
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if len(confirms) != 0 {
			t.Fatalf("stale release confirmed file: %+v", confirms)
		}

		browserPress(h, p, 1)
		browserPress(h, p, 2)
		h.Frame()
		if len(confirms) != 1 || confirms[0].Path != "~/workspaces/README.md" {
			t.Fatalf("fresh double-click confirms = %+v, want ~/workspaces/README.md", confirms)
		}
	})

	t.Run("row-level-disable-during-create-pending", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces")
		defer st.Close()
		fs := newFakeFS()
		var req pathpicker.CreateRequest
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				OnLoadDirectory:   fs.load(st),
				OnCreateDirectory: func(r pathpicker.CreateRequest) { req = r },
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleListItem, "backend-api")
		h.PressButton(p, 0, 1)
		st.BeginCreateFolder("fresh")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		if req.RequestID == 0 {
			t.Fatal("missing create request")
		}
		h.Frame()
		if !st.ApplyCreateResult(pathpicker.CreateResult{RequestID: req.RequestID, ErrorMessage: "denied"}) {
			t.Fatal("failed to settle create request")
		}
		st.CancelCreateFolder()
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.SelectedPath(); got != "~/workspaces" {
			t.Fatalf("stale release after row-level disable selected %q", got)
		}

		browserPress(h, centerOf(t, h, ui.RoleListItem, "backend-api"), 1)
		h.Frame()
		if got := st.SelectedPath(); got != "~/workspaces/backend-api" {
			t.Fatalf("fresh click selected %q, want ~/workspaces/backend-api", got)
		}
	})
}

func TestNavigationButtonsRejectStaleReleaseAndAllowLocaleOrThemeSwitch(t *testing.T) {
	t.Run("up-rejects-directory-change", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces/mila-ui/ui")
		defer st.Close()
		fs := newFakeFS()
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(st),
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleButton, "Up to parent directory")
		h.PressButton(p, 0, 1)
		h.Frame()
		st.Navigate("~/workspaces", fs.load(st))
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.CurrentPath(); got != "~/workspaces" {
			t.Fatalf("stale Up release navigated to %q, want ~/workspaces", got)
		}
	})

	t.Run("home-rejects-home-path-change", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces/mila-ui")
		defer st.Close()
		fs := newFakeFS()
		home := ui.NewSignal("~")
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:        home.Get,
				OnLoadDirectory: fs.load(st),
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleButton, "Go to home directory")
		h.PressButton(p, 0, 1)
		h.Frame()
		home.Set("~/workspaces")
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.CurrentPath(); got != "~/workspaces/mila-ui" {
			t.Fatalf("stale Home release navigated to %q, want ~/workspaces/mila-ui", got)
		}
	})

	t.Run("refresh-rejects-directory-change", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces/mila-ui")
		defer st.Close()
		fs := newFakeFS()
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(st),
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleButton, "Refresh directory")
		h.PressButton(p, 0, 1)
		h.Frame()
		st.Navigate("~/workspaces", fs.load(st))
		h.Frame()
		reqsBefore := len(fs.reqs)
		h.ReleaseButton(p, 0)
		h.Frame()
		if len(fs.reqs) != reqsBefore {
			t.Fatalf("stale Refresh release triggered extra load: %d -> %d (%+v)", reqsBefore, len(fs.reqs), fs.reqs[reqsBefore:])
		}
	})

	t.Run("new-folder-rejects-begin-create-folder", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces")
		defer st.Close()
		fs := newFakeFS()
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:          prop.Str("~"),
				OnLoadDirectory:   fs.load(st),
				OnCreateDirectory: func(pathpicker.CreateRequest) {},
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleButton, "New Folder")
		h.PressButton(p, 0, 1)
		h.Frame()
		st.BeginCreateFolder("preserve")
		h.Frame()
		if ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || ed.Value != "preserve" {
			t.Fatalf("BeginCreateFolder did not mount draft: ok=%t val=%q", ok, ed.Value)
		}
		h.ReleaseButton(p, 0)
		h.Frame()
		if ed, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); !ok || ed.Value != "preserve" {
			t.Fatalf("stale New Folder release cancelled draft: ok=%t val=%q", ok, ed.Value)
		}
	})

	t.Run("new-folder-rejects-directory-change", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces")
		defer st.Close()
		fs := newFakeFS()
		h := newEnTester(t, func() {
			pathpicker.Browser(st, pathpicker.Options{
				HomePath:          prop.Str("~"),
				OnLoadDirectory:   fs.load(st),
				OnCreateDirectory: func(pathpicker.CreateRequest) {},
			})
		}, 800, 600)

		p := centerOf(t, h, ui.RoleButton, "New Folder")
		h.PressButton(p, 0, 1)
		h.Frame()
		st.Navigate("~/workspaces/mila-ui", fs.load(st))
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTextField, "New Folder"); ok {
			t.Fatal("stale New Folder release opened create row in new directory")
		}
	})

	t.Run("locale-and-theme-switch-mid-press-still-activates", func(t *testing.T) {
		st := pathpicker.NewState("~/workspaces/mila-ui/ui")
		defer st.Close()
		fs := newFakeFS()
		activeTheme := ui.NewSignal(theme.Theme(true))
		h := newEnTester(t, func() {
			ui.Themed(activeTheme).Style(s.Size(s.Fill)).Children(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					pathpicker.Browser(st, pathpicker.Options{
						HomePath:          prop.Str("~"),
						Title:             prop.Str("Workspace"),
						OnLoadDirectory:   fs.load(st),
						OnCreateDirectory: func(pathpicker.CreateRequest) {},
					})
				})
			})
		}, 800, 600)

		// 1. Up completes after locale + theme switch mid-press.
		p := centerOf(t, h, ui.RoleButton, "Up to parent directory")
		h.PressButton(p, 0, 1)
		h.Frame()
		h.SetLocale("zh-Hans")
		activeTheme.Set(theme.Theme(false))
		h.Frame()
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.CurrentPath(); got != "~/workspaces/mila-ui" {
			t.Fatalf("Up after mid-press locale/theme switch = %q, want ~/workspaces/mila-ui", got)
		}

		// 2. Refresh completes after locale + theme switch mid-press.
		reqsBefore := len(fs.reqs)
		p = centerOf(t, h, ui.RoleButton, "刷新目录")
		h.PressButton(p, 0, 1)
		h.Frame()
		h.SetLocale("en")
		activeTheme.Set(theme.Theme(true))
		h.Frame()
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if len(fs.reqs) != reqsBefore+1 || !fs.reqs[reqsBefore].Refresh {
			t.Fatalf("Refresh after mid-press locale/theme switch: reqs=%+v", fs.reqs[reqsBefore:])
		}

		// 3. New Folder completes after locale + theme switch mid-press.
		btn, ok := h.AccessByRole(ui.RoleButton, "New Folder")
		if !ok {
			t.Fatal("missing New Folder button")
		}
		p = ui.Point{X: btn.Bounds.X + 12, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.PressButton(p, 0, 1)
		h.Frame()
		h.SetLocale("zh-Hans")
		activeTheme.Set(theme.Theme(false))
		h.Frame()
		h.Frame()
		// Re-locate after button width updated so release stays inside the same button.
		btnAfter, ok := h.AccessByRole(ui.RoleButton, "新建文件夹")
		if !ok {
			t.Fatal("missing localized New Folder button")
		}
		h.ReleaseButton(btnAfter.Bounds.Center(), 0)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTextField, "新建文件夹"); !ok {
			t.Fatal("New Folder did not open after mid-press locale/theme switch")
		}

		// 4. Home completes after locale + theme switch mid-press.
		p = centerOf(t, h, ui.RoleButton, "前往主目录")
		h.PressButton(p, 0, 1)
		h.Frame()
		h.SetLocale("en")
		activeTheme.Set(theme.Theme(true))
		h.Frame()
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if got := st.CurrentPath(); got != "~" {
			t.Fatalf("Home after mid-press locale/theme switch = %q, want ~", got)
		}
	})
}

func TestBrowserPressAcrossEntryKindChange(t *testing.T) {
	st := pathpicker.NewState("/work")
	defer st.Close()
	load := func(dir bool) {
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Status: pathpicker.LoadReady, Entries: []pathpicker.Entry{{Name: "item", IsDir: dir}}}) {
			t.Fatal("listing rejected")
		}
	}
	load(true)
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{Mode: pathpicker.ModeFile, OnConfirm: func(e pathpicker.ConfirmEvent) { t.Errorf("replacement confirmed %+v", e) }})
	}, 800, 600)
	row, ok := h.AccessByRole(ui.RoleListItem, "item")
	if !ok {
		t.Fatal("missing row")
	}
	p := row.Bounds.Center()
	h.PressButton(p, 0, 1)
	load(false)
	h.Frame()
	h.ReleaseButton(p, 0)
	if got := st.SelectedPath(); got != "/work" {
		t.Errorf("stale release selected %q", got)
	}
	browserPress(h, p, 2)
	if got := st.SelectedPath(); got != "/work/item" {
		t.Errorf("fresh click selected %q, want /work/item", got)
	}
}

func TestBrowserDrillClickSequence(t *testing.T) {
	st := pathpicker.NewState("~")
	defer st.Close()
	fs := newFakeFS()
	fs.dirs["~"] = fs.dirs["~"][:1]
	fs.dirs["~/workspaces"] = fs.dirs["~/workspaces"][:1]
	h := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)}) }, 800, 600)
	button, ok := h.AccessByRole(ui.RoleButton, "Open directory workspaces")
	if !ok {
		t.Fatal("missing drill button")
	}
	p := button.Bounds.Center()
	browserPress(h, p, 1)
	browserPress(h, p, 2)
	if st.CurrentPath() != "~/workspaces" {
		t.Fatalf("double click reached %q", st.CurrentPath())
	}
	h.Advance(time.Second)
	browserPress(h, p, 1)
	if st.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("fresh click reached %q", st.CurrentPath())
	}
}

func TestBrowserDrillSwipe(t *testing.T) {
	st := pathpicker.NewState("~")
	defer st.Close()
	fs := newFakeFS()
	fs.dirs["~"] = nil
	for i := range 50 {
		fs.dirs["~"] = append(fs.dirs["~"], pathpicker.Entry{Name: fmt.Sprintf("folder%02d", i), IsDir: true})
	}
	h := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: fs.load(st)}) }, 800, 600)
	button, ok := h.AccessByRole(ui.RoleButton, "Open directory folder04")
	if !ok {
		t.Fatal("missing drill button")
	}
	p := button.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	after, ok := h.AccessByRole(ui.RoleButton, "Open directory folder04")
	if len(fs.reqs) != 1 || !ok || after.Bounds.Y >= button.Bounds.Y-10 {
		t.Fatalf("swipe on drill button: loads=%d, before=%v after=%v", len(fs.reqs), button.Bounds, after.Bounds)
	}
}

func TestPathInputDrillClickSequence(t *testing.T) {
	st := pathpicker.NewState("~")
	defer st.Close()
	fs := newFakeFS()
	fs.dirs["~"] = fs.dirs["~"][:1]
	fs.dirs["~/workspaces"] = fs.dirs["~/workspaces"][:1]
	h := newEnTester(t, func() {
		pathpicker.PathInput(ui.NewSignal("~/"), st, pathpicker.InputOptions{Options: pathpicker.Options{OnLoadDirectory: fs.load(st)}})
	}, 780, 540)
	focusOmnibar(t, h)
	button, ok := h.AccessByRole(ui.RoleButton, "Open directory workspaces")
	if !ok {
		t.Fatal("missing drill button")
	}
	p := button.Bounds.Center()
	h.MoveTo(p)
	h.Frame()
	browserPress(h, p, 1)
	browserPress(h, p, 2)
	if st.CurrentPath() != "~/workspaces" {
		t.Fatalf("double click reached %q", st.CurrentPath())
	}
	h.Advance(time.Second)
	browserPress(h, p, 1)
	if st.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("fresh click reached %q", st.CurrentPath())
	}
}
