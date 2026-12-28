package button_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToggleGroupMultipleSelectionKeyboardAndStableIdentity(t *testing.T) {
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(false)
	strike := ui.NewSignal(true) // Disabled item with pre-existing true state must remain untouched.
	underline := ui.NewSignal(false)
	groupDisabled := ui.NewSignal(false)

	type changeEvent struct {
		id string
		on bool
	}
	var events []changeEvent

	items := ui.NewSignalFunc([]button.ToggleItem{
		{ID: "bold", Label: "Bold", Icon: icons.Bold(), On: bold},
		{ID: "italic", Label: "Italic", Icon: icons.Italic(), On: italic},
		{ID: "strike", Label: "Strikethrough", Icon: icons.Strikethrough(), On: strike, Disabled: true},
		{ID: "underline", Label: "Underline", Icon: icons.Underline(), On: underline},
		{ID: "nil-state", Label: "Readonly", Icon: icons.Code(), On: nil},
	}, nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Before")
			button.ToggleGroup(items, button.ToggleGroupOptions{
				Label:    prop.Str("Text formatting"),
				IconOnly: true,
				OnChange: func(id string, on bool) {
					switch id {
					case "bold":
						if on != bold.Peek() {
							t.Errorf("callback saw %v before bold signal updated to %v", on, bold.Peek())
						}
					case "italic":
						if on != italic.Peek() {
							t.Errorf("callback saw %v before italic signal updated to %v", on, italic.Peek())
						}
					case "underline":
						if on != underline.Peek() {
							t.Errorf("callback saw %v before underline signal updated to %v", on, underline.Peek())
						}
					}
					events = append(events, changeEvent{id: id, on: on})
				},
			}).Disabled(groupDisabled)
			ui.Button("After")
		})
	}, testkit.WithSize(520, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	if _, ok := tt.AccessByRole(ui.RoleGroup, "Text formatting"); !ok {
		t.Fatal("missing named RoleGroup on ToggleGroup")
	}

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
		node := tt.MustAccessByRole(ui.RoleToggleButton, tc.label)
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
	if !tt.Focused("Italic") || bold.Peek() || italic.Peek() || underline.Peek() || len(events) != 0 {
		t.Fatalf("KeyRight mutated state or missed Italic: bold=%v italic=%v events=%+v", bold.Peek(), italic.Peek(), events)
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
	tt.MustClick("Underline")
	if !bold.Peek() || !italic.Peek() || !underline.Peek() || !strike.Peek() {
		t.Fatalf("multiple items failed to stay simultaneously active: b=%v i=%v u=%v s=%v", bold.Peek(), italic.Peek(), underline.Peek(), strike.Peek())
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

	// Reordering items preserves stable ID identity, focus, and signal bindings without cross-wiring by index.
	rev := slices.Clone(items.Peek())
	slices.Reverse(rev)
	items.Set(rev)
	tt.Frame()
	if !tt.Focused("Underline") || !bold.Peek() || !italic.Peek() || !underline.Peek() || len(events) != 3 {
		t.Fatal("reordering items lost focus, mutated values, or emitted spurious change")
	}
	tt.MustClick("Italic")
	if italic.Peek() || !bold.Peek() || !underline.Peek() || len(events) != 4 || events[3] != (changeEvent{id: "italic", on: false}) {
		t.Fatalf("click after reorder cross-wired item state: b=%v i=%v u=%v events=%+v", bold.Peek(), italic.Peek(), underline.Peek(), events)
	}

	// External host updates (including turning all enabled items off) never fire OnChange.
	bold.Set(false)
	italic.Set(false)
	underline.Set(false)
	tt.Frame()
	if len(events) != 4 {
		t.Fatal("external host mutation triggered OnChange")
	}
	for _, label := range []string{"Bold", "Italic", "Underline"} {
		node := tt.MustAccessByRole(ui.RoleToggleButton, label)
		if node.Checked {
			t.Fatalf("%s remained checked after host cleared state", label)
		}
	}

	// Clicking disabled items or a disabled group leaves caller values untouched.
	_ = tt.Click("Strikethrough")
	_ = tt.Click("Readonly")
	groupDisabled.Set(true)
	tt.Frame()
	_ = tt.Click("Bold")
	if bold.Peek() || !strike.Peek() || len(events) != 4 {
		t.Fatalf("disabled item or group accepted input: bold=%v strike=%v events=%+v", bold.Peek(), strike.Peek(), events)
	}
}

func TestToggleGroupUsesFirstEnabledEntryAndMirrorsArrows(t *testing.T) {
	first := ui.NewSignal(false)
	blocked := ui.NewSignal(true)
	active := ui.NewSignal(true)
	last := ui.NewSignal(false)
	items := ui.NewSignalFunc([]button.ToggleItem{
		{ID: "first", Label: "First", On: first},
		{ID: "blocked", Label: "Blocked", On: blocked, Disabled: true},
		{ID: "active", Label: "Active", On: active},
		{ID: "last", Label: "Last", On: last},
	}, nil)
	var changes int
	tt := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			ui.Button("Before")
			button.ToggleGroup(items, button.ToggleGroupOptions{
				Label: prop.Str("Options"), OnChange: func(string, bool) { changes++ },
			})
			ui.Button("After")
		})
	}, testkit.WithSize(500, 160))

	for _, step := range []struct {
		mods  ui.Modifiers
		key   ui.Key
		focus string
	}{
		{0, ui.KeyTab, "Before"},
		{0, ui.KeyTab, "First"},
		{0, ui.KeyRight, "Last"},
		{0, ui.KeyRight, "Active"},
		{0, ui.KeyLeft, "Last"},
		{0, ui.KeyLeft, "First"},
		{0, ui.KeyEnd, "Last"},
		{0, ui.KeyTab, "After"},
		{ui.Shift, ui.KeyTab, "Last"},
	} {
		tt.Key(step.mods, step.key)
		if !tt.Focused(step.focus) {
			t.Fatalf("key %v (mods %v) did not focus %q", step.key, step.mods, step.focus)
		}
	}
	if first.Peek() || !blocked.Peek() || !active.Peek() || last.Peek() || changes != 0 {
		t.Fatalf("focus traversal changed toggle state or reported %d changes", changes)
	}
	tt.Key(0, ui.KeyTab)
	next := slices.Clone(items.Peek())
	next[3].Disabled = true
	items.Set(next)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("Tab did not fall back to the first enabled item after the last focus was disabled")
	}
}

