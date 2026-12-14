package settings_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderEditWindowFreeAndFirstRead(t *testing.T) {
	var nilEdit *settings.SliderEdit
	if nilEdit.Preview(42) != 42 {
		t.Fatal("nil SliderEdit.Preview altered value")
	}
	if nilEdit.PreviewTint(theme.TintPercent(50)) != theme.TintPercent(50) {
		t.Fatal("nil SliderEdit.PreviewTint altered tint")
	}

	var zeroEdit settings.SliderEdit
	if zeroEdit.Preview(15) != 15 {
		t.Fatal("zero SliderEdit.Preview altered value")
	}
	if zeroEdit.PreviewTint(theme.Tint{}).IsSet() {
		t.Fatal("zero SliderEdit.PreviewTint altered unset tint")
	}
}

func TestSettingsCallerDisabledIsolationAndZeroFrameAncestorDisable(t *testing.T) {
	optDis := ui.NewSignal(true)
	ancDis := ui.NewSignal(false)
	openLocked := ui.NewSignal(false)
	openLive := ui.NewSignal(false)
	var hits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			settings.Row(settings.RowOptions{
				Title:        "Locked Row",
				Modified:     true,
				ResetLabel:   "Reset locked",
				DisabledFunc: optDis.Get,
				ReduceMotion: true,
				OnReset:      func() { hits = append(hits, "locked-row") },
			}, nil).Disabled(true)

			settings.DisclosureRow(openLocked, settings.DisclosureRowOptions{
				Title:        "Locked Disc",
				DisabledFunc: optDis.Get,
				ReduceMotion: true,
			}, nil).Disabled(true)

			ui.Box().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
				settings.DisclosureRow(openLive, settings.DisclosureRowOptions{
					Title:        "Live Disc",
					Modified:     true,
					ResetLabel:   "Reset live",
					ReduceMotion: true,
					OnReset:      func() { hits = append(hits, "live-reset") },
				}, nil)
			})
		})
	}, testkit.WithSize(500, 320))
	h.SettleFrames(2)

	// Toggle DisabledFunc true -> false; caller .Disabled(true) must stay enforced.
	optDis.Set(false)
	h.SettleFrames(2)
	lockedReset := h.MustAccessByRole(ui.RoleButton, "Locked Row · Reset locked")
	if !lockedReset.Disabled {
		t.Fatal("DisabledFunc true->false cleared caller-chained .Disabled(true) on Row")
	}
	h.ClickAt(ui.Point{X: lockedReset.Bounds.X + lockedReset.Bounds.W/2, Y: lockedReset.Bounds.Y + lockedReset.Bounds.H/2})
	lockedDisc := h.MustAccessByRole(ui.RoleDisclosure, "Locked Disc")
	if !lockedDisc.Disabled {
		t.Fatal("DisabledFunc true->false cleared caller-chained .Disabled(true) on DisclosureRow")
	}
	h.ClickAt(ui.Point{X: lockedDisc.Bounds.X + lockedDisc.Bounds.W/2, Y: lockedDisc.Bounds.Y + lockedDisc.Bounds.H/2})
	h.Frame()
	if len(hits) != 0 || openLocked.Peek() {
		t.Fatalf("caller-disabled settings controls fired: hits=%v open=%v", hits, openLocked.Peek())
	}

	// Zero-frame ancestor disable between press and release on Live Disc.
	liveDisc := h.MustAccessByRole(ui.RoleDisclosure, "Live Disc")
	cx, cy := liveDisc.Bounds.X+liveDisc.Bounds.W-20, liveDisc.Bounds.Y+liveDisc.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	ancDis.Set(true)
	h.Release(ui.Point{X: cx, Y: cy})
	h.Frame()
	if openLive.Peek() {
		t.Fatal("zero-frame ancestor disable allowed stale disclosure click")
	}

	// Re-enable ancestor and verify normal click opens disclosure.
	ancDis.Set(false)
	h.SettleFrames(2)
	h.ClickAt(ui.Point{X: cx, Y: cy})
	h.Frame()
	if !openLive.Peek() {
		t.Fatal("re-enabled disclosure did not open on click")
	}
}

