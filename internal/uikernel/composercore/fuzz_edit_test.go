package composercore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzTriggerParsingAndCompletion(f *testing.F) {
	f.Add("hello @src/main.go world", 12, uint8(0))
	f.Add("   /plan fix bug", 5, uint8(1))
	f.Add("check #m:gpt:high and $review", 17, uint8(2))
	f.Add("路径 @f:C:/work/测试🚀.go 结束", 18, uint8(3))
	f.Add("中文（#s:会话 名称）", 10, uint8(4))
	f.Add("bad\xff\xfe@test\x80ing", 10, uint8(5))
	f.Add("  //comment not command", 6, uint8(6))
	f.Add("# heading not entity", 4, uint8(7))
	f.Add("\ufffdquery tail", 6, uint8(33))
	f.Add("hello @abc", 8, uint8(4))
	f.Add("hello @abcdefg", 8, uint8(68))
	f.Add("", 0, uint8(0))

	f.Fuzz(func(t *testing.T, text string, caretRune int, flags uint8) {
		if len(text) > 512 {
			text = text[:512]
		}
		var p *Parser
		if flags&1 != 0 || flags&32 != 0 {
			var extras []TriggerSpec
			if flags&1 != 0 {
				extras = append(extras, TriggerSpec{Kind: TriggerKind("custom"), Rune: '!', AllowSpaceInQuery: flags&2 != 0})
			}
			if flags&32 != 0 {
				extras = append(extras, TriggerSpec{Kind: TriggerKind("repl"), Rune: utf8.RuneError})
			}
			p = NewParser(ParserConfig{ExtraTriggers: extras})
		}

		// Build a mix of before-caret, after-caret (both touching caret and
		// shifted forward to a later rune boundary so ReplaceByteEnd clipping
		// after scanning forward is exercised), and invalid refs.
		var refs []TrackedRef
		forwardLimit := len(text)
		if len(text) >= 4 && flags&4 != 0 {
			caretByte, _ := runeToByteOffset(text, max(0, caretRune))
			// Keep r-before strictly before any space preceding the active trigger
			// so it does not swallow the trigger itself.
			beforeEnd := min(clampToRuneBoundary(text, len(text)/2), caretByte)
			if sp := strings.LastIndexByte(text[:caretByte], ' '); sp > 0 && sp < beforeEnd {
				beforeEnd = sp
			}
			if beforeEnd > 0 && isUTF8Boundary(text, beforeEnd) {
				refs = append(refs, TrackedRef{
					ID:        "r-before",
					Trigger:   TriggerAttachment,
					Token:     text[:beforeEnd],
					ByteStart: 0,
					ByteEnd:   beforeEnd,
				})
			}
			// Place a valid ref at caretByte (touching clip) or starting at the
			// next rune boundary after caretByte (forward-scan clip when flags&64 != 0).
			if caretByte < len(text) {
				afterStart := caretByte
				if flags&64 != 0 {
					_, step := utf8.DecodeRuneInString(text[afterStart:])
					if afterStart+step < len(text) {
						afterStart += step
					}
				}
				for afterStart < len(text) && !isUTF8Boundary(text, afterStart) {
					afterStart++
				}
				if afterStart < len(text) {
					_, sz := utf8.DecodeRuneInString(text[afterStart:])
					afterEnd := min(len(text), afterStart+sz)
					if afterEnd > afterStart && isUTF8Boundary(text, afterStart) && isUTF8Boundary(text, afterEnd) {
						forwardLimit = min(forwardLimit, afterStart)
						refs = append(refs, TrackedRef{
							ID:        "r-after",
							Trigger:   TriggerAttachment,
							Token:     text[afterStart:afterEnd],
							ByteStart: afterStart,
							ByteEnd:   afterEnd,
						})
					}
				}
			}
			// Intentionally invalid/out-of-bounds ref that must be ignored safely.
			refs = append(refs, TrackedRef{
				ID:        "r-bad",
				Trigger:   TriggerMention,
				Token:     "@x",
				ByteStart: -5,
				ByteEnd:   len(text) + 10,
			})
		}

		trig, ok := p.ParseTriggerWithRefs(text, caretRune, refs)
		totalRunes := utf8.RuneCountInString(text)
		if ok {
			if trig.ReplaceByteEnd > forwardLimit {
				t.Fatalf("trigger ReplaceByteEnd=%d exceeded forward ref limit %d (trig=%+v text=%q)",
					trig.ReplaceByteEnd, forwardLimit, trig, text)
			}
			if trig.ByteStart < 0 || trig.ByteEnd < trig.ByteStart || trig.ByteEnd > len(text) {
				t.Fatalf("trigger byte bounds out of range: %+v (len=%d)", trig, len(text))
			}
			if trig.ReplaceByteEnd < trig.ByteEnd || trig.ReplaceByteEnd > len(text) {
				t.Fatalf("trigger ReplaceByteEnd out of range: %+v (len=%d)", trig, len(text))
			}
			if !isUTF8Boundary(text, trig.ByteStart) || !isUTF8Boundary(text, trig.ByteEnd) || !isUTF8Boundary(text, trig.ReplaceByteEnd) {
				t.Fatalf("trigger tore UTF-8 boundary: %+v text=%q", trig, text)
			}
			if trig.RuneStart < 0 || trig.RuneEnd < trig.RuneStart || trig.ReplaceRuneEnd < trig.RuneEnd || trig.ReplaceRuneEnd > totalRunes {
				t.Fatalf("trigger rune bounds invalid: %+v totalRunes=%d", trig, totalRunes)
			}
			if got := text[trig.ByteStart:trig.ByteEnd]; got != string(trig.Rune)+trig.RawQuery {
				t.Fatalf("trigger slice %q != %q", got, string(trig.Rune)+trig.RawQuery)
			}
			if !ValidateTrigger(text, trig) {
				t.Fatalf("ValidateTrigger rejected trigger produced by ParseTriggerWithRefs: %+v text=%q", trig, text)
			}
			// Must not cross any valid input ref span (neither backward nor forward replace end).
			for _, ref := range refs {
				if ref.ByteStart >= 0 && ref.ByteEnd <= len(text) && ref.ByteEnd > ref.ByteStart &&
					isUTF8Boundary(text, ref.ByteStart) && isUTF8Boundary(text, ref.ByteEnd) {
					if trig.ByteStart < ref.ByteEnd && ref.ByteStart < trig.ReplaceByteEnd {
						t.Fatalf("trigger [%d,%d) overlapped valid ref [%d,%d)", trig.ByteStart, trig.ReplaceByteEnd, ref.ByteStart, ref.ByteEnd)
					}
				}
			}

			// ApplyCompletion invariants.
			cand := Candidate{
				ID:             "cand-1",
				Trigger:        trig.Kind,
				Category:       "file",
				Label:          "dir/file.go",
				ShortToken:     "dir/file.go",
				Variants:       []string{"low", "high"},
				DefaultVariant: "low",
				Meta:           map[string]string{"path": "dir/file.go"},
			}
			if flags&8 != 0 {
				cand.ReplaceTrigger = '@'
			}
			variant := ""
			if flags&16 != 0 {
				variant = "high"
			}
			newText, newCaret, ref := ApplyCompletion(text, trig, cand, variant)
			newRunes := utf8.RuneCountInString(newText)
			if newCaret < 0 || newCaret > newRunes {
				t.Fatalf("ApplyCompletion caret=%d out of [0,%d] (newText=%q)", newCaret, newRunes, newText)
			}
			if cand.ReplaceTrigger == 0 {
				if ref.ByteStart < 0 || ref.ByteEnd <= ref.ByteStart || ref.ByteEnd > len(newText) {
					t.Fatalf("ApplyCompletion ref byte bounds invalid: %+v len=%d", ref, len(newText))
				}
				if !isUTF8Boundary(newText, ref.ByteStart) || !isUTF8Boundary(newText, ref.ByteEnd) {
					t.Fatalf("ApplyCompletion ref tore UTF-8 boundary: %+v", ref)
				}
				if newText[ref.ByteStart:ref.ByteEnd] != ref.Token {
					t.Fatalf("ApplyCompletion ref slice %q != Token %q", newText[ref.ByteStart:ref.ByteEnd], ref.Token)
				}
				if ref.RuneStart != byteToRuneOffset(newText, ref.ByteStart) || ref.RuneEnd != byteToRuneOffset(newText, ref.ByteEnd) {
					t.Fatalf("ApplyCompletion ref rune offsets mismatch: %+v", ref)
				}
			}
		}

		// DetectLeadingCommand invariants.
		if cmd, ok := DetectLeadingCommand(text); ok {
			if cmd.ByteStart < 0 || cmd.ByteEnd <= cmd.ByteStart || cmd.ByteEnd > len(text) {
				t.Fatalf("DetectLeadingCommand bad byte bounds: %+v len=%d", cmd, len(text))
			}
			if !isUTF8Boundary(text, cmd.ByteStart) || !isUTF8Boundary(text, cmd.ByteEnd) {
				t.Fatalf("DetectLeadingCommand tore UTF-8 boundary: %+v", cmd)
			}
			if text[cmd.ByteStart:cmd.ByteEnd] != cmd.Token || cmd.Token != "/"+cmd.Command {
				t.Fatalf("DetectLeadingCommand token mismatch: %+v slice=%q", cmd, text[cmd.ByteStart:cmd.ByteEnd])
			}
			if cmd.RuneStart != byteToRuneOffset(text, cmd.ByteStart) || cmd.RuneEnd != byteToRuneOffset(text, cmd.ByteEnd) {
				t.Fatalf("DetectLeadingCommand rune offset mismatch: %+v", cmd)
			}
		}

		// RankCandidates invariants against synthetic catalog.
		catalog := []Candidate{
			{ID: "a", Trigger: TriggerMention, Category: "file", Label: "src/main.go", ShortToken: "main.go", Keywords: []string{"entry"}, Pinned: true, RecentRank: 2},
			{ID: "b", Trigger: TriggerEntity, Category: "model", Label: "Model Pro", ShortToken: "model-pro", Variants: []string{"low", "high"}, DefaultVariant: "low", RecentRank: 5},
			{ID: "b", Trigger: TriggerEntity, Category: "model", Label: "Model Pro Mini", ShortToken: "model-mini", Variants: []string{"fast", "deep"}, DefaultVariant: "fast", RecentRank: 1},
			{ID: "c", Trigger: TriggerSkill, Category: "skill", Label: "代码审查", ShortToken: "review", Description: "审查 PR 变更"},
		}
		opts := MatchOptions{
			Trigger:        []TriggerKind{TriggerNone, TriggerMention, TriggerEntity, TriggerSkill}[int(flags>>5)%4],
			CategoryFilter: []string{"", "file", "model", "skill"}[int(flags>>3)%4],
			VariantHint:    []string{"", "hi", "low", "missing"}[int(flags)%4],
			Limit:          int(flags % 5),
		}
		matches := RankCandidates(len(catalog), func(i int) Candidate { return catalog[i] }, text, opts)
		if opts.Limit > 0 && len(matches) > opts.Limit {
			t.Fatalf("RankCandidates exceeded Limit %d: got %d", opts.Limit, len(matches))
		}
		for i, m := range matches {
			if m.SourceIndex < 0 || m.SourceIndex >= len(catalog) {
				t.Fatalf("RankCandidates bad SourceIndex %d", m.SourceIndex)
			}
			c := catalog[m.SourceIndex]
			if opts.Trigger != TriggerNone && c.Trigger != TriggerNone && c.Trigger != opts.Trigger {
				t.Fatalf("RankCandidates returned wrong trigger %v want %v", c.Trigger, opts.Trigger)
			}
			if opts.CategoryFilter != "" && !strings.EqualFold(c.Category, opts.CategoryFilter) {
				t.Fatalf("RankCandidates returned wrong category %q want %q", c.Category, opts.CategoryFilter)
			}
			wantVar, varOK := ResolveVariantMatch(c, opts.VariantHint, "")
			if !varOK || wantVar != m.SelectedVariant {
				t.Fatalf("RankCandidates variant mismatch: got %q want (%q, %v)", m.SelectedVariant, wantVar, varOK)
			}
			if i > 0 {
				prev := matches[i-1]
				if prev.Score < m.Score {
					t.Fatalf("RankCandidates unsorted scores: %d < %d", prev.Score, m.Score)
				}
			}
		}
	})
}

