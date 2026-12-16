package notificationcenter_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func unreadSnapshot(n int) []notificationcenter.Item {
	items := make([]notificationcenter.Item, n)
	for i := range items {
		items[i] = notificationcenter.Item{ID: fmt.Sprintf("item-%d", i), Title: fmt.Sprintf("Update %d", i)}
	}
	return items
}

// bellIconPixels crops the lower bell body and clapper strictly below the
// maximum extent of a 1.18x popped unread badge (badge bottom <= trigger.Y+15,
// crop starts at trigger.Y+18) so badge motion can never spoof bell movement.
func bellIconPixels(t *testing.T, tt *ui.Tester, unread int) []byte {
	t.Helper()
	trigger, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", unread))
	if !ok {
		t.Fatalf("missing trigger for %d unread", unread)
	}
	cx := int(trigger.Bounds.X + trigger.Bounds.W/2)
	cy := int(trigger.Bounds.Y + trigger.Bounds.H/2)
	return testkit.CropRGBA(tt.Image(), ui.Rect{X: float32(cx - 9), Y: float32(cy - 2), W: 18, H: 12}).Pix
}

func pixelLuma(c color.Color) uint32 {
	r, g, b, _ := c.RGBA()
	return (r + g + b) / 3
}

// insideRoundedPill reports whether pixel center (x+0.5, y+0.5) lies strictly
// inside the capsule defined by [minX..maxX] x [minY..maxY], inset by margin
// so outer background pixels outside the rounded corners are excluded.
func insideRoundedPill(x, y, minX, maxX, minY, maxY int, margin float64) bool {
	w := float64(maxX - minX + 1)
	h := float64(maxY - minY + 1)
	r := min(w, h) / 2
	innerR := r - margin
	if innerR <= 0.5 {
		return false
	}
	px := float64(x) + 0.5
	py := float64(y) + 0.5
	cy := float64(minY) + h/2
	leftCX := float64(minX) + r
	rightCX := float64(maxX+1) - r
	if rightCX < leftCX {
		mid := (leftCX + rightCX) / 2
		leftCX, rightCX = mid, mid
	}
	dx := 0.0
	if px < leftCX {
		dx = px - leftCX
	} else if px > rightCX {
		dx = px - rightCX
	}
	dy := py - cy
	return dx*dx+dy*dy <= innerR*innerR
}

func detectBadgePill(img *image.RGBA, triggerBounds ui.Rect, lightPill, fading bool) (pillPixels, interiorInk int, bounds image.Rectangle) {
	b := img.Bounds()
	right := int(triggerBounds.X+triggerBounds.W) + 8
	top := int(triggerBounds.Y) - 8
	scanX0, scanX1 := max(b.Min.X, right-34), min(b.Max.X, right+2)
	// Stop strictly above the centered 16x16 bell icon (starts at trigger.Y+12)
	// so bell strokes cannot be miscounted as badge pixels.
	scanY0, scanY1 := max(b.Min.Y, top), min(b.Max.Y, int(triggerBounds.Y)+12)

	minX, minY := scanX1, scanY1
	maxX, maxY := scanX0-1, scanY0-1
	for y := scanY0; y < scanY1; y++ {
		for x := scanX0; x < scanX1; x++ {
			lum := pixelLuma(img.At(x, y))
			isPill := false
			if lightPill {
				limit := uint32(47000)
				if fading {
					limit = 25000
				}
				isPill = lum > limit
			} else {
				limit := uint32(18000)
				if fading {
					limit = 40000
				}
				isPill = lum < limit
			}
			if isPill {
				pillPixels++
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if pillPixels == 0 || maxX-minX < 4 || maxY-minY < 4 {
		return pillPixels, 0, image.Rectangle{}
	}
	bounds = image.Rect(minX, minY, maxX+1, maxY+1)

	if lightPill {
		inkCeiling := uint32(43000)
		if fading {
			var maxLum uint32
			for y := minY; y <= maxY; y++ {
				for x := minX; x <= maxX; x++ {
					if insideRoundedPill(x, y, minX, maxX, minY, maxY, 1.5) {
						maxLum = max(maxLum, pixelLuma(img.At(x, y)))
					}
				}
			}
			if maxLum > 5000 {
				inkCeiling = maxLum - 5000
			}
		}
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				if insideRoundedPill(x, y, minX, maxX, minY, maxY, 1.5) && pixelLuma(img.At(x, y)) < inkCeiling {
					interiorInk++
				}
			}
		}
		return pillPixels, interiorInk, bounds
	}

	inkFloor := uint32(22000)
	if fading {
		var minLum uint32 = 65535
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				if insideRoundedPill(x, y, minX, maxX, minY, maxY, 1.5) {
					minLum = min(minLum, pixelLuma(img.At(x, y)))
				}
			}
		}
		inkFloor = minLum + 5000
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if insideRoundedPill(x, y, minX, maxX, minY, maxY, 1.5) && pixelLuma(img.At(x, y)) > inkFloor {
				interiorInk++
			}
		}
	}
	return pillPixels, interiorInk, bounds
}

