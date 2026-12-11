package splitcore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
)

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func FuzzSplitLayoutAndDividerGeometry(f *testing.F) {
	f.Add(float32(1000), float32(1000), float32(40), float32(6), float32(2), float32(2), float32(300), float32(240), true, uint8(0))
	f.Add(float32(80), float32(600), float32(40), float32(6), float32(2), float32(2), float32(0), float32(200), false, uint8(0))
	f.Add(float32(math.NaN()), float32(900), float32(40), float32(6), float32(2), float32(2), float32(math.Inf(1)), float32(math.NaN()), true, uint8(1))
	f.Add(float32(math.Inf(1)), float32(800), float32(40), float32(14), float32(0), float32(0), float32(-50), float32(math.MaxFloat32), true, uint8(2))
	f.Add(float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(1), float32(1), float32(500), float32(100), true, uint8(0))
	f.Add(float32(20000000), float32(20000000), float32(8388609), float32(20000000), float32(0), float32(0), float32(100), float32(100), true, uint8(0))

	f.Fuzz(func(t *testing.T, width, viewportW, minSpace, gripSpace, ringOff, ringW, sideW, reset float32, hasSide bool, modeRaw uint8) {
		minPane, gutter := splitcore.DividerMetrics(minSpace, gripSpace, ringOff, ringW)
		if !isFinite32(minPane) || minPane < 0 || !isFinite32(gutter) || gutter < 0 {
			t.Fatalf("invalid DividerMetrics: minPane=%v gutter=%v", minPane, gutter)
		}
		maxGutter32 := float32(min(2*float64(minPane)+1, math.MaxFloat32))
		if gutter > maxGutter32 {
			t.Fatalf("gutter=%v exceeded representable float32 upper bound %v", gutter, maxGutter32)
		}

		mode := splitcore.SplitMode(modeRaw % 3)
		plan := splitcore.ComputeSplitLayout(splitcore.SplitInput{
			Width:         width,
			ViewportWidth: viewportW,
			MinPane:       minPane,
			Gutter:        gutter,
			Mode:          mode,
			SideWidth:     sideW,
			HasSideWidth:  hasSide,
		})
		for name, v := range map[string]float32{
			"Width": plan.Width, "MainWidth": plan.MainWidth, "SideWidth": plan.SideWidth, "Gutter": plan.Gutter,
		} {
			if !isFinite32(v) || v < 0 {
				t.Fatalf("ComputeSplitLayout non-finite or negative %s=%v (%+v)", name, v, plan)
			}
		}
		// Width conservation oracle: in SplitBoth mode, widths sum to plan.Width.
		if mode == splitcore.SplitBoth {
			sum := float64(plan.MainWidth) + float64(plan.SideWidth)
			if plan.ShowRail {
				sum += float64(plan.Gutter)
			}
			tol := max(1e-2, float64(plan.Width)*1e-5)
			if math.Abs(sum-float64(plan.Width)) > tol {
				t.Fatalf("SplitBoth width conservation violated: sum=%v width=%v (plan=%+v)", sum, plan.Width, plan)
			}
		}

		// RTL symmetry oracle for ComputeDividerGeometry.
		if plan.ShowRail {
			ltr := splitcore.ComputeDividerGeometry(sideW, hasSide, reset, minPane, plan.Width, gripSpace, false)
			rtl := splitcore.ComputeDividerGeometry(sideW, hasSide, reset, minPane, plan.Width, gripSpace, true)
			for _, g := range []splitcore.DividerGeometry{ltr, rtl} {
				if !isFinite32(g.Shown) || !isFinite32(g.MaxShown) || !isFinite32(g.LineX) || !isFinite32(g.HandleLeft) || !isFinite32(g.Reset) {
					t.Fatalf("non-finite DividerGeometry: %+v", g)
				}
				if g.Shown < minPane || g.Shown > g.MaxShown {
					t.Fatalf("Shown=%v outside [%v,%v]", g.Shown, minPane, g.MaxShown)
				}
			}
			if ltr.Sign != 1 || rtl.Sign != -1 {
				t.Fatalf("unexpected signs: ltr=%v rtl=%v", ltr.Sign, rtl.Sign)
			}
			if math.Abs(float64(ltr.LineX)+float64(rtl.LineX)+1-float64(plan.Width)) > max(1e-2, float64(plan.Width)*1e-5) {
				t.Fatalf("RTL LineX symmetry broken: ltr=%v rtl=%v room=%v", ltr.LineX, rtl.LineX, plan.Width)
			}
		}
	})
}

