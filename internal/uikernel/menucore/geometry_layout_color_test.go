package menucore

import (
	"math"
	"strconv"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
)

type testRGBA = colorcore.RGBA8

func testRGB(r, g, b, a uint8) testRGBA {
	return testRGBA{R: r, G: g, B: b, A: a}
}

// Independent W3C WCAG 2.1 relative luminance and contrast ratio verifier
// computed directly from the specification formula (not shared with production
// lookup tables) to audit color selection results independently.
func wcag21Linearize(ch uint8) float64 {
	s := float64(ch) / 255.0
	if s <= 0.04045 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}

func wcag21Luminance(c testRGBA) float64 {
	return 0.2126*wcag21Linearize(c.R) + 0.7152*wcag21Linearize(c.G) + 0.0722*wcag21Linearize(c.B)
}

func wcag21Composite(fg, bg testRGBA) testRGBA {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		bg.A = 255
		return bg
	}
	alpha := float64(fg.A) / 255.0
	blend := func(f, b uint8) uint8 { return uint8(math.Round(float64(f)*alpha + float64(b)*(1.0-alpha))) }
	return testRGB(blend(fg.R, bg.R), blend(fg.G, bg.G), blend(fg.B, bg.B), 255)
}

func wcag21ContrastRatio(fg, bg testRGBA) float64 {
	if fg.A < 255 {
		fg = wcag21Composite(fg, bg)
	}
	l1 := wcag21Luminance(fg)
	l2 := wcag21Luminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func sampleHoldPalette(dark, oled, translucent bool) HoldPalette {
	overlayA := uint8(255)
	if translucent {
		overlayA = 215
	}
	if oled {
		return HoldPalette{
			EntryVisualPalette: EntryVisualPalette{
				ItemStylePalette: ItemStylePalette{
					SurfaceCanvas:      testRGB(0, 0, 0, 255),
					SurfaceOverlay:     testRGB(0, 0, 0, 255),
					SurfaceHover:       testRGB(28, 28, 30, 255),
					SurfacePressed:     testRGB(40, 40, 44, 255),
					SelectionSurface:   testRGB(30, 30, 34, 255),
					SelectionHover:     testRGB(40, 40, 46, 255),
					SelectionPressed:   testRGB(52, 52, 58, 255),
					TextPrimary:        testRGB(255, 255, 255, 255),
					TextMuted:          testRGB(152, 152, 160, 255),
					DisabledText:       testRGB(110, 110, 118, 255),
					DisabledIcon:       testRGB(110, 110, 118, 255),
					FlatRestingSurface: true,
				},
				TextSecondary:            testRGB(200, 200, 208, 255),
				ActionDangerText:         testRGB(255, 110, 110, 255),
				ActionDangerSurfaceHover: testRGB(90, 20, 28, 255),
				StatusDangerSurfaceHover: testRGB(110, 28, 36, 180),
				StatusDangerMark:         testRGB(255, 90, 95, 255),
				StatusDangerOnFill:       testRGB(255, 255, 255, 255),
				StatusNeutralOnFill:      testRGB(255, 255, 255, 255),
				StatusInfoText:           testRGB(110, 175, 255, 255),
				SelectionText:            testRGB(255, 255, 255, 255),
				SelectionMark:            testRGB(255, 255, 255, 255),
				SurfaceInset:             testRGB(18, 18, 20, 255),
			},
			StatusDangerSurfacePressed: testRGB(72, 16, 22, 255),
			FocusRing:                  testRGB(110, 175, 255, 255),
			ActionInlineHover:          testRGB(140, 195, 255, 255),
			BorderHairline:             testRGB(48, 48, 52, 255),
			SelectionSurfacePressed:    testRGB(52, 52, 58, 255),
			StatusInfoFill:             testRGB(60, 130, 246, 255),
			StatusDangerFill:           testRGB(220, 48, 60, 255),
		}
	}
	if dark {
		return HoldPalette{
			EntryVisualPalette: EntryVisualPalette{
				ItemStylePalette: ItemStylePalette{
					SurfaceCanvas:    testRGB(20, 22, 26, 255),
					SurfaceOverlay:   testRGB(30, 33, 39, overlayA),
					SurfaceHover:     testRGB(255, 255, 255, 22),
					SurfacePressed:   testRGB(255, 255, 255, 36),
					SelectionSurface: testRGB(59, 130, 246, 48),
					SelectionHover:   testRGB(59, 130, 246, 68),
					SelectionPressed: testRGB(59, 130, 246, 88),
					TextPrimary:      testRGB(242, 244, 248, 255),
					TextMuted:        testRGB(154, 162, 174, 255),
					DisabledText:     testRGB(110, 118, 130, 255),
					DisabledIcon:     testRGB(110, 118, 130, 255),
				},
				TextSecondary:            testRGB(196, 202, 212, 255),
				ActionDangerText:         testRGB(255, 115, 115, 255),
				ActionDangerSurfaceHover: testRGB(220, 50, 60, 48),
				StatusDangerSurfaceHover: testRGB(220, 50, 60, 64),
				StatusDangerMark:         testRGB(248, 113, 113, 255),
				StatusDangerOnFill:       testRGB(255, 255, 255, 255),
				StatusNeutralOnFill:      testRGB(255, 255, 255, 255),
				StatusInfoText:           testRGB(125, 185, 255, 255),
				SelectionText:            testRGB(242, 244, 248, 255),
				SelectionMark:            testRGB(125, 185, 255, 255),
				SurfaceInset:             testRGB(14, 16, 20, 255),
			},
			StatusDangerSurfacePressed: testRGB(185, 28, 38, 120),
			FocusRing:                  testRGB(96, 165, 250, 255),
			ActionInlineHover:          testRGB(147, 197, 253, 255),
			BorderHairline:             testRGB(60, 66, 76, 255),
			SelectionSurfacePressed:    testRGB(59, 130, 246, 92),
			StatusInfoFill:             testRGB(59, 130, 246, 255),
			StatusDangerFill:           testRGB(220, 38, 38, 255),
		}
	}
	return HoldPalette{
		EntryVisualPalette: EntryVisualPalette{
			ItemStylePalette: ItemStylePalette{
				SurfaceCanvas:    testRGB(248, 249, 251, 255),
				SurfaceOverlay:   testRGB(255, 255, 255, overlayA),
				SurfaceHover:     testRGB(15, 23, 42, 16),
				SurfacePressed:   testRGB(15, 23, 42, 28),
				SelectionSurface: testRGB(37, 99, 235, 28),
				SelectionHover:   testRGB(37, 99, 235, 42),
				SelectionPressed: testRGB(37, 99, 235, 58),
				TextPrimary:      testRGB(15, 23, 42, 255),
				TextMuted:        testRGB(100, 116, 139, 255),
				DisabledText:     testRGB(148, 163, 184, 255),
				DisabledIcon:     testRGB(148, 163, 184, 255),
			},
			TextSecondary:            testRGB(71, 85, 105, 255),
			ActionDangerText:         testRGB(185, 28, 28, 255),
			ActionDangerSurfaceHover: testRGB(220, 38, 38, 26),
			StatusDangerSurfaceHover: testRGB(220, 38, 38, 42),
			StatusDangerMark:         testRGB(220, 38, 38, 255),
			StatusDangerOnFill:       testRGB(255, 255, 255, 255),
			StatusNeutralOnFill:      testRGB(255, 255, 255, 255),
			StatusInfoText:           testRGB(29, 78, 216, 255),
			SelectionText:            testRGB(15, 23, 42, 255),
			SelectionMark:            testRGB(37, 99, 235, 255),
			SurfaceInset:             testRGB(241, 245, 249, 255),
		},
		StatusDangerSurfacePressed: testRGB(220, 38, 38, 64),
		FocusRing:                  testRGB(37, 99, 235, 255),
		ActionInlineHover:          testRGB(29, 78, 216, 255),
		BorderHairline:             testRGB(203, 213, 225, 255),
		SelectionSurfacePressed:    testRGB(37, 99, 235, 64),
		StatusInfoFill:             testRGB(37, 99, 235, 255),
		StatusDangerFill:           testRGB(220, 38, 38, 255),
	}
}

func TestIndependentWCAGReferenceVectors(t *testing.T) {
	vectors := []struct {
		name      string
		fg, bg    testRGBA
		min, maxV float64
	}{
		{"black-on-white", testRGB(0, 0, 0, 255), testRGB(255, 255, 255, 255), 20.99, 21.01},
		{"same-color", testRGB(128, 64, 32, 255), testRGB(128, 64, 32, 255), 0.99, 1.01},
		{"aa-gray-on-white", testRGB(118, 118, 118, 255), testRGB(255, 255, 255, 255), 4.53, 4.56},
		{"blue-on-white", testRGB(0, 0, 255, 255), testRGB(255, 255, 255, 255), 8.58, 8.61},
		{"red-on-black", testRGB(255, 0, 0, 255), testRGB(0, 0, 0, 255), 5.24, 5.27},
	}
	for _, v := range vectors {
		got := wcag21ContrastRatio(v.fg, v.bg)
		if got < v.min || got > v.maxV {
			t.Fatalf("%s: wcag21ContrastRatio = %.4f, want [%.2f, %.2f]", v.name, got, v.min, v.maxV)
		}
	}
}

func TestGeometryPlacementAndClamping(t *testing.T) {
	nan := float32(math.NaN())

	// PopupMaxHeight flip thresholds & non-finite sanitization.
	if h := PopupMaxHeight(400, Rect{X: 0, Y: 20, W: 80, H: 32}, true, PlacementBelowStart, 0); h != 332 {
		t.Fatalf("below height = %v, want 332", h)
	}
	// Trigger near bottom (<96 below) flips above.
	if h := PopupMaxHeight(400, Rect{X: 0, Y: 330, W: 80, H: 32}, true, PlacementBelowStart, 360); h != 314 {
		t.Fatalf("below flipped above = %v, want 314", h)
	}
	// Trigger near top (<96 above) requesting above flips below.
	if h := PopupMaxHeight(400, Rect{X: 0, Y: 30, W: 80, H: 32}, true, PlacementAboveStart, 360); h != 322 {
		t.Fatalf("above flipped below = %v, want 322", h)
	}
	// Above with >= 96 room stays above.
	if h := PopupMaxHeight(400, Rect{X: 0, Y: 200, W: 80, H: 32}, true, PlacementAboveEnd, 360); h != 184 {
		t.Fatalf("above kept = %v, want 184", h)
	}
	// Non-button, side placement, zero trigger, or NaN.
	if h := PopupMaxHeight(400, Rect{}, true, PlacementBelowStart, nan); h != 360 {
		t.Fatalf("zero trigger NaN requested = %v, want 360", h)
	}
	if h := PopupMaxHeight(200, Rect{X: 0, Y: 50, W: 80, H: 32}, false, PlacementBelowStart, 360); h != 176 {
		t.Fatalf("context menu height = %v, want 176", h)
	}
	if h := PopupMaxHeight(200, Rect{X: 0, Y: 50, W: 80, H: 32}, true, PlacementAfter, 360); h != 176 {
		t.Fatalf("after height = %v, want 176", h)
	}

	// PanelWidthWithFloor, StylePanelWidthLimits, ClampPopupBounds.
	if w := PanelWidthWithFloor(390, 280, 0, true); w != 171 {
		t.Fatalf("nested narrow width = %v, want 171", w)
	}
	if w := PanelWidthWithFloor(390, 280, 220, true); w != 220 {
		t.Fatalf("nested narrow width with floor = %v, want 220", w)
	}
	if w := PanelWidthWithFloor(640, nan, nan, false); w != 280 {
		t.Fatalf("NaN width fallback = %v, want 280", w)
	}
	if minW, maxW := StylePanelWidthLimits(390); minW != 120 || maxW != 171 {
		t.Fatalf("StylePanelWidthLimits(390) = (%v, %v), want (120, 171)", minW, maxW)
	}
	if cw, minW, maxH := ClampPopupBounds(300, 200, 0, 500); cw != 0 || minW != 0 || maxH != 176 {
		t.Fatalf("ClampPopupBounds auto = (%v,%v,%v)", cw, minW, maxH)
	}
	if cw, minW, maxH := ClampPopupBounds(300, 200, 400, 100); cw != 276 || minW != 120 || maxH != 100 {
		t.Fatalf("ClampPopupBounds explicit = (%v,%v,%v)", cw, minW, maxH)
	}

	// ActionMenu height estimation & attach-after fallback.
	if h := ActionMenuMaxHeight(300, 0); h != 276 {
		t.Fatalf("ActionMenuMaxHeight zero = %v, want 276", h)
	}
	if h := ActionMenuMaxHeight(300, 180); h != 180 {
		t.Fatalf("ActionMenuMaxHeight explicit = %v, want 180", h)
	}
	est := ActionMenuEstimatedHeight(true, true, true, true, 0b0101, 3, 1)
	if want := float32(14 + 76 + 3*36 + 24 + 13 + 36 + 36); est != want {
		t.Fatalf("ActionMenuEstimatedHeight = %v, want %v", est, want)
	}
	if estTitleOnly := ActionMenuEstimatedHeight(true, false, false, false, 0b0001, 1, 0); estTitleOnly != 14+56+36 {
		t.Fatalf("ActionMenuEstimatedHeight title-only = %v", estTitleOnly)
	}
	if !ShouldAttachActionMenuAfter(300, Rect{X: 0, Y: 130, W: 40, H: 32}, 0, 250) {
		t.Fatal("tight vertical trigger should attach after")
	}
	if ShouldAttachActionMenuAfter(300, Rect{}, 0, 250) {
		t.Fatal("zero trigger rect must not attach after")
	}
}

func TestGeometryAndLayoutMaxFloat32Saturation(t *testing.T) {
	maxF := float32(math.MaxFloat32)
	checkSaturated := func(name string, got float32) {
		t.Helper()
		if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) || got <= 0 || got > maxF {
			t.Fatalf("%s = %v, want finite in (0, MaxFloat32]", name, got)
		}
	}

	rowW := CommandRowWidth(RowWidthInput{
		MeasuredLabelW:      maxF,
		PrefixWidth:         maxF,
		MeasuredInlineDescW: maxF,
		BadgeW:              maxF,
		MeasuredValueW:      maxF,
		MeasuredShortcutW:   maxF,
		LeadingSlot:         true,
		HasAvatar:           true,
		HasPrefix:           true,
		HasInlineDesc:       true,
		HasValue:            true,
		HasShortcut:         true,
		HasChildren:         true,
		HasChecked:          true,
		Control:             ControlSwitch,
		TrailingMode:        TrailingWatermark,
	})
	if rowW != maxF {
		t.Fatalf("CommandRowWidth(MaxFloat32) = %v, want MaxFloat32", rowW)
	}
	checkSaturated("CommandPrefixWidth", CommandPrefixWidth(maxF))
	checkSaturated("CommandMinPanelWidth", CommandMinPanelWidth(maxF, true))
	checkSaturated("BadgeWidth", BadgeWidth(BadgeMetrics{Visible: true, HasIcon: true, Subtle: true, Text: "PRO", MeasuredTextW: maxF}))
	checkSaturated("CategoryBadgeWidth", CategoryBadgeWidth(maxF))
	checkSaturated("GroupHeaderWidth", GroupHeaderWidth(true, maxF, true, maxF))
	checkSaturated("PopupMaxHeight", PopupMaxHeight(maxF, Rect{X: 0, Y: -maxF, W: 10, H: 10}, true, PlacementBelowStart, maxF))
	if got := saturateNonNeg32(math.NaN()); got != 0 {
		t.Fatalf("saturateNonNeg32(NaN) = %v, want 0", got)
	}
}

