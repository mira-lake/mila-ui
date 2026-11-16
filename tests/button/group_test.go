package button_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToggleGroupMultipleSelectionKeyboardAndStableIdentity(t *testing.T) {
	var bold, italic, strike, underline bool
	strike = true // Disabled item with pre-existing true state must remain untouched.
	groupDisabled := false

	type changeEvent struct {
		id string
		on bool
	}
	var events []changeEvent

	items := []button.ToggleItem{
		{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: &bold},
		{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: &italic},
		{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: &strike, Disabled: true},
		{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: &underline},
		{ID: "nil-state", Label: "Readonly", Icon: icons.Code(), On: nil},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			ui.Button(c, "Before")
			c.Key("formatting")
			button.ToggleGroup(c, items, button.ToggleGroupOptions{
				Label:        "Text formatting",
				IconOnly:     true,
				Disabled:     groupDisabled,
				ReduceMotion: true,
				OnChange: func(id string, on bool) {
					switch id {
					case "bold":
						if on != bold {
							t.Errorf("callback saw %v before bold pointer updated to %v", on, bold)
						}
					case "italic":
						if on != italic {
							t.Errorf("callback saw %v before italic pointer updated to %v", on, italic)
						}
					case "underline":
						if on != underline {
							t.Errorf("callback saw %v before underline pointer updated to %v", on, underline)
						}
					}
					events = append(events, changeEvent{id: id, on: on})
				},
			})
			ui.Button(c, "After")
		})
	}, 520, 260)

	if _, ok := tt.AccessByRole(ui.RoleGroup, "Text formatting"); !ok {
		t.Fatal("missing named RoleGroup on ToggleGroup")
	}

	// Verify initial states: Bold/Italic/Underline off, disabled Strikethrough preserved on, nil-state off & disabled.
	if len(events) != 0 {
		t.Fatalf("initial render emitted OnChange: %+v", events)
	}
	for _, tc := range []struct {
		label            string
		checked, disable bool
	}{
		{"Bold", false, false},
		{"Italic", false, false},
		{"Strikethrough", true, true},
		{"Underline", false, false},
		{"Readonly", false, true},
	} {
		node, ok := tt.AccessByRole(ui.RoleToggleButton, tc.label)
		if !ok {
			t.Fatalf("missing toggle button %q", tc.label)
		}
		if node.Checked != tc.checked || node.Disabled != tc.disable {
			t.Fatalf("%s state=%+v, want checked=%v disabled=%v", tc.label, node, tc.checked, tc.disable)
		}
		if node.Bounds.W != button.Medium.Height() || node.Bounds.H != button.Medium.Height() {
			t.Fatalf("%s icon-only bounds=%+v, want %v square", tc.label, node.Bounds, button.Medium.Height())
		}
	}

	// Tab into Before, then Tab once into ToggleGroup.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatal("expected focus on Before")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Bold") {
		t.Fatal("Tab did not enter first enabled item of ToggleGroup")
	}

	// ArrowWorkspace move focus only, skipping disabled items, never mutating values.
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Italic") || bold || italic || underline || len(events) != 0 {
		t.Fatalf("KeyRight mutated state or missed Italic: bold=%v italic=%v events=%+v", bold, italic, events)
	}
	tt.Key(0, ui.KeyRight) // Skips Strikethrough (Disabled) -> Underline.
	if !tt.Focused("Underline") || len(events) != 0 {
		t.Fatal("KeyRight did not skip disabled item to Underline")
	}
	tt.Key(0, ui.KeyRight) // Skips Readonly (nil On -> Disabled) and wraps to Bold.
	if !tt.Focused("Bold") {
		t.Fatal("KeyRight did not wrap around to Bold")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Underline") {
		t.Fatal("KeyEnd did not focus last enabled item Underline")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("Bold") {
		t.Fatal("KeyHome did not focus first enabled item Bold")
	}

	// Explicit keyboard activation (Space and Enter) and pointer Click toggle multiple items independently.
	tt.Key(0, ui.KeySpace) // Bold -> true
	tt.Key(0, ui.KeyRight) // Focus Italic
	tt.Key(0, ui.KeyEnter) // Italic -> true
	if err := tt.Click("Underline"); err != nil {
		t.Fatal(err)
	}
	if !bold || !italic || !underline || !strike {
		t.Fatalf("multiple items failed to stay simultaneously active: b=%v i=%v u=%v s=%v", bold, italic, underline, strike)
	}
	wantEvents := []changeEvent{
		{id: "bold", on: true},
		{id: "italic", on: true},
		{id: "underline", on: true},
	}
	if !slices.Equal(events, wantEvents) {
		t.Fatalf("events=%+v, want %+v", events, wantEvents)
	}

	// Single Tab exits the entire group to After; Shift+Tab returns to last focused item (Underline).
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab inside ToggleGroup did not exit as a single Tab stop")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Underline") {
		t.Fatal("Shift+Tab did not return to last focused group item Underline")
	}

	// Reordering items preserves stable ID identity, focus, and pointer bindings without cross-wiring by index.
	slices.Reverse(items)
	tt.Frame()
	if !tt.Focused("Underline") || !bold || !italic || !underline || len(events) != 3 {
		t.Fatal("reordering items lost focus, mutated values, or emitted spurious change")
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	if italic || !bold || !underline || len(events) != 4 || events[3] != (changeEvent{id: "italic", on: false}) {
		t.Fatalf("click after reorder cross-wired item state: b=%v i=%v u=%v events=%+v", bold, italic, underline, events)
	}

	// External host updates (including turning all enabled items off) never fire OnChange.
	bold, italic, underline = false, false, false
	tt.Frame()
	if len(events) != 4 {
		t.Fatal("external host mutation triggered OnChange")
	}
	for _, label := range []string{"Bold", "Italic", "Underline"} {
		node, _ := tt.AccessByRole(ui.RoleToggleButton, label)
		if node.Checked {
			t.Fatalf("%s remained checked after host cleared state", label)
		}
	}

	// Clicking disabled items or a disabled group leaves caller values untouched.
	_ = tt.Click("Strikethrough")
	_ = tt.Click("Readonly")
	groupDisabled = true
	tt.Frame()
	_ = tt.Click("Bold")
	if bold || !strike || len(events) != 4 {
		t.Fatalf("disabled item or group accepted input: bold=%v strike=%v events=%+v", bold, strike, events)
	}
}