func FuzzVerbatimAndRefsReconcile(f *testing.F) {
	f.Add("ask [[raw text]] and @a/b/main.go and @c/b/main.go end", "ask [[raw text]] edited @a/b/main.go and @c/b/main.go end", 20, uint8(0))
	f.Add("【【中文原样】】 [截图 1] $team/review", "prefix 【【中文原样】】 [截图 1] $team/review suffix", -1, uint8(1))
	f.Add("[[a]] [[b]] [[]] [[[c]]]", "[[a]] [[b]] [[", 14, uint8(2))
	f.Add("emoji 🚀 @a/file.go 🎉 @b/file.go", "emoji 🚀 @a/file.go 🎉 ", 20, uint8(3))
	f.Add("bad\xff[[ok]]\xfe@x/y.go", "bad\xff[[ok]]\xfe@x/y.go!", 10, uint8(4))
	f.Add("\xc2[[\x80]]", "", 0, uint8(0))

	f.Fuzz(func(t *testing.T, oldText, newText string, caretRune int, flags uint8) {
		if len(oldText) > 512 {
			oldText = oldText[:512]
		}
		if len(newText) > 512 {
			newText = newText[:512]
		}

		// Verbatim scanning and extraction invariants.
		spans := ScanVerbatimSpans(oldText)
		lastEnd := 0
		var wantPlainBuf strings.Builder
		for i, sp := range spans {
			if sp.RawByteStart < lastEnd || sp.RawByteEnd <= sp.RawByteStart || sp.RawByteEnd > len(oldText) {
				t.Fatalf("VerbatimSpan[%d] bad byte bounds: %+v (lastEnd=%d len=%d)", i, sp, lastEnd, len(oldText))
			}
			if !isDecodedRuneBoundary(oldText, sp.RawByteStart) || !isDecodedRuneBoundary(oldText, sp.RawByteEnd) {
				t.Fatalf("VerbatimSpan[%d] tore UTF-8 boundary: %+v", i, sp)
			}
			if strings.ContainsAny(sp.Content, "\n\r") {
				t.Fatalf("VerbatimSpan[%d] crossed newline: %q", i, sp.Content)
			}
			if sp.RawRuneStart != byteToRuneOffset(oldText, sp.RawByteStart) || sp.RawRuneEnd != byteToRuneOffset(oldText, sp.RawByteEnd) {
				t.Fatalf("VerbatimSpan[%d] rune bounds mismatch: %+v", i, sp)
			}
			wantPlainBuf.WriteString(oldText[lastEnd:sp.RawByteStart])
			wantPlainBuf.WriteString(sp.Content)
			lastEnd = sp.RawByteEnd
		}
		wantPlainBuf.WriteString(oldText[lastEnd:])

		plain, extracted := ExtractVerbatimSpans(oldText)
		if plain != wantPlainBuf.String() {
			t.Fatalf("ExtractVerbatimSpans plain mismatch: got %q want %q", plain, wantPlainBuf.String())
		}
		oldValidUTF8 := utf8.ValidString(oldText)
		lastPlain := 0
		for i, sp := range extracted {
			if sp.Content == "" {
				t.Fatalf("ExtractVerbatimSpans emitted empty span[%d]: %+v", i, sp)
			}
			if sp.PlainByteStart < lastPlain || sp.PlainByteEnd <= sp.PlainByteStart || sp.PlainByteEnd > len(plain) {
				t.Fatalf("ExtractVerbatimSpans[%d] bad plain bounds: %+v len=%d", i, sp, len(plain))
			}
			// Stripping delimiters between malformed bytes (e.g. "\xc2[[\x80]]") can join
			// previously separate invalid bytes into one multi-byte rune; assert rune
			// boundaries on the stripped text when the source text is valid UTF-8.
			if oldValidUTF8 && (!isDecodedRuneBoundary(plain, sp.PlainByteStart) || !isDecodedRuneBoundary(plain, sp.PlainByteEnd)) {
				t.Fatalf("ExtractVerbatimSpans[%d] tore UTF-8 boundary in valid-UTF8 source", i)
			}
			if plain[sp.PlainByteStart:sp.PlainByteEnd] != sp.Content {
				t.Fatalf("ExtractVerbatimSpans[%d] slice %q != Content %q", i, plain[sp.PlainByteStart:sp.PlainByteEnd], sp.Content)
			}
			lastPlain = sp.PlainByteEnd
		}

		// ApplyVerbatimAutoPair invariants.
		if updated, nextCaret, paired := ApplyVerbatimAutoPair(oldText, newText, caretRune); paired {
			if nextCaret < 0 || nextCaret > utf8.RuneCountInString(updated) {
				t.Fatalf("ApplyVerbatimAutoPair caret=%d out of [0,%d]", nextCaret, utf8.RuneCountInString(updated))
			}
		}

		// Harvest candidate TrackedRefs from highlights in oldText plus synthetic refs.
		hlOld := ComputeHighlightsWithOptions(oldText, nil, func(s string) bool { return s != "" }, true)
		var seedRefs []TrackedRef
		for i, h := range hlOld {
			if h.Kind == TriggerVerbatim {
				continue
			}
			tok := oldText[h.ByteStart:h.ByteEnd]
			seedRefs = append(seedRefs, TrackedRef{
				ID:        "ref-" + strconv.Itoa(i),
				Trigger:   h.Kind,
				Category:  h.Category,
				Token:     tok,
				FullToken: tok,
				Meta:      map[string]string{"k": "v"},
				ByteStart: h.ByteStart,
				ByteEnd:   h.ByteEnd,
				RuneStart: h.RuneStart,
				RuneEnd:   h.RuneEnd,
			})
		}
		if idx := strings.Index(oldText, "[截图 1]"); idx >= 0 && isUTF8Boundary(oldText, idx) {
			seedRefs = append(seedRefs, TrackedRef{
				ID:        "att-1",
				Trigger:   TriggerAttachment,
				Token:     "[截图 1]",
				FullToken: "[截图 1]",
				ByteStart: idx,
				ByteEnd:   idx + len("[截图 1]"),
			})
		}

		checkValidRefs := func(label, txt string, got []TrackedRef) {
			t.Helper()
			prevEnd := 0
			for i, r := range got {
				if r.ByteStart < prevEnd || r.ByteEnd <= r.ByteStart || r.ByteEnd > len(txt) {
					t.Fatalf("%s[%d] bad byte bounds: %+v (prevEnd=%d len=%d)", label, i, r, prevEnd, len(txt))
				}
				if !isUTF8Boundary(txt, r.ByteStart) || !isUTF8Boundary(txt, r.ByteEnd) {
					t.Fatalf("%s[%d] tore UTF-8 boundary: %+v", label, i, r)
				}
				if txt[r.ByteStart:r.ByteEnd] != r.Token {
					t.Fatalf("%s[%d] slice %q != Token %q", label, i, txt[r.ByteStart:r.ByteEnd], r.Token)
				}
				if r.RuneStart != byteToRuneOffset(txt, r.ByteStart) || r.RuneEnd != byteToRuneOffset(txt, r.ByteEnd) {
					t.Fatalf("%s[%d] rune bounds mismatch: %+v", label, i, r)
				}
				prevEnd = r.ByteEnd
			}
		}

		validated := ValidateRefs(oldText, seedRefs)
		checkValidRefs("ValidateRefs", oldText, validated)
		if len(validated) > 0 && len(validated[0].Meta) > 0 {
			validated[0].Meta["k"] = "mutated"
			for _, orig := range seedRefs {
				if orig.Meta["k"] == "mutated" {
					t.Fatal("ValidateRefs aliased caller Meta map")
				}
			}
		}

		rec := ReconcileRefs(newText, validated)
		checkValidRefs("ReconcileRefs", newText, rec)

		recEdit := ReconcileRefsAfterEdit(oldText, newText, caretRune, validated)
		checkValidRefs("ReconcileRefsAfterEdit", newText, recEdit)

		// ComputeHighlightsWithOptions invariants.
		hlNew := ComputeHighlightsWithOptions(newText, recEdit, func(s string) bool { return len(s) > 0 && flags&1 == 0 }, flags&2 != 0)
		prevH := 0
		for i, h := range hlNew {
			if h.ByteStart < prevH || h.ByteEnd <= h.ByteStart || h.ByteEnd > len(newText) {
				t.Fatalf("Highlight[%d] bad byte bounds: %+v (prev=%d len=%d)", i, h, prevH, len(newText))
			}
			if !isDecodedRuneBoundary(newText, h.ByteStart) || !isDecodedRuneBoundary(newText, h.ByteEnd) {
				t.Fatalf("Highlight[%d] tore UTF-8 boundary: %+v", i, h)
			}
			if h.RuneStart != byteToRuneOffset(newText, h.ByteStart) || h.RuneEnd != byteToRuneOffset(newText, h.ByteEnd) {
				t.Fatalf("Highlight[%d] rune bounds mismatch: %+v", i, h)
			}
			if h.RefIndex < -1 || h.RefIndex >= len(recEdit) {
				t.Fatalf("Highlight[%d] invalid RefIndex %d (len=%d)", i, h.RefIndex, len(recEdit))
			}
			prevH = h.ByteEnd
		}

		// ShortenToken / FormatShortTokens / RewriteRefTokens round-trip oracle.
		shortToks := FormatShortTokens(validated)
		if len(shortToks) != len(validated) {
			t.Fatalf("FormatShortTokens len=%d want %d", len(shortToks), len(validated))
		}
		selA := max(0, min(caretRune, utf8.RuneCountInString(oldText)))
		selB := utf8.RuneCountInString(oldText)
		rwText, rwRefs, rwA, rwB, rwChanged := RewriteRefTokens(oldText, validated, true, selA, selB)
		if rwChanged {
			checkValidRefs("RewriteRefTokens(short)", rwText, rwRefs)
			rwRunes := utf8.RuneCountInString(rwText)
			if rwA < 0 || rwA > rwRunes || rwB < 0 || rwB > rwRunes || rwA > rwB {
				t.Fatalf("RewriteRefTokens(short) invalid selection [%d,%d] for %d runes", rwA, rwB, rwRunes)
			}
			// Round-trip back to full tokens must restore exact text, ref count, IDs, and tokens.
			backText, backRefs, backA, backB, backChanged := RewriteRefTokens(rwText, rwRefs, false, rwA, rwB)
			if !backChanged {
				t.Fatalf("RewriteRefTokens(full) reported changed=false after short rewrite")
			}
			checkValidRefs("RewriteRefTokens(full)", backText, backRefs)
			if backText != oldText {
				t.Fatalf("RewriteRefTokens round-trip text mismatch:\n got=%q\nwant=%q", backText, oldText)
			}
			if len(backRefs) != len(validated) {
				t.Fatalf("RewriteRefTokens round-trip ref count=%d want %d", len(backRefs), len(validated))
			}
			for i := range validated {
				if backRefs[i].ID != validated[i].ID || backRefs[i].Token != validated[i].Token {
					t.Fatalf("RewriteRefTokens round-trip ref[%d]=(%q,%q) want (%q,%q)",
						i, backRefs[i].ID, backRefs[i].Token, validated[i].ID, validated[i].Token)
				}
			}
			backRunes := utf8.RuneCountInString(backText)
			if backA < 0 || backA > backRunes || backB < 0 || backB > backRunes || backA > backB {
				t.Fatalf("RewriteRefTokens(full) invalid selection [%d,%d] for %d runes", backA, backB, backRunes)
			}
		}
	})
}

