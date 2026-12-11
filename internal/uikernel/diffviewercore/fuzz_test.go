package diffviewercore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
)

func FuzzStatsAndAggregation(f *testing.F) {
	f.Add(uint64(0), uint64(0), uint8(0), uint8(0), false, float32(0), []byte{1, 10, 5})
	f.Add(uint64(math.MaxUint64), uint64(math.MaxUint64), uint8(1), uint8(2), true, float32(math.Inf(1)), []byte{1, 255, 255, 1, 255, 255})
	f.Add(uint64(1), uint64(1_000_000_000), uint8(2), uint8(1), true, float32(math.NaN()), []byte{4, 0, 0, 3, 0, 0, 5, 0, 0})
	f.Add(uint64(42), uint64(0), uint8(99), uint8(99), true, float32(-5), []byte{})

	f.Fuzz(func(t *testing.T, added, deleted uint64, rawStatus, rawVariant uint8, omitZero bool, countWidth float32, seq []byte) {
		st := diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(rawStatus))
		if int(st) > int(diffviewercore.StatsUncountable) {
			t.Fatalf("normalized status out of range: %v", st)
		}
		if key := diffviewercore.StatsStatusKey(st); key == "" {
			t.Fatalf("empty status key for %v", st)
		}
		green, red := diffviewercore.StatsCells(added, deleted)
		if green < 0 || red < 0 || green+red > 5 {
			t.Fatalf("invalid StatsCells(%d, %d) = (%d, %d)", added, deleted, green, red)
		}
		if added == 0 && deleted == 0 && (green != 0 || red != 0) {
			t.Fatalf("0/0 must yield (0,0), got (%d,%d)", green, red)
		}
		if added > 0 && deleted > 0 && (green < 1 || red < 1) {
			t.Fatalf("both non-zero must preserve both signs: (%d,%d)", green, red)
		}
		_ = diffviewercore.ClassifyBarCells(added, deleted, st)
		_ = diffviewercore.CompactCount(added)
		sv := diffviewercore.FormatStatsValue(added, deleted, st, "Status")
		if sv.Counted {
			_ = diffviewercore.GroupedCount(sv.Added)
			_ = diffviewercore.GroupedCount(sv.Deleted)
			_, _ = diffviewercore.FormatCountLabels(added, deleted, sv.Added, sv.Deleted, diffviewercore.StatsVariant(rawVariant))
		} else {
			_, _ = diffviewercore.CompactStatusShort(st, sv.Value)
		}
		sa, sd := diffviewercore.StatsCountVisibility(added, deleted, omitZero)
		if !sa && !sd {
			t.Fatalf("StatsCountVisibility hid both columns for (%d,%d,%v)", added, deleted, omitZero)
		}
		_ = diffviewercore.ValidCountWidth(countWidth)

		sum, ov := diffviewercore.SaturatingAddUint64(added, deleted)
		if ov && sum != math.MaxUint64 {
			t.Fatalf("overflow sum must saturate to MaxUint64: %d", sum)
		}

		var agg diffviewercore.StatsAggregator
		var bounds diffviewercore.CountBounds
		for i := 0; i+2 < len(seq); i += 3 {
			fst := diffviewercore.StatsStatus(seq[i])
			fa := uint64(seq[i+1])
			fd := uint64(seq[i+2])
			if seq[i+1] == 255 {
				fa = math.MaxUint64
			}
			if seq[i+2] == 255 {
				fd = math.MaxUint64
			}
			agg.Add(fa, fd, fst)
			bounds.Observe(fa, fd, fst)
		}
		_, _, aggSt, ok := agg.Result()
		if len(seq) < 3 && ok {
			t.Fatal("empty sequence must return ok=false")
		}
		if ok && int(aggSt) > int(diffviewercore.StatsUncountable) {
			t.Fatalf("invalid aggregated status: %v", aggSt)
		}
	})
}

