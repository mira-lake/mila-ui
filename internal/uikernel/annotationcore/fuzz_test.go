package annotationcore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzDocumentAndQuote(f *testing.F) {
	f.Add("doc", "v1", "Same text.", "中文 e\u0301 👩‍💻\r\n", 0, 4, 0, 12, false)
	f.Add("doc", "v2", "\xffinvalid", "valid", -1, 10, 1, 2, true)
	f.Add("", "v1", "   \t\n", "  ", 0, 2, 0, 1, false)
	f.Add("id", "rev", "A", "", 0, 1, 1, 0, false)

	f.Fuzz(func(t *testing.T, id, rev, s1, s2 string, startOff, endOff, startP, endP int, hasObj bool) {
		h0 := startP & 7
		h2 := endP & 7
		specs := []ParagraphSpec{
			{ID: "p0", Heading: h0, Spans: []SpanSpec{{Text: s1, HasObject: hasObj}, {Text: ""}}},
			{ID: "p1", Heading: 0, Spans: nil},
			{ID: "p2", Heading: h2, Spans: []SpanSpec{{Text: s2}}},
		}
		valid := id != "" && rev != "" &&
			h0 <= maxHeading && h2 <= maxHeading &&
			!hasObj &&
			utf8.ValidString(s1) && utf8.ValidString(s2) &&
			len(s1) <= maxDocumentBytes && len(s2) <= maxDocumentBytes-len(s1)
		doc, err := NewDocument(id, rev, specs)
		if err != nil {
			if valid {
				t.Fatalf("NewDocument spuriously rejected valid input (id=%q rev=%q h0=%d h2=%d bytes=%d): %v", id, rev, h0, h2, len(s1)+len(s2), err)
			}
			return
		}
		if !valid {
			t.Fatalf("NewDocument accepted invalid input (id=%q rev=%q h0=%d h2=%d hasObj=%v bytes=%d)", id, rev, h0, h2, hasObj, len(s1)+len(s2))
		}
		if !doc.Same(doc) {
			t.Fatal("Document.Same not reflexive")
		}
		// Formatting-only split must preserve Same().
		resplit, err := NewDocument(id, rev, []ParagraphSpec{
			{ID: "p0", Heading: 0, Spans: []SpanSpec{{Text: s1}}},
			{ID: "p1"},
			{ID: "p2", Heading: 0, Spans: []SpanSpec{{Text: s2}}},
		})
		if err != nil || !doc.Same(resplit) || !resplit.Same(doc) {
			t.Fatalf("formatting resplit broke Same: err=%v", err)
		}

		// Reference []rune check for Quote and validateNonBlank equivalence.
		paraIDs := []string{"p0", "p1", "p2", "missing"}
		sp := paraIDs[uint(startP)%uint(len(paraIDs))]
		ep := paraIDs[uint(endP)%uint(len(paraIDs))]
		rng := Range{Start: Position{sp, startOff}, End: Position{ep, endOff}}

		quote, qErr := doc.Quote(rng)
		vErr := doc.validateNonBlank(rng)
		if (qErr == nil) != (vErr == nil) {
			t.Fatalf("Quote err (%v) != validateNonBlank err (%v) for %+v", qErr, vErr, rng)
		}
		if qErr == nil {
			if !utf8.ValidString(quote) || strings.TrimSpace(quote) == "" {
				t.Fatalf("Quote returned invalid or blank string: %q", quote)
			}
			// Compare against naive []rune reference implementation.
			win, ok := doc.bounds(rng)
			if !ok {
				t.Fatalf("Quote succeeded on out-of-bounds range %+v", rng)
			}
			parts := make([]string, 0, win.last-win.first+1)
			for i := win.first; i <= win.last; i++ {
				runes := []rune(doc.paragraphs[i].Text)
				lo, hi := win.paragraph(i, len(runes))
				parts = append(parts, string(runes[lo:hi]))
			}
			want := strings.Join(parts, "\n\n")
			if quote != want {
				t.Fatalf("Quote = %q, reference = %q", quote, want)
			}
		}
	})
}