func FuzzWorkbenchBoundedAndUnboundedAlloc(f *testing.F) {
	f.Add(float32(1400), float32(1400), float32(40), float32(14), float32(260), float32(340), float32(220), float32(420), float32(0.35), float32(280), float32(800), float32(0.55), float32(420), uint8(0))
	f.Add(float32(520), float32(520), float32(40), float32(14), float32(260), float32(340), float32(220), float32(420), float32(0.35), float32(280), float32(800), float32(0.55), float32(420), uint8(0))
	f.Add(float32(1000), float32(1000), float32(40), float32(14), float32(260), float32(340), float32(1e30), float32(0), float32(0), float32(0), float32(0), float32(0), float32(420), uint8(4))
	f.Add(float32(math.NaN()), float32(800), float32(40), float32(14), float32(math.NaN()), float32(math.Inf(1)), float32(-10), float32(math.Inf(1)), float32(2.0), float32(math.NaN()), float32(-5), float32(-0.5), float32(math.Inf(1)), uint8(7))

	f.Fuzz(func(t *testing.T, width, viewportW, minPane, gutter, navW, toolW, navMin, navMax, navRatio, toolMin, toolMax, toolRatio, convMin float32, flags uint8) {
		pane := splitcore.WorkbenchPane(flags & 3)
		navClosed := flags&4 != 0
		toolClosed := flags&8 != 0
		hasNav := flags&16 != 0
		hasTool := flags&32 != 0
		dragCollapse := flags&64 != 0

		plan := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
			Width:            width,
			ViewportWidth:    viewportW,
			MinPane:          minPane,
			Gutter:           gutter,
			Pane:             pane,
			NavigationClosed: navClosed,
			ToolClosed:       toolClosed,
			NavSaved:         navW,
			HasNavSaved:      hasNav,
			ToolSaved:        toolW,
			HasToolSaved:     hasTool,
			Bounds: splitcore.WorkbenchBoundsInput{
				NavigationMin:      navMin,
				NavigationMax:      navMax,
				NavigationMaxRatio: navRatio,
				ToolMin:            toolMin,
				ToolMax:            toolMax,
				ToolMaxRatio:       toolRatio,
				ConversationMin:    convMin,
				DragCollapse:       dragCollapse,
			},
		})

		a := plan.Target
		for name, v := range map[string]float32{
			"Width": plan.Width, "AW": a.AW, "AGap": a.AGap, "BW": a.BW, "CGap": a.CGap, "CW": a.CW,
			"NavFitted": plan.NavFitted, "ToolFitted": plan.ToolFitted,
		} {
			if !isFinite32(v) || v < 0 {
				t.Fatalf("PlanWorkbench invalid %s=%v (%+v)", name, v, plan)
			}
		}

		// Collapse thresholds never exceed resolved minimums.
		if plan.Bounds.NavCollapseAt > plan.Bounds.NavMin || plan.Bounds.ToolCollapseAt > plan.Bounds.ToolMin {
			t.Fatalf("collapse threshold exceeded min: %+v", plan.Bounds)
		}

		// Bounded invariants: exact width conservation, >= nativeMin when draggable, ordered drag ranges.
		if plan.Bounds.Custom {
			b := plan.Bounded
			sum := float64(a.AW) + float64(a.AGap) + float64(a.BW) + float64(a.CGap) + float64(a.CW)
			tol := max(1e-2, float64(plan.Width)*1e-5)
			if math.Abs(sum-float64(plan.Width)) > tol {
				t.Fatalf("bounded width conservation violated: sum=%v width=%v (%+v)", sum, plan.Width, a)
			}
			if b.ADragMin > b.ADragMax || b.CDragMin > b.CDragMax {
				t.Fatalf("inverted drag range: A=[%v,%v] C=[%v,%v]", b.ADragMin, b.ADragMax, b.CDragMin, b.CDragMax)
			}
			effMin := float32(0)
			if isFinite32(minPane) && minPane > 0 {
				effMin = minPane
			}
			if a.Draggable {
				if a.ShowA && a.AW+tol32(plan.Width) < effMin {
					t.Fatalf("draggable bounded A=%v < nativeMin=%v", a.AW, effMin)
				}
				if a.ShowC && a.CW+tol32(plan.Width) < effMin {
					t.Fatalf("draggable bounded C=%v < nativeMin=%v", a.CW, effMin)
				}
				if a.BW+tol32(plan.Width) < effMin {
					t.Fatalf("draggable bounded B=%v < nativeMin=%v", a.BW, effMin)
				}
			}
		}

		navX, toolX := a.SeamPositions()
		if !isFinite32(navX) || !isFinite32(toolX) || navX < 0 || toolX < navX {
			t.Fatalf("invalid SeamPositions: navX=%v toolX=%v", navX, toolX)
		}
	})
}

