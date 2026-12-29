package settings_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCardSubNavAppearancesRadiiAndSelection(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "sidebar", Label: "Sidebar & Worktree", Icon: icons.PanelLeft(), Modified: true},
		{ID: "conversation", Label: "Conversation & Input", Icon: icons.MessageSquare()},
		{ID: "companion", Label: "Companion Panel", Icon: icons.Layers()},
		{ID: "tools", Label: "Tools & Status", Icon: icons.Wrench()},
		{ID: "files", Label: "Files & Changes", Icon: icons.FileDiff()},
	}

	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	radii := []struct {
		name  string
		style theme.RadiusStyle
	}{
		{"sharp", theme.RadiusSharp},
		{"compact", theme.RadiusCompact},
		{"soft", theme.RadiusSoft},
	}

	for _, m := range modes {
		for _, r := range radii {
			t.Run(m.name+"_"+r.name, func(t *testing.T) {
				active := ui.NewSignal("sidebar")
				changes := 0

				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(16),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					).Children(func() {
						settings.SubNavLayout(active, items, settings.SubNavOptions{
							Label:       prop.Str("Interface sections"),
							Orientation: settings.SubNavHorizontal,
							Style:       settings.SubNavStyleCard,
							FillHeight:  true,
							OnChange: func(string) {
								changes++
							},
						}, func(id string) {
							ui.Text("body:" + id).Style(
								s.Dynamic(func() s.Attr {
									tk := tok.Get()
									return s.Of(s.FontSize(tk.Typography.Body), s.TextColor(tk.Text.Primary))
								}),
							)
						})
					})
				}, testkit.WithSize(640, 420), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: m.mode, Radius: r.style}))
				h.SettleFrames(2)
				tok := h.Tokens().Peek()

				// All 5 tabs stay on a single horizontal strip (overflow scrolls,
				// never wrapping into broken multi-row stacks even at 640 DIP).
				t0, ok0 := h.AccessByRole(ui.RoleTab, "Sidebar & Worktree")
				t1, ok1 := h.AccessByRole(ui.RoleTab, "Conversation & Input")
				if !ok0 || !ok1 {
					t.Fatalf("missing tabs: ok0=%v ok1=%v", ok0, ok1)
				}
				for _, item := range items {
					ti, ok := h.AccessByRole(ui.RoleTab, item.Label)
					if !ok {
						t.Fatalf("missing tab %q", item.Label)
					}
					if ti.Bounds.Y != t0.Bounds.Y {
						t.Fatalf("card subnav tab %q wrapped onto another row: y=%v want %v", item.Label, ti.Bounds.Y, t0.Bounds.Y)
					}
				}

				// Click Conversation & Input: updates activeID and fires OnChange once.
				h.ClickAt(ui.Point{X: t1.Bounds.X + t1.Bounds.W/2, Y: t1.Bounds.Y + t1.Bounds.H/2})
				h.Frame()
				if active.Peek() != "conversation" || changes != 1 {
					t.Fatalf("after click: active=%q changes=%d, want conversation/1", active.Peek(), changes)
				}

				// Re-clicking the active tab must not fire a duplicate OnChange.
				t1, _ = h.AccessByRole(ui.RoleTab, "Conversation & Input")
				h.ClickAt(ui.Point{X: t1.Bounds.X + t1.Bounds.W/2, Y: t1.Bounds.Y + t1.Bounds.H/2})
				h.Frame()
				if changes != 1 {
					t.Fatalf("re-clicking active tab fired OnChange: changes=%d", changes)
				}

				// Advance time past plucked string decay and confirm zero idle frames.
				h.Advance(2 * time.Second)
				if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
					t.Fatalf("card subnav kept scheduling idle frames after plucked string settled: frame=%v anim=%v timers=%d",
						h.FrameRequested(), h.Animating(), h.Timers())
				}

				// Verify card hugs short content tightly (canvas shows below the card)
				// while the card body itself paints the theme-correct sheet color.
				panel, okPanel := h.AccessByRole(ui.RoleTabPanel, "Conversation & Input")
				if !okPanel {
					panel, okPanel = h.AccessByRole(ui.RoleRegion, "Conversation & Input")
				}
				if !okPanel {
					t.Fatal("missing Conversation & Input panel region")
				}
				if panel.Bounds.Y+panel.Bounds.H >= 200 {
					t.Fatalf("short card stretched past its content: panel=%+v", panel.Bounds)
				}
				wantSheet := tok.Surface.Base
				if m.mode == theme.AppearanceLight {
					wantSheet = tok.Surface.Raised
				} else if m.mode == theme.AppearanceBlack {
					wantSheet = tok.Surface.Canvas
				}
				img := h.Image()
				inCardY := int(panel.Bounds.Y + panel.Bounds.H - 6)
				got := img.RGBAAt(260, inCardY)
				if got.R != wantSheet.R || got.G != wantSheet.G || got.B != wantSheet.B {
					t.Fatalf("sheet pixel (260,%d) = #%02x%02x%02x, want #%02x%02x%02x",
						inCardY, got.R, got.G, got.B, wantSheet.R, wantSheet.G, wantSheet.B)
				}
				belowCard := img.RGBAAt(260, 320)
				if belowCard.R != tok.Surface.Canvas.R || belowCard.G != tok.Surface.Canvas.G || belowCard.B != tok.Surface.Canvas.B {
					t.Fatalf("canvas pixel below short card (260,320) = #%02x%02x%02x, want canvas #%02x%02x%02x",
						belowCard.R, belowCard.G, belowCard.B, tok.Surface.Canvas.R, tok.Surface.Canvas.G, tok.Surface.Canvas.B)
				}
			})
		}
	}
}

