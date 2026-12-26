package inputcore

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Concrete package-level sinks prevent elision inside AllocsPerRun closures
// without introducing interface boxing.
var (
	sinkCodeComplete bool
	sinkCodeTarget   int
	sinkCodeResel    bool
	sinkCodeKeyRes   CodeKeyResult
	sinkCodeChgRes   CodeChangeResult
	sinkF32A         float32
	sinkF32B         float32
	sinkGapOK        bool
	sinkFocusGeom    FloatFocusRingGeometry
	sinkNotchPath    NotchedRectPath
	sinkNotchOK      bool
)

func TestCodeNormalizationDistributionAndIME(t *testing.T) {
	t.Run("normalization rules and oversized paste bounds", func(t *testing.T) {
		cases := []struct {
			text  string
			opts  CodeOptions
			limit int
			want  string
			total int
			ok    bool
		}{
			{"4", CodeOptions{}, 6, "4", 1, true},
			{"a", CodeOptions{Alphanumeric: true}, 6, "a", 1, true},
			{"a", CodeOptions{Uppercase: true}, 6, "A", 1, true},
			{"a", CodeOptions{}, 6, "", 0, false},
			{"-", CodeOptions{}, 6, "", 0, true},
			{" ", CodeOptions{}, 6, "", 0, true},
			{"12-34 56", CodeOptions{}, 6, "123456", 6, true},
			{"ab-cd ef", CodeOptions{Uppercase: true}, 6, "ABCDEF", 6, true},
			{"ab!def", CodeOptions{Uppercase: true}, 6, "", 0, false},
			{"ab界def", CodeOptions{Uppercase: true}, 6, "", 0, false},
			{"a\u0301", CodeOptions{Uppercase: true}, 6, "", 0, false}, // combining mark
			{"1\u00a02", CodeOptions{}, 6, "12", 2, true},              // NBSP space
			{"\xff", CodeOptions{Uppercase: true}, 6, "", 0, false},    // invalid UTF-8
			{" -- \t\n", CodeOptions{Uppercase: true}, 6, "", 0, true},
			{" 7 ", CodeOptions{}, 6, "7", 1, true},
			{"4", CodeOptions{}, -1, "4", 1, true},
			{"a", CodeOptions{Uppercase: true}, -1, "A", 1, true},
			{strings.Repeat("7", 50000), CodeOptions{}, 6, "777777", 50000, true},
			{strings.Repeat("7", 50000) + "!", CodeOptions{}, 6, "", 0, false},
		}
		for _, tc := range cases {
			got, total, ok := normalizeCodeBounded(tc.text, tc.opts, tc.limit)
			if got != tc.want || total != tc.total || ok != tc.ok {
				t.Fatalf("normalizeCodeBounded(len=%d, %+v, %d) = (%q, %d, %v), want (%q, %d, %v)",
					len(tc.text), tc.opts, tc.limit, got, total, ok, tc.want, tc.total, tc.ok)
			}
		}
	})

	t.Run("CodeComplete and full-length paste queue with Clear", func(t *testing.T) {
		if CodeComplete(nil) || CodeComplete([]string{}) {
			t.Fatal("empty cells must not be complete")
		}
		if CodeComplete([]string{"1", ""}) || CodeComplete([]string{"1", "23"}) {
			t.Fatal("incomplete or multi-byte cells must not be complete")
		}
		if !CodeComplete([]string{"1", "A", "9"}) {
			t.Fatal("valid single-byte cells must be complete")
		}

		var q CodePasteQueue
		if q.Queue("12!4", 1, CodeOptions{}) {
			t.Fatal("invalid paste must be rejected")
		}
		// Full 6-char normalized paste is preserved even if slot count later expands from 4 to 6.
		if !q.Queue("12-34 56", 1, CodeOptions{}) {
			t.Fatal("valid 6-char paste not queued")
		}
		txt, at, ok := q.Take()
		if !ok || txt != "123456" || at != 1 {
			t.Fatalf("Take = (%q, %d, %v), want (123456, 1, true)", txt, at, ok)
		}
		expanded := make([]string, 6)
		target, _ := DistributeCode(expanded, txt, at, 1)
		if !slices.Equal(expanded, []string{"1", "2", "3", "4", "5", "6"}) || target != 5 {
			t.Fatalf("expanded distribute = (%q, %d)", expanded, target)
		}
		if _, _, ok := q.Take(); ok {
			t.Fatal("second Take should be empty")
		}
		// Empty Take leaves queue clear without replay.
		if !q.Queue("ab", 0, CodeOptions{Uppercase: true}) {
			t.Fatal("expected paste queued")
		}
		if _, _, ok := q.Take(); !ok {
			t.Fatal("Take did not return queued paste")
		}
		if _, _, ok := q.Take(); ok {
			t.Fatal("Take did not discard pending paste")
		}
	})

	t.Run("DistributeCode and ApplyCodeCellChange", func(t *testing.T) {
		if target, reselect := DistributeCode(nil, "12", 0, 0); target != -1 || reselect {
			t.Fatalf("empty distribute = (%d, %v)", target, reselect)
		}
		cells := []string{"1", "2", "3", "4", "5", "6"}
		target, reselect := DistributeCode(cells, "AB", 2, 4)
		if !slices.Equal(cells, []string{"1", "2", "A", "B", "5", "6"}) || target != 4 || !reselect {
			t.Fatalf("short distribute = cells:%q target:%d reselect:%v", cells, target, reselect)
		}
		target, reselect = DistributeCode(cells, "DEFGHI", 5, 5)
		if !slices.Equal(cells, []string{"D", "E", "F", "G", "H", "I"}) || target != 5 || !reselect {
			t.Fatalf("full distribute = cells:%q target:%d reselect:%v", cells, target, reselect)
		}

		// Occupied final cell prefix & suffix stripping.
		finalCells := []string{"4", "8", "2", "765"}
		res := ApplyCodeCellChange(finalCells, 3, "7", CodeOptions{}, true, 0)
		if !slices.Equal(finalCells, []string{"4", "8", "2", "6"}) || !res.Distributed || res.FocusTarget != 3 || !res.Reselect {
			t.Fatalf("prefix-strip final cell = cells:%q res:%+v", finalCells, res)
		}
		finalCells = []string{"4", "8", "2", "67"}
		res = ApplyCodeCellChange(finalCells, 3, "7", CodeOptions{}, true, 0)
		if !slices.Equal(finalCells, []string{"4", "8", "2", "6"}) || !res.Distributed {
			t.Fatalf("suffix-strip final cell = cells:%q res:%+v", finalCells, res)
		}
		// Oversized multi-char edit on final cell (> len(cells)+len(prevVal)).
		finalCells = []string{"4", "8", "2", "7" + strings.Repeat("9", 5000)}
		res = ApplyCodeCellChange(finalCells, 3, "7", CodeOptions{}, true, 0)
		if !slices.Equal(finalCells, []string{"9", "9", "9", "9"}) || !res.Distributed {
			t.Fatalf("oversized final cell = cells:%q res:%+v", finalCells, res)
		}
		// Invalid edit restores prevVal when longer, clears otherwise.
		badCells := []string{"4!", ""}
		res = ApplyCodeCellChange(badCells, 0, "4", CodeOptions{}, true, 0)
		if badCells[0] != "4" || res.FocusTarget != -1 {
			t.Fatalf("invalid longer did not restore prevVal: %q", badCells)
		}
		badCells[0] = "!"
		_ = ApplyCodeCellChange(badCells, 0, "4", CodeOptions{}, true, 0)
		if badCells[0] != "" {
			t.Fatalf("invalid non-longer did not clear: %q", badCells)
		}
		// Single valid char advances when focused.
		goodCells := []string{"a", ""}
		res = ApplyCodeCellChange(goodCells, 0, "", CodeOptions{Uppercase: true}, true, 0)
		if goodCells[0] != "A" || res.FocusTarget != 1 || res.Distributed {
			t.Fatalf("single char advance = cells:%q res:%+v", goodCells, res)
		}
		// Out-of-bounds index and multi-char prevVal matching entire normalized string.
		if res := ApplyCodeCellChange(goodCells, 9, "", CodeOptions{}, true, 0); res.FocusTarget != -1 {
			t.Fatalf("OOB ApplyCodeCellChange = %+v", res)
		}
		dupFinal := []string{"1", "22"}
		_ = ApplyCodeCellChange(dupFinal, 1, "22", CodeOptions{}, true, 0)
		if dupFinal[0] != "2" || dupFinal[1] != "2" {
			t.Fatalf("matching multi-char prevVal on final cell = %q", dupFinal)
		}
	})

	t.Run("EvaluateCodeTextKey", func(t *testing.T) {
		cells := []string{"1", "", "3"}
		// Composing consumes navigation/backspace without mutating.
		if res := EvaluateCodeTextKey(cells, 1, CodeKeyBackspace, false, true, true); !res.Consumed || res.FocusTarget != -1 || cells[0] != "1" {
			t.Fatalf("composing backspace = %+v cells=%q", res, cells)
		}
		if res := EvaluateCodeTextKey(cells, 1, CodeKeyOther, false, true, true); res.Consumed {
			t.Fatalf("composing other key should not be consumed: %+v", res)
		}
		if res := EvaluateCodeTextKey(cells, 1, CodeKeyPrevious, true, false, true); res.Consumed {
			t.Fatalf("modified arrow should not be consumed: %+v", res)
		}
		if res := EvaluateCodeTextKey(cells, 1, CodeKeyBackspace, false, false, true); !res.Consumed || res.FocusTarget != 0 || cells[0] != "" {
			t.Fatalf("empty backspace = %+v cells=%q", res, cells)
		}
		if res := EvaluateCodeTextKey(cells, 0, CodeKeyNext, false, false, false); !res.Consumed || res.FocusTarget != 1 {
			t.Fatalf("next arrow = %+v", res)
		}
		if res := EvaluateCodeTextKey(cells, 1, CodeKeyPrevious, false, false, false); !res.Consumed || res.FocusTarget != 0 {
			t.Fatalf("prev arrow = %+v", res)
		}
		if res := EvaluateCodeTextKey(cells, 9, CodeKeyNext, false, false, false); res.Consumed || res.FocusTarget != -1 {
			t.Fatalf("out-of-bounds key = %+v", res)
		}
	})
}