func TestToggleGroupConnectedFillSplitMotionAndReduction(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			var b, i, u bool
			reduced, hidden := false, false
			dir := ui.LeftToRight
			if rtl {
				dir = ui.RightToLeft
			}

			tt := ui.NewTester(func(c *ui.Context) {
				pal := theme.Theme(false)
				c.SetTheme(pal)
				ui.Column(c).Fill().Padding(16).Background(pal.Background).Direction(dir).Children(func() {
					ui.Column(c).Hidden(hidden).Children(func() {
						c.Key("tg")
						button.ToggleGroup(c, []button.ToggleItem{
							{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &b},
							{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &i},
							{ID: "u", Label: "Underline", Icon: icons.Underline(), On: &u},
						}, button.ToggleGroupOptions{
							Label:        "Format",
							IconOnly:     true,
							ReduceMotion: reduced,
						})
					})
				})
			}, 360, 140)

			if tt.FramePending() {
				t.Fatal("idle ToggleGroup requested animation frames on mount")
			}

			rectOf := func(label string) ui.Rect {
				t.Helper()
				n, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if !ok {
					t.Fatalf("missing %s", label)
				}
				return n.Bounds
			}
			seamLuma := func(first, second ui.Rect) float64 {
				left, right := first, second
				if left.X > right.X {
					left, right = right, left
				}
				midY := int(left.Y + left.H/2)
				startX := int(left.X + left.W)
				endX := max(startX+1, int(right.X))
				sum := 0.0
				for x := startX; x < endX; x++ {
					px := tt.Image().RGBAAt(x, midY)
					sum += 0.299*float64(px.R) + 0.587*float64(px.G) + 0.114*float64(px.B)
				}
				return sum / float64(endX-startX)
			}

			rb, ri, ru := rectOf("Bold"), rectOf("Italic"), rectOf("Underline")
			restSeam := seamLuma(rb, ri)

			// Select Bold, then Italic: seam between Bold and Italic darkens into the joined fill.
			if err := tt.Click("Bold"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active spring/fade frames during toggle entry")
			}
			if err := tt.Click("Italic"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			midJoin := seamLuma(rb, ri)
			if midJoin >= restSeam-2 {
				t.Fatalf("expected intermediate join darkening at 60ms: rest=%.1f mid=%.1f", restSeam, midJoin)
			}

			// Rapidly toggle Underline on then off mid-flight, then settle all three as B+I on, U off.
			if err := tt.Click("Underline"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			if err := tt.Click("Underline"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2 * time.Second)
			if tt.FramePending() {
				t.Fatal("ToggleGroup failed to settle after rapid toggles")
			}

			joinedSeam := seamLuma(rb, ri)
			unjoinedSeam := seamLuma(ri, ru)
			if restSeam-joinedSeam < 14 {
				t.Fatalf("adjacent active items did not bridge gap: rest=%.1f joined=%.1f", restSeam, joinedSeam)
			}
			if restSeam-unjoinedSeam > 3 {
				t.Fatalf("inactive neighbor gap stayed bridged: rest=%.1f unjoined=%.1f", restSeam, unjoinedSeam)
			}

			// Turn Underline ON so B+I+U are all joined, then turn Italic OFF so B and U split apart.
			if err := tt.Click("Underline"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2 * time.Second)
			if restSeam-seamLuma(ri, ru) < 14 {
				t.Fatal("I+U failed to bridge when all three active")
			}
			if err := tt.Click("Italic"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2 * time.Second)
			if !b || i || !u || tt.FramePending() {
				t.Fatal("splitting middle item left wrong state or pending frames")
			}
			if restSeam-seamLuma(rb, ri) > 3 || restSeam-seamLuma(ri, ru) > 3 {
				t.Fatalf("splitting middle item did not restore both neighbor gaps: bi=%.1f iu=%.1f rest=%.1f",
					seamLuma(rb, ri), seamLuma(ri, ru), restSeam)
			}

			// Instance ReduceMotion jumps immediately without scheduling animation frames.
			reduced = true
			tt.Frame()
			if err := tt.Click("Italic"); err != nil {
				t.Fatal(err)
			}
			if tt.FramePending() || restSeam-seamLuma(rb, ri) < 14 {
				t.Fatal("ReduceMotion option did not bridge immediately without pending frames")
			}

			// System ReduceMotion also jumps immediately without scheduling animation frames.
			reduced = false
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			if err := tt.Click("Italic"); err != nil {
				t.Fatal(err)
			}
			if tt.FramePending() || restSeam-seamLuma(rb, ri) > 3 {
				t.Fatal("system ReduceMotion did not split immediately without pending frames")
			}

			// Hiding the control leaves zero background wakeups.
			hidden = true
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("hidden ToggleGroup continues requesting frames")
			}
		})
	}
}

