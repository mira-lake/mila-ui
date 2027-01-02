package actioncluster_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterKeepFocusToolbarPreservesExternalEditorFocus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keepOpen bool
		click    string
		wantOpen bool
		wantActs int
	}{
		{name: "item", keepOpen: false, click: "Bold", wantOpen: false, wantActs: 1},
		{name: "item-keepopen", keepOpen: true, click: "Bold", wantOpen: true, wantActs: 1},
		{name: "closebtn", keepOpen: false, click: "Close tools", wantOpen: false, wantActs: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			text := ui.NewSignal("hello")
			acts := 0
			var editor ui.Element
			var trigger ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(24)).Children(func() {
					editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
					ui.Row().KeepFocus().Style(s.Gap(8)).Children(func() {
						trigger = actioncluster.Cluster(open, []actioncluster.Item{
							{
								ID:       "bold",
								Label:    "Bold",
								KeepOpen: tc.keepOpen,
								OnAction: func() { acts++ },
							},
						}, actioncluster.Options{
							Label:      prop.Str("More tools"),
							CloseLabel: prop.Str("Close tools"),
							Layout:     actioncluster.LayoutLineRight,
						})
					})
				})
			}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
			h.Frame()

			editor.Focus()
			h.Frame()
			if !editor.Focused() {
				t.Fatal("editor did not take initial focus")
			}

			if err := h.Click("More tools"); err != nil {
				t.Fatalf("click trigger: %v", err)
			}
			h.Frame()
			if !open.Peek() {
				t.Fatal("trigger click did not open cluster")
			}
			if !editor.Focused() {
				t.Fatalf("opening cluster in KeepFocus toolbar stole editor focus (triggerFocused=%v)", ui.Untrack(trigger.Focused))
			}

			if err := h.Click(tc.click); err != nil {
				t.Fatalf("click %q: %v", tc.click, err)
			}
			h.Frame()
			if open.Peek() != tc.wantOpen {
				t.Fatalf("open=%v, want %v", open.Peek(), tc.wantOpen)
			}
			if acts != tc.wantActs {
				t.Fatalf("actions=%d, want %d", acts, tc.wantActs)
			}
			if !editor.Focused() || ui.Untrack(trigger.Focused) {
				t.Fatalf("clicking %q in KeepFocus toolbar disturbed focus: editorFocused=%v triggerFocused=%v",
					tc.click, editor.Focused(), ui.Untrack(trigger.Focused))
			}
		})
	}

	t.Run("keepfocus-ancestor-disable-no-frame-blocks-without-stealing-focus", func(t *testing.T) {
		open := ui.NewSignal(false)
		text := ui.NewSignal("hello")
		ancDis := ui.NewSignal(false)
		acts := 0
		var editor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(24)).Children(func() {
				editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
				ui.Row().KeepFocus().Disabled(ancDis).Style(s.Gap(8)).Children(func() {
					actioncluster.Cluster(open, []actioncluster.Item{
						{ID: "bold", Label: "Bold", OnAction: func() { acts++ }},
					}, actioncluster.Options{
						Label:      prop.Str("More tools"),
						CloseLabel: prop.Str("Close tools"),
						Layout:     actioncluster.LayoutLineRight,
					})
				})
			})
		}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
		h.Frame()

		editor.Focus()
		h.Frame()
		if err := h.Click("More tools"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		h.Frame()
		itemCenter := h.MustFind("Bold").Center()
		h.Press(itemCenter, 0)
		ancDis.Set(true)
		h.Release(itemCenter)
		h.Frame()

		if acts != 0 || open.Peek() {
			t.Fatalf("disabled KeepFocus cluster item activated: acts=%d open=%v", acts, open.Peek())
		}
		if !editor.Focused() {
			t.Fatal("disabled KeepFocus cluster item stole editor focus")
		}
	})
}