func FuzzPillProjectionAndDecode(f *testing.F) {
	f.Add("hello @src/app.go [[keep]] world", " inserted ", uint8(6), uint8(2), uint8(0))
	f.Add("/plan [Image 1] 中文🚀 [[测试]]", "改写", uint8(5), uint8(0), uint8(1))
	f.Add("@a.go@b.go", "\u00a0text ", uint8(3), uint8(4), uint8(2))
	f.Add("[截图 1] [截图 2] tail", "X", uint8(0), uint8(3), uint8(3))
	f.Add("plain text without pills", "abc", uint8(4), uint8(1), uint8(4))

	f.Fuzz(func(t *testing.T, canonical, ins string, rawPos, rawDel, flags uint8) {
		if len(canonical) > 256 {
			canonical = canonical[:256]
		}
		if len(ins) > 64 {
			ins = ins[:64]
		}
		if !utf8.ValidString(canonical) || !utf8.ValidString(ins) {
			p := ProjectInlinePills(canonical, nil)
			_, _, _ = p.DecodeDisplayEdit(ins, -1, -1)
			return
		}

		// Build realistic tracked refs + highlights for canonical.
		var refs []TrackedRef
		baseHL := ComputeHighlightsWithOptions(canonical, nil, func(s string) bool { return true }, true)
		for i, h := range baseHL {
			if h.Kind == TriggerMention || h.Kind == TriggerSkill {
				refs = append(refs, TrackedRef{
					ID:        "r" + strconv.Itoa(i),
					Trigger:   h.Kind,
					Category:  h.Category,
					Token:     canonical[h.ByteStart:h.ByteEnd],
					ByteStart: h.ByteStart,
					ByteEnd:   h.ByteEnd,
					RuneStart: h.RuneStart,
					RuneEnd:   h.RuneEnd,
				})
			}
		}
		if idx := strings.Index(canonical, "[Image 1]"); idx >= 0 {
			refs = append(refs, TrackedRef{
				ID:        "img1",
				Trigger:   TriggerAttachment,
				Token:     "[Image 1]",
				ByteStart: idx,
				ByteEnd:   idx + len("[Image 1]"),
			})
		}
		if idx := strings.Index(canonical, "[截图 1]"); idx >= 0 {
			refs = append(refs, TrackedRef{
				ID:        "shot1",
				Trigger:   TriggerAttachment,
				Token:     "[截图 1]",
				ByteStart: idx,
				ByteEnd:   idx + len("[截图 1]"),
			})
		}
		refs = ValidateRefs(canonical, refs)
		hl := ComputeHighlightsWithOptions(canonical, refs, func(s string) bool { return true }, true)
		p := ProjectInlinePills(canonical, hl)

		canonRunes := []rune(canonical)
		dispRunes := []rune(p.Display)
		nCanon := len(canonRunes)
		nDisp := len(dispRunes)

		// Reversible offset mapping invariants.
		for c := 0; c <= nCanon; c++ {
			d := p.CanonToDisplay(c)
			if d < 0 || d > nDisp {
				t.Fatalf("CanonToDisplay(%d)=%d out of [0,%d]", c, d, nDisp)
			}
			if back := p.DisplayToCanon(d); back != c {
				t.Fatalf("DisplayToCanon(CanonToDisplay(%d)) = %d (d=%d)", c, back, d)
			}
			if c > 0 && p.CanonToDisplay(c-1) > d {
				t.Fatalf("CanonToDisplay not monotonic at %d: %d > %d", c, p.CanonToDisplay(c-1), d)
			}
		}
		for d := 0; d <= nDisp; d++ {
			c := p.DisplayToCanon(d)
			if c < 0 || c > nCanon {
				t.Fatalf("DisplayToCanon(%d)=%d out of [0,%d]", d, c, nCanon)
			}
			if d > 0 && p.DisplayToCanon(d-1) > c {
				t.Fatalf("DisplayToCanon not monotonic at %d: %d > %d", d, p.DisplayToCanon(d-1), c)
			}
			for _, dir := range []int{-1, 0, 1} {
				stepped := p.StepOverSyntheticStop(d, dir)
				if stepped < 0 || stepped > nDisp {
					t.Fatalf("StepOverSyntheticStop(%d, %d)=%d out of [0,%d]", d, dir, stepped, nDisp)
				}
				if stepped > 0 && stepped < nDisp && p.IsSyntheticStop(stepped) {
					t.Fatalf("StepOverSyntheticStop(%d, %d) landed on synthetic stop %d", d, dir, stepped)
				}
			}
		}

		// SliceCanonical whole-string round-trip.
		if got := p.SliceCanonical(0, nDisp); got != canonical {
			t.Fatalf("SliceCanonical(0,%d)=%q want %q", nDisp, got, canonical)
		}

		// No-op decode round-trip.
		if dec, s, e := p.DecodeDisplayEdit(p.Display, 0, nDisp); dec != canonical || s != 0 || e != nCanon {
			t.Fatalf("no-op DecodeDisplayEdit=(%q,%d,%d) want (%q,0,%d)", dec, s, e, canonical, nCanon)
		}

		// Exact single-point insertion round-trip oracle via DecodeDisplayEditWithSelection.
		insCanonPos := int(rawPos) % (nCanon + 1)
		insDispPos := p.CanonToDisplay(insCanonPos)
		insRunes := []rune(ins)
		editedRunes := slices.Concat(dispRunes[:insDispPos], insRunes, dispRunes[insDispPos:])
		editedDisp := string(editedRunes)
		newDispCaret := insDispPos + len(insRunes)
		gotCanon, gotS, gotE := p.DecodeDisplayEditWithSelection(editedDisp, insDispPos, insDispPos, newDispCaret, newDispCaret)
		wantCanon := string(slices.Concat(canonRunes[:insCanonPos], insRunes, canonRunes[insCanonPos:]))
		wantCaret := insCanonPos + len(insRunes)
		if gotCanon != wantCanon || gotS != wantCaret || gotE != wantCaret {
			t.Fatalf("DecodeDisplayEditWithSelection pure insert at c=%d (d=%d) ins=%q:\n got=(%q,%d,%d)\nwant=(%q,%d,%d)",
				insCanonPos, insDispPos, ins, gotCanon, gotS, gotE, wantCanon, wantCaret, wantCaret)
		}

		checkDecodeBounds := func(label, inputDisp, dec string, inS, inE, cs, ce int) {
			t.Helper()
			decRunes := utf8.RuneCountInString(dec)
			if inputDisp == p.Display && inS < 0 && inE < 0 {
				if dec != canonical || cs != inS || ce != inE {
					t.Fatalf("%s no-op mismatch: got=(%q,%d,%d) want=(%q,%d,%d)", label, dec, cs, ce, canonical, inS, inE)
				}
				return
			}
			if cs < 0 || cs > decRunes || ce < 0 || ce > decRunes {
				t.Fatalf("%s bounds invalid: sel=[%d,%d] runes=%d", label, cs, ce, decRunes)
			}
		}

		// Arbitrary replacement decode safety (both flanks / middle / negative sel).
		lo := int(rawPos) % (nDisp + 1)
		hi := min(nDisp, lo+int(rawDel%16))
		mutRunes := slices.Concat(dispRunes[:lo], insRunes, dispRunes[hi:])
		mutDisp := string(mutRunes)
		selS, selE := lo+len(insRunes), lo+len(insRunes)
		if flags&1 != 0 {
			selS, selE = -1, -1
		}
		dec1, cs1, ce1 := p.DecodeDisplayEdit(mutDisp, selS, selE)
		checkDecodeBounds("DecodeDisplayEdit", mutDisp, dec1, selS, selE, cs1, ce1)
		dec2, cs2, ce2 := p.DecodeDisplayEditWithSelection(mutDisp, lo, hi, selS, selE)
		checkDecodeBounds("DecodeDisplayEditWithSelection", mutDisp, dec2, selS, selE, cs2, ce2)

		// Multi-flank batch edit (edit both start and end simultaneously).
		if nDisp >= 2 {
			batchDisp := ins + string(dispRunes[1:nDisp-1]) + ins
			dec3, cs3, ce3 := p.DecodeDisplayEdit(batchDisp, -1, -1)
			checkDecodeBounds("multi-flank DecodeDisplayEdit", batchDisp, dec3, -1, -1, cs3, ce3)
		}
	})
}

