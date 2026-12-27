package tag_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpinningIconPaintAvailability(t *testing.T) {
	for _, kind := range []string{"tag", "checkable"} {
		t.Run(kind, func(t *testing.T) {
			on := ui.NewSignal(true)
			paused := ui.NewSignal("")
			left := ui.NewSignal(float32(0))
			top := ui.NewSignal(float32(0))
			const clipW, clipH = float32(160), float32(64)

			tt := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					scroll := ui.ScrollView().
						Style(s.Size(s.Px(clipW), s.Px(clipH)), s.Overflow(s.ScrollBoth)).
						Scrollbars(false)
					scroll.Disabled(func() bool { return paused.Get() == "ancestor" || paused.Get() == "late ancestor" })
					scroll.Children(func() {
						o := tag.Options{
							Icon: icons.ArrowRight,
							Spin: prop.True,
						}
						var el ui.Element
						if kind == "tag" {
							el = tag.Tag("Active", o)
						} else {
							el = tag.CheckableTag(on, "Active", o)
						}
						el.Style(
							s.Position(s.Absolute),
							s.Dynamic(func() s.Attr { return s.Of(s.Left(left.Get()), s.Top(top.Get())) }),
						)
						if kind == "tag" {
							// Chained disabled applied after construction.
							el.Disabled(func() bool { return paused.Get() == "explicit" || paused.Get() == "chained" })
						} else {
							el.Disabled(func() bool { return paused.Get() == "explicit" || paused.Get() == "chained" })
						}
					})
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"} {
				paused.Set(reason)
				switch reason {
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					tt.SetWindowHidden(true)
				case "past right":
					left.Set(clipW + 2)
				case "past bottom":
					top.Set(clipH + 2)
				}
				tt.SettleFrames(2)
				if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
					t.Fatalf("%s: expected zero timers/frames when paused, got timers=%d frameRequested=%v animating=%v",
						reason, tt.Timers(), tt.FrameRequested(), tt.Animating())
				}
				beforePainted := tt.Stats().Painted
				tt.Advance(250 * time.Millisecond)
				if got := tt.Stats().Painted - beforePainted; got != 0 {
					t.Fatalf("%s: %d extra painted nodes while paused", reason, got)
				}

				paused.Set("")
				left.Set(0)
				top.Set(0)
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				tt.Frame()
				beforePainted = tt.Stats().Painted
				tt.Advance(250 * time.Millisecond)
				if tt.Stats().Painted == beforePainted {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		tt := testkit.New(t, func() {
			motion.Adopt(ui.NewSignal(motion.Policy{MaxFPS: fps}))
			ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				tag.Tag("Spin", tag.Options{Icon: icons.ArrowRight, Spin: prop.True})
			})
		}, testkit.WithSize(400, 250))

		tt.Advance(time.Second)
		// Pure paint budget during a full second of spinning: zero Made, zero Measured.
		delta := tt.AssertBudget("spinning tag 1s budget", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			tt.Advance(time.Second)
		})
		want := 20
		if fps == 2 {
			want = 2
		}
		if delta.Frames != want {
			t.Errorf("MaxFPS=%v: got %d wakeups in one second, want %d", fps, delta.Frames, want)
		}
	}
}

