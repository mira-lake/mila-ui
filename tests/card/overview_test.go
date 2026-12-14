package card_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSummaryStripIndependentInspectionAndRetainedDetails(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("original")
	pinned := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Resources"), OverviewStyle: card.OverviewStrip,
				Overview: func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).OnKey(func(ev ui.KeyEvent) bool {
						if ev.Mods == 0 && ev.Key == ui.KeyEscape && pinned.Peek() != "" {
							pinned.Set("")
							return true
						}
						return false
					}).Children(func() {
						ui.Row().Style(s.Gap(6)).Children(func() {
							var docsBtn, cacheBtn ui.Element
							docsBtn = ui.Button("Documents, 4.0 GB").OnClick(func() {
								pinned.Set("Documents · 40.0%")
								docsBtn.Focus()
							})
							cacheBtn = ui.Button("Cache, 2.0 GB").OnClick(func() {
								pinned.Set("Cache · 20.0%")
								cacheBtn.Focus()
							})
						})
						ui.Text(pinned.Get)
					})
				},
			}, func() { ui.TextInput(draft).Label("Notes") })
		})
	}, testkit.WithSize(400, 450))
	tt := h.Tester
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 390, Y: 440})
	tt.Advance(time.Second)
	if open.Peek() || tt.HasText("Notes") || !tt.HasText("Documents · 40.0%") {
		t.Fatal("strip inspection folded the card or failed to pin its reading")
	}
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !open.Peek() || !tt.HasText("Notes") || !tt.HasText("Documents · 40.0%") {
		t.Fatal("opening details discarded the summary inspection")
	}
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() || !tt.Focused("Resources") || tt.HasText("Notes") {
		t.Fatal("detail Escape did not fold and restore header focus")
	}
	if err := tt.Click("Cache, 2.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Cache, 2.0 GB") {
		t.Fatal("summary Escape crossed its own scope")
	}
	if err := tt.Click("Resources"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft.Peek() != "original" {
		t.Fatal("folding replaced the retained editor's undo history")
	}
}

func TestSummaryStripHoverBoundariesAndReducedMotion(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		for _, width := range []float32{240, 420} {
			t.Run(fmt.Sprintf("dark=%t/width=%.0f", dark, width), func(t *testing.T) {
				open := ui.NewSignal(false)
				selected := ui.NewSignal(false)
				var stripEl ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
						card.ExpandableCard(open, card.ExpandableCardOptions{
							Title: prop.Str("Panel"), Description: prop.Str("Current resources"), OverviewStyle: card.OverviewStrip,
							Overview: func() {
								e := ui.ToggleBase(selected).Label("Inspect").Style(
									s.Width(s.Fill),
									s.Height(24),
									s.Hover(s.Background(s.Palette.SurfaceHover)),
								).Children(func() { ui.Text("Inspect") })
								stripEl = e
							},
						}, func() { ui.Text("Details") })
					})
				}, testkit.WithSize(width, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.Advance(time.Second)
				tt.Frame()
				strip := stripEl.Bounds()
				header, ok := tt.Find("Panel")
				if !ok || strip.X < 16 || strip.X+strip.W > width-16 || strip.Y < header.Y+header.H {
					t.Fatalf("strip overlaps header or escapes host: header=%+v strip=%+v", header, strip)
				}
				pixel := func(x, y float32) [4]uint32 {
					r, g, b, a := tt.Image().At(int(x), int(y)).RGBA()
					return [4]uint32{r, g, b, a}
				}
				hx, hy, sx, sy := header.X+4, header.Y+header.H/2, strip.X+4, strip.Y+strip.H-2
				headerIdle, stripIdle := pixel(hx, hy), pixel(sx, sy)
				tt.MoveTo(ui.Point{X: header.X + header.W/2, Y: hy})
				tt.Advance(time.Second)
				if pixel(hx, hy) == headerIdle || pixel(sx, sy) != stripIdle {
					t.Fatal("header hover failed or painted the independent strip")
				}
				tt.MoveTo(ui.Point{X: strip.X + strip.W/2, Y: sy})
				tt.Advance(time.Second)
				if pixel(hx, hy) != headerIdle || pixel(sx, sy) == stripIdle {
					t.Fatal("strip hover painted the header or lost its own feedback")
				}
				if err := tt.Click("Inspect"); err != nil {
					t.Fatal(err)
				}
				if open.Peek() || !selected.Peek() {
					t.Fatal("strip click also toggled disclosure")
				}
				tt.Key(0, ui.KeySpace)
				if open.Peek() || selected.Peek() {
					t.Fatal("strip lost independent native keyboard input")
				}
				if err := tt.Click("Panel"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if !open.Peek() || !tt.HasText("Details") || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatal("reduced-motion disclosure failed to settle")
				}
			})
		}
	}
}

