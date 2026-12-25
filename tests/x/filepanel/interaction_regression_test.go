package filepanel_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelCrossTabMiddleClickDoesNotCloseOtherTab(t *testing.T) {
	var state filepanel.State
	disabled := ui.NewSignal(false)
	var closed []string
	data := ui.NewSignal(&filepanel.Data{
		OpenFiles: []string{"a.go", "b.go", "c.go"},
		Document:  &filepanel.Document{Path: "a.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			filepanel.Panel(&state, data, filepanel.Options{
				Width: 720,
				Prefs: &filepanel.Prefs{TreeClosed: true},
				OnCloseFile: func(path string) {
					closed = append(closed, path)
				},
			})
		})
	}, 720, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	tabA, ok := tt.AccessByRole(ui.RoleTab, "a.go")
	if !ok {
		t.Fatal("missing tab a.go")
	}
	tabB, ok := tt.AccessByRole(ui.RoleTab, "b.go")
	if !ok {
		t.Fatal("missing tab b.go")
	}

	// Middle-press on B, move to A, middle-release on A must NOT close A or B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.MoveTo(tabA.Bounds.Center())
	tt.ReleaseButton(tabA.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("cross-tab middle release closed %v", closed)
	}

	// Middle-press on B, leave tab strip, re-enter B, release must NOT close B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.MoveTo(ui.Point{X: 300, Y: 300})
	tt.MoveTo(tabB.Bounds.Center())
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("leave-and-return middle release closed %v", closed)
	}

	// Middle-press on B, disable mid-press, re-enable, release must NOT close B.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("disabled-mid-press middle release closed %v", closed)
	}

	// Same-tab middle-press and release closes B cleanly.
	tt.PressButton(tabB.Bounds.Center(), 2, 1)
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "b.go" {
		t.Fatalf("same-tab middle click closed %v, want [b.go]", closed)
	}
}