func tol32(w float32) float32 {
	return max(float32(1e-2), w*1e-5)
}

func FuzzShellSkeletonAndTitleBarPlatforms(f *testing.F) {
	f.Add(float32(1440), float32(1440), float32(34), float32(52), float32(38), float32(76), float32(12), float32(46), float32(260), float32(340), uint8(0), "darwin")
	f.Add(float32(390), float32(390), float32(0), float32(44), float32(0), float32(0), float32(0), float32(0), float32(220), float32(300), uint8(15), "windows")
	f.Add(float32(math.NaN()), float32(800), float32(math.Inf(1)), float32(-5), float32(math.NaN()), float32(-20), float32(math.Inf(1)), float32(math.NaN()), float32(math.Inf(1)), float32(-1), uint8(255), "wasip1")
	f.Add(float32(20), float32(20), float32(34), float32(52), float32(38), float32(76), float32(12), float32(46), float32(280), float32(340), uint8(7), "linux")

	f.Fuzz(func(t *testing.T, width, viewportW, tbH, railW, hdrH, macL, macR, btnW, navW, toolW float32, flags uint8, goos string) {
		pane := splitcore.WorkbenchPane(flags & 3)
		hasTB := flags&4 != 0
		hasHdr := flags&8 != 0
		hasPrefs := flags&16 != 0
		navClosed := flags&32 != 0
		toolClosed := flags&64 != 0
		hasLead := flags&128 != 0

		base := splitcore.ShellInput{
			Width:           width,
			ViewportWidth:   viewportW,
			TitleBarHeight:  tbH,
			RailWidth:       railW,
			HeaderHeight:    hdrH,
			HasTitleBar:     hasTB,
			HasHeader:       hasHdr,
			HasPrefs:        hasPrefs,
			Pane:            pane,
			NavClosed:       navClosed,
			ToolClosed:      toolClosed,
			MinPane:         40,
			NavSaved:        navW,
			HasNavSaved:     true,
			ToolSaved:       toolW,
			HasToolSaved:    true,
			NavigationReset: 280,
			ToolReset:       340,
		}
		ltr := splitcore.PlanShell(base)
		base.RTL = true
		rtl := splitcore.PlanShell(base)

		// Rail + Workspace width conservation & RTL border mirror symmetry.
		if math.Abs(float64(ltr.RailWidth)+float64(ltr.WorkspaceWidth)-float64(ltr.Width)) > max(1e-2, float64(ltr.Width)*1e-5) {
			t.Fatalf("shell width conservation failed: rail=%v ws=%v total=%v", ltr.RailWidth, ltr.WorkspaceWidth, ltr.Width)
		}
		if ltr.A1BorderRight != rtl.A1BorderLeft || ltr.A1BorderLeft != rtl.A1BorderRight {
			t.Fatalf("A1 border RTL mirror broken: ltr=(%v,%v) rtl=(%v,%v)", ltr.A1BorderLeft, ltr.A1BorderRight, rtl.A1BorderLeft, rtl.A1BorderRight)
		}
		if !hasTB && ltr.TitleBarHeight != 0 {
			t.Fatalf("absent TitleBar had non-zero height %v", ltr.TitleBarHeight)
		}
		if !hasHdr && ltr.HeaderHeight != 0 {
			t.Fatalf("absent Header had non-zero height %v", ltr.HeaderHeight)
		}

		place := splitcore.PlanShellPlacement(ltr.Target, ltr.HeaderHeight, pane)
		if !isFinite32(place.C2Start) || !isFinite32(place.NavTop) || !isFinite32(place.BWidth) || place.BWidth < 0 {
			t.Fatalf("invalid ShellPlacement: %+v", place)
		}
		if pane != splitcore.WorkbenchAll && (place.C2Start != 0 || place.NavTop != ltr.HeaderHeight) {
			t.Fatalf("single-pane placement violated header reachability: pane=%v place=%+v hdr=%v", pane, place, ltr.HeaderHeight)
		}

		// 3-platform TitleBar & WindowCaptionWidth invariants verified independently from (style, goos).
		for _, style := range []splitcore.ChromeStyle{splitcore.ChromeAuto, splitcore.ChromeWindows, splitcore.ChromeMac, splitcore.ChromeWeb} {
			wantChrome := style
			if wantChrome != splitcore.ChromeWindows && wantChrome != splitcore.ChromeMac && wantChrome != splitcore.ChromeWeb {
				switch goos {
				case "darwin":
					wantChrome = splitcore.ChromeMac
				case "js", "wasip1":
					wantChrome = splitcore.ChromeWeb
				default:
					wantChrome = splitcore.ChromeWindows
				}
			}
			if got := splitcore.ResolveChromeStyle(style, goos); got != wantChrome {
				t.Fatalf("ResolveChromeStyle(%v, %q) = %v, want %v", style, goos, got, wantChrome)
			}

			tb := splitcore.PlanTitleBar(splitcore.TitleBarInput{
				Chrome:            style,
				GOOS:              goos,
				Height:            tbH,
				RailWidth:         railW,
				SystemLeftInset:   macL,
				SystemRightInset:  macR,
				HasLeading:        hasLead,
				HasWindowControls: hasTB,
			})
			wantVisible := wantChrome != splitcore.ChromeWeb
			if tb.Visible != wantVisible {
				t.Fatalf("PlanTitleBar(%v, %q).Visible = %v, want %v (%+v)", style, goos, tb.Visible, wantVisible, tb)
			}
			if !tb.Visible {
				if tb.ShowWindowControls || tb.ShowMacRightSpacer || tb.MacLeftInset != 0 || tb.MacRightInset != 0 {
					t.Fatalf("hidden TitleBar leaked controls/insets: %+v", tb)
				}
				continue
			}
			if !isFinite32(tb.Height) || tb.Height <= 0 || !isFinite32(tb.RailWidth) || tb.RailWidth <= 0 {
				t.Fatalf("visible TitleBar invalid metrics: %+v", tb)
			}
			if wantChrome == splitcore.ChromeMac {
				if tb.ShowWindowControls {
					t.Fatalf("ChromeMac must never show Windows caption controls: %+v", tb)
				}
				wantL := float32(0)
				if isFinite32(macL) && macL > 0 {
					wantL = macL
				}
				wantR := float32(0)
				if isFinite32(macR) && macR > 0 {
					wantR = macR
				}
				if tb.MacLeftInset != wantL || tb.MacRightInset != wantR || tb.ShowMacRightSpacer != (wantR > 0) {
					t.Fatalf("ChromeMac insets mismatch: got %+v, want L=%v R=%v", tb, wantL, wantR)
				}
				if tb.LeadingAlignsToRail != (hasLead && wantL == 0) {
					t.Fatalf("ChromeMac LeadingAlignsToRail mismatch: %+v (hasLead=%v wantL=%v)", tb, hasLead, wantL)
				}
			}
			if wantChrome == splitcore.ChromeWindows {
				if tb.MacLeftInset != 0 || tb.MacRightInset != 0 || tb.ShowMacRightSpacer {
					t.Fatalf("ChromeWindows must not reserve mac insets: %+v", tb)
				}
				if tb.ShowWindowControls != hasTB || tb.LeadingAlignsToRail != hasLead {
					t.Fatalf("ChromeWindows flags mismatch: %+v (hasTB=%v hasLead=%v)", tb, hasTB, hasLead)
				}
			}
		}

		capW := splitcore.WindowCaptionWidth(btnW)
		if !isFinite32(capW) || capW <= 0 {
			t.Fatalf("invalid WindowCaptionWidth(%v) = %v", btnW, capW)
		}
	})
}