func TestToggleGroupHostAdoption(t *testing.T) {
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	reject := true
	var changes []bool
	tt := testkit.New(t, func() {
		button.ToggleGroup(func() []button.ToggleItem {
			return []button.ToggleItem{{ID: "pin", Label: "Pin", On: on, Disabled: disabled.Get()}}
		}, button.ToggleGroupOptions{
			Label: prop.Str("Options"),
			OnChange: func(_ string, next bool) {
				if on.Peek() != next {
					t.Errorf("callback observed on=%v, input reported %v", on.Peek(), next)
				}
				changes = append(changes, next)
				if reject {
					on.Set(!next)
				}
			},
		})
	}, testkit.WithSize(280, 100))

	tt.MustClick("Pin")
	pin := tt.MustAccessByRole(ui.RoleToggleButton, "Pin")
	if pin.Checked || on.Peek() || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("host rejection left checked=%v, on=%v, events=%v", pin.Checked, on.Peek(), changes)
	}
	if testkit.MotionPending(tt) {
		t.Error("host rejection started a paint tail")
	}

	reject = false
	pt := ui.Point{X: pin.Bounds.X + pin.Bounds.W/2, Y: pin.Bounds.Y + pin.Bounds.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	pin = tt.MustAccessByRole(ui.RoleToggleButton, "Pin")
	if !pin.Disabled || pin.Checked || on.Peek() || !slices.Equal(changes, []bool{true}) {
		t.Fatalf("release while disabling left disabled=%v, checked=%v, on=%v, events=%v",
			pin.Disabled, pin.Checked, on.Peek(), changes)
	}
	disabled.Set(false)
	tt.Frame()
	tt.MustClick("Pin")
	pin = tt.MustAccessByRole(ui.RoleToggleButton, "Pin")
	if pin.Disabled || !pin.Checked || !on.Peek() || !slices.Equal(changes, []bool{true, true}) || !testkit.MotionPending(tt) {
		t.Fatalf("enabled click left disabled=%v, checked=%v, on=%v, events=%v, pending=%v",
			pin.Disabled, pin.Checked, on.Peek(), changes, testkit.MotionPending(tt))
	}
}

func TestToggleGroupConnectedFillSplitMotionAndReduction(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			b := ui.NewSignal(false)
			i := ui.NewSignal(false)
			u := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			hidden := ui.NewSignal(false)

			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				col := ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				)
				if rtl {
					col.Direction(ui.RightToLeft)
				}
				col.Children(func() {
					ui.Column().Hidden(hidden).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							button.ToggleGroup([]button.ToggleItem{
								{ID: "b", Label: "Bold", Icon: icons.Bold(), On: b},
								{ID: "i", Label: "Italic", Icon: icons.Italic(), On: i},
								{ID: "u", Label: "Underline", Icon: icons.Underline(), On: u},
							}, button.ToggleGroupOptions{
								Label:    prop.Str("Format"),
								IconOnly: true,
							})
						})
					})
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))

			tt.Frame()
			if testkit.MotionPending(tt) {
				t.Fatal("idle ToggleGroup requested animation frames on mount")
			}

			rectOf := func(label string) ui.Rect {
				t.Helper()
				return tt.MustAccessByRole(ui.RoleToggleButton, label).Bounds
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
			tt.MustClick("Bold")
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			if !testkit.MotionPending(tt) {
				t.Fatal("expected active spring/fade frames during toggle entry")
			}
			tt.MustClick("Italic")
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			midJoin := seamLuma(rb, ri)
			if midJoin >= restSeam-2 {
				t.Fatalf("expected intermediate join darkening at 60ms: rest=%.1f mid=%.1f", restSeam, midJoin)
			}

			// Rapidly toggle Underline on then off mid-flight, then settle all three as B+I on, U off.
			tt.MustClick("Underline")
			tt.Advance(50 * time.Millisecond)
			tt.Frame()
			tt.MustClick("Underline")
			tt.Advance(2 * time.Second)
			if testkit.MotionPending(tt) {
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
			tt.MustClick("Underline")
			tt.Advance(2 * time.Second)
			if restSeam-seamLuma(ri, ru) < 14 {
				t.Fatal("I+U failed to bridge when all three active")
			}
			tt.MustClick("Italic")
			tt.Advance(2 * time.Second)
			if !b.Peek() || i.Peek() || !u.Peek() || testkit.MotionPending(tt) {
				t.Fatal("splitting middle item left wrong state or pending frames")
			}
			if restSeam-seamLuma(rb, ri) > 3 || restSeam-seamLuma(ri, ru) > 3 {
				t.Fatalf("splitting middle item did not restore both neighbor gaps: bi=%.1f iu=%.1f rest=%.1f",
					seamLuma(rb, ri), seamLuma(ri, ru), restSeam)
			}

			// Instance ReduceMotion jumps immediately without scheduling animation frames.
			reduced.Set(true)
			tt.Frame()
			tt.MustClick("Italic")
			if testkit.MotionPending(tt) || restSeam-seamLuma(rb, ri) < 14 {
				t.Fatal("ReduceMotion option did not bridge immediately without pending frames")
			}

			// System ReduceMotion also jumps immediately without scheduling animation frames.
			reduced.Set(false)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.MustClick("Italic")
			if testkit.MotionPending(tt) || restSeam-seamLuma(rb, ri) > 3 {
				t.Fatal("system ReduceMotion did not split immediately without pending frames")
			}

			// Hiding the control leaves zero background wakeups.
			tt.SetPreferences(ui.Preferences{})
			tt.MustClick("Italic")
			// Park pointer off the icon-only item so native tooltip hover delay
			// does not start a tooltip timer when the group reappears.
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			if !testkit.MotionPending(tt) {
				t.Fatal("expected animation before hiding")
			}
			hidden.Set(true)
			tt.Frame()
			tt.Frame()
			if testkit.MotionPending(tt) {
				t.Fatal("hiding ToggleGroup did not stop its animation")
			}
			i.Set(false)
			tt.Frame()
			tt.Advance(time.Second)
			if testkit.MotionPending(tt) {
				t.Fatal("hidden ToggleGroup continues requesting frames")
			}
			i.Set(true)
			tt.Frame()
			hidden.Set(false)
			tt.Frame()
			if testkit.MotionPending(tt) || restSeam-seamLuma(rb, ri) < 14 {
				t.Fatalf("showing ToggleGroup did not settle directly at the latest hidden state: frameReq=%v anim=%v timers=%d restSeam=%.1f seam=%.1f",
					tt.FrameRequested(), tt.Animating(), tt.Timers(), restSeam, seamLuma(rb, ri))
			}
		})
	}
}

