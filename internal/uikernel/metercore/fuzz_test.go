package metercore

import (
	"encoding/binary"
	"math"
	"testing"
)

func FuzzScalarAndClassification(f *testing.F) {
	f.Add(0.0, 100.0, 0.9, false, 25.0, 10.0)
	f.Add(math.NaN(), 100.0, 0.9, false, math.NaN(), math.Inf(1))
	f.Add(math.Inf(1), 0.0, -1.0, false, -5.0, 200.0)
	f.Add(math.MaxFloat64, 1e-300, 0.5, false, 5.0, 30.0)
	f.Add(150.0, 100.0, 0.8, true, 50.0, 50.0)

	f.Fuzz(func(t *testing.T, used, limit, warnAt float64, unknown bool, quotaWarn, quotaDanger float64) {
		cls := ClassifyUsage(used, limit, warnAt, unknown)
		if cls.Valid {
			if !IsFinite(cls.Ratio) || cls.Ratio < 0 {
				t.Fatalf("invalid ratio on valid classification: %+v", cls)
			}
			if cls.WarnAt <= 0 || cls.WarnAt > 1 {
				t.Fatalf("WarnAt out of (0,1]: %v", cls.WarnAt)
			}
			if cls.Remaining < 0 || cls.Overage < 0 {
				t.Fatalf("negative remaining/overage: %+v", cls)
			}
			if cls.Ratio > 1 && cls.Severity != UsageOver {
				t.Fatalf("ratio > 1 must classify as UsageOver: %+v", cls)
			}
		}

		w, d := ResolveQuotaThresholds(quotaWarn, quotaDanger)
		if !IsFinite(w) || !IsFinite(d) || w <= 0 || w > 100 || d <= 0 || d > w {
			t.Fatalf("invalid resolved quota thresholds: w=%v d=%v", w, d)
		}

		rem, tier := ClassifyHealth(used, unknown, quotaWarn, quotaDanger)
		if tier != HealthUnknown {
			if !IsFinite(rem) || rem < 0 || rem > 100 {
				t.Fatalf("clamped remaining out of [0,100]: %v", rem)
			}
			if rem <= d && tier != HealthDanger {
				t.Fatalf("rem=%v <= danger=%v must be HealthDanger, got %v", rem, d, tier)
			}
		}

		_ = FormatUsageQuantity(used, "MB")
		_ = FormatWindowPercent(used)
		_ = FormatCenterPercent(rem, tier, 36)
		_ = FormatCapacityBarLabel("cap", cls.Ratio, cls.Valid, "", false)
	})
}

func FuzzTrackLayoutAndSegmentGutter(f *testing.F) {
	f.Add(float32(300), float32(8), float32(2), float32(1), 1e-40, []byte{1})
	f.Add(float32(300), float32(8), float32(1.5), float32(2), 100.0, []byte{10, 20, 30, 40})
	f.Add(float32(10), float32(6), float32(0), float32(1.25), 1e12, make([]byte, 140))
	f.Add(float32(0), float32(8), float32(2), float32(1), 0.0, []byte{0, 255, 1})
	f.Add(float32(240), float32(7), float32(2), float32(1.5), math.NaN(), []byte{1, 1, 50, 48})

	f.Fuzz(func(t *testing.T, railW, railH, gap, scale float32, denom float64, raw []byte) {
		n := min(len(raw), 200)
		items := make([]TrackItem, n)
		for i := range n {
			var v float64
			switch raw[i] {
			case 255:
				v = math.NaN()
			case 254:
				v = math.Inf(1)
			case 253:
				v = -float64(i + 1)
			default:
				v = float64(raw[i]) * 10
			}
			kind := ItemCategory
			if i == n-1 && n > 1 && raw[i]%5 == 0 {
				kind = ItemReserve
			}
			items[i] = TrackItem{
				Key:   ItemKey{ID: "seg", Kind: kind, Fallback: i + 1},
				Value: v,
			}
		}

		layouts := ProjectTrackLayout(nil, items, denom, true, railW > 0)
		if len(layouts) != len(items) {
			t.Fatalf("ProjectTrackLayout len=%d want %d", len(layouts), len(items))
		}
		for i, l := range layouts {
			if !IsFinite32(l.WidthPercent) || l.WidthPercent < 0 {
				t.Fatalf("layout[%d] invalid WidthPercent: %+v", i, l)
			}
			if !IsFinite32(l.UnclaimedBeforePercent) || l.UnclaimedBeforePercent < 0 {
				t.Fatalf("layout[%d] invalid UnclaimedBeforePercent: %+v", i, l)
			}
		}

		if !FinitePositive32(railW) || !FinitePositive32(railH) || railW > 1e6 || railH > 1e6 {
			return
		}
		rail := Rect{X: 12, Y: 4, W: railW, H: railH}
		effScale := scale
		if !FinitePositive32(effScale) {
			effScale = 1
		}
		if effScale > 100 {
			effScale = 100
		}
		tol := float32(1.5) / effScale
		cursor := rail.X
		railEnd := rail.X + rail.W
		needsLead := false
		var prevX float32
		hasPrev := false

		for i, l := range layouts {
			if l.UnclaimedBeforePercent > 0 {
				cursor += rail.W * (l.UnclaimedBeforePercent / 100)
			}
			w := rail.W * (l.WidthPercent / 100)
			if !FinitePositive32(w) || cursor >= railEnd {
				continue
			}
			if cursor+w > railEnd {
				w = railEnd - cursor
			}
			span := Rect{X: cursor, Y: rail.Y, W: w, H: rail.H}
			cursor += w
			box, nextLead, vis := ResolveSegmentBox(rail, span, items[i].Value, l.RestAfter, gap, effScale, needsLead)
			needsLead = nextLead
			if !vis {
				continue
			}
			if !FinitePositive32(box.W) || !IsFinite32(box.X) {
				t.Fatalf("resolved segment %d non-finite/non-positive: %+v", i, box)
			}
			if box.X < rail.X-tol || box.X+box.W > railEnd+tol {
				t.Fatalf("resolved segment %d %+v escaped rail %+v", i, box, rail)
			}
			if hasPrev && box.X < prevX-tol {
				t.Fatalf("resolved segment %d X regressed: prevX=%v cur=%+v", i, prevX, box)
			}
			prevX = box.X
			hasPrev = true
		}
	})
}