func FuzzDividerDragAndKeySequences(f *testing.F) {
	f.Add(float32(600), float32(200), float32(240), false, []byte{0, 1, 1, 2, 5, 6, 7, 8, 9, 10})
	f.Add(float32(800), float32(math.NaN()), float32(200), true, []byte{1, 3, 4, 1, 2, 11, 1, 12})
	f.Add(float32(400), float32(math.Inf(1)), float32(760), true, []byte{6, 7, 8, 9, 10, 1, 13})

	f.Fuzz(func(t *testing.T, room, initW, reset float32, rtl bool, ops []byte) {
		const minPane = float32(40)
		if !isFinite32(room) || room < 2*minPane+1 || room > 1e5 {
			room = 600
		}
		var st splitcore.DividerState
		cur := initW
		st.Sync(true, true, false)

		// Independent state-machine oracle derived strictly from input events
		// (never copies st.Dragging() from the system under test).
		var oracleDragging bool
		var oracleDragChanged bool
		var oracleSuppressed bool
		var oracleStart float32
		var oracleOvershoot float32
		var oracleGen uint64

		clamp64To32 := func(v float64) float32 {
			if math.IsNaN(v) {
				return 0
			}
			if v > math.MaxFloat32 {
				return math.MaxFloat32
			}
			if v < -math.MaxFloat32 {
				return -math.MaxFloat32
			}
			return float32(v)
		}

		for i := 0; i < len(ops) && i < 64; i++ {
			op := ops[i]
			geom := splitcore.ComputeDividerGeometry(cur, true, reset, minPane, room, 6, rtl)
			switch op % 15 {
			case 0: // Sync active no-op
				val, ok := st.Sync(true, true, false)
				if ok || val != 0 {
					t.Fatalf("step %d: steady Sync unexpectedly rolled back: (%v,%v)", i, val, ok)
				}
			case 1: // Held drag with finite dx
				dx := float32(int(op)-128) * 3
				res := st.StepPointer(splitcore.DividerPointerInput{
					Held: true, DX: dx, Current: cur, Geometry: geom, MinPane: minPane,
				})
				if oracleSuppressed {
					if res != (splitcore.DividerPointerResult{}) {
						t.Fatalf("step %d: post-Escape suppressed Held returned %+v", i, res)
					}
				} else {
					if !res.Focus || res.Commit {
						t.Fatalf("step %d: active Held flags wrong: %+v", i, res)
					}
					if !oracleDragging {
						oracleDragging = true
						oracleDragChanged = false
						oracleStart = cur
						oracleOvershoot = 0
					}
					if dx != 0 {
						want64 := float64(geom.Shown) + float64(geom.Sign)*float64(dx) + float64(oracleOvershoot)
						var wantClamped float32
						switch {
						case want64 <= float64(minPane):
							wantClamped = minPane
						case want64 >= float64(geom.MaxShown):
							wantClamped = geom.MaxShown
						default:
							wantClamped = float32(want64)
							if wantClamped < minPane {
								wantClamped = minPane
							} else if wantClamped > geom.MaxShown {
								wantClamped = geom.MaxShown
							}
						}
						oracleOvershoot = clamp64To32(want64 - float64(wantClamped))
						wantWrite := cur != wantClamped
						if res.WriteWidth != wantWrite {
							t.Fatalf("step %d: Held WriteWidth=%v want %v (cur=%v wantClamped=%v)", i, res.WriteWidth, wantWrite, cur, wantClamped)
						}
						if wantWrite {
							if res.NextWidth != wantClamped {
								t.Fatalf("step %d: Held NextWidth=%v want %v", i, res.NextWidth, wantClamped)
							}
							cur = res.NextWidth
							oracleDragChanged = true
						}
					} else if res.WriteWidth {
						t.Fatalf("step %d: zero-dx Held wrote %+v", i, res)
					}
				}
			case 2: // Drag release (End)
				res := st.StepPointer(splitcore.DividerPointerInput{
					Ended: true, Current: cur, Geometry: geom, MinPane: minPane,
				})
				if oracleSuppressed {
					oracleSuppressed = false
					if res != (splitcore.DividerPointerResult{}) {
						t.Fatalf("step %d: suppressed End returned %+v", i, res)
					}
				} else {
					wantCommit := oracleDragging && oracleDragChanged && isFinite32(cur) && cur != oracleStart
					if res.WriteWidth || res.Focus || res.Commit != wantCommit {
						t.Fatalf("step %d: End=%+v wantCommit=%v (dragging=%v changed=%v cur=%v start=%v)", i, res, wantCommit, oracleDragging, oracleDragChanged, cur, oracleStart)
					}
					if wantCommit && res.CommitWidth != cur {
						t.Fatalf("step %d: CommitWidth=%v want %v", i, res.CommitWidth, cur)
					}
					oracleDragging = false
					oracleDragChanged = false
					oracleOvershoot = 0
				}
			case 3: // Cancel press -> restores exact dragStart bitwise if dragging
				res := st.StepPointer(splitcore.DividerPointerInput{
					Canceled: true, Current: cur, Geometry: geom, MinPane: minPane,
				})
				if oracleSuppressed {
					oracleSuppressed = false
					if res != (splitcore.DividerPointerResult{}) {
						t.Fatalf("step %d: suppressed Cancel returned %+v", i, res)
					}
				} else {
					if res.Commit || res.Focus || res.WriteWidth != oracleDragging {
						t.Fatalf("step %d: Cancel=%+v wantWrite=%v", i, res, oracleDragging)
					}
					if oracleDragging {
						if math.Float32bits(res.NextWidth) != math.Float32bits(oracleStart) {
							t.Fatalf("step %d: Cancel rollback %v != dragStart %v", i, res.NextWidth, oracleStart)
						}
						cur = res.NextWidth
					}
					oracleDragging = false
					oracleDragChanged = false
					oracleOvershoot = 0
				}
			case 4: // Escape cancel
				val, ok := st.CancelByEscape()
				if ok != oracleDragging {
					t.Fatalf("step %d: CancelByEscape ok=%v want %v", i, ok, oracleDragging)
				}
				if oracleDragging {
					if math.Float32bits(val) != math.Float32bits(oracleStart) {
						t.Fatalf("step %d: escape rollback %v != dragStart %v", i, val, oracleStart)
					}
					cur = val
					oracleDragging = false
					oracleDragChanged = false
					oracleOvershoot = 0
					oracleSuppressed = true
				}
			case 5: // DoubleClickReset
				w, shouldWrite, shouldCommit := st.DoubleClickReset(cur, minPane, geom.Reset)
				before := cur
				if oracleDragging {
					before = oracleStart
				}
				wantTarget := max(geom.Reset, minPane)
				wantWrite := oracleDragging || cur != wantTarget
				wantCommit := before != wantTarget
				if w != wantTarget || shouldWrite != wantWrite || shouldCommit != wantCommit {
					t.Fatalf("step %d: DoubleClickReset=(%v,%v,%v) want (%v,%v,%v)", i, w, shouldWrite, shouldCommit, wantTarget, wantWrite, wantCommit)
				}
				if shouldWrite {
					cur = w
				}
				oracleDragging = false
				oracleDragChanged = false
				oracleOvershoot = 0
				oracleSuppressed = false
			case 6, 7, 8, 9, 10: // Keyboard steps
				action := splitcore.DividerKeyAction((op % 15) - 6)
				next, changed := st.StepKey(action, cur, minPane, 10, geom)
				var wantTarget float32
				switch action {
				case splitcore.DividerKeyLeft:
					wantTarget = min(max(geom.Shown-geom.Sign*10, minPane), geom.MaxShown)
				case splitcore.DividerKeyRight:
					wantTarget = min(max(geom.Shown+geom.Sign*10, minPane), geom.MaxShown)
				case splitcore.DividerKeyHome:
					wantTarget = minPane
				case splitcore.DividerKeyEnd:
					wantTarget = geom.MaxShown
				case splitcore.DividerKeyEnter:
					wantTarget = max(geom.Reset, minPane)
				}
				if next != wantTarget || changed != (cur != wantTarget) {
					t.Fatalf("step %d: StepKey(%v)=(%v,%v) want (%v,%v)", i, action, next, changed, wantTarget, cur != wantTarget)
				}
				if changed {
					cur = next
				}
			case 11: // Binding swap via Sync -> retires generation & restores dragStart
				val, ok := st.Sync(true, true, true)
				oracleGen++
				if ok != oracleDragging {
					t.Fatalf("step %d: binding swap rollback ok=%v want %v", i, ok, oracleDragging)
				}
				if oracleDragging {
					if math.Float32bits(val) != math.Float32bits(oracleStart) {
						t.Fatalf("step %d: binding swap rollback %v != %v", i, val, oracleStart)
					}
					cur = val
				}
				oracleDragging = false
				oracleDragChanged = false
				oracleOvershoot = 0
				oracleSuppressed = false
			case 12: // View loss via Sync -> restores dragStart, then reactivate
				val, ok := st.Sync(false, false, false)
				oracleGen++
				if ok != oracleDragging {
					t.Fatalf("step %d: view loss rollback ok=%v want %v", i, ok, oracleDragging)
				}
				if oracleDragging {
					if math.Float32bits(val) != math.Float32bits(oracleStart) {
						t.Fatalf("step %d: view loss rollback %v != %v", i, val, oracleStart)
					}
					cur = val
				}
				oracleDragging = false
				oracleDragChanged = false
				oracleOvershoot = 0
				oracleSuppressed = false
				if val2, ok2 := st.Sync(true, true, false); ok2 || val2 != 0 {
					t.Fatalf("step %d: reactivate Sync rolled back (%v,%v)", i, val2, ok2)
				}
			case 13: // Unmount CancelDrag
				val, ok := st.CancelDrag()
				if ok != oracleDragging {
					t.Fatalf("step %d: CancelDrag ok=%v want %v", i, ok, oracleDragging)
				}
				if oracleDragging {
					if math.Float32bits(val) != math.Float32bits(oracleStart) {
						t.Fatalf("step %d: CancelDrag rollback %v != %v", i, val, oracleStart)
					}
					cur = val
				}
				oracleDragging = false
				oracleDragChanged = false
				oracleOvershoot = 0
			case 14: // Default (no held/ended/canceled)
				res := st.StepPointer(splitcore.DividerPointerInput{
					Current: cur, Geometry: geom, MinPane: minPane,
				})
				if oracleSuppressed {
					oracleSuppressed = false
					if res != (splitcore.DividerPointerResult{}) {
						t.Fatalf("step %d: suppressed default returned %+v", i, res)
					}
				} else {
					if res.Commit || res.Focus || res.WriteWidth != oracleDragging {
						t.Fatalf("step %d: default=%+v wantWrite=%v", i, res, oracleDragging)
					}
					if oracleDragging {
						if math.Float32bits(res.NextWidth) != math.Float32bits(oracleStart) {
							t.Fatalf("step %d: default rollback %v != %v", i, res.NextWidth, oracleStart)
						}
						cur = res.NextWidth
					}
					oracleDragging = false
					oracleDragChanged = false
					oracleOvershoot = 0
				}
			}
			if st.Dragging() != oracleDragging {
				t.Fatalf("step %d (op=%d): Dragging()=%v, oracle=%v", i, op%15, st.Dragging(), oracleDragging)
			}
			if st.Generation() != oracleGen {
				t.Fatalf("step %d (op=%d): Generation()=%d, oracle=%d", i, op%15, st.Generation(), oracleGen)
			}
		}
	})
}