func TestAutoValueStateLifecycle(t *testing.T) {
	if txt, kind := ResolveAutoDisplay("custom", "auto", "ph"); txt != "custom" || kind != AutoDisplayCustom {
		t.Fatalf("custom display = (%q, %v)", txt, kind)
	}
	if txt, kind := ResolveAutoDisplay("", "auto", "ph"); txt != "auto" || kind != AutoDisplayAuto {
		t.Fatalf("auto display = (%q, %v)", txt, kind)
	}
	if txt, kind := ResolveAutoDisplay("", "", "ph"); txt != "ph" || kind != AutoDisplayPlaceholder {
		t.Fatalf("placeholder display = (%q, %v)", txt, kind)
	}

	var st AutoValueState
	st.SyncHost("", false)
	if _, ok := st.TakePendingFocusEditor(); ok {
		t.Fatal("initial TakePendingFocusEditor should be false")
	}
	if st.Editing() || st.TakePendingFocusDisplay() {
		t.Fatal("initial state should not be editing")
	}
	if st.EnterEdit("", "sa-", true) {
		t.Fatal("unavailable EnterEdit must fail")
	}
	if !st.EnterEdit("", "sa-", false) || !st.Editing() || st.Draft != "sa-" {
		t.Fatalf("EnterEdit failed: editing=%v draft=%q", st.Editing(), st.Draft)
	}
	if st.EnterEdit("", "sa-", false) {
		t.Fatal("duplicate EnterEdit while editing must return false")
	}
	caret, ok := st.TakePendingFocusEditor()
	if !ok || caret != 3 {
		t.Fatalf("TakePendingFocusEditor = (%d, %v), want (3, true)", caret, ok)
	}
	gen := st.EditorGen()

	// Seed-only draft resolves to empty without mutating host.
	if next, ch, valid := st.ApplyDraftChange("", gen); !valid || ch || next != "" {
		t.Fatalf("untouched seed ApplyDraftChange = (%q, %v, %v)", next, ch, valid)
	}
	// Stale generation is ignored.
	if _, _, valid := st.ApplyDraftChange("", gen-1); valid {
		t.Fatal("stale editGen should be rejected")
	}
	// Typing custom text emits live change.
	st.Draft = "sa-fix"
	if next, ch, valid := st.ApplyDraftChange("", gen); !valid || !ch || next != "sa-fix" {
		t.Fatalf("custom ApplyDraftChange = (%q, %v, %v)", next, ch, valid)
	}
	// Focus tracking during edit.
	if !st.Editing() {
		t.Fatal("expected editor active")
	}
	// CancelEdit restores original "" value.
	if origin, ch, ok := st.CancelEdit("sa-fix", gen); !ok || !ch || origin != "" || st.Editing() || !st.TakePendingFocusDisplay() {
		t.Fatalf("CancelEdit = (%q, %v, %v)", origin, ch, ok)
	}

	// Host supersede during edit aborts FinishEdit / CancelEdit / ApplyDraftChange.
	st.EnterEdit("old", "sa-", false)
	gen = st.EditorGen()
	st.Draft = "old-edited"
	if _, _, valid := st.ApplyDraftChange("external-a", gen); valid || st.Editing() {
		t.Fatal("superseded ApplyDraftChange should abort")
	}
	st.EnterEdit("external-a", "sa-", false)
	gen = st.EditorGen()
	if _, _, ok := st.FinishEdit("external-a", gen-1, true); ok {
		t.Fatal("stale FinishEdit should abort")
	}
	if final, ch, ok := st.FinishEdit("external", gen, true); ok || ch || final != "external" || st.Editing() {
		t.Fatalf("superseded FinishEdit = (%q, %v, %v, editing=%v)", final, ch, ok, st.Editing())
	}
	st.EnterEdit("external", "sa-", false)
	gen = st.EditorGen()
	if orig, ch, ok := st.CancelEdit("external-b", gen); ok || ch || orig != "external-b" || st.Editing() {
		t.Fatalf("superseded CancelEdit = (%q, %v, %v, editing=%v)", orig, ch, ok, st.Editing())
	}

	// Normal FinishEdit and ResetToAuto.
	st.EnterEdit("external", "sa-", false)
	gen = st.EditorGen()
	st.Draft = "custom-final"
	if final, ch, ok := st.FinishEdit("external", gen, true); !ok || !ch || final != "custom-final" || !st.TakePendingFocusDisplay() {
		t.Fatalf("FinishEdit = (%q, %v, %v)", final, ch, ok)
	}
	if !st.ResetToAuto("custom-final") || !st.TakePendingFocusDisplay() || st.Draft != "" {
		t.Fatal("ResetToAuto failed")
	}
	if st.ResetToAuto("") {
		t.Fatal("ResetToAuto on empty should report changed=false")
	}

	// Unavailable retires active editing.
	st.EnterEdit("", "sa-", false)
	st.SyncHost("", true)
	if st.Editing() || st.Draft != "" {
		t.Fatalf("unavailable SyncHost did not retire: editing=%v draft=%q", st.Editing(), st.Draft)
	}
}

