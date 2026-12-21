package pathpicker_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func centerOf(t *testing.T, h *ui.Tester, role ui.AccessRole, name string) ui.Point {
	t.Helper()
	node, ok := h.AccessByRole(role, name)
	if !ok || node.Bounds.W == 0 || node.Bounds.H == 0 {
		t.Fatalf("missing visible %q in %v", name, h.Texts())
	}
	r := node.Bounds
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestRowClickCount(t *testing.T) {
	for _, file := range []bool{false, true} {
		t.Run(fmt.Sprint(file), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			var confirms []string
			name := "mila-ui"
			if file {
				name = "README.md"
			}
			h := newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{Mode: pathpicker.ModeFile, OnLoadDirectory: newFakeFS().load(st), OnConfirm: func(e pathpicker.ConfirmEvent) { confirms = append(confirms, e.Path) }})
			}, 800, 600)
			for clicks := 1; clicks <= 2; clicks++ {
				p := centerOf(t, h, ui.RoleListItem, name)
				h.PressButton(p, 0, clicks)
				h.ReleaseButton(p, 0)
				if clicks == 1 && (st.SelectedPath() != "~/workspaces/"+name || st.CurrentPath() != "~/workspaces" || len(confirms) != 0) {
					t.Fatal("first click must only select")
				}
			}
			if file {
				if len(confirms) != 1 || confirms[0] != "~/workspaces/"+name {
					t.Fatalf("file confirmations %v", confirms)
				}
			} else if st.CurrentPath() != "~/workspaces/"+name || len(confirms) != 0 {
				t.Fatalf("double click left directory at %q", st.CurrentPath())
			}
		})
	}
}

// The external button is a native control. This checks release ownership.
// TestRowPressVisualAfterSecondaryCapture checks the picker's own feedback.
func TestPrimaryCapture(t *testing.T) {
	for _, button := range []int{1, 2} {
		for _, target := range []string{"row", "new", "confirm", "browse"} {
			t.Run(fmt.Sprintf("%s/%d", target, button), func(t *testing.T) {
				st := pathpicker.NewState("~/workspaces")
				defer st.Close()
				commits := 0
				h := newEnTester(t, func() {
					o := pathpicker.Options{ConfirmLabel: prop.Str("Choose"), OnCreateDirectory: func(pathpicker.CreateRequest) {}, OnLoadDirectory: newFakeFS().load(st), OnConfirm: func(pathpicker.ConfirmEvent) { commits++ }}
					ui.Column().Style(s.Size(s.Fill)).Children(func() {
						ui.Button("Other").OnClick(func() {})
						if target == "browse" {
							pathpicker.PathInput(ui.NewSignal("~/workspaces/"), st, pathpicker.InputOptions{Options: o})
						} else {
							pathpicker.Browser(st, o)
						}
					})
				}, 800, 600)
				a := centerOf(t, h, ui.RoleButton, "Other")
				role := ui.RoleButton
				if target == "row" {
					role = ui.RoleListItem
				}
				b := centerOf(t, h, role, map[string]string{"row": "mila-ui", "new": "New Folder", "confirm": "Choose", "browse": "Browse"}[target])
				h.PressButton(a, 0, 1)
				h.PressButton(b, button, 1)
				h.ReleaseButton(b, 0)
				h.ReleaseButton(b, button)
				if commits != 0 || st.SelectedPath() != "~/workspaces" || h.HasText("Create") || h.HasText("Select Directory") {
					t.Fatal("secondary capture activated sibling")
				}
				h.ClickAt(b)
				if commits == 0 && st.SelectedPath() == "~/workspaces" && !h.HasText("Create") && !h.HasText("Select Directory") {
					t.Fatal("next primary click lost")
				}
			})
		}
	}
}