func FuzzContextWindowAndCapacity(f *testing.F) {
	f.Add(50.0, 100.0, 30.0, 20.0, true, false, 0.8, []byte{10, 20, 20, 0, 255})
	f.Add(math.NaN(), 0.0, -1.0, math.Inf(1), true, true, 1.5, make([]byte, 150))
	f.Add(150.0, 100.0, 0.0, 10.0, false, false, 0.73, []byte{50, 50, 50})

	f.Fuzz(func(t *testing.T, used, win, rem, bufVal float64, comparable, estimated bool, threshold float64, raw []byte) {
		n := min(len(raw), 160)
		cats := make([]ContextCategoryInput, n)
		idPool := []string{"", "sys", "msg", "tools", "files", "dup"}
		for i := range n {
			val := float64(raw[i])
			known := true
			switch raw[i] {
			case 255:
				val = math.NaN()
			case 254:
				val = math.Inf(1)
			case 253:
				known = false
			}
			cats[i] = ContextCategoryInput{
				ID:    idPool[int(raw[i])%len(idPool)],
				Name:  "Cat",
				Value: Amount{Known: known, Amount: val},
			}
		}
		snap := ContextSnapshotInput{
			Used:                 Amount{Known: true, Amount: used},
			Window:               Amount{Known: true, Amount: win},
			Remaining:            Amount{Known: true, Amount: rem},
			Categories:           cats,
			CategoriesComparable: comparable,
			CategoriesEstimated:  estimated,
		}
		buf := Amount{Known: true, Amount: bufVal}
		var uScratch ContextUsageScratch
		uPlan := PlanContextUsage(&uScratch, snap, &buf, ContextUsageLabels{Used: "U", Free: "F", Reserve: "R"})
		for _, r := range uPlan.Rows {
			if r.TrackIndex >= len(uPlan.Items) || r.TrackIndex < -1 {
				t.Fatalf("row TrackIndex out of bounds: %d vs len %d", r.TrackIndex, len(uPlan.Items))
			}
		}

		ratio, known := ContextPercentRatio(snap.Used, snap.Window)
		var cScratch CapacityScratch
		cPlan := PlanContextCapacity(&cScratch, snap, &buf, ratio, known, CapacityLabels{Used: "U", Available: "A", Reserve: "R"})
		for _, r := range cPlan.CatRows {
			if r.TrackIndex >= len(cPlan.Items) || r.TrackIndex < -1 {
				t.Fatalf("capacity row TrackIndex out of bounds: %d vs len %d", r.TrackIndex, len(cPlan.Items))
			}
		}
		_ = PlanContextCapacityTrack(snap.Used, snap.Window, len(snap.Categories) > 0 && snap.CategoriesComparable)

		var slots [WindowCells]WindowCellSlot
		ProjectWindowCells(snap.Window, uPlan.Items, &slots)
		for i, sl := range slots {
			if sl.ItemIndex >= len(uPlan.Items) || sl.ItemIndex < -1 {
				t.Fatalf("slot[%d].ItemIndex=%d out of range", i, sl.ItemIndex)
			}
		}

		geom := ComputeWindowGridGeometry(Rect{X: 0, Y: 0, W: 320, H: 160}, 2)
		if geom.Side > 0 {
			for _, idx := range []int{0, 19, 100, 199} {
				r := geom.CellRect(idx)
				if hit := geom.CellAt(r.X+r.W/2, r.Y+r.H/2); hit != idx {
					t.Fatalf("CellAt(center of %d) = %d", idx, hit)
				}
			}
			_ = geom.ThresholdMarker(Rect{X: 0, Y: 0, W: 320, H: 160}, threshold)
		}
	})
}

