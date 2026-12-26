package segmented_test

import (
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Sample the actual selected face above the labels, within the native track.
func segmentedFaceCenter(t *testing.T, tt *testkit.Harness) float64 {
	t.Helper()
	group := tt.MustAccessByRole(ui.RoleRadioGroup, "Motion")
	img := tt.Image()
	tok := theme.TokensFor(theme.Theme(false))
	face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
	dimmedFace := theme.Composite(tok.Disabled.Surface, tok.Surface.Base)
	sum, count := 0.0, 0
	y := int(group.Bounds.Y) + 9
	for x := int(group.Bounds.X) + 4; x < int(group.Bounds.X+group.Bounds.W)-4; x++ {
		p := img.RGBAAt(x, y)
		activeMatch := absChannel(p.R, face.R) <= 1 && absChannel(p.G, face.G) <= 1 && absChannel(p.B, face.B) <= 1
		dimmedMatch := absChannel(p.R, dimmedFace.R) <= 1 && absChannel(p.G, dimmedFace.G) <= 1 && absChannel(p.B, dimmedFace.B) <= 1
		if activeMatch || dimmedMatch {
			sum += float64(x)
			count++
		}
	}
	if count == 0 {
		t.Fatal("no selected face on actual track")
	}
	return sum / float64(count)
}

func absChannel(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

func saveSegmentedFrame(t *testing.T, tt *testkit.Harness, name string) {
	t.Helper()
	dir := os.Getenv("MILA_SEGMENTED_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestSegmentedFaceTravelRetargetResizeAndReduction(t *testing.T) {
	selected := ui.NewSignal("a")
	reduced := ui.NewSignal(false)
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			ui.Column().Hidden(hidden).Children(func() {
				theme.WithReducedMotion(reduced, func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "a", Label: "Day"},
						{ID: "b", Label: "Longer week"},
						{ID: "c", Label: "Month"},
					}, segmented.Options{
						Label: prop.Str("Motion"),
					})
				})
			})
		})
	}, testkit.WithSize(520, 160))

	a := radioMotionBounds(t, tt, "Day")
	b := radioMotionBounds(t, tt, "Longer week")
	labelInk := segmentedLabelInk(tt, a)
	start := segmentedFaceCenter(t, tt)
	if math.Abs(start-float64(a.X+a.W/2)) > 2 || tt.Animating() {
		t.Fatalf("initial face does not rest on selection: start=%.1f want=%.1f animating=%v", start, float64(a.X+a.W/2), tt.Animating())
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatalf("initial face did not settle to zero pending frames")
	}
	tt.MustClick("Longer week")
	afterClick := segmentedFaceCenter(t, tt)
	if afterClick < start-2 || afterClick > start+12 || afterClick >= float64(b.X+b.W/2)-20 {
		t.Fatalf("face jumped at transition start: got=%.1f start=%.1f bCenter=%.1f", afterClick, start, float64(b.X+b.W/2))
	}
	if segmentedLabelInk(tt, a) < labelInk*8/10 {
		t.Fatal("moving face occludes adjacent label")
	}
	saveSegmentedFrame(t, tt, "motion-000ms")

	// Steady animation frames must be pure paint: Made == 0 and Measured == 0.
	tt.AssertBudget("steady thumb slide", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	})

	middle := segmentedFaceCenter(t, tt)
	if middle <= start+3 || middle >= float64(b.X+b.W/2)-3 {
		t.Fatalf("no intermediate face: %.1f (start=%.1f bCenter=%.1f)", middle, start, float64(b.X+b.W/2))
	}
	saveSegmentedFrame(t, tt, "motion-080ms")
	tt.MustClick("Month")
	cBox := radioMotionBounds(t, tt, "Month")
	retarget := segmentedFaceCenter(t, tt)
	if retarget < middle-2 || retarget > middle+20 || retarget >= float64(cBox.X+cBox.W/2)-20 {
		t.Fatalf("retarget did not continue smoothly from present position: got=%.1f middle=%.1f target=%.1f", retarget, middle, float64(cBox.X+cBox.W/2))
	}
	tt.Advance(2 * time.Second)
	last := radioMotionBounds(t, tt, "Month")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(last.X+last.W/2)) > 2 || tt.FrameRequested() {
		t.Fatalf("face did not settle on target: got=%.1f want=%.1f pending=%v", segmentedFaceCenter(t, tt), float64(last.X+last.W/2), tt.FrameRequested())
	}
	saveSegmentedFrame(t, tt, "motion-settled")
	tt.Resize(390, 160)
	last = radioMotionBounds(t, tt, "Month")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(last.X+last.W/2)) > 2 || tt.FrameRequested() {
		t.Fatal("resize restarted motion")
	}
	reduced.Set(true)
	tt.Frame()
	tt.MustClick("Day")
	a = radioMotionBounds(t, tt, "Day")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(a.X+a.W/2)) > 2 || tt.FrameRequested() {
		t.Fatal("scoped reduction did not place face immediately")
	}
	hidden.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("hidden control requests frames")
	}
}