func TestSpinAndLinkDecorAvoidPerFrameToneRecompute(t *testing.T) {
	t.Run("tag_spin", func(t *testing.T) {
		toneReads := 0
		toneSig := ui.NewSignal(tag.Brand)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				tag.Tag("Spinning", tag.Options{
					Tone: func() tag.Tone {
						toneReads++
						return toneSig.Get()
					},
					Variant: tag.Outline,
					Icon:    icons.ArrowRight,
					Spin:    prop.True,
				})
			})
		}, testkit.WithSize(240, 80))

		tt.Advance(time.Second)
		toneReads = 0
		tt.Advance(time.Second)
		if toneReads != 0 {
			t.Fatalf("spinning Outline Tag called Tone getter %d times during 1s of stable paint, want 0", toneReads)
		}
		// Dynamic tone update must still apply.
		toneSig.Set(tag.Danger)
		tt.Frame()
		if toneReads == 0 {
			t.Fatal("dynamic Tone update did not recompute Tag colors")
		}
	})

	t.Run("checkable_unchecked_and_spin", func(t *testing.T) {
		on := ui.NewSignal(false)
		toneReads := 0
		colorReads := 0
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				tag.CheckableTag(on, "Filter", tag.Options{
					Tone: func() tag.Tone {
						toneReads++
						return tag.Brand
					},
					Color: func() s.Color {
						colorReads++
						return s.Color{}
					},
					Variant: tag.Outline,
					Icon:    icons.ArrowRight,
					Spin:    prop.True,
				})
			})
		}, testkit.WithSize(240, 80))

		if toneReads != 0 || colorReads != 0 {
			t.Fatalf("unchecked CheckableTag read active color getters: tone=%d color=%d, want 0, 0", toneReads, colorReads)
		}
		on.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		toneReads, colorReads = 0, 0
		tt.Advance(time.Second)
		if toneReads != 0 || colorReads != 0 {
			t.Fatalf("spinning CheckableTag read color getters during 1s of stable paint: tone=%d color=%d, want 0, 0", toneReads, colorReads)
		}
	})

	t.Run("link_tag_press_decor", func(t *testing.T) {
		toneReads := 0
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				tag.LinkTag("Docs", "https://example.com", tag.LinkTagOptions{
					Tone: func() tag.Tone {
						toneReads++
						return tag.Brand
					},
					Variant:  tag.Outline,
					Icon:     icons.ArrowRight,
					External: true,
				})
			})
		}, testkit.WithSize(240, 80))

		tt.Advance(time.Second)
		pt := tt.MustAccessByRole(ui.RoleLink, "Docs").Bounds.Center()
		toneReads = 0
		tt.Press(pt, 0)
		tt.Advance(time.Second)
		tt.Release(pt)
		if toneReads != 0 {
			t.Fatalf("LinkTag decor called Tone getter %d times during press/animation paint, want 0", toneReads)
		}
	})

	t.Run("scoped_themed_switch_still_updates_icon", func(t *testing.T) {
		dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
		light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
		scoped := ui.NewSignal(light)
		checkedDyn := ui.NewSignal(true)
		checkedRef := ui.NewSignal(true)
		var dynTag, dynCheck, dynLink ui.Element
		var refTag, refCheck, refLink ui.Element

		mountChildren := func(checked *ui.Signal[bool], outTag, outCheck, outLink *ui.Element) {
			*outTag = tag.Tag("Spin", tag.Options{
				Tone:    func() tag.Tone { return tag.Brand },
				Variant: tag.Outline,
				Icon:    icons.Check,
				Spin:    prop.True,
			})
			*outCheck = tag.CheckableTag(checked, "Filter", tag.Options{
				Tone:    func() tag.Tone { return tag.Brand },
				Variant: tag.Outline,
				Icon:    icons.Check,
				Spin:    prop.True,
			})
			*outLink = tag.LinkTag("Docs", "https://example.com", tag.LinkTagOptions{
				Tone:     func() tag.Tone { return tag.Brand },
				Variant:  tag.Outline,
				Icon:     icons.Check,
				External: true,
			})
		}

		tt := testkit.New(t, func() {
			// Stack identical columns so both icons have the same subpixel origin.
			ui.Column().Style(s.Gap(16)).Children(func() {
				ui.Themed(scoped).Style(s.Padding(12), s.Gap(8)).Children(func() {
					mountChildren(checkedDyn, &dynTag, &dynCheck, &dynLink)
				})
				ui.Themed(dark).Style(s.Padding(12), s.Gap(8)).Children(func() {
					mountChildren(checkedRef, &refTag, &refCheck, &refLink)
				})
			})
		}, testkit.WithSize(210, 320), testkit.WithReduceMotion(true))

		snapshot := func(src *image.RGBA) *image.RGBA {
			cp := image.NewRGBA(src.Bounds())
			copy(cp.Pix, src.Pix)
			return cp
		}
		diffRegion := func(a, b *image.RGBA, ra, rb ui.Rect) int {
			w, h := int(min(ra.W, rb.W)), int(min(ra.H, rb.H))
			diff := 0
			for dy := range h {
				for dx := range w {
					if a.RGBAAt(int(ra.X)+dx, int(ra.Y)+dy) != b.RGBAAt(int(rb.X)+dx, int(rb.Y)+dy) {
						diff++
					}
				}
			}
			return diff
		}
		leadingRect := func(el ui.Element) ui.Rect {
			b := el.Bounds()
			return ui.Rect{X: b.X + 4, Y: b.Y + 4, W: 18, H: b.H - 8}
		}
		trailingRect := func(el ui.Element) ui.Rect {
			b := el.Bounds()
			return ui.Rect{X: b.X + b.W - 22, Y: b.Y + 4, W: 18, H: b.H - 8}
		}

		before := snapshot(tt.Image())
		scoped.Set(dark)
		tt.Frame()
		after := tt.Image()

		for _, tc := range []struct {
			name string
			dyn  ui.Rect
			ref  ui.Rect
		}{
			{"tag_leading", leadingRect(dynTag), leadingRect(refTag)},
			{"checkable_leading", leadingRect(dynCheck), leadingRect(refCheck)},
			{"link_leading", leadingRect(dynLink), leadingRect(refLink)},
			{"link_external", trailingRect(dynLink), trailingRect(refLink)},
		} {
			if d := diffRegion(before, after, tc.dyn, tc.dyn); d == 0 {
				t.Errorf("%s icon region did not change after scoped theme switch", tc.name)
			}
			if d := diffRegion(after, after, tc.dyn, tc.ref); d != 0 {
				t.Errorf("%s icon region had %d mismatched pixels vs static dark reference", tc.name, d)
			}
		}
	})
}

func TestSpinUnrepresentableInterval(t *testing.T) {
	h := testkit.New(t, func() {
		motion.Adopt(ui.NewSignal(motion.Policy{MaxFPS: 1e-15}))
		tag.Tag("Slow", tag.Options{Spin: prop.True, Icon: icons.Layers})
	})
	h.SettleFrames(2)
	if h.Timers() != 0 {
		t.Fatal("unrepresentable interval restored normal cadence")
	}
}