func TestSettingsSecondaryAndMiddleButtonCaptureTransferBlocked(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			active := ui.NewSignal("a")
			var changes []string
			h := testkit.New(t, func() {
				settings.SubNavLayout(active, []settings.SubNavItem{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, settings.SubNavOptions{
					Orientation:  settings.SubNavHorizontal,
					ReduceMotion: true,
					OnChange:     func(id string) { changes = append(changes, id) },
				}, nil)
			}, testkit.WithSize(460, 160))
			h.SettleFrames(2)

			a := h.MustAccessByRole(ui.RoleTab, "Alpha").Bounds
			b := h.MustAccessByRole(ui.RoleTab, "Beta").Bounds
			ax, ay := a.X+a.W/2, a.Y+a.H/2
			bx, by := b.X+b.W/2, b.Y+b.H/2

			// Primary press on A, non-primary press on B, primary release on B, non-primary release last.
			h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
			h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
			h.Frame()
			if active.Peek() != "a" || len(changes) != 0 {
				t.Fatalf("button=%d capture transfer switched tab: active=%q changes=%v", btn, active.Peek(), changes)
			}

			// Subsequent genuine click on Beta works normally.
			clickNode(t, h, ui.RoleTab, "Beta")
			if active.Peek() != "b" || !slices.Equal(changes, []string{"b"}) {
				t.Fatalf("subsequent genuine click failed: active=%q changes=%v", active.Peek(), changes)
			}
		})
	}
}

func TestSettingsOwnerSwapAndNilFuncFallbackIsolation(t *testing.T) {
	staticOpen := ui.NewSignal(false)
	openA := ui.NewSignal(true)
	openB := ui.NewSignal(false)
	curOpen := ui.NewSignal(openA)

	staticTab := ui.NewSignal("a")
	tabA := ui.NewSignal("a")
	tabB := ui.NewSignal("b")
	curTab := ui.NewSignal(tabA)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			settings.DisclosureRow(staticOpen, settings.DisclosureRowOptions{
				ExpandedFunc: curOpen.Get,
				Title:        "Swappable Disclosure",
				ReduceMotion: true,
			}, func() {
				ui.Text("Swappable body")
			})
			settings.SubNavLayout(staticTab, []settings.SubNavItem{
				{ID: "a", Label: "Tab A"},
				{ID: "b", Label: "Tab B"},
			}, settings.SubNavOptions{
				ActiveIDFunc: curTab.Get,
				Orientation:  settings.SubNavHorizontal,
				ReduceMotion: true,
			}, func(id string) {
				ui.Text("Panel:" + id)
			})
		})
	}, testkit.WithSize(500, 320))
	h.SettleFrames(2)

	if !h.HasText("Swappable body") || !h.HasText("Panel:a") {
		t.Fatal("initial owner signals did not render")
	}

	curOpen.Set(openB)
	curTab.Set(tabB)
	h.SettleFrames(2)
	if h.HasText("Swappable body") || !h.HasText("Panel:b") {
		t.Fatal("owner swap did not update mounted views")
	}

	// Returning nil from *Func uses local fallback state without mutating static signals.
	curOpen.Set(nil)
	curTab.Set(nil)
	h.SettleFrames(2)
	clickNode(t, h, ui.RoleDisclosure, "Swappable Disclosure")
	clickNode(t, h, ui.RoleTab, "Tab B")
	if staticOpen.Peek() || openA.Peek() != true || openB.Peek() {
		t.Fatalf("nil ExpandedFunc fallback mutated external signals: static=%v a=%v b=%v", staticOpen.Peek(), openA.Peek(), openB.Peek())
	}
	if staticTab.Peek() != "a" || tabA.Peek() != "a" || tabB.Peek() != "b" {
		t.Fatalf("nil ActiveIDFunc fallback mutated external signals: static=%q a=%q b=%q", staticTab.Peek(), tabA.Peek(), tabB.Peek())
	}
}