func TestLayoutTrailingAndAccessibleSummary(t *testing.T) {
	// Trailing presentations across all modes.
	if ResolveTrailingPresentation(TrailingOff, true, true, false, false) != TrailingSubmenuChevron {
		t.Fatal("submenu chevron takes precedence over TrailingOff")
	}
	if ResolveTrailingPresentation(TrailingOff, false, true, true, false) != TrailingNone {
		t.Fatal("TrailingOff must return TrailingNone")
	}
	if ResolveTrailingPresentation(TrailingHoverOnly, false, true, false, false) != TrailingReserveOnly {
		t.Fatal("TrailingHoverOnly at rest must reserve slot")
	}
	if ResolveTrailingPresentation(TrailingHoverOnly, false, true, true, true) != TrailingReserveOnly {
		t.Fatal("TrailingHoverOnly when disabled must reserve slot only")
	}
	if ResolveTrailingPresentation(TrailingHoverOnly, false, true, true, false) != TrailingGlyph {
		t.Fatal("TrailingHoverOnly when highlighted must show glyph")
	}
	if ResolveTrailingPresentation(TrailingWatermark, false, true, false, false) != TrailingGlyph {
		t.Fatal("TrailingWatermark at rest must show glyph")
	}

	// Simple menu and control submenu checks.
	if !IsSimpleMenuHeader(SimpleMenuHeader{Placement: PlacementBelowStart}) || IsSimpleMenuHeader(SimpleMenuHeader{Placement: PlacementAfter}) {
		t.Fatal("IsSimpleMenuHeader mismatch")
	}
	if !IsSimpleEntry(false, false, ControlDefault, false, false, false, false, false, false, false) ||
		IsSimpleEntry(true, false, ControlDefault, false, false, false, false, false, false, false) {
		t.Fatal("IsSimpleEntry mismatch")
	}
	if !IsControlSubmenuEntry(ControlSwitch, false, false) || IsControlSubmenuEntry(ControlDefault, false, false) {
		t.Fatal("IsControlSubmenuEntry mismatch")
	}

	// Command, badge, category, row, and group header widths.
	if got := CommandPrefixWidth(23.1); got != 32 {
		t.Fatalf("CommandPrefixWidth(23.1) = %v, want 32", got)
	}
	if got := CommandMinPanelWidth(0, true); got != 0 {
		t.Fatalf("CommandMinPanelWidth(0) = %v, want 0", got)
	}
	if got := CommandMinPanelWidth(40, true); got != 14+20+40+14+68+16+10 {
		t.Fatalf("CommandMinPanelWidth(40, true) = %v", got)
	}
	if BadgeWidth(BadgeMetrics{Visible: false}) != 0 || BadgeWidth(BadgeMetrics{Visible: true, Dot: true}) != 7 {
		t.Fatal("BadgeWidth invisible/dot mismatch")
	}
	if got := BadgeWidth(BadgeMetrics{Visible: true, HasIcon: true}); got != 15 {
		t.Fatalf("icon-only badge = %v, want 15", got)
	}
	if got := BadgeWidth(BadgeMetrics{Visible: true, HasIcon: true, Subtle: true, Text: "PRO", MeasuredTextW: 20}); got != 20+9+2+8+2 {
		t.Fatalf("icon+subtle+text badge = %v", got)
	}
	if got := CategoryBadgeWidth(12.2); got != 21 {
		t.Fatalf("CategoryBadgeWidth = %v, want 21", got)
	}
	rowW := CommandRowWidth(RowWidthInput{
		MeasuredLabelW: 80, PrefixWidth: 40, MeasuredInlineDescW: 250, BadgeW: 30,
		MeasuredValueW: 20, MeasuredShortcutW: 24, LeadingSlot: true, HasAvatar: true,
		HasPrefix: true, HasInlineDesc: true, HasValue: true, HasShortcut: true,
		HasChildren: true, HasChecked: true, Control: ControlSwitch, TrailingMode: TrailingWatermark,
	})
	if want := float32(20 + 80 + 24 + (28 + 10) + (40 + 14) + 180 + (30 + 10) + (20 + 10) + (24 + 10) + (30 + 10) + (14 + 10) + (16 + 10)); rowW != want {
		t.Fatalf("CommandRowWidth = %v, want %v", rowW, want)
	}
	visRowW := CommandRowWidth(RowWidthInput{MeasuredLabelW: 50, HasChecked: true, Control: ControlVisibility, HasTrailingIcon: true, TrailingMode: TrailingOff})
	if want := float32(20 + 50 + 24 + (18 + 10)); visRowW != want {
		t.Fatalf("visibility + TrailingOff rowW = %v, want %v", visRowW, want)
	}
	if GroupHeaderWidth(false, 0, false, 0) != 0 || GroupHeaderWidth(true, 40, true, 30) != 28+40+30+20 {
		t.Fatal("GroupHeaderWidth mismatch")
	}

	// ControlSubmenuWidth with category caching, early maxWidth cap, and nil safety.
	catCalls := 0
	wGroups := wGroupList{{
		hw: 180,
		items: []wTestEntry{
			{
				label: "Workspace", w: 120,
				children: wGroupList{{
					items: []wTestEntry{
						{label: "", children: wGroupList{{items: []wTestEntry{{label: "a", w: 200}, {label: "b", w: 210}}}}},
					},
				}},
			},
		},
	}}
	gHeader := func(gl GroupList, gi int) float32 { return gl.(wGroupList)[gi].hw }
	gZeroHeader := func(GroupList, int) float32 { return 0 }
	eInfo := func(gl GroupList, gi, ii int) (string, bool) { return gl.(wGroupList)[gi].items[ii].label, false }
	rWidth := func(gl GroupList, gi, ii int, _ bool) (float32, float32) { return gl.(wGroupList)[gi].items[ii].w, 0 }

	gotW := ControlSubmenuWidth(
		wGroups, true, false, 400, gHeader, eInfo, rWidth,
		func(cat string) float32 { catCalls++; return 50 },
	)
	if gotW != 210+50+ItemGap || catCalls != 1 {
		t.Fatalf("ControlSubmenuWidth = %v (catCalls=%d), want %v (1)", gotW, catCalls, 210+50+ItemGap)
	}
	// Early cap cutoff on direct row, nested row, and non-search child skip.
	if capped := ControlSubmenuWidth(wGroups, true, false, 240, gHeader, eInfo, rWidth, func(string) float32 { return 50 }); capped != 240 {
		t.Fatalf("capped ControlSubmenuWidth = %v, want 240", capped)
	}
	if cappedDirect := ControlSubmenuWidth(wGroups, false, false, 100, gZeroHeader, eInfo, rWidth, nil); cappedDirect != 100 {
		t.Fatalf("direct capped ControlSubmenuWidth = %v, want 100", cappedDirect)
	}
	if noSearch := ControlSubmenuWidth(wGroups, false, false, 400, gZeroHeader, eInfo, rWidth, nil); noSearch != 160 {
		t.Fatalf("non-search ControlSubmenuWidth = %v, want 160", noSearch)
	}
	if nilW := ControlSubmenuWidth(nil, false, false, 100, nil, nil, nil, nil); nilW != 100 {
		t.Fatalf("nil callback capped width = %v, want 100", nilW)
	}
	if nilW2 := ControlSubmenuWidth(nil, false, false, 0, nil, nil, nil, nil); nilW2 != 160 {
		t.Fatalf("nil callback min width = %v, want 160", nilW2)
	}

	// Deep acyclic depths 31, 32, and 33 must all measure descendant leaves.
	for _, depth := range []int{31, 32, 33} {
		cur := wGroupList{{items: []wTestEntry{{label: "Leaf", w: 300}}}}
		for lvl := depth - 1; lvl >= 0; lvl-- {
			cur = wGroupList{{items: []wTestEntry{{label: "Cat-" + strconv.Itoa(lvl), w: 100, children: cur}}}}
		}
		got := ControlSubmenuWidth(cur, true, false, 0, gHeader, eInfo, rWidth, func(string) float32 { return 40 })
		if want := float32(300 + 40 + ItemGap); got != want {
			t.Fatalf("depth %d ControlSubmenuWidth = %v, want %v", depth, got, want)
		}
	}

	// Shared DAG subtree must be measured under both sibling categories.
	shared := wGroupList{{items: []wTestEntry{{label: "Leaf", w: 220}}}}
	dag := wGroupList{{items: []wTestEntry{
		{label: "Short", w: 100, children: shared},
		{label: "LongCategory", w: 100, children: shared},
	}}}
	dagW := ControlSubmenuWidth(dag, true, false, 0, gHeader, eInfo, rWidth, func(cat string) float32 {
		if cat == "LongCategory" {
			return 90
		}
		return 20
	})
	if want := float32(220 + 90 + ItemGap); dagW != want {
		t.Fatalf("shared DAG ControlSubmenuWidth = %v, want %v", dagW, want)
	}

	// True cycles (self-cycle and deep >16-level cycle) must terminate and keep wider siblings.
	cyclicW := wGroupList{{items: []wTestEntry{{label: "Loop", w: 50}}}}
	cyclicW[0].items[0].children = cyclicW
	if got := ControlSubmenuWidth(cyclicW, true, false, 0, gHeader, eInfo, rWidth, func(string) float32 { return 20 }); got != 228 {
		t.Fatalf("self-cycle ControlSubmenuWidth = %v, want 228", got)
	}
	chain := make([]wGroupList, 20)
	for i := range chain {
		chain[i] = wGroupList{{items: []wTestEntry{{label: "C", w: 80}}}}
	}
	for i := range len(chain) - 1 {
		chain[i][0].items[0].children = chain[i+1]
	}
	chain[len(chain)-1][0].items[0].children = chain[2]
	withWideSibling := wGroupList{{items: []wTestEntry{
		chain[0][0].items[0],
		{label: "Wide", w: 315},
	}}}
	if got := ControlSubmenuWidth(withWideSibling, true, false, 0, gHeader, eInfo, rWidth, func(string) float32 { return 20 }); got != 315 {
		t.Fatalf("deep cycle with wide sibling ControlSubmenuWidth = %v, want 315", got)
	}

	// AccessibleMetaSummary deduplication & ResolveAccessibleDescription.
	if s := AccessibleMetaSummary("", "", "", "", ""); s != "" {
		t.Fatalf("empty meta = %q", s)
	}
	if s := AccessibleMetaSummary("Created", "", "", "", ""); s != "Created" {
		t.Fatalf("single meta = %q", s)
	}
	if s := AccessibleMetaSummary("v2", "Online", "New", "New", "New"); s != "v2 · Online · New" {
		t.Fatalf("deduped meta = %q", s)
	}
	if d, by := ResolveAccessibleDescription("", "v2", false); d != "v2" || by {
		t.Fatalf("empty desc = (%q, %v)", d, by)
	}
	if d, by := ResolveAccessibleDescription("Detail", "v2", true); d != "Detail · v2" || by {
		t.Fatalf("inline desc+meta = (%q, %v)", d, by)
	}
	if d, by := ResolveAccessibleDescription("Detail", "", true); d != "Detail" || by {
		t.Fatalf("inline desc only = (%q, %v)", d, by)
	}
	if d, by := ResolveAccessibleDescription("Detail", "v2", false); d != "Detail · v2" || by {
		t.Fatalf("stacked desc+meta = (%q, %v)", d, by)
	}
	if d, by := ResolveAccessibleDescription("Detail", "", false); d != "" || !by {
		t.Fatalf("stacked desc only = (%q, %v)", d, by)
	}
}