func FuzzGutterAndPaneLayout(f *testing.F) {
	f.Add(float32(600), float32(200), float32(8), float32(50), 10, 1000, false, true, false, []byte{0, 3, 0, 4, 10, 12, 10, 15})
	f.Add(float32(0), float32(0), float32(math.NaN()), float32(math.Inf(1)), -5, math.MaxInt32, true, false, true, []byte{255, 0, 5, 2})
	f.Add(float32(1e6), float32(1e6), float32(7.5), float32(99), 0, 5, false, true, true, []byte{0, 0, 0, 5})

	f.Fuzz(func(t *testing.T, totalW, stageH, charW, splitPct float32, oldLines, newLines int, unified, classic, wrap bool, raw []byte) {
		gw := diffviewercore.GutterWidth(charW, oldLines, newLines, false)
		if math.IsNaN(float64(gw)) || math.IsInf(float64(gw), 0) || gw < 0 {
			t.Fatalf("invalid GutterWidth: %v", gw)
		}
		tw := diffviewercore.TrackWidth(false, false, 10)
		pane := diffviewercore.ComputePaneLayout(0, totalW, gw, charW, splitPct, 80, tw, unified, classic)
		if math.IsNaN(float64(pane.OldW)) || math.IsNaN(float64(pane.NewW)) || pane.OldW < 0 || pane.NewW < 0 {
			t.Fatalf("invalid PaneLayout: %+v", pane)
		}
		ww := diffviewercore.SideWrapWidth(pane.OldW, gw, charW, tw, classic)
		if math.IsNaN(float64(ww)) || math.IsInf(float64(ww), 0) || ww < 0 {
			t.Fatalf("invalid SideWrapWidth: %v", ww)
		}

		hunks := make([]diffviewercore.Hunk, 0, len(raw)/4)
		for i := 0; i+3 < len(raw) && len(hunks) < 64; i += 4 {
			hunks = append(hunks, diffviewercore.Hunk{
				OldStart: int(int8(raw[i])),
				OldEnd:   int(int8(raw[i+1])),
				NewStart: int(int8(raw[i+2])),
				NewEnd:   int(int8(raw[i+3])),
			})
		}
		lineTop := func(_ diffviewercore.Side, line int) float64 {
			if line < 0 {
				return -1
			}
			return float64(line) * 18
		}
		localTop, localBottom, ok := diffviewercore.VisibleLocalRange(0, stageH, 0, stageH)
		if ok {
			layout := diffviewercore.LayoutSplit
			if unified {
				layout = diffviewercore.LayoutUnified
			}
			bands := diffviewercore.ProjectGutterBands(nil, diffviewercore.GutterProjectParams{
				StageRect:         diffviewercore.Rect{X: 0, Y: 0, W: totalW, H: stageH},
				LocalTop:          localTop,
				LocalBottom:       localBottom,
				ScrollY:           0,
				LineHeight:        18,
				GutterW:           gw,
				CharW:             charW,
				TrackW:            tw,
				Layout:            layout,
				ClassicIndicators: classic,
				Wrap:              wrap,
				Pane:              pane,
				WantOld:           true,
				WantNew:           true,
			}, hunks, nil, lineTop, func(diffviewercore.Side, int, float32) int { return 2 })
			for _, b := range bands {
				if !(b.Rect.W > 0) || !(b.Rect.H > 0) || math.IsNaN(float64(b.Rect.Y)) {
					t.Fatalf("invalid GutterBand emitted: %+v", b)
				}
			}

			plan := diffviewercore.PlanEmptyOldSideFiller(
				diffviewercore.Rect{X: 0, Y: 0, W: totalW, H: stageH},
				localTop, localBottom, hunks, gw, pane.OldW, 18, 0, lineTop,
			)
			if plan.HasFill {
				stripes := diffviewercore.FillerStripes(nil, plan.FillRect, plan.Corner)
				for _, s := range stripes {
					for _, pt := range s {
						if math.IsNaN(float64(pt[0])) || math.IsNaN(float64(pt[1])) {
							t.Fatalf("NaN stripe point: %+v", s)
						}
					}
				}
			}
		}
	})
}