func TestExpandableCardCallerOwnedDisclosureAcrossSessionAndLocation(t *testing.T) {
	bySession := map[string]*ui.Signal[bool]{
		"first":  ui.NewSignal(true),
		"second": ui.NewSignal(true),
	}
	type dest struct {
		session  string
		location string
		visible  bool
	}
	destSig := ui.NewSignal(dest{session: "first", location: "sidebar", visible: true})
	h := testkit.New(t, func() {
		ui.DynamicOn(destSig.Get, func(d dest) {
			if !d.visible {
				ui.Text("Another destination")
				return
			}
			card.ExpandableCard(bySession[d.session], card.ExpandableCardOptions{Title: prop.Str("Details")}, func() {
				ui.Text(d.session)
			})
		})
	}, testkit.WithSize(400, 300))
	tt := h.Tester
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	destSig.Set(dest{session: "second", location: "sidebar", visible: true})
	tt.Frame()
	if !bySession["second"].Peek() || !tt.HasText("second") {
		t.Fatal("one session's preference leaked into another")
	}
	destSig.Set(dest{session: "second", location: "sidebar", visible: false})
	tt.Frame()
	destSig.Set(dest{session: "first", location: "inspector", visible: true})
	tt.Frame()
	tt.Advance(time.Second)
	if bySession["first"].Peek() || tt.HasText("first") {
		t.Fatal("remounting the same session at another location reset its disclosure")
	}
}

func TestSummaryStripCallerFoldRestoresFocus(t *testing.T) {
	open := ui.NewSignal(true)
	selected := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	draft := ui.NewSignal("original")
	h := testkit.New(t, func() {
		ui.Button("Outside")
		ui.Show(mounted.Get, func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Resources"), OverviewStyle: card.OverviewStrip,
				Overview: func() { ui.Checkbox(selected, "Inspect") },
			}, func() { ui.TextInput(draft).Label("Notes") })
		})
	}, testkit.WithSize(400, 450))
	tt := h.Tester

	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	open.Set(false)
	tt.Frame()
	_, detailsAccessible := tt.AccessNamed("Notes")
	if !tt.Focused("Resources") || detailsAccessible {
		t.Fatalf("caller fold: header focused=%t, details accessible=%t", tt.Focused("Resources"), detailsAccessible)
	}
	tt.Advance(time.Second)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if !open.Peek() || !tt.HasText("Notes") {
		t.Fatal("focused disclosure could not reopen the details")
	}
	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	open.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.Focused("Inspect") {
		t.Fatal("folding stole focus from the always-visible summary")
	}

	mounted.Set(false)
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	mounted.Set(true)
	tt.Frame()
	if !tt.Focused("Outside") || tt.HasText("Notes") {
		t.Fatal("a remounted folded card stole focus or showed details")
	}
}

func TestSummaryStripWithoutDetailsDoesNotConsumeEscape(t *testing.T) {
	open := ui.NewSignal(true)
	selected := ui.NewSignal(false)
	escapes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		card.ExpandableCard(open, card.ExpandableCardOptions{
			Title: prop.Str("Resources"), OverviewStyle: card.OverviewStrip,
			Overview: func() { ui.Checkbox(selected, "Inspect") },
		}, nil)
	}, testkit.WithSize(400, 450))
	tt := h.Tester

	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if !open.Peek() || escapes != 1 || !tt.Focused("Inspect") {
		t.Fatalf("static summary took Escape: open=%t escapes=%d focused=%t", open.Peek(), escapes, tt.Focused("Inspect"))
	}
}

func TestSummaryStripDisclosureKeepsVisibleKeyboardFocus(t *testing.T) {
	open := ui.NewSignal(false)
	palette := *theme.Theme(false)
	palette.Focus = s.Hex("#ff00ff")
	h := testkit.New(t, func() {
		ui.Current().SetTheme(&palette)
		card.ExpandableCard(open, card.ExpandableCardOptions{
			Title: prop.Str("Resources"), OverviewStyle: card.OverviewStrip,
			Overview: func() { ui.Text("Usage") },
		}, func() { ui.Text("Details") })
	}, testkit.WithSize(320, 240), testkit.WithoutTheme())
	tt := h.Tester

	tt.Key(0, ui.KeyTab)
	disclosure, ok := tt.AccessByRole(ui.RoleDisclosure, "Resources")
	if !ok || !disclosure.Focused {
		t.Fatal("Tab did not focus the disclosure")
	}
	ring := tt.Image()
	x := int(disclosure.Bounds.X + disclosure.Bounds.W/2)
	top := int(disclosure.Bounds.Y)
	for y := top; y < top+8; y++ {
		r, g, b, _ := ring.At(x, y).RGBA()
		if r == 0xffff && g == 0 && b == 0xffff {
			return
		}
	}
	t.Fatal("card clip removed the upper edge of the native focus ring")
}