type wTestEntry struct {
	label    string
	w        float32
	children wGroupList
}

type wTestGroup struct {
	hw    float32
	items []wTestEntry
}

type wGroupList []wTestGroup

func (g wGroupList) GroupCount() int               { return len(g) }
func (g wGroupList) GroupID(gi int) string         { return "" }
func (g wGroupList) EntryCount(gi int) int         { return len(g[gi].items) }
func (g wGroupList) EntryID(gi, ii int) string     { return g[gi].items[ii].label }
func (g wGroupList) EntryDisabled(gi, ii int) bool { return false }
func (g wGroupList) EntryChildren(gi, ii int) GroupList {
	if len(g[gi].items[ii].children) == 0 {
		return nil
	}
	return g[gi].items[ii].children
}
func (g wGroupList) SliceKey() any {
	if len(g) == 0 {
		return nil
	}
	return &g[0]
}

func TestColorResolutionAndHoldContrast(t *testing.T) {
	black := testRGB(0, 0, 0, 255)
	white := testRGB(255, 255, 255, 255)

	// Plain OLED hold and OLED danger hold (when StatusDangerMark passes contrast)
	// must NOT call seedFillPressed on hold/retract repaints.
	oledPal := sampleHoldPalette(false, true, false)
	for _, tc := range []struct {
		name string
		spec HoldColorSpec
		hc   bool
	}{
		{"oled-plain", HoldColorSpec{}, false},
		{"oled-plain-pressed", HoldColorSpec{Pressed: true}, false},
		{"oled-hc", HoldColorSpec{}, true},
		{"oled-danger", HoldColorSpec{Danger: true}, false},
	} {
		pal := oledPal
		if tc.hc {
			pal.FocusRing = pal.TextPrimary
		}
		seedCalls := 0
		res := ResolveHoldColors(&pal, tc.spec,
			func(seed testRGBA) testRGBA { seedCalls++; return seed },
		)
		if seedCalls != 0 {
			t.Fatalf("%s invoked lazy seed callback: seedCalls=%d", tc.name, seedCalls)
		}
		if res.Edge == (testRGBA{}) {
			t.Fatalf("%s returned empty edge", tc.name)
		}
		if tc.hc && res.Edge != pal.ActionInlineHover {
			t.Fatalf("OLED HC edge = %+v, want ActionInlineHover", res.Edge)
		}
	}

	// ItemStyle across Light, Dark, OLED + selected/highlighted/pressed/disabled.
	for _, cfg := range []struct {
		name              string
		dark, oled, trans bool
	}{
		{"light", false, false, false},
		{"dark", true, false, false},
		{"dark-trans", true, false, true},
		{"oled", false, true, false},
	} {
		pal := sampleHoldPalette(cfg.dark, cfg.oled, cfg.trans)
		for _, sel := range []bool{false, true} {
			for _, hi := range []bool{false, true} {
				for _, pr := range []bool{false, true} {
					for _, dis := range []bool{false, true} {
						st := ResolveItemStyle(&pal.ItemStylePalette, sel, hi, pr, dis)
						if cfg.oled && !sel && (dis || (!hi && !pr)) && st.Fill != pal.SurfaceCanvas {
							t.Fatalf("%s: OLED resting/disabled fill must stay pure canvas, got %+v", cfg.name, st.Fill)
						}
						if cfg.oled && !dis && !sel && hi && !pr && st.Fill != pal.SurfaceHover {
							t.Fatalf("%s: OLED highlighted fill = %+v, want SurfaceHover %+v", cfg.name, st.Fill, pal.SurfaceHover)
						}
						if cfg.oled && !dis && !sel && pr && st.Fill != pal.SurfacePressed {
							t.Fatalf("%s: OLED pressed fill = %+v, want SurfacePressed %+v", cfg.name, st.Fill, pal.SurfacePressed)
						}
						vis := ResolveEntryVisuals(&pal.EntryVisualPalette, st, EntryVisualInput{
							Selected: sel, Highlighted: hi, Pressed: pr, Disabled: dis,
						})
						if vis.Foreground.A == 0 {
							t.Fatalf("%s: zero alpha foreground", cfg.name)
						}
						if dis {
							if vis.Secondary != vis.Foreground {
								t.Fatalf("%s: disabled Secondary %+v != Foreground %+v", cfg.name, vis.Secondary, vis.Foreground)
							}
							descBg := disabledOverlayBackdrop(pal.SurfaceOverlay, pal.SurfaceCanvas, st.Cutout)
							if cr := wcag21ContrastRatio(vis.Description, descBg); cr < contrastNormalText-0.05 {
								t.Fatalf("%s: disabled Description contrast %.2f < %.2f", cfg.name, cr, contrastNormalText)
							}
						} else if vis.Description != vis.Secondary {
							t.Fatalf("%s: enabled Description %+v != Secondary %+v", cfg.name, vis.Description, vis.Secondary)
						}
					}
				}
			}
		}

		// Danger, Active, VisibilityHidden, and Custom Highlight entry visuals.
		stHi := ResolveItemStyle(&pal.ItemStylePalette, false, true, false, false)
		for _, in := range []EntryVisualInput{
			{Highlighted: true, Danger: true},
			{Highlighted: true, Active: true},
			{Highlighted: true, IsVisHidden: true},
			{Highlighted: false, IsVisHidden: true},
			{Highlighted: false, Active: true},
			{Highlighted: true, Selected: true, HasHighlight: true, HighlightBg: testRGB(120, 90, 150, 160)},
			{Highlighted: true, HasHighlight: true, HighlightBg: white, HighlightText: black},
			{Highlighted: true, HasHighlight: true},
		} {
			v := ResolveEntryVisuals(&pal.EntryVisualPalette, stHi, in)
			if v.Foreground.A == 0 {
				t.Fatalf("%s: empty foreground for %+v", cfg.name, in)
			}
			if cfg.oled && in.Highlighted {
				if v.Fill != pal.SurfaceHover {
					t.Fatalf("oled highlighted entry fill = %+v, want neutral SurfaceHover %+v (in=%+v)", v.Fill, pal.SurfaceHover, in)
				}
				if in.Danger && (v.Foreground != pal.ActionDangerText || v.IconColor != pal.ActionDangerText) {
					t.Fatalf("oled danger entry must retain ActionDangerText ink and icon: fg=%+v icon=%+v", v.Foreground, v.IconColor)
				}
			}
		}

		// Hold colors across default, danger, custom opaque, custom translucent, mid-gray, and degenerate.
		for _, spec := range []HoldColorSpec{
			{Pressed: false},
			{Pressed: true},
			{Danger: true},
			{HasHighlight: true, HighlightBg: testRGB(117, 117, 117, 255), HighlightText: black},
			{HasHighlight: true, HighlightBg: white, HighlightText: testRGB(117, 117, 117, 255)},
			{HasHighlight: true, HighlightBg: black, HighlightText: white},
			{HasHighlight: true, HighlightBg: testRGB(120, 120, 120, 255), HighlightText: testRGB(125, 125, 125, 255)},
			{HasHighlight: true, HighlightBg: testRGB(128, 96, 148, 140), Danger: true, Pressed: true},
			{HasHighlight: true, HighlightBg: testRGB(128, 128, 128, 80), HighlightText: white},
		} {
			hc := ResolveHoldColors(&pal, spec,
				func(seed testRGBA) testRGBA { return rgbaMix(seed, black, 0.22) },
			)
			if hc.Edge == (testRGBA{}) {
				t.Fatalf("%s: empty hold edge for %+v", cfg.name, spec)
			}
		}
	}

	// OLED danger where StatusDangerMark fails contrast triggers fallback edge search.
	oledLowDanger := sampleHoldPalette(false, true, false)
	oledLowDanger.StatusDangerMark = oledLowDanger.SurfaceCanvas
	if hc := ResolveHoldColors(&oledLowDanger, HoldColorSpec{Danger: true}, nil); hc.Edge == oledLowDanger.SurfaceCanvas {
		t.Fatal("OLED danger low-contrast mark should fall back to holdEdgeColor")
	}

	// FlatRestingSurface uses SurfaceCanvas on resting item.
	flatRest := sampleHoldPalette(false, false, false)
	flatRest.FlatRestingSurface = true
	if st := ResolveItemStyle(&flatRest.ItemStylePalette, false, false, false, false); st.Fill != flatRest.SurfaceCanvas {
		t.Fatalf("flat resting fill = %+v, want SurfaceCanvas", st.Fill)
	}

	// Very translucent overlay + translucent highlight forces dual-tone >= 9:1 edge
	// and opaque highlight promotion when no single ink stays AA across [black..white].
	veryTrans := sampleHoldPalette(false, false, true)
	veryTrans.SurfaceOverlay = testRGB(128, 128, 128, 40)
	veryTrans.ActionDangerSurfaceHover = testRGB(200, 40, 40, 40)
	veryTrans.StatusDangerSurfaceHover = testRGB(200, 40, 40, 60)
	veryTrans.ActionDangerText = testRGB(130, 30, 30, 255)
	veryTrans.StatusDangerMark = testRGB(130, 30, 30, 255)
	stTrans := ResolveItemStyle(&veryTrans.ItemStylePalette, false, true, false, false)
	_ = ResolveEntryVisuals(&veryTrans.EntryVisualPalette, stTrans, EntryVisualInput{Highlighted: true, Danger: true})
	visAuto := ResolveEntryVisuals(&veryTrans.EntryVisualPalette, stTrans, EntryVisualInput{
		Highlighted: true, HasHighlight: true, HighlightBg: testRGB(128, 128, 128, 40),
	})
	if visAuto.Fill.A != 255 {
		t.Fatalf("expected opaque promotion for ambiguous translucent highlight, got %+v", visAuto.Fill)
	}
	hcDual := ResolveHoldColors(&veryTrans, HoldColorSpec{
		HasHighlight: true, HighlightBg: testRGB(128, 128, 128, 40), HighlightText: testRGB(220, 40, 180, 255),
	}, nil)
	if hcDual.Edge == (testRGBA{}) || hcDual.EdgeBack == (testRGBA{}) {
		t.Fatalf("expected dual-tone edge for very translucent backdrop, got %+v", hcDual)
	}
	if cr := wcag21ContrastRatio(hcDual.Edge, hcDual.EdgeBack); cr < dualEdgeMinContrast {
		t.Fatalf("dual-tone edge mutual WCAG contrast %.2f < 9.0", cr)
	}
	// Semantic on-fill colors need not be white.
	narrowDual := veryTrans
	narrowDual.StatusInfoFill = testRGB(128, 128, 128, 255)
	narrowDual.StatusDangerOnFill = testRGB(128, 128, 128, 255)
	narrowDual.TextPrimary = testRGB(128, 128, 128, 255)
	narrowDual.SurfaceInset = testRGB(128, 128, 128, 255)
	narrow := ResolveHoldColors(&narrowDual, HoldColorSpec{
		HasHighlight: true, HighlightBg: testRGB(128, 128, 128, 40), HighlightText: testRGB(124, 124, 124, 255),
	}, nil)

	if cr := wcag21ContrastRatio(narrow.Edge, narrow.EdgeBack); cr < dualEdgeMinContrast {
		t.Errorf("dual contrast %.2f", cr)
	}
	// Exercise holdEdgeColor fallback tiers directly when strictHoldEdge cannot find a candidate.
	tier2Pal := sampleHoldPalette(false, false, false)
	tier2Pal.ActionInlineHover = white
	tier2Pal.FocusRing = white
	tier2Pal.StatusInfoFill = white
	tier2Pal.StatusDangerFill = white
	if e := holdEdgeColor(&tier2Pal, black, black, testRGB(240, 240, 240, 255), white, white, white); e != white {
		t.Fatalf("holdEdgeColor tier2 = %+v, want white", e)
	}
	tier3Pal := sampleHoldPalette(false, false, false)
	if e := holdEdgeColor(&tier3Pal, black, white, testRGB(128, 0, 128, 255), white, black, black); e == (testRGBA{}) {
		t.Fatal("holdEdgeColor tier3 returned empty color")
	}

	// Trailing, visibility, footer icon, and halo helpers.
	lightPal := sampleHoldPalette(false, false, false)
	lightBackdrop := InkBackdrop{lightPal.SurfaceOverlay, lightPal.SurfaceOverlay}
	_ = ResolveTrailingIconInk(TrailingHoverOnly, lightPal.SurfaceOverlay, lightPal.DisabledIcon, lightPal.TextMuted, lightPal.TextPrimary, lightBackdrop, lightPal.SelectionText, true, true, false)
	_ = ResolveTrailingIconInk(TrailingWatermark, lightPal.SurfaceOverlay, lightPal.DisabledIcon, lightPal.TextMuted, lightPal.TextPrimary, lightBackdrop, lightPal.SelectionText, false, false, true)
	_ = ResolveTrailingIconInk(TrailingWatermark, lightPal.SurfaceOverlay, lightPal.DisabledIcon, lightPal.TextMuted, lightPal.TextPrimary, lightBackdrop, lightPal.SelectionText, true, true, false)
	_ = ResolveTrailingIconInk(TrailingWatermark, lightPal.SurfaceOverlay, lightPal.DisabledIcon, lightPal.TextMuted, lightPal.TextPrimary, lightBackdrop, lightPal.SelectionText, false, false, false)

	for _, vis := range []bool{false, true} {
		for _, act := range []bool{false, true} {
			for _, hi := range []bool{false, true} {
				for _, dis := range []bool{false, true} {
					_ = ResolveVisibilityInk(lightPal.TextPrimary, lightPal.TextSecondary, lightPal.TextMuted, lightPal.StatusInfoText, lightPal.DisabledIcon, lightBackdrop, lightPal.SelectionText, vis, act, hi, dis, hi)
				}
			}
		}
	}

	if ink := ResolveFooterIconInk(&lightPal.ItemStylePalette, lightPal.SurfaceOverlay, false, true); ink.A == 0 {
		t.Fatal("disabled footer icon ink missing")
	}
	if ink := ResolveFooterIconInk(&lightPal.ItemStylePalette, lightPal.SurfaceOverlay, true, false); ink != lightPal.TextPrimary {
		t.Fatal("highlighted footer icon should use TextPrimary")
	}
	if ink := ResolveFooterIconInk(&lightPal.ItemStylePalette, lightPal.SurfaceOverlay, false, false); ink != lightPal.TextMuted {
		t.Fatal("resting footer icon should use TextMuted")
	}

	if _, ok := ResolveGlyphHaloOpacity(false, false, false); ok {
		t.Fatal("unhighlighted glyph must not draw halo")
	}
	if op, ok := ResolveGlyphHaloOpacity(true, false, false); !ok || op != 0.10 {
		t.Fatalf("light halo = (%v, %v)", op, ok)
	}
	if op, ok := ResolveGlyphHaloOpacity(true, false, true); !ok || op != 0.24 {
		t.Fatalf("dark halo = (%v, %v)", op, ok)
	}
}