func badgeInteriorPixels(img *image.RGBA, triggerBounds ui.Rect, fading bool) (darkPill, interiorInk int) {
	darkPill, interiorInk, _ = detectBadgePill(img, triggerBounds, false, fading)
	return darkPill, interiorInk
}

func TestBadgeInteriorDetectorNegativeControl(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 120, 80))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 18, G: 22, B: 29, A: 255}
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			img.SetRGBA(x, y, white)
		}
	}
	// Draw a true 18x18 rounded pill (radius 9) with NO numeral inside so outer
	// white corners remain exposed right outside the circular arcs.
	const minX, maxX, minY, maxY = 51, 68, 19, 36
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if insideRoundedPill(x, y, minX, maxX, minY, maxY, 0) {
				img.SetRGBA(x, y, black)
			}
		}
	}
	trigger := ui.Rect{X: 24, Y: 24, W: 40, H: 40}
	dark, ink := badgeInteriorPixels(img, trigger, false)
	if dark == 0 || ink != 0 {
		t.Fatalf("empty rounded dark pill negative control failed: dark=%d ink=%d", dark, ink)
	}
	// Adding interior white numeral pixels must be detected immediately.
	img.SetRGBA(60, 28, white)
	dark, ink = badgeInteriorPixels(img, trigger, false)
	if dark == 0 || ink == 0 {
		t.Fatalf("populated rounded dark pill positive control failed: dark=%d ink=%d", dark, ink)
	}
}

func TestBellInitialMountAndHoverStayIdle(t *testing.T) {
	first := notificationcenter.State{}
	if err := first.SetItems(unreadSnapshot(3)); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&first, notificationcenter.Options{})
		})
	}, 480, 360)

	if tt.FrameRequested() {
		t.Fatal("initial mount with existing unread items must not ring")
	}
	rest := bellIconPixels(t, tt, 3)

	// Hovering over the trigger must keep the bell still.
	trigger, _ := tt.AccessByRole(ui.RoleButton, "通知，3 条未读")
	tt.MoveTo(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	tt.Advance(60 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("hovering over the bell started an animation")
	}
	// Move back away so button hover face returns to normal and compare bell glyph pixels.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if !bytes.Equal(rest, bellIconPixels(t, tt, 3)) {
		t.Fatal("hover altered resting bell glyph")
	}
}