func TestFilesPanelMiddleClickSameBatchAncestorDisableDoesNotCloseTab(t *testing.T) {
	var state filepanel.State
	disabled := ui.NewSignal(false)
	var closed []string
	var disableOnDown, disableOnUp bool
	var firedDown, firedUp bool

	data := ui.NewSignal(&filepanel.Data{
		OpenFiles: []string{"a.go", "b.go"},
		Document:  &filepanel.Document{Path: "a.go", Revision: "1", Content: "package a\n"},
	})
	tt := panelTester(t, func() {
		outer := ui.Column().Style(s.Size(s.Fill)).Disabled(disabled)
		outer.ObserveInput(func(ev ui.InputEvent) {
			if ev.Button != 2 {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if disableOnDown {
					disableOnDown = false
					firedDown = true
					disabled.Set(true)
				}
			case ui.InputPointerUp:
				if disableOnUp {
					disableOnUp = false
					firedUp = true
					disabled.Set(true)
				}
			}
		})
		outer.Children(func() {
			filepanel.Panel(&state, data, filepanel.Options{
				Width: 720,
				Prefs: &filepanel.Prefs{TreeClosed: true},
				OnCloseFile: func(path string) {
					closed = append(closed, path)
				},
			})
		})
	}, 720, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	closeB, ok := tt.AccessByRole(ui.RoleButton, "Close: b.go")
	if !ok {
		t.Fatal("missing Close: b.go button")
	}

	// 1. Middle-press on the close icon, then an outer ObserveInput disables the
	// ancestor during the same InputPointerUp dispatch: tab must NOT close.
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	disableOnUp = true
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if !firedUp || !disabled.Peek() {
		t.Fatalf("outer ObserveInput did not disable ancestor on PointerUp: fired=%v disabled=%v", firedUp, disabled.Peek())
	}
	if len(closed) != 0 {
		t.Fatalf("same-batch PointerUp ancestor disable leaked middle-click close: %v", closed)
	}

	// 2. Outer ObserveInput disables the ancestor during InputPointerDown, then
	// ancestor re-enables before release: press must NOT have armed middle-close.
	disabled.Set(false)
	tt.Frame()
	disableOnDown = true
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	if !firedDown || !disabled.Peek() {
		t.Fatalf("outer ObserveInput did not disable ancestor on PointerDown: fired=%v disabled=%v", firedDown, disabled.Peek())
	}
	disabled.Set(false)
	tt.Frame()
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("same-batch PointerDown ancestor disable armed middle-click close: %v", closed)
	}

	// 3. Enabled middle-click on the close icon still closes b.go.
	tt.PressButton(closeB.Bounds.Center(), 2, 1)
	tt.ReleaseButton(closeB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "b.go" {
		t.Fatalf("enabled middle-click on close icon closed %v, want [b.go]", closed)
	}
}

func TestFilesAndFileViewCodeLocaleRemountDefersIMEAndRebindsWatchCode(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		name := "Panel"
		if standalone {
			name = "View"
		}
		t.Run(name, func(t *testing.T) {
			var (
				panelState filepanel.State
				viewState  filepanel.ViewState
				changes    []string
			)
			doc := &filepanel.Document{Path: "main.go", Revision: "1", Content: ""}
			prefs := &filepanel.Prefs{TreeClosed: true}
			onChange := func(_, content string) {
				changes = append(changes, content)
			}
			tt := panelTester(t, func() {
				if standalone {
					filepanel.View(&viewState, ui.NewSignal(doc), filepanel.ViewOptions{
						Prefs:    prefs,
						OnChange: onChange,
					})
				} else {
					filepanel.Panel(&panelState, ui.NewSignal(&filepanel.Data{Document: doc}), filepanel.Options{
						Width:    700,
						Prefs:    prefs,
						OnChange: onChange,
					})
				}
			}, 700, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			// Part A: switch locale while idle, then verify watchCode still observes composition & edits on the remounted editor.
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()

			field, ok := tt.AccessByRole(ui.RoleTextField, "main.go")
			if !ok {
				t.Fatal("missing code editor after locale switch")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Compose("ni", 2)
			tt.Frame()
			if len(changes) != 0 {
				t.Fatalf("watchCode missed preedit after locale remount: changes=%q", changes)
			}

			// Part B: switch locale DURING active IME composition; remount must defer until composition ends.
			tt.SetLocale("en")
			tt.Frame()
			if len(changes) != 0 {
				t.Fatalf("locale switch during IME emitted premature change: %q", changes)
			}
			tt.Type("你")
			tt.Frame()
			if len(changes) != 1 || changes[0] != "你" {
				t.Fatalf("commit after deferred locale switch = %q, want [你]", changes)
			}

			// Subsequent composition after deferred locale remount must still be guarded.
			tt.Frame()
			field, ok = tt.AccessByRole(ui.RoleTextField, "main.go")
			if !ok {
				t.Fatal("missing code editor after deferred locale remount")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Compose("hao", 3)
			tt.Frame()
			if len(changes) != 1 {
				t.Fatalf("preedit after deferred remount leaked OnChange: %q", changes)
			}
			tt.Type("好")
			tt.Frame()
			if len(changes) != 2 || !strings.Contains(changes[1], "好") {
				t.Fatalf("commit after deferred remount = %q", changes)
			}
		})
	}
}

func TestFilesTabsRootPathSwitchCancelsInFlightCloseAndMiddleClick(t *testing.T) {
	var (
		state  filepanel.State
		closed []string
	)
	defer state.Reset()

	makeWorkspace := func(root, rev, body string) *filepanel.Data {
		return &filepanel.Data{
			RootPath:  root,
			OpenFiles: []string{"main.go", "util.go"},
			Document:  &filepanel.Document{Path: "main.go", Revision: rev, Content: body},
		}
	}
	dataSig := ui.NewSignal(makeWorkspace("/ws/a", "a1", "package a\n"))
	tt := panelTester(t, func() {
		filepanel.Panel(&state, dataSig, filepanel.Options{
			Width: 700,
			Prefs: &filepanel.Prefs{TreeClosed: true},
			OnCloseFile: func(path string) {
				closed = append(closed, dataSig.Peek().RootPath+":"+path)
			},
		})
	}, 700, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Left-press on Close button for main.go in workspace A, switch RootPath to B
	// (which also has main.go open), then release: B's main.go must NOT be closed.
	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close: main.go")
	if !ok {
		t.Fatal("missing main.go close button in workspace A")
	}
	tt.Press(closeBtn.Bounds.Center(), 0)
	dataSig.Set(makeWorkspace("/ws/b", "b1", "package b\n"))
	tt.Frame()
	tt.Release(closeBtn.Bounds.Center())
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("close press started on workspace A closed workspace B tab: %v", closed)
	}

	// Positive control: a fresh click on workspace B's close button still closes B's main.go.
	closeBtnB, ok := tt.AccessByRole(ui.RoleButton, "Close: main.go")
	if !ok {
		t.Fatal("missing main.go close button in workspace B")
	}
	tt.ClickAt(closeBtnB.Bounds.Center())
	tt.Frame()
	if len(closed) != 1 || closed[0] != "/ws/b:main.go" {
		t.Fatalf("fresh close click in workspace B = %v, want [/ws/b:main.go]", closed)
	}

	// 2. Middle-press on main.go tab in workspace A, switch RootPath to B, then release:
	// B's main.go must NOT be closed.
	closed = nil
	dataSig.Set(makeWorkspace("/ws/a", "a2", "package a\n"))
	tt.Frame()
	tt.Frame()

	tabA, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab in workspace A")
	}
	tt.PressButton(tabA.Bounds.Center(), 2, 0)
	dataSig.Set(makeWorkspace("/ws/b", "b2", "package b\n"))
	tt.Frame()
	tt.ReleaseButton(tabA.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("middle-click press started on workspace A closed workspace B tab: %v", closed)
	}

	// Positive control: a fresh middle-click on workspace B's tab still closes B's main.go.
	tabB, ok := tt.AccessByRole(ui.RoleTab, "main.go")
	if !ok {
		t.Fatal("missing main.go tab in workspace B")
	}
	tt.PressButton(tabB.Bounds.Center(), 2, 0)
	tt.ReleaseButton(tabB.Bounds.Center(), 2)
	tt.Frame()
	if len(closed) != 1 || closed[0] != "/ws/b:main.go" {
		t.Fatalf("fresh middle-click in workspace B = %v, want [/ws/b:main.go]", closed)
	}
}

func TestFilesTabOverflowPopoverUpdatesWidthWhileContinuouslyOverflowing(t *testing.T) {
	var state filepanel.State
	defer state.Reset()

	files := []string{
		"alpha_module.go",
		"beta_module.go",
		"gamma_module.go",
		"delta_module.go",
		"epsilon_module.go",
		"zeta_module.go",
		"eta_module.go",
		"theta_module.go",
	}
	dataSig := ui.NewSignal(&filepanel.Data{
		RootPath:  "/ws/overflow",
		OpenFiles: files,
		Document:  &filepanel.Document{Path: files[0], Revision: "1", Content: "package p\n"},
	})

	tt := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			filepanel.Panel(&state, dataSig, filepanel.Options{
				Prefs: &filepanel.Prefs{TreeClosed: true},
			})
		})
	}, 240, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	openOverflowAndMeasureItem := func(label string) float32 {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, "All open files")
		if !ok {
			t.Fatalf("%s: missing overflow trigger button", label)
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		tt.Frame()
		item, ok := tt.AccessByRole(ui.RoleButton, files[0])
		if !ok {
			t.Fatalf("%s: missing overflow item %q", label, files[0])
		}
		w := item.Bounds.W
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		tt.Frame()
		if _, stillOpen := tt.AccessByRole(ui.RoleButton, files[0]); stillOpen {
			t.Fatalf("%s: overflow popover did not close", label)
		}
		return w
	}

	wNarrow := openOverflowAndMeasureItem("narrow-240")

	// Resize to 400 DIP where the tab strip STILL overflows continuously.
	tt.Resize(400, 420)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "All open files"); !ok {
		t.Fatal("expected overflow trigger to remain mounted at 400 DIP")
	}

	wWide := openOverflowAndMeasureItem("wide-400")
	// Expected popover width grows from min(300, max(200, 240-24)) = 216 DIP
	// to min(300, max(200, 400-24)) = 300 DIP (+84 DIP).
	if wWide-wNarrow < 70 {
		t.Fatalf("overflow popover retained stale width across resize: narrow item width=%.1f, wide item width=%.1f", wNarrow, wWide)
	}
}