func FuzzQuotaPoolWindowAndGeometry(f *testing.F) {
	f.Add(60.0, 35.0, float32(36), float32(200), float32(12), true, []byte{0, 1, 2, 1, 0})
	f.Add(math.NaN(), math.Inf(1), float32(0), float32(-5), float32(12), false, make([]byte, 64))
	f.Add(120.0, -5.0, float32(96), float32(320), float32(12), true, []byte{3, 3, 3, 2, 1})

	f.Fuzz(func(t *testing.T, remVal, elapsedVal float64, poolSize, barW, tickW float32, cornerBadge bool, raw []byte) {
		el := elapsedVal
		in := WindowInput{Remaining: remVal, Elapsed: &el}
		uProj := ProjectWindow(in, 25, 10, DisplayUsed)
		rProj := ProjectWindow(in, 25, 10, DisplayRemaining)
		if uProj.Tier != rProj.Tier {
			t.Fatalf("tier differed across display modes: %v vs %v", uProj.Tier, rProj.Tier)
		}
		if uProj.Tier != HealthUnknown {
			if math.Abs((uProj.BarValue+rProj.BarValue)-100) > 1e-9 {
				t.Fatalf("used+remaining bar inversion broken: used=%v rem=%v", uProj.BarValue, rProj.BarValue)
			}
		}
		if uProj.HasElapsed {
			if math.Abs((uProj.ReferenceMarker+rProj.ReferenceMarker)-100) > 1e-9 {
				t.Fatalf("elapsed marker inversion broken: usedRef=%v remRef=%v", uProj.ReferenceMarker, rProj.ReferenceMarker)
			}
			if left, ok := ElapsedTickLeft(barW, uProj.ReferenceMarker, tickW); ok {
				if !IsFinite32(left) || left < 0 {
					t.Fatalf("ElapsedTickLeft invalid: left=%v", left)
				}
			}
		}

		sz := ClampPoolSize(poolSize, 36)
		proj := ProjectPoolIndicator(PoolIndicatorInput{
			Primary:      remVal,
			HasSecondary: true,
			Secondary:    elapsedVal,
			Size:         sz,
			CornerBadge:  cornerBadge,
		})
		if proj.PrimaryTarget < 0 || proj.PrimaryTarget > 1 || proj.SecondaryTarget < 0 || proj.SecondaryTarget > 1 {
			t.Fatalf("indicator targets out of [0,1]: %+v", proj)
		}

		g := ComputePoolGeometry(Rect{X: 0, Y: 0, W: sz, H: sz}, cornerBadge)
		if g.Valid {
			spec := ResolveSecondaryArc(g.ArcStart, g.ArcSpan, proj.SecondaryTarget, proj.SecondaryTier, g.HasCornerBadge)
			if spec.Kind == SecondaryArcPartial || spec.Kind == SecondaryArcDepletedDanger {
				pts := SampleArc(nil, g.CX, g.CY, g.RingR, spec.StartAngle, spec.EndAngle, false)
				if len(pts) < 2 {
					t.Fatalf("SampleArc produced <2 points for %+v", spec)
				}
			}
			vf, _ := VisualLiquidFraction(proj.PrimaryTarget)
			amp := WaveAmplitude(g.InnerR, vf, 0.5)
			var samples [WaveSampleCount][2]float32
			SampleWave(&samples, g.InnerRect, vf, RestingWavePhase, amp)
		}

		vocab := []string{"", "primary", "secondary", "bucket"}
		ids := make([]string, min(len(raw), 64))
		for i := range ids {
			ids[i] = vocab[int(raw[i])%len(vocab)]
		}
		keys, _ := ResolveOccurrenceKeys(nil, nil, ids)
		seen := make(map[OccurrenceKey]struct{}, len(keys))
		for _, k := range keys {
			if _, dup := seen[k]; dup {
				t.Fatalf("duplicate OccurrenceKey %+v", k)
			}
			seen[k] = struct{}{}
		}
	})
}