func segmentedLabelInk(tt *testkit.Harness, r ui.Rect) int {
	img := tt.Image()
	count := 0
	for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
		for x := int(r.X) + 10; x < int(r.X+r.W)-10; x++ {
			p := img.RGBAAt(x, y)
			if p.R < 180 && p.G < 180 && p.B < 180 {
				count++
			}
		}
	}
	return count
}

func radioMotionBounds(t *testing.T, tt *testkit.Harness, label string) ui.Rect {
	t.Helper()
	return tt.MustAccessByRole(ui.RoleRadio, label).Bounds
}

func TestSegmentedBlockFaceLayoutHiddenAndReducedSettling(t *testing.T) {
	selected := ui.NewSignal("b")
	hidden := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Hidden(hidden).Children(func() {
				theme.WithReducedMotion(reduced, func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "a", Label: "Day"},
						{ID: "b", Label: "Week"},
						{ID: "c", Label: "Month"},
					}, segmented.Options{
						Label: prop.Str("Motion"),
						Block: true,
					})
				})
			})
		})
	}, testkit.WithSize(520, 160))

	for _, width := range []float32{280, 760, 390} {
		tt.Resize(width, 160)
		want := radioMotionBounds(t, tt, "Week")
		if math.Abs(segmentedFaceCenter(t, tt)-float64(want.X+want.W/2)) > 2 || tt.FrameRequested() {
			t.Fatalf("block resize %v left selected face behind: %+v", width, want)
		}
	}
	tt.MustClick("Month")
	tt.Advance(60 * time.Millisecond)
	hidden.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Fatal("hidden active transition kept requesting frames")
	}
	selected.Set("a")
	reduced.Set(true)
	tt.Frame()
	hidden.Set(false)
	tt.Frame()
	want := radioMotionBounds(t, tt, "Day")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(want.X+want.W/2)) > 2 || tt.FrameRequested() {
		t.Fatal("reduced-motion reveal did not settle on host selection")
	}
	before := tt.Stats()
	tt.AssertBudget("idle settled segmented", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Stats().Frames != before.Frames || tt.FrameRequested() {
		t.Fatalf("idle control kept painting frames: %d -> %d", before.Frames, tt.Stats().Frames)
	}
}