func TestSettingsSubNavListValueFormsConstantFuncAndDynamicThemed(t *testing.T) {
	dark := ui.NewSignal(false)
	subTheme := ui.NewMemo(func() *ui.Theme {
		return theme.Resolve(map[bool]theme.AppearanceMode{false: theme.AppearanceLight, true: theme.AppearanceDark}[dark.Get()], false).Native
	})
	fetchKey := ui.NewSignal(1)

	h := testkit.New(t, func() {
		memoItems := ui.NewMemoFunc(func() []settings.SubNavItem {
			return []settings.SubNavItem{{ID: "m", Label: "Memo Tab"}}
		}, nil)
		asyncItems := ui.NewAsync(fetchKey.Get, func(_ context.Context, k int) ([]settings.SubNavItem, error) {
			return []settings.SubNavItem{{ID: "as", Label: fmt.Sprintf("Async Tab %d", k)}}, nil
		})
		var nilSig *ui.Signal[[]settings.SubNavItem]

		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				settings.Page(settings.PageOptions{
					MaxWidthFunc: func() float32 { return 640 },
					GapFunc:      func() float32 { return 12 },
				}, func() {
					settings.PageHeader(settings.PageHeaderOptions{
						TitleFunc:        func() string { return "Static Header" },
						DescriptionFunc:  func() string { return "Static Desc" },
						DividerFunc:      func() bool { return true },
						DisabledFunc:     func() bool { return false },
						ReduceMotionFunc: func() bool { return true },
					})
					settings.SubNavLayout(nil, memoItems, settings.SubNavOptions{
						LabelFunc:        func() string { return "Memo Nav" },
						OrientationFunc:  func() settings.SubNavOrientation { return settings.SubNavHorizontal },
						StyleFunc:        func() settings.SubNavStyle { return settings.SubNavStyleDefault },
						DisabledFunc:     func() bool { return false },
						ReduceMotionFunc: func() bool { return true },
					}, nil)
					settings.SubNavLayout(nil, asyncItems, settings.SubNavOptions{ReduceMotion: true}, nil)
					settings.SubNavLayout(nil, nilSig, settings.SubNavOptions{ReduceMotion: true}, nil)
				})
			})
		})
	}, testkit.WithSize(720, 480))
	h.SettleFrames(3)

	if !h.HasText("Static Header") || !h.HasText("Memo Tab") {
		t.Fatal("missing Static Header or Memo Tab")
	}
	deadline := time.Now().Add(2 * time.Second)
	for !h.HasText("Async Tab 1") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		h.Frame()
	}
	if !h.HasText("Async Tab 1") {
		t.Fatal("async ListValue did not render resolved SubNavItem")
	}

	dark.Set(true)
	h.SettleFrames(2)
}