func TestBellRingsOnUnreadIncreaseAndSettlesCleanly(t *testing.T) {
	var s notificationcenter.State
	if err := s.SetItems(unreadSnapshot(2)); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{})
		})
	}, 480, 360)

	rest := bellIconPixels(t, tt, 2)

	// Increasing unread count triggers a damped swing.
	if err := s.SetItems(unreadSnapshot(3)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("unread increase did not schedule bell ring animation")
	}

	moved := false
	for i := 0; i < 12; i++ {
		tt.Advance(25 * time.Millisecond)
		if !bytes.Equal(rest, bellIconPixels(t, tt, 3)) {
			moved = true
			break
		}
	}
	if !moved {
		t.Fatal("bell glyph pixels did not animate during ring")
	}

	// After the 600ms ring and badge pop settle, pixels return to rest with zero pending frames.
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("bell ring failed to settle")
	}
	if !bytes.Equal(rest, bellIconPixels(t, tt, 3)) {
		t.Fatal("bell glyph did not return to resting geometry after ring")
	}

	// Decreasing unread count does not ring the bell.
	if err := s.SetItems(unreadSnapshot(2)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	if !bytes.Equal(rest, bellIconPixels(t, tt, 2)) {
		t.Fatal("unread decrease moved the bell glyph")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("unread decrease left pending frames")
	}

	// Rapid consecutive increases coalesce and still settle cleanly.
	for n := 3; n <= 6; n++ {
		if err := s.SetItems(unreadSnapshot(n)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(70 * time.Millisecond)
	}
	if !tt.FrameRequested() {
		t.Fatal("rapid unread bursts ended motion prematurely")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("rapid unread bursts never settled")
	}
	if !bytes.Equal(rest, bellIconPixels(t, tt, 6)) {
		t.Fatal("bell did not return to rest after rapid bursts")
	}
}

func TestBellRingsWhileOpenAndComposesMidFlightToggle(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	if err := s.SetItems(unreadSnapshot(2)); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Style(st.Align(st.End)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{})
		})
	}, 520, 440)

	if tt.FrameRequested() {
		t.Fatal("initial open mount scheduled idle frames")
	}
	openRest := bellIconPixels(t, tt, 2)

	// New unread while panel is open applies a restrained ring around the -12 deg tilt.
	if err := s.SetItems(unreadSnapshot(3)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("unread increase while open did not schedule ring")
	}
	moved := false
	for i := 0; i < 10; i++ {
		tt.Advance(25 * time.Millisecond)
		if !bytes.Equal(openRest, bellIconPixels(t, tt, 3)) {
			moved = true
			break
		}
	}
	if !moved {
		t.Fatal("bell glyph did not ring while panel was open")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("open-state ring never settled")
	}
	if !bytes.Equal(openRest, bellIconPixels(t, tt, 3)) {
		t.Fatal("open-state ring did not settle back to tilted open rest")
	}

	// Close, trigger ring, then reopen mid-flight; everything settles to open rest.
	s.Open.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("closing tilt never settled")
	}

	if err := s.SetItems(unreadSnapshot(4)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	s.Open.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("mid-flight open during ring never settled")
	}
	if !bytes.Equal(openRest, bellIconPixels(t, tt, 4)) {
		t.Fatal("mid-flight open during ring did not converge to open rest")
	}
}

