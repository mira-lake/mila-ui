package messagenavcore

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

func oracleFoldString(s string) string {
	var b strings.Builder
	for _, r := range s {
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func oracleQueryRound(query string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimPrefix(query, "#"))
	return n, err == nil && n > 0
}

func FuzzUnicodeExcerptAndHighlightSpans(f *testing.F) {
	f.Add("İİİİİİİİİİ/İnput", "input")
	f.Add("中文 İSTANBUL Kelvin", "istanbul K")
	f.Add("Maße ÉTUDE", "étude")
	f.Add("", "abc")
	f.Add("\xff\xfehello\xff", "hello")
	f.Add("aaaaaaaaaab", "aaaaab")

	f.Fuzz(func(t *testing.T, text, query string) {
		var scratch TextScratch
		foldedQuery := oracleFoldString(query)
		foldedText := oracleFoldString(text)

		// Verify HighlightSpans invariants and independent match semantics.
		spSc := HighlightSpans(text, query, &scratch)
		spNo := HighlightSpans(text, query, nil)
		if !slices.Equal(spSc, spNo) {
			t.Fatalf("HighlightSpans scratch vs nil mismatch for text=%q query=%q", text, query)
		}
		if text == "" {
			if len(spSc) != 0 {
				t.Fatalf("non-empty spans for empty text: %+v", spSc)
			}
		} else {
			cursor := 0
			matchedAny := false
			valid := utf8.ValidString(text)
			for i, sp := range spSc {
				if sp.Start != cursor || sp.End <= sp.Start || sp.End > len(text) {
					t.Fatalf("invalid span[%d]=%+v for len=%d", i, sp, len(text))
				}
				if valid && !utf8.ValidString(text[sp.Start:sp.End]) {
					t.Fatalf("span[%d]=%+v broke valid UTF-8", i, sp)
				}
				segFolded := oracleFoldString(text[sp.Start:sp.End])
				if sp.Matched {
					matchedAny = true
					if segFolded != foldedQuery {
						t.Fatalf("matched span %q folded to %q != %q", text[sp.Start:sp.End], segFolded, foldedQuery)
					}
				} else if foldedQuery != "" && strings.Contains(segFolded, foldedQuery) {
					t.Fatalf("unmatched span %q still contains folded query %q", text[sp.Start:sp.End], foldedQuery)
				}
				cursor = sp.End
			}
			if cursor != len(text) {
				t.Fatalf("spans ended at %d != len=%d", cursor, len(text))
			}
			wantMatch := foldedQuery != "" && strings.Contains(foldedText, foldedQuery)
			if matchedAny != wantMatch {
				t.Fatalf("matchedAny=%v != wantMatch=%v for text=%q query=%q", matchedAny, wantMatch, text, query)
			}
		}

		// Verify ExcerptHighlightSpans invariants and independent excerpt semantics.
		dispSc, exSpSc := ExcerptHighlightSpans(text, query, &scratch)
		dispNo, exSpNo := ExcerptHighlightSpans(text, query, nil)
		if dispSc != dispNo || !slices.Equal(exSpSc, exSpNo) {
			t.Fatalf("ExcerptHighlightSpans scratch vs nil mismatch")
		}
		if dispSc != text {
			suffix, ok := strings.CutPrefix(dispSc, "…")
			if !ok || !strings.HasSuffix(text, suffix) {
				t.Fatalf("Excerpt(%q, %q) = %q is not ellipsis + suffix", text, query, dispSc)
			}
		}
		if dispSc != "" {
			cursor := 0
			valid := utf8.ValidString(dispSc)
			for i, sp := range exSpSc {
				if sp.Start != cursor || sp.End <= sp.Start || sp.End > len(dispSc) {
					t.Fatalf("invalid excerpt span[%d]=%+v for len=%d", i, sp, len(dispSc))
				}
				if valid && !utf8.ValidString(dispSc[sp.Start:sp.End]) {
					t.Fatalf("excerpt span[%d]=%+v broke valid UTF-8", i, sp)
				}
				if sp.Matched && oracleFoldString(dispSc[sp.Start:sp.End]) != foldedQuery {
					t.Fatalf("matched excerpt span %q != query %q", dispSc[sp.Start:sp.End], foldedQuery)
				}
				cursor = sp.End
			}
			if cursor != len(dispSc) {
				t.Fatalf("excerpt spans ended at %d != len=%d", cursor, len(dispSc))
			}
		}
	})
}

func FuzzDirectoryProjectionAndFilterSources(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, "turn", uint8(3))
	f.Add([]byte{0, 128, 64, 32, 16, 8}, "#2", uint8(7))
	f.Add([]byte{4, 5, 6}, "+004", uint8(1))
	f.Add([]byte{}, "", uint8(0))

	f.Fuzz(func(t *testing.T, data []byte, rawQuery string, flags uint8) {
		// Cross-check QueryRound against independent stdlib strconv.Atoi oracle.
		query := normalizeQuery(rawQuery)
		gotRound, gotNumeric := QueryRound(query)
		wantRound, wantNumeric := oracleQueryRound(query)
		if gotNumeric != wantNumeric || (wantNumeric && gotRound != wantRound) {
			t.Fatalf("QueryRound(%q) = (%d, %v), oracle = (%d, %v)", query, gotRound, gotNumeric, wantRound, wantNumeric)
		}

		n := min(len(data), 64)
		entries := make(testEntries, n)
		for i := range n {
			b := data[i]
			kind := KindTurn
			if b&1 != 0 {
				kind = KindChapter
			}
			entries[i] = Entry{
				ID:       "e-" + strconv.Itoa(i),
				Label:    "Turn " + strconv.Itoa(int(b%11)),
				Detail:   "Detail " + strconv.Itoa(int(b)),
				Meta:     "Meta " + strconv.Itoa(int((b/4)%5)),
				Kind:     kind,
				Round:    int(b % 15),
				Reverted: b&2 != 0,
			}
		}

		numbered := flags&1 != 0
		chapters := flags&2 != 0
		includeReverted := flags&4 != 0

		var proj DirectoryProjection
		filtered, maxRound := proj.Apply(&entries, query, numbered, chapters)

		// Compare against independent brute-force oracle using oracleQueryRound.
		var wantIDs []string
		wantMax := 0
		for _, e := range entries {
			if chapters && e.Kind != KindChapter {
				continue
			}
			if numbered && wantNumeric {
				if e.Round != wantRound {
					continue
				}
			} else if query != "" {
				hay := strings.ToLower(e.Label + "\n" + e.Detail + "\n" + e.Meta)
				if !strings.Contains(hay, query) {
					continue
				}
			}
			wantIDs = append(wantIDs, e.ID)
			if numbered || query != "" || chapters {
				wantMax = max(wantMax, e.Round)
			}
		}
		if !filtered {
			if len(wantIDs) != len(entries) {
				t.Fatalf("unfiltered returned when oracle had %d/%d matches", len(wantIDs), len(entries))
			}
		} else {
			gotIDs := projIDs(&proj)
			if !slices.Equal(gotIDs, wantIDs) {
				t.Fatalf("Apply snapshot IDs=%v != oracle=%v", gotIDs, wantIDs)
			}
		}
		if maxRound != wantMax {
			t.Fatalf("Apply maxRound=%d != oracle=%d", maxRound, wantMax)
		}

		// Verify FilterSources against oracle.
		var nav NavigatorState
		srcIdx, srcFilt, indexed := nav.FilterSources(&entries, includeReverted)
		var wantSrc []int
		wantIndexed := 0
		for i, e := range entries {
			if e.Reverted {
				if includeReverted {
					wantSrc = append(wantSrc, i)
				}
				continue
			}
			if e.Kind == KindTurn {
				wantIndexed++
			}
			wantSrc = append(wantSrc, i)
		}
		if indexed != wantIndexed {
			t.Fatalf("FilterSources indexed=%d != want=%d", indexed, wantIndexed)
		}
		if srcFilt {
			if !slices.Equal(srcIdx, wantSrc) {
				t.Fatalf("FilterSources indices=%v != want=%v", srcIdx, wantSrc)
			}
		} else if len(wantSrc) != len(entries) {
			t.Fatalf("FilterSources unfiltered when oracle kept %d/%d", len(wantSrc), len(entries))
		}

		// Verify Inspect remains in bounds.
		var st State
		activeID := ""
		if len(entries) > 0 {
			activeID = entries[len(entries)/2].ID
		}
		aIdx, _ := st.Inspect(&entries, activeID)
		if aIdx >= len(entries) || aIdx < -1 {
			t.Fatalf("Inspect returned out-of-range active index %d", aIdx)
		}
	})
}