func FuzzStateRunsAndSelection(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, "Alpha beta", "中文段落 e\u0301 👩‍💻")
	f.Add([]byte{5, 0, 7, 1, 2, 4, 3, 6, 8, 9, 2, 0}, "A", "B")
	f.Add([]byte{}, "Single", "")

	f.Fuzz(func(t *testing.T, ops []byte, textA, textB string) {
		if !utf8.ValidString(textA) {
			textA = "valid-a"
		}
		if !utf8.ValidString(textB) {
			textB = "有效中文"
		}
		if len(textA) > 1024 {
			textA = textA[:1024]
			for !utf8.ValidString(textA) {
				textA = textA[:len(textA)-1]
			}
		}
		if len(textB) > 1024 {
			textB = textB[:1024]
			for !utf8.ValidString(textB) {
				textB = textB[:len(textB)-1]
			}
		}

		// Split textA at a rune boundary to exercise multi-span paragraphs.
		runesA := []rune(textA)
		midA := len(runesA) / 2
		partA1, partA2 := string(runesA[:midA]), string(runesA[midA:])

		docV1, err := NewDocument("doc", "v1", []ParagraphSpec{
			{ID: "p0", Spans: []SpanSpec{{Text: partA1}, {Text: ""}, {Text: partA2}}},
			{ID: "p1", Spans: nil},
			{ID: "p2", Spans: []SpanSpec{{Text: textB}}},
		})
		if err != nil {
			return
		}
		docV1Alt, err := NewDocument("doc", "v1", []ParagraphSpec{
			{ID: "p0", Heading: 2, Spans: []SpanSpec{{Text: textA}}},
			{ID: "p1"},
			{ID: "p2", Spans: []SpanSpec{{Text: textB}}},
		})
		if err != nil {
			return
		}
		docV2, err := NewDocument("doc", "v2", []ParagraphSpec{
			{ID: "p0", Spans: []SpanSpec{{Text: textB}}},
			{ID: "p3", Spans: []SpanSpec{{Text: textA}}},
		})
		if err != nil {
			return
		}

		var s State
		s.Reset(docV1)
		paraIDs := []string{"p0", "p1", "p2", "missing"}
		paraLens := []int{len(runesA), 0, utf8.RuneCountInString(textB), 5}

		makeRange := func(a, b, c, d byte) Range {
			pi := int(a) % len(paraIDs)
			pj := int(b) % len(paraIDs)
			offI := int(c) % (paraLens[pi] + 2)
			offJ := int(d) % (paraLens[pj] + 2)
			return Range{
				Start: Position{Paragraph: paraIDs[pi], Offset: offI},
				End:   Position{Paragraph: paraIDs[pj], Offset: offJ},
			}
		}

		var lastID uint64
		for i := 0; i+4 < len(ops); i += 5 {
			op := ops[i] % 11
			r := makeRange(ops[i+1], ops[i+2], ops[i+3], ops[i+4])
			switch op {
			case 0:
				_ = s.Select(docV1, r)
			case 1:
				if n, err := s.Add(r, "note-"+strconv.Itoa(i)); err == nil {
					if n.ID <= lastID {
						t.Fatalf("non-monotonic note ID %d <= %d", n.ID, lastID)
					}
					lastID = n.ID
				}
			case 2:
				if n, err := s.Collect("draft-" + strconv.Itoa(i)); err == nil {
					if n.ID <= lastID {
						t.Fatalf("non-monotonic collect ID %d <= %d", n.ID, lastID)
					}
					lastID = n.ID
				}
			case 3:
				s.Cancel()
			case 4:
				if recs := s.NoteRecords(); len(recs) > 0 {
					id := recs[int(ops[i+1])%len(recs)].ID
					s.Remove(id)
				}
			case 5:
				if recs := s.NoteRecords(); len(recs) > 0 {
					id := recs[int(ops[i+1])%len(recs)].ID
					s.Update(id, "updated")
					s.ToggleExpanded(id)
					s.BeginEditing(id)
					_ = s.FinishEditing()
				}
			case 6:
				// Formatting-only source swap.
				if !s.SyncDocument(docV1Alt) {
					t.Fatal("formatting swap reported source changed")
				}
			case 7:
				// Rapid revision switch check (does not discard bound notes).
				_ = s.SyncDocument(docV2)
				_ = s.ShouldShowReviewNotice(docV2)
				_ = s.SyncDocument(docV1)
			case 8:
				// Locate & click cycling.
				if recs := s.NoteRecords(); len(recs) > 0 {
					id := recs[int(ops[i+1])%len(recs)].ID
					s.LocateSource(id)
					tok := s.BeginLocationPlacement()
					s.MarkLocationPlaced(tok)
					_ = s.ConsumeLocationIfPlaced(id, true, true)
					ids := make([]uint64, len(recs))
					for k, rec := range recs {
						ids[k] = rec.ID
					}
					if picked := s.PickNoteClick(ids); picked == 0 {
						t.Fatal("PickNoteClick returned 0 with live notes")
					}
				}
			case 9:
				_, _ = s.Feedback(docV1, "msg")
				_, _ = s.Feedback(docV2, "msg")
			case 10:
				s.Reset(docV1)
			}

			// Verify structural invariants on every step.
			doc := s.document
			if doc == nil {
				continue
			}
			recs := s.NoteRecords()
			live := make(map[uint64]int, len(recs))
			for _, rec := range recs {
				live[rec.ID] = rec.runeLen
			}
			for pi := range doc.ParagraphCount() {
				p := doc.Paragraph(pi)
				runs := s.ParagraphRuns(pi)
				var joined strings.Builder
				prevEnd := 0
				for _, run := range runs {
					if run.End <= prevEnd || run.End > p.runeCount {
						t.Fatalf("p%d invalid run.End=%d prev=%d len=%d", pi, run.End, prevEnd, p.runeCount)
					}
					if len(p.spanEnds) > 0 && (run.SpanIndex < 0 || run.SpanIndex >= len(p.spanEnds)) {
						t.Fatalf("p%d out-of-bounds SpanIndex=%d", pi, run.SpanIndex)
					}
					joined.WriteString(run.Text)
					prevRuneLen := -1
					for _, nid := range run.Notes {
						rl, exists := live[nid]
						if !exists {
							t.Fatalf("p%d run references dead note %d", pi, nid)
						}
						if rl < prevRuneLen {
							t.Fatalf("p%d run notes not ordered by runeLen: %v", pi, run.Notes)
						}
						prevRuneLen = rl
					}
					_ = run.Emphasis(s.SelectedID())
					prevEnd = run.End
				}
				if joined.String() != p.Text {
					t.Fatalf("p%d joined runs %q != text %q", pi, joined.String(), p.Text)
				}
				if prevEnd != p.runeCount {
					t.Fatalf("p%d final run.End=%d != runeCount=%d", pi, prevEnd, p.runeCount)
				}
				for _, mIdx := range s.ParagraphMarkers(pi) {
					if mIdx < 0 || mIdx >= len(recs) {
						t.Fatalf("p%d marker index %d out of bounds (len=%d)", pi, mIdx, len(recs))
					}
				}
			}
		}
	})
}