func TestFloatGeometryAndNotchPath(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	// Trailing layout all 4 cases + non-finite guard + overflow clamp.
	lBoth := ComputeFloatTrailingLayout(36, 16, 8, true, true)
	if !lBoth.HasTrailing || lBoth.RevealSide != 28 || lBoth.Gap != 8 || lBoth.TotalEndInset != 66 {
		t.Fatalf("trailing both = %+v", lBoth)
	}
	lEnd := ComputeFloatTrailingLayout(36, 16, 8, true, false)
	if !lEnd.HasTrailing || lEnd.TotalEndInset != 36 {
		t.Fatalf("trailing end = %+v", lEnd)
	}
	lRev := ComputeFloatTrailingLayout(36, 16, 8, false, true)
	if !lRev.HasTrailing || lRev.TotalEndInset != 42 {
		t.Fatalf("trailing reveal = %+v", lRev)
	}
	lNone := ComputeFloatTrailingLayout(nan, inf, -5, false, false)
	if lNone.HasTrailing || lNone.RevealSide != 0 || lNone.TotalEndInset != FloatHorizontalPad {
		t.Fatalf("trailing none/nan = %+v", lNone)
	}
	for _, tc := range []struct{ end, rev bool }{{true, true}, {true, false}, {false, true}} {
		ov := ComputeFloatTrailingLayout(math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, tc.end, tc.rev)
		if !kernelbase.IsFinite32(ov.TotalEndInset) {
			t.Fatalf("overflow trailing (%v,%v) not finite: %+v", tc.end, tc.rev, ov)
		}
	}

	// Inside metrics.
	if m := FloatInsideMetrics(FloatSizeSmall); m.Height != 46 || m.LabelOffsetY != -10.5 {
		t.Fatalf("small inside metrics = %+v", m)
	}
	if m := FloatInsideMetrics(FloatSizeDefault); m.Height != 52 || m.LabelOffsetY != -12 {
		t.Fatalf("default inside metrics = %+v", m)
	}
	if m := FloatInsideMetrics(FloatSizeLarge); m.Height != 58 || m.LabelOffsetY != -13.5 {
		t.Fatalf("large inside metrics = %+v", m)
	}

	// Notch offset Y.
	if y := FloatNotchOffsetY(36, 1, false, false); y != -17.5 {
		t.Fatalf("notch offset medium outlined = %v, want -17.5", y)
	}
	if y := FloatNotchOffsetY(28, 1, true, true); y != -15 {
		t.Fatalf("notch offset small underlined = %v, want -15", y)
	}

	// Placeholder alpha & label transforms.
	if show, a := FloatPlaceholderAlpha(0, false); !show || a != 1 {
		t.Fatalf("no label placeholder = (%v, %v)", show, a)
	}
	if show, a := FloatPlaceholderAlpha(0.5, true); show || a != 0 {
		t.Fatalf("p=0.5 placeholder = (%v, %v)", show, a)
	}
	if show, a := FloatPlaceholderAlpha(0.75, true); !show || math.Abs(float64(a-0.5)) > 1e-5 {
		t.Fatalf("p=0.75 placeholder = (%v, %v)", show, a)
	}
	if show, a := FloatPlaceholderAlpha(1, true); !show || a != 1 {
		t.Fatalf("p=1 placeholder = (%v, %v)", show, a)
	}
	trIn := ComputeFloatInsideLabelTransform(1, -12, true)
	if trIn.OriginX != 1 || trIn.OffsetY != -12 || math.Abs(float64(trIn.Scale-0.85)) > 1e-5 {
		t.Fatalf("inside transform = %+v", trIn)
	}
	trNotch := ComputeFloatNotchLabelTransform(0, -17.5, 13, 13, 37, 13, true)
	if trNotch.OriginX != 1 || trNotch.TranslateX != -24 || trNotch.Scale != 1 {
		t.Fatalf("notch transform = %+v", trNotch)
	}
	trNegEnd := ComputeFloatNotchLabelTransform(0, -17.5, 50, 10, 0, 0, false)
	if trNegEnd.CurrentEnd != 10 {
		t.Fatalf("negative curEnd fallback = %+v", trNegEnd)
	}
	if _, _, ok := (FloatNotchSpec{RaisedStart: 150, RaisedEnd: 150, Open: 1}).GapBounds(Rect{W: 200, H: 36}, 40); ok {
		t.Fatal("negative boxW should return ok=false")
	}
	if _, _, ok := (FloatNotchSpec{RaisedStart: 10, RaisedEnd: 10, Open: 1e-38}).GapBounds(Rect{X: 1e6, W: 200, H: 36}, 40); ok {
		t.Fatal("collapsed float32 ULP gap should return ok=false")
	}
	if fgOv := ComputeFloatFocusRingGeometry(Rect{X: math.MaxFloat32, Y: 0, W: math.MaxFloat32, H: 36}, 8, math.MaxFloat32/2, 2); fgOv != (FloatFocusRingGeometry{}) {
		t.Fatalf("overflow focus ring geom = %+v", fgOv)
	}

	// Notch open ramp & GapBounds LTR/RTL symmetry.
	if FloatNotchOpen(0.35) != 0 || FloatNotchOpen(nan) != 0 || FloatNotchOpen(1) != 1 {
		t.Fatal("FloatNotchOpen boundary failed")
	}
	r := Rect{X: 10, Y: 20, W: 200, H: 36}
	specLTR := FloatNotchSpec{RaisedStart: 13, RaisedEnd: 13, Radius: 8, Open: 1, RTL: false}
	specRTL := FloatNotchSpec{RaisedStart: 13, RaisedEnd: 13, Radius: 8, Open: 1, RTL: true}
	ls, le, okL := specLTR.GapBounds(r, 60)
	rs, re, okR := specRTL.GapBounds(r, 60)
	if !okL || !okR || ls >= le || rs >= re {
		t.Fatalf("GapBounds LTR=(%v,%v,%v) RTL=(%v,%v,%v)", ls, le, okL, rs, re, okR)
	}
	if math.Abs(float64(rs-(2*r.X+r.W-le))) > 1e-4 || math.Abs(float64(re-(2*r.X+r.W-ls))) > 1e-4 {
		t.Fatalf("LTR/RTL gap symmetry mismatch: LTR=[%v,%v] RTL=[%v,%v]", ls, le, rs, re)
	}
	if _, _, ok := specLTR.GapBounds(r, 0); ok {
		t.Fatal("zero label width should not notch")
	}
	if _, _, ok := (FloatNotchSpec{Open: 1, Radius: 100}).GapBounds(r, 60); ok {
		t.Fatal("over-large radius collapsing gap should return ok=false")
	}

	// Focus ring geometry and notched rounded rect paths.
	fg := ComputeFloatFocusRingGeometry(r, 8, 2, 2)
	if fg.OuterRect != (Rect{X: 6, Y: 16, W: 208, H: 44}) || fg.RingRadius != 12 || fg.HaloRadius != 14 {
		t.Fatalf("focus ring geom = %+v", fg)
	}
	if fgNaN := ComputeFloatFocusRingGeometry(Rect{X: nan, W: 10, H: 10}, 8, 2, 2); fgNaN != (FloatFocusRingGeometry{}) {
		t.Fatalf("NaN focus ring geom = %+v", fgNaN)
	}

	// Sharp corners (cr == 0) => 6 ops.
	sharp, ok := BuildNotchedRectPath(r, 0, 1, 20, 80)
	if !ok || sharp.UseFallback || sharp.Count != 6 || sharp.Ops[0].Kind != PathMoveTo {
		t.Fatalf("sharp path = (%+v, %v)", sharp, ok)
	}
	// Rounded corners with interior gap => 10 ops.
	rounded, ok := BuildNotchedRectPath(r, 8, 1, 30, 90)
	if !ok || rounded.UseFallback || rounded.Count != 10 {
		t.Fatalf("rounded path = (count=%d fallback=%v ok=%v)", rounded.Count, rounded.UseFallback, ok)
	}
	// Collapsed gap => UseFallback=true.
	collapsed, ok := BuildNotchedRectPath(r, 8, 1, 50, 50)
	if !ok || !collapsed.UseFallback {
		t.Fatalf("collapsed gap = (%+v, %v)", collapsed, ok)
	}
	// Degenerate / non-finite rect => ok=false.
	if _, ok := BuildNotchedRectPath(Rect{W: 0, H: 10}, 4, 1, 1, 5); ok {
		t.Fatal("zero width rect must return ok=false")
	}
	if _, ok := BuildNotchedRectPath(Rect{X: nan, W: 100, H: 30}, 4, 1, 10, 50); ok {
		t.Fatal("NaN rect must return ok=false")
	}
}