func FuzzTabsAndSplitWordHighlights(f *testing.F) {
	f.Add("alpha\tbeta", "alpha\tgamma", 4, 8, true)
	f.Add("中\t🚀\tfoo", "中\t🚀\tbar", 4, 4, false)
	f.Add("", "\x00\xff\xfe", 0, 1000, true)
	f.Add("\t\t\t\t", "    ", -3, 2, true)

	f.Fuzz(func(t *testing.T, oldLine, newLine string, oldTab, newTab int, wordsMode bool) {
		if len(oldLine) > 4096 {
			oldLine = oldLine[:4096]
		}
		if len(newLine) > 4096 {
			newLine = newLine[:4096]
		}
		// Keep fuzz tab sizes bounded to avoid synthetic OOM on huge tab stops
		// while still exercising values well above MaxTabColumn (256).
		oldTab %= 2048
		newTab %= 2048
		disp, pos := diffviewercore.ExpandTabs(oldLine, oldTab)
		if pos != nil && len(pos) != len(oldLine)+1 {
			t.Fatalf("pos len = %d, want %d", len(pos), len(oldLine)+1)
		}
		off := diffviewercore.DisplayOffset(pos, len(oldLine))
		if off != len(disp) {
			t.Fatalf("end DisplayOffset = %d, want %d", off, len(disp))
		}

		measure := func(s string) float32 { return float32(len(s)) * 7 }
		var cache diffviewercore.SplitWordCache
		inline := diffviewercore.InlineWord
		if !wordsMode {
			inline = diffviewercore.InlineChar
		}
		hls := diffviewercore.ProjectSplitWordHighlights(
			nil,
			&cache,
			diffviewercore.SplitWordProjectParams{
				StageY:            0,
				LocalTop:          0,
				LocalBottom:       80,
				ScrollY:           0,
				LineHeight:        20,
				GutterW:           40,
				CharW:             7,
				TrackW:            10,
				ClassicIndicators: true,
				Pane:              diffviewercore.PaneLayout{OldX: 0, OldW: 10000, NewX: 10001, NewW: 10000},
				CacheKey: diffviewercore.SplitWordCacheKey{
					OldVer:     1,
					NewVer:     1,
					Inline:     inline,
					OldTabSize: diffviewercore.SideTabSize(oldTab, 4),
					NewTabSize: diffviewercore.SideTabSize(newTab, 4),
					Scale:      1,
				},
				WantOld: true,
				WantNew: true,
			},
			[]diffviewercore.Hunk{{OldStart: 0, OldEnd: 1, NewStart: 0, NewEnd: 1}},
			func(_ diffviewercore.Side, line int) float64 { return float64(line) * 20 },
			func(side diffviewercore.Side, _ int) string {
				if side == diffviewercore.SideOld {
					return oldLine
				}
				return newLine
			},
			measure,
		)
		for _, hl := range hls {
			if !(hl.Rect.W > 0) || !(hl.Rect.H > 0) {
				t.Fatalf("invalid highlight rect: %+v", hl)
			}
		}
	})
}

func FuzzScopeHintsAndSeparatorTransitions(f *testing.F) {
	f.Add(3, []byte{0, 1, 0, 1, 20, 22, 20, 22, 1, 2, 3, 4})
	f.Add(-5, []byte{10, 5, 10, 5, 0, 100, 0, 100})
	f.Add(math.MaxInt, []byte{0, 1, 0, 1, 50, 51, 50, 51})

	f.Fuzz(func(t *testing.T, configuredCtx int, raw []byte) {
		ctx := diffviewercore.ContextLines(configuredCtx)
		if ctx < 0 {
			t.Fatalf("ContextLines(%d) = %d < 0", configuredCtx, ctx)
		}
		var sep diffviewercore.SeparatorState
		var tracker diffviewercore.ScopeGapTracker
		var scope diffviewercore.ScopeHintCache
		var bar diffviewercore.HunkBarState
		bar.Clear()

		lines := make([]string, 128)
		for i := range lines {
			if i%12 == 0 {
				lines[i] = "func Step() {"
			} else {
				lines[i] = "    body()"
			}
		}

		hunks := make([]diffviewercore.Hunk, 0, 16)
		for i := 0; i+3 < len(raw) && len(hunks) < 16; i += 4 {
			hunks = append(hunks, diffviewercore.Hunk{
				OldStart: int(raw[i]) % 120,
				OldEnd:   int(raw[i+1]) % 120,
				NewStart: int(raw[i+2]) % 120,
				NewEnd:   int(raw[i+3]) % 120,
			})
		}

		var ver uint64 = 1
		for _, op := range raw {
			layout := diffviewercore.Layout(op & 1)
			expandAll := op&2 != 0
			editable := op&4 != 0
			switch op % 6 {
			case 0:
				sep.BeginFrame(layout, expandAll, configuredCtx)
				_, _ = sep.ShouldHide(expandAll, int(op%30))
			case 1:
				sep.MarkExpandedThisBuild()
				_, _ = sep.ShouldHide(expandAll, int(op%30))
			case 2:
				ver++
				scope.BeginFrame()
				if scope.NeedsRebuild(ver, ver, ctx) {
					scope.Rebuild(ver, ver, ctx, hunks, len(lines), func(i int) string { return lines[i] })
				}
				_ = tracker.Observe(ver, ver, ctx, int(op%40))
				_ = scope.HintForGap(int(op%40), len(lines), func(int) float64 { return 100 })
			case 3:
				scope.Reset()
				sep.Reset()
			case 4:
				var h diffviewercore.Hunk
				if len(hunks) > 0 {
					h = hunks[int(op)%len(hunks)]
				}
				_ = bar.Sync(op&8 != 0, op&16 != 0, true, ver, ver, layout, editable, op&32 != 0, int(op%8), h)
				if op&64 != 0 {
					bar.MarkPointerDown()
				}
			case 5:
				nav := diffviewercore.ComputeHunkNav(op&1 != 0, op&2 != 0, len(hunks), int(int8(op)), op&4 != 0)
				if nav.DisplayCurrent < 0 || nav.DisplayCurrent > nav.Count {
					t.Fatalf("invalid DisplayCurrent in nav: %+v", nav)
				}
				_ = diffviewercore.FormatHunkCounter(nav.DisplayCurrent, nav.Count)
			}
		}
	})
}