func TestHotGeometryLayoutAndColorZeroAllocs(t *testing.T) {
	pal := sampleHoldPalette(false, false, false)

	if allocs := testing.AllocsPerRun(200, func() {
		_ = PopupMaxHeight(600, Rect{X: 10, Y: 40, W: 100, H: 32}, true, PlacementBelowStart, 360)
		_ = PanelWidthWithFloor(800, 280, 0, true)
		_ = CommandRowWidth(RowWidthInput{MeasuredLabelW: 90, LeadingSlot: true, TrailingMode: TrailingWatermark})
		_ = AccessibleMetaSummary("Created", "", "", "", "")
		st := ResolveItemStyle(&pal.ItemStylePalette, false, true, false, false)
		_ = ResolveEntryVisuals(&pal.EntryVisualPalette, st, EntryVisualInput{Highlighted: true})
		_ = ResolveHoldColors(&pal, HoldColorSpec{Danger: true}, nil)
	}); allocs != 0 {
		t.Fatalf("hot geometry/layout/color path allocs = %v, want 0", allocs)
	}
}

func TestRGBAMixFloat32ParityAndRawHighlightPassthrough(t *testing.T) {
	// Float32 rounding matches designcore.RGBA.Mix: 0..10 at 0.45f -> 5.
	got := rgbaMix(testRGB(0, 0, 0, 255), testRGB(10, 10, 10, 255), 0.45)
	if got.R != 5 || got.G != 5 || got.B != 5 {
		t.Fatalf("rgbaMix(0, 10, 0.45) = %+v, want R/G/B=5", got)
	}

	pal := sampleHoldPalette(false, false, false)
	st := ResolveItemStyle(&pal.ItemStylePalette, false, true, false, false)
	customBg := testRGB(20, 40, 180, 255)
	customFg := testRGB(250, 250, 255, 255)
	vis := ResolveEntryVisuals(&pal.EntryVisualPalette, st, EntryVisualInput{
		Highlighted:   true,
		HasHighlight:  true,
		HighlightBg:   customBg,
		HighlightText: customFg,
	})
	if !vis.UseRawHighlightBg || !vis.UseRawHighlightText {
		t.Fatalf("unmodified custom highlight must preserve raw color passthrough: bg=%v text=%v", vis.UseRawHighlightBg, vis.UseRawHighlightText)
	}
}