func TestToggleGroupReorderAndRemountSettleNewNeighbors(t *testing.T) {
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(true)
	underline := ui.NewSignal(false)
	items := ui.NewSignalFunc([]button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: underline},
	}, nil)
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				button.ToggleGroup(items, button.ToggleGroupOptions{Label: prop.Str("Formatting"), IconOnly: true})
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark))

	sample := func(label string) [4]uint8 {
		t.Helper()
		r := tt.MustAccessByRole(ui.RoleToggleButton, label).Bounds
		px := tt.Image().RGBAAt(int(r.X+r.W), int(r.Y+r.H/2))
		return [4]uint8{px.R, px.G, px.B, px.A}
	}
	track := sample("Italic") // Italic ends at the unjoined gap before Underline.
	swapped := slices.Clone(items.Peek())
	swapped[1], swapped[2] = swapped[2], swapped[1]
	items.Set(swapped)
	tt.Frame()
	if got := sample("Bold"); got != track || testkit.MotionPending(tt) {
		t.Errorf("reordering left the old bridge over a new inactive neighbor: gap=%v, want %v, pending=%v",
			got, track, testkit.MotionPending(tt))
	}

	underline.Set(true)
	tt.Frame()
	if !testkit.MotionPending(tt) {
		t.Fatal("changing a visible item did not start its paint tail")
	}
	mounted.Set(false)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("unmounted group left pending paint")
	}
	tt.Advance(50 * time.Millisecond)
	if testkit.MotionPending(tt) {
		t.Fatal("unmounted group retained a pacer timer")
	}
	italic.Set(false)
	underline.Set(false)
	mounted.Set(true)
	tt.Frame()
	got := sample("Bold")
	tt.Frame()
	if got != track || testkit.MotionPending(tt) {
		t.Fatalf("remount did not paint its current state immediately: gap=%v, want %v, pending=%v",
			got, track, testkit.MotionPending(tt))
	}

	underline.Set(true)
	tt.Frame()
	if !testkit.MotionPending(tt) {
		t.Fatal("expected paint tail before mirroring the track")
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	first := tt.MustAccessByRole(ui.RoleToggleButton, "Bold")
	second := tt.MustAccessByRole(ui.RoleToggleButton, "Underline")
	if first.Bounds.X <= second.Bounds.X || testkit.MotionPending(tt) {
		t.Fatalf("direction change did not settle mirrored geometry: first=%v, second=%v, pending=%v",
			first.Bounds, second.Bounds, testkit.MotionPending(tt))
	}
}