func FuzzRailIdentityAndPopover(f *testing.F) {
	f.Add(float32(12), float32(12), float32(2), float32(2), float32(8), float32(316), float32(400), []byte{1})
	f.Add(float32(640), float32(480), float32(8), float32(100), float32(36), float32(316), float32(400), []byte{0, 1, 2, 3, 4, 5})
	f.Add(float32(120), float32(100), float32(50), float32(40), float32(36), float32(316), float32(0), make([]byte, 80))

	f.Fuzz(func(t *testing.T, vw, vh, ax, ay, aw, desiredW, desiredMaxH float32, raw []byte) {
		idVocab := []string{"", "pool-0", "pool-1", "a", "a#1", "a#2", "pool-0#1", "x"}
		n := min(len(raw), 100)
		inputs := make([]RailPoolInput, n)
		for i := range n {
			inputs[i] = RailPoolInput{
				ID:       idVocab[int(raw[i])%len(idVocab)],
				Disabled: raw[i]%11 == 0,
			}
		}
		rows, _ := ResolveRailPools(nil, nil, inputs)
		if len(rows) != n {
			t.Fatalf("ResolveRailPools len=%d want %d", len(rows), n)
		}
		seenIDs := make(map[string]struct{}, n)
		seenKeys := make(map[PoolItemKey]struct{}, n)
		for i, r := range rows {
			if r.OpenID == "" || !r.Key.Present || r.Index != i {
				t.Fatalf("invalid resolved row[%d]: %+v", i, r)
			}
			if _, dup := seenIDs[r.OpenID]; dup {
				t.Fatalf("duplicate OpenID %q in %+v", r.OpenID, rows)
			}
			seenIDs[r.OpenID] = struct{}{}
			if _, dup := seenKeys[r.Key.Native]; dup {
				t.Fatalf("duplicate native key %+v", r.Key.Native)
			}
			seenKeys[r.Key.Native] = struct{}{}
		}

		// Exercise selection state machine with single-source-of-truth openID/pinned.
		var sel RailSelection
		var openID string
		var pinned bool
		if n > 0 {
			pick := int(raw[0]) % n
			sel.Open(&openID, &pinned, rows[pick].OpenID)
			rec := sel.ReconcileOpen(&openID, &pinned, rows, true, false)
			if rows[pick].Disabled && !rec.Retired {
				t.Fatal("disabled pool remained open after ReconcileOpen")
			}
			if !rows[pick].Disabled && !sel.Owns(openID, rows[pick].Key) {
				t.Fatal("enabled pool not owned after ReconcileOpen")
			}
		}

		// Exercise popover viewport clamping invariants.
		layout := ComputePopoverLayout(
			vw, vh,
			Rect{X: 0, Y: 0, W: 52, H: vh},
			Rect{X: ax, Y: ay, W: aw, H: 36},
			desiredW, desiredMaxH, len(raw)%2 == 1,
		)
		if !FinitePositive32(layout.EffWidth) || !FinitePositive32(layout.EffMaxHeight) {
			t.Fatalf("invalid popover dimensions: %+v", layout)
		}
		if !layout.UseAnchored {
			if !IsFinite32(layout.AbsLeft) || !IsFinite32(layout.AbsTop) {
				t.Fatalf("non-finite fallback popover coords: %+v", layout)
			}
			checkAxis := func(viewport, offset, size float32) {
				t.Helper()
				if !FinitePositive32(viewport) {
					return
				}
				margin := min(layout.EdgeMargin, max(0, (viewport-size)/2))
				if offset < margin || (viewport >= size && offset+size > viewport+1e-4) {
					t.Fatalf("viewport %g, margin %g: offset %g, size %g", viewport, margin, offset, size)
				}
			}
			checkAxis(vw, layout.AbsLeft, layout.EffWidth)
			checkAxis(vh, layout.AbsTop, layout.EffMaxHeight)
		}

		// Exercise pool geometry with arbitrary float32 bit patterns.
		if len(raw) >= 8 {
			bits := binary.LittleEndian.Uint32(raw[:4])
			side := math.Float32frombits(bits)
			g := ComputePoolGeometry(Rect{X: 0, Y: 0, W: side, H: side}, raw[4]%2 == 0)
			if g.Valid {
				if !FinitePositive32(g.InnerR) || !FinitePositive32(g.RingR) {
					t.Fatalf("invalid valid PoolGeometry: %+v", g)
				}
			}
		}
	})
}