func TestSearchPanelWidth(t *testing.T) {
	tree := wGroupList{{items: []wTestEntry{{label: "parent"}}}, {items: []wTestEntry{{label: "wide", w: 300}, {label: "icon", w: 50}}}}
	tree[0].items[0].children = tree
	header := func(GroupList, int) float32 { return 0 }
	info := func(g GroupList, i, j int) (string, bool) {
		label := g.EntryID(i, j)
		return label, label == "icon"
	}
	width := func(g GroupList, i, j int, leading bool) (float32, float32) {
		w := g.(wGroupList)[i].items[j].w
		if leading {
			w += iconDefaultSize + ItemGap
		}
		return w, 0
	}
	root := wGroupList{{items: []wTestEntry{{children: tree[1:]}}}}
	for _, groups := range []wGroupList{root, tree[:1]} {
		if got := ControlSubmenuWidth(groups, true, false, 0, header, info, width, nil); got != 326 {
			t.Errorf("width %v, want 326", got)
		}
	}
}

func TestPopupFractionalAnchor(t *testing.T) {
	a := Rect{Y: 480.4, H: 32}
	below := 640 - panelEdgeMargin - (a.Y + a.H + panelAnchorGap)
	if h := PopupMaxHeight(640, a, true, PlacementBelowStart, 0); h > below {
		t.Errorf("height %v would flip above room %v", h, below)
	}
	if w := PanelWidthWithFloor(800, 100, 220, true); w != 100 {
		t.Errorf("explicit width changed to %v", w)
	}
}

