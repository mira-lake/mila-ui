package messagenav_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func paintedPreviewTopY(img *image.RGBA, x0, x1 int, bg color.RGBA) (int, bool) {
	b := img.Bounds()
	x0 = max(b.Min.X, x0)
	x1 = min(b.Max.X, x1)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != bg {
				return y, true
			}
		}
	}
	return 0, false
}

func tickSpan(t *testing.T, tt *ui.Tester, label string, bgX int) (left, right, width int) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing rail tick %q", label)
	}
	r := a.Bounds
	img := tt.Image()
	y := int(r.Y + r.H/2)
	bg := img.RGBAAt(bgX, img.Bounds().Max.Y-2)
	left, right = int(r.X+r.W)+1, -1
	for x := int(r.X); x < int(r.X+r.W); x++ {
		if img.RGBAAt(x, y) != bg {
			if x < left {
				left = x
			}
			if x > right {
				right = x
			}
			width++
		}
	}
	return left, right, width
}

func TestRailFirstHoverPreviewEntersWithoutDownwardJump(t *testing.T) {
	const (
		winW = 600
		winH = 530
	)
	makeEntries := func() []messagenav.Entry {
		entries := make([]messagenav.Entry, 24)
		for i := range entries {
			entries[i] = messagenav.Entry{
				ID:     fmt.Sprintf("turn-%d", i+1),
				Round:  i + 1,
				Label:  fmt.Sprintf("Turn %02d source heading", i+1),
				Detail: fmt.Sprintf("Detailed preview body for turn %02d explaining the design step.", i+1),
				Meta:   fmt.Sprintf("Turn %d", i+1),
			}
		}
		entries[3].Label = "Short"
		entries[3].Detail = ""
		entries[4].Label = strings.Repeat("Long preview heading covering several wrapped lines ", 3)
		entries[4].Detail = strings.Repeat("Detailed wrapped preview copy covering multiple lines of conversation context. ", 5)
		return entries
	}

	assertContinuousEntrance := func(t *testing.T, tt *ui.Tester, name string, bg color.RGBA, startOffset time.Duration) ui.Rect {
		t.Helper()
		type sample struct {
			at      time.Duration
			boundY  float32
			boundH  float32
			boundX  float32
			boundW  float32
			paintY  int
			painted bool
		}
		var samples []sample
		elapsed := startOffset
		const step = 6 * time.Millisecond
		for elapsed < 420*time.Millisecond {
			tt.Advance(step)
			elapsed += step
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || tip.Bounds.H <= 0 {
				continue
			}
			img := tt.Image()
			py, pok := paintedPreviewTopY(img, int(tip.Bounds.X)+8, int(tip.Bounds.X+tip.Bounds.W)-8, bg)
			samples = append(samples, sample{
				at:      elapsed,
				boundY:  tip.Bounds.Y,
				boundH:  tip.Bounds.H,
				boundX:  tip.Bounds.X,
				boundW:  tip.Bounds.W,
				paintY:  py,
				painted: pok,
			})
		}
		if len(samples) < 5 {
			t.Fatalf("%s: expected multiple intermediate frames, got %d", name, len(samples))
		}
		settled := samples[len(samples)-1]
		if !settled.painted {
			t.Fatalf("%s: settled preview not painted at %+v", name, settled)
		}
		maxDrift := float32(6)
		for _, sm := range samples {
			if diff := float32(math.Abs(float64(sm.boundY - settled.boundY))); diff > maxDrift {
				t.Fatalf("%s: accessible Y jumped at %v: got %.1f want %.1f (first=%.1f, H=%.1f)",
					name, sm.at, sm.boundY, settled.boundY, samples[0].boundY, settled.boundH)
			}
			if sm.painted {
				if diff := math.Abs(float64(sm.paintY - settled.paintY)); diff > 10 {
					t.Fatalf("%s: painted top Y jumped at %v: got %d want %d (boundY=%.1f settledBoundY=%.1f)",
						name, sm.at, sm.paintY, settled.paintY, sm.boundY, settled.boundY)
				}
			}
		}
		return ui.Rect{X: settled.boundX, Y: settled.boundY, W: settled.boundW, H: settled.boundH}
	}

	t.Run("cold-start-middle-tick-and-rehover", func(t *testing.T) {
		var state messagenav.State
		entries := makeEntries()
		bgHex := s.Hex("#f7f6f2")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(bgHex)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{Height: 320, ActiveID: prop.Str("turn-1")})
			})
		}, testkit.WithSize(winW, winH), testkit.WithMode(theme.AppearanceLight))
		bg := h.Image().RGBAAt(winW-2, winH-2)

		row, ok := h.Find(entries[10].Label)
		if !ok {
			t.Fatal("target tick missing")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		settled := assertContinuousEntrance(t, h.Tester, "cold-start", bg, 0)
		if settled.Y < 12 || settled.Y > row.Y+row.H {
			t.Fatalf("settled preview not beside target tick: row=%+v tip=%+v", row, settled)
		}

		h.MoveTo(ui.Point{X: winW - 20, Y: winH - 20})
		h.Advance(210 * time.Millisecond)
		row2, _ := h.Find(entries[14].Label)
		h.MoveTo(ui.Point{X: row2.X + row2.W/2, Y: row2.Y + row2.H/2})
		assertContinuousEntrance(t, h.Tester, "rehover-after-exit-warm", bg, 0)

		h.MoveTo(ui.Point{X: winW - 20, Y: winH - 20})
		h.Advance(600 * time.Millisecond)
		row3, _ := h.Find(entries[8].Label)
		h.MoveTo(ui.Point{X: row3.X + row3.W/2, Y: row3.Y + row3.H/2})
		assertContinuousEntrance(t, h.Tester, "rehover-cold", bg, 0)
	})

	t.Run("window-edges-and-short-long-content", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			index int
		}{
			{"top-edge", 0},
			{"bottom-edge", 23},
			{"short-content", 3},
			{"long-content", 4},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var state messagenav.State
				entries := makeEntries()
				bgHex := s.Hex("#f7f6f2")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(bgHex)).Children(func() {
						messagenav.Rail(&state, entries, messagenav.Options{Height: 320, ActiveID: prop.Str("turn-1")})
					})
				}, testkit.WithSize(winW, 300), testkit.WithMode(theme.AppearanceLight))
				bg := h.Image().RGBAAt(winW-2, 298)
				row, ok := h.Find(entries[tc.index].Label)
				if !ok {
					t.Fatalf("tick %d missing", tc.index)
				}
				h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
				settled := assertContinuousEntrance(t, h.Tester, tc.name, bg, 0)
				if settled.Y < 12 || settled.Y+settled.H > 300-12+0.5 {
					t.Fatalf("%s: preview escaped window edge margin: %+v", tc.name, settled)
				}
			})
		}
	})

	t.Run("warm-handoff-short-to-long-stays-monotonic", func(t *testing.T) {
		var state messagenav.State
		entries := makeEntries()
		h := testkit.New(t, func() {
			messagenav.Rail(&state, entries, messagenav.Options{Height: 320, ActiveID: prop.Str("turn-1")})
		}, testkit.WithSize(winW, 300), testkit.WithMode(theme.AppearanceLight))
		shortRow, _ := h.Find(entries[3].Label)
		longRow, _ := h.Find(entries[4].Label)
		h.MoveTo(ui.Point{X: shortRow.X + shortRow.W/2, Y: shortRow.Y + shortRow.H/2})
		h.Advance(350 * time.Millisecond)
		tipShort, ok := h.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatal("short preview missing")
		}
		h.MoveTo(ui.Point{X: longRow.X + longRow.W/2, Y: longRow.Y + longRow.H/2})
		var ys []float32
		for range 30 {
			h.Advance(10 * time.Millisecond)
			if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				ys = append(ys, tip.Bounds.Y)
			}
		}
		if len(ys) < 10 {
			t.Fatalf("too few warm handoff samples: %d", len(ys))
		}
		endY := ys[len(ys)-1]
		lo := min(tipShort.Bounds.Y, endY) - 8
		hi := max(tipShort.Bounds.Y, endY) + 8
		for i, y := range ys {
			if y < lo || y > hi {
				t.Fatalf("warm handoff jumped outside [%v, %v] at sample %d: %v", lo, hi, i, y)
			}
		}
	})

	t.Run("keyboard-preview-and-reduced-motion", func(t *testing.T) {
		for _, reducedMode := range []string{"normal", "option-reduced", "system-reduced"} {
			t.Run(reducedMode, func(t *testing.T) {
				var state messagenav.State
				entries := makeEntries()
				bgHex := s.Hex("#f7f6f2")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(bgHex)).Children(func() {
						messagenav.Rail(&state, entries, messagenav.Options{
							Height:   320,
							ActiveID: prop.Str("turn-10"),
						})
					})
				}, testkit.WithSize(winW, winH), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reducedMode == "option-reduced"))
				if reducedMode == "system-reduced" {
					h.SetPreferences(ui.Preferences{ReduceMotion: true})
					h.Frame()
				}
				bg := h.Image().RGBAAt(winW-2, winH-2)
				if err := h.Click(entries[9].Label); err != nil {
					t.Fatal(err)
				}
				h.Key(0, ui.KeyDown)
				if reducedMode == "normal" {
					first := assertContinuousEntrance(t, h.Tester, "keyboard-first", bg, 0)
					h.Key(0, ui.KeyDown)
					h.Advance(30 * time.Millisecond)
					mid, ok := h.AccessByRole(ui.RoleTooltip, "")
					h.Advance(300 * time.Millisecond)
					after, ok2 := h.AccessByRole(ui.RoleTooltip, "")
					if !ok || !ok2 || mid.Bounds.Y <= first.Y || mid.Bounds.Y >= after.Bounds.Y {
						t.Fatalf("keyboard glide lost smooth handoff: first=%v mid=%v after=%v", first.Y, mid.Bounds.Y, after.Bounds.Y)
					}
				} else {
					tip0, ok := h.AccessByRole(ui.RoleTooltip, "")
					if !ok || tip0.Bounds.H <= 0 {
						t.Fatal("reduced-motion keyboard preview missing")
					}
					for range 10 {
						h.Advance(20 * time.Millisecond)
						tipN, ok := h.AccessByRole(ui.RoleTooltip, "")
						if !ok || tipN.Bounds.Y != tip0.Bounds.Y {
							t.Fatalf("reduced-motion preview moved: %v -> %v", tip0.Bounds.Y, tipN.Bounds.Y)
						}
					}
				}
			})
		}
	})
}

