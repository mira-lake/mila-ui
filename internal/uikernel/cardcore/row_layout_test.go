package cardcore

import (
	"math"
	"testing"
)

func fixedCharWidth(pxPerRune float32) func(TextSpan) float32 {
	return func(span TextSpan) float32 {
		return float32(len([]rune(span.Text))) * pxPerRune
	}
}

func TestResolveAvailableWidthAndIsNarrowGroup(t *testing.T) {
	if got := ResolveAvailableWidth(320, 640); got != 320 {
		t.Fatalf("boxW valid = %v, want 320", got)
	}
	if got := ResolveAvailableWidth(0, 640); got != 640 {
		t.Fatalf("boxW 0 fallback = %v, want 640", got)
	}
	if got := ResolveAvailableWidth(float32(math.NaN()), 500); got != 500 {
		t.Fatalf("boxW NaN fallback = %v, want 500", got)
	}
	if got := ResolveAvailableWidth(float32(math.Inf(1)), -10); got != 0 {
		t.Fatalf("both invalid = %v, want 0", got)
	}
	if !IsNarrowGroup(459.5) || IsNarrowGroup(460) || IsNarrowGroup(0) || IsNarrowGroup(float32(math.NaN())) {
		t.Fatal("IsNarrowGroup threshold mismatch")
	}
	if HasDiffStats(0, 0) || HasDiffStats(-1, 0) || !HasDiffStats(1, 0) || !HasDiffStats(0, 2) {
		t.Fatal("HasDiffStats predicate mismatch")
	}
}