func TestSubmenuPathUsesItsOwnSurface(t *testing.T) {
	p := sampleHoldPalette(false, false, true)
	surface := testRGB(70, 90, 110, 140)
	st := ResolveItemStyle(&p.ItemStylePalette, false, false, false, false)
	v := ResolveEntryVisuals(&p.EntryVisualPalette, st, EntryVisualInput{
		PathSurface: surface, Active: true, HasHighlight: true, HighlightBg: rgbaWhite,
	})
	if !v.SetBackground || v.Fill != surface || v.Cutout != rgbaComposite(surface, p.SurfaceOverlay) || v.Foreground != p.StatusInfoText {
		t.Fatalf("path surface, badge cutout or active text lost: %+v", v)
	}
	for _, in := range []EntryVisualInput{{Selected: true}, {Highlighted: true}, {Pressed: true}, {Disabled: true}} {
		st := ResolveItemStyle(&p.ItemStylePalette, in.Selected, in.Highlighted, in.Pressed, in.Disabled)
		want := ResolveEntryVisuals(&p.EntryVisualPalette, st, in)
		in.PathSurface = surface
		if got := ResolveEntryVisuals(&p.EntryVisualPalette, st, in); got != want {
			t.Errorf("path displaced row state %+v", in)
		}
	}
}