func TestRailRestingStaircaseStartAlignedChaptersAndRTL(t *testing.T) {
	t.Run("resting-staircase-first-middle-last-and-pointer-leave", func(t *testing.T) {
		entries := make([]messagenav.Entry, 8)
		for i := range entries {
			entries[i] = messagenav.Entry{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Turn %d", i+1)}
		}
		for _, activeIdx := range []int{0, 3, 7} {
			t.Run(fmt.Sprintf("active=%d", activeIdx), func(t *testing.T) {
				var state messagenav.State
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Palette.Background)).Children(func() {
						messagenav.Rail(&state, entries, messagenav.Options{
							Height:   200,
							ActiveID: prop.Str(entries[activeIdx].ID),
						})
					})
				}, testkit.WithSize(240, 220), testkit.WithMode(theme.AppearanceLight))

				checkStaircase := func(phase string) {
					t.Helper()
					widths := make([]int, len(entries))
					lefts := make([]int, len(entries))
					for i, e := range entries {
						left, _, w := tickSpan(t, h.Tester, e.Label, 230)
						widths[i], lefts[i] = w, left
					}
					for i := 1; i < len(lefts); i++ {
						if lefts[i] != lefts[0] {
							t.Fatalf("%s: ticks not left-aligned: lefts=%v", phase, lefts)
						}
					}
					for i, w := range widths {
						dist := i - activeIdx
						if dist < 0 {
							dist = -dist
						}
						switch dist {
						case 0:
							if w < 15 || w > 17 {
								t.Fatalf("%s: active tick width=%d want ~16 (all=%v)", phase, w, widths)
							}
						case 1:
							if w < 10 || w > 12 {
								t.Fatalf("%s: ±1 tick width=%d want ~11 (all=%v)", phase, w, widths)
							}
						case 2:
							if w < 6 || w > 8 {
								t.Fatalf("%s: ±2 tick width=%d want ~7 (all=%v)", phase, w, widths)
							}
						default:
							if w < 3 || w > 5 {
								t.Fatalf("%s: distant tick width=%d want ~4 (all=%v)", phase, w, widths)
							}
						}
					}
				}

				checkStaircase("initial-rest")
				farIdx := (activeIdx + 4) % len(entries)
				farRow, _ := h.Find(entries[farIdx].Label)
				h.MoveTo(ui.Point{X: farRow.X + farRow.W/2, Y: farRow.Y + farRow.H/2})
				h.Advance(300 * time.Millisecond)
				_, _, hoveredW := tickSpan(t, h.Tester, entries[farIdx].Label, 230)
				if hoveredW < 22 || hoveredW > 28 {
					t.Fatalf("hovered tick width=%d want 22..28", hoveredW)
				}
				h.MoveTo(ui.Point{X: 220, Y: 200})
				h.Advance(600 * time.Millisecond)
				checkStaircase("after-leave")
			})
		}
	})

	t.Run("absent-active-id-stays-quiet", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "a", Label: "One"},
			{ID: "b", Label: "Two"},
			{ID: "c", Label: "Three"},
		}
		h := testkit.New(t, func() {
			messagenav.Rail(&state, entries, messagenav.Options{ActiveID: prop.Str("missing")})
		}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		for _, e := range entries {
			_, _, w := tickSpan(t, h.Tester, e.Label, 190)
			if w < 3 || w > 5 {
				t.Fatalf("absent ActiveID silently highlighted %s: width=%d", e.Label, w)
			}
		}
	})

	t.Run("chapters-stay-distinguishable-at-rest", func(t *testing.T) {
		var state messagenav.State
		entries := []messagenav.Entry{
			{ID: "t1", Label: "Turn 1"},
			{ID: "c1", Kind: messagenav.Chapter, Label: "Chapter 1"},
			{ID: "t2", Label: "Turn 2"},
			{ID: "t3", Label: "Turn 3"},
			{ID: "t4", Label: "Turn 4"},
			{ID: "c2", Kind: messagenav.Chapter, Label: "Chapter 2"},
		}
		h := testkit.New(t, func() {
			messagenav.Rail(&state, entries, messagenav.Options{ActiveID: prop.Str("t1")})
		}, testkit.WithSize(200, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		_, _, activeW := tickSpan(t, h.Tester, "Turn 1", 190)
		_, _, nearChapterW := tickSpan(t, h.Tester, "Chapter 1", 190)
		_, _, farTurnW := tickSpan(t, h.Tester, "Turn 4", 190)
		_, _, farChapterW := tickSpan(t, h.Tester, "Chapter 2", 190)
		if !(activeW > nearChapterW && farChapterW > farTurnW) {
			t.Fatalf("chapter hierarchy off: active=%d nearChapter=%d farChapter=%d farTurn=%d",
				activeW, nearChapterW, farChapterW, farTurnW)
		}
	})

	t.Run("rtl-mirrors-ticks-and-directory-trigger", func(t *testing.T) {
		entries := []messagenav.Entry{
			{ID: "a", Label: "Opening"},
			{ID: "b", Label: "Second"},
			{ID: "c", Label: "Third"},
			{ID: "d", Label: "Fourth"},
		}
		for _, rtl := range []bool{false, true} {
			name := "ltr"
			if rtl {
				name = "rtl"
			}
			t.Run(name, func(t *testing.T) {
				var state messagenav.NavigatorState
				dir := ui.LeftToRight
				if rtl {
					dir = ui.RightToLeft
				}
				h := testkit.New(t, func() {
					ui.Column().Direction(dir).Style(s.Size(s.Fill, s.Fill), s.Background(s.Palette.Background)).Children(func() {
						messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
							Options: messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("a")},
						})
					})
				}, testkit.WithSize(240, 200), testkit.WithMode(theme.AppearanceLight))
				h.SetLocale("en")

				trigger, ok := h.AccessByRole(ui.RoleButton, "Open turn directory")
				if !ok {
					t.Fatal("directory trigger missing")
				}
				firstRow, ok := h.Find("Opening")
				if !ok {
					t.Fatal("first tick missing")
				}
				if rtl {
					if trigger.Bounds.X+trigger.Bounds.W != firstRow.X+firstRow.W {
						t.Fatalf("RTL trigger not aligned to rail start (right): trigger=%+v row=%+v", trigger.Bounds, firstRow)
					}
				} else {
					if trigger.Bounds.X != firstRow.X {
						t.Fatalf("LTR trigger not aligned to rail start (left): trigger=%+v row=%+v", trigger.Bounds, firstRow)
					}
				}

				baseLeft, baseRight, _ := tickSpan(t, h.Tester, "Opening", 120)
				for _, e := range entries[1:] {
					l, r, _ := tickSpan(t, h.Tester, e.Label, 120)
					if rtl {
						if r != baseRight {
							t.Fatalf("RTL tick %s not right-aligned: right=%d want=%d", e.Label, r, baseRight)
						}
					} else {
						if l != baseLeft {
							t.Fatalf("LTR tick %s not left-aligned: left=%d want=%d", e.Label, l, baseLeft)
						}
					}
				}

				fourthRow, _ := h.Find("Fourth")
				h.MoveTo(ui.Point{X: fourthRow.X + fourthRow.W/2, Y: fourthRow.Y + fourthRow.H/2})
				h.Advance(250 * time.Millisecond)
				l, r, w := tickSpan(t, h.Tester, "Fourth", 120)
				if w < 22 || w > 28 {
					t.Fatalf("%s hovered tick width=%d want 22..28", name, w)
				}
				if rtl && r != baseRight {
					t.Fatalf("RTL hover moved fixed right edge: got %d want %d", r, baseRight)
				}
				if !rtl && l != baseLeft {
					t.Fatalf("LTR hover moved fixed left edge: got %d want %d", l, baseLeft)
				}
				img := h.Image()
				bg := img.RGBAAt(120, int(trigger.Bounds.Y+trigger.Bounds.H/2))
				iconLeft, iconRight := 1<<30, -1
				for py := int(trigger.Bounds.Y); py < int(trigger.Bounds.Y+trigger.Bounds.H); py++ {
					for px := int(trigger.Bounds.X); px < int(trigger.Bounds.X+trigger.Bounds.W); px++ {
						if img.RGBAAt(px, py) != bg {
							if px < iconLeft {
								iconLeft = px
							}
							if px > iconRight {
								iconRight = px
							}
						}
					}
				}
				stemX, stemSpan := -1, 0
				for px := iconLeft; px <= iconRight; px++ {
					span := 0
					for py := int(trigger.Bounds.Y); py < int(trigger.Bounds.Y+trigger.Bounds.H); py++ {
						if img.RGBAAt(px, py) != bg {
							span++
						}
					}
					if span > stemSpan || (rtl && span == stemSpan) {
						stemSpan = span
						stemX = px
					}
				}
				if rtl {
					if diff := stemX - baseRight; diff < -2 || diff > 2 {
						t.Fatalf("RTL ListTree stem misaligned from tick right baseline: stemX=%d baseRight=%d icon=%d..%d", stemX, baseRight, iconLeft, iconRight)
					}
				} else {
					if diff := stemX - baseLeft; diff < -2 || diff > 2 {
						t.Fatalf("LTR ListTree stem misaligned from tick left baseline: stemX=%d baseLeft=%d icon=%d..%d", stemX, baseLeft, iconLeft, iconRight)
					}
				}
			})
		}
	})
}