func FuzzAlignRevision(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4}, []byte{0, 5, 2, 1, 6})
	f.Add([]byte{1, 2, 3}, []byte{3, 2, 1})
	f.Add([]byte{0}, []byte{0})

	f.Fuzz(func(t *testing.T, oldData, newData []byte) {
		build := func(rev string, raw []byte) *Document {
			if len(raw) == 0 {
				raw = []byte{0}
			}
			if len(raw) > 40 {
				raw = raw[:40]
			}
			seen := make(map[string]bool, len(raw))
			specs := make([]ParagraphSpec, 0, len(raw))
			for _, b := range raw {
				id := "p-" + strconv.Itoa(int(b%16))
				if seen[id] {
					continue
				}
				seen[id] = true
				text := "txt-" + strconv.Itoa(int(b))
				if b&1 == 1 {
					text += "-中文"
				}
				specs = append(specs, ParagraphSpec{
					ID:      id,
					Heading: int(b % 7),
					Spans:   []SpanSpec{{Text: text}},
				})
			}
			d, err := NewDocument("doc", rev, specs)
			if err != nil {
				t.Fatal(err)
			}
			return d
		}
		oldDoc := build("v1", oldData)
		newDoc := build("v2", newData)

		rows := AlignRevision(oldDoc, newDoc, nil)
		oldSeen := make([]int, oldDoc.ParagraphCount())
		newSeen := make([]int, newDoc.ParagraphCount())
		for _, row := range rows {
			switch row.Kind {
			case DiffUnchanged:
				if row.OldIndex < 0 || row.NewIndex < 0 || row.OldText != row.NewText {
					t.Fatalf("invalid DiffUnchanged row: %+v", row)
				}
				oldSeen[row.OldIndex]++
				newSeen[row.NewIndex]++
			case DiffChanged:
				if row.OldIndex < 0 || row.NewIndex < 0 || row.OldText == row.NewText {
					t.Fatalf("invalid DiffChanged row: %+v", row)
				}
				oldSeen[row.OldIndex]++
				newSeen[row.NewIndex]++
			case DiffAdded:
				if row.OldIndex != -1 || row.NewIndex < 0 {
					t.Fatalf("invalid DiffAdded row: %+v", row)
				}
				newSeen[row.NewIndex]++
			case DiffRemoved:
				if row.NewIndex != -1 || row.OldIndex < 0 {
					t.Fatalf("invalid DiffRemoved row: %+v", row)
				}
				oldSeen[row.OldIndex]++
			default:
				t.Fatalf("unknown kind %v", row.Kind)
			}
		}
		for i, c := range oldSeen {
			if c != 1 {
				t.Fatalf("old paragraph %d seen %d times", i, c)
			}
		}
		for i, c := range newSeen {
			if c != 1 {
				t.Fatalf("new paragraph %d seen %d times", i, c)
			}
		}
		// Scratch reuse must produce identical output.
		reused := AlignRevision(oldDoc, newDoc, make([]DiffRow, 0, len(rows)))
		if !slices.Equal(rows, reused) {
			t.Fatalf("scratch reuse diverged:\n%v\nvs\n%v", rows, reused)
		}
	})
}

func FuzzCommentInput(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
	f.Add([]byte{1, 3, 0, 5, 2, 4, 6, 7, 8, 9})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, stream []byte) {
		var in CommentInput
		frame := in.BeginFrame(true, false)
		for _, b := range stream {
			switch b % 10 {
			case 0:
				frame = in.BeginFrame(b&16 != 0, b&32 != 0)
			case 1:
				frame.RecordCompose("中文")
			case 2:
				frame.RecordCompose("")
			case 3:
				frame.RecordText()
			case 4:
				frame.RecordKeyDown(CommentChord(b % 3))
			case 5:
				_ = frame.TakeShortcut(CommentChord(b % 3))
			case 6:
				frame.PointerDown()
			case 7:
				frame.PointerUp(b&16 != 0)
			case 8:
				_ = frame.AllowClick(b&16 != 0)
			case 9:
				_ = frame.Composing()
			}
		}
		// Losing focus must always drop deferred chords.
		unfocused := in.BeginFrame(false, false)
		if len(in.deferred) != 0 {
			t.Fatalf("unfocused frame retained %d deferred chords", len(in.deferred))
		}
		_ = unfocused.AllowClick(false)
	})
}