func FuzzRevealChoreographyAndSidePane(f *testing.F) {
	f.Add(float32(1000), float32(220), float32(300), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add(float32(220), float32(100), float32(100), []byte{1, 1, 2, 3, 0, 2, 4, 5})
	f.Add(float32(0), float32(math.NaN()), float32(math.Inf(1)), []byte{0, 3, 7, 15, 31})

	f.Fuzz(func(t *testing.T, width, navW, toolW float32, steps []byte) {
		var st splitcore.RevealState
		for i := 0; i < len(steps) && i < 48; i++ {
			b := steps[i]
			pane := splitcore.WorkbenchPane(b & 3)
			navClosed := b&4 != 0
			toolClosed := b&8 != 0
			reduce := b&16 != 0
			forceSnap := b&32 != 0
			navActive := !reduce && !forceSnap && (b&64 != 0)
			toolActive := !reduce && !forceSnap && (b&128 != 0)

			wb := splitcore.PlanWorkbench(splitcore.WorkbenchInput{
				Width:            width,
				ViewportWidth:    1000,
				MinPane:          40,
				Gutter:           14,
				Pane:             pane,
				NavigationClosed: navClosed,
				ToolClosed:       toolClosed,
				NavSaved:         navW,
				HasNavSaved:      true,
				ToolSaved:        toolW,
				HasToolSaved:     true,
				Bounds: splitcore.WorkbenchBoundsInput{
					NavigationMin:   120,
					ToolMin:         160,
					ConversationMin: 200,
				},
			})

			p := st.Prepare(splitcore.RevealPrepareInput{
				Width:        wb.Width,
				Pane:         pane,
				NavFitted:    wb.NavFitted,
				ToolFitted:   wb.ToolFitted,
				ShowA:        wb.ShowA,
				ShowC:        wb.ShowC,
				ReduceMotion: reduce,
				ForceSnap:    forceSnap,
				Target:       wb.Target,
			})
			navP := float32(b&0x0f) / 15.0
			toolP := float32((b>>4)&0x0f) / 15.0
			if p.GlobalSnap {
				navActive, toolActive = false, false
				if wb.ShowA {
					navP = 1
				} else {
					navP = 0
				}
				if wb.ShowC {
					toolP = 1
				} else {
					toolP = 0
				}
			}

			step := st.Finish(p, splitcore.RevealFinishInput{
				NavActive:    navActive,
				NavProgress:  navP,
				ToolActive:   toolActive,
				ToolProgress: toolP,
			})
			c := step.Cur
			for name, v := range map[string]float32{
				"AW": c.AW, "AGap": c.AGap, "BW": c.BW, "CGap": c.CGap, "CW": c.CW,
				"ABodyW": step.ABodyW, "CBodyW": step.CBodyW,
			} {
				if !isFinite32(v) || v < 0 {
					t.Fatalf("step %d invalid %s=%v (%+v)", i, name, v, step)
				}
			}
			sum := float64(c.AW) + float64(c.AGap) + float64(c.BW) + float64(c.CGap) + float64(c.CW)
			tol := max(0.5, float64(wb.Width)*1e-4)
			if sum > float64(wb.Width)+tol {
				t.Fatalf("step %d animated sum=%v exceeded width=%v (%+v)", i, sum, wb.Width, c)
			}
			if !navActive && !toolActive && math.Abs(sum-float64(wb.Width)) > tol {
				t.Fatalf("step %d settled sum=%v != width=%v (%+v)", i, sum, wb.Width, c)
			}

			sp := splitcore.PlanSidePane(splitcore.SidePaneInput{
				SinglePane:      pane == splitcore.WorkbenchNavigation,
				All:             wb.All,
				FrameVisible:    wb.ShowA || navActive,
				FrameActive:     navActive,
				NeedsLayerFlush: b%5 == 0,
				SlotWidth:       c.AW,
				BodyWidth:       step.ABodyW,
				IsLeft:          i%2 == 0,
				CollapseArmed:   b%3 == 0,
			})
			if !isFinite32(sp.SlotWidth) || sp.SlotWidth < 0 || !isFinite32(sp.BodyWidth) || sp.BodyWidth < 0 {
				t.Fatalf("PlanSidePane invalid dimensions: %+v", sp)
			}
			if sp.Mode == splitcore.SidePaneLayerFlush && (!sp.HideContent || sp.ShowArmedTint) {
				t.Fatalf("layer flush must hide content and suppress armed tint: %+v", sp)
			}
		}
	})
}