func FuzzPreviewStateMachineAndRailGeometry(f *testing.F) {
	f.Add([]byte{0, 1, 20, 1, 2, 230, 2, 3, 50, 3, 4, 240, 4, 5, 10}, float32(36), float32(12))
	f.Add([]byte{5, 9, 250, 0, 128, 128, 1, 255, 200, 2, 7, 10}, float32(0), float32(-5))

	f.Fuzz(func(t *testing.T, ops []byte, winW, pitch float32) {
		var s State
		entries := testEntries{
			{ID: "a", Label: "A", Kind: KindTurn},
			{ID: "b", Label: "B", Kind: KindChapter},
			{ID: "c", Label: "C", Kind: KindTurn},
		}
		now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

		// Consume (op, flags, signedDeltaMs) triples so clocks can step forward
		// OR jump backward non-monotonically.
		for i := 0; i+2 < len(ops) && i < 240; i += 3 {
			op := ops[i]
			flags := ops[i+1]
			deltaMs := time.Duration(int8(ops[i+2])) * time.Millisecond
			now = now.Add(deltaMs)
			e := entries[int(flags)%len(entries)]
			switch op % 7 {
			case 0, 1, 2:
				dec := s.StepPreview(PreviewInput{
					Now:            now,
					OpenDelay:      70 * time.Millisecond,
					CloseDelay:     80 * time.Millisecond,
					WarmWindow:     320 * time.Millisecond,
					Suppress:       flags&1 != 0,
					KeyboardActive: flags&2 != 0,
					HasKB:          flags&4 != 0,
					KBEntry:        e,
					HasHover:       flags&8 != 0,
					HoverEntry:     e,
					HasGrace:       flags&16 != 0,
					GraceEntry:     e,
				})
				if dec.Wait < 0 {
					t.Fatalf("negative preview wait under non-monotonic clock: %v", dec.Wait)
				}
				if (dec.Mode != PreviewNone) != s.PreviewShowing {
					t.Fatalf("PreviewShowing=%v disagreed with Mode=%v", s.PreviewShowing, dec.Mode)
				}
			case 3:
				s.DismissRailPreview(e.ID, flags&32 != 0)
			case 4:
				s.DismissActivePreview(e.ID)
			case 5:
				s.HandleRailClick(&entries, e.ID, flags&1 != 0)
			case 6:
				s.ResetPreview()
			}
		}

		// Geometry helpers must never emit NaN/Inf.
		m := ComputeTickMetrics(1, 0, 1, KindChapter, false, false, true, false, false, winW, pitch)
		x, y, w, h := TickDrawRect(0, 0, winW, pitch, m.BaseW, m.TargetW, m.TargetH, 8, false)
		mx, my, mw, mh := ActiveMarkerRect(0, 0, winW, pitch, true)
		fit := FitRailHeight(winW, winW, pitch)
		pw, ph, _ := PreviewGeometry(winW, pitch, 10, 36, 12, 8)
		for _, v := range []float32{m.BaseW, m.TargetW, m.BaseH, m.TargetH, m.Glow, x, y, w, h, pw, ph, mx, my, mw, mh, fit} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("non-finite geometry output: %v", v)
			}
		}
	})
}