func TestDisableBetweenPressAndRelease(t *testing.T) {
	for _, kind := range []string{"inline", "dialog", "popup", "create"} {
		t.Run(kind, func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			disabled := ui.NewSignal(false)
			open := ui.NewSignal(true)
			value := ui.NewSignal("~/workspaces/")
			actions := 0
			var outer ui.Element
			h := newEnTester(t, func() {
				o := pathpicker.Options{OnLoadDirectory: newFakeFS().load(st), ConfirmLabel: prop.Str("Choose"), OnConfirm: func(pathpicker.ConfirmEvent) { actions++ }, OnCreateDirectory: func(pathpicker.CreateRequest) { actions++ }}
				outer = ui.Column().Style(s.Size(s.Fill)).Disabled(disabled)
				outer.Children(func() {
					switch kind {
					case "popup":
						pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: o})
					case "dialog":
						pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: o})
					default:
						pathpicker.Browser(st, o)
					}
				})
			}, 800, 600)
			name, role := "Choose", ui.RoleButton
			if kind == "popup" {
				focusOmnibar(t, h)
				role = ui.RoleListItem
				name = "backend-api"
			}
			if kind == "create" {
				st.BeginCreateFolder("A")
				h.Frame()
				name = "Create"
			}
			p := centerOf(t, h, role, name)
			h.PressButton(p, 0, 1)
			outer.Disabled(true)
			h.ReleaseButton(p, 0)
			if actions != 0 || value.Peek() != "~/workspaces/" {
				t.Fatal("disabled release activated picker")
			}
		})
	}
}

func TestBrowserConfirmTracksTargetAcrossUpdates(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	fs := newFakeFS()
	var confirmed []string
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			OnLoadDirectory: fs.load(st), ConfirmLabel: prop.Str("Choose"),
			OnConfirm: func(e pathpicker.ConfirmEvent) { confirmed = append(confirmed, e.Path) },
		})
	}, 800, 600)
	button := func() ui.Point { return centerOf(t, h, ui.RoleButton, "Choose") }
	p := button()
	h.PressButton(p, 0, 1)
	st.SetPath("~/workspaces/mila-ui")
	h.Frame()
	h.ReleaseButton(p, 0)
	if len(confirmed) != 0 || st.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("button followed the new target: confirmations=%v dir=%q", confirmed, st.CurrentPath())
	}
	p = button()
	h.PressButton(p, 0, 1)
	fs.dirs["~/workspaces/mila-ui"] = []pathpicker.Entry{{Name: "fresh-entry", Path: "~/workspaces/mila-ui/fresh-entry", IsDir: true}}
	st.Refresh(fs.load(st))
	h.Frame()
	h.ReleaseButton(p, 0)
	if !h.HasText("fresh-entry") || len(confirmed) != 1 || confirmed[0] != "~/workspaces/mila-ui" {
		t.Fatalf("listing changed but target did not: %v", confirmed)
	}
}

func TestSourceSwitchDuringInput(t *testing.T) {
	a, b := pathpicker.NewState("/first"), pathpicker.NewState("/second")
	defer a.Close()
	defer b.Close()
	first, second := ui.NewSignal("/first/"), ui.NewSignal("/second/")
	active := ui.NewSignal(0)
	events := 0
	swap := false
	h := newEnTester(t, func() {
		ui.DynamicOn(active.Get, func(which int) {
			var el ui.Element
			switch which {
			case 0:
				el = pathpicker.PathInput(first, a, pathpicker.InputOptions{Options: pathpicker.Options{OnConfirm: func(pathpicker.ConfirmEvent) { events++ }}, OnChange: func(string) { events++ }})
			case 1:
				el = pathpicker.PathInput(second, b, pathpicker.InputOptions{Options: pathpicker.Options{OnConfirm: func(pathpicker.ConfirmEvent) { events++ }}, OnChange: func(string) { events++ }})
			case 2:
				el = pathpicker.PathInput(first, nil, pathpicker.InputOptions{})
			case 3:
				el = pathpicker.PathInput(nil, a, pathpicker.InputOptions{})
			}
			if el.Valid() {
				el.ObserveInput(func(e ui.InputEvent) {
					if swap && e.Kind == ui.InputText {
						active.Set(1)
					}
				})
			}
		})
	}, 800, 600)
	focusOmnibar(t, h)
	h.Key(ui.Cmd, ui.KeyA)
	swap = true
	h.Type("discard")
	swap = false
	h.Frame()
	if events != 0 || first.Peek() != "/first/" || second.Peek() != "/second/" || b.CurrentPath() != "/second" {
		t.Fatal("stale input reached replacement")
	}
	focusOmnibar(t, h)
	h.Key(0, ui.KeyEnd)
	h.Type("ok")
	if second.Peek() != "/second/ok" {
		t.Fatalf("new editor value %q", second.Peek())
	}
	active.Set(2)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleComboBox, ""); ok {
		t.Fatal("nil state rendered a combobox")
	}
	active.Set(3)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleComboBox, ""); ok {
		t.Fatal("nil value rendered a combobox")
	}
}