func TestBadgeEnterExitPopAndInterruptions(t *testing.T) {
	var s notificationcenter.State
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{})
		})
	}, 480, 360)

	triggerBounds := func(unread int) ui.Rect {
		t.Helper()
		tr, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", unread))
		if !ok {
			t.Fatalf("missing trigger for %d unread", unread)
		}
		return tr.Bounds
	}

	if tt.FrameRequested() {
		t.Fatal("zero-unread initial mount scheduled frames")
	}
	if dark, _ := badgeInteriorPixels(tt.Image(), triggerBounds(0), false); dark != 0 {
		t.Fatalf("hidden zero badge drew %d dark pill pixels", dark)
	}

	// 0 -> 1 enters smoothly with no blank initial frame (checked immediately at 0ms).
	if err := s.SetItems(unreadSnapshot(1)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("0->1 enter did not schedule motion")
	}
	if dark, ink := badgeInteriorPixels(tt.Image(), triggerBounds(1), false); dark == 0 || ink == 0 {
		t.Fatalf("0->1 enter had blank initial frame (0ms): dark=%d ink=%d", dark, ink)
	}
	for frame := 0; frame < 16; frame++ {
		tt.Advance(10 * time.Millisecond)
		if dark, ink := badgeInteriorPixels(tt.Image(), triggerBounds(1), false); dark == 0 || ink == 0 {
			t.Fatalf("0->1 enter had blank frame at step %d: dark=%d ink=%d", frame, dark, ink)
		}
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("0->1 enter never settled")
	}

	// 1 -> 0 runs a finite exit transition preserving the last numeral until complete.
	if err := s.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("1->0 exit did not schedule exit animation")
	}
	tt.Advance(40 * time.Millisecond)
	if dark, ink := badgeInteriorPixels(tt.Image(), triggerBounds(0), true); dark == 0 || ink == 0 {
		t.Fatalf("1->0 exit lost pill or last numeral before midpoint: dark=%d ink=%d", dark, ink)
	}
	tt.Advance(250 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("1->0 exit never settled")
	}
	if dark, _ := badgeInteriorPixels(tt.Image(), triggerBounds(0), false); dark != 0 {
		t.Fatalf("completed 1->0 exit left %d dark pill pixels", dark)
	}

	// Interrupting 2 -> 0 exit mid-flight with 0 -> 3 recovers immediately without a blank frame.
	if err := s.SetItems(unreadSnapshot(2)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	if err := s.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(45 * time.Millisecond)
	if err := s.SetItems(unreadSnapshot(3)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if dark, ink := badgeInteriorPixels(tt.Image(), triggerBounds(3), false); dark == 0 || ink == 0 {
		t.Fatalf("interrupted exit->enter produced blank initial badge: dark=%d ink=%d", dark, ink)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("interrupted exit->enter never settled")
	}
}

func TestBadgeMidEnterRollAndWidthExitInterruption(t *testing.T) {
	t.Run("0-to-1-to-2-preserves-roll", func(t *testing.T) {
		var s notificationcenter.State
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
				notificationcenter.Center(&s, notificationcenter.Options{})
			})
		}, 480, 360)

		trBounds := func(n int) ui.Rect {
			tr, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", n))
			if !ok {
				t.Fatalf("missing trigger for %d", n)
			}
			return tr.Bounds
		}

		// Capture settled "2" pixels as reference.
		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		b2 := trBounds(2)
		settled2 := testkit.CropRGBA(tt.Image(), ui.Rect{X: float32(int(b2.X+b2.W) - 12), Y: float32(int(b2.Y) - 4), W: 16, H: 16}).Pix

		// Clear cleanly to 0, then trigger 0 -> 1 and mid-enter (80ms) bump 1 -> 2.
		if err := s.SetItems(nil); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)

		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(80 * time.Millisecond)

		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		// Mid-roll frame must have dark pill + interior numeral ink and still differ
		// from the final settled "2" frame (proving the digit rolls instead of snapping).
		dark, ink := badgeInteriorPixels(tt.Image(), b2, false)
		if dark == 0 || ink == 0 {
			t.Fatalf("0->1->2 mid-roll blank: dark=%d ink=%d", dark, ink)
		}
		midRoll := testkit.CropRGBA(tt.Image(), ui.Rect{X: float32(int(b2.X+b2.W) - 12), Y: float32(int(b2.Y) - 4), W: 16, H: 16}).Pix
		if bytes.Equal(midRoll, settled2) {
			t.Fatal("1->2 during 0->1 enter snapped straight to settled 2 without rolling")
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Fatal("0->1->2 never settled")
		}
	})

	t.Run("9-to-100-to-0-to-1-preserves-width-transition", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(9)); err != nil {
			t.Fatal(err)
		}
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
				notificationcenter.Center(&s, notificationcenter.Options{})
			})
		}, 480, 360)

		trBounds := func(n int) ui.Rect {
			tr, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", n))
			if !ok {
				t.Fatalf("missing trigger for %d", n)
			}
			return tr.Bounds
		}

		_, _, narrowRect := detectBadgePill(tt.Image(), trBounds(9), false, false)

		// Capture settled "99+" width as upper bound, then return to 9.
		if err := s.SetItems(unreadSnapshot(100)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		_, _, full99Rect := detectBadgePill(tt.Image(), trBounds(100), false, false)
		if err := s.SetItems(unreadSnapshot(9)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)

		// Trigger 9 -> 100 width expansion, then clear to 0 mid-flight (25ms).
		if err := s.SetItems(unreadSnapshot(100)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(25 * time.Millisecond)
		_, _, midExpand := detectBadgePill(tt.Image(), trBounds(100), false, false)

		if err := s.SetItems(nil); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		// On the first exit frame (opacity still 1.0), retaining the width
		// transition continues smoothly from midExpand without snapping to the
		// full settled "99+" width.
		_, _, exitStart := detectBadgePill(tt.Image(), trBounds(0), false, false)
		if exitStart.Dx() >= full99Rect.Dx() || exitStart.Dx() > midExpand.Dx()+5 {
			t.Fatalf("exit jumped pill width: narrow=%v midExpand=%v exitStart=%v full99=%v", narrowRect, midExpand, exitStart, full99Rect)
		}

		// Interrupt exit at 35ms with 0 -> 1; must recover without blank frames and
		// settle back to the single-digit pill width.
		tt.Advance(35 * time.Millisecond)
		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if dark, ink := badgeInteriorPixels(tt.Image(), trBounds(1), false); dark == 0 || ink == 0 {
			t.Fatalf("9->100->0->1 recovery blank: dark=%d ink=%d", dark, ink)
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Fatal("9->100->0->1 never settled")
		}
		_, _, finalRect := detectBadgePill(tt.Image(), trBounds(1), false, false)
		if math.Abs(float64(finalRect.Dx()-narrowRect.Dx())) > 1 {
			t.Fatalf("final single-digit width %d differs from baseline %d", finalRect.Dx(), narrowRect.Dx())
		}
	})
}