func TestToggleGroupSizesLabelsAndIconFallback(t *testing.T) {
	caseMatch, wholeWord, regex := true, true, false
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Padding(12).Children(func() {
					c.Key("search")
					button.ToggleGroup(c, []button.ToggleItem{
						{ID: "case", Label: "Match Case", Icon: icons.CaseSensitive(), On: &caseMatch},
						{ID: "word", Label: "Whole Word", Icon: icons.WholeWord(), On: &wholeWord},
						{ID: "regex", Label: "Regex", On: &regex},
					}, button.ToggleGroupOptions{
						Label:        "Search options",
						Size:         size,
						ReduceMotion: true,
					})
				})
			}, 520, 140)

			grp, ok := tt.AccessByRole(ui.RoleGroup, "Search options")
			if !ok {
				t.Fatal("missing search options group")
			}
			wantStripH := size.Height() + 8 // 3 DIP pad + 1 DIP border on top and bottom
			if grp.Bounds.H != wantStripH {
				t.Fatalf("strip height=%v, want %v", grp.Bounds.H, wantStripH)
			}
			first, _ := tt.AccessByRole(ui.RoleToggleButton, "Match Case")
			second, _ := tt.AccessByRole(ui.RoleToggleButton, "Whole Word")
			if first.Bounds.H != size.Height() || first.Bounds.W <= size.Height() || second.Bounds.W <= size.Height() {
				t.Fatalf("expected intrinsic width wider than square for icon+text items: %+v %+v", first.Bounds, second.Bounds)
			}
			if !tt.HasText("Match Case") || !tt.HasText("Regex") {
				t.Fatal("missing visible text labels on non-icon-only ToggleGroup")
			}
		})
	}

	// IconOnly fallback: an item with an SVG stays square, while an item missing an SVG expands to show its Label text.
	fallbackOn := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("fallback")
		button.ToggleGroup(c, []button.ToggleItem{
			{ID: "icon", Label: "Bold Formatting", Icon: icons.Bold(), On: &caseMatch},
			{ID: "plain", Label: "Fallback Label", On: &fallbackOn},
		}, button.ToggleGroupOptions{Label: "Fallback", IconOnly: true, ReduceMotion: true})
	}, 360, 100)
	iconBtn, ok1 := tt.AccessByRole(ui.RoleToggleButton, "Bold Formatting")
	plainBtn, ok2 := tt.AccessByRole(ui.RoleToggleButton, "Fallback Label")
	if !ok1 || !ok2 || iconBtn.Bounds.W != button.Medium.Height() || plainBtn.Bounds.W <= button.Medium.Height() {
		t.Fatalf("unexpected IconOnly fallback geometry: icon=%+v plain=%+v", iconBtn.Bounds, plainBtn.Bounds)
	}
}