func TestToggleGroupSizesLabelsAndIconFallback(t *testing.T) {
	caseMatch := ui.NewSignal(true)
	wholeWord := ui.NewSignal(true)
	regex := ui.NewSignal(false)
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		t.Run(fmt.Sprintf("size=%d", size), func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					button.ToggleGroup([]button.ToggleItem{
						{ID: "case", Label: "Match Case", Icon: icons.CaseSensitive(), On: caseMatch},
						{ID: "word", Label: "Whole Word", Icon: icons.WholeWord(), On: wholeWord},
						{ID: "regex", Label: "Regex", On: regex},
					}, button.ToggleGroupOptions{
						Label: prop.Str("Search options"),
						Size:  size,
					})
				})
			}, testkit.WithSize(520, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			grp := tt.MustAccessByRole(ui.RoleGroup, "Search options")
			wantStripH := size.Height() + 8 // 3 DIP pad + 1 DIP border on top and bottom
			if grp.Bounds.H != wantStripH {
				t.Fatalf("strip height=%v, want %v", grp.Bounds.H, wantStripH)
			}
			first := tt.MustAccessByRole(ui.RoleToggleButton, "Match Case")
			second := tt.MustAccessByRole(ui.RoleToggleButton, "Whole Word")
			if first.Bounds.H != size.Height() || first.Bounds.W <= size.Height() || second.Bounds.W <= size.Height() {
				t.Fatalf("expected intrinsic width wider than square for icon+text items: %+v %+v", first.Bounds, second.Bounds)
			}
			if !tt.HasText("Match Case") || !tt.HasText("Regex") {
				t.Fatal("missing visible text labels on non-icon-only ToggleGroup")
			}
		})
	}

	// IconOnly fallback: an item with an SVG stays square, while an item missing an SVG expands to show its Label text.
	fallbackOn := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		button.ToggleGroup([]button.ToggleItem{
			{ID: "icon", Label: "Bold Formatting", Icon: icons.Bold(), On: caseMatch},
			{ID: "plain", Label: "Fallback Label", On: fallbackOn},
		}, button.ToggleGroupOptions{Label: prop.Str("Fallback"), IconOnly: true})
	}, testkit.WithSize(360, 100), testkit.WithReduceMotion(true))
	iconBtn := tt.MustAccessByRole(ui.RoleToggleButton, "Bold Formatting")
	plainBtn := tt.MustAccessByRole(ui.RoleToggleButton, "Fallback Label")
	if iconBtn.Bounds.W != button.Medium.Height() || plainBtn.Bounds.W <= button.Medium.Height() {
		t.Fatalf("unexpected IconOnly fallback geometry: icon=%+v plain=%+v", iconBtn.Bounds, plainBtn.Bounds)
	}
}

func TestToggleGroupPaintDrivenZeroViewRebuildTailAndJoinedVisualUnity(t *testing.T) {
	b := ui.NewSignal(false)
	i := ui.NewSignal(false)
	u := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(16),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "b", Label: "Bold", Icon: icons.Bold(), On: b},
				{ID: "i", Label: "Italic", Icon: icons.Italic(), On: i},
				{ID: "u", Label: "Underline", Icon: icons.Underline(), On: u},
			}, button.ToggleGroupOptions{
				Label:    prop.Str("Formatting"),
				IconOnly: true,
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark))

	tt.Frame()
	if testkit.MotionPending(tt) {
		t.Fatal("mount requested animation frames")
	}

	// Every click must drive its entire join/split motion purely through paint
	// (Made == 0, Measured == 0), settling within <= 10 frames at 60Hz (~140ms).
	for _, target := range []string{"Bold", "Italic", "Underline", "Italic"} {
		tt.MustClick(target)
		if !testkit.MotionPending(tt) {
			t.Fatalf("Click(%s) with motion enabled did not schedule paint frame", target)
		}
		paintFrames := 0
		tt.AssertBudget("toggle-group "+target, testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			for testkit.MotionPending(tt) && paintFrames < 30 {
				tt.Advance(time.Second / 60)
				paintFrames++
			}
		})
		if testkit.MotionPending(tt) {
			t.Fatalf("Click(%s) did not settle within %d frames", target, paintFrames)
		}
		if paintFrames > 10 {
			t.Fatalf("Click(%s) took %d frames at 60Hz, want <= 10 (~150ms)", target, paintFrames)
		}
	}

	// Re-join B+I+U and verify:
	// 1. Hovering one active member keeps the joined block's fill uniform.
	// 2. Keyboard focus on middle Italic shows a bottom focus indicator without slicing the B|I seam vertically.
	tt.MustClick("Italic")
	tt.Advance(500 * time.Millisecond)

	rb := tt.MustAccessByRole(ui.RoleToggleButton, "Bold").Bounds
	ri := tt.MustAccessByRole(ui.RoleToggleButton, "Italic").Bounds

	tt.MoveTo(ui.Point{X: rb.X + 4, Y: rb.Y + 4})
	pxBoldHover := tt.Image().RGBAAt(int(rb.X+4), int(rb.Y+rb.H/2))
	pxItalicRest := tt.Image().RGBAAt(int(ri.X+4), int(ri.Y+ri.H/2))
	if pxBoldHover != pxItalicRest {
		t.Fatalf("hovering active Bold broke joined block fill unity: bold=%+v italic=%+v", pxBoldHover, pxItalicRest)
	}

	// Move pointer away, then move keyboard focus via Left -> Right onto middle Italic.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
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
	dr := int(seamDuringFocus.R) - int(seamBeforeFocus.R)
	dg := int(seamDuringFocus.G) - int(seamBeforeFocus.G)
	db := int(seamDuringFocus.B) - int(seamBeforeFocus.B)
	if dr*dr+dg*dg+db*db > 900 {
		t.Fatalf("focus ring sliced shared active seam vertically: before=%+v during=%+v", seamBeforeFocus, seamDuringFocus)
	}
}

