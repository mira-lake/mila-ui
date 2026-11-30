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

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Sample the actual selected face above the labels, within the native track.
func segmentedFaceCenter(t *testing.T, tt *ui.Tester) float64 {
	t.Helper()
	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "Motion")
	if !ok {
		t.Fatal("missing track")
	}
	img := tt.Image()
	tok := theme.TokensFor(theme.Theme(false))
	face := theme.Composite(tok.Selection.Surface, tok.Surface.Base)
	sum, count := 0.0, 0
	y := int(group.Bounds.Y) + 9
	for x := int(group.Bounds.X) + 4; x < int(group.Bounds.X+group.Bounds.W)-4; x++ {
		p := img.RGBAAt(x, y)
		if absChannel(p.R, face.R) <= 1 && absChannel(p.G, face.G) <= 1 && absChannel(p.B, face.B) <= 1 {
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

func saveSegmentedFrame(t *testing.T, tt *ui.Tester, name string) {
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
	selected := "a"
	reduced, hidden := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).Hidden(hidden).Children(func() {
				c.Key("choice")
				segmented.Segmented(c, &selected, []segmented.SegmentOption{{ID: "a", Label: "Day"}, {ID: "b", Label: "Longer week"}, {ID: "c", Label: "Month"}}, segmented.Options{Label: "Motion", ReduceMotion: reduced})
			})
		})
	}, 520, 160)
	a := radioMotionBounds(t, tt, "Day")
	b := radioMotionBounds(t, tt, "Longer week")
	labelInk := segmentedLabelInk(tt, a)
	start := segmentedFaceCenter(t, tt)
	if math.Abs(start-float64(a.X+a.W/2)) > 2 || tt.FramePending() {
		t.Fatal("initial face does not rest on selection")
	}
	if err := tt.Click("Longer week"); err != nil {
		t.Fatal(err)
	}
	if math.Abs(segmentedFaceCenter(t, tt)-start) > 2 {
		t.Fatal("face jumped at transition start")
	}
	if segmentedLabelInk(tt, a) < labelInk*8/10 {
		t.Fatal("moving face occludes adjacent label")
	}
	saveSegmentedFrame(t, tt, "motion-000ms")
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	middle := segmentedFaceCenter(t, tt)
	if middle <= start+3 || middle >= float64(b.X+b.W/2)-3 {
		t.Fatalf("no intermediate face: %.1f", middle)
	}
	saveSegmentedFrame(t, tt, "motion-080ms")
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	if math.Abs(segmentedFaceCenter(t, tt)-middle) > 3 {
		t.Fatal("retarget did not continue from present position")
	}
	tt.Advance(2 * time.Second)
	last := radioMotionBounds(t, tt, "Month")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(last.X+last.W/2)) > 2 || tt.FramePending() {
		t.Fatal("face did not settle on target")
	}
	saveSegmentedFrame(t, tt, "motion-settled")
	tt.SetSize(390, 160)
	last = radioMotionBounds(t, tt, "Month")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(last.X+last.W/2)) > 2 || tt.FramePending() {
		t.Fatal("resize restarted motion")
	}
	reduced = true
	tt.Frame()
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	a = radioMotionBounds(t, tt, "Day")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(a.X+a.W/2)) > 2 || tt.FramePending() {
		t.Fatal("instance reduction did not place face immediately")
	}
	hidden = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("hidden control requests frames")
	}
}

func segmentedLabelInk(tt *ui.Tester, r ui.Rect) int {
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

func radioMotionBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok {
		t.Fatalf("missing radio %s", label)
	}
	return info.Bounds
}

func TestSegmentedBlockFaceLayoutHiddenAndReducedSettling(t *testing.T) {
	selected, hidden, reduced := "b", false, false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			ui.Column(c).FillWidth().Hidden(hidden).Children(func() {
				segmented.Segmented(c.Key("mode"), &selected, []segmented.SegmentOption{
					{ID: "a", Label: "Day"}, {ID: "b", Label: "Week"}, {ID: "c", Label: "Month"},
				}, segmented.Options{Label: "Motion", Block: true, ReduceMotion: reduced})
			})
		})
	}, 520, 160)
	for _, width := range []int{280, 760, 390} {
		tt.SetSize(width, 160)
		want := radioMotionBounds(t, tt, "Week")
		if math.Abs(segmentedFaceCenter(t, tt)-float64(want.X+want.W/2)) > 2 || tt.FramePending() {
			t.Fatalf("block resize %d left selected face behind: %+v", width, want)
		}
	}
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(60 * time.Millisecond)
	hidden = true
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("hidden active transition kept requesting frames")
	}
	selected, reduced = "a", true
	tt.Frame()
	hidden = false
	tt.Frame()
	want := radioMotionBounds(t, tt, "Day")
	if math.Abs(segmentedFaceCenter(t, tt)-float64(want.X+want.W/2)) > 2 || tt.FramePending() {
		t.Fatal("reduced-motion reveal did not settle on host selection")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("idle control rebuilt: builds %d -> %d", before, builds)
	}
}