func TestBellAndBadgeMotionDormancyAndNoStaleReplay(t *testing.T) {
	modes := []string{
		"instance-reduce",
		"system-reduce",
		"direct-disabled",
		"ancestor-disabled",
		"late-ancestor-disabled",
		"window-hidden",
		"window-inactive",
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			var s notificationcenter.State
			if err := s.SetItems(unreadSnapshot(1)); err != nil {
				t.Fatal(err)
			}
			blocked := ui.NewSignal(false)
			tt := tester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				route := ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Disabled(func() bool { return blocked.Get() && mode == "ancestor-disabled" })
				route.Children(func() {
					mount := func() {
						el := notificationcenter.Center(&s, notificationcenter.Options{})
						if mode == "direct-disabled" {
							el.Disabled(blocked)
						}
					}
					if mode == "instance-reduce" {
						theme.WithReducedMotion(blocked, mount)
					} else {
						mount()
					}
				})
				if mode == "late-ancestor-disabled" {
					route.Disabled(blocked)
				}
			}, 480, 360)

			blocked.Set(true)
			switch mode {
			case "system-reduce":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "window-inactive":
				tt.SetWindowActive(false)
			default:
				tt.Frame()
			}

			// Increase unread while suppressed, and also transition through zero for late-ancestor recovery.
			if err := s.SetItems(unreadSnapshot(3)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if mode == "late-ancestor-disabled" || mode == "direct-disabled" {
				// Chained/late disable settles on the follow-up convergence frame.
				tt.Advance(20 * time.Millisecond)
			}
			if tt.FrameRequested() {
				t.Fatalf("%s: suppressed unread increase retained pending frames", mode)
			}

			if err := s.SetItems(nil); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if mode == "late-ancestor-disabled" || mode == "direct-disabled" {
				tt.Advance(20 * time.Millisecond)
			}
			if tt.FrameRequested() {
				t.Fatalf("%s: suppressed zero transition retained pending frames", mode)
			}

			// Re-enable motion without changing count: must not replay stale ring or badge enter.
			blocked.Set(false)
			switch mode {
			case "system-reduce":
				tt.SetPreferences(ui.Preferences{})
			case "window-hidden":
				tt.SetWindowHidden(false)
			case "window-inactive":
				tt.SetWindowActive(true)
			default:
				tt.Frame()
			}
			if mode == "late-ancestor-disabled" || mode == "direct-disabled" {
				// One convergence pass clears the watched disabled flag while badge is hidden.
				tt.Frame()
			}
			if tt.FrameRequested() {
				t.Fatalf("%s: restoring availability replayed stale motion", mode)
			}

			// A fresh arrival after restoration must animate normally again.
			if err := s.SetItems(unreadSnapshot(1)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.FrameRequested() {
				t.Fatalf("%s: fresh arrival after restoring availability failed to animate", mode)
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatalf("%s: fresh arrival after restoration failed to settle", mode)
			}
		})
	}
}

