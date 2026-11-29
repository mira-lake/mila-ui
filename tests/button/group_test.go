package button_test

import (
	"fmt"
	"image/color"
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

	// Arrow/Home/End move focus only, skipping disabled items, never mutating values.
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

func TestToggleGroupUsesActiveEntryAndMirrorsArrows(t *testing.T) {
	first, blocked, active, last := false, true, true, false
	items := []button.ToggleItem{
		{ID: "first", Label: "First", On: &first},
		{ID: "blocked", Label: "Blocked", On: &blocked, Disabled: true},
		{ID: "active", Label: "Active", On: &active},
		{ID: "last", Label: "Last", On: &last},
	}
	var changes int
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Direction(ui.RightToLeft).Children(func() {
			ui.Button(c, "Before")
			c.Key("group")
			button.ToggleGroup(c, items, button.ToggleGroupOptions{
				Label: "Options", OnChange: func(string, bool) { changes++ },
			})
			ui.Button(c, "After")
		})
	}, 500, 160)

	for _, step := range []struct {
		mods  ui.Modifiers
		key   ui.Key
		focus string
	}{
		{0, ui.KeyTab, "Before"},
		{0, ui.KeyTab, "Active"},
		{0, ui.KeyRight, "First"},
		{0, ui.KeyRight, "Last"},
		{0, ui.KeyLeft, "First"},
		{0, ui.KeyLeft, "Active"},
		{0, ui.KeyEnd, "Last"},
		{0, ui.KeyTab, "After"},
		{ui.Shift, ui.KeyTab, "Last"},
	} {
		tt.Key(step.mods, step.key)
		if !tt.Focused(step.focus) {
			t.Fatalf("key %v (mods %v) did not focus %q", step.key, step.mods, step.focus)
		}
	}
	if first || !blocked || !active || last || changes != 0 {
		t.Fatalf("focus traversal changed toggle state or reported %d changes", changes)
	}
	tt.Key(0, ui.KeyTab)
	items[3].Disabled = true
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Active") {
		t.Fatal("Tab did not fall back to the active item after the last focus was disabled")
	}
}

func TestToggleGroupHostAdoption(t *testing.T) {
	var on, disabled bool
	reject := true
	var changes []bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("group")
		button.ToggleGroup(c, []button.ToggleItem{{ID: "pin", Label: "Pin", On: &on, Disabled: disabled}}, button.ToggleGroupOptions{
			Label: "Options",
			OnChange: func(_ string, next bool) {
				if on != next {
					t.Errorf("callback observed on=%v, input reported %v", on, next)
				}
				changes = append(changes, next)
				if reject {
					on = !next
				}
			},
		})
	}, 280, 100)

	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	pin, ok := tt.AccessByRole(ui.RoleToggleButton, "Pin")
	if !ok || pin.Checked || on || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("host rejection left checked=%v, on=%v, events=%v", pin.Checked, on, changes)
	}
	if tt.FramePending() {
		t.Error("host rejection started a paint tail")
	}

	reject = false
	x, y := pin.Bounds.X+pin.Bounds.W/2, pin.Bounds.Y+pin.Bounds.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	pin, _ = tt.AccessByRole(ui.RoleToggleButton, "Pin")
	if !pin.Disabled || pin.Checked || on || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("release while disabling left disabled=%v, checked=%v, on=%v, events=%v",
			pin.Disabled, pin.Checked, on, changes)
	}
	disabled = false
	tt.Frame()
	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	pin, _ = tt.AccessByRole(ui.RoleToggleButton, "Pin")
	if pin.Disabled || !pin.Checked || !on || !slices.Equal(changes, []bool{true, true}) || !tt.FramePending() {
		t.Fatalf("enabled click left disabled=%v, checked=%v, on=%v, events=%v, pending=%v",
			pin.Disabled, pin.Checked, on, changes, tt.FramePending())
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
			tt.SetPreferences(ui.Preferences{})
			if err := tt.Click("Italic"); err != nil {
				t.Fatal(err)
			}
			if !tt.FramePending() {
				t.Fatal("expected animation before hiding")
			}
			hidden = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("hiding ToggleGroup did not stop its animation")
			}
			i = false
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("hidden ToggleGroup continues requesting frames")
			}
			i = true
			tt.Frame()
			hidden = false
			tt.Frame()
			if tt.FramePending() || restSeam-seamLuma(rb, ri) < 14 {
				t.Fatal("showing ToggleGroup did not settle directly at the latest hidden state")
			}
		})
	}
}

