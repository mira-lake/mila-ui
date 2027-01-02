package pathcore

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func verifyMatchSpans(t *testing.T, name, query string, spans []MatchSpan) {
	t.Helper()
	if strings.TrimSpace(query) == "" {
		if len(spans) != 0 {
			t.Fatalf("blank query produced non-empty spans: %+v", spans)
		}
		return
	}
	nameRunes := []rune(name)
	queryRunes := []rune(strings.ToLower(query))
	var matched []rune
	prevEnd := -1
	for i, sp := range spans {
		if sp.Start < 0 || sp.End <= sp.Start || sp.End > len(nameRunes) {
			t.Fatalf("span[%d]=%+v out of bounds for %q (len=%d)", i, sp, name, len(nameRunes))
		}
		if prevEnd >= 0 && sp.Start <= prevEnd {
			t.Fatalf("spans not strictly disjoint/ordered at %d: %+v", i, spans)
		}
		prevEnd = sp.End
		for k := sp.Start; k < sp.End; k++ {
			matched = append(matched, unicode.ToLower(nameRunes[k]))
		}
	}
	if !slices.Equal(matched, queryRunes) {
		t.Fatalf("matched runes %q != lower(query) %q for name=%q spans=%+v",
			string(matched), string(queryRunes), name, spans)
	}
}

func assertCachedRowsEqual(t *testing.T, phase string, got, want []CachedRow) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len=%d want %d", phase, len(got), len(want))
	}
	for i, r := range got {
		fr := want[i]
		if r.Index != fr.Index || r.ResolvedPath != fr.ResolvedPath ||
			r.Selectable != fr.Selectable || r.ContextRow != fr.ContextRow ||
			r.Favorite != fr.Favorite || !slices.Equal(r.Spans, fr.Spans) {
			t.Fatalf("%s: row[%d] got=%+v != want=%+v", phase, i, r, fr)
		}
	}
}