func isDecodedRuneBoundary(s string, off int) bool {
	if off == 0 || off == len(s) {
		return true
	}
	if off < 0 || off > len(s) {
		return false
	}
	for pos := range s {
		if pos == off {
			return true
		}
		if pos > off {
			return false
		}
	}
	return false
}

func TestParseTriggerRejectsMalformedContinuationCaret(t *testing.T) {
	p := NewParser(ParserConfig{
		ExtraTriggers: []TriggerSpec{{Kind: TriggerKind("custom"), Rune: '!'}},
	})
	const text = "0\xef\xbc !00000\x8a00"
	if trig, ok := p.ParseTriggerWithRefs(text, 10, nil); ok {
		if !ValidateTrigger(text, trig) {
			t.Fatalf("ParseTriggerWithRefs emitted trigger rejected by ValidateTrigger: %+v", trig)
		}
	}
}

func TestParseTriggerRuneErrorValidVsMalformed(t *testing.T) {
	p := NewParser(ParserConfig{
		ExtraTriggers: []TriggerSpec{{Kind: TriggerKind("repl"), Rune: utf8.RuneError}},
	})
	// Valid 3-byte UTF-8 U+FFFD matches and passes ValidateTrigger.
	if trig, ok := p.ParseTriggerWithRefs("\ufffdx", 2, nil); !ok || !ValidateTrigger("\ufffdx", trig) || trig.RawQuery != "x" {
		t.Fatalf("valid U+FFFD trigger = (%+v, %v), want valid match", trig, ok)
	}
	// Single malformed bytes must not trigger a U+FFFD spec.
	for _, bad := range []string{"\xffx", "\x80x"} {
		if trig, ok := p.ParseTriggerWithRefs(bad, 2, nil); ok {
			t.Fatalf("malformed %q unexpectedly matched U+FFFD trigger: %+v", bad, trig)
		}
	}
}