func TestSegmentedRejectedSelectionAndInterruptingReduction(t *testing.T) {
	for _, system := range []bool{false, true} {
		name := "scoped"
		if system {
			name = "system"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			reject := true
			reduce := ui.NewSignal(false)
			var changes []string
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(reduce, func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "a", Label: "Day"},
						{ID: "b", Label: "Longer week"},
					}, segmented.Options{
						Label: prop.Str("Motion"),
						OnChange: func(id string) {
							if id != selected.Peek() {
								t.Fatalf("callback observed %q, selected %q", id, selected.Peek())
							}
							changes = append(changes, id)
							if reject {
								selected.Set("a")
							}
						},
					})
				})
			}, testkit.WithSize(520, 160))

			start := segmentedFaceCenter(t, tt)
			tt.MustClick("Longer week")
			b := tt.MustAccessByRole(ui.RoleRadio, "Longer week")
			if b.Checked || !b.Focused || selected.Peek() != "a" || len(changes) != 1 || changes[0] != "b" {
				t.Fatalf("rejected choice changed value or lost focus: selected=%q, changes=%v, radio=%+v", selected.Peek(), changes, b)
			}
			if math.Abs(segmentedFaceCenter(t, tt)-start) > 2 || tt.FrameRequested() {
				t.Fatal("rejected choice started face motion")
			}
			reject = false
			tt.Key(0, ui.KeySpace)
			tt.Advance(70 * time.Millisecond)
			mid, end := segmentedFaceCenter(t, tt), float64(b.Bounds.X+b.Bounds.W/2)
			if selected.Peek() != "b" || len(changes) != 2 || mid <= start+3 || mid >= end-3 {
				t.Fatalf("fresh input failed to start face motion: selected=%q, changes=%v, face=%.1f", selected.Peek(), changes, mid)
			}
			if system {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
			} else {
				reduce.Set(true)
				tt.Frame()
			}
			if math.Abs(segmentedFaceCenter(t, tt)-end) > 2 || tt.FrameRequested() {
				t.Fatalf("turning on reduced motion did not settle the moving face: got=%.1f end=%.1f pending=%v", segmentedFaceCenter(t, tt), end, tt.FrameRequested())
			}
		})
	}
}

func TestSegmentedRestingFaceFollowsAppearanceAndLiveTheme(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			tok := theme.Resolve(options.Mode, options.HighContrast)
			selected := ui.NewSignal("day")
			tt := testkit.New(t, func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "day", Label: "Day"},
					{ID: "week", Label: "Week"},
				}, segmented.Options{})
			}, testkit.WithSize(300, 100), testkit.WithAppearanceOptions(options), testkit.WithReduceMotion(true))

			for _, label := range []string{"Day", "Week"} {
				box := radioMotionBounds(t, tt, label)
				x, y := int(box.X+box.W/2), int(box.Y+5)
				face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
				pixel := tt.Image().RGBAAt(x, y)
				if pixel != (color.RGBA{face.R, face.G, face.B, 255}) {
					t.Fatalf("%s face = %v, want %v", label, pixel, face)
				}
				pixel = tt.Image().RGBAAt(x, int(box.Y))
				edge := tok.Selection.Border
				if pixel != (color.RGBA{edge.R, edge.G, edge.B, 255}) {
					t.Fatalf("%s edge = %v, want %v", label, pixel, edge)
				}
				if label == "Day" {
					tt.MustClick("Week")
					tt.MoveTo(ui.Point{X: 290, Y: 90})
					if selected.Peek() != "week" {
						t.Fatalf("click selected %q, want week", selected.Peek())
					}
				}
			}
		})
	}

	t.Run("live-mode-and-dynamic-themed-subtree", func(t *testing.T) {
		selected := ui.NewSignal("day")
		subTheme := ui.NewSignal(theme.Theme(false))
		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "day", Label: "Day"},
					{ID: "week", Label: "Week"},
				}, segmented.Options{})
			})
		}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		box := radioMotionBounds(t, tt, "Day")
		x, y := int(box.X+box.W/2), int(box.Y+5)
		lightTok := theme.Resolve(theme.AppearanceLight, false)
		lightFace := theme.Composite(lightTok.Selection.Surface, lightTok.Surface.Base)
		if px := tt.Image().RGBAAt(x, y); px != (color.RGBA{lightFace.R, lightFace.G, lightFace.B, 255}) {
			t.Fatalf("initial light face = %v, want %v", px, lightFace)
		}

		subTheme.Set(theme.Theme(true))
		tt.Frame()
		tt.Frame()
		darkTok := theme.Resolve(theme.AppearanceDark, false)
		darkFace := theme.Composite(darkTok.Selection.Surface, darkTok.Surface.Base)
		if px := tt.Image().RGBAAt(x, y); px != (color.RGBA{darkFace.R, darkFace.G, darkFace.B, 255}) {
			t.Fatalf("switched dynamic ui.Themed dark face = %v, want %v", px, darkFace)
		}
	})

	t.Run("live-adopted-mode-switch-light-dark-black", func(t *testing.T) {
		selected := ui.NewSignal("day")
		tt := testkit.New(t, func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "day", Label: "Day"},
				{ID: "week", Label: "Week"},
			}, segmented.Options{})
		}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		box := radioMotionBounds(t, tt, "Day")
		x, y := int(box.X+box.W/2), int(box.Y+5)
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			tt.SetMode(mode)
			tt.Frame()
			tok := theme.Resolve(mode, false)
			face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
			if px := tt.Image().RGBAAt(x, y); px != (color.RGBA{face.R, face.G, face.B, 255}) {
				t.Fatalf("live mode %s face = %v, want %v", mode, px, face)
			}
		}
	})
}