func TestToggleGroupReorderAndRemountSettleNewNeighbors(t *testing.T) {
	bold, italic, underline := true, true, false
	items := []button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: &underline},
	}
	mounted := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			if mounted {
				c.Key("formatting")
				button.ToggleGroup(c, items, button.ToggleGroupOptions{Label: "Formatting", IconOnly: true})
			}
		})
	}, 360, 140)

	sample := func(label string) [4]uint8 {
		t.Helper()
		member, ok := tt.AccessByRole(ui.RoleToggleButton, label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		r := member.Bounds
		px := tt.Image().RGBAAt(int(r.X+r.W), int(r.Y+r.H/2))
		return [4]uint8{px.R, px.G, px.B, px.A}
	}
	track := sample("Italic") // Italic ends at the unjoined gap before Underline.
	items[1], items[2] = items[2], items[1]
	tt.Frame()
	if got := sample("Bold"); got != track || tt.FramePending() {
		t.Errorf("reordering left the old bridge over a new inactive neighbor: gap=%v, want %v, pending=%v",
			got, track, tt.FramePending())
	}

	underline = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("changing a visible item did not start its paint tail")
	}
	mounted = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("unmounted group left pending paint")
	}
	italic, underline = false, false
	mounted = true
	tt.Frame()
	if got := sample("Bold"); got != track || tt.FramePending() {
		t.Fatalf("remount did not paint its current state immediately: gap=%v, want %v, pending=%v",
			got, track, tt.FramePending())
	}

	underline = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("expected paint tail before mirroring the track")
	}
	tt.SetDirection(ui.RightToLeft)
	first, _ := tt.AccessByRole(ui.RoleToggleButton, "Bold")
	second, _ := tt.AccessByRole(ui.RoleToggleButton, "Underline")
	if first.Bounds.X <= second.Bounds.X || tt.FramePending() {
		t.Fatalf("direction change did not settle mirrored geometry: first=%v, second=%v, pending=%v",
			first.Bounds, second.Bounds, tt.FramePending())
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

func TestToggleGroupOLEDHoverAndFocusCompose(t *testing.T) {
	var b, i bool
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := theme.TokensForAppearance(app)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			c.Key("tg")
			button.ToggleGroup(c, []button.ToggleItem{
				{ID: "b", Label: "Bold", Icon: icons.Bold(), On: &b},
				{ID: "i", Label: "Italic", Icon: icons.Italic(), On: &i},
			}, button.ToggleGroupOptions{
				Label:        "Formatting",
				IconOnly:     true,
				ReduceMotion: true,
			})
		})
	}, 320, 120)

	// Tab onto unselected Bold so keyboard FocusVisible is active.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Bold") {
		t.Fatal("Tab did not focus Bold")
	}
	bold, ok := tt.AccessByRole(ui.RoleToggleButton, "Bold")
	if !ok {
		t.Fatal("missing Bold toggle")
	}
	r := bold.Bounds
	outerX, outerY := int(r.X+r.W/2), int(r.Y)
	focusX, focusY := int(r.X+r.W/2), int(r.Y+2)

	focusOnlyOuter := tt.Image().RGBAAt(outerX, outerY)
	focusOnlyInner := tt.Image().RGBAAt(focusX, focusY)
	wantHover := color.RGBA{R: tok.Action.GhostBorderHover.R, G: tok.Action.GhostBorderHover.G, B: tok.Action.GhostBorderHover.B, A: tok.Action.GhostBorderHover.A}
	wantFocus := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: tok.Focus.Ring.A}

	closeColor := func(a, b color.RGBA) bool {
		dr, dg, db := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
		return dr*dr+dg*dg+db*db <= 12
	}
	if !closeColor(focusOnlyInner, wantFocus) {
		t.Fatalf("focus-only inner ring = %v, want Focus.Ring %v", focusOnlyInner, wantFocus)
	}
	if closeColor(focusOnlyOuter, wantHover) {
		t.Fatalf("unhovered outer border already painted hover color %v", focusOnlyOuter)
	}

	// Now hover Bold while keeping keyboard FocusVisible active: both OLED
	// 1-DIP hover border (outer edge) and 2-DIP focus ring (inset 1.5 DIP) must paint.
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if !tt.Focused("Bold") {
		t.Fatal("hovering dropped keyboard focus from Bold")
	}
	bothOuter := tt.Image().RGBAAt(outerX, outerY)
	bothInner := tt.Image().RGBAAt(focusX, focusY)
	if !closeColor(bothOuter, wantHover) {
		t.Fatalf("hovered+focused OLED outer border = %v, want GhostBorderHover %v (hover DrawOver was overwritten)", bothOuter, wantHover)
	}
	if !closeColor(bothInner, wantFocus) {
		t.Fatalf("hovered+focused OLED inner focus ring = %v, want Focus.Ring %v", bothInner, wantFocus)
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
	b.ReportAllocs()
	for b.Loop() {
		if !tt.FramePending() {
			b.StopTimer()
			if err := tt.Click("Italic"); err != nil {
				b.Fatal(err)
			}
			if !tt.FramePending() {
				b.Fatal("click did not start a paint tail")
			}
			b.StartTimer()
		}
		tt.Advance(time.Second / 60)
	}
}

