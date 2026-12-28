package messagenavcore

import (
	"math"
	"testing"
	"time"
)

func TestNavigatorSyncClosedSuppressesReturnFocusWhenWindowHidden(t *testing.T) {
	var nav NavigatorState
	open := true
	nav.BeginOpen()
	nav.Dismiss(&open)
	if open || !nav.ReturnFocus {
		t.Fatalf("after Dismiss: open=%v ReturnFocus=%v", open, nav.ReturnFocus)
	}
	if nav.SyncClosed(true, true) {
		t.Fatal("SyncClosed restored focus while window was hidden")
	}
	if nav.ReturnFocus || nav.WasOpen {
		t.Fatalf("SyncClosed on hidden window left stale flags: ReturnFocus=%v WasOpen=%v", nav.ReturnFocus, nav.WasOpen)
	}
	// Consumed ReturnFocus must not leak into a subsequent visible close.
	if nav.SyncClosed(false, false) {
		t.Fatal("consumed ReturnFocus leaked into subsequent visible SyncClosed")
	}
}

func TestStateSetInspectedPreservesEmptyIDAcrossInspect(t *testing.T) {
	entries := testEntries{
		{ID: "", Label: "Root"},
		{ID: "n1", Label: "Next"},
	}
	var s State
	if idx, _ := s.Inspect(&entries, "n1"); idx != 1 || s.Cursor != 1 {
		t.Fatalf("initial Inspect = (idx=%d, cursor=%d), want (1, 1)", idx, s.Cursor)
	}
	s.SetInspected(0, "")
	// Appending an entry must not reset Cursor back to ActiveID ("n1").
	entries = append(entries, Entry{ID: "n2", Label: "Later"})
	if idx, _ := s.Inspect(&entries, "n1"); idx != 1 || s.Cursor != 0 {
		t.Fatalf("Inspect after SetInspected(0, \"\") = (idx=%d, cursor=%d), want (1, 0)", idx, s.Cursor)
	}
	// Reordering entries relocates Cursor to the moved empty-ID entry.
	entries[0], entries[2] = entries[2], entries[0]
	if idx, _ := s.Inspect(&entries, "n1"); idx != 1 || s.Cursor != 2 {
		t.Fatalf("Inspect after moving empty ID = (idx=%d, cursor=%d), want (1, 2)", idx, s.Cursor)
	}
}