func TestLateAncestorReenableWithSameFrameArrivalAnimates(t *testing.T) {
	t.Run("0-to-1-no-inverted-flash", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		blocked := ui.NewSignal(false)
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			route := ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24))
			route.Children(func() {
				notificationcenter.Center(&s, notificationcenter.Options{})
			})
			route.Disabled(blocked)
		}, 480, 360)

		rest := bellIconPixels(t, tt, 1)

		// Enter late-disabled state and drive count to zero while disabled.
		blocked.Set(true)
		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if err := s.SetItems(nil); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if tt.FrameRequested() {
			t.Fatal("late-disabled state retained pending frames")
		}

		// Re-enable the late ancestor and deliver 0 -> 1 on the same frame.
		blocked.Set(false)
		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("same-frame late-ancestor re-enable + 0->1 did not schedule animation")
		}
		// Once the follow-up enter frame runs, both bell and badge animate smoothly.
		tt.Advance(50 * time.Millisecond)
		tr, _ := tt.AccessByRole(ui.RoleButton, "通知，1 条未读")
		if dark, ink := badgeInteriorPixels(tt.Image(), tr.Bounds, false); dark == 0 || ink == 0 {
			t.Fatalf("same-frame re-enable 0->1 badge missing: dark=%d ink=%d", dark, ink)
		}
		if bytes.Equal(rest, bellIconPixels(t, tt, 1)) {
			t.Fatal("same-frame late-ancestor re-enable + 0->1 dropped bell ring")
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Fatal("same-frame late-ancestor re-enable + 0->1 never settled")
		}
	})

	t.Run("9-to-10-preserves-width-and-roll", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(9)); err != nil {
			t.Fatal(err)
		}
		blocked := ui.NewSignal(false)
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			route := ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24))
			route.Children(func() {
				notificationcenter.Center(&s, notificationcenter.Options{})
			})
			route.Disabled(blocked)
		}, 480, 360)

		tr9, _ := tt.AccessByRole(ui.RoleButton, "通知，9 条未读")
		_, _, rect9 := detectBadgePill(tt.Image(), tr9.Bounds, false, false)

		// Enter late-disabled state via a suppressed arrival, then stay at 9.
		blocked.Set(true)
		if err := s.SetItems(unreadSnapshot(10)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if err := s.SetItems(unreadSnapshot(9)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if tt.FrameRequested() {
			t.Fatal("late-disabled 9 state retained pending frames")
		}

		// Re-enable and increase 9 -> 10 on the same frame.
		blocked.Set(false)
		if err := s.SetItems(unreadSnapshot(10)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("same-frame re-enable 9->10 did not schedule animation")
		}
		tt.Advance(45 * time.Millisecond)
		tr10, _ := tt.AccessByRole(ui.RoleButton, "通知，10 条未读")
		dark, ink, _ := detectBadgePill(tt.Image(), tr10.Bounds, false, false)
		if dark == 0 || ink == 0 {
			t.Fatalf("same-frame re-enable 9->10 badge blank: dark=%d ink=%d", dark, ink)
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Fatal("same-frame re-enable 9->10 never settled")
		}
		_, _, rect10 := detectBadgePill(tt.Image(), tr10.Bounds, false, false)
		if rect10.Dx() <= rect9.Dx() {
			t.Fatalf("expected 10 pill wider than 9 pill: w9=%d w10=%d", rect9.Dx(), rect10.Dx())
		}
	})
}