func relLumRGBA(c color.RGBA) float64 {
	chanLum := func(v uint8) float64 {
		f := float64(v) / 255.0
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*chanLum(c.R) + 0.7152*chanLum(c.G) + 0.0722*chanLum(c.B)
}

func contrastRatioRGBA(a, b color.RGBA) float64 {
	la, lb := relLumRGBA(a), relLumRGBA(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func hasPaintedOverlayPixels(tt *ui.Tester, x0, x1, y0, y1 int, bg color.RGBA) bool {
	img := tt.Image()
	b := img.Bounds()
	x0, x1 = max(x0, b.Min.X), min(x1, b.Max.X)
	y0, y1 = max(y0, b.Min.Y), min(y1, b.Max.Y)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

func TestRailPreviewClearedOnStateSwapHideAndDisable(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
		{ID: "t3", Label: "Third turn", Detail: "Closing context.", Meta: "Turn 3"},
	}

	t.Run("state-swap-during-exit-clears-first-frame", func(t *testing.T) {
		var navA, navB messagenav.NavigatorState
		activeNav := ui.NewSignal(&navA)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				ui.DynamicOn(activeNav.Get, func(st *messagenav.NavigatorState) {
					messagenav.Navigator(st, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t1"), Height: 200},
					})
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
		bg := h.Image().RGBAAt(460, 280)
		row, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("target tick missing")
		}
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(250 * time.Millisecond)
		if !hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("preview did not paint before state swap")
		}
		h.MoveTo(ui.Point{X: 420, Y: 250})
		h.Advance(100 * time.Millisecond)
		activeNav.Set(&navB)
		h.Frame()
		if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("swapping NavigatorState left old session preview pixels painted on frame 1")
		}
	})

	t.Run("ancestor-hidden-during-exit-clears-first-frame", func(t *testing.T) {
		var state messagenav.State
		hide := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				ui.Column().Hidden(hide).Children(func() {
					messagenav.Rail(&state, entries, messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t1"), Height: 200})
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
		bg := h.Image().RGBAAt(460, 280)
		row, _ := h.Find("Second turn")
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(250 * time.Millisecond)
		if !hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("preview did not paint before hide")
		}
		h.MoveTo(ui.Point{X: 420, Y: 250})
		h.Advance(100 * time.Millisecond)
		hide.Set(true)
		h.Frame()
		if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("hiding ancestor during exit left preview pixels painted on frame 1")
		}
	})

	t.Run("ancestor-disabled-clears-hovered-preview", func(t *testing.T) {
		var state messagenav.State
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				ui.Column().Disabled(disabled).Children(func() {
					messagenav.Rail(&state, entries, messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t1"), Height: 200})
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))
		bg := h.Image().RGBAAt(460, 280)
		row, _ := h.Find("Second turn")
		h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		h.Advance(250 * time.Millisecond)
		if !hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("preview did not paint before disable")
		}
		disabled.Set(true)
		h.Frame()
		// Ancestor Disabled is observed during paint via the zero-focus probe
		// and retires cleanly on the next frame with zero fade ghost.
		h.Frame()
		if hasPaintedOverlayPixels(h.Tester, 60, 460, 0, 300, bg) {
			t.Fatal("disabling ancestor left hovered preview pixels painted")
		}
	})
}

func TestRailBottomEdgeShortToLongHandoffStaysInsideWindow(t *testing.T) {
	const winW, winH, edge = 600, 300, 12
	entries := make([]messagenav.Entry, 0, 22)
	for i := 1; i <= 20; i++ {
		entries = append(entries, messagenav.Entry{
			ID:    fmt.Sprintf("turn-%d", i),
			Label: fmt.Sprintf("Turn %d summary", i),
		})
	}
	entries = append(entries,
		messagenav.Entry{
			ID:    "turn-short",
			Label: "Short penultimate",
		},
		messagenav.Entry{
			ID:     "turn-long",
			Label:  "Long final turn with enough headline text to wrap across multiple lines inside the preview card",
			Detail: "Detailed multi-line reply summary that forces the bottom preview card to expand significantly upward so every line stays inside the viewport without clipping past the window bottom.",
			Meta:   "Turn 22",
		},
	)
	for _, tc := range []struct {
		name         string
		appearance   theme.AppearanceMode
		shadowMargin int
	}{
		{"light", theme.AppearanceLight, 6},
		{"oled", theme.AppearanceBlack, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state messagenav.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Background(s.Palette.Background)).Children(func() {
					messagenav.Rail(&state, entries, messagenav.Options{
						Label:    prop.Str("Turns"),
						ActiveID: prop.Str("turn-1"),
						Height:   276,
					})
				})
			}, testkit.WithSize(winW, winH), testkit.WithMode(tc.appearance))

			shortRow, ok := h.Find("Short penultimate")
			if !ok {
				t.Fatal("penultimate row missing")
			}
			longRow, ok := h.Find("Long final turn with enough headline text to wrap across multiple lines inside the preview card")
			if !ok {
				t.Fatal("last row missing")
			}
			h.MoveTo(ui.Point{X: shortRow.X + shortRow.W/2, Y: shortRow.Y + shortRow.H/2})
			h.Advance(350 * time.Millisecond)

			bg := h.Image().RGBAAt(winW-4, 4)
			findTip := func() (ui.Rect, bool) {
				tip, ok := h.AccessByRole(ui.RoleTooltip, "")
				return tip.Bounds, ok
			}
			paintedSpan := func() (top, bot int, ok bool) {
				img := h.Image()
				top, bot = winH, -1
				for y := 0; y < winH; y++ {
					for x := 56; x < winW-4; x++ {
						px := img.RGBAAt(x, y)
						d := absInt(int(px.R)-int(bg.R)) + absInt(int(px.G)-int(bg.G)) + absInt(int(px.B)-int(bg.B))
						if d > 18 {
							if y < top {
								top = y
							}
							if y > bot {
								bot = y
							}
						}
					}
				}
				return top, bot, bot >= top
			}
			checkSequence := func(label string, target ui.Rect) {
				h.MoveTo(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2})
				for step := range 22 {
					if step > 0 {
						h.Advance(16 * time.Millisecond)
					}
					b, found := findTip()
					if !found {
						t.Fatalf("%s step %d: preview missing", label, step)
					}
					if b.Y < edge-1 || b.Y+b.H > float32(winH-edge)+1 {
						t.Fatalf("%s step %d: preview clipped outside safe window [%d..%d]: bounds=%+v (bottom=%.1f)",
							label, step, edge, winH-edge, b, b.Y+b.H)
					}
					if top, bot, ok := paintedSpan(); ok {
						if top < edge-tc.shadowMargin || bot > winH-edge+tc.shadowMargin || bot >= winH-1 {
							t.Fatalf("%s step %d: painted preview clipped outside window: top=%d bot=%d (winH=%d)",
								label, step, top, bot, winH)
						}
					}
				}
			}

			checkSequence("short-to-long", longRow)
			checkSequence("long-to-short", shortRow)
		})
	}
}