func TestToggleGroupOLEDHoverAndFocusCompose(t *testing.T) {
	b := ui.NewSignal(false)
	i := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(16),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "b", Label: "Bold", Icon: icons.Bold(), On: b},
				{ID: "i", Label: "Italic", Icon: icons.Italic(), On: i},
			}, button.ToggleGroupOptions{
				Label:    prop.Str("Formatting"),
				IconOnly: true,
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tok := tt.Tokens().Peek()

	// Tab onto unselected Bold so keyboard FocusVisible is active.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Bold") {
		t.Fatal("Tab did not focus Bold")
	}
	bold := tt.MustAccessByRole(ui.RoleToggleButton, "Bold")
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

	// Hover Bold while keeping keyboard FocusVisible active: both OLED
	// 1-DIP hover border and 2-DIP inset focus ring must paint with a gap.
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if !tt.Focused("Bold") {
		t.Fatal("hovering dropped keyboard focus from Bold")
	}
	bothOuter := tt.Image().RGBAAt(outerX, outerY)
	bothInner := tt.Image().RGBAAt(focusX, focusY)
	if !closeColor(bothOuter, wantHover) {
		t.Fatalf("hovered+focused OLED outer border = %v, want GhostBorderHover %v", bothOuter, wantHover)
	}
	if !closeColor(bothInner, wantFocus) {
		t.Fatalf("hovered+focused OLED inner focus ring = %v, want Focus.Ring %v", bothInner, wantFocus)
	}
	if gap := tt.Image().RGBAAt(outerX, outerY+1); gap != focusOnlyOuter {
		t.Fatalf("hover and focus strokes merged: gap=%v want track %v", gap, focusOnlyOuter)
	}
}

// BenchmarkToggleGroupWarmFrame measures steady-state warm frames for
// ToggleGroup without changing toggle states.
func BenchmarkToggleGroupWarmFrame(b *testing.B) {
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(true)
	underline := ui.NewSignal(false)
	items := []button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: underline},
	}
	tt := testkit.New(b, func() {
		button.ToggleGroup(items, button.ToggleGroupOptions{Label: prop.Str("Formatting"), IconOnly: true})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
	tt.Advance(time.Second)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkToggleGroupPaintStep(b *testing.B) {
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(false)
	underline := ui.NewSignal(false)
	items := []button.ToggleItem{
		{ID: "b", Label: "Bold", Icon: icons.Bold(), On: bold},
		{ID: "i", Label: "Italic", Icon: icons.Italic(), On: italic},
		{ID: "u", Label: "Underline", Icon: icons.Underline(), On: underline},
	}
	tt := testkit.New(b, func() {
		button.ToggleGroup(items, button.ToggleGroupOptions{Label: prop.Str("Formatting"), IconOnly: true})
	}, testkit.WithSize(320, 100))
	b.ReportAllocs()
	for b.Loop() {
		if !testkit.MotionPending(tt) {
			b.StopTimer()
			tt.MustClick("Italic")
			if !testkit.MotionPending(tt) {
				b.Fatal("click did not start a paint tail")
			}
			b.StartTimer()
		}
		tt.Advance(time.Second / 60)
	}
}

func TestToggleGroupReleaseAfterAncestorDisabled(t *testing.T) {
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			button.ToggleGroup([]button.ToggleItem{{ID: "pin", Label: "Pin", On: on}}, button.ToggleGroupOptions{
				OnChange: func(string, bool) { changes++ },
			})
		})
	}, testkit.WithSize(300, 130))
	pin := tt.MustAccessByRole(ui.RoleToggleButton, "Pin")
	b := pin.Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	if on.Peek() || changes != 0 {
		t.Fatalf("disabled release toggled to %t, callbacks %d", on.Peek(), changes)
	}
}

func TestToggleGroupLightContrastAndHoverSeparation(t *testing.T) {
	onA := ui.NewSignal(true)
	onB := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(16),
			s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
		).Children(func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "case", Label: "Match case", Icon: icons.CaseSensitive(), On: onA},
				{ID: "regex", Label: "Regex", Icon: icons.Regex(), On: onB},
			}, button.ToggleGroupOptions{
				Label: prop.Str("Search flags"),
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	luma := func(c color.RGBA) float64 {
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	nodeA := tt.MustAccessByRole(ui.RoleToggleButton, "Match case")
	nodeB := tt.MustAccessByRole(ui.RoleToggleButton, "Regex")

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

	tt.MoveTo(ui.Point{X: nodeB.Bounds.X + nodeB.Bounds.W/2, Y: nodeB.Bounds.Y + nodeB.Bounds.H/2})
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
	rgbaToColor := func(px color.RGBA) s.Color {
		return s.RGBA(px.R, px.G, px.B, float32(px.A)/255)
	}

	for _, hc := range []bool{false, true} {
		name := "light"
		if hc {
			name = "light-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			onCase := ui.NewSignal(false)
			onWord := ui.NewSignal(false)
			onRegex := ui.NewSignal(false)
			onLocked := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					button.ToggleGroup([]button.ToggleItem{
						{ID: "case", Label: "Match case", On: onCase},
						{ID: "word", Label: "Whole word", On: onWord},
						{ID: "regex", Label: "Regex", On: onRegex},
						{ID: "locked", Label: "Locked", On: onLocked, Disabled: true},
					}, button.ToggleGroupOptions{
						Label: prop.Str("Search options"),
					})
				})
			}, testkit.WithSize(560, 140), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode:         theme.AppearanceLight,
				HighContrast: hc,
			}), testkit.WithHighContrast(hc), testkit.WithReduceMotion(true))

			rectOf := func(label string) ui.Rect {
				t.Helper()
				return tt.MustAccessByRole(ui.RoleToggleButton, label).Bounds
			}

			beforeCase := rectOf("Match case")
			beforeWord := rectOf("Whole word")
			beforeRegex := rectOf("Regex")

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !onCase.Peek() {
				t.Fatal("Space did not activate Match case")
			}

			afterCase := rectOf("Match case")
			afterWord := rectOf("Whole word")
			afterRegex := rectOf("Regex")
			if afterCase != beforeCase || afterWord != beforeWord || afterRegex != beforeRegex {
				t.Fatalf("toggling natural-width text button shifted bounds: before=(%v, %v, %v) after=(%v, %v, %v)",
					beforeCase, beforeWord, beforeRegex, afterCase, afterWord, afterRegex)
			}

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

			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !onWord.Peek() {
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

			lockedRect := rectOf("Locked")
			_ = tt.Click("Locked")
			tt.Frame()
			if !onLocked.Peek() {
				t.Fatal("disabled toggle item changed state on click")
			}
			lockedFillPx := tt.Image().RGBAAt(int(lockedRect.X+lockedRect.W-6), int(lockedRect.Y+6))
			if lockedFillPx == activeFillPx {
				t.Fatalf("disabled active item fill %v indistinguishable from enabled active fill %v", lockedFillPx, activeFillPx)
			}
		})
	}
}