func TestCardSubNavFitContentAndClampScroll(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "short", Label: "Short Tab"},
		{ID: "tall", Label: "Tall Tab"},
	}
	active := ui.NewSignal("short")
	scroll := ui.NewScrollState()
	var cardEl ui.Element

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(20),
			s.Gap(12),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.Box().Label("Header").Style(s.Width(s.Fill), s.Height(48), s.NoShrink(true))
			cardEl = settings.SubNavLayout(active, items, settings.SubNavOptions{
				Label:       prop.Str("Sections"),
				Orientation: settings.SubNavHorizontal,
				Style:       settings.SubNavStyleCard,
				FillHeight:  true,
				Scroll:      scroll,
			}, func(id string) {
				if id == "short" {
					ui.Box().Label("Short body").Style(s.Width(s.Fill), s.Height(80))
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					for range 16 {
						ui.Box().Label("Tall item").Style(s.Width(s.Fill), s.Height(44))
					}
				})
			})
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	// Short tab: card hugs content tightly well above the 460 DIP viewport floor,
	// with zero scrollable overflow.
	cardBounds := cardEl.LayoutBounds()
	if cardBounds.H <= 100 || cardBounds.H >= 220 {
		t.Fatalf("short card height = %.1f, want compact content height in (100, 220)", cardBounds.H)
	}
	if scroll.MaxY() != 0 {
		t.Fatalf("short card unexpectedly scrollable: MaxY=%.1f", scroll.MaxY())
	}

	// Switch to Tall tab: card caps cleanly at remaining viewport height (380 DIP),
	// keeps tab strip pinned, and scrolls internally.
	tallTab, ok := h.AccessByRole(ui.RoleTab, "Tall Tab")
	if !ok {
		t.Fatal("missing Tall Tab")
	}
	h.ClickAt(ui.Point{X: tallTab.Bounds.X + tallTab.Bounds.W/2, Y: tallTab.Bounds.Y + tallTab.Bounds.H/2})
	h.SettleFrames(3)
	cardBounds = cardEl.LayoutBounds()
	const wantCappedH float32 = 380
	if cardBounds.H < wantCappedH-2 || cardBounds.H > wantCappedH+2 {
		t.Fatalf("tall card height = %.1f, want capped ~%.1f", cardBounds.H, wantCappedH)
	}
	if scroll.MaxY() <= 100 {
		t.Fatalf("tall card did not enable internal scroll: MaxY=%.1f", scroll.MaxY())
	}

	tabBefore, _ := h.AccessByRole(ui.RoleTab, "Tall Tab")
	h.Scroll(ui.Point{X: cardBounds.X + cardBounds.W/2, Y: cardBounds.Y + cardBounds.H/2}, 0, 180)
	h.Frame()
	if scroll.Y() <= 0 {
		t.Fatalf("wheel scroll did not advance tall card scroll: Y=%.1f", scroll.Y())
	}
	tabAfter, _ := h.AccessByRole(ui.RoleTab, "Tall Tab")
	if tabAfter.Bounds.Y != tabBefore.Bounds.Y {
		t.Fatalf("tab strip moved on scroll: %.1f -> %.1f", tabBefore.Bounds.Y, tabAfter.Bounds.Y)
	}
}