func FuzzMatchAndFilterCache(f *testing.F) {
	f.Add("alpha_beta.go|AlphaBeta|.hidden|docs|README.md|中文目录|foo-bar.txt", "ab", "/workspace", uint8(1), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add("ab|xab|a_b", "ab", "/workspace", uint8(1), []byte{2})
	f.Add("a.go|b.md|c.txt|sub", "", "/workspace", uint8(33), []byte{0, 0, 0, 2})
	f.Add("C:\\dir\\A|C:\\dir\\b|.git|SubFolder|file.GO|file.md", "go", `C:\dir`, uint8(34), []byte{2, 5, 1, 4, 0, 3})
	f.Add(strings.Repeat("a", 40)+"x|"+strings.Repeat("a", 40)+"y", strings.Repeat("a", 34), "/root", uint8(1), []byte{1, 2, 3})
	f.Add("café|CAFÉ|naïve|über", "caf", "/u", uint8(1), []byte{0, 4, 2, 6})

	f.Fuzz(func(t *testing.T, namesRaw, query, loadedDir string, styleRaw uint8, ops []byte) {
		if len(namesRaw) > 2048 || len(query) > 128 || len(loadedDir) > 256 {
			return
		}
		if !utf8.ValidString(namesRaw) || !utf8.ValidString(query) || !utf8.ValidString(loadedDir) {
			return
		}
		style := Style(styleRaw % 3)
		rawNames := strings.Split(namesRaw, "|")
		if len(rawNames) > 24 {
			rawNames = rawNames[:24]
		}

		entries := make([]EntryDescriptor, len(rawNames))
		for i, name := range rawNames {
			var b byte
			if len(ops) > 0 {
				b = ops[i%len(ops)]
			}
			var entryPath string
			if b&1 != 0 && loadedDir != "" && name != "" {
				entryPath = Join(loadedDir, name, style)
			}
			entries[i] = EntryDescriptor{
				Name:     name,
				Path:     entryPath,
				IsDir:    b&2 != 0,
				Hidden:   b&4 != 0,
				Favorite: b&8 != 0,
				Disabled: b&16 != 0,
			}
		}
		read := func(i int) EntryDescriptor { return entries[i] }

		var favs []string
		for i, e := range entries {
			if i%3 == 0 && e.Name != "" && loadedDir != "" {
				favs = append(favs, Join(loadedDir, e.Name, style))
			}
		}
		favAt := func(i int) string { return favs[i] }

		var cache FilterCache
		cache.SetEntries(len(entries), style, read)

		exts := []string{"go", ".md"}
		if styleRaw&8 != 0 {
			exts = nil
		}
		origExts := slices.Clone(exts)
		opts := FilterOptions{
			Query:                    query,
			ShowHidden:               styleRaw&16 != 0,
			FileMode:                 styleRaw&32 != 0,
			ShowFilesInDirectoryMode: styleRaw&64 != 0,
			AllowedExtensions:        slices.Clone(origExts),
		}
		if len(entries) > 0 && styleRaw&128 != 0 {
			opts.RevealPath = entries[0].Path
		}

		rows, hiddenCount := cache.Filter(loadedDir, opts, style, len(favs), favAt, read)

		// Compare with a completely fresh FilterCache.
		var fresh FilterCache
		fresh.SetEntries(len(entries), style, read)
		freshRows, freshHidden := fresh.Filter(loadedDir, opts, style, len(favs), favAt, read)

		if hiddenCount != freshHidden {
			t.Fatalf("first pass hiddenCount=%d != fresh=%d", hiddenCount, freshHidden)
		}
		assertCachedRowsEqual(t, "first pass", rows, freshRows)
		if hiddenCount < 0 || hiddenCount > len(entries) {
			t.Fatalf("hiddenCount=%d out of [0,%d]", hiddenCount, len(entries))
		}

		// Mutate the caller's AllowedExtensions slice in place and verify that
		// the reused cache's stored extension key was isolated and still matches
		// both when queried with the original extensions and when only
		// AllowedExtensions changes.
		if len(opts.AllowedExtensions) > 0 {
			opts.AllowedExtensions[0] = "tampered"
		}
		optsSame := opts
		optsSame.AllowedExtensions = slices.Clone(origExts)
		verBefore := cache.FilterVersion()
		rowsHit, hiddenHit := cache.Filter(loadedDir, optsSame, style, len(favs), favAt, read)
		if cache.FilterVersion() != verBefore || hiddenHit != freshHidden {
			t.Fatalf("extension slice mutation polluted cache key: ver %d->%d hidden %d!=%d",
				verBefore, cache.FilterVersion(), hiddenHit, freshHidden)
		}
		assertCachedRowsEqual(t, "cache hit after caller mutation", rowsHit, freshRows)

		hasQuery := strings.TrimSpace(query) != ""
		pq := prepareQuery(query)
		resolvedStyle := listingStyle(style, cache.EntryStyle(), loadedDir)
		seenPathFirst := make(map[string]int, len(rows))
		prevScore := 0
		for i, r := range rows {
			if r.Index < 0 || r.Index >= len(entries) {
				t.Fatalf("row[%d].Index=%d out of [0,%d)", i, r.Index, len(entries))
			}
			desc := entries[r.Index]
			verifyMatchSpans(t, desc.Name, query, r.Spans)

			curScore := 0
			if hasQuery {
				var ok bool
				curScore, _, ok = fuzzyMatchPreparedInto(desc.Name, strings.ToLower(desc.Name), pq, nil)
				if !ok {
					t.Fatalf("row[%d] (%q) in filtered output failed match for query %q", i, desc.Name, query)
				}
			}

			// Verify full ranking order (contextRow, isDir, score/favorite, lowerName, exactName).
			if i > 0 {
				prev := rows[i-1]
				prevDesc := entries[prev.Index]
				if prev.ContextRow && !r.ContextRow {
					t.Fatalf("contextRow %d preceded non-contextRow %d", i-1, i)
				}
				if prev.ContextRow == r.ContextRow && !prevDesc.IsDir && desc.IsDir {
					t.Fatalf("file %d preceded directory %d", i-1, i)
				}
				if prev.ContextRow == r.ContextRow && prevDesc.IsDir == desc.IsDir {
					if hasQuery {
						if prevScore < curScore {
							t.Fatalf("non-empty query score order violated at %d: prev=%d (%q) < cur=%d (%q)",
								i, prevScore, prevDesc.Name, curScore, desc.Name)
						}
						if prevScore == curScore {
							pl, cl := strings.ToLower(prevDesc.Name), strings.ToLower(desc.Name)
							if pl > cl || (pl == cl && prevDesc.Name > desc.Name) {
								t.Fatalf("equal-score tie-breaker violated at %d: %q before %q", i, prevDesc.Name, desc.Name)
							}
						}
					} else {
						if !prev.Favorite && r.Favorite {
							t.Fatalf("non-favorite %d preceded favorite %d on empty query", i-1, i)
						}
						if prev.Favorite == r.Favorite {
							pl, cl := strings.ToLower(prevDesc.Name), strings.ToLower(desc.Name)
							if pl > cl || (pl == cl && prevDesc.Name > desc.Name) {
								t.Fatalf("empty-query tie-breaker violated at %d: %q before %q", i, prevDesc.Name, desc.Name)
							}
						}
					}
				}
			}
			prevScore = curScore

			// Verify FindIndexedRow matches first occurrence of canonical path.
			effPath := desc.Path
			if effPath == "" {
				effPath = r.ResolvedPath
			}
			if pKey := CanonicalPathKey(effPath, resolvedStyle); pKey != "" {
				if _, exists := seenPathFirst[pKey]; !exists {
					seenPathFirst[pKey] = i
				}
				if gotIdx, ok := cache.FindIndexedRow(effPath, resolvedStyle, len(rows)); !ok || gotIdx != seenPathFirst[pKey] {
					t.Fatalf("FindIndexedRow(%q) = (%d, %v), want (%d, true)",
						effPath, gotIdx, ok, seenPathFirst[pKey])
				}
			}
		}

		// Verify FindSiblingIndex agrees with independent linear scan.
		for _, probe := range append(slices.Clone(rawNames[:min(len(rawNames), 4)]), "missing-name", "") {
			gotSib := cache.FindSiblingIndex(probe, style)
			sibStyle := style
			if sibStyle == StyleAuto {
				sibStyle = cache.EntryStyle()
			}
			target := probe
			if sibStyle == StyleWindows {
				target = windowsSegment(probe)
			}
			wantSib := -1
			if target != "" {
				for i, e := range entries {
					if equalName(e.Name, target, sibStyle) {
						wantSib = i
						break
					}
				}
			}
			if gotSib != wantSib {
				t.Fatalf("FindSiblingIndex(%q, %v) = %d, want %d", probe, style, gotSib, wantSib)
			}

			// ValidateCreateName agrees with ValidateEntryName.
			valStyle := style
			if valStyle == StyleAuto {
				valStyle = cache.EntryStyle()
			}
			gotProb := cache.ValidateCreateName(probe, style)
			wantProb := ValidateEntryName(probe, rawNames, valStyle)
			if gotProb != wantProb {
				t.Fatalf("ValidateCreateName(%q, %v) = %v, want %v", probe, style, gotProb, wantProb)
			}
		}

		// Change ONLY AllowedExtensions on the reused cache and verify row-by-row agreement.
		optsExtOnly := optsSame
		optsExtOnly.AllowedExtensions = []string{".md"}
		rowsExt, hiddenExt := cache.Filter(loadedDir, optsExtOnly, style, len(favs), favAt, read)
		var freshExt FilterCache
		freshExt.SetEntries(len(entries), style, read)
		fRowsExt, fHiddenExt := freshExt.Filter(loadedDir, optsExtOnly, style, len(favs), favAt, read)
		if hiddenExt != fHiddenExt {
			t.Fatalf("extension-only change hidden=%d != fresh=%d", hiddenExt, fHiddenExt)
		}
		assertCachedRowsEqual(t, "extension-only change", rowsExt, fRowsExt)

		// Change ONLY Query on the reused cache and verify row-by-row agreement.
		optsQueryOnly := optsExtOnly
		if optsQueryOnly.Query == "" {
			optsQueryOnly.Query = "a"
		} else {
			optsQueryOnly.Query = ""
		}
		rowsQ, hiddenQ := cache.Filter(loadedDir, optsQueryOnly, style, len(favs), favAt, read)
		var freshQ FilterCache
		freshQ.SetEntries(len(entries), style, read)
		fRowsQ, fHiddenQ := freshQ.Filter(loadedDir, optsQueryOnly, style, len(favs), favAt, read)
		if hiddenQ != fHiddenQ {
			t.Fatalf("query-only change hidden=%d != fresh=%d", hiddenQ, fHiddenQ)
		}
		assertCachedRowsEqual(t, "query-only change", rowsQ, fRowsQ)
	})
}

func FuzzDirectoryAndCreateTrackers(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8}, uint8(1))
	f.Add([]byte{3, 0, 4, 1, 5, 2, 1, 0, 2, 1, 6, 0, 7, 1}, uint8(2))

	f.Fuzz(func(t *testing.T, ops []byte, styleRaw uint8) {
		style := StylePOSIX
		dirs := []string{"/work", "/work/sub", "/work/sub/missing", "/other"}
		if styleRaw&1 != 0 {
			style = StyleWindows
			dirs = []string{`C:\work`, `C:\work\sub`, `C:\work\sub\missing`, `D:\other`}
		}

		var dir DirectoryTracker
		var create CreateTracker
		var nextReq uint64 = 1
		currentDir := dirs[0]

		// Execute up to 80 state-machine operations (2 bytes per step).
		const maxSteps = 80
		for step := 0; step < maxSteps && step*2+1 < len(ops); step++ {
			op, arg := ops[step*2], ops[step*2+1]
			switch op % 9 {
			case 0: // Directory BeginRequest
				d := dirs[int(arg)%len(dirs)]
				currentDir = d
				reqID := nextReq
				nextReq++
				norm, _, _, ok := dir.BeginRequest(reqID, d, style, arg&1 != 0, arg&2 != 0)
				if !ok || norm == "" {
					t.Fatalf("BeginRequest failed for valid dir %q", d)
				}
				if dir.ActiveLoadReq != reqID {
					t.Fatalf("ActiveLoadReq=%d want %d", dir.ActiveLoadReq, reqID)
				}
				if !dir.InFlightCovers(d, style, arg&1 != 0) {
					t.Fatalf("InFlightCovers false right after BeginRequest for %q", d)
				}

			case 1: // Directory ApplyResult (matching or stale RequestID)
				reqID := dir.ActiveLoadReq
				stale := arg&1 != 0
				if stale {
					reqID = dir.ActiveLoadReq + 99
				} else if arg&2 != 0 {
					reqID = 0
				}
				status := LoadStatus((arg >> 2) % 6)
				path := dirs[int(arg>>5)%len(dirs)]
				out := dir.ApplyResult(DirectoryResultInput{
					RequestID: reqID,
					Path:      path,
					Status:    status,
				}, currentDir, style)
				if stale && reqID != 0 && out.Accepted {
					t.Fatalf("stale directory reply req=%d accepted (active=%d)", reqID, dir.ActiveLoadReq)
				}
				if out.Accepted && !out.KeepRetained && out.Status != LoadLoading && dir.ActiveLoadReq != 0 {
					t.Fatalf("terminal directory status %v did not clear ActiveLoadReq=%d", out.Status, dir.ActiveLoadReq)
				}

			case 2: // Directory SeedFrom / MarkCreatedDir / Reset
				switch arg % 3 {
				case 0:
					var peer DirectoryTracker
					ok := peer.SeedFrom(dir, currentDir, style, arg&4 != 0)
					if ok && peer.Status != LoadReady {
						t.Fatalf("SeedFrom returned true with status %v", peer.Status)
					}
				case 1:
					dir.MarkCreatedDir(currentDir, arg&4 != 0)
					if dir.Status != LoadReady || dir.ActiveLoadReq != 0 {
						t.Fatalf("MarkCreatedDir did not promote to LoadReady: %+v", dir)
					}
				case 2:
					dir.Reset()
					if dir.Status != LoadIdle || dir.ActiveLoadReq != 0 {
						t.Fatalf("Reset left dirty state: %+v", dir)
					}
				}

			case 3: // Create BeginDraft
				create.BeginDraft("new-"+strconv.Itoa(int(arg%5)), style)
				if !create.Open || create.Pending || create.ActiveReq != 0 {
					t.Fatalf("BeginDraft state invalid: %+v", create)
				}

			case 4: // Create BeginRequest
				reqID := nextReq
				nextReq++
				targetDir := ""
				if arg&1 != 0 {
					targetDir = dirs[2]
				}
				plan := create.BeginRequest(reqID, currentDir, "child-"+strconv.Itoa(int(arg%4)), targetDir, style)
				if !create.Pending || create.ActiveReq != reqID || plan.FullPath == "" {
					t.Fatalf("BeginRequest state invalid: create=%+v plan=%+v", create, plan)
				}

			case 5: // Create ApplyResult (matching, stale, or unsubmitted draft)
				reqID := create.ActiveReq
				stale := arg&1 != 0
				if stale {
					reqID = create.ActiveReq + 77
				} else if arg&2 != 0 {
					reqID = 0
				}
				wasUnsubmittedDraft := create.Open && !create.Pending
				errMsg := ""
				if arg&4 != 0 {
					errMsg = "permission denied"
				}
				created := Join(currentDir, "child-"+strconv.Itoa(int(arg%4)), style)
				if create.TargetDir != "" && arg&8 != 0 {
					created = create.TargetDir
				}
				out := create.ApplyResult(CreateResultInput{
					RequestID:    reqID,
					ParentPath:   currentDir,
					CreatedPath:  created,
					ErrorMessage: errMsg,
				}, &dir, currentDir, style)
				if stale && reqID != 0 && out.Kind != CreateIgnored {
					t.Fatalf("stale create reply req=%d accepted: %+v", reqID, out)
				}
				if wasUnsubmittedDraft && out.Kind != CreateIgnored {
					t.Fatalf("unsubmitted draft accepted create reply: %+v", out)
				}
				if out.Kind != CreateIgnored && (create.Pending || create.ActiveReq != 0) {
					t.Fatalf("accepted create reply left pending state: %+v", create)
				}

			case 6: // Create Invalidate
				closeRow := arg&1 != 0
				create.Invalidate(closeRow)
				if create.Pending || create.ActiveReq != 0 || (closeRow && create.Open) {
					t.Fatalf("Invalidate(%v) left dirty state: %+v", closeRow, create)
				}

			case 7: // ResolveTarget contract invariants
				query := ""
				if arg&1 != 0 {
					query = "newdir"
				}
				rawIn := currentDir
				if query != "" {
					rawIn = Join(currentDir, query, style)
				}
				in := TargetInput{
					Status:             LoadStatus(arg % 6),
					FileMode:           arg&8 != 0,
					CreatePolicy:       CreatePolicy((arg >> 4) % 3),
					Style:              style,
					Parts:              SplitInput(rawIn, currentDir, style),
					HasActive:          arg&64 != 0,
					ActivePath:         Join(currentDir, "item", style),
					ActiveName:         "item",
					ActiveIsDir:        arg&128 != 0,
					ActiveSelectable:   arg&2 != 0,
					HasExistingSibling: arg&4 != 0,
					ExistingName:       "newdir",
					ExistingIsDir:      true,
				}
				rt := ResolveTarget(in)
				if rt.CanConfirm && rt.NotFound {
					t.Fatalf("ResolveTarget returned both CanConfirm and NotFound: in=%+v out=%+v", in, rt)
				}
				if in.CreatePolicy == CreateForbidden && rt.WillCreate {
					t.Fatalf("CreateForbidden allowed WillCreate: in=%+v out=%+v", in, rt)
				}
				if in.FileMode && rt.WillCreate {
					t.Fatalf("FileMode allowed WillCreate: in=%+v out=%+v", in, rt)
				}
				if (in.Status == LoadLoading || in.Status == LoadPermissionDenied || in.Status == LoadError) && rt.CanConfirm {
					t.Fatalf("non-ready status %v allowed CanConfirm: out=%+v", in.Status, rt)
				}

			case 8: // Directory InvalidateLoad / NeedsLoad consistency
				dir.InvalidateLoad()
				if dir.ActiveLoadReq != 0 || dir.RetainedListing {
					t.Fatalf("InvalidateLoad left active load state: %+v", dir)
				}
				needHidden := arg&1 != 0
				if dir.NeedsLoad(currentDir, style, needHidden) == dir.LoadedCovers(currentDir, style, needHidden) {
					t.Fatalf("after InvalidateLoad, NeedsLoad and LoadedCovers must be exact opposites")
				}
			}
		}
	})
}