func TestToggleGroupJoinedTextLocalHoverAndPressFeedbackAcrossModes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, rtl := range []bool{false, true} {
			dirName := "ltr"
			if rtl {
				dirName = "rtl"
			}
			t.Run(fmt.Sprintf("%s/%s", mode, dirName), func(t *testing.T) {
				onCase := ui.NewSignal(true)
				onWord := ui.NewSignal(true)
				onRegex := ui.NewSignal(true)
				groupDis := ui.NewSignal(false)
				var outsideEl ui.Element

				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					col := ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(16), s.Gap(12),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					)
					if rtl {
						col.Direction(ui.RightToLeft)
					}
					col.Children(func() {
						button.ToggleGroup([]button.ToggleItem{
							{ID: "case", Label: "Match Case", Icon: icons.CaseSensitive(), On: onCase},
							{ID: "word", Label: "Whole Word", Icon: icons.WholeWord(), On: onWord},
							{ID: "regex", Label: "Regex", Icon: icons.Regex(), On: onRegex},
						}, button.ToggleGroupOptions{
							Label: prop.Str("Search options"),
						}).Disabled(groupDis)
						outsideEl = ui.Box().Style(s.Size(24, 24))
					})
				}, testkit.WithSize(520, 160), testkit.WithMode(mode), testkit.WithReduceMotion(true))

				rCase := tt.MustAccessByRole(ui.RoleToggleButton, "Match Case").Bounds
				rWord := tt.MustAccessByRole(ui.RoleToggleButton, "Whole Word").Bounds
				rRegex := tt.MustAccessByRole(ui.RoleToggleButton, "Regex").Bounds
				restPt := outsideEl.LayoutBounds().Center()

				// Sample clear interior pixels inside each cell (clear of OLED focus ring and icon/text).
				interiorOf := func(r ui.Rect) color.RGBA {
					return tt.Image().RGBAAt(int(r.X+5), int(r.Y+5))
				}
				seamBetween := func(a, b ui.Rect) color.RGBA {
					left, right := a, b
					if left.X > right.X {
						left, right = right, left
					}
					return tt.Image().RGBAAt(int((left.X+left.W+right.X)/2), int(left.Y+left.H/2))
				}

				tt.MoveTo(restPt)
				tt.Frame()
				restCase := interiorOf(rCase)
				restWord := interiorOf(rWord)
				restRegex := interiorOf(rRegex)
				restSeamCW := seamBetween(rCase, rWord)
				restSeamWR := seamBetween(rWord, rRegex)
				if restCase != restWord || restWord != restRegex {
					t.Fatalf("resting joined run not uniform: case=%v word=%v regex=%v", restCase, restWord, restRegex)
				}
				if restSeamCW != restWord || restSeamWR != restWord {
					t.Fatalf("resting joined seams broken: seamCW=%v seamWR=%v fill=%v", restSeamCW, restSeamWR, restWord)
				}

				// Hovering middle Whole Word gives local feedback ONLY on Whole Word with zero rebuilds.
				tt.AssertBudget("hover joined text item", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					tt.MoveTo(rWord.Center())
					tt.Frame()
				})
				hoverCase := interiorOf(rCase)
				hoverWord := interiorOf(rWord)
				hoverRegex := interiorOf(rRegex)
				if hoverWord == restWord {
					t.Fatalf("hovering active joined text item produced no local feedback: %v", hoverWord)
				}
				if hoverCase != restCase || hoverRegex != restRegex {
					t.Fatalf("hovering Whole Word leaked onto neighbors: case=%v(want %v) regex=%v(want %v)", hoverCase, restCase, hoverRegex, restRegex)
				}
				if seamBetween(rCase, rWord) != restSeamCW || seamBetween(rWord, rRegex) != restSeamWR {
					t.Fatalf("hovering Whole Word altered shared bridges: cw=%v(want %v) wr=%v(want %v)",
						seamBetween(rCase, rWord), restSeamCW, seamBetween(rWord, rRegex), restSeamWR)
				}

				// Pressing Whole Word gives a distinct local pressed step without affecting neighbors.
				tt.Press(rWord.Center(), 0)
				pressWord := interiorOf(rWord)
				if pressWord == hoverWord || pressWord == restWord {
					t.Fatalf("pressing active joined text item did not step beyond hover: rest=%v hover=%v press=%v", restWord, hoverWord, pressWord)
				}
				if interiorOf(rCase) != restCase || interiorOf(rRegex) != restRegex {
					t.Fatalf("pressing Whole Word leaked onto neighbors: case=%v regex=%v", interiorOf(rCase), interiorOf(rRegex))
				}

				// Canceling press off-element keeps item active and restores clean resting fill.
				tt.Release(restPt)
				tt.Frame()
				if !onWord.Peek() {
					t.Fatal("off-element release unexpectedly toggled Whole Word")
				}
				if interiorOf(rWord) != restWord {
					t.Fatalf("after pointer left, Whole Word did not return to resting fill: got=%v want=%v", interiorOf(rWord), restWord)
				}

				// Keyboard Space hold shows pressed feedback off-pointer and survives
				// pointer leave, while focus indicator stays distinct over hover.
				tt.Key(0, ui.KeyRight)
				tt.Key(0, ui.KeyLeft)
				if !tt.Focused("Whole Word") {
					t.Fatal("expected keyboard focus on Whole Word")
				}
				tt.KeyPress(0, ui.KeySpace)
				if got := interiorOf(rWord); got != pressWord {
					t.Fatalf("Space hold off-pointer missing pressed feedback: got=%v want=%v", got, pressWord)
				}
				tt.MoveTo(rWord.Center())
				tt.MoveTo(restPt)
				if got := interiorOf(rWord); got != pressWord {
					t.Fatalf("pointer leave cleared keyboard Space pressed feedback: got=%v want=%v", got, pressWord)
				}
				tt.KeyRelease(0, ui.KeySpace)
				if onWord.Peek() {
					t.Fatal("Space release did not toggle Whole Word off")
				}
				tt.Key(0, ui.KeySpace)
				if !onWord.Peek() {
					t.Fatal("second Space did not restore Whole Word active state")
				}

				// Secondary button on a neighbor stealing capture must clear pointer press feedback.
				tt.Press(rWord.Center(), 0)
				tt.PressButton(rRegex.Center(), 1, 1)
				tt.Release(rRegex.Center())
				tt.ReleaseButton(rRegex.Center(), 1)
				if !onWord.Peek() {
					t.Fatal("secondary capture steal unexpectedly toggled Whole Word")
				}
				if interiorOf(rWord) != restWord {
					t.Fatalf("Whole Word pressed fill stuck after secondary capture steal: got=%v want=%v", interiorOf(rWord), restWord)
				}
				tt.MoveTo(rWord.Center())
				if got := interiorOf(rWord); got != hoverWord {
					t.Fatalf("hover after secondary capture steal got=%v want hover=%v", got, hoverWord)
				}
				tt.Key(0, ui.KeyRight)
				tt.Key(0, ui.KeyLeft)
				tt.Frame()
				hoverFocusPx := interiorOf(rWord)
				img := tt.Image()
				bestContrast := 0.0
				rgbaToColor := func(px color.RGBA) s.Color { return s.RGB(px.R, px.G, px.B) }
				if mode == theme.AppearanceBlack {
					for x := int(rWord.X + 4); x < int(rWord.X+rWord.W-4); x++ {
						for _, y := range []int{int(rWord.Y + 1), int(rWord.Y + 2)} {
							if c := theme.ContrastRatio(rgbaToColor(img.RGBAAt(x, y)), rgbaToColor(hoverFocusPx)); c > bestContrast {
								bestContrast = c
							}
						}
					}
				} else {
					for x := int(rWord.X + rWord.W/2 - 10); x <= int(rWord.X+rWord.W/2+10); x++ {
						for y := int(rWord.Y + rWord.H - 5); y <= int(rWord.Y+rWord.H-1); y++ {
							if c := theme.ContrastRatio(rgbaToColor(img.RGBAAt(x, y)), rgbaToColor(hoverFocusPx)); c > bestContrast {
								bestContrast = c
							}
						}
					}
				}
				if bestContrast < theme.ContrastNonText {
					t.Fatalf("focused+hovered joined item focus indicator contrast %.2f < %.1f", bestContrast, theme.ContrastNonText)
				}

				// Disabled group suppresses local hover/press feedback and stays idle.
				tt.MoveTo(restPt)
				groupDis.Set(true)
				tt.Frame()
				disRest := interiorOf(rWord)
				tt.MoveTo(rWord.Center())
				tt.Frame()
				if interiorOf(rWord) != disRest {
					t.Fatalf("disabled group painted hover feedback: rest=%v hover=%v", disRest, interiorOf(rWord))
				}
				if testkit.MotionPending(tt) {
					t.Fatal("settled ToggleGroup has pending motion frames")
				}
			})
		}
	}

	// Light non-high-contrast active ink must keep ContrastNormalText across rest,
	// hover, and pressed fills even under a low-contrast custom accent like #5C5C5C.
	rgbaToColor := func(px color.RGBA) s.Color { return s.RGB(px.R, px.G, px.B) }
	for _, tc := range []struct {
		name   string
		accent s.Color
	}{
		{"light/default-ink-contrast", s.Transparent},
		{"light/accent-5c5c5c-ink-contrast", s.Hex("#5C5C5C")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			onCase := ui.NewSignal(true)
			onWord := ui.NewSignal(true)
			var outsideEl ui.Element

			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16), s.Gap(12),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					button.ToggleGroup([]button.ToggleItem{
						{ID: "case", Label: "Match Case", On: onCase},
						{ID: "word", Label: "Whole Word", On: onWord},
					}, button.ToggleGroupOptions{
						Label: prop.Str("Search options"),
					})
					outsideEl = ui.Box().Style(s.Size(24, 24))
				})
			}, testkit.WithSize(420, 140), testkit.WithAppearanceOptions(theme.AppearanceOptions{
				Mode:   theme.AppearanceLight,
				Accent: tc.accent,
			}), testkit.WithReduceMotion(true))

			rWord := tt.MustAccessByRole(ui.RoleToggleButton, "Whole Word").Bounds
			restPt := outsideEl.LayoutBounds().Center()
			checkInkContrast := func(phase string) {
				t.Helper()
				img := tt.Image()
				bg := rgbaToColor(img.RGBAAt(int(rWord.X+5), int(rWord.Y+5)))
				best := 0.0
				var ink s.Color
				for y := int(rWord.Y) + 4; y < int(rWord.Y+rWord.H)-4; y++ {
					for x := int(rWord.X) + 4; x < int(rWord.X+rWord.W)-4; x++ {
						c := rgbaToColor(img.RGBAAt(x, y))
						if ratio := theme.ContrastRatio(c, bg); ratio > best {
							best = ratio
							ink = c
						}
					}
				}
				if best < theme.ContrastNormalText {
					t.Errorf("%s active text contrast %.2f < %.1f (bg=%v ink=%v)", phase, best, theme.ContrastNormalText, bg, ink)
				}
			}

			tt.MoveTo(restPt)
			checkInkContrast("rest")
			tt.MoveTo(rWord.Center())
			checkInkContrast("hover")
			tt.Press(rWord.Center(), 0)
			checkInkContrast("press")
			tt.Release(restPt)
		})
	}
}

