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
	nilEdit.ResetDraft()

	var zeroEdit settings.SliderEdit
	if zeroEdit.Preview(15) != 15 {
		t.Fatal("zero SliderEdit.Preview altered value")
	}
	if zeroEdit.PreviewTint(theme.Tint{}).IsSet() {
		t.Fatal("zero SliderEdit.PreviewTint altered unset tint")
	}
	zeroEdit.ResetDraft()
}

func TestSettingsCallerDisabledIsolationAndZeroFrameAncestorDisable(t *testing.T) {
	outerDis := ui.NewSignal(true)
	ancDis := ui.NewSignal(false)
	openLocked := ui.NewSignal(false)
	openLive := ui.NewSignal(false)
	var hits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().Disabled(outerDis).Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				settings.Row(settings.RowOptions{
					Title:      prop.Str("Locked Row"),
					Modified:   prop.True,
					ResetLabel: prop.Str("Reset locked"),
					OnReset:    func() { hits = append(hits, "locked-row") },
				}, nil).Disabled(true)

				settings.DisclosureRow(openLocked, settings.DisclosureRowOptions{
					Title: prop.Str("Locked Disc"),
				}, nil).Disabled(true)
			})

			ui.Box().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
				settings.DisclosureRow(openLive, settings.DisclosureRowOptions{
					Title:      prop.Str("Live Disc"),
					Modified:   prop.True,
					ResetLabel: prop.Str("Reset live"),
					OnReset:    func() { hits = append(hits, "live-reset") },
				}, nil)
			})
		})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Toggle enclosing ancestor true -> false; caller .Disabled(true) must stay enforced.
	outerDis.Set(false)
	h.SettleFrames(2)
	lockedReset := h.MustAccessByRole(ui.RoleButton, "Locked Row · Reset locked")
	if !lockedReset.Disabled {
		t.Fatal("ancestor true->false cleared caller-chained .Disabled(true) on Row")
	}
	h.ClickAt(ui.Point{X: lockedReset.Bounds.X + lockedReset.Bounds.W/2, Y: lockedReset.Bounds.Y + lockedReset.Bounds.H/2})
	lockedDisc := h.MustAccessByRole(ui.RoleDisclosure, "Locked Disc")
	if !lockedDisc.Disabled {
		t.Fatal("ancestor true->false cleared caller-chained .Disabled(true) on DisclosureRow")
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
					Orientation: settings.SubNavHorizontal,
					OnChange:    func(id string) { changes = append(changes, id) },
				}, nil)
			}, testkit.WithSize(460, 160), testkit.WithReduceMotion(true))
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