func FuzzTurnChangesIdentitiesAndRows(f *testing.F) {
	f.Add("ui/diffviewer/viewer.go", `a\b\c\d\e\f.go`, "dup", int(3), float32(320), []byte{0, 1, 2, 3, 4, 5})
	f.Add("", "", "", int(0), float32(math.NaN()), []byte{10, 20, 30})
	f.Add("\x00id:x", "///", "\x00anon#0", int(-2), float32(0), []byte{0, 0, 0, 0, 1, 1})
	f.Add("a.go", "\x00id:dup\x00path:a.go\x00prev:\x00kind:0\x00occ#0", "dup", int(2), float32(400), []byte{0, 0, 3})

	f.Fuzz(func(t *testing.T, p1, p2, id string, limit int, listW float32, ops []byte) {
		n := min(len(ops), 32)
		inputs := make([]diffviewercore.IdentityInput, n)
		for i := range n {
			kind := diffviewercore.FileChangeKind(ops[i] % 5)
			switch ops[i] % 4 {
			case 0:
				inputs[i] = diffviewercore.IdentityInput{ID: id, Path: p1, PreviousPath: p2, Kind: kind}
			case 1:
				inputs[i] = diffviewercore.IdentityInput{ID: "", Path: p1, PreviousPath: p2, Kind: kind}
			case 2:
				inputs[i] = diffviewercore.IdentityInput{ID: "", Path: "", PreviousPath: "", Kind: kind}
			case 3:
				inputs[i] = diffviewercore.IdentityInput{ID: p1, Path: p2, PreviousPath: p1, Kind: kind}
			}
		}
		var cache diffviewercore.IdentityCache
		keys := cache.Sync(len(inputs), func(i int) diffviewercore.IdentityInput { return inputs[i] })
		if len(keys) != len(inputs) {
			t.Fatalf("keys len = %d, want %d", len(keys), len(inputs))
		}
		seen := make(map[string]bool, len(keys))
		for _, k := range keys {
			if k == "" || seen[k] {
				t.Fatalf("empty or colliding key %q", k)
			}
			seen[k] = true
		}

		// Disclosure transitions & visibility & focus recovery
		var expanded map[string]bool
		stateExpanded, showAll := true, false
		var rowCache diffviewercore.RowMeasureCache
		fk := diffviewercore.FontKey{Font: "ui", FontSize: 13, Zoom: 1}
		measure := func(s string) float32 { return float32(len([]rune(s))) * 7 }
		for i, op := range ops {
			switch op % 5 {
			case 0:
				if len(keys) > 0 {
					diffviewercore.ToggleFile(&expanded, keys[i%len(keys)])
				}
			case 1:
				diffviewercore.CollapseFiles(expanded)
			case 2:
				stateExpanded = !stateExpanded
			case 3:
				showAll = !showAll
			case 4:
				name, dir := diffviewercore.SplitChangePath(p1)
				dispName := diffviewercore.ResolveRowDisplayName(name, id, i)
				_, _, _, _ = rowCache.Resolve(fk, dispName, dir, listW, 30, 6, int(op%3), op&1 != 0, op&2 != 0, measure, measure)
			}
			vis := diffviewercore.ResolveTurnVisibility(len(keys), limit, true, stateExpanded, showAll, float32(op%11)/10)
			if vis.VisibleCount < 0 || vis.VisibleCount > len(keys) || vis.HiddenCount != len(keys)-vis.VisibleCount {
				t.Fatalf("invalid TurnVisibility: %+v for n=%d", vis, len(keys))
			}
			if vis.BodyOpacity < 0 || vis.BodyOpacity > 1 || math.IsNaN(float64(vis.BodyOpacity)) {
				t.Fatalf("invalid BodyOpacity: %v", vis.BodyOpacity)
			}
			focused := ""
			if len(keys) > 0 {
				focused = keys[int(op)%len(keys)]
			}
			_ = diffviewercore.ResolveTurnFocusRecovery(keys, vis.VisibleCount, focused, vis.Expanded, false, true, false, vis.HasOverflow, true, vis.Disclosable)
		}
	})
}