func TestRailDistantTickContrastAndFractionalDPI(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "One"},
		{ID: "t2", Label: "Two"},
		{ID: "t3", Label: "Three"},
		{ID: "t4", Label: "Four"},
		{ID: "t5", Label: "Five"},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		var state messagenav.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t1")})
			})
		}, testkit.WithSize(200, 140), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		img := h.Image()
		bg := img.RGBAAt(180, 100)
		farRow, _ := h.Find("Five")
		actRow, _ := h.Find("One")
		samplePeak := func(r ui.Rect) color.RGBA {
			best, bestCR := bg, 1.0
			for py := int(r.Y); py < int(r.Y+r.H); py++ {
				for px := int(r.X); px < int(r.X+r.W); px++ {
					pxc := img.RGBAAt(px, py)
					if cr := contrastRatioRGBA(pxc, bg); cr > bestCR {
						bestCR = cr
						best = pxc
					}
				}
			}
			return best
		}
		farCR := contrastRatioRGBA(samplePeak(farRow), bg)
		actCR := contrastRatioRGBA(samplePeak(actRow), bg)
		if farCR < 3.0 || actCR <= farCR*3 {
			t.Fatalf("mode=%v contrast off: far=%.2f:1 (want >=3.0) active=%.2f:1", mode, farCR, actCR)
		}
	}

	measureThick := func(padTop float32) int {
		var state messagenav.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(padTop, 16, 16, 16), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t1")})
			})
		}, testkit.WithSize(200, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetScale(1.5)
		h.Frame()
		img := h.Image()
		bg := img.RGBAAt(img.Bounds().Max.X-4, img.Bounds().Max.Y-4)
		farRow, _ := h.Find("Five")
		y0, y1 := int(math.Floor(float64(farRow.Y*1.5))), int(math.Ceil(float64((farRow.Y+farRow.H)*1.5)))
		x0, x1 := int(math.Floor(float64(farRow.X*1.5))), int(math.Ceil(float64((farRow.X+farRow.W)*1.5)))
		rows := 0
		for py := y0; py < y1; py++ {
			hit := false
			for px := x0; px < x1; px++ {
				if img.RGBAAt(px, py) != bg {
					hit = true
					break
				}
			}
			if hit {
				rows++
			}
		}
		return rows
	}
	r0, rHalf := measureThick(16), measureThick(16.5)
	if r0 == 0 || r0 != rHalf {
		t.Fatalf("1.5x fractional DPI tick thickness drifted across 0.5 DIP parent offset: pad16=%dpx pad16.5=%dpx", r0, rHalf)
	}
}