func TestClusterOnActionBlurNotClobberedByRestoreFocus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keepOpen bool
		flush    bool
	}{
		{name: "auto-close"},
		{name: "auto-close-with-flush", flush: true},
		{name: "keepopen-sync-close", keepOpen: true},
		{name: "keepopen-sync-close-with-flush", keepOpen: true, flush: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var trigger ui.Element
			var ctx *ui.Context

			h := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Box().Style(fillCenter()).Children(func() {
					trigger = actioncluster.Cluster(open, []actioncluster.Item{
						{
							ID:       "clear",
							Label:    "Clear focus",
							KeepOpen: tc.keepOpen,
							OnAction: func() {
								ctx.Blur()
								if tc.keepOpen {
									open.Set(false)
								}
								if tc.flush {
									ui.Flush()
								}
							},
						},
					}, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Clear focus")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			h.Frame()

			if open.Peek() {
				t.Fatal("expected cluster to be closed")
			}
			if ui.Untrack(trigger.Focused) || ui.Untrack(ctx.Root().FocusWithin) {
				t.Fatalf("explicit Blur in OnAction was clobbered by restoreFocus: triggerFocused=%v rootFocusWithin=%v",
					ui.Untrack(trigger.Focused), ui.Untrack(ctx.Root().FocusWithin))
			}
		})
	}
}

func TestClusterCallerTabStopPreserved(t *testing.T) {
	open := ui.NewSignal(false)
	var before, trigger ui.Element
	acts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(16)).Children(func() {
			before = ui.Button("Before")
			trigger = actioncluster.Cluster(open, []actioncluster.Item{
				{ID: "run", Label: "Run", OnAction: func() { acts++ }},
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
			}).TabStop(false)
			ui.Button("After")
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	// Chained .TabStop(false) must survive initial lifecycle sync without re-calling TabStop.
	before.Focus()
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatalf("chained .TabStop(false) was clobbered on initial mount (triggerFocused=%v)", ui.Untrack(trigger.Focused))
	}

	for _, stop := range []bool{false, true} {
		trigger.TabStop(stop)
		before.Focus()
		h.Frame()

		h.Key(0, ui.KeyTab)
		if stop {
			if !ui.Untrack(trigger.Focused) {
				t.Fatal("Tab skipped trigger when caller set TabStop(true)")
			}
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("After") {
			t.Fatalf("initial TabStop(%t) did not land on After (triggerFocused=%v)", stop, ui.Untrack(trigger.Focused))
		}

		// Explicit focus, open, activate, and restoreFocus must not clobber TabStop.
		trigger.Focus()
		h.Frame()
		if !ui.Untrack(trigger.Focused) {
			t.Fatalf("TabStop(%t) broke explicit focus", stop)
		}
		h.Key(0, ui.KeyDown)
		h.Frame()
		if !open.Peek() || !h.Focused("Run") {
			t.Fatalf("keyboard open failed: open=%v runFocused=%v", open.Peek(), h.Focused("Run"))
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		h.Frame()
		if open.Peek() || !ui.Untrack(trigger.Focused) {
			t.Fatalf("activation did not close and restore focus to trigger: open=%v triggerFocused=%v",
				open.Peek(), ui.Untrack(trigger.Focused))
		}

		before.Focus()
		h.Frame()
		h.Key(0, ui.KeyTab)
		if stop {
			if !ui.Untrack(trigger.Focused) {
				t.Fatal("Tab skipped trigger after restoreFocus when TabStop(true)")
			}
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("After") {
			t.Fatalf("post-restore TabStop(%t) was clobbered (triggerFocused=%v)", stop, ui.Untrack(trigger.Focused))
		}
	}
	if acts != 2 {
		t.Fatalf("acts=%d, want 2", acts)
	}
}

func TestClusterTriggerHiddenAndIgnoreInputBlockActivation(t *testing.T) {
	t.Run("normal-row-zero-frame-trigger-hidden-release", func(t *testing.T) {
		open := ui.NewSignal(false)
		hideTrigger := ui.NewSignal(false)
		acts := 0

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80)).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
				}, actioncluster.Options{
					Label:      prop.Str("More tools"),
					CloseLabel: prop.Str("Close tools"),
					Layout:     actioncluster.LayoutLineRight,
				}).Hidden(hideTrigger)
			})
		}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
		h.Frame()

		if err := h.Click("More tools"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		h.Frame()
		pt := h.MustFind("Beta").Center()
		h.Press(pt, 0)
		hideTrigger.Set(true)
		h.Release(pt)
		h.Frame()

		if acts != 0 {
			t.Fatalf("hidden trigger allowed pointer release activation: acts=%d", acts)
		}
	})

	t.Run("keepfocus-row-zero-frame-trigger-hidden-release", func(t *testing.T) {
		open := ui.NewSignal(false)
		hideTrigger := ui.NewSignal(false)
		text := ui.NewSignal("hello")
		acts := 0
		var editor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(24)).Children(func() {
				editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
				ui.Row().KeepFocus().Children(func() {
					actioncluster.Cluster(open, []actioncluster.Item{
						{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
					}, actioncluster.Options{
						Label:      prop.Str("More tools"),
						CloseLabel: prop.Str("Close tools"),
						Layout:     actioncluster.LayoutLineRight,
					}).Hidden(hideTrigger)
				})
			})
		}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
		h.Frame()

		editor.Focus()
		h.Frame()
		if err := h.Click("More tools"); err != nil {
			t.Fatalf("click trigger: %v", err)
		}
		h.Frame()
		pt := h.MustFind("Beta").Center()
		h.Press(pt, 0)
		hideTrigger.Set(true)
		h.Release(pt)
		h.Frame()
		h.Frame()

		if acts != 0 || open.Peek() {
			t.Fatalf("hidden trigger in KeepFocus allowed activation: acts=%d open=%v", acts, open.Peek())
		}
		if !editor.Focused() {
			t.Fatal("hidden trigger check in KeepFocus disturbed editor focus")
		}
	})

	t.Run("focused-item-zero-frame-trigger-hidden-enter", func(t *testing.T) {
		open := ui.NewSignal(true)
		hideTrigger := ui.NewSignal(false)
		acts := 0

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80)).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
				}, actioncluster.Options{
					Label:      prop.Str("More tools"),
					CloseLabel: prop.Str("Close tools"),
					Layout:     actioncluster.LayoutLineRight,
				}).Hidden(hideTrigger)
			})
		}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Beta")
		hideTrigger.Set(true)
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if acts != 0 {
			t.Fatalf("hidden trigger allowed keyboard Enter activation: acts=%d", acts)
		}
	})

	t.Run("normal-row-ancestor-ignore-input-blocks", func(t *testing.T) {
		open := ui.NewSignal(true)
		ignore := ui.NewSignal(false)
		acts := 0

		h := testkit.New(t, func() {
			ui.Row().IgnoreInput(ignore).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80)).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
				}, actioncluster.Options{
					Label:      prop.Str("More tools"),
					CloseLabel: prop.Str("Close tools"),
					Layout:     actioncluster.LayoutLineRight,
				})
			})
		}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Beta")
		ignore.Set(true)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if acts != 0 {
			t.Fatalf("ancestor IgnoreInput(true) allowed cluster activation: acts=%d", acts)
		}
	})
}