func TestToggleGroupPaintDrivenZeroViewRebuildTailAndJoinedVisualUnity(t *testing.T) {
	var b, i, u bool
	builds := 0
	pal := theme.Theme(true)

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(pal)
		ui.Column(c).Fill().Padding(16).Background(pal.Background).Children(func() {
			c.Key("tg")
			button.ToggleGroup(c, []button.ToggleItem{
				{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &b},
				{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &i},
				{ID: "u", Label: "Underline", Icon: icons.Underline(), On: &u},
			}, button.ToggleGroupOptions{
				Label:    "Formatting",
				IconOnly: true,
			})
		})
	}, 360, 140)

	if tt.FramePending() {
		t.Fatal("mount requested animation frames")
	}

	// Every click must drive its entire join/split motion through Painter.AnimationFrame
	// (surfaceFrame -> repaintFrame -> repaintParts) with zero View rebuilds across all
	// time-advancing animation frames, settling within <= 10 frames at 60Hz (~140ms).
	for _, target := range []string{"Bold", "Italic", "Underline", "Italic"} {
		if err := tt.Click(target); err != nil {
			t.Fatal(err)
		}
		afterInput := builds
		if !tt.FramePending() {
			t.Fatalf("Click(%s) with motion enabled did not schedule paint frame", target)
		}
		paintFrames := 0
		for tt.FramePending() && paintFrames < 30 {
			tt.Advance(time.Second / 60)
			paintFrames++
		}
		if tt.FramePending() {
			t.Fatalf("Click(%s) did not settle within %d frames", target, paintFrames)
		}
		if paintFrames > 10 {
			t.Fatalf("Click(%s) took %d frames at 60Hz, want <= 10 (~150ms)", target, paintFrames)
		}
		if builds != afterInput {
			t.Fatalf("Click(%s) animation tail rebuilt View %d times (builds %d -> %d), want 0",
				target, builds-afterInput, afterInput, builds)
		}
	}

	// Re-join B+I+U and verify:
	// 1. Hovering one active member keeps the joined block's fill uniform (no single-cell brightening).
	// 2. Keyboard focus on middle Italic shows a bottom focus indicator without slicing the B|I seam vertically.
	if err := tt.Click("Italic"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)

	rectOf := func(label string) ui.Rect {
		n, ok := tt.AccessByRole(ui.RoleToggleButton, label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		return n.Bounds
	}
	rb, ri := rectOf("Bold"), rectOf("Italic")

	tt.Move(rb.X+4, rb.Y+4)
	pxBoldHover := tt.Image().RGBAAt(int(rb.X+4), int(rb.Y+rb.H/2))
	pxItalicRest := tt.Image().RGBAAt(int(ri.X+4), int(ri.Y+ri.H/2))
	if pxBoldHover != pxItalicRest {
		t.Fatalf("hovering active Bold broke joined block fill unity: bold=%+v italic=%+v", pxBoldHover, pxItalicRest)
	}

	// Move pointer away, then move keyboard focus via Left -> Right onto middle Italic.
	tt.Move(2, 2)
	unfocusedBottom := tt.Image().RGBAAt(int(ri.X+ri.W/2), int(ri.Y+ri.H-3))
	seamBeforeFocus := tt.Image().RGBAAt(int(rb.X+rb.W), int(rb.Y+rb.H/2))

	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Italic") {
		t.Fatal("expected keyboard focus on Italic")
	}
	seamDuringFocus := tt.Image().RGBAAt(int(rb.X+rb.W), int(rb.Y+rb.H/2))
	focusedBottom := tt.Image().RGBAAt(int(ri.X+ri.W/2), int(ri.Y+ri.H-3))

	if focusedBottom == unfocusedBottom {
		t.Fatalf("focused joined item missing visible bottom focus indicator: %+v", focusedBottom)
	}
	// Seam midpoint receives at most the subtle 7% focus tint, never a high-contrast vertical Focus stroke.
	dr := int(seamDuringFocus.R) - int(seamBeforeFocus.R)
	dg := int(seamDuringFocus.G) - int(seamBeforeFocus.G)
	db := int(seamDuringFocus.B) - int(seamBeforeFocus.B)
	if dr*dr+dg*dg+db*db > 900 {
		t.Fatalf("focus ring sliced shared active seam vertically: before=%+v during=%+v", seamBeforeFocus, seamDuringFocus)
	}
}

func BenchmarkToggleGroupRebuild(b *testing.B) {
	bold, italic, underline := true, true, false
	items := []button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: &underline},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("tg")
		button.ToggleGroup(c, items, button.ToggleGroupOptions{Label: "Formatting", IconOnly: true, ReduceMotion: true})
	}, 320, 100)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkToggleGroupPaintStep(b *testing.B) {
	bold, italic, underline := true, false, false
	items := []button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: &underline},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("tg")
		button.ToggleGroup(c, items, button.ToggleGroupOptions{Label: "Formatting", IconOnly: true})
	}, 320, 100)
	_ = tt.Click("Italic")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if !tt.FramePending() {
			_ = tt.Click("Italic")
		}
		tt.Advance(time.Second / 120)
	}
}
