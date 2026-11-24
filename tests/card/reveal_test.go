package card_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
)

func TestFlatHeaderRevealedActionKeepsLayoutAndIndependentKeyboardIntent(t *testing.T) {
	open, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		card.ExpandableCard(c, &open, card.ExpandableCardOptions{
			Title: "Changes", Flat: true, LeadingDisclosure: true, RevealActions: true,
			Actions: func() { button.Button(c, "Search", button.Options{}).OnClick(func() { calls++ }) },
		}, func() { ui.Text(c, "Files") }).Width(300)
	}, 360, 160)
	action, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("hidden action lost keyboard/accessibility identity")
	}
	before := action.Bounds
	tt.Move(before.X+before.W/2, before.Y+before.H/2)
	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	action, _ = tt.AccessByRole(ui.RoleButton, "Search")
	if calls != 1 || open || before != action.Bounds {
		t.Fatal("revealing an action moved its slot or toggled disclosure")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Move(350, 150)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if calls != 2 || open {
		t.Fatal("keyboard could not activate the revealed action independently")
	}
}

func TestRevealActionsKeyboardReachableWithoutDisclosureAndDisabledSafe(t *testing.T) {
	disabled := false
	calls := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			ui.Button(c, "Before")
			ui.Column(c).FillWidth().Disabled(disabled).Children(func() {
				card.ExpandableCard(c, nil, card.ExpandableCardOptions{
					Title: "Artifacts", Flat: true, RevealActions: true,
					Actions: func() {
						button.Button(c, "Filter", button.Options{Style: button.Style{ReduceMotion: true}}).OnClick(func() { calls++ })
					},
				}, nil).Width(300)
			})
			ui.Button(c, "After")
		})
	}, 360, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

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
	if tt.FramePending() {
		t.Fatal("resting non-disclosable card left frames pending")
	}

	// Direct unhovered pointer press on the concealed action slot must NOT activate it.
	cx, cy := restBounds.X+restBounds.W/2, restBounds.Y+restBounds.H/2
	tt.Press(cx, cy)
	tt.Release(cx, cy)
	if calls != 0 {
		t.Fatalf("direct unhovered press activated concealed card action: calls=%d", calls)
	}
	// Move pointer away to restore resting state before testing keyboard entry.
	tt.Move(350, 170)

	// Tab enters the non-disclosable card's hidden action directly and reveals it.
	tt.Key(0, ui.KeyTab) // Before
	tt.Key(0, ui.KeyTab) // Filter
	if !tt.Focused("Filter") {
		t.Fatal("Tab skipped resting revealed action on non-disclosable card")
	}
	focusedPix, focusedBounds := actionPixels()
	if bytes.Equal(restPix, focusedPix) || focusedBounds != restBounds || tt.FramePending() {
		t.Fatalf("focused revealed action did not become visible without layout shift under ReduceMotion: bounds %+v -> %+v pending=%v",
			restBounds, focusedBounds, tt.FramePending())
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
	disabled = true
	tt.Frame()
	disabledRest, _ := actionPixels()
	tt.Move(restBounds.X+restBounds.W/2, restBounds.Y+restBounds.H/2)
	tt.Advance(200 * time.Millisecond)
	disabledHovered, _ := actionPixels()
	if !bytes.Equal(disabledRest, disabledHovered) || tt.FramePending() {
		t.Fatal("hovering a disabled card revealed its hidden actions")
	}
}