func TestSegmentedStillGateWindowBackgroundHiddenAndAncestorDisabled(t *testing.T) {
	selected := ui.NewSignal("a")
	ancestorDisabled := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Disabled(ancestorDisabled).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Day"},
				{ID: "b", Label: "Week"},
				{ID: "c", Label: "Month"},
			}, segmented.Options{Label: prop.Str("Motion")})
		})
	}, testkit.WithSize(520, 160))

	// 1. Foreground selection change slides smoothly.
	aBox := radioMotionBounds(t, tt, "Day")
	bBox := radioMotionBounds(t, tt, "Week")
	cBox := radioMotionBounds(t, tt, "Month")
	startX := segmentedFaceCenter(t, tt)
	tt.MustClick("Week")
	if !tt.FrameRequested() {
		t.Fatal("foreground selection change must schedule sliding animation")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	midX := segmentedFaceCenter(t, tt)
	if midX <= startX+2 || midX >= float64(bBox.X+bBox.W/2)-2 {
		t.Fatalf("expected foreground thumb in flight between %.1f and %.1f, got %.1f", startX, float64(bBox.X+bBox.W/2), midX)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("foreground thumb did not settle")
	}

	// 2. Window inactive: mutating selected schedules zero frames; returning active lands at target with zero frames.
	tt.SetWindowActive(false)
	tt.Frame()
	selected.Set("c")
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("selection change while window is inactive must not schedule frames")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("returning to active window after inactive selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(cBox.X+cBox.W/2)) > 2 {
		t.Fatalf("thumb after returning active = %.1f, want %.1f", got, float64(cBox.X+cBox.W/2))
	}

	// 3. Window hidden: mutating selected schedules zero frames; revealing window lands at target with zero frames.
	tt.SetWindowHidden(true)
	tt.Frame()
	selected.Set("a")
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("selection change while window is hidden must not schedule frames")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("revealing window after hidden selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(aBox.X+aBox.W/2)) > 2 {
		t.Fatalf("thumb after revealing hidden window = %.1f, want %.1f", got, float64(aBox.X+aBox.W/2))
	}

	// 4. Ancestor disabled: mutating selected schedules zero frames; re-enabling schedules zero frames and lands at target.
	ancestorDisabled.Set(true)
	tt.SettleFrames(2)
	selected.Set("b")
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("selection change under disabled ancestor must not schedule frames")
	}
	ancestorDisabled.Set(false)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("re-enabling ancestor after disabled selection change must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("re-enabling ancestor after disabled selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(bBox.X+bBox.W/2)) > 2 {
		t.Fatalf("thumb after ancestor re-enable = %.1f, want %.1f", got, float64(bBox.X+bBox.W/2))
	}
}