func TestToggleGroupReleaseAfterAncestorDisabled(t *testing.T) {
	on, disabled, changes := false, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			button.ToggleGroup(c, []button.ToggleItem{{ID: "pin", Label: "Pin", On: &on}}, button.ToggleGroupOptions{OnChange: func(string, bool) { changes++ }})
		})
	}, 300, 130)
	pin, ok := tt.AccessByRole(ui.RoleToggleButton, "Pin")
	if !ok {
		t.Fatal("missing Pin")
	}
	b := pin.Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if on || changes != 0 {
		t.Fatalf("disabled release toggled to %t, callbacks %d", on, changes)
	}
}

func TestToggleGroupLightContrastAndHoverSeparation(t *testing.T) {
	onA, onB := true, false
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := theme.TokensForAppearance(app)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
			c.Key("tg-light")
			button.ToggleGroup(c, []button.ToggleItem{
				{ID: "case", Label: "Match case", Icon: icons.CaseSensitive(), On: &onA},
				{ID: "regex", Label: "Regex", Icon: icons.Regex(), On: &onB},
			}, button.ToggleGroupOptions{
				Label:        "Search flags",
				ReduceMotion: true,
			})
		})
	}, 420, 140)

	luma := func(c color.RGBA) float64 {
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	nodeA, ok := tt.AccessByRole(ui.RoleToggleButton, "Match case")
	if !ok {
		t.Fatal("missing Match case toggle")
	}
	nodeB, ok := tt.AccessByRole(ui.RoleToggleButton, "Regex")
	if !ok {
		t.Fatal("missing Regex toggle")
	}

	// Sample interior background pixels away from glyphs and rounded corners.
	sample := func(r ui.Rect) color.RGBA {
		return tt.Image().RGBAAt(int(r.X+4), int(r.Y+4))
	}
	activePx := sample(nodeA.Bounds)
	offRestPx := sample(nodeB.Bounds)
	activeLuma := luma(activePx)
	offRestLuma := luma(offRestPx)

	if offRestLuma-activeLuma < 35 {
		t.Fatalf("Light active vs off contrast too weak: off=%v (luma %.1f) active=%v (luma %.1f)",
			offRestPx, offRestLuma, activePx, activeLuma)
	}

	// Hover the inactive item: its surface must stay clearly distinct from the
	// active fill rather than landing halfway between off and on.
	tt.Move(nodeB.Bounds.X+nodeB.Bounds.W/2, nodeB.Bounds.Y+nodeB.Bounds.H/2)
	tt.Frame()
	offHoverPx := sample(nodeB.Bounds)
	offHoverLuma := luma(offHoverPx)
	if offHoverPx == offRestPx {
		t.Fatalf("hovering inactive item produced no visible change: %v", offHoverPx)
	}
	if offHoverLuma <= offRestLuma || offHoverLuma-activeLuma < 45 {
		t.Fatalf("Light inactive hover looks half-on: offRest=%v(%.1f) offHover=%v(%.1f) active=%v(%.1f)",
			offRestPx, offRestLuma, offHoverPx, offHoverLuma, activePx, activeLuma)
	}
}