func TestPreviewStateMachineEmptyID(t *testing.T) {
	var s State
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	root := Entry{ID: "", Label: "Root"}
	next := Entry{ID: "n1", Label: "Next"}
	entries := testEntries{root, next}
	openDelay := 70 * time.Millisecond
	closeDelay := 80 * time.Millisecond
	warmWindow := 320 * time.Millisecond

	// Cold hover on valid empty ID starts dwell and opens preview.
	d := s.StepPreview(PreviewInput{
		Now:        t0,
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewNone || d.Wait != openDelay {
		t.Fatalf("empty ID cold hover start = %+v, want wait=%v", d, openDelay)
	}
	tOpen := t0.Add(openDelay)
	d = s.StepPreview(PreviewInput{
		Now:        tOpen,
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewHover || d.Entry.ID != "" || !s.PreviewShowing {
		t.Fatalf("empty ID hover open = %+v, showing=%v", d, s.PreviewShowing)
	}

	// Pointer leave preserves leave grace for the empty-ID preview entry.
	tLeave := tOpen.Add(10 * time.Millisecond)
	d = s.StepPreview(PreviewInput{
		Now:        tLeave,
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasGrace:   true,
		GraceEntry: root,
	})
	if d.Mode != PreviewGrace || d.Entry.ID != "" || d.Wait != closeDelay {
		t.Fatalf("empty ID leave grace = %+v, want PreviewGrace wait=%v", d, closeDelay)
	}

	// HandleRailClick on empty ID suppresses hover reopening on the same ID.
	if id, ok := s.HandleRailClick(&entries, "", false); !ok || id != "" {
		t.Fatalf("HandleRailClick empty ID = (%q, %v)", id, ok)
	}
	tClick := tLeave.Add(10 * time.Millisecond)
	d = s.StepPreview(PreviewInput{
		Now:        tClick,
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewNone || d.Wait != 0 {
		t.Fatalf("dismissed empty ID reopened preview: %+v", d)
	}

	// Moving hover to another entry clears the empty-ID dismissal.
	s.NoteHoveredID("n1")
	d = s.StepPreview(PreviewInput{
		Now:        tClick.Add(10 * time.Millisecond),
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: next,
	})
	if d.Mode != PreviewHover || d.Entry.ID != "n1" {
		t.Fatalf("hover after moving off dismissed empty ID = %+v, want n1", d)
	}

	// Dismissing empty ID via DismissActivePreview suppresses "" until leave.
	s.DismissActivePreview("")
	d = s.StepPreview(PreviewInput{
		Now:        tClick.Add(20 * time.Millisecond),
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewNone || d.Wait != 0 {
		t.Fatalf("DismissActivePreview(\"\") did not suppress empty ID: %+v", d)
	}
	s.SyncHoverPresence(false)
	d = s.StepPreview(PreviewInput{
		Now:        tClick.Add(30 * time.Millisecond),
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewHover || d.Entry.ID != "" {
		t.Fatalf("empty ID hover after SyncHoverPresence(false) = %+v, want PreviewHover", d)
	}

	// DismissRailPreview with hasHover=true suppresses empty ID directly,
	// and hasHover=false falls back through empty-ID PreviewEntry and HoveredID.
	s.DismissRailPreview("", true)
	if !s.isDismissed("") || s.isDismissed("n1") {
		t.Fatalf("DismissRailPreview(\"\", true) did not dismiss empty ID")
	}
	s.SyncHoverPresence(false)
	d = s.StepPreview(PreviewInput{
		Now:        tClick.Add(40 * time.Millisecond),
		OpenDelay:  openDelay,
		CloseDelay: closeDelay,
		WarmWindow: warmWindow,
		HasHover:   true,
		HoverEntry: root,
	})
	if d.Mode != PreviewHover || !s.HasPreviewEntry() {
		t.Fatalf("reopen empty ID hover = %+v, HasPreviewEntry=%v", d, s.HasPreviewEntry())
	}
	s.DismissRailPreview("", false)
	if !s.isDismissed("") || s.HasPreviewEntry() {
		t.Fatalf("DismissRailPreview fallback from empty-ID PreviewEntry failed: dismissed=%v hasPreview=%v", s.isDismissed(""), s.HasPreviewEntry())
	}
	s.SyncHoverPresence(false)
	s.DismissRailPreview("", false)
	if !s.isDismissed("") {
		t.Fatal("DismissRailPreview fallback from empty-ID HoveredID failed")
	}
}

func TestComputeTickMetricsGuardsNegativeRowAndCursor(t *testing.T) {
	// Retiring row (rowIndex == -1) while pointer hovers rail must not excite
	// a spurious wave peak or pick up neighbor tones relative to activeIndex=0.
	for _, reduced := range []bool{false, true} {
		m := ComputeTickMetrics(-1, 0, -1, KindTurn, false, false, true, false, reduced, 0, 12)
		if m.ActiveWave || m.Glow != 0 || m.TargetW != m.BaseW {
			t.Errorf("reduced=%v negative row hover excited wave: %+v", reduced, m)
		}
		if m.RestTone != TickToneQuiet || m.BaseW != 4 {
			t.Errorf("reduced=%v negative row got neighbor tone: %+v", reduced, m)
		}
	}
	if m := ComputeTickMetrics(-1, 1, -1, KindTurn, false, false, false, false, false, 0, 12); m.RestTone != TickToneQuiet {
		t.Errorf("negative row with activeIndex=1 got %v, want TickToneQuiet", m.RestTone)
	}
	// Keyboard mode with no valid cursor (cursor == -1) must not excite row 0.
	if m := ComputeTickMetrics(0, 5, -1, KindTurn, false, false, false, true, false, 0, 12); m.ActiveWave || m.Glow != 0 || m.TargetW != m.BaseW {
		t.Errorf("keyboard with negative cursor excited row 0: %+v", m)
	}
	// Both rowIndex and cursor negative must not produce distance=0 glow.
	if m := ComputeTickMetrics(-1, 0, -1, KindTurn, false, false, false, true, true, 0, 12); m.ActiveWave || m.Glow != 0 || m.RestTone != TickToneQuiet {
		t.Errorf("negative row and cursor in keyboard mode: %+v", m)
	}
}

func TestPreviewGeometryClampsWidthAndExtremeEdge(t *testing.T) {
	// First-frame unmeasured anchor (0, 0) in a narrow window must stay within
	// usable inner width winW - 2*edge (76) and fall back from attachBeside.
	if w, h, beside := PreviewGeometry(100, 300, 0, 0, 12, 8); beside || w > 76 || h != 276 {
		t.Fatalf("unmeasured narrow PreviewGeometry = (w=%v, h=%v, beside=%v), want beside=false w<=76 h=276", w, h, beside)
	}
	// Offscreen rail scrolled left or right must still clamp width to winW - 2*edge (66).
	if w, h, beside := PreviewGeometry(90, 300, -100, 36, 12, 8); beside || w > 66 || h != 276 {
		t.Fatalf("left-scrolled narrow PreviewGeometry = (w=%v, h=%v, beside=%v), want beside=false w<=66 h=276", w, h, beside)
	}
	if w, h, beside := PreviewGeometry(90, 300, 200, 36, 12, 8); beside || w > 66 || h != 276 {
		t.Fatalf("right-scrolled narrow PreviewGeometry = (w=%v, h=%v, beside=%v), want beside=false w<=66 h=276", w, h, beside)
	}
	// Negative extreme edge or huge offscreen anchor must never overflow to +Inf or NaN.
	for _, tc := range []struct {
		name                                  string
		winW, winH, anchorX, anchorW, edge, g float32
	}{
		{"negative-max-edge", math.MaxFloat32, math.MaxFloat32, 10, 36, -math.MaxFloat32, 8},
		{"positive-max-edge", math.MaxFloat32, math.MaxFloat32, 10, 36, math.MaxFloat32, 8},
		{"negative-max-anchorX", math.MaxFloat32, 400, -math.MaxFloat32, 0, 12, 8},
		{"negative-anchorW", 100, 300, 10, -200, 12, 8},
	} {
		w, h, _ := PreviewGeometry(tc.winW, tc.winH, tc.anchorX, tc.anchorW, tc.edge, tc.g)
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w < 1 {
			t.Errorf("%s: invalid width=%v", tc.name, w)
		}
		if math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) || h < 1 {
			t.Errorf("%s: invalid maxHeight=%v", tc.name, h)
		}
	}
}

func TestExcerptHighlightSpansFitClampsWindow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		text   string
		query  string
		winVal int
		want   string
	}{
		{"negative", "hello world", "world", -1, ""},
		{"min-int", "hello world", "world", math.MinInt, ""},
		{"negative-with-ellipsis", "0123456789012345 world", "world", -5, "…"},
		{"oversized", "hello world", "world", 999, "hello world"},
		{"max-int", "hello world", "world", math.MaxInt, "hello world"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			disp, spans := ExcerptHighlightSpansFit(tc.text, tc.query, nil, nil, func(string) int { return tc.winVal })
			if disp != tc.want {
				t.Fatalf("display = %q, want %q", disp, tc.want)
			}
			cursor := 0
			for _, sp := range spans {
				if sp.Start != cursor || sp.End <= sp.Start || sp.End > len(disp) {
					t.Fatalf("invalid span %+v for display %q", sp, disp)
				}
				cursor = sp.End
			}
			if cursor != len(disp) {
				t.Fatalf("spans ended at %d != len(%q)=%d", cursor, disp, len(disp))
			}
		})
	}
}
