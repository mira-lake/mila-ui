package messagenav_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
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
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing rail tick %q", label)
	}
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

	// assertContinuousEntrance advances frame-by-frame through preview opening
	// and verifies both accessible Y and painted pixel top Y stay continuous
	// with the settled position (no downward jump like 94.5 -> 189.1 -> 94.5).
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
		// Enter uses Scale: 0.965 around vertically centered AttachedOrigin,
		// so painted top Y can be at most ~0.02*H + 3px (plus shadow blur) near settled.
		maxDrift := float32(6)
		for _, s := range samples {
			if diff := float32(math.Abs(float64(s.boundY - settled.boundY))); diff > maxDrift {
				t.Fatalf("%s: accessible Y jumped at %v: got %.1f want %.1f (first=%.1f, H=%.1f)",
					name, s.at, s.boundY, settled.boundY, samples[0].boundY, settled.boundH)
			}
			if s.painted {
				if diff := math.Abs(float64(s.paintY - settled.paintY)); diff > 10 {
					t.Fatalf("%s: painted top Y jumped at %v: got %d want %d (boundY=%.1f settledBoundY=%.1f)",
						name, s.at, s.paintY, settled.paintY, s.boundY, settled.boundY)
				}
			}
		}
		return ui.Rect{X: settled.boundX, Y: settled.boundY, W: settled.boundW, H: settled.boundH}
	}

	t.Run("cold-start-middle-tick-and-rehover", func(t *testing.T) {
		var state messagenav.State
		entries := makeEntries()
		bgHex := ui.Hex("#f7f6f2")
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Background(bgHex).Children(func() {
				messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{Height: 320, ActiveID: "turn-1"})
			})
		}, winW, winH)
		bg := tt.Image().RGBAAt(winW-2, winH-2)

		// Hover tick at Y=120 (index 10, 10*12 = 120 DIP).
		row, ok := tt.Find(entries[10].Label)
		if !ok {
			t.Fatal("target tick missing")
		}
		tt.Move(row.X+row.W/2, row.Y+row.H/2)
		settled := assertContinuousEntrance(t, tt, "cold-start", bg, 0)
		if settled.Y < 12 || settled.Y > row.Y+row.H {
			t.Fatalf("settled preview not beside target tick: row=%+v tip=%+v", row, settled)
		}

		// Leave rail completely, let exit finish, then re-hover within warm window and after cold window.
		tt.Move(winW-20, winH-20)
		tt.Advance(140 * time.Millisecond) // past 100ms exit, still inside 350ms warm window
		row2, _ := tt.Find(entries[14].Label)
		tt.Move(row2.X+row2.W/2, row2.Y+row2.H/2)
		assertContinuousEntrance(t, tt, "rehover-after-exit-warm", bg, 0)

		tt.Move(winW-20, winH-20)
		tt.Advance(600 * time.Millisecond) // cold again
		row3, _ := tt.Find(entries[8].Label)
		tt.Move(row3.X+row3.W/2, row3.Y+row3.H/2)
		assertContinuousEntrance(t, tt, "rehover-cold", bg, 0)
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
				bgHex := ui.Hex("#f7f6f2")
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Background(bgHex).Children(func() {
						messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{Height: 320, ActiveID: "turn-1"})
					})
				}, winW, 300)
				bg := tt.Image().RGBAAt(winW-2, 298)
				row, ok := tt.Find(entries[tc.index].Label)
				if !ok {
					t.Fatalf("tick %d missing", tc.index)
				}
				tt.Move(row.X+row.W/2, row.Y+row.H/2)
				settled := assertContinuousEntrance(t, tt, tc.name, bg, 0)
				if settled.Y < 12 || settled.Y+settled.H > 300-12+0.5 {
					t.Fatalf("%s: preview escaped window edge margin: %+v", tc.name, settled)
				}
			})
		}
	})

	t.Run("warm-handoff-short-to-long-stays-monotonic", func(t *testing.T) {
		var state messagenav.State
		entries := makeEntries()
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{Height: 320, ActiveID: "turn-1"})
		}, winW, 300)
		shortRow, _ := tt.Find(entries[3].Label)
		longRow, _ := tt.Find(entries[4].Label)
		tt.Move(shortRow.X+shortRow.W/2, shortRow.Y+shortRow.H/2)
		tt.Advance(350 * time.Millisecond)
		tipShort, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatal("short preview missing")
		}
		tt.Move(longRow.X+longRow.W/2, longRow.Y+longRow.H/2)
		var ys []float32
		for range 30 {
			tt.Advance(10 * time.Millisecond)
			if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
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
				bgHex := ui.Hex("#f7f6f2")
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Background(bgHex).Children(func() {
						messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
							Height:       320,
							ActiveID:     "turn-10",
							ReduceMotion: reducedMode == "option-reduced",
						})
					})
				}, winW, winH)
				if reducedMode == "system-reduced" {
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				}
				bg := tt.Image().RGBAAt(winW-2, winH-2)
				if err := tt.Click(entries[9].Label); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyDown) // opens keyboard preview on turn-11
				if reducedMode == "normal" {
					first := assertContinuousEntrance(t, tt, "keyboard-first", bg, 0)
					// Subsequent arrow key glides smoothly to turn-12.
					tt.Key(0, ui.KeyDown)
					tt.Advance(30 * time.Millisecond)
					mid, ok := tt.AccessByRole(ui.RoleTooltip, "")
					tt.Advance(300 * time.Millisecond)
					after, ok2 := tt.AccessByRole(ui.RoleTooltip, "")
					if !ok || !ok2 || mid.Bounds.Y <= first.Y || mid.Bounds.Y >= after.Bounds.Y {
						t.Fatalf("keyboard glide lost smooth handoff: first=%v mid=%v after=%v", first.Y, mid.Bounds.Y, after.Bounds.Y)
					}
				} else {
					tip0, ok := tt.AccessByRole(ui.RoleTooltip, "")
					if !ok || tip0.Bounds.H <= 0 {
						t.Fatal("reduced-motion keyboard preview missing")
					}
					for range 10 {
						tt.Advance(20 * time.Millisecond)
						tipN, ok := tt.AccessByRole(ui.RoleTooltip, "")
						if !ok || tipN.Bounds.Y != tip0.Bounds.Y {
							t.Fatalf("reduced-motion preview moved: %v -> %v", tip0.Bounds.Y, tipN.Bounds.Y)
						}
					}
				}
			})
		}
	})
}

