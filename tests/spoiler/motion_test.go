package spoiler_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spoiler"
)

func TestConcealedMotionPaintsWithoutRebuildingAndPauses(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		var state spoiler.State
		options := spoiler.Options{Label: "Account", Variant: variant}
		builds := 0
		offscreen := false
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Scroll(c).Size(300, 100).Children(func() {
				if offscreen {
					ui.Box(c).Height(400).Shrink(0)
				}
				c.Key("account")
				spoiler.Text(c, &state, "reader@example.com", options)
			})
		}, 300, 100)
		tt.SetLocale("en")
		before, count := snapshot(t, tt), builds
		tt.Advance(240 * time.Millisecond)
		if bytes.Equal(before, snapshot(t, tt)) || builds != count || !tt.FramePending() {
			t.Fatalf("variant %d: concealed motion must repaint without rebuilding", variant)
		}
		if tt.HasText("reader@example.com") {
			t.Fatal("moving cover exposed the concealed value")
		}
		assertResting := func(reason string) {
			t.Helper()
			still, n := snapshot(t, tt), builds
			tt.Advance(time.Second)
			if !bytes.Equal(still, snapshot(t, tt)) || builds != n || tt.FramePending() {
				t.Fatalf("variant %d: motion continued %s", variant, reason)
			}
		}
		options.Disabled = true
		tt.Frame()
		assertResting("while disabled")
		options.Disabled = false
		offscreen = true
		tt.Frame()
		assertResting("outside the scroll viewport")
		offscreen = false
		tt.Frame()
		tt.Advance(140 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("concealed motion failed to resume in view")
		}
		state.Revealed = true
		tt.Frame()
		tt.Advance(time.Second)
		assertResting("after the reveal settled")
		state.Revealed = false
		tt.Frame()
		if tt.HasText("reader@example.com") {
			t.Fatal("reconcealment left readable text in its transition")
		}
		tt.Advance(time.Second)
		if !tt.FramePending() {
			t.Fatal("reconcealed cover failed to resume idle motion")
		}
		options.ReduceMotion = true
		tt.Frame()
		assertResting("with instance reduced motion")
		options.ReduceMotion = false
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		assertResting("with system reduced motion")
	}
}

func TestKeyboardRevealStartsAtReadingEdge(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		reveal := func(x float32, pointer bool) []byte {
			t.Helper()
			var state spoiler.State
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(16).Children(func() {
					spoiler.Text(c, &state, "A concealed field for the reveal wave", spoiler.Options{Label: "Field"})
				})
			}, 320, 160)
			tt.SetLocale("en")
			tt.SetDirection(direction)
			tt.Key(0, ui.KeyTab)
			if pointer {
				tt.ClickAt(x, 35)
			} else {
				tt.Move(x, 35)
				tt.Key(0, ui.KeyEnter)
			}
			if !state.Revealed {
				t.Fatal("activation did not disclose the field")
			}
			tt.Move(0, 0)
			tt.Advance(140 * time.Millisecond)
			return snapshot(t, tt)
		}
		if !bytes.Equal(reveal(65, false), reveal(204, false)) {
			t.Fatalf("direction %v: keyboard wave followed the hovering pointer", direction)
		}
		if bytes.Equal(reveal(65, true), reveal(204, true)) {
			t.Fatalf("direction %v: distinct pointer positions gave the same wave", direction)
		}
	}
}

func TestEnablingAndRevealingTogetherStartsTransition(t *testing.T) {
	for _, late := range []bool{false, true} {
		var state spoiler.State
		disabled := true
		tt := ui.NewTester(func(c *ui.Context) {
			e := spoiler.Text(c, &state, "A concealed field", spoiler.Options{Variant: spoiler.Veil, Disabled: disabled && !late})
			if disabled && late {
				e.Disabled(true)
			}
		}, 250, 60)
		disabled, state.Revealed = false, true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatalf("late=%t: previous disabled cover suppressed the new reveal", late)
		}
		tt.Advance(time.Second)
		if tt.FramePending() || !state.Revealed {
			t.Fatal("enabled reveal did not finish")
		}
	}
}

