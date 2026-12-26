package splitcore

import (
	"math"
	"testing"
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
		minPane, gutter := DividerMetrics(minSpace, gripSpace, ringOff, ringW)
		if !isFinite32(minPane) || minPane < 0 || !isFinite32(gutter) || gutter < 0 {
			t.Fatalf("invalid DividerMetrics: minPane=%v gutter=%v", minPane, gutter)
		}
		maxGutter32 := float32(min(2*float64(minPane)+1, math.MaxFloat32))
		if gutter > maxGutter32 {
			t.Fatalf("gutter=%v exceeded representable float32 upper bound %v", gutter, maxGutter32)
		}

		mode := SplitMode(modeRaw % 3)
		plan := ComputeSplitLayout(SplitInput{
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
		if mode == SplitBoth {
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
			ltr := ComputeDividerGeometry(sideW, hasSide, reset, minPane, plan.Width, gripSpace, false)
			rtl := ComputeDividerGeometry(sideW, hasSide, reset, minPane, plan.Width, gripSpace, true)
			for _, g := range []DividerGeometry{ltr, rtl} {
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

func FuzzShellSkeletonAndTitleBarPlatforms(f *testing.F) {
	f.Add(float32(1440), float32(1440), float32(34), float32(52), float32(38), float32(76), float32(12), float32(46), float32(260), float32(340), uint8(0), "darwin")
	f.Add(float32(390), float32(390), float32(0), float32(44), float32(0), float32(0), float32(0), float32(0), float32(220), float32(300), uint8(15), "windows")
	f.Add(float32(math.NaN()), float32(800), float32(math.Inf(1)), float32(-5), float32(math.NaN()), float32(-20), float32(math.Inf(1)), float32(math.NaN()), float32(math.Inf(1)), float32(-1), uint8(255), "wasip1")
	f.Add(float32(20), float32(20), float32(34), float32(52), float32(38), float32(76), float32(12), float32(46), float32(280), float32(340), uint8(7), "linux")

	f.Fuzz(func(t *testing.T, width, viewportW, tbH, railW, hdrH, macL, macR, btnW, navW, toolW float32, flags uint8, goos string) {
		pane := WorkbenchPane(flags & 3)
		hasTB := flags&4 != 0
		hasHdr := flags&8 != 0
		hasPrefs := flags&16 != 0
		navClosed := flags&32 != 0
		toolClosed := flags&64 != 0
		hasLead := flags&128 != 0

		base := ShellInput{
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
		ltr := PlanShell(base)
		base.RTL = true
		rtl := PlanShell(base)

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

		place := PlanShellPlacement(ltr.Bounded.Alloc, ltr.HeaderHeight, pane)
		if !isFinite32(place.C2Start) || !isFinite32(place.NavTop) || !isFinite32(place.BWidth) || place.BWidth < 0 {
			t.Fatalf("invalid ShellPlacement: %+v", place)
		}
		if pane != WorkbenchAll && (place.C2Start != 0 || place.NavTop != ltr.HeaderHeight) {
			t.Fatalf("single-pane placement violated header reachability: pane=%v place=%+v hdr=%v", pane, place, ltr.HeaderHeight)
		}

		// 3-platform TitleBar & WindowCaptionWidth invariants verified independently from (style, goos).
		for _, style := range []ChromeStyle{ChromeAuto, ChromeWindows, ChromeMac, ChromeWeb} {
			wantChrome := style
			if wantChrome != ChromeWindows && wantChrome != ChromeMac && wantChrome != ChromeWeb {
				switch goos {
				case "darwin":
					wantChrome = ChromeMac
				case "js", "wasip1":
					wantChrome = ChromeWeb
				default:
					wantChrome = ChromeWindows
				}
			}
			if got := ResolveChromeStyle(style, goos); got != wantChrome {
				t.Fatalf("ResolveChromeStyle(%v, %q) = %v, want %v", style, goos, got, wantChrome)
			}

			tb := PlanTitleBar(TitleBarInput{
				Chrome:            style,
				GOOS:              goos,
				Height:            tbH,
				RailWidth:         railW,
				SystemLeftInset:   macL,
				SystemRightInset:  macR,
				HasLeading:        hasLead,
				HasWindowControls: hasTB,
			})
			wantVisible := wantChrome != ChromeWeb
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
			if wantChrome == ChromeMac {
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
			if wantChrome == ChromeWindows {
				if tb.MacLeftInset != 0 || tb.MacRightInset != 0 || tb.ShowMacRightSpacer {
					t.Fatalf("ChromeWindows must not reserve mac insets: %+v", tb)
				}
				if tb.ShowWindowControls != hasTB || tb.LeadingAlignsToRail != hasLead {
					t.Fatalf("ChromeWindows flags mismatch: %+v (hasTB=%v hasLead=%v)", tb, hasTB, hasLead)
				}
			}
		}

		capW := WindowCaptionWidth(btnW)
		if !isFinite32(capW) || capW <= 0 {
			t.Fatalf("invalid WindowCaptionWidth(%v) = %v", btnW, capW)
		}
	})
}

func FuzzRevealChoreographyAndSidePane(f *testing.F) {
	f.Add(float32(1000), float32(220), float32(300), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add(float32(220), float32(100), float32(100), []byte{1, 1, 2, 3, 0, 2, 4, 5})
	f.Add(float32(0), float32(math.NaN()), float32(math.Inf(1)), []byte{0, 3, 7, 15, 31})

	f.Fuzz(func(t *testing.T, width, navW, toolW float32, steps []byte) {
		var st RevealState
		for i := 0; i < len(steps) && i < 48; i++ {
			b := steps[i]
			pane := WorkbenchPane(b & 3)
			navClosed := b&4 != 0
			toolClosed := b&8 != 0
			reduce := b&16 != 0
			forceSnap := b&32 != 0
			navActive := !reduce && !forceSnap && (b&64 != 0)
			toolActive := !reduce && !forceSnap && (b&128 != 0)

			wb := PlanShell(ShellInput{
				Width:         width,
				ViewportWidth: 1000,
				MinPane:       40,
				Pane:          pane,
				NavClosed:     navClosed,
				ToolClosed:    toolClosed,
				NavSaved:      navW,
				HasNavSaved:   true,
				ToolSaved:     toolW,
				HasToolSaved:  true,
				Bounds: WorkbenchBoundsInput{
					NavigationMin:   120,
					ToolMin:         160,
					ConversationMin: 200,
				},
			})

			p := st.Prepare(RevealPrepareInput{
				Width:        wb.WorkspaceWidth,
				Pane:         pane,
				NavFitted:    wb.Bounded.NavIndependentFitted,
				ToolFitted:   wb.Bounded.ToolIndependentFitted,
				ShowA:        wb.ShowA,
				ShowC:        wb.ShowC,
				ReduceMotion: reduce,
				ForceSnap:    forceSnap,
				Target:       wb.Bounded.Alloc,
			})
			navP := float32(b&0x0f) / 15.0
			toolP := float32((b>>4)&0x0f) / 15.0
			step := st.Finish(p, RevealFinishInput{
				NavActive:    navActive,
				NavProgress:  navP,
				ToolActive:   toolActive,
				ToolProgress: toolP,
			})
			c := step.Cur
			if p.GlobalSnap && (c != p.target || step.HideNavVisual || step.HideToolVisual) {
				t.Fatalf("step %d failed to snap: %+v", i, step)
			}
			if step.ABodyW < c.AW || step.CBodyW < c.CW {
				t.Fatalf("step %d uncovered slot: %+v", i, step)
			}
			for name, v := range map[string]float32{
				"AW": c.AW, "AGap": c.AGap, "BW": c.BW, "CGap": c.CGap, "CW": c.CW,
				"ABodyW": step.ABodyW, "CBodyW": step.CBodyW,
			} {
				if !isFinite32(v) || v < 0 {
					t.Fatalf("step %d invalid %s=%v (%+v)", i, name, v, step)
				}
			}
			sum := float64(c.AW) + float64(c.AGap) + float64(c.BW) + float64(c.CGap) + float64(c.CW)
			tol := max(0.5, float64(wb.WorkspaceWidth)*1e-4)
			if sum > float64(wb.WorkspaceWidth)+tol {
				t.Fatalf("step %d animated sum=%v exceeded width=%v (%+v)", i, sum, wb.WorkspaceWidth, c)
			}
			if !navActive && !toolActive && math.Abs(sum-float64(wb.WorkspaceWidth)) > tol {
				t.Fatalf("step %d settled sum=%v != width=%v (%+v)", i, sum, wb.WorkspaceWidth, c)
			}

			sp := PlanSidePane(SidePaneInput{
				SinglePane:      pane == WorkbenchNavigation,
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
			if sp.Mode == SidePaneLayerFlush && (!sp.HideContent || sp.ShowArmedTint) {
				t.Fatalf("layer flush must hide content and suppress armed tint: %+v", sp)
			}
		}
	})
}