func TestSegmentedLateDisabledStillGateAndRecovery(t *testing.T) {
	selected := ui.NewSignal("a")
	lateDisabled := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		parent := ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).DimDisabled(false)
		parent.Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Day"},
				{ID: "b", Label: "Week"},
				{ID: "c", Label: "Month"},
			}, segmented.Options{Label: prop.Str("Motion")})
		})
		parent.Disabled(lateDisabled)
	}, testkit.WithSize(520, 160))

	aBox := radioMotionBounds(t, tt, "Day")
	bBox := radioMotionBounds(t, tt, "Week")
	cBox := radioMotionBounds(t, tt, "Month")
	if tt.Animating() {
		t.Fatal("initial late-disabled mount must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("initial late-disabled mount must settle without pending frames")
	}

	// 1. Steady-state late disabled: mutating selected schedules zero frames and places thumb immediately.
	selected.Set("b")
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("selection change under late-disabled ancestor must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(bBox.X+bBox.W/2)) > 2 {
		t.Fatalf("late-disabled thumb = %.1f, want %.1f", got, float64(bBox.X+bBox.W/2))
	}

	// 2. Lift late disabled: settles with zero pending frames and restores normal sliding animation.
	lateDisabled.Set(false)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("lifting late-disabled must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("lifting late-disabled must settle without pending frames")
	}
	tt.MustClick("Month")
	if !tt.FrameRequested() {
		t.Fatal("selection after lifting late-disabled must animate")
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	midX := segmentedFaceCenter(t, tt)
	if midX <= float64(bBox.X+bBox.W/2)+2 || midX >= float64(cBox.X+cBox.W/2)-2 {
		t.Fatalf("expected thumb mid-flight before late disable, got %.1f", midX)
	}

	// 3. Apply late disabled mid-flight: must immediately halt motion and settle at target.
	lateDisabled.Set(true)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("mid-flight late-disabled must halt animation immediately")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("mid-flight late-disabled must halt pending animation frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(cBox.X+cBox.W/2)) > 2 {
		t.Fatalf("mid-flight late-disabled thumb = %.1f, want settled %.1f", got, float64(cBox.X+cBox.W/2))
	}

	// 4. Lift late disabled again: normal sliding resumes cleanly.
	lateDisabled.Set(false)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("re-enabling after mid-flight late-disabled must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("re-enabling after mid-flight late-disabled must settle cleanly")
	}
	tt.MustClick("Day")
	if !tt.FrameRequested() {
		t.Fatal("click after late-disabled recovery must animate")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	midBack := segmentedFaceCenter(t, tt)
	if midBack >= float64(cBox.X+cBox.W/2)-2 || midBack <= float64(aBox.X+aBox.W/2)+2 {
		t.Fatalf("expected recovered thumb in flight toward Day, got %.1f", midBack)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("recovered thumb did not settle")
	}

	// 5. Disabled(true) -> Disabled(false) transition must settle cleanly with zero idle frames.
	lateDisabled.Set(true)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("Disabled(true) must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("Disabled(true) must settle without pending frames")
	}
	lateDisabled.Set(false)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("Disabled(true) -> Disabled(false) must not animate")
	}
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("Disabled(true) -> Disabled(false) must settle without pending frames")
	}
	beforeIdle := tt.Stats()
	tt.AssertBudget("idle after disable toggle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Stats().Frames != beforeIdle.Frames || tt.FrameRequested() {
		t.Fatalf("Disabled(true) -> Disabled(false) kept painting frames at rest: %d -> %d", beforeIdle.Frames, tt.Stats().Frames)
	}
}