func TestSliderEditPreviewFirstReadReactiveSubscription(t *testing.T) {
	var edit settings.SliderEdit
	val := ui.NewSignal(25.0)
	// First tracked read happens BEFORE mounting or any drag mutation.
	previewMemo := ui.NewMemo(func() float64 {
		return edit.Preview(val.Get())
	})
	if got := previewMemo.Get(); got != 25 {
		t.Fatalf("initial memo preview = %v, want 25", got)
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			edit.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
				Label: prop.Str("Preview Slider"),
				Step:  5,
			})
			ui.Text(func() string {
				return fmt.Sprintf("preview=%.0f", previewMemo.Get())
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	sl := h.MustAccessByRole(ui.RoleSlider, "Preview Slider").Bounds
	midY := sl.Y + sl.H/2
	h.Press(ui.Point{X: sl.X + sl.W*0.25, Y: midY}, 0)
	h.MoveTo(ui.Point{X: sl.X + sl.W*0.80, Y: midY})
	h.Frame()

	// Preview must reactively update while committed signal stays at 25 until release.
	if val.Peek() != 25 {
		t.Fatalf("committed value mutated mid-drag: got %v, want 25", val.Peek())
	}
	if got := previewMemo.Get(); got <= 25 {
		t.Fatalf("first-read preview memo did not reactively observe drag: got %v, want > 25", got)
	}
	h.Release(ui.Point{X: sl.X + sl.W*0.80, Y: midY})
	h.Frame()
	if val.Peek() <= 25 {
		t.Fatalf("committed value did not update on release: got %v", val.Peek())
	}
}

func TestSubNavPressHostSwapBlocksStaleRelease(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style settings.SubNavStyle
	}{
		{"Default", settings.SubNavStyleDefault},
		{"Card", settings.SubNavStyleCard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := ui.NewSignal("a")
			b := ui.NewSignal("a")
			cur := ui.NewSignal(a)
			var changes []string

			h := testkit.New(t, func() {
				settings.SubNavLayout(nil, []settings.SubNavItem{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, settings.SubNavOptions{
					ActiveIDFunc: cur.Get,
					Orientation:  settings.SubNavHorizontal,
					Style:        tc.style,
					ReduceMotion: true,
					OnChange:     func(id string) { changes = append(changes, id) },
				}, func(id string) {
					ui.Text("Body:" + id)
				})
			}, testkit.WithSize(480, 220))
			h.SettleFrames(2)

			beta := h.MustAccessByRole(ui.RoleTab, "Beta").Bounds
			pt := ui.Point{X: beta.X + beta.W/2, Y: beta.Y + beta.H/2}

			// 1. Both A and B select Alpha; press Beta on A, swap A -> B (zero-frame), release.
			h.Press(pt, 0)
			cur.Set(b)
			h.Release(pt)
			h.Frame()
			if a.Peek() != "a" || b.Peek() != "a" || len(changes) != 0 {
				t.Fatalf("A->B swap mid-press mutated host: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
			}

			// 2. Press Beta on B, swap B -> nil -> B across observable frames, release.
			h.Press(pt, 0)
			cur.Set(nil)
			h.Frame()
			cur.Set(b)
			h.Frame()
			h.Release(pt)
			h.Frame()
			if a.Peek() != "a" || b.Peek() != "a" || len(changes) != 0 {
				t.Fatalf("B->nil->B swap mid-press mutated host: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
			}

			// 3. Subsequent normal click on Beta selects Beta on host B only.
			clickNode(t, h, ui.RoleTab, "Beta")
			if a.Peek() != "a" || b.Peek() != "b" || !slices.Equal(changes, []string{"b"}) {
				t.Fatalf("normal click after swap failed: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
			}

			// 4. Missing caller ID still displays fallback without overwriting caller signal until clicked.
			missing := ui.NewSignal("ghost")
			cur.Set(missing)
			h.SettleFrames(2)
			if missing.Peek() != "ghost" {
				t.Fatalf("fallback display overwrote missing caller ID: got %q", missing.Peek())
			}
			if !h.HasText("Body:a") {
				t.Fatal("missing caller ID did not display first enabled fallback panel")
			}
			clickNode(t, h, ui.RoleTab, "Alpha")
			if missing.Peek() != "a" {
				t.Fatalf("clicking displayed fallback did not adopt Alpha: got %q", missing.Peek())
			}
		})
	}
}

func TestTintRowResetPressHostSwapAndInitialNil(t *testing.T) {
	t.Run("ResetPressHostSwap", func(t *testing.T) {
		var edit settings.SliderEdit
		a := ui.NewSignal(theme.TintPercent(60))
		b := ui.NewSignal(theme.TintPercent(80))
		cur := ui.NewSignal(a)
		resets := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				settings.TintRow(&edit, nil, settings.TintRowOptions{
					TintFunc:     cur.Get,
					Title:        "Accent tint",
					ResetLabel:   "Reset tint",
					ReduceMotion: true,
					OnReset:      func() { resets++ },
				})
			})
		}, testkit.WithSize(520, 180))
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Accent tint · Reset tint").Bounds
		pt := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}

		// 1. Press Reset on A, swap TintFunc A -> B (zero-frame), release: both keep explicit tint.
		h.Press(pt, 0)
		cur.Set(b)
		h.Release(pt)
		h.Frame()
		if a.Peek() != theme.TintPercent(60) || b.Peek() != theme.TintPercent(80) || resets != 0 {
			t.Fatalf("A->B Reset swap cleared host: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
		}

		// 2. Press Reset on B, swap B -> nil -> B across observable frames, release: B keeps explicit tint.
		h.Press(pt, 0)
		cur.Set(nil)
		h.Frame()
		cur.Set(b)
		h.Frame()
		h.Release(pt)
		h.Frame()
		if a.Peek() != theme.TintPercent(60) || b.Peek() != theme.TintPercent(80) || resets != 0 {
			t.Fatalf("B->nil->B Reset swap cleared host: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
		}

		// 3. Subsequent normal click clears only B while A stays at 60%.
		clickNode(t, h, ui.RoleButton, "Accent tint · Reset tint")
		if a.Peek() != theme.TintPercent(60) || b.Peek().IsSet() || resets != 1 {
			t.Fatalf("normal Reset click after swap failed: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
		}
	})

	t.Run("InitialNilShowsInheritedPercentAndDisabled", func(t *testing.T) {
		var edit settings.SliderEdit
		cur := ui.NewSignal[*ui.Signal[theme.Tint]](nil)
		commits := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				settings.TintRow(&edit, nil, settings.TintRowOptions{
					TintFunc:     cur.Get,
					Title:        "Surface tint",
					Global:       true,
					ReduceMotion: true,
					OnCommit:     func() { commits++ },
				})
			})
		}, testkit.WithSize(520, 180))
		h.SetLocale("en")
		h.SettleFrames(2)

		if h.HasText("Default 0%") {
			t.Fatalf("initial nil TintRow showed wrong 0%% inherited readout: texts=%v", h.Texts())
		}
		if !h.HasText("Default 40%") {
			t.Fatalf("initial nil TintRow did not show inherited 40%% readout: texts=%v", h.Texts())
		}
		sl := h.MustAccessByRole(ui.RoleSlider, "Surface tint")
		if !sl.Disabled {
			t.Fatal("initial nil TintRow slider must be disabled when no target tint signal is bound")
		}

		// Binding a real signal enables the slider and keeps accurate readout.
		realTint := ui.NewSignal(theme.TintPercent(65))
		cur.Set(realTint)
		h.SettleFrames(2)
		sl = h.MustAccessByRole(ui.RoleSlider, "Surface tint")
		if sl.Disabled {
			t.Fatal("TintRow slider stayed disabled after binding a real signal")
		}
		if !h.HasText("65%") {
			t.Fatalf("TintRow did not reflect bound signal 65%%: texts=%v", h.Texts())
		}
		if commits != 0 {
			t.Fatalf("unexpected commits=%d", commits)
		}
	})
}