func TestCardSubNavPinnedStageFitAndClamp(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "stage", Label: "Stage Tab"},
	}
	active := ui.NewSignal("stage")
	pinned := ui.NewSignal(true)
	stageScroll := ui.NewScrollState()
	winH := ui.NewSignal[float32](820)
	rowCount := ui.NewSignal(3)
	var cardEl ui.Element

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(func() s.Length { return s.Px(winH.Get()) }),
			s.Padding(20),
			s.Gap(12),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(48), s.NoShrink(true))
			cardEl = settings.SubNavLayout(active, items, settings.SubNavOptions{
				Label:           prop.Str("Sections"),
				Orientation:     settings.SubNavHorizontal,
				Style:           settings.SubNavStyleCard,
				FillHeight:      true,
				PanelOwnsScroll: true,
			}, func(string) {
				settings.PinnedStage(pinned, settings.PinnedStageOptions{
					Title:      prop.Str("Preview"),
					FillHeight: true,
					Scroll:     stageScroll,
				}, func() {
					ui.Box().Label("Stage preview").Style(s.Width(s.Fill), s.Height(80))
				}, func() {
					ui.DynamicOn(rowCount.Get, func(n int) {
						for range n {
							ui.Box().Label("Stage row").Style(s.Width(s.Fill), s.Height(48))
						}
					})
				})
			})
		})
	}, testkit.WithSize(720, 820), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	// Tall window + 3 short rows: card hugs preview + 3 rows cleanly (well under 720 DIP).
	cardBounds := cardEl.LayoutBounds()
	if cardBounds.H >= 520 {
		t.Fatalf("short PinnedStage card stretched unexpectedly: H=%.1f", cardBounds.H)
	}
	if stageScroll.MaxY() != 0 {
		t.Fatalf("short PinnedStage unexpectedly scrollable: MaxY=%.1f", stageScroll.MaxY())
	}

	// Many rows + shorter viewport: card caps cleanly at remaining height (520 - 100 = 420)
	// and PinnedStage scrolls internally while keeping preview + tab strip pinned.
	winH.Set(520)
	rowCount.Set(14)
	h.SettleFrames(3)
	cardBounds = cardEl.LayoutBounds()
	if cardBounds.H < 418 || cardBounds.H > 422 {
		t.Fatalf("tall PinnedStage card height = %.1f, want capped ~420", cardBounds.H)
	}
	if stageScroll.MaxY() <= 100 {
		t.Fatalf("tall PinnedStage did not scroll: MaxY=%.1f", stageScroll.MaxY())
	}
	tabBefore, _ := h.AccessByRole(ui.RoleTab, "Stage Tab")
	prevBefore, _ := h.Find("Stage preview")
	var scrollBounds ui.Rect
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleScroll && a.Bounds.H > 100 {
			scrollBounds = a.Bounds
		}
	}
	if scrollBounds.W > 0 {
		rightDelta := math.Abs(float64((cardBounds.X + cardBounds.W) - (scrollBounds.X + scrollBounds.W)))
		if rightDelta > 3 {
			t.Fatalf("PinnedStage scroll not flush with card right edge: card=%+v scroll=%+v delta=%.1f", cardBounds, scrollBounds, rightDelta)
		}
	}
	if prevBefore.X-cardBounds.X < 18 || (cardBounds.X+cardBounds.W)-(prevBefore.X+prevBefore.W) < 18 {
		t.Fatalf("PinnedStage preview not inset inside card: card=%+v preview=%+v", cardBounds, prevBefore)
	}
	h.Scroll(ui.Point{X: cardBounds.X + cardBounds.W/2, Y: cardBounds.Y + cardBounds.H - 40}, 0, 180)
	h.Frame()
	if stageScroll.Y() <= 0 {
		t.Fatalf("wheel scroll did not move PinnedStage body: Y=%.1f", stageScroll.Y())
	}
	tabAfter, _ := h.AccessByRole(ui.RoleTab, "Stage Tab")
	prevAfter, _ := h.Find("Stage preview")
	if tabAfter.Bounds.Y != tabBefore.Bounds.Y || prevAfter.Y != prevBefore.Y {
		t.Fatalf("pinned chrome moved during scroll: tab %.1f->%.1f preview %.1f->%.1f",
			tabBefore.Bounds.Y, tabAfter.Bounds.Y, prevBefore.Y, prevAfter.Y)
	}
}