func TestToggleGroupNarrowRow(t *testing.T) {
	for _, live := range []bool{false, true} {
		items := []button.ToggleItem{
			{ID: "one", Label: "First option", On: ui.NewSignal(false)},
			{ID: "two", Label: "Second option", On: ui.NewSignal(false)},
			{ID: "three", Label: "Third option", On: ui.NewSignal(false)},
		}
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(220)).Children(func() {
				if live {
					button.ToggleGroup(ui.NewSignalFunc(items, nil), button.ToggleGroupOptions{})
				} else {
					button.ToggleGroup(items, button.ToggleGroupOptions{})
				}
				ui.Button("After").Style(s.Width(64), s.NoShrink(true))
			})
		}, testkit.WithSize(220, 110), testkit.WithReduceMotion(true))
		h.Frame()
		end := h.MustFind("After").X
		for _, it := range items {
			r := h.MustAccessByRole(ui.RoleToggleButton, it.Label).Bounds
			if r.W < button.Medium.Height() || r.X+r.W > end || r.X < 0 {
				t.Errorf("item %q outside available width %v: %v", it.Label, end, r)
				continue
			}
			img := h.Image()
			bg := img.RGBAAt(int(r.X+2), int(r.Center().Y))
			ink := 0
			for y := int(r.Y) + 5; y < int(r.Y+r.H)-5; y++ {
				for x := int(r.X) + 4; x < int(r.X+r.W)-4; x++ {
					if img.RGBAAt(x, y) != bg {
						ink++
					}
				}
			}
			if ink == 0 {
				t.Errorf("no visible label pixels in %v", r)
			}
		}
		last := h.MustAccessByRole(ui.RoleToggleButton, items[2].Label).Bounds
		x, y := int(last.Center().X), int(last.Y+last.H-3)
		rest := h.Image().RGBAAt(x, y)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnd)
		if !h.Focused(items[2].Label) {
			t.Fatal("End did not focus the last visible item")
		}
		if h.Image().RGBAAt(x, y) == rest {
			t.Error("End focus indicator is not visible")
		}
		h.Key(0, ui.KeySpace)
		h.Key(0, ui.KeyLeft)
		if !items[2].On.Peek() || !h.Focused(items[1].Label) {
			t.Fatal("narrow group lost keyboard navigation")
		}
		h.Key(0, ui.KeyTab)
		if err := h.Hover(items[0].Label); err != nil {
			t.Fatal(err)
		}
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, items[0].Label); !ok {
			t.Error("missing full label tooltip")
		}
		h.AssertClean()
	}
}