func TestSegmentedRejectedSelectionAndInterruptingReduction(t *testing.T) {
	for _, system := range []bool{false, true} {
		name := "instance"
		if system {
			name = "system"
		}
		t.Run(name, func(t *testing.T) {
			selected := "a"
			reject, reduce := true, false
			var changes []string
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				segmented.Segmented(c.Key("mode"), &selected, []segmented.SegmentOption{
					{ID: "a", Label: "Day"}, {ID: "b", Label: "Longer week"},
				}, segmented.Options{Label: "Motion", ReduceMotion: reduce, OnChange: func(id string) {
					if id != selected {
						t.Fatalf("callback observed %q, selected %q", id, selected)
					}
					changes = append(changes, id)
					if reject {
						selected = "a"
					}
				}})
			}, 520, 160)
			start := segmentedFaceCenter(t, tt)
			if err := tt.Click("Longer week"); err != nil {
				t.Fatal(err)
			}
			b, ok := tt.AccessByRole(ui.RoleRadio, "Longer week")
			if !ok || b.Checked || !b.Focused || selected != "a" || len(changes) != 1 || changes[0] != "b" {
				t.Fatalf("rejected choice changed value or lost focus: selected=%q, changes=%v, radio=%+v", selected, changes, b)
			}
			if math.Abs(segmentedFaceCenter(t, tt)-start) > 2 || tt.FramePending() {
				t.Fatal("rejected choice started face motion")
			}
			reject = false
			tt.Key(0, ui.KeySpace)
			tt.Advance(70 * time.Millisecond)
			mid, end := segmentedFaceCenter(t, tt), float64(b.Bounds.X+b.Bounds.W/2)
			if selected != "b" || len(changes) != 2 || mid <= start+3 || mid >= end-3 {
				t.Fatalf("fresh input failed to start face motion: selected=%q, changes=%v, face=%.1f", selected, changes, mid)
			}
			if system {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			} else {
				reduce = true
				tt.Frame()
			}
			if math.Abs(segmentedFaceCenter(t, tt)-end) > 2 || tt.FramePending() {
				t.Fatal("turning on reduced motion did not settle the moving face")
			}
		})
	}
}

func TestSegmentedRestingFaceFollowsAppearance(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			a := theme.NewAppearance(options)
			tok := theme.TokensForAppearance(a)
			selected := "day"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				segmented.Segmented(c, &selected, []segmented.SegmentOption{
					{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"},
				}, segmented.Options{ReduceMotion: true})
			}, 300, 100)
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
					if err := tt.Click("Week"); err != nil {
						t.Fatal(err)
					}
					tt.Move(290, 90)
					if selected != "week" {
						t.Fatalf("click selected %q, want week", selected)
					}
				}
			}
		})
	}
}