func TestCardSubNavPinnedStageZeroOscillationAndStandaloneFillHeight(t *testing.T) {
	// 1. Knife-edge short bodies inside a fit-height card must settle with zero
	// pinned/flow feedback oscillation for both default gap=22 and tight gap=8.
	for _, tc := range []struct {
		name  string
		gap   float32
		bodyH float32
		winH  float32
	}{
		{"default_gap_tall_parent", 22, 152, 700},
		{"tight_gap_knife_edge", 8, 152, 420},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []settings.SubNavItem{{ID: "stage", Label: "Stage"}}
			active := ui.NewSignal("stage")
			pinned := ui.NewSignal(true)
			scroll := ui.NewScrollState()

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					settings.SubNavLayout(active, items, settings.SubNavOptions{
						Label:           prop.Str("Sections"),
						Orientation:     settings.SubNavHorizontal,
						Style:           settings.SubNavStyleCard,
						FillHeight:      true,
						PanelOwnsScroll: true,
					}, func(string) {
						settings.PinnedStage(pinned, settings.PinnedStageOptions{
							Title:      prop.Str("Preview"),
							FillHeight: true,
							Gap:        tc.gap,
							Scroll:     scroll,
						}, func() {
							ui.Box().Label("Preview body").Style(s.Width(s.Fill), s.Height(80))
						}, func() {
							ui.Box().Label("Short body").Style(s.Width(s.Fill), s.Height(tc.bodyH))
						})
					})
				})
			}, testkit.WithSize(640, tc.winH), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			h.SettleFrames(8)
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatalf("%s: PinnedStage inside SubNavStyleCard kept requesting frames (height oscillation)", tc.name)
			}
		})
	}

	// 2. Standalone PinnedStage with FillHeight: true preserves full-height parent
	// fill semantics, whereas the same short body inside SubNavStyleCard hugs content.
	t.Run("standalone_fills_parent_while_card_hugs", func(t *testing.T) {
		var standaloneEl, cardEl ui.Element
		pinnedA := ui.NewSignal(true)
		pinnedB := ui.NewSignal(true)
		active := ui.NewSignal("stage")
		items := []settings.SubNavItem{{ID: "stage", Label: "Stage"}}

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(16)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
					standaloneEl = settings.PinnedStage(pinnedA, settings.PinnedStageOptions{
						Title:      prop.Str("Standalone"),
						FillHeight: true,
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(64))
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(80))
					})
				})
				ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
					cardEl = settings.SubNavLayout(active, items, settings.SubNavOptions{
						Label:           prop.Str("Sections"),
						Orientation:     settings.SubNavHorizontal,
						Style:           settings.SubNavStyleCard,
						FillHeight:      true,
						PanelOwnsScroll: true,
					}, func(string) {
						settings.PinnedStage(pinnedB, settings.PinnedStageOptions{
							Title:      prop.Str("In card"),
							FillHeight: true,
						}, func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(64))
						}, func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(80))
						})
					})
				})
			})
		}, testkit.WithSize(900, 640), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		h.SettleFrames(3)
		standaloneH := standaloneEl.LayoutBounds().H
		cardH := cardEl.LayoutBounds().H
		// Parent inner height = 640 - 32 = 608 DIP.
		if standaloneH < 600 {
			t.Fatalf("standalone PinnedStage FillHeight regressed: H=%.1f, want ~608", standaloneH)
		}
		if cardH >= 420 {
			t.Fatalf("in-card PinnedStage failed to hug short content: H=%.1f, want <420", cardH)
		}
	})
}