func TestSegmentedMidFlightResizeAndOptionRemovalSettleCleanly(t *testing.T) {
	t.Run("mid-flight-resize", func(t *testing.T) {
		selected := ui.NewSignal("a")
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Day"},
					{ID: "b", Label: "Week"},
					{ID: "c", Label: "Month"},
				}, segmented.Options{
					Label: prop.Str("Motion"),
					Block: true,
				})
			})
		}, testkit.WithSize(520, 160))

		tt.MustClick("Month")
		if !tt.FrameRequested() {
			t.Fatal("expected foreground click to start thumb animation")
		}
		tt.Advance(60 * time.Millisecond)
		tt.Frame()

		// Resizing mid-flight must snap immediately to the new target geometry without mutating animations inside Draw.
		tt.Resize(360, 160)
		want := radioMotionBounds(t, tt, "Month")
		if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(want.X+want.W/2)) > 2 || tt.FrameRequested() {
			t.Fatalf("mid-flight resize left thumb off-target or active: got=%.1f want=%.1f pending=%v",
				got, float64(want.X+want.W/2), tt.FrameRequested())
		}
		before := tt.Stats().Frames
		tt.Advance(time.Second)
		if tt.Stats().Frames != before || tt.FrameRequested() {
			t.Fatalf("settled resize scheduled %d extra frames (pending=%v)", tt.Stats().Frames-before, tt.FrameRequested())
		}

		// Subsequent selection animates smoothly after recovery.
		tt.MustClick("Day")
		if !tt.FrameRequested() {
			t.Fatal("selection after mid-flight resize did not animate")
		}
		tt.Advance(2 * time.Second)
		dayBox := radioMotionBounds(t, tt, "Day")
		if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(dayBox.X+dayBox.W/2)) > 2 || tt.FrameRequested() {
			t.Fatalf("recovery click did not settle on Day: got=%.1f want=%.1f pending=%v",
				got, float64(dayBox.X+dayBox.W/2), tt.FrameRequested())
		}
	})

	t.Run("mid-flight-option-removal", func(t *testing.T) {
		selected := ui.NewSignal("a")
		opts := ui.NewSignalFunc([]segmented.SegmentOption{
			{ID: "a", Label: "Day"},
			{ID: "b", Label: "Week"},
			{ID: "c", Label: "Month"},
		}, nil)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				segmented.Segmented(selected, opts, segmented.Options{Label: prop.Str("Motion")})
			})
		}, testkit.WithSize(520, 160))

		tt.MustClick("Month")
		if !tt.FrameRequested() {
			t.Fatal("expected click to start thumb animation")
		}
		tt.Advance(60 * time.Millisecond)
		tt.Frame()

		// Removing the animated target option mid-flight must halt springs cleanly.
		opts.Set([]segmented.SegmentOption{
			{ID: "a", Label: "Day"},
			{ID: "b", Label: "Week"},
		})
		tt.SettleFrames(2)
		if tt.FrameRequested() || tt.Animating() {
			t.Fatalf("removed target option kept animation active: req=%v anim=%v", tt.FrameRequested(), tt.Animating())
		}
		before := tt.Stats().Frames
		tt.Advance(time.Second)
		if tt.Stats().Frames != before {
			t.Fatalf("removed target option scheduled %d idle frames", tt.Stats().Frames-before)
		}

		tt.MustClick("Week")
		tt.Advance(2 * time.Second)
		weekBox := radioMotionBounds(t, tt, "Week")
		if selected.Peek() != "b" || math.Abs(segmentedFaceCenter(t, tt)-float64(weekBox.X+weekBox.W/2)) > 2 || tt.FrameRequested() {
			t.Fatalf("re-selecting after target removal failed: sel=%q pending=%v", selected.Peek(), tt.FrameRequested())
		}
	})
}

func TestThumbMotionRefreshZeroAllocs(t *testing.T) {
	selected := ui.NewSignal("a")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Day"},
				{ID: "b", Label: "Week"},
			}, segmented.Options{Label: prop.Str("Motion")})
		})
	}, testkit.WithSize(360, 120))
	tt.Frame()
	// Drive live thumb slide animation by switching selection so thumbPose and
	// thumbState watches actually run on every frame.
	selected.Set("b")
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("selection change did not start thumb slide animation")
	}
	beforeFrames := tt.Stats().Frames
	var animSteps int
	allocs := testing.AllocsPerRun(12, func() {
		if !tt.Animating() {
			if selected.Peek() == "a" {
				selected.Set("b")
			} else {
				selected.Set("a")
			}
			tt.Frame()
		}
		tt.Advance(8 * time.Millisecond)
		animSteps++
	})
	if got := tt.Stats().Frames - beforeFrames; got < animSteps {
		t.Fatalf("expected at least %d animation frames, got %d", animSteps, got)
	}
	if allocs != 0 {
		t.Fatalf("segmented thumb motion refresh allocated %.1f times per step, want 0", allocs)
	}
}