func TestRailRestingStaircaseEndAlignedChaptersAndRTL(t *testing.T) {
	t.Run("resting-staircase-first-middle-last-and-pointer-leave", func(t *testing.T) {
		entries := make([]messagenav.Entry, 8)
		for i := range entries {
			entries[i] = messagenav.Entry{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Turn %d", i+1)}
		}
		for _, activeIdx := range []int{0, 3, 7} {
			t.Run(fmt.Sprintf("active=%d", activeIdx), func(t *testing.T) {
				var state messagenav.State
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
						messagenav.Rail(c.Key("rail"), &state, entries, messagenav.Options{
							Height:   200,
							ActiveID: entries[activeIdx].ID,
						})
					})
				}, 240, 220)

				checkStaircase := func(phase string) {
					t.Helper()
					widths := make([]int, len(entries))
					rights := make([]int, len(entries))
					for i, e := range entries {
						_, right, w := tickSpan(t, tt, e.Label, 230)
						widths[i], rights[i] = w, right
					}
					for i := 1; i < len(rights); i++ {
						if rights[i] != rights[0] {
							t.Fatalf("%s: ticks not right-aligned: rights=%v", phase, rights)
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
				// Hover a distant tick, then move pointer away and verify resting staircase returns.
				farIdx := (activeIdx + 4) % len(entries)
				farRow, _ := tt.Find(entries[farIdx].Label)
				tt.Move(farRow.X+farRow.W/2, farRow.Y+farRow.H/2)
				tt.Advance(300 * time.Millisecond)
				_, _, hoveredW := tickSpan(t, tt, entries[farIdx].Label, 230)
				if hoveredW < 22 || hoveredW > 28 {
					t.Fatalf("hovered tick width=%d want 22..28", hoveredW)
				}
				tt.Move(220, 200)
				tt.Advance(600 * time.Millisecond)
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
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			messagenav.Rail(c, &state, entries, messagenav.Options{ActiveID: "missing", ReduceMotion: true})
		}, 200, 120)
		for _, e := range entries {
			_, _, w := tickSpan(t, tt, e.Label, 190)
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
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			messagenav.Rail(c, &state, entries, messagenav.Options{ActiveID: "t1", ReduceMotion: true})
		}, 200, 200)
		_, _, activeW := tickSpan(t, tt, "Turn 1", 190)
		_, _, nearChapterW := tickSpan(t, tt, "Chapter 1", 190)
		_, _, farTurnW := tickSpan(t, tt, "Turn 4", 190)
		_, _, farChapterW := tickSpan(t, tt, "Chapter 2", 190)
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
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					dir := ui.LeftToRight
					if rtl {
						dir = ui.RightToLeft
					}
					ui.Column(c).Direction(dir).Fill().Background(c.Theme().Background).Children(func() {
						messagenav.Navigator(c.Key("nav"), &state, entries, messagenav.NavigatorOptions{
							Options: messagenav.Options{Label: "Turns", ActiveID: "a"},
						})
					})
				}, 240, 200)
				tt.SetLocale("en")

				trigger, ok := tt.AccessByRole(ui.RoleButton, "Open turn directory")
				if !ok {
					t.Fatal("directory trigger missing")
				}
				firstRow, ok := tt.Find("Opening")
				if !ok {
					t.Fatal("first tick missing")
				}
				if rtl {
					if trigger.Bounds.X != firstRow.X {
						t.Fatalf("RTL trigger not aligned to rail end (left): trigger=%+v row=%+v", trigger.Bounds, firstRow)
					}
				} else {
					if trigger.Bounds.X+trigger.Bounds.W != firstRow.X+firstRow.W {
						t.Fatalf("LTR trigger not aligned to rail end (right): trigger=%+v row=%+v", trigger.Bounds, firstRow)
					}
				}

				baseLeft, baseRight, _ := tickSpan(t, tt, "Opening", 120)
				for _, e := range entries[1:] {
					l, r, _ := tickSpan(t, tt, e.Label, 120)
					if rtl {
						if l != baseLeft {
							t.Fatalf("RTL tick %s not left-aligned: left=%d want=%d", e.Label, l, baseLeft)
						}
					} else {
						if r != baseRight {
							t.Fatalf("LTR tick %s not right-aligned: right=%d want=%d", e.Label, r, baseRight)
						}
					}
				}

				// Hover the fourth tick and confirm its fixed outer edge stays anchored.
				fourthRow, _ := tt.Find("Fourth")
				tt.Move(fourthRow.X+fourthRow.W/2, fourthRow.Y+fourthRow.H/2)
				tt.Advance(250 * time.Millisecond)
				l, r, w := tickSpan(t, tt, "Fourth", 120)
				if w < 22 || w > 28 {
					t.Fatalf("%s hovered tick width=%d want 22..28", name, w)
				}
				if rtl && l != baseLeft {
					t.Fatalf("RTL hover moved fixed left edge: got %d want %d", l, baseLeft)
				}
				if !rtl && r != baseRight {
					t.Fatalf("LTR hover moved fixed right edge: got %d want %d", r, baseRight)
				}
			})
		}
	})
}