func TestHighlightContrast(t *testing.T) {
	p := sampleHoldPalette(false, false, true)
	p.SurfaceOverlay = testRGB(255, 255, 255, 214)
	st := ResolveItemStyle(&p.ItemStylePalette, true, true, false, false)
	in := EntryVisualInput{Selected: true, Highlighted: true, IsVisHidden: true}
	want := ResolveEntryVisuals(&p.EntryVisualPalette, st, in)
	in.HasHighlight = true
	if got := ResolveEntryVisuals(&p.EntryVisualPalette, st, in); got != want {
		t.Error("empty highlight changed defaults")
	}
	st = ResolveItemStyle(&p.ItemStylePalette, false, true, false, false)
	in = EntryVisualInput{Highlighted: true, Active: true, HasHighlight: true, HighlightBg: testRGB(0, 0, 0, 150)}
	v := ResolveEntryVisuals(&p.EntryVisualPalette, st, in)
	eye := ResolveVisibilityInk(p.TextPrimary, p.TextSecondary, p.TextMuted, p.StatusInfoText, p.DisabledIcon, v.Backdrop, p.SelectionText, true, true, true, false, v.FitSupporting)
	for _, host := range []testRGBA{rgbaWhite, rgbaBlack} {
		bg := wcag21Composite(v.Fill, wcag21Composite(p.SurfaceOverlay, host))
		for _, ink := range []testRGBA{v.IconColor, v.Secondary, v.CheckInk, eye} {
			if cr := wcag21ContrastRatio(ink, bg); cr < contrastNormalText {
				t.Errorf("ink %v against %v: %.3f", ink, bg, cr)
			}
		}
	}
}