func TestCardSubNavPanelOwnsScrollDynamicBoundedToggle(t *testing.T) {
	active := ui.NewSignal("stage")
	pinned := ui.NewSignal(true)
	vh := ui.NewSignal[float32](0) // starts unbounded -> bounded -> unbounded
	note := ui.NewSignal("hello")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			settings.SubNavLayout(active, []settings.SubNavItem{
				{ID: "stage", Label: "Stage"},
				{ID: "other", Label: "Other"},
			}, settings.SubNavOptions{
				Style:              settings.SubNavStyleCard,
				ViewportHeightFunc: vh.Get,
				PanelOwnsScroll:    true,
				ReduceMotion:       true,
			}, func(id string) {
				if id != "stage" {
					ui.Text("Other tab")
					return
				}
				settings.PinnedStage(pinned, settings.PinnedStageOptions{
					Title:        "Live Preview",
					FillHeight:   true,
					ReduceMotion: true,
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(24))
				}, func() {
					input.Input(note, input.Options{Label: prop.Str("Draft note")})
					for i := range 10 {
						settings.Row(settings.RowOptions{
							Title: fmt.Sprintf("Item %d", i),
						}, nil)
					}
				})
			})
		})
	}, testkit.WithSize(560, 520))
	h.SettleFrames(2)

	// Focus input in unbounded mode and record its horizontal left edge (single 20 DIP card padding).
	ed := h.MustAccessByRole(ui.RoleTextField, "Draft note")
	h.ClickAt(ui.Point{X: ed.Bounds.X + ed.Bounds.W/2, Y: ed.Bounds.Y + ed.Bounds.H/2})
	h.Frame()
	edUnbounded := h.MustAccessByRole(ui.RoleTextField, "Draft note")
	if !edUnbounded.Focused {
		t.Fatal("input did not gain focus in unbounded mode")
	}

	// Switch 0 -> 380 (bounded): card col drops padding to 0 and PinnedStage picks up 20 DIP card inset.
	vh.Set(380)
	h.SettleFrames(3)
	edBounded := h.MustAccessByRole(ui.RoleTextField, "Draft note")
	if note.Peek() != "hello" {
		t.Fatalf("input text lost on unbounded->bounded transition: %q", note.Peek())
	}
	if !edBounded.Focused {
		t.Fatal("input lost focus across unbounded->bounded transition")
	}
	// Edge alignment must match within 3 DIP (never double-padded +20 DIP or stripped to 2 DIP).
	if diff := edBounded.Bounds.X - edUnbounded.Bounds.X; diff < -3 || diff > 3 {
		t.Fatalf("bounded card PinnedStage edge shifted unexpectedly: unbounded.X=%.1f bounded.X=%.1f", edUnbounded.Bounds.X, edBounded.Bounds.X)
	}
	hasStageScroll := false
	for _, info := range h.AccessAll() {
		if info.Role == ui.RoleScroll && info.Bounds.H > 100 {
			hasStageScroll = true
			break
		}
	}
	if !hasStageScroll {
		t.Fatal("expected PinnedStage vertical scroll region when card became bounded")
	}

	// Switch 380 -> 0 (unbounded): card restores 20 DIP padding and PinnedStage returns to unbounded flow.
	vh.Set(0)
	h.SettleFrames(3)
	edRestored := h.MustAccessByRole(ui.RoleTextField, "Draft note")
	if !edRestored.Focused || note.Peek() != "hello" {
		t.Fatalf("input lost state on bounded->unbounded transition: focused=%v text=%q", edRestored.Focused, note.Peek())
	}
	if diff := edRestored.Bounds.X - edUnbounded.Bounds.X; diff < -3 || diff > 3 {
		t.Fatalf("restored unbounded edge shifted (double-padding bug): orig.X=%.1f restored.X=%.1f", edUnbounded.Bounds.X, edRestored.Bounds.X)
	}
}