func TestToggleGroupLightHighContrastFocusDisabledAndStableNeighborBounds(t *testing.T) {
	rgbaToColor := func(px color.RGBA) ui.Color {
		return ui.RGBA(px.R, px.G, px.B, float32(px.A)/255)
	}

	for _, hc := range []bool{false, true} {
		name := "light"
		if hc {
			name = "light-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			onCase, onWord, onRegex, onLocked := false, false, false, true
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: hc})
			tok := theme.TokensForAppearance(app)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(16).Background(tok.Surface.Canvas).Children(func() {
					c.Key("tg-hc")
					button.ToggleGroup(c, []button.ToggleItem{
						{ID: "case", Label: "Match case", On: &onCase},
						{ID: "word", Label: "Whole word", On: &onWord},
						{ID: "regex", Label: "Regex", On: &onRegex},
						{ID: "locked", Label: "Locked", On: &onLocked, Disabled: true},
					}, button.ToggleGroupOptions{
						Label:        "Search options",
						ReduceMotion: true,
					})
				})
			}, 560, 140)

			rectOf := func(label string) ui.Rect {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleToggleButton, label)
				if !ok {
					t.Fatalf("missing toggle %q", label)
				}
				return node.Bounds
			}

			// Record initial bounds before toggling so we verify zero neighbor shift.
			beforeCase := rectOf("Match case")
			beforeWord := rectOf("Whole word")
			beforeRegex := rectOf("Regex")

			// Keyboard Tab enters the first enabled item, Space activates it.
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !onCase {
				t.Fatal("Space did not activate Match case")
			}

			afterCase := rectOf("Match case")
			afterWord := rectOf("Whole word")
			afterRegex := rectOf("Regex")
			if afterCase != beforeCase || afterWord != beforeWord || afterRegex != beforeRegex {
				t.Fatalf("toggling natural-width text button shifted bounds: before=(%v, %v, %v) after=(%v, %v, %v)",
					beforeCase, beforeWord, beforeRegex, afterCase, afterWord, afterRegex)
			}

			// Verify standalone keyboard focus ring contrast on the active Light surface.
			img := tt.Image()
			activeFillPx := img.RGBAAt(int(afterCase.X+afterCase.W-6), int(afterCase.Y+6))
			bestRingContrast := 0.0
			for x := int(afterCase.X); x < int(afterCase.X+afterCase.W); x++ {
				for _, y := range []int{int(afterCase.Y + 1), int(afterCase.Y + 2)} {
					ratio := theme.ContrastRatio(rgbaToColor(img.RGBAAt(x, y)), rgbaToColor(activeFillPx))
					if ratio > bestRingContrast {
						bestRingContrast = ratio
					}
				}
			}
			if bestRingContrast < theme.ContrastNonText {
				t.Fatalf("standalone active focus ring contrast %.2f < %.1f (activeFill=%v)",
					bestRingContrast, theme.ContrastNonText, activeFillPx)
			}

			// Activate Whole word via keyboard so Match case + Whole word form a joined run,
			// then verify the joined-run focus bar contrast on the active surface.
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !onWord {
				t.Fatal("Right+Space did not activate Whole word")
			}
			if rectOf("Regex") != beforeRegex {
				t.Fatalf("activating Whole word shifted Regex: before=%v after=%v", beforeRegex, rectOf("Regex"))
			}

			img = tt.Image()
			wordRect := rectOf("Whole word")
			wordFillPx := img.RGBAAt(int(wordRect.X+wordRect.W-6), int(wordRect.Y+6))
			bestBarContrast := 0.0
			for x := int(wordRect.X + wordRect.W/2 - 10); x <= int(wordRect.X+wordRect.W/2+10); x++ {
				for y := int(wordRect.Y + wordRect.H - 5); y <= int(wordRect.Y+wordRect.H-1); y++ {
					ratio := theme.ContrastRatio(rgbaToColor(img.RGBAAt(x, y)), rgbaToColor(wordFillPx))
					if ratio > bestBarContrast {
						bestBarContrast = ratio
					}
				}
			}
			if bestBarContrast < theme.ContrastNonText {
				t.Fatalf("joined-run active focus bar contrast %.2f < %.1f (activeFill=%v)",
					bestBarContrast, theme.ContrastNonText, wordFillPx)
			}

			// Disabled item stays locked on click and renders distinct from enabled active fill.
			lockedRect := rectOf("Locked")
			if err := tt.Click("Locked"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !onLocked {
				t.Fatal("disabled toggle item changed state on click")
			}
			lockedFillPx := tt.Image().RGBAAt(int(lockedRect.X+lockedRect.W-6), int(lockedRect.Y+6))
			if lockedFillPx == activeFillPx {
				t.Fatalf("disabled active item fill %v indistinguishable from enabled active fill %v", lockedFillPx, activeFillPx)
			}
		})
	}
}