func TestRailWavePurePaintAndDynamicThemedSignal(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	scoped := ui.NewSignal(lightApp.Theme)
	entriesSig := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "t1", Label: "Turn 1", Round: 1},
		{ID: "t2", Label: "Turn 2", Round: 2},
		{ID: "t3", Label: "Turn 3", Round: 3},
	}, nil)
	entriesMemo := ui.NewMemoFunc(func() []messagenav.Entry { return entriesSig.Get() }, nil)

	var railState messagenav.State
	h := testkit.New(t, func() {
		ui.Themed(scoped).Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
			messagenav.Rail(&railState, entriesMemo, messagenav.Options{
				Label:    prop.Str("Turns"),
				ActiveID: prop.Str("t1"),
				Height:   120,
			})
		})
	}, testkit.WithSize(240, 180), testkit.WithMode(theme.AppearanceLight))

	// Steady wave animation frames (before the 70ms hover preview opens)
	// must be pure paint (Made == 0, Measured == 0).
	row, ok := h.Find("Turn 3")
	if !ok {
		t.Fatal("target tick missing")
	}
	h.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	before := h.Stats()
	h.Frame()
	h.Frame()
	after := h.Stats()
	if after.Painted <= before.Painted {
		t.Fatal("expected wave animation frames to paint")
	}
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("steady wave frames rebuilt or relaid out: made +%d measured +%d", after.Made-before.Made, after.Measured-before.Measured)
	}

	// Dynamic ui.Themed(signal) switch updates painted ticks cleanly.
	h.MoveTo(ui.Point{X: 220, Y: 160})
	h.Advance(600 * time.Millisecond)
	row1, _ := h.Find("Turn 1")
	beforePx := h.Image().RGBAAt(int(row1.X+10), int(row1.Y+row1.H/2))
	scoped.Set(blackApp.Theme)
	h.Frame()
	h.Frame()
	afterPx := h.Image().RGBAAt(int(row1.X+10), int(row1.Y+row1.H/2))
	if beforePx == afterPx {
		t.Fatalf("rail ignored dynamic ui.Themed(signal) switch: before=%v after=%v", beforePx, afterPx)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
