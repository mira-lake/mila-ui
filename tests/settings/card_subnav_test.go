package settings_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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
				active := "sidebar"
				changes := 0
				app := theme.NewAppearance(theme.AppearanceOptions{
					Mode:   m.mode,
					Radius: r.style,
				})
				var tok theme.Tokens

				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					tok = theme.TokensOf(c)
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
						settings.SubNavLayout(c.Key("sub"), &active, items, settings.SubNavOptions{
							Label:       "Interface sections",
							Orientation: settings.SubNavHorizontal,
							Style:       settings.SubNavStyleCard,
							FillHeight:  true,
							OnChange: func(string) {
								changes++
							},
						}, func(id string) {
							ui.Text(c, "body:"+id).FontSize(tok.Typography.Body).TextColor(tok.Text.Primary)
						})
					})
				}, 640, 420)

				tt.Frame()

				// All 5 tabs stay on a single horizontal strip (overflow scrolls,
				// never wrapping into broken multi-row stacks even at 640 DIP).
				t0, ok0 := tt.AccessByRole(ui.RoleTab, "Sidebar & Worktree")
				t1, ok1 := tt.AccessByRole(ui.RoleTab, "Conversation & Input")
				if !ok0 || !ok1 {
					t.Fatalf("missing tabs: ok0=%v ok1=%v", ok0, ok1)
				}
				for _, item := range items {
					ti, ok := tt.AccessByRole(ui.RoleTab, item.Label)
					if !ok {
						t.Fatalf("missing tab %q", item.Label)
					}
					if ti.Bounds.Y != t0.Bounds.Y {
						t.Fatalf("card subnav tab %q wrapped onto another row: y=%v want %v", item.Label, ti.Bounds.Y, t0.Bounds.Y)
					}
				}

				// Click Conversation & Input: updates activeID and fires OnChange once.
				tt.ClickAt(t1.Bounds.X+t1.Bounds.W/2, t1.Bounds.Y+t1.Bounds.H/2)
				tt.Frame()
				if active != "conversation" || changes != 1 {
					t.Fatalf("after click: active=%q changes=%d, want conversation/1", active, changes)
				}

				// Re-clicking the active tab must not fire a duplicate OnChange.
				t1, _ = tt.AccessByRole(ui.RoleTab, "Conversation & Input")
				tt.ClickAt(t1.Bounds.X+t1.Bounds.W/2, t1.Bounds.Y+t1.Bounds.H/2)
				tt.Frame()
				if changes != 1 {
					t.Fatalf("re-clicking active tab fired OnChange: changes=%d", changes)
				}

				// Advance time past plucked string decay and confirm zero idle frames.
				for step := 0; step < 30; step++ {
					tt.Advance(60 * time.Millisecond)
					tt.Frame()
				}
				if tt.FramePending() {
					t.Fatalf("card subnav kept scheduling idle frames after plucked string settled")
				}

				// Verify card hugs short content tightly (canvas shows below the card)
				// while the card body itself paints the theme-correct sheet color.
				panel, okPanel := tt.AccessByRole(ui.RoleRegion, "Conversation & Input")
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
				img := tt.Image()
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
	active := "short"
	var scroll ui.ScrollState
	var cardBounds ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensOf(c)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Gap(12).Children(func() {
			ui.Box(c.Key("head")).FillWidth().Height(48).Shrink(0).Label("Header")
			card := settings.SubNavLayout(c.Key("sub"), &active, items, settings.SubNavOptions{
				Label:       "Sections",
				Orientation: settings.SubNavHorizontal,
				Style:       settings.SubNavStyleCard,
				FillHeight:  true,
				Scroll:      &scroll,
			}, func(id string) {
				if id == "short" {
					ui.Box(c.Key("short-body")).FillWidth().Height(80).Label("Short body")
					return
				}
				ui.Column(c.Key("tall-body")).FillWidth().Gap(8).Children(func() {
					for i := range 16 {
						ui.Box(c.Key(i)).FillWidth().Height(44).Label("Tall item")
					}
				})
			})
			cardBounds = card.LayoutBounds()
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Short tab: card hugs content tightly well above the 460 DIP viewport floor,
	// with zero scrollable overflow.
	tt.Frame()
	tt.Frame()
	if cardBounds.H <= 100 || cardBounds.H >= 220 {
		t.Fatalf("short card height = %.1f, want compact content height in (100, 220)", cardBounds.H)
	}
	if scroll.MaxY != 0 {
		t.Fatalf("short card unexpectedly scrollable: MaxY=%.1f", scroll.MaxY)
	}

	// Switch to Tall tab: card caps cleanly at remaining viewport height
	// (480 - 20 top - 20 bottom - 48 header - 12 gap = 380 DIP), keeps tab strip
	// pinned, and scrolls internally.
	tallTab, ok := tt.AccessByRole(ui.RoleTab, "Tall Tab")
	if !ok {
		t.Fatal("missing Tall Tab")
	}
	tt.ClickAt(tallTab.Bounds.X+tallTab.Bounds.W/2, tallTab.Bounds.Y+tallTab.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	const wantCappedH float32 = 380
	if cardBounds.H < wantCappedH-2 || cardBounds.H > wantCappedH+2 {
		t.Fatalf("tall card height = %.1f, want capped ~%.1f", cardBounds.H, wantCappedH)
	}
	if scroll.MaxY <= 100 {
		t.Fatalf("tall card did not enable internal scroll: MaxY=%.1f", scroll.MaxY)
	}

	tabBefore, _ := tt.AccessByRole(ui.RoleTab, "Tall Tab")
	tt.Wheel(cardBounds.X+cardBounds.W/2, cardBounds.Y+cardBounds.H/2, 0, 180)
	tt.Frame()
	if scroll.Y <= 0 {
		t.Fatalf("wheel scroll did not advance tall card scroll: Y=%.1f", scroll.Y)
	}
	tabAfter, _ := tt.AccessByRole(ui.RoleTab, "Tall Tab")
	if tabAfter.Bounds.Y != tabBefore.Bounds.Y {
		t.Fatalf("tab strip moved on scroll: %.1f -> %.1f", tabBefore.Bounds.Y, tabAfter.Bounds.Y)
	}
}

func TestCardSubNavPinnedStageFitAndClamp(t *testing.T) {
	items := []settings.SubNavItem{
		{ID: "stage", Label: "Stage Tab"},
	}
	active := "stage"
	pinned := true
	var stageScroll ui.ScrollState
	var cardBounds ui.Rect
	var scrollBounds ui.Rect
	winH := float32(820)
	rowCount := 3

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		tok := theme.TokensOf(c)
		ui.Column(c).FillWidth().Height(winH).Background(tok.Surface.Canvas).Padding(20).Gap(12).Children(func() {
			ui.Box(c.Key("head")).FillWidth().Height(48).Shrink(0)
			card := settings.SubNavLayout(c.Key("sub"), &active, items, settings.SubNavOptions{
				Label:           "Sections",
				Orientation:     settings.SubNavHorizontal,
				Style:           settings.SubNavStyleCard,
				FillHeight:      true,
				PanelOwnsScroll: true,
			}, func(string) {
				settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
					Title:      "Preview",
					FillHeight: true,
					Scroll:     &stageScroll,
				}, func() {
					ui.Box(c.Key("preview")).FillWidth().Height(80).Label("Stage preview")
				}, func() {
					for i := range rowCount {
						ui.Box(c.Key(i)).FillWidth().Height(48).Label("Stage row")
					}
				})
			})
			cardBounds = card.LayoutBounds()
			scrollBounds = stageScroll.Bounds(c)
		})
	}, 720, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Tall window + 3 short rows: card hugs preview + 3 rows cleanly (well under 720 DIP).
	tt.Frame()
	tt.Frame()
	if cardBounds.H >= 520 {
		t.Fatalf("short PinnedStage card stretched unexpectedly: H=%.1f", cardBounds.H)
	}
	if stageScroll.MaxY != 0 {
		t.Fatalf("short PinnedStage unexpectedly scrollable: MaxY=%.1f", stageScroll.MaxY)
	}

	// Many rows + shorter viewport: card caps cleanly at remaining height (520 - 100 = 420)
	// and PinnedStage scrolls internally while keeping preview + tab strip pinned.
	winH = 520
	rowCount = 14
	tt.Frame()
	tt.Frame()
	if cardBounds.H < 418 || cardBounds.H > 422 {
		t.Fatalf("tall PinnedStage card height = %.1f, want capped ~420", cardBounds.H)
	}
	if stageScroll.MaxY <= 100 {
		t.Fatalf("tall PinnedStage did not scroll: MaxY=%.1f", stageScroll.MaxY)
	}
	tabBefore, _ := tt.AccessByRole(ui.RoleTab, "Stage Tab")
	prevBefore, _ := tt.Find("Stage preview")
	// Inside SubNavStyleCard, PinnedStage keeps 20 DIP content inset while its
	// scroll viewport spans full card width so the scrollbar sits flush on the
	// card border clear of trailing controls (no negative overflow either).
	rightDelta := math.Abs(float64((cardBounds.X + cardBounds.W) - (scrollBounds.X + scrollBounds.W)))
	if scrollBounds.W <= 0 || rightDelta > 3 {
		t.Fatalf("PinnedStage scroll not flush with card right edge: card=%+v scroll=%+v delta=%.1f", cardBounds, scrollBounds, rightDelta)
	}
	if prevBefore.X-cardBounds.X < 18 || (cardBounds.X+cardBounds.W)-(prevBefore.X+prevBefore.W) < 18 {
		t.Fatalf("PinnedStage preview not inset inside card: card=%+v preview=%+v", cardBounds, prevBefore)
	}
	tt.Wheel(cardBounds.X+cardBounds.W/2, cardBounds.Y+cardBounds.H-40, 0, 180)
	tt.Frame()
	if stageScroll.Y <= 0 {
		t.Fatalf("wheel scroll did not move PinnedStage body: Y=%.1f", stageScroll.Y)
	}
	tabAfter, _ := tt.AccessByRole(ui.RoleTab, "Stage Tab")
	prevAfter, _ := tt.Find("Stage preview")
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
			active := "stage"
			pinned := true
			var scroll ui.ScrollState

			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(16).Children(func() {
					settings.SubNavLayout(c.Key("sub"), &active, items, settings.SubNavOptions{
						Label:           "Sections",
						Orientation:     settings.SubNavHorizontal,
						Style:           settings.SubNavStyleCard,
						FillHeight:      true,
						PanelOwnsScroll: true,
					}, func(string) {
						settings.PinnedStage(c.Key("stage"), &pinned, settings.PinnedStageOptions{
							Title:      "Preview",
							FillHeight: true,
							Gap:        tc.gap,
							Scroll:     &scroll,
						}, func() {
							ui.Box(c.Key("prev")).FillWidth().Height(80).Label("Preview body")
						}, func() {
							ui.Box(c.Key("body")).FillWidth().Height(tc.bodyH).Label("Short body")
						})
					})
				})
			}, 640, int(tc.winH), ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			for range 8 {
				tt.Frame()
			}
			if tt.FramePending() {
				t.Fatalf("%s: PinnedStage inside SubNavStyleCard kept requesting frames (height oscillation)", tc.name)
			}
		})
	}

	// 2. Standalone PinnedStage with FillHeight: true preserves full-height parent
	// fill semantics, whereas the same short body inside SubNavStyleCard hugs content.
	t.Run("standalone_fills_parent_while_card_hugs", func(t *testing.T) {
		var standaloneH, cardH float32
		pinnedA, pinnedB := true, true
		active := "stage"
		items := []settings.SubNavItem{{ID: "stage", Label: "Stage"}}

		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Row(c).Fill().Gap(16).Padding(16).Children(func() {
				ui.Column(c.Key("left")).Grow(1).FillHeight().Children(func() {
					el := settings.PinnedStage(c.Key("standalone"), &pinnedA, settings.PinnedStageOptions{
						Title:      "Standalone",
						FillHeight: true,
					}, func() {
						ui.Box(c).FillWidth().Height(64)
					}, func() {
						ui.Box(c).FillWidth().Height(80)
					})
					standaloneH = el.LayoutBounds().H
				})
				ui.Column(c.Key("right")).Grow(1).FillHeight().Children(func() {
					el := settings.SubNavLayout(c.Key("card"), &active, items, settings.SubNavOptions{
						Label:           "Sections",
						Orientation:     settings.SubNavHorizontal,
						Style:           settings.SubNavStyleCard,
						FillHeight:      true,
						PanelOwnsScroll: true,
					}, func(string) {
						settings.PinnedStage(c.Key("in-card"), &pinnedB, settings.PinnedStageOptions{
							Title:      "In card",
							FillHeight: true,
						}, func() {
							ui.Box(c).FillWidth().Height(64)
						}, func() {
							ui.Box(c).FillWidth().Height(80)
						})
					})
					cardH = el.LayoutBounds().H
				})
			})
		}, 900, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		tt.Frame()
		tt.Frame()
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
	type localState struct {
		token int
	}
	items := []settings.SubNavItem{
		{ID: "general", Label: "General"},
		{ID: "advanced", Label: "Advanced"},
	}
	active := "general"
	width := float32(600)
	nextToken := 0
	seenToken := 0

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(width).Height(420).Padding(16).Children(func() {
			settings.SubNavLayout(c.Key("auto-card"), &active, items, settings.SubNavOptions{
				Label:      "Sections",
				Style:      settings.SubNavStyleCard,
				FillHeight: true,
			}, func(id string) {
				box := ui.Box(c.Key("panel-state")).FillWidth().Height(60)
				st := ui.Local(box, "probe", func() localState {
					nextToken++
					return localState{token: nextToken}
				})
				seenToken = st.token
				box.Children(func() {
					ui.Text(c, "body:"+id)
				})
			})
		})
	}, 1000, 460, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	tt.Frame()
	tab0, ok := tt.AccessByRole(ui.RoleTab, "General")
	if !ok {
		t.Fatal("missing General tab")
	}
	tt.ClickAt(tab0.Bounds.X+tab0.Bounds.W/2, tab0.Bounds.Y+tab0.Bounds.H/2)
	tt.Frame()
	if seenToken != 1 {
		t.Fatalf("expected initial local token 1, got %d", seenToken)
	}

	// Cross 720 DIP breakpoint wide and back narrow: card keeps mounted local state and tab focus.
	width = 920
	tt.Frame()
	tt.Frame()
	tabWide, ok := tt.AccessByRole(ui.RoleTab, "General")
	if !ok || !tabWide.Focused {
		t.Fatalf("General tab lost focus across resize to wide: ok=%v focused=%v", ok, tabWide.Focused)
	}
	if seenToken != 1 || nextToken != 1 {
		t.Fatalf("panel local state unmounted across resize to wide: seen=%d mounts=%d", seenToken, nextToken)
	}

	width = 600
	tt.Frame()
	tt.Frame()
	tabNarrow, ok := tt.AccessByRole(ui.RoleTab, "General")
	if !ok || !tabNarrow.Focused {
		t.Fatalf("General tab lost focus across resize back to narrow: ok=%v focused=%v", ok, tabNarrow.Focused)
	}
	if seenToken != 1 || nextToken != 1 {
		t.Fatalf("panel local state unmounted across resize back to narrow: seen=%d mounts=%d", seenToken, nextToken)
	}
}