func TestOffscreenScrollClipAndMidRingUnmountSettle(t *testing.T) {
	t.Run("offscreen-scroll-clip", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		scroll := ui.NewScrollState()
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.ScrollView().Style(st.Size(320, 160)).TrackScroll(scroll).Children(func() {
				ui.Column().Style(st.Width(st.Fill)).Style(st.Padding(16)).Style(st.Gap(12)).Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{})
					ui.Box().Style(st.Size(100, 600))
				})
			})
		}, 360, 200)

		rest := bellIconPixels(t, tt, 1)

		// Start ringing, then scroll the bell completely out of view mid-flight.
		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		scroll.ScrollTo(0, 300)
		tt.Frame()
		tt.Advance(20 * time.Millisecond)
		if tt.FrameRequested() {
			t.Fatal("offscreen bell retained animation frames after scrolling out")
		}

		// Deliver another arrival while offscreen, then scroll back into view: no stale replay.
		if err := s.SetItems(unreadSnapshot(4)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		scroll.ScrollTo(0, 0)
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("scrolling bell back into view replayed stale offscreen ring")
		}
		if !bytes.Equal(rest, bellIconPixels(t, tt, 4)) {
			t.Fatal("bell returned from offscreen in a non-resting pose")
		}

		// Once back onscreen, a fresh arrival rings normally again.
		if err := s.SetItems(unreadSnapshot(5)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("fresh arrival after scrolling back onscreen did not animate")
		}
		tt.Advance(time.Second)
		if tt.FrameRequested() {
			t.Fatal("onscreen ring after scroll recovery never settled")
		}
	})

	t.Run("partial-clip-badge-offscreen-no-exit-spin", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		scroll := ui.NewScrollState()
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.ScrollView().Style(st.Size(320, 160)).TrackScroll(scroll).Children(func() {
				ui.Column().Style(st.Width(st.Fill)).Style(st.Padding(16)).Style(st.Gap(12)).Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{})
					ui.Box().Style(st.Size(100, 600))
				})
			})
		}, 360, 200)

		// Scroll just past the top badge (pill spans y=11..29) while leaving the
		// lower edge of the 40-DIP trigger (ends at y=56) still inside the viewport.
		scroll.ScrollTo(0, 40)
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("static partially clipped trigger scheduled frames")
		}

		// Clearing unread count while the badge itself is clipped offscreen must
		// settle immediately without spinning a 120ms exit animation.
		if err := s.SetItems(nil); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("clipped-off badge spun exit frames while only trigger lower edge remained visible")
		}
	})

	t.Run("mid-ring-unmount-remount", func(t *testing.T) {
		var s notificationcenter.State
		if err := s.SetItems(unreadSnapshot(1)); err != nil {
			t.Fatal(err)
		}
		mounted := ui.NewSignal(true)
		tt := tester(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
				ui.Show(mounted, func() {
					notificationcenter.Center(&s, notificationcenter.Options{})
				})
			})
		}, 480, 360)

		rest := bellIconPixels(t, tt, 1)
		if err := s.SetItems(unreadSnapshot(2)); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(50 * time.Millisecond)

		mounted.Set(false)
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("unmounting ringing bell left pending frames")
		}

		mounted.Set(true)
		tt.Frame()
		if tt.FrameRequested() {
			t.Fatal("remounting bell after mid-ring unmount resumed stale animation")
		}
		if !bytes.Equal(rest, bellIconPixels(t, tt, 2)) {
			t.Fatal("remounted bell did not start at rest")
		}
	})
}

func TestBellAndBadgeMotionAcrossAppearances(t *testing.T) {
	for _, tc := range []struct {
		mode      theme.AppearanceMode
		lightPill bool
	}{
		{theme.AppearanceLight, false},
		{theme.AppearanceDark, true},
		{theme.AppearanceBlack, true},
	} {
		t.Run(fmt.Sprint(tc.mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			var s notificationcenter.State
			if err := s.SetItems(unreadSnapshot(1)); err != nil {
				t.Fatal(err)
			}
			tt := tester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Style(st.Background(app.Tokens().Surface.Canvas)).Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{})
				})
			}, 480, 360)

			rest := bellIconPixels(t, tt, 1)
			if err := s.SetItems(unreadSnapshot(2)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if bytes.Equal(rest, bellIconPixels(t, tt, 2)) {
				t.Fatalf("mode %v: bell did not animate", tc.mode)
			}
			tr, _ := tt.AccessByRole(ui.RoleButton, "通知，2 条未读")
			pill, ink, _ := detectBadgePill(tt.Image(), tr.Bounds, tc.lightPill, false)
			if pill == 0 || ink == 0 {
				t.Fatalf("mode %v: badge not visible during pop (pill=%d ink=%d)", tc.mode, pill, ink)
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatalf("mode %v: animation never settled", tc.mode)
			}
			if !bytes.Equal(rest, bellIconPixels(t, tt, 2)) {
				t.Fatalf("mode %v: bell did not return to rest", tc.mode)
			}
			pill, ink, _ = detectBadgePill(tt.Image(), tr.Bounds, tc.lightPill, false)
			if pill == 0 || ink == 0 {
				t.Fatalf("mode %v: settled badge not visible (pill=%d ink=%d)", tc.mode, pill, ink)
			}
		})
	}
}