func TestSignalFirstReadAndCancellation(t *testing.T) {
	st := new(pathpicker.State)
	if st.SelectedPath() != "" || st.CurrentPath() != "" || st.ShowHidden() {
		t.Fatal("zero state")
	}
	st = new(pathpicker.State) // First read inside a reactive computation.
	var snapshot string
	shown := ui.NewSignal(false)
	var req pathpicker.LoadRequest
	h := newEnTester(t, func() {
		ui.Watch(func() string { return fmt.Sprint(st.CurrentPath(), st.SelectedPath(), st.ShowHidden()) }, func(v, _ string) { snapshot = v })
		ui.Show(shown, func() {
			pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) { req = r }})
		})
	}, 800, 600)
	st.SetPath("/x")
	st.SetShowHidden(true)
	h.Frame()
	if snapshot != "/x/xtrue" {
		t.Fatalf("stale read %q", snapshot)
	}
	shown.Set(true)
	h.Frame()
	for _, retire := range []func(){func() { st.SetPath("/y") }, func() { shown.Set(false) }, st.Close} {
		old := req
		if old.Done == nil {
			t.Fatal("missing cancellation channel")
		}
		retire()
		h.Frame()
		select {
		case <-old.Done:
		default:
			t.Fatal("read still pending")
		}
		if st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: old.RequestID}) {
			t.Fatal("retired receipt accepted")
		}
		shown.Set(true)
		h.Frame()
	}
}

func TestPickerMotionAndThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			st := pathpicker.NewState("~/workspaces")
			defer st.Close()
			reduced := ui.NewSignal(false)
			var req pathpicker.LoadRequest
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) { req = r }})
				})
			}, testkit.WithSize(800, 600), testkit.WithMode(mode), testkit.WithHighContrast(mode == theme.AppearanceDark))
			h.SettleFrames(4)
			h.AssertBudget("loading", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() { h.Frame() })
			reduced.Set(true)
			h.Frame()
			if h.Timers() != 0 {
				t.Fatalf("reduced loading timers %d", h.Timers())
			}
			h.Advance(time.Second)
			if h.Timers() != 0 {
				t.Fatal("reduced loading renewed timer")
			}
			newFakeFS().deliver(st, req)
			h.SettleFrames(4)
			frames := h.Stats().Frames
			h.Advance(time.Second)
			if h.Stats().Frames != frames || h.Timers() != 0 {
				t.Fatal("idle picker requested work")
			}
		})
	}
}

func TestScopedThemeAndDirection(t *testing.T) {
	st := pathpicker.NewState("~/workspaces")
	defer st.Close()
	native := ui.NewSignal(theme.Theme(false))
	h := newEnTester(t, func() {
		ui.Themed(native).Style(s.Size(s.Fill)).Children(func() {
			pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str("~"), OnLoadDirectory: newFakeFS().load(st)})
		})
	}, 800, 600)
	// Sample inside the directory pane, away from text and window chrome.
	light := h.Image().RGBAAt(450, 300)
	native.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	if dark := h.Image().RGBAAt(450, 300); dark.R >= light.R || dark.G >= light.G || dark.B >= light.B {
		t.Fatal("native theme unchanged")
	}
	h.SetDirection(ui.RightToLeft)
	h.Frame()
	up := centerOf(t, h, ui.RoleButton, "Up to parent directory")
	edit := centerOf(t, h, ui.RoleComboBox, "")
	if up.X < edit.X {
		t.Fatal("navigation did not mirror")
	}
	focusOmnibar(t, h)
	h.Compose("e", 1)
	for _, key := range []ui.Key{ui.KeyTab, ui.KeyEnter, ui.KeyEscape, ui.KeyDown} {
		h.KeyPress(0, key)
		h.KeyRelease(0, key)
	}
	if st.SelectedPath() != "~/workspaces" {
		t.Fatal("preedit changed selection")
	}
}