func TestCardSubNavAutoPreservesFocusAndLocalStateAcrossResize(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "general", Label: "General"},
		{ID: "advanced", Label: "Advanced"},
	}
	active := ui.NewSignal("general")
	width := ui.NewSignal[float32](600)
	mounts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(func() s.Length { return s.Px(width.Get()) }),
			s.Height(420),
			s.Padding(16),
		).Children(func() {
			settings.SubNavLayout(active, items, settings.SubNavOptions{
				Label:      prop.Str("Sections"),
				Style:      settings.SubNavStyleCard,
				FillHeight: true,
			}, func(id string) {
				mounts++
				ui.Box().Style(s.Width(s.Fill), s.Height(60)).Children(func() {
					ui.Text("body:" + id)
				})
			})
		})
	}, testkit.WithSize(1000, 460), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	h.SettleFrames(2)
	tab0, ok := h.AccessByRole(ui.RoleTab, "General")
	if !ok {
		t.Fatal("missing General tab")
	}
	h.ClickAt(ui.Point{X: tab0.Bounds.X + tab0.Bounds.W/2, Y: tab0.Bounds.Y + tab0.Bounds.H/2})
	h.Frame()
	if mounts != 1 {
		t.Fatalf("expected initial mount count 1, got %d", mounts)
	}

	// Cross 720 DIP breakpoint wide and back narrow: card keeps mounted local state and tab focus.
	width.Set(920)
	h.SettleFrames(2)
	tabWide, ok := h.AccessByRole(ui.RoleTab, "General")
	if !ok || !tabWide.Focused {
		t.Fatalf("General tab lost focus across resize to wide: ok=%v focused=%v", ok, tabWide.Focused)
	}
	if mounts != 1 {
		t.Fatalf("panel local state unmounted across resize to wide: mounts=%d", mounts)
	}

	width.Set(600)
	h.SettleFrames(2)
	tabNarrow, ok := h.AccessByRole(ui.RoleTab, "General")
	if !ok || !tabNarrow.Focused {
		t.Fatalf("General tab lost focus across resize back to narrow: ok=%v focused=%v", ok, tabNarrow.Focused)
	}
	if mounts != 1 {
		t.Fatalf("panel local state unmounted across resize back to narrow: mounts=%d", mounts)
	}
}

func TestCardSelectionUsesFinalHostState(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		for _, final := range []string{"A", "B", "C"} {
			active := ui.NewSignal("A")
			ready := false
			mounts := 0
			h := testkit.New(t, func() {
				items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}, {ID: "C", Label: "C"}}
				settings.SubNavLayout(active, items, settings.SubNavOptions{
					Style: style,
					OnChange: func(string) {
						active.Set(final)
						ready = true
						ui.Flush()
					},
				}, func(id string) {
					mounts++
					if id != active.Peek() || id != "A" && !ready {
						t.Errorf("built %s before decision, host=%s", id, active.Peek())
					}
					ui.Text("Body " + id)
				})
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			h.SettleFrames(2)
			clickNode(t, h, ui.RoleTab, "B")
			h.SettleFrames(3)
			if final == "A" && mounts != 1 {
				t.Errorf("rejected change remounted body %d times", mounts)
			}
			if !ready || !h.HasText("Body "+final) || !h.MustAccessByRole(ui.RoleTab, final).Selected {
				t.Errorf("final %s: %v", final, h.Texts())
			}
		}
	}
}

