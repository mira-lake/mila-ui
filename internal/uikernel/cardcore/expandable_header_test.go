package cardcore

import (
	"math"
	"testing"
)

func TestIsValidWidthAndCeilNonNegWidth(t *testing.T) {
	invalid := []float32{0, -0.0, -1, -1e9, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))}
	for _, v := range invalid {
		if IsValidWidth(v) {
			t.Errorf("IsValidWidth(%v) = true, want false", v)
		}
		if got := CeilNonNegWidth(v); got != 0 {
			t.Errorf("CeilNonNegWidth(%v) = %v, want 0", v, got)
		}
	}
	valid := []struct {
		in, want float32
	}{
		{0.001, 1},
		{12.0, 12},
		{12.01, 13},
		{380.5, 381},
		{math.MaxFloat32, math.MaxFloat32},
	}
	for _, tc := range valid {
		if !IsValidWidth(tc.in) {
			t.Errorf("IsValidWidth(%v) = false, want true", tc.in)
		}
		if got := CeilNonNegWidth(tc.in); got != tc.want {
			t.Errorf("CeilNonNegWidth(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestPlanExpandableDetailAndChevron(t *testing.T) {
	// Framed expandable card with morphing width and description.
	p := PlanExpandable(ExpandableInput{
		Flat:           false,
		HasExpanded:    true,
		Expanded:       true,
		HasContent:     true,
		HasDescription: true,
		Width:          260,
		ExpandedWidth:  420,
	})
	if !p.ApplyWidth || p.TargetWidth != 420 || !p.AnimateWidth {
		t.Fatalf("unexpected expanded width plan: %+v", p)
	}
	if !p.Disclosable || p.Closed || p.HeaderMinHeight != 60 || p.ReducedProgress != 1 || p.LeadingArrow || !p.TrailingArrow {
		t.Fatalf("unexpected expanded plan: %+v", p)
	}

	// Collapsed framed card with equal Width/ExpandedWidth does not animate width.
	p2 := PlanExpandable(ExpandableInput{
		HasExpanded:   true,
		Expanded:      false,
		HasContent:    true,
		Width:         300,
		ExpandedWidth: 300,
	})
	if !p2.ApplyWidth || p2.TargetWidth != 300 || p2.AnimateWidth || !p2.Closed || p2.ReducedProgress != 0 || p2.HeaderMinHeight != 40 {
		t.Fatalf("unexpected collapsed plan: %+v", p2)
	}

	// Flat section ignores ExpandedWidth and honors LeadingDisclosure.
	pf := PlanExpandable(ExpandableInput{
		Flat:              true,
		HasExpanded:       true,
		Expanded:          true,
		HasContent:        true,
		LeadingDisclosure: true,
		Width:             280,
		ExpandedWidth:     420,
	})
	if !pf.ApplyWidth || pf.TargetWidth != 280 || pf.AnimateWidth || pf.HeaderMinHeight != 32 || !pf.LeadingArrow || pf.TrailingArrow {
		t.Fatalf("unexpected flat plan: %+v", pf)
	}

	// Invalid widths omit ApplyWidth; nil content disables disclosure.
	pInv := PlanExpandable(ExpandableInput{
		HasExpanded:   true,
		Expanded:      true,
		HasContent:    false,
		Width:         float32(math.NaN()),
		ExpandedWidth: float32(math.Inf(1)),
	})
	if pInv.ApplyWidth || pInv.TargetWidth != 0 || pInv.AnimateWidth || pInv.Disclosable || pInv.Closed || pInv.ReducedProgress != 1 {
		t.Fatalf("unexpected invalid-width plan: %+v", pInv)
	}

	// Detail frame transitions and clamping.
	d0 := ResolveExpandableDetail(true, true, 0, 120)
	if !d0.HideDetails || !d0.ApplyClipHeight || d0.ClipHeight != 0 || d0.InnerOpacity != 0 {
		t.Fatalf("unexpected closed detail frame: %+v", d0)
	}
	dMid := ResolveExpandableDetail(true, false, 0.6, 100)
	if dMid.HideDetails || !dMid.ApplyClipHeight || math.Abs(float64(dMid.ClipHeight-60)) > 1e-4 || math.Abs(float64(dMid.InnerOpacity-0.5)) > 1e-4 {
		t.Fatalf("unexpected mid detail frame: %+v", dMid)
	}
	dOpen := ResolveExpandableDetail(true, false, 1, 100)
	if dOpen.HideDetails || dOpen.ApplyClipHeight || dOpen.InnerOpacity != 1 {
		t.Fatalf("unexpected open detail frame: %+v", dOpen)
	}
	dBad := ResolveExpandableDetail(true, false, float32(math.NaN()), float32(math.Inf(1)))
	if !dBad.ApplyClipHeight || dBad.ClipHeight != 0 || dBad.InnerOpacity != 0 {
		t.Fatalf("unexpected non-finite detail frame: %+v", dBad)
	}
	dNoContent := ResolveExpandableDetail(false, false, 1, 100)
	if !dNoContent.HideDetails {
		t.Fatalf("nil content must hide details: %+v", dNoContent)
	}

	// Chevron direction and rotation.
	if left, rot := ExpandableChevron(false, true, 0.5); left || rot != 45 {
		t.Fatalf("framed RTL chevron = (%v, %v), want (false, 45)", left, rot)
	}
	if left, rot := ExpandableChevron(true, true, 0.5); !left || rot != -45 {
		t.Fatalf("flat RTL chevron = (%v, %v), want (true, -45)", left, rot)
	}
	if left, rot := ExpandableChevron(true, false, float32(math.NaN())); left || rot != 0 {
		t.Fatalf("NaN progress chevron = (%v, %v), want (false, 0)", left, rot)
	}
}

func TestDisclosureActionsAndRecap(t *testing.T) {
	var nilActs *DisclosureActions
	if nilActs.Toggle() || nilActs.CloseEscape() {
		t.Fatal("nil DisclosureActions should no-op")
	}

	openA, openB := false, true
	var acts DisclosureActions
	acts.Refresh(&openA, true, false)
	if !acts.Toggle() || !openA {
		t.Fatal("Toggle should flip eligible disclosure")
	}
	if !acts.CloseEscape() || openA {
		t.Fatal("CloseEscape should close open disclosure")
	}
	if acts.CloseEscape() {
		t.Fatal("CloseEscape should return false when already closed")
	}

	// Swapping pointer directs subsequent calls to the latest pointer.
	acts.Refresh(&openB, true, false)
	if !acts.CloseEscape() || openB || openA {
		t.Fatalf("swapped CloseEscape failed: openA=%v openB=%v", openA, openB)
	}

	// Becoming unavailable or non-disclosable clears pointer and blocks calls.
	openB = true
	acts.Refresh(&openB, true, true)
	if acts.Toggle() || acts.CloseEscape() || !openB {
		t.Fatal("unavailable disclosure should reject Toggle and CloseEscape")
	}
	acts.Refresh(&openB, false, false)
	if acts.Toggle() || acts.CloseEscape() || !openB {
		t.Fatal("non-disclosable Refresh should reject Toggle and CloseEscape")
	}
	acts.Refresh(nil, true, false)
	if acts.Toggle() || acts.CloseEscape() {
		t.Fatal("nil expanded Refresh should reject Toggle and CloseEscape")
	}

	if !RecapShouldAutoOpen(false, true, false, false, true) {
		t.Fatal("RecapShouldAutoOpen should open on first settled success with detail")
	}
	for _, tc := range [][5]bool{
		{true, true, false, false, true},
		{false, false, false, false, true},
		{false, true, true, false, true},
		{false, true, false, true, true},
		{false, true, false, false, false},
	} {
		if RecapShouldAutoOpen(tc[0], tc[1], tc[2], tc[3], tc[4]) {
			t.Fatalf("RecapShouldAutoOpen(%v) = true, want false", tc)
		}
	}
}

func TestResolveCallFrame(t *testing.T) {
	quietRest := ResolveCallFrame(CallFrameInput{Style: CallQuiet})
	if quietRest.Fill != SurfaceNone || quietRest.Edge != BorderNone || quietRest.Divider != BorderHairline || quietRest.OLEDState != OLEDNone {
		t.Fatalf("unexpected quiet rest frame: %+v", quietRest)
	}

	for _, tc := range []struct {
		style    CallStyle
		wantEdge CallBorderRole
	}{
		{CallQuiet, BorderHairline},
		{CallSoft, BorderSubtle},
		{CallOutlined, BorderBase},
	} {
		got := ResolveCallFrame(CallFrameInput{
			Style:           tc.style,
			HasDetail:       true,
			Hovered:         true,
			StrokeElevation: true,
		})
		if got.Edge != tc.wantEdge || got.OLEDState != OLEDHover {
			t.Fatalf("style=%v hover: got edge=%v oled=%v, want edge=%v oled=%v", tc.style, got.Edge, got.OLEDState, tc.wantEdge, OLEDHover)
		}
	}

	compaction := ResolveCallFrame(CallFrameInput{Style: CallQuiet, CompactionField: true})
	if compaction.Fill != SurfaceSubtle || compaction.Edge != BorderSubtle {
		t.Fatalf("compaction frame = %+v", compaction)
	}

	openOLED := ResolveCallFrame(CallFrameInput{ShowingDetail: true, StrokeElevation: true})
	if openOLED.Fill != SurfaceBase || openOLED.Edge != BorderBase || !openOLED.ShowShadow || openOLED.OLEDState != OLEDFocus {
		t.Fatalf("open OLED frame = %+v", openOLED)
	}
	openDisabledOLED := ResolveCallFrame(CallFrameInput{ShowingDetail: true, Disabled: true, StrokeElevation: true})
	if openDisabledOLED.OLEDState != OLEDRest {
		t.Fatalf("disabled open OLED state = %v, want OLEDRest", openDisabledOLED.OLEDState)
	}

	attn := ResolveCallFrame(CallFrameInput{Attention: true, Failed: true, ShowingDetail: true})
	if attn.Fill != SurfaceWarning || attn.Edge != BorderWarning || attn.Divider != BorderWarning || !attn.CompositeOverBase {
		t.Fatalf("Attention should precede Failed: %+v", attn)
	}

	attnFrameFailed := ResolveCallFrame(CallFrameInput{AttentionFrame: true, Failed: true})
	if attnFrameFailed.Fill != SurfaceDanger || attnFrameFailed.Edge != BorderDanger || attnFrameFailed.Divider != BorderDanger || !attnFrameFailed.CompositeOverCanvas {
		t.Fatalf("Failed should precede AttentionFrame: %+v", attnFrameFailed)
	}

	busyOutline := ResolveCallFrame(CallFrameInput{Busy: true})
	if !busyOutline.ShowActivityOutline || busyOutline.Edge != BorderSubtle {
		t.Fatalf("busy collapsed should show activity outline: %+v", busyOutline)
	}
	busySuppressed := ResolveCallFrame(CallFrameInput{Busy: true, ActivityMarkerOnly: true})
	if busySuppressed.ShowActivityOutline {
		t.Fatalf("ActivityMarkerOnly should suppress activity outline: %+v", busySuppressed)
	}
}

func TestResolveHeaderStatePresentationAndMarks(t *testing.T) {
	hs := ResolveHeaderState(HeaderStateInput{
		Mode:             HeadCall,
		HasExpanded:      true,
		Expanded:         true,
		HasDetail:        true,
		HasStateOwner:    true,
		HasOnOpenSummary: true,
		HasTrailing:      true,
		HasDiffStats:     true,
		Openness:         -1,
		Summary:          "short.go",
		ExpandedSummary:  "full/path/short.go",
		Status:           "Running",
		Busy:             true,
		FailureText:      "1 failed",
	})
	if hs.IsGroup || !hs.VisualBusy || !hs.ShowingDetail || !hs.ExpandedView || hs.Summary != "full/path/short.go" ||
		!hs.InteractiveSummary || !hs.HasTrailing || !hs.Disclose || !hs.SplitLayer || hs.NeedsUnknownStatus ||
		hs.FullSummary != "short.go · 1 failed" || hs.Success || !hs.ShowStatusPill || hs.ShowFailure || !hs.HasDiffStats {
		t.Fatalf("unexpected header state: %+v", hs)
	}

	// Non-disclosable always-open header exposes ExpandedSummary in FullSummary.
	alwaysOpen := ResolveHeaderState(HeaderStateInput{
		HasDetail:       true,
		Openness:        -1,
		Summary:         "short",
		ExpandedSummary: "expanded",
		FailureText:     "",
	})
	if alwaysOpen.FullSummary != "expanded" || !alwaysOpen.NeedsUnknownStatus {
		t.Fatalf("unexpected always-open header state: %+v", alwaysOpen)
	}

	// FailureText alone when summary is empty.
	failOnly := ResolveHeaderState(HeaderStateInput{
		Mode:        HeadGroupContained,
		Openness:    0.2,
		FailureText: "2 failed",
	})
	if !failOnly.IsGroup || failOnly.FullSummary != "2 failed" || !failOnly.ShowFailure || failOnly.InteractiveSummary || failOnly.HasTrailing || failOnly.HasDiffStats {
		t.Fatalf("unexpected group failure header state: %+v", failOnly)
	}

	// FormatHeaderLabel preserves internal spacing when middle slot is empty.
	if got := FormatHeaderLabel("Group", "", "Running", ""); got != "Group  Running" {
		t.Fatalf("FormatHeaderLabel = %q, want %q", got, "Group  Running")
	}
	if got := FormatHeaderLabel("Read", "a.go", "Done", "0.2 s"); got != "Read a.go Done 0.2 s" {
		t.Fatalf("FormatHeaderLabel = %q", got)
	}

	// Bottom corner squaring.
	if !SquareHeadBottomCorners(HeadCall, 0, true) || SquareHeadBottomCorners(HeadCall, 1, false) {
		t.Fatal("HeadCall bottom corner rule mismatch")
	}
	if !SquareHeadBottomCorners(HeadGroupContained, 0.1, false) || SquareHeadBottomCorners(HeadGroupContained, 0, true) || SquareHeadBottomCorners(HeadGroupContained, float32(math.NaN()), true) {
		t.Fatal("HeadGroupContained bottom corner rule mismatch")
	}
	if SquareHeadBottomCorners(HeadGroupSeparated, 1, true) {
		t.Fatal("HeadGroupSeparated should keep rounded bottom corners")
	}

	// Presentation precedence.
	p1 := ResolveHeaderPresentation(HeaderPresentationInput{Failed: true, Attention: true, HasStatusColor: true})
	if p1.Tone != HeaderToneDanger || p1.IconInk != IconInkWarning {
		t.Fatalf("Attention icon + Failed tone mismatch: %+v", p1)
	}
	p2 := ResolveHeaderPresentation(HeaderPresentationInput{Attention: true})
	if p2.Tone != HeaderToneWarning || p2.IconInk != IconInkWarning {
		t.Fatalf("Attention presentation mismatch: %+v", p2)
	}
	p3 := ResolveHeaderPresentation(HeaderPresentationInput{HasStatusColor: true, HasIconColor: true, Hovered: true})
	if p3.Tone != HeaderToneCustom || p3.IconInk != IconInkCustomMixed || !p3.ActiveCopy {
		t.Fatalf("Custom hovered presentation mismatch: %+v", p3)
	}
	p4 := ResolveHeaderPresentation(HeaderPresentationInput{HasIconColor: true})
	if p4.Tone != HeaderToneNeutral || p4.IconInk != IconInkCustom || p4.ActiveCopy {
		t.Fatalf("Custom rest presentation mismatch: %+v", p4)
	}
	p5 := ResolveHeaderPresentation(HeaderPresentationInput{HasIconColor: true, VisualBusy: true, BusyIconAccent: true})
	if p5.IconInk != IconInkBusyInfo {
		t.Fatalf("BusyIconAccent should switch to info mark: %+v", p5)
	}
	p6 := ResolveHeaderPresentation(HeaderPresentationInput{HasIconColor: true, VisualBusy: true, Retry: true})
	if p6.IconInk != IconInkRest || !p6.RetryBusyInk {
		t.Fatalf("RetryField should keep neutral icon ink: %+v", p6)
	}
	p7 := ResolveHeaderPresentation(HeaderPresentationInput{Failed: true})
	if p7.IconInk != IconInkDanger {
		t.Fatalf("Failed should use danger icon ink: %+v", p7)
	}
	p8 := ResolveHeaderPresentation(HeaderPresentationInput{ShowingDetail: true})
	if p8.IconInk != IconInkActive {
		t.Fatalf("ShowingDetail monochrome icon should use active ink: %+v", p8)
	}

	// Settled mark precedence.
	if got := ResolveSettledMark(true, true, true, false, false, false, false, true, true); got != SettledMarkResult {
		t.Fatalf("got %v, want SettledMarkResult", got)
	}
	if got := ResolveSettledMark(false, true, true, false, false, false, false, true, true); got != SettledMarkStatusIcon {
		t.Fatalf("got %v, want SettledMarkStatusIcon", got)
	}
	if got := ResolveSettledMark(false, false, false, false, false, true, false, false, true); got != SettledMarkSoftAttentionDot {
		t.Fatalf("got %v, want SettledMarkSoftAttentionDot", got)
	}
	if got := ResolveSettledMark(false, false, false, false, false, false, false, true, true); got != SettledMarkStatusColorDot {
		t.Fatalf("got %v, want SettledMarkStatusColorDot", got)
	}
	if got := ResolveSettledMark(false, false, false, false, false, false, false, false, false); got != SettledMarkUnknownIcon {
		t.Fatalf("got %v, want SettledMarkUnknownIcon", got)
	}
	if got := ResolveSettledMark(false, false, false, false, true, false, false, false, true); got != SettledMarkSessionWaiting {
		t.Fatalf("got %v, want SettledMarkSessionWaiting", got)
	}
	if got := ResolveSettledMark(false, false, false, true, false, false, false, false, true); got != SettledMarkSessionError {
		t.Fatalf("got %v, want SettledMarkSessionError", got)
	}
	if got := ResolveSettledMark(true, false, false, false, false, false, false, false, true); got != SettledMarkSessionIdle {
		t.Fatalf("got %v, want SettledMarkSessionIdle", got)
	}
}

func TestSummaryExpandChevronTrailingAndHeaderActions(t *testing.T) {
	var exp SummaryExpandState
	if exp.Step(false, "Expanded") {
		t.Fatal("initial mount must not report expand change")
	}
	if !exp.Step(true, "Expanded") {
		t.Fatal("opening with ExpandedSummary must report change")
	}
	if exp.Step(true, "Expanded") {
		t.Fatal("steady open must not report change")
	}
	if !exp.Step(true, "Updated expanded") {
		t.Fatal("mutating ExpandedSummary while open must report change")
	}
	if !exp.Step(false, "Updated expanded") {
		t.Fatal("closing with ExpandedSummary must report change")
	}
	if exp.Step(true, "") {
		t.Fatal("opening without ExpandedSummary must not report change")
	}

	var chev ChevronMotionState
	if target, jump := chev.Step(false, false); target != 0 || !jump {
		t.Fatalf("initial chevron = (%v, %v), want (0, true)", target, jump)
	}
	if target, jump := chev.Step(true, false); target != 1 || jump {
		t.Fatalf("animated chevron = (%v, %v), want (1, false)", target, jump)
	}
	if target, jump := chev.Step(false, true); target != 0 || !jump {
		t.Fatalf("instant chevron = (%v, %v), want (0, true)", target, jump)
	}
	if down, ang := DisclosureChevron(1); !down || ang != 0 {
		t.Fatalf("DisclosureChevron(1) = (%v, %v)", down, ang)
	}
	if down, ang := DisclosureChevron(0.5); down || ang != 45 {
		t.Fatalf("DisclosureChevron(0.5) = (%v, %v)", down, ang)
	}

	var rev TrailingRevealState
	if target, jump := rev.Step(true, false, false); target != 1 || !jump {
		t.Fatalf("initial reveal = (%v, %v), want (1, true)", target, jump)
	}
	if target, jump := rev.Step(false, false, false); target != 0 || jump {
		t.Fatalf("animated reveal = (%v, %v), want (0, false)", target, jump)
	}
	if target, jump := rev.Step(true, false, true); target != 1 || !jump {
		t.Fatalf("reduced reveal = (%v, %v), want (1, true)", target, jump)
	}
	opacity, scale := MarkLayerTransform(0.5)
	if math.Abs(float64(opacity-0.5)) > 1e-5 || math.Abs(float64(scale-0.925)) > 1e-5 {
		t.Fatalf("MarkLayerTransform(0.5) = (%v, %v)", opacity, scale)
	}

	var nilSlots *HeaderActionSlots
	if nilSlots.TriggerSummary() || nilSlots.TriggerTrailing() {
		t.Fatal("nil HeaderActionSlots must no-op")
	}
	var slots HeaderActionSlots
	sCount, tCount := 0, 0
	slots.Refresh(HeaderActionAvailability{InteractiveSummary: true, HasTrailing: true},
		func() { sCount++ }, func() { tCount++ })
	if !slots.TriggerSummary() || !slots.TriggerTrailing() || sCount != 1 || tCount != 1 {
		t.Fatalf("HeaderActionSlots triggers failed: s=%d t=%d", sCount, tCount)
	}
	// Becoming unavailable blocks both and drops handlers.
	slots.Refresh(HeaderActionAvailability{Unavailable: true, InteractiveSummary: true, HasTrailing: true},
		func() { sCount++ }, func() { tCount++ })
	if slots.TriggerSummary() || slots.TriggerTrailing() || sCount != 1 || tCount != 1 {
		t.Fatalf("unavailable HeaderActionSlots fired: s=%d t=%d", sCount, tCount)
	}
}