func TestFloatBitPatternGoldens(t *testing.T) {
	checkBits := func(name string, got, want float32) {
		t.Helper()
		if math.Float32bits(got) != math.Float32bits(want) {
			t.Fatalf("%s = %.9g (0x%08x), want %.9g (0x%08x)", name, got, math.Float32bits(got), want, math.Float32bits(want))
		}
	}

	// Partial open (0.7) LTR and RTL exact float32 rounding parity.
	open := float32(0.7)
	baseR := Rect{X: 0, Y: 0, W: 200, H: 36}
	renderedW := float32(7) * float32(0.85) // 5.9500003
	// LTR baseline float32 expression:
	ltrFS := float32(0) + float32(13) - float32(4)
	ltrFE := float32(0) + float32(13) + renderedW + float32(4)
	ltrMid := (ltrFS + ltrFE) * float32(0.5)
	ltrHalf := (ltrFE - ltrFS) * float32(0.5) * open
	wantLS, wantLE := ltrMid-ltrHalf, ltrMid+ltrHalf
	gotLS, gotLE, okL := (FloatNotchSpec{RaisedStart: 13, RaisedEnd: 13, Radius: 0, Open: open, RTL: false}).GapBounds(baseR, 7)
	if !okL {
		t.Fatal("LTR partial open returned ok=false")
	}
	checkBits("LTR partial open start", gotLS, wantLS)
	checkBits("LTR partial open end", gotLE, wantLE)

	// RTL baseline float32 expression:
	rtlFE := float32(0) + float32(200) - float32(13) + float32(4)
	rtlFS := float32(0) + float32(200) - float32(13) - renderedW - float32(4)
	rtlMid := (rtlFS + rtlFE) * float32(0.5)
	rtlHalf := (rtlFE - rtlFS) * float32(0.5) * open
	wantRS, wantRE := rtlMid-rtlHalf, rtlMid+rtlHalf
	gotRS, gotRE, okR := (FloatNotchSpec{RaisedStart: 13, RaisedEnd: 13, Radius: 0, Open: open, RTL: true}).GapBounds(baseR, 7)
	if !okR {
		t.Fatal("RTL partial open returned ok=false")
	}
	checkBits("RTL partial open start", gotRS, wantRS)
	checkBits("RTL partial open end", gotRE, wantRE)

	// Large coordinate ULP edge case: X=999999, W=200, radius=0.02, raisedStart=0, open=1, laidW=64.
	largeR := Rect{X: 999999, Y: 20, W: 200, H: 36}
	gotBigS, gotBigE, okBig := (FloatNotchSpec{RaisedStart: 0, RaisedEnd: 0, Radius: float32(0.02), Open: 1}).GapBounds(largeR, 64)
	if !okBig {
		t.Fatal("large coordinate GapBounds returned ok=false")
	}
	wantBigMinX := largeR.X + float32(0.02) + float32(1) // rounds to 1000000 in float32
	checkBits("large coordinate start", gotBigS, wantBigMinX)
	if !(gotBigE > gotBigS) {
		t.Fatalf("large coordinate gap inverted: [%v, %v]", gotBigS, gotBigE)
	}

	// Half-pixel rounded-rect path golden (exact float32 bits for all 10 ops including cubic control points).
	hpR := Rect{X: 10.5, Y: 20.5, W: 180.5, H: 36}
	hpRadius, hpWidth := float32(8), float32(1)
	hpGapS, hpGapE := float32(30.25), float32(90.75)
	hpPath, okHP := BuildNotchedRectPath(hpR, hpRadius, hpWidth, hpGapS, hpGapE)
	if !okHP || hpPath.UseFallback || hpPath.Count != 10 {
		t.Fatalf("half-pixel rounded path = (%+v, %v)", hpPath, okHP)
	}
	half := hpWidth * float32(0.5)
	x0, y0 := hpR.X+half, hpR.Y+half
	x1, y1 := hpR.X+hpR.W-half, hpR.Y+hpR.H-half
	cr := hpRadius - half
	k := cr * float32(0.55228475)
	wantOps := [10]PathOp{
		{Kind: PathMoveTo, X: hpGapE, Y: y0},
		{Kind: PathLineTo, X: x1 - cr, Y: y0},
		{Kind: PathCubeTo, X1: x1 - cr + k, Y1: y0, X2: x1, Y2: y0 + cr - k, X: x1, Y: y0 + cr},
		{Kind: PathLineTo, X: x1, Y: y1 - cr},
		{Kind: PathCubeTo, X1: x1, Y1: y1 - cr + k, X2: x1 - cr + k, Y2: y1, X: x1 - cr, Y: y1},
		{Kind: PathLineTo, X: x0 + cr, Y: y1},
		{Kind: PathCubeTo, X1: x0 + cr - k, Y1: y1, X2: x0, Y2: y1 - cr + k, X: x0, Y: y1 - cr},
		{Kind: PathLineTo, X: x0, Y: y0 + cr},
		{Kind: PathCubeTo, X1: x0, Y1: y0 + cr - k, X2: x0 + cr - k, Y2: y0, X: x0 + cr, Y: y0},
		{Kind: PathLineTo, X: hpGapS, Y: y0},
	}
	for i := range 10 {
		g, w := hpPath.Ops[i], wantOps[i]
		if g.Kind != w.Kind {
			t.Fatalf("op[%d] kind=%v want %v", i, g.Kind, w.Kind)
		}
		checkBits("op.X", g.X, w.X)
		checkBits("op.Y", g.Y, w.Y)
		checkBits("op.X1", g.X1, w.X1)
		checkBits("op.Y1", g.Y1, w.Y1)
		checkBits("op.X2", g.X2, w.X2)
		checkBits("op.Y2", g.Y2, w.Y2)
	}

	// Zero-radius golden (6 ops).
	zrPath, okZR := BuildNotchedRectPath(hpR, 0, hpWidth, hpGapS, hpGapE)
	if !okZR || zrPath.UseFallback || zrPath.Count != 6 {
		t.Fatalf("zero-radius path = (%+v, %v)", zrPath, okZR)
	}
	checkBits("zero-radius start X", zrPath.Ops[0].X, hpGapE)
	checkBits("zero-radius end X", zrPath.Ops[5].X, hpGapS)

	// Narrow gap spanning exact top straight [x0+cr, x1-cr] omits both shoulder LineTos (8 ops).
	narrowPath, okN := BuildNotchedRectPath(hpR, hpRadius, hpWidth, x0+cr, x1-cr)
	if !okN || narrowPath.UseFallback || narrowPath.Count != 8 {
		t.Fatalf("narrow-gap exact-shoulder path = (count=%d fallback=%v ok=%v)", narrowPath.Count, narrowPath.UseFallback, okN)
	}
	if narrowPath.Ops[1].Kind != PathCubeTo || narrowPath.Ops[7].Kind != PathCubeTo {
		t.Fatalf("narrow-gap path should omit shoulder LineTos: %+v", narrowPath.Ops[:narrowPath.Count])
	}
}