func TestCardFallbackKeepsScroll(t *testing.T) {
	active := ui.NewSignal("missing")
	h := testkit.New(t, func() {
		settings.SubNavLayout(active, []settings.SubNavItem{{ID: "A", Label: "A"}}, settings.SubNavOptions{Style: settings.SubNavStyleCard, ViewportHeight: 260}, func(string) {
			ui.Box().Label("Long").Style(s.Height(800), s.Width(s.Fill))
		})
	}, testkit.WithSize(480, 400), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	h.Scroll(ui.Point{X: 200, Y: 150}, 0, 100)
	h.SettleFrames(3)
	y := h.MustFind("Long").Y
	clickNode(t, h, ui.RoleTab, "A")
	h.SettleFrames(3)
	if active.Peek() != "A" || y >= 0 || h.MustFind("Long").Y != y {
		t.Fatalf("fallback Y=%g -> %g", y, h.MustFind("Long").Y)
	}
}

func TestCardStageFixedViewportSettles(t *testing.T) {
	mounts := 0
	h := testkit.New(t, func() {
		settings.SubNavLayout(nil, []settings.SubNavItem{{ID: "A", Label: "A"}}, settings.SubNavOptions{Style: settings.SubNavStyleCard, PanelOwnsScroll: true, FillHeight: true}, func(string) {
			settings.PinnedStage(ui.NewSignal(true), settings.PinnedStageOptions{Title: prop.Str("Preview"), ViewportHeight: 320, Gap: 4}, func() { ui.Box().Style(s.Height(80)) }, func() { mounts++; ui.Box().Style(s.Height(150)) })
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SettleFrames(12)
	if mounts != 1 || h.FrameRequested() {
		t.Fatalf("mounts=%d pending=%v", mounts, h.FrameRequested())
	}
}

func TestCardQuickResizeClamp(t *testing.T) {
	var card ui.Element
	h := testkit.New(t, func() {
		card = settings.SubNavLayout(nil, []settings.SubNavItem{{ID: "A", Label: "A"}}, settings.SubNavOptions{Style: settings.SubNavStyleCard, FillHeight: true}, func(string) { ui.Box().Style(s.Height(900)) })
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	h.SettleFrames(5)
	want := card.LayoutBounds().H
	for _, height := range []float32{180, 480, 210, 500} {
		h.Resize(640, height)
		h.Frame()
	}
	h.SettleFrames(5)
	if card.LayoutBounds().H != want || h.FrameRequested() {
		t.Fatalf("height=%g want %g", card.LayoutBounds().H, want)
	}
}

func TestCardStageDeferredInsets(t *testing.T) {
	for _, tc := range []struct {
		name            string
		panelOwnsScroll bool
		wantX           float32
	}{
		{"stage scroll", true, 21},
		{"panel scroll", false, 41},
	} {
		for _, deferred := range []bool{false, true} {
			name := tc.name + "/direct"
			if deferred {
				name = tc.name + "/deferred"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(false)
				var card, stage, child ui.Element
				mounts := 0
				h := testkit.New(t, func() {
					card = settings.SubNavLayout(nil, []settings.SubNavItem{{ID: "A", Label: "A"}}, settings.SubNavOptions{
						Style: settings.SubNavStyleCard, PanelOwnsScroll: tc.panelOwnsScroll, FillHeight: true,
					}, func(string) {
						mount := func() {
							stage = settings.PinnedStage(nil, settings.PinnedStageOptions{FillHeight: true}, func() {
								ui.Text("Preview")
							}, func() {
								mounts++
								child = ui.Text("Child")
							})
						}
						if deferred {
							ui.Show(open, mount)
						} else {
							mount()
						}
					})
				}, testkit.WithSize(600, 500), testkit.WithReduceMotion(true))
				if deferred {
					h.Frame()
					open.Set(true)
				}
				h.Frame()
				check := func() {
					t.Helper()
					body, outer := child.LayoutBounds(), stage.LayoutBounds()
					x := body.X - card.LayoutBounds().X
					left := body.X - outer.X
					bottom := outer.Y + outer.H - body.Y - body.H
					if x != tc.wantX || left != 20 || bottom != 20 {
						t.Errorf("child x=%g, left=%g, bottom=%g, want %g, 20, 20", x, left, bottom, tc.wantX)
					}
				}
				check()
				h.SettleFrames(5)
				check()
				if mounts != 1 || h.FrameRequested() {
					t.Fatalf("mounts=%d pending=%v", mounts, h.FrameRequested())
				}
			})
		}
	}
}