func TestSettingsRemountSwapAndNilSignalFallbackIsolation(t *testing.T) {
	openA := ui.NewSignal(true)
	openB := ui.NewSignal(false)
	curOpen := ui.NewSignal(openA)

	tabA := ui.NewSignal("a")
	tabB := ui.NewSignal("b")
	curTab := ui.NewSignal(tabA)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.DynamicOn(curOpen.Get, func(sig *ui.Signal[bool]) {
				settings.DisclosureRow(sig, settings.DisclosureRowOptions{
					Title: prop.Str("Swappable Disclosure"),
				}, func() {
					ui.Text("Swappable body")
				})
			})
			ui.DynamicOn(curTab.Get, func(sig *ui.Signal[string]) {
				settings.SubNavLayout(sig, []settings.SubNavItem{
					{ID: "a", Label: "Tab A"},
					{ID: "b", Label: "Tab B"},
				}, settings.SubNavOptions{
					Orientation: settings.SubNavHorizontal,
				}, func(id string) {
					ui.Text("Panel:" + id)
				})
			})
		})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	if !h.HasText("Swappable body") || !h.HasText("Panel:a") {
		t.Fatal("initial owner signals did not render")
	}

	curOpen.Set(openB)
	curTab.Set(tabB)
	h.SettleFrames(2)
	if h.HasText("Swappable body") || !h.HasText("Panel:b") {
		t.Fatal("remount swap did not update mounted views")
	}

	// Passing nil uses local fallback state without mutating external signals.
	curOpen.Set(nil)
	curTab.Set(nil)
	h.SettleFrames(2)
	clickNode(t, h, ui.RoleDisclosure, "Swappable Disclosure")
	clickNode(t, h, ui.RoleTab, "Tab B")
	if openA.Peek() != true || openB.Peek() {
		t.Fatalf("nil expanded fallback mutated external signals: a=%v b=%v", openA.Peek(), openB.Peek())
	}
	if tabA.Peek() != "a" || tabB.Peek() != "b" {
		t.Fatalf("nil activeID fallback mutated external signals: a=%q b=%q", tabA.Peek(), tabB.Peek())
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
					MaxWidth: 640,
					Gap:      12,
				}, func() {
					settings.PageHeader(settings.PageHeaderOptions{
						Title:       prop.Str("Static Header"),
						Description: prop.Str("Static Desc"),
						Divider:     true,
					})
					settings.Section(settings.SectionOptions{
						Title:         prop.Str("Const Section"),
						Description:   prop.Str("Const Desc"),
						Tone:          func() settings.Tone { return settings.ToneAccent },
						ModifiedCount: func() int { return 1 },
						ResetLabel:    prop.Str("Reset const"),
						OnReset:       func() {},
					}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{
							Title:      prop.Str("Const Row"),
							Badge:      prop.Str("Tag"),
							BadgeTone:  func() settings.Tone { return settings.ToneWarning },
							Notice:     prop.Str("Hint"),
							NoticeTone: func() settings.Tone { return settings.ToneNeutral },
							Modified:   prop.True,
							OnReset:    func() {},
						}, nil)
						sc.DisclosureRow(nil, settings.DisclosureRowOptions{
							Title:    prop.Str("Const Disc"),
							Summary:  prop.Str("Summary"),
							Modified: prop.True,
							OnReset:  func() {},
						}, nil)
					})
					settings.SubNavLayout(nil, memoItems, settings.SubNavOptions{
						Label:       prop.Str("Memo Nav"),
						Orientation: settings.SubNavHorizontal,
						Style:       settings.SubNavStyleDefault,
					}, nil)
					settings.SubNavLayout(nil, asyncItems, settings.SubNavOptions{}, nil)
					settings.SubNavLayout(nil, nilSig, settings.SubNavOptions{}, nil)
				})
			})
		})
	}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	if !h.HasText("Static Header") || !h.HasText("Memo Tab") || !h.HasText("Const Row") {
		t.Fatal("missing Static Header, Memo Tab, or Const Row")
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

func TestSubNavPressRemountSwapBlocksStaleRelease(t *testing.T) {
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
				ui.DynamicOn(cur.Get, func(sig *ui.Signal[string]) {
					settings.SubNavLayout(sig, []settings.SubNavItem{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, settings.SubNavOptions{
						Orientation: settings.SubNavHorizontal,
						Style:       tc.style,
						OnChange:    func(id string) { changes = append(changes, id) },
					}, func(id string) {
						ui.Text("Body:" + id)
					})
				})
			}, testkit.WithSize(480, 220), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			beta := h.MustAccessByRole(ui.RoleTab, "Beta").Bounds
			pt := ui.Point{X: beta.X + beta.W/2, Y: beta.Y + beta.H/2}

			// 1. Both A and B select Alpha; press Beta on A, remount A -> B, release.
			h.Press(pt, 0)
			cur.Set(b)
			h.Frame()
			h.Release(pt)
			h.Frame()
			if a.Peek() != "a" || b.Peek() != "a" || len(changes) != 0 {
				t.Fatalf("A->B remount mid-press mutated host: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
			}

			// 2. Press Beta on B, remount B -> nil -> B across observable frames, release.
			h.Press(pt, 0)
			cur.Set(nil)
			h.Frame()
			cur.Set(b)
			h.Frame()
			h.Release(pt)
			h.Frame()
			if a.Peek() != "a" || b.Peek() != "a" || len(changes) != 0 {
				t.Fatalf("B->nil->B remount mid-press mutated host: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
			}

			// 3. Subsequent normal click on Beta selects Beta on host B only.
			clickNode(t, h, ui.RoleTab, "Beta")
			if a.Peek() != "a" || b.Peek() != "b" || !slices.Equal(changes, []string{"b"}) {
				t.Fatalf("normal click after remount failed: a=%q b=%q changes=%v", a.Peek(), b.Peek(), changes)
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

func TestTintRowResetPressRemountSwap(t *testing.T) {
	var edit settings.SliderEdit
	a := ui.NewSignal(theme.TintPercent(60))
	b := ui.NewSignal(theme.TintPercent(80))
	cur := ui.NewSignal(a)
	resets := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			ui.DynamicOn(cur.Get, func(sig *ui.Signal[theme.Tint]) {
				settings.TintRow(&edit, sig, settings.TintRowOptions{
					Title:      prop.Str("Accent tint"),
					ResetLabel: prop.Str("Reset tint"),
					OnReset:    func() { resets++ },
				})
			})
		})
	}, testkit.WithSize(520, 180), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	btn := h.MustAccessByRole(ui.RoleButton, "Accent tint · Reset tint").Bounds
	pt := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}

	// 1. Press Reset on A, remount A -> B, release: both keep explicit tint.
	h.Press(pt, 0)
	cur.Set(b)
	h.Frame()
	h.Release(pt)
	h.Frame()
	if a.Peek() != theme.TintPercent(60) || b.Peek() != theme.TintPercent(80) || resets != 0 {
		t.Fatalf("A->B Reset remount cleared host: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
	}

	// 2. Press Reset on B, remount B -> nil -> B across observable frames, release: B keeps explicit tint.
	h.Press(pt, 0)
	cur.Set(nil)
	h.Frame()
	cur.Set(b)
	h.Frame()
	h.Release(pt)
	h.Frame()
	if a.Peek() != theme.TintPercent(60) || b.Peek() != theme.TintPercent(80) || resets != 0 {
		t.Fatalf("B->nil->B Reset remount cleared host: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
	}

	// 3. Subsequent normal click clears only B while A stays at 60%.
	clickNode(t, h, ui.RoleButton, "Accent tint · Reset tint")
	if a.Peek() != theme.TintPercent(60) || b.Peek().IsSet() || resets != 1 {
		t.Fatalf("normal Reset click after remount failed: a=%v b=%v resets=%d", a.Peek(), b.Peek(), resets)
	}
}

func TestCardSubNavPanelOwnsScrollRemountBoundedToggle(t *testing.T) {
	active := ui.NewSignal("stage")
	pinned := ui.NewSignal(true)
	vh := ui.NewSignal[float32](0) // starts unbounded -> bounded -> unbounded
	note := ui.NewSignal("hello")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.DynamicOn(vh.Get, func(height float32) {
				settings.SubNavLayout(active, []settings.SubNavItem{
					{ID: "stage", Label: "Stage"},
					{ID: "other", Label: "Other"},
				}, settings.SubNavOptions{
					Style:           settings.SubNavStyleCard,
					ViewportHeight:  height,
					PanelOwnsScroll: true,
				}, func(id string) {
					if id != "stage" {
						ui.Text("Other tab")
						return
					}
					settings.PinnedStage(pinned, settings.PinnedStageOptions{
						Title:      prop.Str("Live Preview"),
						FillHeight: true,
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(24))
					}, func() {
						input.Input(note, input.Options{Label: prop.Str("Draft note")})
						for i := range 10 {
							settings.Row(settings.RowOptions{
								Title: prop.Str(fmt.Sprintf("Item %d", i)),
							}, nil)
						}
					})
				})
			})
		})
	}, testkit.WithSize(560, 520), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Record horizontal left edge in unbounded mode (single 20 DIP card padding).
	edUnbounded := h.MustAccessByRole(ui.RoleTextField, "Draft note")

	// Switch 0 -> 380 (bounded): card col drops padding to 0 and PinnedStage picks up 20 DIP card inset.
	vh.Set(380)
	h.SettleFrames(3)
	edBounded := h.MustAccessByRole(ui.RoleTextField, "Draft note")
	if note.Peek() != "hello" {
		t.Fatalf("input text lost on unbounded->bounded remount: %q", note.Peek())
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
	if note.Peek() != "hello" {
		t.Fatalf("input lost state on bounded->unbounded remount: text=%q", note.Peek())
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
								Title:      prop.Str("Preview"),
								FillHeight: true,
								Gap:        10,
							}, func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(24))
							}, renderBody)
						} else {
							renderBody()
						}
					})
				})
			}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true))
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
						BackLabel: prop.Str("All settings"),
						OnBack:    func() { hits = append(hits, "back") },
						Title:     prop.Str("Detail"),
					})
					settings.Section(settings.SectionOptions{
						Title:         prop.Str("Group"),
						ModifiedCount: func() int { return 1 },
						ResetLabel:    prop.Str("Reset group"),
						OnReset:       func() { hits = append(hits, "section-reset") },
					}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{
							Title:      prop.Str("Row Item"),
							Modified:   prop.True,
							ResetLabel: prop.Str("Reset item"),
							OnReset:    func() { hits = append(hits, "row-reset") },
						}, nil)
						sc.DisclosureRow(discOpen, settings.DisclosureRowOptions{
							Title: prop.Str("Extra Options"),
						}, func() { ui.Text("Hidden") })
					})
					settings.SubNavLayout(cardTab, []settings.SubNavItem{
						{ID: "a", Label: "Card Alpha"},
						{ID: "b", Label: "Card Beta"},
					}, settings.SubNavOptions{
						Style:    settings.SubNavStyleCard,
						OnChange: func(id string) { hits = append(hits, "card-"+id) },
					}, nil)
					settings.PinnedStage(pinned, settings.PinnedStageOptions{
						Title:          prop.Str("Stage"),
						ViewportHeight: 300,
						PinLabel:       prop.Str("Pin stage"),
						UnpinLabel:     prop.Str("Unpin stage"),
						OnPinChange:    func(bool) { hits = append(hits, "pin") },
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(24))
					}, func() {
						ui.Text("Body")
					})
				})
			}, testkit.WithSize(560, 920), testkit.WithReduceMotion(true))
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

func TestDisclosureSpaceFollowsRemountOwner(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal(a)
	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(sig *ui.Signal[bool]) {
			settings.DisclosureRow(sig, settings.DisclosureRowOptions{
				Title: prop.Str("Details"),
			}, func() { ui.Text("Content") })
		})
	}, testkit.WithReduceMotion(true))
	h.MustFocus("Details")
	h.KeyPress(0, ui.KeySpace)
	active.Set(b)
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if a.Peek() || b.Peek() {
		t.Errorf("Space toggled a replacement target: first=%t second=%t", a.Peek(), b.Peek())
	}

	h.MustFocus("Details")
	h.Key(0, ui.KeySpace)
	if a.Peek() || !b.Peek() {
		t.Fatal("a fresh Space press should toggle only the active target")
	}
}