func TestSegmentedStillGateWindowBackgroundHiddenAndAncestorDisabled(t *testing.T) {
	selected := "a"
	ancestorDisabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Disabled(ancestorDisabled).Children(func() {
			c.Key("choice")
			segmented.Segmented(c, &selected, []segmented.SegmentOption{
				{ID: "a", Label: "Day"},
				{ID: "b", Label: "Week"},
				{ID: "c", Label: "Month"},
			}, segmented.Options{Label: "Motion"})
		})
	}, 520, 160)

	// 1. Foreground selection change slides smoothly.
	aBox := radioMotionBounds(t, tt, "Day")
	bBox := radioMotionBounds(t, tt, "Week")
	cBox := radioMotionBounds(t, tt, "Month")
	startX := segmentedFaceCenter(t, tt)
	if err := tt.Click("Week"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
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
	if tt.FramePending() {
		t.Fatal("foreground thumb did not settle")
	}

	// 2. Window inactive: mutating *selected schedules zero frames; returning active lands at target with zero frames.
	tt.SetWindowActive(false)
	tt.Frame()
	selected = "c"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("selection change while window is inactive must not schedule frames")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("returning to active window after inactive selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(cBox.X+cBox.W/2)) > 2 {
		t.Fatalf("thumb after returning active = %.1f, want %.1f", got, float64(cBox.X+cBox.W/2))
	}

	// 3. Window hidden: mutating *selected schedules zero frames; revealing window lands at target with zero frames.
	tt.SetWindowHidden(true)
	tt.Frame()
	selected = "a"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("selection change while window is hidden must not schedule frames")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("revealing window after hidden selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(aBox.X+aBox.W/2)) > 2 {
		t.Fatalf("thumb after revealing hidden window = %.1f, want %.1f", got, float64(aBox.X+aBox.W/2))
	}

	// 4. Ancestor disabled: mutating *selected schedules zero frames; re-enabling schedules zero frames and lands at target.
	ancestorDisabled = true
	tt.Frame()
	selected = "b"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("selection change under disabled ancestor must not schedule frames")
	}
	ancestorDisabled = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("re-enabling ancestor after disabled selection change must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(bBox.X+bBox.W/2)) > 2 {
		t.Fatalf("thumb after ancestor re-enable = %.1f, want %.1f", got, float64(bBox.X+bBox.W/2))
	}
}

func TestSegmentedLateDisabledStillGateAndRecovery(t *testing.T) {
	selected := "a"
	earlyDisabled := false
	lateDisabled := true
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		parent := ui.Column(c).Fill().Padding(16).Disabled(earlyDisabled).DimDisabled(false)
		parent.Children(func() {
			c.Key("choice")
			segmented.Segmented(c, &selected, []segmented.SegmentOption{
				{ID: "a", Label: "Day"},
				{ID: "b", Label: "Week"},
				{ID: "c", Label: "Month"},
			}, segmented.Options{Label: "Motion"})
		})
		if lateDisabled {
			parent.Disabled(true)
		}
	}, 520, 160)

	aBox := radioMotionBounds(t, tt, "Day")
	bBox := radioMotionBounds(t, tt, "Week")
	cBox := radioMotionBounds(t, tt, "Month")
	if tt.FramePending() {
		t.Fatal("initial late-disabled mount must settle without pending frames")
	}

	// 1. Steady-state late disabled: mutating *selected schedules zero frames and places thumb immediately.
	selected = "b"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("selection change under late-disabled ancestor must not schedule frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(bBox.X+bBox.W/2)) > 2 {
		t.Fatalf("late-disabled thumb = %.1f, want %.1f", got, float64(bBox.X+bBox.W/2))
	}

	// 2. Lift late disabled: settles with zero pending frames and restores normal sliding animation.
	lateDisabled = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("lifting late-disabled must settle without pending frames")
	}
	if err := tt.Click("Month"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
		t.Fatal("selection after lifting late-disabled must animate")
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	midX := segmentedFaceCenter(t, tt)
	if midX <= float64(bBox.X+bBox.W/2)+2 || midX >= float64(cBox.X+cBox.W/2)-2 {
		t.Fatalf("expected thumb mid-flight before late disable, got %.1f", midX)
	}

	// 3. Apply late disabled mid-flight: must immediately halt motion and settle at target.
	lateDisabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("mid-flight late-disabled must halt pending animation frames")
	}
	if got := segmentedFaceCenter(t, tt); math.Abs(got-float64(cBox.X+cBox.W/2)) > 2 {
		t.Fatalf("mid-flight late-disabled thumb = %.1f, want settled %.1f", got, float64(cBox.X+cBox.W/2))
	}

	// 4. Lift late disabled again: normal sliding resumes cleanly.
	lateDisabled = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("re-enabling after mid-flight late-disabled must settle cleanly")
	}
	if err := tt.Click("Day"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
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
	if tt.FramePending() {
		t.Fatal("recovered thumb did not settle")
	}

	// 5. Early Disabled(true) -> Disabled(false) transition must settle cleanly with zero idle rebuilds.
	earlyDisabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("early Disabled(true) must settle without pending frames")
	}
	earlyDisabled = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("early Disabled(true) -> Disabled(false) must settle without pending frames")
	}
	beforeIdle := builds
	tt.Advance(time.Second)
	if builds != beforeIdle || tt.FramePending() {
		t.Fatalf("Disabled(true) -> Disabled(false) kept rebuilding at rest: builds %d -> %d", beforeIdle, builds)
	}
}