func TestCodeAndFloatHotPathsZeroAllocs(t *testing.T) {
	cells := []string{"1", "2", "3", "4", "5", "6"}
	r := Rect{X: 10, Y: 20, W: 200, H: 36}
	spec := FloatNotchSpec{RaisedStart: 13, RaisedEnd: 13, Radius: 8, Open: 1}

	checkZero := func(name string, fn func()) {
		t.Helper()
		allocs := testing.AllocsPerRun(100, fn)
		if allocs != 0 {
			t.Errorf("%s allocated %.1f allocs/op, want 0", name, allocs)
		}
	}

	checkZero("CodeComplete(full)", func() {
		sinkCodeComplete = CodeComplete(cells)
	})
	if !sinkCodeComplete {
		t.Fatal("CodeComplete(full) sink should be true")
	}
	cells[5] = ""
	checkZero("CodeComplete(hole)", func() {
		sinkCodeComplete = CodeComplete(cells)
	})
	if sinkCodeComplete {
		t.Fatal("CodeComplete(hole) sink should be false")
	}
	cells[5] = "6"

	checkZero("DistributeCode", func() {
		sinkCodeTarget, sinkCodeResel = DistributeCode(cells, "4829", 0, 0)
	})
	if sinkCodeTarget != 4 || sinkCodeResel || cells[0] != "4" || cells[3] != "9" {
		t.Fatalf("DistributeCode sink = (%d, %v, cells=%q)", sinkCodeTarget, sinkCodeResel, cells)
	}

	checkZero("EvaluateCodeTextKey", func() {
		sinkCodeKeyRes = EvaluateCodeTextKey(cells, 2, CodeKeyNext, false, false, false)
	})
	if !sinkCodeKeyRes.Consumed || sinkCodeKeyRes.FocusTarget != 3 {
		t.Fatalf("EvaluateCodeTextKey sink = %+v", sinkCodeKeyRes)
	}

	checkZero("ApplyCodeCellChange(single ASCII)", func() {
		cells[0] = "a"
		sinkCodeChgRes = ApplyCodeCellChange(cells, 0, "", CodeOptions{Uppercase: true}, true, 0)
	})
	if cells[0] != "A" || sinkCodeChgRes.FocusTarget != 1 || sinkCodeChgRes.Distributed {
		t.Fatalf("ApplyCodeCellChange sink = (%+v, cell0=%q)", sinkCodeChgRes, cells[0])
	}

	checkZero("FloatNotchSpec.GapBounds", func() {
		sinkF32A, sinkF32B, sinkGapOK = spec.GapBounds(r, 64)
	})
	if !sinkGapOK || !(sinkF32B > sinkF32A) {
		t.Fatalf("GapBounds sink = (%v, %v, %v)", sinkF32A, sinkF32B, sinkGapOK)
	}
	prevEnd := sinkF32B
	checkZero("FloatNotchSpec.GapBounds(wider)", func() {
		sinkF32A, sinkF32B, sinkGapOK = spec.GapBounds(r, 96)
	})
	if !sinkGapOK || !(sinkF32B > prevEnd) {
		t.Fatalf("wider GapBounds sink did not grow: prev=%v got=%v", prevEnd, sinkF32B)
	}

	checkZero("ComputeFloatFocusRingGeometry", func() {
		sinkFocusGeom = ComputeFloatFocusRingGeometry(r, 8, 2, 2)
	})
	if sinkFocusGeom.RingRadius != 12 || sinkFocusGeom.OuterRect.W != 208 {
		t.Fatalf("FocusRingGeometry sink = %+v", sinkFocusGeom)
	}

	checkZero("BuildNotchedRectPath", func() {
		sinkNotchPath, sinkNotchOK = BuildNotchedRectPath(r, 8, 1, 25, 95)
	})
	if !sinkNotchOK || sinkNotchPath.UseFallback || sinkNotchPath.Count != 10 {
		t.Fatalf("BuildNotchedRectPath sink = (%+v, %v)", sinkNotchPath, sinkNotchOK)
	}
}

func TestCodeFinalCellEditModes(t *testing.T) {
	for _, tc := range []struct {
		mode      CodeEditMode
		raw, want string
	}{
		{CodeEditAuto, "7123", "4821"},
		{CodeEditAuto, "1237", "4821"},
		{CodeEditReplace, "7123", "7123"},
		{CodeEditReplace, "1237 ", "1237"},
		{CodeEditPrepend, "123 7", "4821"},
		{CodeEditPrepend, "71237", "7123"},
		{CodeEditPrepend, "71234567", "7123"},
		{CodeEditReplace, "71234567", "7123"},
		{CodeEditAuto, "71234567", "1234"},
	} {
		cells := []string{"4", "8", "2", tc.raw}
		result := ApplyCodeCellChange(cells, 3, "7", CodeOptions{}, true, tc.mode)
		if got := strings.Join(cells, ""); got != tc.want || !result.Distributed || !result.Reselect || result.FocusTarget != 3 {
			t.Errorf("mode %v raw %q got %q %+v, want %q with last slot selected", tc.mode, tc.raw, got, result, tc.want)
		}
	}
}
