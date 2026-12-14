package card_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFlatHeaderRevealedActionKeepsLayoutAndIndependentKeyboardIntent(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		card.ExpandableCard(open, card.ExpandableCardOptions{
			Title: prop.Str("Changes"), Flat: true, LeadingDisclosure: true, RevealActions: true,
			Actions: func() { button.Button("Search", button.Options{}).OnClick(func() { calls++ }) },
		}, func() { ui.Text("Files") }).Style(s.Width(300))
	}, testkit.WithSize(360, 160))
	tt := h.Tester
	action, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("hidden action lost keyboard/accessibility identity")
	}
	before := action.Bounds
	tt.MoveTo(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2})
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	action, _ = tt.AccessByRole(ui.RoleButton, "Search")
	if calls != 1 || open.Peek() || before != action.Bounds {
		t.Fatal("revealing an action moved its slot or toggled disclosure")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.MoveTo(ui.Point{X: 350, Y: 150})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || open.Peek() {
		t.Fatal("keyboard could not activate the revealed action independently")
	}
}

func TestRevealActionsKeyboardReachableWithoutDisclosureAndDisabledSafe(t *testing.T) {
	disabled := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Button("Before")
			ui.Column().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
				card.ExpandableCard(nil, card.ExpandableCardOptions{
					Title: prop.Str("Artifacts"), Flat: true, RevealActions: true,
					Actions: func() {
						button.Button("Filter", button.Options{}).OnClick(func() { calls++ })
					},
				}, nil).Style(s.Width(300))
			})
			ui.Button("After")
		})
	}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
	tt := h.Tester

	actionPixels := func() ([]byte, ui.Rect) {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleButton, "Filter")
		if !ok {
			t.Fatal("missing revealed action button")
		}
		b := node.Bounds
		img := tt.Image()
		var pix []byte
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
		}
		return pix, b
	}

	restPix, restBounds := actionPixels()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("resting non-disclosable card left frames pending")
	}

	// Direct unhovered pointer press on the concealed action slot must NOT activate it.
	pt := ui.Point{X: restBounds.X + restBounds.W/2, Y: restBounds.Y + restBounds.H/2}
	tt.Press(pt, 0)
	tt.Release(pt)
	if calls != 0 {
		t.Fatalf("direct unhovered press activated concealed card action: calls=%d", calls)
	}
	tt.MoveTo(ui.Point{X: 350, Y: 170})

	// Tab enters the non-disclosable card's hidden action directly and reveals it.
	tt.Key(0, ui.KeyTab) // Before
	tt.Key(0, ui.KeyTab) // Filter
	if !tt.Focused("Filter") {
		t.Fatal("Tab skipped resting revealed action on non-disclosable card")
	}
	focusedPix, focusedBounds := actionPixels()
	if bytes.Equal(restPix, focusedPix) || focusedBounds != restBounds || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("focused revealed action did not become visible without layout shift under ReduceMotion: bounds %+v -> %+v req=%v timers=%d",
			restBounds, focusedBounds, tt.FrameRequested(), tt.Timers())
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("Enter did not activate focused action: calls=%d", calls)
	}

	// Tabbing away restores resting opacity; Shift+Tab re-enters cleanly.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave revealed action")
	}
	afterPix, _ := actionPixels()
	if !bytes.Equal(restPix, afterPix) {
		t.Fatal("action did not return to resting hidden appearance")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Filter") {
		t.Fatal("Shift+Tab skipped revealed action")
	}
	tt.Key(0, ui.KeyTab)

	// Disabled ancestor suppresses hover reveal cleanly.
	disabled.Set(true)
	tt.Frame()
	disabledRest, _ := actionPixels()
	tt.MoveTo(pt)
	tt.Advance(200 * time.Millisecond)
	disabledHovered, _ := actionPixels()
	if !bytes.Equal(disabledRest, disabledHovered) || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("hovering a disabled card revealed its hidden actions")
	}
}