func TestAsyncToggleNeighbor(t *testing.T) {
	for _, first := range []bool{false, true} {
		t.Run(fmt.Sprintf("first=%t", first), func(t *testing.T) {
			var src *ui.AsyncSource[bool]
			h := testkit.New(t, func() {
				input, supply := ui.NewAsyncSource[bool]()
				src = supply
				button.ToggleGroup([]button.ToggleItem{
					{ID: "bold", Label: "Bold", On: ui.NewSignal(true)},
					{ID: "italic", Label: "Italic", On: input},
				}, button.ToggleGroupOptions{})
			}, testkit.WithSize(200, 80), testkit.WithReduceMotion(true))
			h.Frame()
			bounds := h.MustAccessByRole(ui.RoleToggleButton, "Bold").Bounds
			pending := testkit.CropRGBA(h.Image(), bounds)
			src.Resolve(first)
			h.Frame()
			resolved := slices.Clone(h.Image().Pix)
			src.Resolve(!first)
			h.Frame()
			src.Resolve(first)
			h.Frame()
			if !first && !testkit.ImagesEqual(pending, testkit.CropRGBA(h.Image(), bounds)) {
				t.Error("pending neighbor hid the existing selection")
			}
			if !slices.Equal(resolved, h.Image().Pix) {
				t.Fatal("selected neighbor differs after equivalent update")
			}
		})
	}
}