func TestRevealSettlesWhenMotionIsSuppressed(t *testing.T) {
	for _, scenario := range []string{"reduced", "disabled", "late disabled", "inactive", "retained hidden", "offscreen", "unmounted"} {
		t.Run(scenario, func(t *testing.T) {
			var state spoiler.State
			options := spoiler.Options{Label: "Field", Variant: spoiler.Veil}
			hidden, offscreen, unmounted, lateDisabled := false, false, false, false
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Scroll(c).Fill().Children(func() {
					if !unmounted {
						if offscreen {
							c.Key("spacer")
							ui.Box(c).Height(400).Shrink(0)
						}
						c.Key("host")
						ui.Column(c).Hidden(hidden).Children(func() {
							control := spoiler.Text(c, &state, "Original value", options)
							if lateDisabled {
								control.Disabled(true)
							}
						})
					}
				})
			}, 320, 120)
			tt.SetLocale("en")
			if err := tt.Click("Show Field"); err != nil {
				t.Fatal(err)
			}
			tt.Move(0, 0)
			tt.Advance(80 * time.Millisecond)
			switch scenario {
			case "reduced":
				options.ReduceMotion = true
			case "disabled":
				options.Disabled = true
			case "late disabled":
				lateDisabled = true
			case "inactive":
				tt.SetWindowActive(false)
			case "retained hidden":
				hidden = true
			case "offscreen":
				offscreen = true
			case "unmounted":
				unmounted = true
			}
			tt.Frame()
			// InView reads committed geometry, allowing one frame to observe a new clip.
			tt.Advance(50 * time.Millisecond)
			before := builds
			tt.Advance(100 * time.Millisecond)
			if tt.FramePending() || builds != before {
				t.Fatal("interrupted reveal kept requesting builds")
			}
			options.ReduceMotion, options.Disabled = false, false
			lateDisabled = false
			tt.SetWindowActive(true)
			hidden, offscreen, unmounted = false, false, false
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleButton, "Hide Field")
			if !ok || !info.Expanded || !state.Revealed {
				t.Fatal("host visibility was lost when the control returned")
			}
			if tt.FramePending() {
				t.Fatal("stale reveal animation resumed")
			}
		})
	}
}

func TestPixelCoverSubmitsOnlyVisibleCells(t *testing.T) {
	var state spoiler.State
	secret := strings.Repeat("Concealed material for a long document.\n", 450)
	ops := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.ScrollBoth(c).Size(260, 120).Children(func() {
			ui.Column(c).Width(1400).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				// Count scene submissions, including offscreen fills. Read
				// the public Painter's native scene without changing it.
				ops = reflect.ValueOf(p).Elem().FieldByName("s").Elem().FieldByName("Ops").Len()
			}).Children(func() {
				spoiler.Text(c, &state, secret, spoiler.Options{Label: "Field", Width: 1400, Variant: spoiler.Pixel})
			})
		})
	}, 270, 130)
	tt.Advance(240 * time.Millisecond)
	if ops < 100 || ops > 1500 {
		t.Fatalf("clip of 260×120 submitted %d draw operations, want only visible cells", ops)
	}
	if tt.HasText(secret) || state.Revealed || !tt.FramePending() {
		t.Fatal("the large value did not stay concealed with ambient paint enabled")
	}
}

func TestPixelHoverFollowsPointerInRTL(t *testing.T) {
	var state spoiler.State
	var box ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Direction(ui.RightToLeft).Children(func() {
			box = spoiler.Text(c, &state, "Hidden", spoiler.Options{Width: 240, Variant: spoiler.Pixel, ReduceMotion: true}).Bounds()
		})
	}, 260, 60)
	tt.Frame()
	x, y := int(box.X)+135, int(box.Y)+14
	tt.Move(float32(x-60), float32(y))
	before := bytes.Clone(tt.Image().Pix)
	tt.Move(float32(x), float32(y))
	img := tt.Image()
	change := func(center int) int {
		sum := 0
		for py := y - 6; py < y+6; py++ {
			for px := center - 8; px < center+8; px++ {
				i := img.PixOffset(px, py)
				sum += int(max(before[i], img.Pix[i]) - min(before[i], img.Pix[i]))
			}
		}
		return sum
	}
	if at, offset := change(x), change(x+32); at <= offset {
		t.Fatalf("hover intensity change at pointer = %d, at offset = %d", at, offset)
	}
}