func TestUnreadBadgeCentersNumeralWithoutStrayDot(t *testing.T) {
	checkCentered := func(t *testing.T, tt *ui.Tester, lightPill bool, n int) int {
		t.Helper()
		tr, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", n))
		if !ok {
			t.Fatalf("missing trigger for %d unread", n)
		}
		img := tt.Image()
		pillPx, inkPx, bounds := detectBadgePill(img, tr.Bounds, lightPill, false)
		if pillPx == 0 || inkPx == 0 {
			t.Fatalf("count=%d: missing pill or ink (pill=%d ink=%d)", n, pillPx, inkPx)
		}
		if bounds.Dx() < 16 || bounds.Dy() < 16 || bounds.Dy() > 19 {
			t.Fatalf("count=%d: unexpected badge bounds %v", n, bounds)
		}
		// Find horizontal span of interior numeral ink strictly inside the pill.
		minX, maxX := bounds.Max.X, bounds.Min.X-1
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if !insideRoundedPill(x, y, bounds.Min.X, bounds.Max.X-1, bounds.Min.Y, bounds.Max.Y-1, 1.5) {
					continue
				}
				lum := pixelLuma(img.At(x, y))
				isInk := (!lightPill && lum > 22000) || (lightPill && lum < 43000)
				if isInk {
					minX, maxX = min(minX, x), max(maxX, x)
				}
			}
		}
		if maxX < minX {
			t.Fatalf("count=%d: no interior ink bounds found inside %v", n, bounds)
		}
		pillCenterX := float64(bounds.Min.X+bounds.Max.X-1) / 2
		inkCenterX := float64(minX+maxX) / 2
		if diff := math.Abs(inkCenterX - pillCenterX); diff > 1.5 {
			t.Fatalf("count=%d: numeral off-center inside badge pill: inkX=[%d..%d] center=%.1f pillX=[%d..%d] center=%.1f",
				n, minX, maxX, inkCenterX, bounds.Min.X, bounds.Max.X-1, pillCenterX)
		}
		// Single-digit badge must not carry an extra 8-DIP sibling dot beside the numeral.
		if n < 10 && (maxX-minX+1) > 9 {
			t.Fatalf("count=%d: interior ink span too wide (%d px in %v), indicating stray dot content", n, maxX-minX+1, bounds)
		}
		return bounds.Dx()
	}

	modes := []struct {
		mode      theme.AppearanceMode
		lightPill bool
	}{
		{theme.AppearanceLight, false},
		{theme.AppearanceDark, true},
		{theme.AppearanceBlack, true},
	}
	for _, tc := range modes {
		t.Run(string(tc.mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			var state notificationcenter.State
			if err := state.SetItems(unreadSnapshot(3)); err != nil {
				t.Fatal(err)
			}
			tt := tester(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24), st.Background(app.Tokens().Surface.Canvas)).Children(func() {
					notificationcenter.Center(&state, notificationcenter.Options{})
				})
			}, 480, 360, true)

			w3 := checkCentered(t, tt, tc.lightPill, 3)
			if err := state.SetItems(unreadSnapshot(4)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			w4 := checkCentered(t, tt, tc.lightPill, 4)
			if math.Abs(float64(w3-w4)) > 1 {
				t.Fatalf("single-digit widths drifted: w3=%d w4=%d", w3, w4)
			}

			if err := state.SetItems(unreadSnapshot(10)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			w10 := checkCentered(t, tt, tc.lightPill, 10)
			if w10 <= w4 {
				t.Fatalf("two-digit badge did not widen: w4=%d w10=%d", w4, w10)
			}

			if err := state.SetItems(nil); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tr0, ok := tt.AccessByRole(ui.RoleButton, "通知，0 条未读")
			if !ok {
				t.Fatal("missing trigger after marking all read")
			}
			if pillPx, _, _ := detectBadgePill(tt.Image(), tr0.Bounds, tc.lightPill, false); pillPx != 0 {
				t.Fatalf("all-read state left %d badge pixels visible", pillPx)
			}
		})
	}

	// Live theme switches preserve pill size, centered numeral, and theme ink
	// without letting the underlying badge dot style overwrite them.
	t.Run("live-theme-switch", func(t *testing.T) {
		appSig := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		var state notificationcenter.State
		if err := state.SetItems(unreadSnapshot(3)); err != nil {
			t.Fatal(err)
		}
		tt := tester(t, func() {
			theme.AdoptAppearance(appSig)
			tok := theme.TokensOf()
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24), st.Background(func() st.Color { return tok.Get().Surface.Canvas })).Children(func() {
				notificationcenter.Center(&state, notificationcenter.Options{})
			})
		}, 480, 360, true)

		initial := checkCentered(t, tt, false, 3)
		for _, tc := range modes[1:] {
			appSig.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}))
			tt.Frame()
			width := checkCentered(t, tt, tc.lightPill, 3)
			if math.Abs(float64(width-initial)) > 1 {
				t.Fatalf("mode=%v: badge width changed from %d to %d", tc.mode, initial, width)
			}
		}
	})
}