func TestExtractVerbatimSpansInvalidBytesJoinedAcrossDelimiters(t *testing.T) {
	plain, spans := ExtractVerbatimSpans("\xc2[[\x80]]")
	if plain != "\xc2\x80" {
		t.Fatalf("plain = %q, want %q", plain, "\xc2\x80")
	}
	if len(spans) != 1 || spans[0].PlainByteStart != 1 || spans[0].PlainByteEnd != 2 || spans[0].Content != "\x80" {
		t.Fatalf("spans = %+v, want single span [1,2) for \\x80", spans)
	}
}

func TestParseTriggerForwardRefClipsReplaceEnd(t *testing.T) {
	// Touching-caret clip: caret at 8, forward ref at [8, 10) clips ReplaceByteEnd to 8.
	const s1 = "hello @abc"
	refs1 := []TrackedRef{
		{ID: "before", Trigger: TriggerAttachment, Token: "hello", ByteStart: 0, ByteEnd: 5},
		{ID: "after", Trigger: TriggerAttachment, Token: "bc", ByteStart: 8, ByteEnd: 10},
	}
	trig1, ok := defaultParser.ParseTriggerWithRefs(s1, 8, refs1)
	if !ok || trig1.ByteStart != 6 || trig1.ByteEnd != 8 || trig1.ReplaceByteEnd != 8 || !ValidateTrigger(s1, trig1) {
		t.Fatalf("touching forward ref clip = (%+v, %v), want ByteStart=6 ByteEnd=8 ReplaceByteEnd=8", trig1, ok)
	}

	// Mid-token forward-scan clip: caret at 8, forward ref at [10, 12) clips ReplaceByteEnd to 10.
	const s2 = "hello @abcdefg"
	refs2 := []TrackedRef{
		{ID: "before", Trigger: TriggerAttachment, Token: "hello", ByteStart: 0, ByteEnd: 5},
		{ID: "after", Trigger: TriggerAttachment, Token: "de", ByteStart: 10, ByteEnd: 12},
	}
	trig2, ok := defaultParser.ParseTriggerWithRefs(s2, 8, refs2)
	if !ok || trig2.ByteStart != 6 || trig2.ByteEnd != 8 || trig2.ReplaceByteEnd != 10 || !ValidateTrigger(s2, trig2) {
		t.Fatalf("forward-scan ref clip = (%+v, %v), want ByteStart=6 ByteEnd=8 ReplaceByteEnd=10", trig2, ok)
	}
}