func TestValueReplacementKeepsNewRequest(t *testing.T) {
	st := pathpicker.NewState("/a")
	defer st.Close()
	value := ui.NewSignal(ui.NewSignal("/a/"))
	var reqs []pathpicker.LoadRequest
	h := newEnTester(t, func() {
		ui.DynamicOn(value.Get, func(cur *ui.Signal[string]) {
			pathpicker.PathInput(cur, st, pathpicker.InputOptions{
				Options: pathpicker.Options{OnLoadDirectory: func(r pathpicker.LoadRequest) { reqs = append(reqs, r) }},
			})
		})
	}, 800, 600)
	focusOmnibar(t, h)
	h.Key(ui.Cmd, ui.KeyA)
	value.Set(ui.NewSignal("/b/"))
	h.Frame()
	if len(reqs) != 2 || reqs[1].Path != "/b" {
		t.Fatalf("requests %v", reqs)
	}
	select {
	case <-reqs[0].Done:
	default:
		t.Fatal("old request still pending")
	}
	select {
	case <-reqs[1].Done:
		t.Fatal("replacement was cancelled")
	default:
	}
	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: reqs[1].RequestID, Status: pathpicker.LoadReady}) {
		t.Fatal("new receipt lost")
	}
}

func TestLoadingStopsImmediately(t *testing.T) {
	for _, cause := range []string{"inactive", "hidden", "disabled", "ancestor", "offscreen", "unmount", "close"} {
		t.Run(cause, func(t *testing.T) {
			st := pathpicker.NewState("/loading")
			defer st.Close()
			stop := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Show(func() bool { return cause != "unmount" || !stop.Get() }, func() {
					parent := ui.Column().Style(s.Size(s.Fill)).Disabled(func() bool { return cause == "ancestor" && stop.Get() })
					parent.Children(func() {
						root := pathpicker.Browser(st, pathpicker.Options{
							OnLoadDirectory: func(pathpicker.LoadRequest) {},
						})
						root.Disabled(func() bool { return cause == "disabled" && stop.Get() })
						root.Style(s.When(func() bool { return cause == "offscreen" && stop.Get() }, s.Translate(0, 700)))
					})
				})
			}, testkit.WithSize(800, 600))
			h.SettleFrames(4)
			if h.Timers() == 0 {
				t.Fatal("loading clock did not start")
			}
			h.AssertBudget("loading tick", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() { h.Advance(100 * time.Millisecond) })
			switch cause {
			case "inactive":
				h.SetWindowActive(false)
			case "hidden":
				h.SetWindowHidden(true)
			case "close":
				st.Close()
			default:
				stop.Set(true)
			}
			h.Frame()
			if h.Timers() != 0 {
				t.Fatalf("pending timers %d", h.Timers())
			}
			h.Advance(time.Second)
			if h.Timers() != 0 {
				t.Fatal("clock renewed")
			}
		})
	}
}

func TestOuterDisableSurvivesOptionChanges(t *testing.T) {
	st := pathpicker.NewState("/root")
	defer st.Close()
	label := ui.NewSignal("Choose")
	calls := 0
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{OnConfirm: func(pathpicker.ConfirmEvent) { calls++ }, ConfirmLabel: label.Get}).Disabled(true)
	}, 800, 600)
	label.Set("Apply")
	h.Frame()
	h.Frame()
	h.ClickAt(centerOf(t, h, ui.RoleButton, "Apply"))
	if calls != 0 {
		t.Fatal("internal option change re-enabled the caller's root")
	}
}

func TestDeepPathBreadcrumbs(t *testing.T) {
	path := strings.Repeat("/work", 2048) + "/one/two/three"
	st := pathpicker.NewState(path)
	defer st.Close()
	h := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{}) }, 800, 600)
	if !h.HasText("three") {
		t.Fatal("lost the last visible directory")
	}
	if err := h.Click("…"); err != nil {
		t.Fatal(err)
	}
	if st.CurrentPath() != strings.TrimSuffix(path, "/one/two/three") {
		t.Fatal("folded breadcrumb points to wrong parent")
	}
}