func TestCardSubNavSameTabLongShortLongReboundsTightly(t *testing.T) {
	for _, tc := range []struct {
		name            string
		panelOwnsScroll bool
	}{
		{"DefaultScroll", false},
		{"PanelOwnsScrollPinnedStage", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := ui.NewSignal("main")
			pinned := ui.NewSignal(true)
			tall := ui.NewSignal(true)
			var cardRoot ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					cardRoot = settings.SubNavLayout(active, []settings.SubNavItem{
						{ID: "main", Label: "Main"},
						{ID: "other", Label: "Other"},
					}, settings.SubNavOptions{
						Style:           settings.SubNavStyleCard,
						ViewportHeight:  360,
						PanelOwnsScroll: tc.panelOwnsScroll,
						ReduceMotion:    true,
					}, func(id string) {
						if id != "main" {
							ui.Text("Other")
							return
						}
						renderBody := func() {
							ui.Text("Top marker")
							ui.Show(tall, func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
									for i := range 12 {
										ui.Box().Style(s.Width(s.Fill), s.Height(36)).Children(func() {
											ui.Text(fmt.Sprintf("Tall row %d", i))
										})
									}
								})
							})
							ui.Button("Bottom marker")
						}
						if tc.panelOwnsScroll {
							settings.PinnedStage(pinned, settings.PinnedStageOptions{
								Title:        "Preview",
								FillHeight:   true,
								Gap:          10,
								ReduceMotion: true,
							}, func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(24))
							}, renderBody)
						} else {
							renderBody()
						}
					})
				})
			}, testkit.WithSize(540, 480))
			h.SettleFrames(4)

			longH := cardRoot.LayoutBounds().H
			if longH < 340 || longH > 362 {
				t.Fatalf("long state card height = %.1f, want clamped near 360", longH)
			}

			// Collapse tall content on the SAME active tab: card must rebound tightly with no leftover blank space.
			tall.Set(false)
			h.SettleFrames(4)
			shortBounds := cardRoot.LayoutBounds()
			shortH := shortBounds.H
			if shortH >= longH-80 {
				t.Fatalf("short state retained stale clamped height: longH=%.1f shortH=%.1f", longH, shortH)
			}
			bottomMark := h.MustAccessByRole(ui.RoleButton, "Bottom marker").Bounds
			slack := (shortBounds.Y + shortBounds.H) - (bottomMark.Y + bottomMark.H)
			if slack > 36 {
				t.Fatalf("short state left excess blank space below content: slack=%.1f card=%+v bottom=%+v", slack, shortBounds, bottomMark)
			}
			// Verify no pending work / oscillation in short state.
			h.Frame()
			if settledShortH := cardRoot.LayoutBounds().H; settledShortH != shortH {
				t.Fatalf("short state oscillated: %.1f -> %.1f", shortH, settledShortH)
			}

			// Expand tall content again on the SAME active tab: card must clamp cleanly back to ~360.
			tall.Set(true)
			h.SettleFrames(4)
			regrownH := cardRoot.LayoutBounds().H
			if regrownH < 340 || regrownH > 362 {
				t.Fatalf("regrown long state card height = %.1f, want clamped near 360", regrownH)
			}
		})
	}
}