func TestClusterKeepOpenCallbackCloseAndFocusTriggerSync(t *testing.T) {
	open := ui.NewSignal(true)
	var trigger ui.Element
	focusedSync := false

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			trigger = actioncluster.Cluster(open, []actioncluster.Item{
				{
					ID:       "toggle",
					Label:    "Toggle",
					KeepOpen: true,
					OnAction: func() {
						open.Set(false)
						trigger.Focus()
						focusedSync = ui.Untrack(trigger.Focused)
					},
				},
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	h.MustFocus("Toggle")
	h.Key(0, ui.KeyEnter)
	h.Frame()

	if !focusedSync {
		t.Fatal("trigger.Focus() synchronously after open.Set(false) in KeepOpen OnAction failed")
	}
	if open.Peek() || !ui.Untrack(trigger.Focused) {
		t.Fatalf("after callback close: open=%v triggerFocused=%v", open.Peek(), ui.Untrack(trigger.Focused))
	}
}

func TestClusterNormalTriggerFocusRedirectStillBlocksAncestorIgnoreInput(t *testing.T) {
	open := ui.NewSignal(false)
	ignore := ui.NewSignal(false)
	text := ui.NewSignal("hello")
	acts := 0
	var editor ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(24)).Children(func() {
			editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
			ui.Row().IgnoreInput(ignore).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
				}, actioncluster.Options{
					Label:      prop.Str("More tools"),
					CloseLabel: prop.Str("Close tools"),
					Layout:     actioncluster.LayoutLineRight,
				}).OnFocus(func(on bool) {
					if on {
						editor.Focus()
					}
				})
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
	h.Frame()

	if err := h.Click("More tools"); err != nil {
		t.Fatalf("click trigger: %v", err)
	}
	h.Frame()
	if !open.Peek() {
		t.Fatal("trigger click did not open cluster")
	}

	pt := h.MustFind("Beta").Center()
	h.Press(pt, 0)
	ignore.Set(true)
	h.Release(pt)
	h.Frame()

	if acts != 0 {
		t.Fatalf("normal trigger with OnFocus redirect bypassed ancestor IgnoreInput: acts=%d", acts)
	}
}

func TestClusterKeepFocusHoverPreservedAfterKeyboardToggle(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{name: "enter", key: ui.KeyEnter},
		{name: "space", key: ui.KeySpace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key := tc.key
			open := ui.NewSignal(false)
			text := ui.NewSignal("hello")
			acts := 0
			var editor, trigger ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80), s.Gap(24)).Children(func() {
					editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
					ui.Row().KeepFocus().Children(func() {
						trigger = actioncluster.Cluster(open, []actioncluster.Item{
							{ID: "beta", Label: "Beta", OnAction: func() { acts++ }},
						}, actioncluster.Options{
							Label:      prop.Str("More tools"),
							CloseLabel: prop.Str("Close tools"),
							Layout:     actioncluster.LayoutLineRight,
							HoverOpen:  true,
						})
					})
				})
			}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
			h.Frame()

			// Step 1: pointer click in KeepFocus row detects KeepFocus.
			editor.Focus()
			h.Frame()
			if err := h.Click("More tools"); err != nil {
				t.Fatalf("click trigger: %v", err)
			}
			h.Frame()
			h.Key(0, ui.KeyEscape)
			h.MoveTo(ui.Point{X: 4, Y: 4})
			h.Frame()

			// Step 2: keyboard Enter/Space open + Escape close must not clear knownKeepFocus.
			trigger.Focus()
			h.Frame()
			h.Key(0, key)
			h.Frame()
			if !open.Peek() {
				t.Fatalf("keyboard %v did not open cluster", key)
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()

			// Step 3: return to editor, hover-open, and click Beta -> editor must keep focus.
			editor.Focus()
			h.Frame()
			h.MoveTo(trigger.Bounds().Center())
			h.Advance(time.Second)
			h.Frame()
			if !open.Peek() {
				t.Fatal("hover did not open cluster")
			}
			if err := h.Click("Beta"); err != nil {
				t.Fatalf("click Beta: %v", err)
			}
			h.Frame()

			if acts != 1 {
				t.Fatalf("acts=%d, want 1", acts)
			}
			if !editor.Focused() {
				t.Fatalf("hover click after keyboard %v toggle stole editor focus", key)
			}
		})
	}
}