func TestRowLayoutCompressionStagesAndLazyNameMeasure(t *testing.T) {
	// Early return when availW <= 0 still formats diff stats.
	p0 := PlanRowLayout(RowPlanKey{
		AvailW:       0,
		Name:         "Edit",
		HasDiffStats: true,
		DiffAdded:    14,
		DiffDeleted:  3,
	}, nil)
	if p0.NameWidth != DefaultNameWidth || p0.DiffAddedText != "+14" || p0.DiffDeletedText != "−3" || p0.ElapsedMinWidth != MinElapsedReserve {
		t.Fatalf("zero-width plan mismatch: %+v", p0)
	}

	// Roomy row with status pill must NOT measure Name lazily.
	measuredNames := 0
	countingMeasure := func(span TextSpan) float32 {
		if span.Weight == 600 {
			measuredNames++
		}
		return float32(len([]rune(span.Text))) * 7
	}
	roomy := PlanRowLayout(RowPlanKey{
		AvailW:         520,
		Name:           "Permission",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		CompactStatus:  "Approve",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}, countingMeasure)
	if measuredNames != 0 || roomy.NameWidth != 96 || roomy.DisplayStatus != "Approval needed" || roomy.HideName || roomy.HideSummary {
		t.Fatalf("roomy plan = %+v, measuredNames=%d", roomy, measuredNames)
	}

	// Settled pill-free row preserves 30% capped NameWidth without measuring Name.
	settled := PlanRowLayout(RowPlanKey{
		AvailW:         260,
		Name:           "Read",
		NameWidth:      120,
		HasIcon:        true,
		HasSummary:     true,
		ShowStatusPill: false,
	}, countingMeasure)
	if measuredNames != 0 || settled.NameWidth != 78 {
		t.Fatalf("settled 30%% cap = %+v, measuredNames=%d", settled, measuredNames)
	}
	// Very narrow settled row where floor(availW*0.30) == 0 falls back to requestedNameW.
	tinySettled := PlanRowLayout(RowPlanKey{
		AvailW:         2,
		Name:           "Read",
		NameWidth:      92,
		HasIcon:        true,
		ShowStatusPill: false,
	}, fixedCharWidth(7))
	if !tinySettled.HideName {
		t.Fatalf("tiny settled row with icon should degrade to icon-only: %+v", tinySettled)
	}

	// Stage 1 (wide, slack >= naturalNameW) and Stage 1 (compact, naturalNameW).
	stage1Wide := PlanRowLayout(RowPlanKey{
		AvailW:         390,
		Name:           "Edit",
		NameWidth:      160,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if stage1Wide.HideName || stage1Wide.NameWidth <= 0 || stage1Wide.NameWidth >= 160 {
		t.Fatalf("stage 1 wide should release slack: %+v", stage1Wide)
	}

	stage1Compact := PlanRowLayout(RowPlanKey{
		AvailW:         320,
		Name:           "Edit",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Running",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if stage1Compact.HideName || stage1Compact.NameWidth != 30 {
		t.Fatalf("stage 1 compact should use naturalNameW (4*7+2=30): %+v", stage1Compact)
	}

	// Stage 1b: summary compresses below TightSummaryWidth while keeping Name and full Status.
	stage1b := PlanRowLayout(RowPlanKey{
		AvailW:         240,
		Name:           "Edit",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Waiting approval",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if stage1b.HideName || stage1b.NameWidth != 30 || stage1b.DisplayStatus != "Waiting approval" {
		t.Fatalf("stage 1b mismatch: %+v", stage1b)
	}

	// Stage 2a: switches cleanly to CompactStatus before shrinking/dropping Name.
	stage2a := PlanRowLayout(RowPlanKey{
		AvailW:         235,
		Name:           "Permission",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		CompactStatus:  "Approve",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if stage2a.DisplayStatus != "Approve" || stage2a.HideName {
		t.Fatalf("stage 2a should use CompactStatus without hiding Name: %+v", stage2a)
	}

	// Stage 2b shrink (no icon, remForName < naturalNameW) vs icon-only (HasIcon, remForName < 40).
	stage2bShrink := PlanRowLayout(RowPlanKey{
		AvailW:         200,
		Name:           "LongToolCategory",
		NameWidth:      96,
		HasIcon:        false,
		HasSummary:     true,
		Status:         "Pending",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if stage2bShrink.HideName || !stage2bShrink.NameShrink || stage2bShrink.NameMaxWidth < minReadableNameWidth {
		t.Fatalf("stage 2b shrink mismatch: %+v", stage2bShrink)
	}
	stage2bIconOnly := PlanRowLayout(RowPlanKey{
		AvailW:         190,
		Name:           "Permission",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if !stage2bIconOnly.HideName || stage2bIconOnly.NameWidth != 0 {
		t.Fatalf("stage 2b icon-only mismatch: %+v", stage2bIconOnly)
	}

	// Stage 3: extremely tight row hides summary and clamps StatusMaxWidth.
	stage3 := PlanRowLayout(RowPlanKey{
		AvailW:            120,
		Name:              "Permission",
		NameWidth:         96,
		HasIcon:           true,
		HasSummary:        true,
		Status:            "Approval needed",
		Elapsed:           "0.7 s",
		ShowStatusPill:    true,
		HasHeaderMetadata: true,
		MetadataWidth:     24,
	}, fixedCharWidth(7))
	if !stage3.HideName || !stage3.HideSummary || stage3.StatusMaxWidth < 40 {
		t.Fatalf("stage 3 safety bound mismatch: %+v", stage3)
	}

	// Empty Name with no explicit NameWidth vs explicit NameWidth spacer.
	emptyNoW := PlanRowLayout(RowPlanKey{
		AvailW:         150,
		Name:           "",
		NameWidth:      0,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		CompactStatus:  "Approve",
		ShowStatusPill: true,
		HasDiffStats:   true,
		DiffAdded:      10,
		DiffDeleted:    2,
		ShowFailure:    true,
		FailureText:    "exit 1",
	}, fixedCharWidth(7))
	if !emptyNoW.HideName || emptyNoW.DisplayStatus != "Approve" || emptyNoW.HideSummary {
		t.Fatalf("empty name without NameWidth mismatch: %+v", emptyNoW)
	}

	emptyWithW := PlanRowLayout(RowPlanKey{
		AvailW:         160,
		Name:           "",
		NameWidth:      92,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		ShowStatusPill: true,
	}, fixedCharWidth(7))
	if !emptyWithW.HideName || emptyWithW.NameWidth != 0 {
		t.Fatalf("empty name spacer should yield on narrow row: %+v", emptyWithW)
	}

	// Stage 2b exact naturalNameW branch (Name has no icon, remForName >= naturalNameW when failure/diff pushes into narrow path).
	stage2bNatural := PlanRowLayout(RowPlanKey{
		AvailW:         300,
		Name:           "Go",
		NameWidth:      92,
		HasIcon:        false,
		HasSummary:     true,
		Status:         "Status",
		ShowStatusPill: false,
		HasDiffStats:   true,
		DiffAdded:      1,
		ShowFailure:    true,
		FailureText:    "very long failure message that forces past settled branch",
	}, func(span TextSpan) float32 {
		if span.Weight == 600 {
			return 12
		}
		switch span.Text {
		case "+1":
			return 14
		case "·":
			return 4
		}
		return 150
	})
	if stage2bNatural.HideName || stage2bNatural.NameShrink || stage2bNatural.NameWidth != 14 {
		t.Fatalf("stage 2b naturalNameW mismatch: %+v", stage2bNatural)
	}
}

func TestRowPlanCacheHitMissAndNaNStability(t *testing.T) {
	var nilCache *RowPlanCache
	if _, ok := nilCache.Lookup(RowPlanKey{}); ok {
		t.Fatal("nil cache must miss")
	}
	nilCache.Store(RowPlanKey{}, RowPlan{})

	var cache RowPlanCache
	key := RowPlanKey{
		AvailW:            360,
		Font:              "Inter",
		MonoFont:          "JetBrains Mono",
		LabelSize:         float32(math.NaN()),
		CaptionSize:       float32(math.Inf(1)),
		MicroSize:         -1,
		Name:              "Edit",
		NameWidth:         float32(math.NaN()),
		HasIcon:           true,
		HasSummary:        true,
		Status:            "HiddenStatusA",
		CompactStatus:     "CompactA",
		ShowStatusPill:    false,
		HasHeaderMetadata: false,
		MetadataWidth:     float32(math.NaN()),
		HasDiffStats:      true,
		DiffAdded:         -5,
		DiffDeleted:       12,
		ShowFailure:       false,
		FailureText:       "ignored",
	}
	plan := PlanRowLayout(key, fixedCharWidth(7))
	cache.Store(key, plan)

	// Identical key with NaN fields and different inactive Status/FailureText must HIT!
	key2 := key
	key2.Status = "HiddenStatusB"
	key2.CompactStatus = "CompactB"
	key2.FailureText = "other ignored"
	key2.DiffAdded = 0
	got, ok := cache.Lookup(key2)
	if !ok || got != plan {
		t.Fatalf("expected cache hit with canonicalized NaN/inactive fields: ok=%v got=%+v want=%+v", ok, got, plan)
	}

	// Changing AvailW invalidates cache cleanly.
	key3 := key2
	key3.AvailW = 240
	if _, ok := cache.Lookup(key3); ok {
		t.Fatal("expected cache miss on AvailW change")
	}
}

func TestInlineCountsFitBesideStatus(t *testing.T) {
	for _, name := range []string{"", "Edit"} {
		for width := float32(197); width <= 310; width++ {
			p := PlanRowLayout(RowPlanKey{
				AvailW: width, Name: name, HasIcon: true, HasSummary: true,
				Status: "Running", ShowStatusPill: true,
				HasDiffStats: true, DiffAdded: 1234, DiffDeleted: 1234,
			}, fixedCharWidth(7))
			if p.HideSummary || p.DiffAddedText != "+1234" || p.DiffDeletedText != "−1234" {
				t.Fatalf("missing counts at %v: %+v", width, p)
			}
			// Icon, flexible summary with two counts, pill, status slot, chevron.
			used := p.PadStart + p.PadEnd + 14 + 6 + 35 + 4 + 35 + 16 + 13 + 4*p.Gap
			if !p.HideName {
				used += p.NameWidth + p.Gap
			}
			pill := 7*float32(len(p.DisplayStatus)) + 2*p.PillPadX + 2
			if p.StatusMaxWidth > 0 {
				pill = min(pill, p.StatusMaxWidth)
			}
			if used+pill > width {
				t.Errorf("%q needs %v DIP in %v: %+v", name, used+pill, width, p)
				break
			}
		}
	}
}

func TestLongElapsedDoesNotDisplaceTitle(t *testing.T) {
	for _, width := range []float32{320, 500} {
		p := PlanRowLayout(RowPlanKey{
			AvailW: width, Name: "Edit", HasIcon: true, HasSummary: true,
			Status: "Running", ShowStatusPill: true,
			Elapsed: "123 hours, 45 minutes, 56 seconds and 987 milliseconds",
		}, fixedCharWidth(7))
		if p.HideName || p.NameWidth < 30 || p.StatusMaxWidth != 0 {
			t.Errorf("elapsed displaced title or status at %v: %+v", width, p)
		}
	}
}

func TestFailureSeparatorFitsBesideCountsAndStatus(t *testing.T) {
	key := RowPlanKey{
		AvailW: 272, Name: "Edit", HasIcon: true, HasSummary: true,
		Status: "Running", ShowStatusPill: true,
		HasDiffStats: true, DiffAdded: 1234, DiffDeleted: 1234,
		ShowFailure: true, FailureText: "2 failed",
	}
	measure := fixedCharWidth(7)
	p := PlanRowLayout(key, measure)
	if !p.HideName || p.HideSummary || p.DiffAddedText != "+1234" || p.DiffDeletedText != "−1234" || p.StatusMaxWidth < 40 {
		t.Fatalf("missing rigid readouts or uncompressed title: %+v", p)
	}
	textWidth := func(text string) float32 { return measure(TextSpan{Text: text}) }
	// The compressed summary keeps its gap before the counters. The
	// separator is a text child with a gap on either side.
	counts := textWidth(p.DiffAddedText) + 4 + textWidth(p.DiffDeletedText)
	summary := 6 + counts + 6 + textWidth("·") + 6 + textWidth(key.FailureText)
	pill := min(textWidth(p.DisplayStatus)+2*p.PillPadX+2, p.StatusMaxWidth)
	width := p.PadStart + 14 + summary + pill + 16 + 13 + 4*p.Gap + p.PadEnd
	if width != key.AvailW {
		t.Fatalf("visible slots need %v DIP in a %v DIP row: %+v", width, key.AvailW, p)
	}
}