func TestFlatHoldEdgeContrast(t *testing.T) {
	p := sampleHoldPalette(true, true, false)
	p.TextPrimary = testRGB(237, 237, 237, 255)
	p.FocusRing = testRGB(222, 222, 222, 255)
	p.SelectionSurfacePressed = testRGB(82, 82, 82, 255)
	p.StatusDangerMark = p.FocusRing
	p.ActionDangerText = p.TextPrimary
	for _, danger := range []bool{false, true} {
		for _, pressed := range []bool{false, true} {
			c := ResolveHoldColors(&p, HoldColorSpec{Danger: danger, Pressed: pressed}, nil)
			if cr := wcag21ContrastRatio(p.TextPrimary, c.Edge); cr < edgeLabelMinContrast {
				t.Errorf("edge contrast %.3f", cr)
			}
		}
	}
}

func TestHoldSeedComposite(t *testing.T) {
	p := sampleHoldPalette(false, false, false)
	spec := HoldColorSpec{HasHighlight: true, HighlightBg: rgbaWhite, HighlightText: rgbaBlack}
	c := ResolveHoldColors(&p, spec, func(testRGBA) testRGBA { return testRGB(0, 0, 0, 80) })
	if cr := wcag21ContrastRatio(c.Fill, rgbaWhite); c.Fill.A != 80 || cr < 1.15 {
		t.Errorf("seed fill %v, contrast %.3f", c.Fill, cr)
	}
}

func BenchmarkCustomHold(b *testing.B) {
	p := sampleHoldPalette(false, false, false)
	for b.Loop() {
		ResolveHoldColors(&p, HoldColorSpec{HasHighlight: true, HighlightBg: rgbaWhite, HighlightText: rgbaBlack}, nil)
	}
}

func BenchmarkDisabledRow(b *testing.B) {
	p := sampleHoldPalette(false, false, true)
	for b.Loop() {
		st := ResolveItemStyle(&p.ItemStylePalette, false, false, false, true)
		ResolveEntryVisuals(&p.EntryVisualPalette, st, EntryVisualInput{Disabled: true})
	}
}

func TestNarrowTranslucentHighlightContrast(t *testing.T) {
	p := sampleHoldPalette(false, false, true)
	p.SurfaceOverlay = testRGB(119, 119, 119, 250)
	p.SurfaceHover = testRGBA{}
	p.TextMuted, p.TextPrimary, p.SelectionMark = rgbaWhite, rgbaWhite, rgbaWhite
	st := ResolveItemStyle(&p.ItemStylePalette, false, true, false, false)
	v := ResolveEntryVisuals(&p.EntryVisualPalette, st, EntryVisualInput{Highlighted: true})
	eye := ResolveVisibilityInk(p.TextPrimary, p.TextSecondary, p.TextMuted, p.StatusInfoText, p.DisabledIcon, v.Backdrop, p.SelectionText, true, false, true, false, v.FitSupporting)
	trail := ResolveTrailingIconInk(TrailingWatermark, p.SurfaceOverlay, p.DisabledIcon, p.TextMuted, v.Foreground, v.Backdrop, p.SelectionText, v.FitSupporting, true, false)
	for _, host := range []testRGBA{rgbaBlack, rgbaWhite} {
		bg := wcag21Composite(v.Fill, wcag21Composite(p.SurfaceOverlay, host))
		for name, ink := range map[string]testRGBA{"secondary": v.Secondary, "description": v.Description, "icon": v.IconColor, "check": v.CheckInk, "visibility": eye, "trailing": trail} {
			if cr := wcag21ContrastRatio(ink, bg); cr < contrastNormalText {
				t.Errorf("%s ink %v on %v: %.3f, want at least %.1f", name, ink, bg, cr, contrastNormalText)
			}
		}
	}
}

func TestInkInsideBackdropInterval(t *testing.T) {
	ink := testRGB(117, 117, 117, 255)
	if wcag21ContrastRatio(ink, rgbaBlack) < contrastNormalText || wcag21ContrastRatio(ink, rgbaWhite) < contrastNormalText {
		t.Fatal("expected both endpoint ratios to pass")
	}
	backdrop := InkBackdrop{rgbaBlack, rgbaWhite}
	if backdrop.accepts(ink, contrastNormalText) {
		t.Fatal("ink can disappear on an intermediate host")
	}
}