func TestSettingsExpandedSecondaryButtonCaptureTransferMatrix(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			discOpen := ui.NewSignal(false)
			pinned := ui.NewSignal(true)
			cardTab := ui.NewSignal("a")
			var hits []string

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("Source A")
					settings.PageHeader(settings.PageHeaderOptions{
						BackLabel:    "All settings",
						OnBack:       func() { hits = append(hits, "back") },
						Title:        "Detail",
						ReduceMotion: true,
					})
					settings.Section(settings.SectionOptions{
						Title:         "Group",
						ModifiedCount: 1,
						ResetLabel:    "Reset group",
						OnReset:       func() { hits = append(hits, "section-reset") },
						ReduceMotion:  true,
					}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{
							Title:        "Row Item",
							Modified:     true,
							ResetLabel:   "Reset item",
							OnReset:      func() { hits = append(hits, "row-reset") },
							ReduceMotion: true,
						}, nil)
						sc.DisclosureRow(discOpen, settings.DisclosureRowOptions{
							Title:        "Extra Options",
							ReduceMotion: true,
						}, func() { ui.Text("Hidden") })
					})
					settings.SubNavLayout(cardTab, []settings.SubNavItem{
						{ID: "a", Label: "Card Alpha"},
						{ID: "b", Label: "Card Beta"},
					}, settings.SubNavOptions{
						Style:        settings.SubNavStyleCard,
						ReduceMotion: true,
						OnChange:     func(id string) { hits = append(hits, "card-"+id) },
					}, nil)
					settings.PinnedStage(pinned, settings.PinnedStageOptions{
						Title:          "Stage",
						ViewportHeight: 300,
						PinLabel:       "Pin stage",
						UnpinLabel:     "Unpin stage",
						ReduceMotion:   true,
						OnPinChange:    func(bool) { hits = append(hits, "pin") },
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(24))
					}, func() {
						ui.Text("Body")
					})
				})
			}, testkit.WithSize(560, 920))
			h.SettleFrames(2)

			src := h.MustAccessByRole(ui.RoleButton, "Source A").Bounds
			ax, ay := src.X+src.W/2, src.Y+src.H/2

			targets := []struct {
				role ui.AccessRole
				name string
			}{
				{ui.RoleButton, "All settings"},
				{ui.RoleButton, "Reset group"},
				{ui.RoleButton, "Row Item · Reset item"},
				{ui.RoleDisclosure, "Extra Options"},
				{ui.RoleTab, "Card Beta"},
				{ui.RoleButton, "Unpin stage"},
			}
			for _, tgt := range targets {
				b := h.MustAccessByRole(tgt.role, tgt.name).Bounds
				bx, by := b.X+b.W/2, b.Y+b.H/2
				h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
				h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
				h.Frame()
			}
			if len(hits) != 0 || discOpen.Peek() || !pinned.Peek() || cardTab.Peek() != "a" {
				t.Fatalf("button=%d steal fired protected settings actions: hits=%v disc=%v pinned=%v tab=%q", btn, hits, discOpen.Peek(), pinned.Peek(), cardTab.Peek())
			}

			// Verify genuine click still works on representative targets afterwards.
			clickNode(t, h, ui.RoleTab, "Card Beta")
			clickNode(t, h, ui.RoleButton, "Unpin stage")
			if cardTab.Peek() != "b" || pinned.Peek() {
				t.Fatalf("genuine clicks after blocked steals failed: tab=%q pinned=%v", cardTab.Peek(), pinned.Peek())
			}
		})
	}
}

func TestDisclosureSpaceFollowsPressOwner(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal(a)
	h := testkit.New(t, func() {
		settings.DisclosureRow(nil, settings.DisclosureRowOptions{
			ExpandedFunc: active.Get,
			Title:        "Details",
			ReduceMotion: true,
		}, func() { ui.Text("Content") })
	})
	h.MustFocus("Details")
	h.KeyPress(0, ui.KeySpace)
	active.Set(b)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if a.Peek() || b.Peek() {
		t.Errorf("Space toggled a replacement target: first=%t second=%t", a.Peek(), b.Peek())
	}

	h.KeyPress(0, ui.KeySpace)
	active.Set(a)
	h.Frame()
	active.Set(b)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if a.Peek() || b.Peek() {
		t.Errorf("returning to the same target restored a canceled press")
	}
	h.Key(0, ui.KeySpace)
	if a.Peek() || !b.Peek() {
		t.Fatal("a fresh Space press should toggle only the active target")
	}
}
