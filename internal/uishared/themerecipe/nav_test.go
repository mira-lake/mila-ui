package themerecipe_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func synthTokens(mode theme.AppearanceMode, hc, flat, strong, stroke, suppressShadows, reduceTrans bool) theme.Tokens {
	tok := *theme.Resolve(mode, hc)
	tok.Mode = mode
	tok.HighContrast = hc
	tok.Traits.FlatRestingSurfaces = flat
	tok.Traits.StrongBorders = strong
	tok.Traits.StrokeElevation = stroke
	tok.Traits.SuppressShadows = suppressShadows
	tok.ReduceTransparency = reduceTrans
	return tok
}

func TestNavRecipesNilSafe(t *testing.T) {
	if got := themerecipe.StackPanelSurface(nil, true, 2); got != (s.Attr{}) {
		t.Fatalf("StackPanelSurface(nil) = %v", got)
	}
	if got := themerecipe.FloatingPanelBorderOverride(nil); got != (s.Attr{}) {
		t.Fatalf("FloatingPanelBorderOverride(nil) = %v", got)
	}
	if got := themerecipe.ListInsetSurface(nil); got != (s.Color{}) {
		t.Fatalf("ListInsetSurface(nil) = %v", got)
	}
	if got := themerecipe.ChromeSurface(nil); got != (s.Color{}) {
		t.Fatalf("ChromeSurface(nil) = %v", got)
	}
	if got := themerecipe.StrokeBorderWidth(nil); got != 0 {
		t.Fatalf("StrokeBorderWidth(nil) = %v", got)
	}
	tone := theme.Resolve(theme.AppearanceLight, false).Status.Info
	if bg, border := themerecipe.ActivePillColors(nil, tone); bg != tone.Surface || border != tone.Border {
		t.Fatalf("ActivePillColors(nil) = %v, %v", bg, border)
	}
	if a, b := themerecipe.NeutralAccentPair(nil); a != (s.Color{}) || b != (s.Color{}) {
		t.Fatalf("NeutralAccentPair(nil) = %v, %v", a, b)
	}
	if got := themerecipe.SelectableRowAttr(nil, true, false, false); got != (s.Attr{}) {
		t.Fatalf("SelectableRowAttr(nil) = %v", got)
	}
	if got := themerecipe.PathRowSelectionMark(nil, 0, 0, 100, 32, false); got.Draw {
		t.Fatalf("PathRowSelectionMark(nil) drew: %+v", got)
	}
	if got := themerecipe.ConfirmActionStyle(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("ConfirmActionStyle(nil) = %v", got)
	}
	if got := themerecipe.StrokeSelectionOutline(nil); got.Draw || got.Color != (s.Color{}) {
		t.Fatalf("StrokeSelectionOutline(nil) = %+v", got)
	}
	if got := themerecipe.StrokeControlRadius(nil); got != (s.Attr{}) {
		t.Fatalf("StrokeControlRadius(nil) = %v", got)
	}
	if got := themerecipe.FlatSelectedRowOverlay(nil, nil, theme.SelectionTokens{}, s.Color{}, s.Color{}, false, false); got != (themerecipe.FlatSelectedRowOverlayPlan{}) {
		t.Fatalf("FlatSelectedRowOverlay(nil) = %+v", got)
	}
	if got := themerecipe.GripRestingFill(nil, false); got != (s.Color{}) {
		t.Fatalf("GripRestingFill(nil) = %v", got)
	}
	if got := themerecipe.DisclosureHoverMark(nil, 0, 0, 100, 32, 6, false, false); got.Draw {
		t.Fatalf("DisclosureHoverMark(nil) drew: %+v", got)
	}
	if got := themerecipe.StackedValuePillAttr(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("StackedValuePillAttr(nil) = %v", got)
	}
	if got := themerecipe.ResetActionAttr(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("ResetActionAttr(nil) = %v", got)
	}
	if got := themerecipe.SubNavPill(nil, true, false); got != (themerecipe.SubNavPillPlan{}) {
		t.Fatalf("SubNavPill(nil) = %+v", got)
	}
	if got := themerecipe.SubNavCountBadge(nil); got.DrawPlainCount {
		t.Fatalf("SubNavCountBadge(nil) = %+v", got)
	}
	if got := themerecipe.SubNavTabPerimeter(nil, true, false, false, true, false); got != (s.Color{}) {
		t.Fatalf("SubNavTabPerimeter(nil) = %v", got)
	}
	if got := themerecipe.PluckedTabSeam(nil, true); got != (s.Color{}) {
		t.Fatalf("PluckedTabSeam(nil) = %v", got)
	}
	if got := themerecipe.PluckedTabWidths(nil); got != (themerecipe.TabStrokeWidths{Selected: 2, Inactive: 1.5}) {
		t.Fatalf("PluckedTabWidths(nil) = %+v", got)
	}
	if got := themerecipe.SelectedTabBackground(nil, false, false, false, false, false); got != (s.Color{}) {
		t.Fatalf("SelectedTabBackground(nil) = %v", got)
	}
	if got := themerecipe.DeckTabIdleBorder(nil, false, true, false); got != s.Transparent {
		t.Fatalf("DeckTabIdleBorder(nil) = %v", got)
	}
	if got := themerecipe.TabStripSeam(nil); got != (s.Color{}) {
		t.Fatalf("TabStripSeam(nil) = %v", got)
	}
	fg := s.RGB(10, 20, 30)
	if got := themerecipe.AnimatedPillSelectedMarkInk(nil, fg, s.Color{}); got != fg {
		t.Fatalf("AnimatedPillSelectedMarkInk(nil) = %v", got)
	}
	if got := themerecipe.SolidTagFace(nil, tone, true, false); got.Bg != tone.Fill || got.Fg != tone.OnFill {
		t.Fatalf("SolidTagFace(nil) = %+v", got)
	}
	if got := themerecipe.UndoPendingIconAttr(nil); got != (s.Attr{}) {
		t.Fatalf("UndoPendingIconAttr(nil) = %v", got)
	}
	if got := themerecipe.UndoActiveBorder(nil, false, false, true, true, false, true, false); got != s.Transparent {
		t.Fatalf("UndoActiveBorder(nil) = %v", got)
	}
	if got := themerecipe.UndoRetractColors(nil, false, false, true, true, false, false); got != (themerecipe.UndoRetractPlan{WellBg: s.Transparent, WellBorder: s.Transparent, StrokeBorder: s.Transparent}) {
		t.Fatalf("UndoRetractColors(nil) = %+v", got)
	}
	if got := themerecipe.ToolbarFilterAttr(nil, toolbarcore.FilterFaceInput{}); got != (s.Attr{}) {
		t.Fatalf("ToolbarFilterAttr(nil) = %v", got)
	}
	if got := themerecipe.ToolbarFilterCutout(nil, toolbarcore.FilterFaceInput{}, fg); got != fg {
		t.Fatalf("ToolbarFilterCutout(nil) = %v", got)
	}
	if got := themerecipe.ToolbarFilterWash(nil, toolbarcore.FilterFaceInput{}); got.Draw {
		t.Fatalf("ToolbarFilterWash(nil) = %+v", got)
	}
	if u, r := themerecipe.ToolbarFilterOverlay(nil, toolbarcore.FilterFaceInput{}, 0, 0, 80, 28); u.Draw || r.DrawHalo || r.DrawFocus {
		t.Fatalf("ToolbarFilterOverlay(nil) = %+v, %+v", u, r)
	}
	if got := themerecipe.ToolbarOverflowTriggerAttr(nil, true, true, false, false); got != (s.Attr{}) {
		t.Fatalf("ToolbarOverflowTriggerAttr(nil) = %v", got)
	}
	if got := themerecipe.ControlFocusRing(nil, -3); !got.NativeRing || got.Offset != -3 {
		t.Fatalf("ControlFocusRing(nil) = %+v", got)
	}
	if got := themerecipe.StrokeFocusRingOverlay(nil, 0, 0, 28, 28, 6); got.DrawFocus || got.DrawHalo {
		t.Fatalf("StrokeFocusRingOverlay(nil) = %+v", got)
	}
}

func TestSurfaceAndPillRecipesSyntheticTokens(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack, ""} {
		for _, hc := range []bool{false, true} {
			for _, flat := range []bool{false, true} {
				for _, stroke := range []bool{false, true} {
					for _, suppress := range []bool{false, true} {
						for _, reduceTrans := range []bool{false, true} {
							tok := synthTokens(mode, hc, flat, hc || stroke, stroke, suppress, reduceTrans)
							tok.Surface.Inset = s.P3(0.2, 0.25, 0.3)
							tok.Surface.Subtle = s.RGB(240, 239, 235)
							tok.Text.Primary = s.Palette.Accent

							// ListInsetSurface: exact Dark -> Inset, otherwise Canvas.
							wantList := tok.Surface.Canvas
							if mode == theme.AppearanceDark {
								wantList = tok.Surface.Inset
							}
							if got := themerecipe.ListInsetSurface(&tok); got != wantList {
								t.Fatalf("ListInsetSurface(%q) = %v, want %v", mode, got, wantList)
							}

							// ChromeSurface: Dark -> Inset else Subtle, then RestingSurface.
							wantFill := tok.Surface.Subtle
							if mode == theme.AppearanceDark {
								wantFill = tok.Surface.Inset
							}
							if got, want := themerecipe.ChromeSurface(&tok), tok.RestingSurface(wantFill); got != want {
								t.Fatalf("ChromeSurface(%q, flat=%t) = %v, want %v", mode, flat, got, want)
							}

							// StrokeBorderWidth: 1 iff StrokeElevation.
							wantW := float32(0)
							if stroke {
								wantW = 1
							}
							if got := themerecipe.StrokeBorderWidth(&tok); got != wantW {
								t.Fatalf("StrokeBorderWidth(stroke=%t) = %v, want %v", stroke, got, wantW)
							}

							// ActivePillColors: F -> ActivePill/Frame, else tone.
							tone := tok.Status.Warning
							wantBG, wantBorder := tone.Surface, tone.Border
							if flat {
								wantBG, wantBorder = tok.Surface.ActivePill, tok.Border.Frame
							}
							if bg, bd := themerecipe.ActivePillColors(&tok, tone); bg != wantBG || bd != wantBorder {
								t.Fatalf("ActivePillColors(flat=%t) = (%v,%v), want (%v,%v)", flat, bg, bd, wantBG, wantBorder)
							}

							// NeutralAccentPair: non-light -> (Primary, Primary), light -> (Primary, InlineText).
							wantLit := tok.Text.Primary
							if mode == theme.AppearanceLight {
								wantLit = tok.Action.InlineText
							}
							if base, lit := themerecipe.NeutralAccentPair(&tok); base != tok.Text.Primary || lit != wantLit {
								t.Fatalf("NeutralAccentPair(%q) = (%v,%v), want (%v,%v)", mode, base, lit, tok.Text.Primary, wantLit)
							}

							// FloatingPanelBorderOverride: only !S && HC.
							wantOv := s.Attr{}
							if !stroke && hc {
								wantOv = s.BorderColor(tok.Border.Strong)
							}
							if got := themerecipe.FloatingPanelBorderOverride(&tok); got != wantOv {
								t.Fatalf("FloatingPanelBorderOverride(stroke=%t,hc=%t) mismatch", stroke, hc)
							}

							// StackPanelSurface: tucked and untucked across depths.
							for _, tucked := range []bool{false, true} {
								for _, depth := range []int{0, 1, 2} {
									got := themerecipe.StackPanelSurface(&tok, tucked, depth)
									if got == (s.Attr{}) {
										t.Fatalf("StackPanelSurface(mode=%q,hc=%t,stroke=%t,tucked=%t,depth=%d) returned empty attr", mode, hc, stroke, tucked, depth)
									}
								}
							}
							if tok.Traits.StrokeElevation {
								resolved := theme.Resolve(theme.AppearanceBlack, hc)
								if got, want := themerecipe.StackPanelSurface(resolved, true, 1), resolved.FrameStyle(resolved.Radius.Panel, false, false); got != want {
									t.Fatalf("StackPanelSurface(black,hc=%t,tucked) did not reuse precompiled FrameStyle", hc)
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestSelectionAndSettingsRecipesEquivalence(t *testing.T) {
	native := ui.DarkTheme()
	native.Accent = s.RGB(20, 140, 220)

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, flat := range []bool{false, true} {
				for _, stroke := range []bool{false, true} {
					tok := synthTokens(mode, hc, flat, hc || stroke, stroke, stroke, false)

					// StrokeSelectionOutline: independent of StrongBorders; follows StrokeElevation even with transparent Border.
					tokTrans := tok
					tokTrans.Selection.Border = s.Transparent
					if out := themerecipe.StrokeSelectionOutline(&tokTrans); out.Draw != stroke || (stroke && out.Color != s.Transparent) {
						t.Fatalf("StrokeSelectionOutline(stroke=%t) = %+v", stroke, out)
					}

					// PathRowSelectionMark: LTR and RTL geometry + short row clamp.
					for _, rtl := range []bool{false, true} {
						m := themerecipe.PathRowSelectionMark(&tok, 10, 20, 120, 34, rtl)
						if m.Draw != stroke {
							t.Fatalf("PathRowSelectionMark draw=%t, want %t", m.Draw, stroke)
						}
						if stroke {
							wantX := float32(13)
							if rtl {
								wantX = 124
							}
							if m.X != wantX || m.Y != 25 || m.W != 3 || m.H != 24 || m.Radius != 1.5 || m.Color != tok.Selection.Mark {
								t.Fatalf("PathRowSelectionMark(rtl=%t) = %+v", rtl, m)
							}
						}
					}
					shortMark := themerecipe.PathRowSelectionMark(&tok, 0, 0, 40, 8, false)
					if stroke && (shortMark.Y != 8*0.22 || shortMark.H != 8-2*(8*0.22)) {
						t.Fatalf("short PathRowSelectionMark = %+v", shortMark)
					}

					// DisclosureHoverMark: flat vs card, LTR vs RTL.
					for _, flatSurf := range []bool{false, true} {
						for _, rtl := range []bool{false, true} {
							m := themerecipe.DisclosureHoverMark(&tok, 10, 20, 100, 32, 6, flatSurf, rtl)
							if m.Draw != stroke {
								t.Fatalf("DisclosureHoverMark draw=%t, want %t", m.Draw, stroke)
							}
							if stroke {
								wantX := float32(11.5)
								if rtl {
									wantX = 107
								}
								if flatSurf {
									if rtl {
										wantX = 108.5
									} else {
										wantX = 10
									}
								}
								if m.X != wantX || m.Y != 26 || m.W != 1.5 || m.H != 20 || m.Radius != 0.75 || m.Color != tok.Border.Control {
									t.Fatalf("DisclosureHoverMark(flat=%t,rtl=%t) = %+v", flatSurf, rtl, m)
								}
							}
						}
					}

					// SubNavPill: border guard and vertical mark inset.
					for _, vert := range []bool{false, true} {
						for _, dis := range []bool{false, true} {
							p := themerecipe.SubNavPill(&tok, vert, dis)
							wantBorder := !stroke || !vert
							wantInset := float32(3)
							if stroke {
								wantInset = 2
							}
							if p.DrawBorder != wantBorder || p.MarkInset != wantInset {
								t.Fatalf("SubNavPill(stroke=%t,vert=%t,dis=%t) = %+v", stroke, vert, dis, p)
							}
						}
					}

					// SubNavCountBadge: exact FlatRestingSurfaces.
					if cb := themerecipe.SubNavCountBadge(&tok); cb.DrawPlainCount != flat {
						t.Fatalf("SubNavCountBadge(flat=%t) = %+v", flat, cb)
					}

					// SubNavTabPerimeter & DeckTabIdleBorder vs buttonface.ResolveActionFace.
					for _, vert := range []bool{false, true} {
						for _, active := range []bool{false, true} {
							for _, dis := range []bool{false, true} {
								for _, hov := range []bool{false, true} {
									for _, prs := range []bool{false, true} {
										got := themerecipe.SubNavTabPerimeter(&tok, vert, active, dis, hov, prs)
										var want s.Color
										if !dis && stroke && (vert || !active) {
											want = buttonface.ResolveActionFace(&tok, buttonface.Quiet, false, false, dis, hov, prs).Border
										}
										if (got.A != 0) != (want.A != 0) || (got.A != 0 && got != want) {
											t.Fatalf("SubNavTabPerimeter mismatch: got=%v want=%v", got, want)
										}
									}
								}
							}
						}
					}
					for _, dis := range []bool{false, true} {
						for _, hov := range []bool{false, true} {
							for _, prs := range []bool{false, true} {
								got := themerecipe.DeckTabIdleBorder(&tok, dis, hov, prs)
								want := s.Transparent
								switch {
								case stroke && (hov || prs):
									want = buttonface.ResolveActionFace(&tok, buttonface.Quiet, false, false, dis, hov, prs).Border
								case prs:
									want = tok.Action.GhostBorderPressed
								case hov && tok.Selection.Outline.A != 0:
									want = tok.Action.GhostBorderHover
								}
								if got != want {
									t.Fatalf("DeckTabIdleBorder(stroke=%t,hc=%t,dis=%t,hov=%t,prs=%t) = %v, want %v", stroke, hc, dis, hov, prs, got, want)
								}
							}
						}
					}

					// FlatSelectedRowOverlay: custom accent with native override.
					accent := s.Palette.Accent
					ov := themerecipe.FlatSelectedRowOverlay(&tok, native, tok.Selection, accent, tok.Surface.Canvas, true, false)
					if !stroke {
						if ov.Edge != (s.Color{}) || ov.MarkInset != 0 {
							t.Fatalf("non-stroke FlatSelectedRowOverlay = %+v", ov)
						}
					} else {
						bg := theme.Composite(paintutil.Color(native, tok.Selection.SurfaceHover), paintutil.Color(native, tok.Surface.Canvas))
						wantEdge := paintutil.Color(native, paintutil.FitInk(
							paintutil.Color(tok.Native, tok.Selection.Border),
							paintutil.Color(tok.Native, bg),
							theme.ContrastNonText+0.05,
							paintutil.Color(tok.Native, tok.Selection.Mark),
						))
						if ov.Edge != wantEdge || ov.MarkInset != 2 {
							t.Fatalf("stroke FlatSelectedRowOverlay = %+v, want edge=%v inset=2", ov, wantEdge)
						}
					}

					// GripRestingFill: non-light && !flatSurface -> Surface.Inset, else Transparent.
					for _, flatSurf := range []bool{false, true} {
						want := s.Transparent
						if mode != theme.AppearanceLight && !flatSurf {
							want = tok.Surface.Inset
						}
						if got := themerecipe.GripRestingFill(&tok, flatSurf); got != want {
							t.Fatalf("GripRestingFill(%q, flat=%t) = %v, want %v", mode, flatSurf, got, want)
						}
					}

					// ConfirmActionStyle: empty when !willCreate && !flat.
					if !flat && themerecipe.ConfirmActionStyle(&tok, false, false) != (s.Attr{}) {
						t.Fatalf("ConfirmActionStyle non-create non-flat should be empty")
					}
					if flat && themerecipe.ConfirmActionStyle(&tok, false, false) == (s.Attr{}) {
						t.Fatalf("ConfirmActionStyle flat should return style override")
					}

					// StrokeControlRadius: Radius.Control iff stroke.
					wantRad := s.Attr{}
					if stroke {
						wantRad = s.Radius(tok.Radius.Control)
					}
					if got := themerecipe.StrokeControlRadius(&tok); got != wantRad {
						t.Fatalf("StrokeControlRadius(stroke=%t) mismatch", stroke)
					}
				}
			}
		}
	}
}

func TestTabsTagUndoAndToolbarRecipes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			for _, flat := range []bool{false, true} {
				for _, stroke := range []bool{false, true} {
					tok := synthTokens(mode, hc, flat, hc || stroke, stroke, stroke, false)

					// PluckedTabSeam & TabStripSeam.
					for _, compact := range []bool{false, true} {
						want := tok.Border.Subtle
						if stroke || (compact && mode == theme.AppearanceDark) {
							want = tok.Border.Hairline
						}
						if got := themerecipe.PluckedTabSeam(&tok, compact); got != want {
							t.Fatalf("PluckedTabSeam(%q,stroke=%t,compact=%t) = %v, want %v", mode, stroke, compact, got, want)
						}
					}
					wantStrip := tok.Border.Hairline
					if mode == theme.AppearanceLight {
						wantStrip = tok.Border.Subtle
					}
					if got := themerecipe.TabStripSeam(&tok); got != wantStrip {
						t.Fatalf("TabStripSeam(%q) = %v, want %v", mode, got, wantStrip)
					}

					// PluckedTabWidths.
					w := themerecipe.PluckedTabWidths(&tok)
					if hc && (w.Selected != 2.25 || w.Inactive != 1.75) {
						t.Fatalf("PluckedTabWidths(hc=true) = %+v", w)
					}
					if !hc && (w.Selected != 2 || w.Inactive != 1.5) {
						t.Fatalf("PluckedTabWidths(hc=false) = %+v", w)
					}

					// SelectedTabBackground: Line + flat vs non-Line vs Plucked.
					if got := themerecipe.SelectedTabBackground(&tok, true, false, false, true, false); flat && got != tok.Surface.Hover || !flat && got != tok.Selection.SurfaceHover {
						t.Fatalf("SelectedTabBackground(line,flat=%t,hov) = %v", flat, got)
					}
					if got := themerecipe.SelectedTabBackground(&tok, false, true, false, true, true); got != s.Transparent {
						t.Fatalf("SelectedTabBackground(plucked) = %v", got)
					}

					// AnimatedPillSelectedMarkInk: transparent bg falls back to RestingSurface(Inset).
					fg := tok.Text.Primary
					wantTrans := fg.Mix(tok.RestingSurface(tok.Surface.Inset), .24)
					if got := themerecipe.AnimatedPillSelectedMarkInk(&tok, fg, s.Transparent); got != wantTrans {
						t.Fatalf("AnimatedPillSelectedMarkInk(transparent) = %v, want %v", got, wantTrans)
					}
					solidBG := tok.Selection.Surface
					if solidBG.A != 0 {
						if got := themerecipe.AnimatedPillSelectedMarkInk(&tok, fg, solidBG); got != fg.Mix(solidBG, .24) {
							t.Fatalf("AnimatedPillSelectedMarkInk(opaque) = %v, want %v", got, fg.Mix(solidBG, .24))
						}
					}

					// SolidTagFace: non-light default warning uses Mark/Canvas + FitInk AAA.
					wt := tok.Status.Warning
					st := themerecipe.SolidTagFace(&tok, wt, true, false)
					if mode != theme.AppearanceLight {
						wantPress := paintutil.FitInk(wt.Fill, tok.Surface.Canvas, theme.ContrastAAA, wt.Mark)
						if st.Bg != wt.Mark || st.Fg != tok.Surface.Canvas || st.Edge != wt.Mark || st.HoverBg != wt.Text || st.PressBg != wantPress {
							t.Fatalf("SolidTagFace(%q,warning) = %+v", mode, st)
						}
					} else if st.Bg != wt.Fill || st.Fg != wt.OnFill {
						t.Fatalf("SolidTagFace(light,warning) = %+v", st)
					}
					// Custom color always uses standard solid fill even on dark warning.
					stCustom := themerecipe.SolidTagFace(&tok, wt, true, true)
					if stCustom.Bg != wt.Fill || stCustom.Fg != wt.OnFill {
						t.Fatalf("SolidTagFace(custom) = %+v", stCustom)
					}

					// UndoActiveBorder & UndoRetractColors.
					if got := themerecipe.UndoActiveBorder(&tok, false, false, true, true, true, false, false); got != tok.Status.Success.Border {
						t.Fatalf("UndoActiveBorder(succeeded) = %v", got)
					}
					retract := themerecipe.UndoRetractColors(&tok, false, false, true, true, false, false)
					if stroke && (retract.WellBorder != tok.Border.Subtle || retract.WellBg != s.Transparent) {
						t.Fatalf("UndoRetractColors(stroke=true) = %+v", retract)
					}
					if !stroke && (retract.WellBg != tok.Action.GhostPressed || retract.WellBorder != s.Transparent) {
						t.Fatalf("UndoRetractColors(stroke=false) = %+v", retract)
					}

					// ControlFocusRing & StrokeFocusRingOverlay.
					ringPlan := themerecipe.ControlFocusRing(&tok, -3)
					if ringPlan.NativeRing != !stroke || ringPlan.Color != tok.Focus.Ring || ringPlan.Offset != -3 {
						t.Fatalf("ControlFocusRing(stroke=%t) = %+v", stroke, ringPlan)
					}
					ovRing := themerecipe.StrokeFocusRingOverlay(&tok, 4, 8, 40, 28, tok.Radius.Control)
					if ovRing.DrawFocus != stroke {
						t.Fatalf("StrokeFocusRingOverlay(stroke=%t) = %+v", stroke, ovRing)
					}

					// ToolbarFilterOverlay: selected+focused vs unselected+focused vs NaN guard.
					fin := toolbarcore.FilterFaceInput{Selected: true, FocusVisible: true}
					u, r := themerecipe.ToolbarFilterOverlay(&tok, fin, 10, 10, 80, 28)
					if !u.Draw || r.DrawFocus != stroke {
						t.Fatalf("ToolbarFilterOverlay(selected,stroke=%t) = %+v, %+v", stroke, u, r)
					}
					finUn := toolbarcore.FilterFaceInput{Selected: false, FocusVisible: true}
					uUn, rUn := themerecipe.ToolbarFilterOverlay(&tok, finUn, 10, 10, 80, 28)
					if uUn.Draw || rUn.DrawFocus != stroke {
						t.Fatalf("ToolbarFilterOverlay(unselected,stroke=%t) = %+v, %+v", stroke, uUn, rUn)
					}
					uNaN, rNaN := themerecipe.ToolbarFilterOverlay(&tok, fin, float32(math.NaN()), 10, 80, 28)
					if uNaN.Draw || rNaN.DrawFocus {
						t.Fatalf("ToolbarFilterOverlay(NaN) drew: %+v, %+v", uNaN, rNaN)
					}

					// ToolbarInlineFace / SwitchFace / OverflowRow equivalence with toolbarcore.
					pal := toolbarcore.InlineFacePalette{
						SurfaceCanvas:           colorcore.RGBA8{R: 1, G: 2, B: 3, A: 255},
						SurfaceBase:             colorcore.RGBA8{R: 10, G: 11, B: 12, A: 255},
						SurfaceRaised:           colorcore.RGBA8{R: 20, G: 21, B: 22, A: 255},
						SurfaceHover:            colorcore.RGBA8{R: 30, G: 31, B: 32, A: 255},
						SurfacePressed:          colorcore.RGBA8{R: 40, G: 41, B: 42, A: 255},
						BorderSubtle:            colorcore.RGBA8{R: 50, G: 51, B: 52, A: 255},
						TextPrimary:             colorcore.RGBA8{R: 240, G: 241, B: 242, A: 255},
						SelectionSurface:        colorcore.RGBA8{R: 60, G: 61, B: 62, A: 255},
						SelectionSurfaceHover:   colorcore.RGBA8{R: 70, G: 71, B: 72, A: 255},
						SelectionSurfacePressed: colorcore.RGBA8{R: 80, G: 81, B: 82, A: 255},
						SelectionBorder:         colorcore.RGBA8{R: 90, G: 91, B: 92, A: 255},
						SelectionMark:           colorcore.RGBA8{R: 100, G: 101, B: 102, A: 255},
						SelectionText:           colorcore.RGBA8{R: 250, G: 251, B: 252, A: 255},
					}
					inInline := toolbarcore.InlineFaceInput{Variant: toolbarcore.VariantSubtle, Chrome: true}
					gotInline := themerecipe.ToolbarInlineFace(&tok, pal, inInline)
					wantInline := toolbarcore.ResolveInlineFace(pal, toolbarcore.InlineFaceInput{
						Variant:         toolbarcore.VariantSubtle,
						Chrome:          true,
						DarkMode:        mode == theme.AppearanceDark,
						StrokeElevation: stroke,
					})
					if gotInline.Cutout != theme.SRGBA8(wantInline.Cutout.R, wantInline.Cutout.G, wantInline.Cutout.B, wantInline.Cutout.A) {
						t.Fatalf("ToolbarInlineFace cutout mismatch in %q", mode)
					}
					gotSwitch := themerecipe.ToolbarSwitchFace(&tok, pal, toolbarcore.SwitchFaceInput{Subtle: true, Chrome: true})
					wantSwitch := toolbarcore.ResolveSwitchFace(pal, toolbarcore.SwitchFaceInput{
						Subtle:   true,
						Chrome:   true,
						DarkMode: mode == theme.AppearanceDark,
					})
					if gotSwitch.Cutout != theme.SRGBA8(wantSwitch.Cutout.R, wantSwitch.Cutout.G, wantSwitch.Cutout.B, wantSwitch.Cutout.A) {
						t.Fatalf("ToolbarSwitchFace cutout mismatch in %q", mode)
					}
					op := toolbarcore.OverflowFacePalette{
						TextPrimary:    pal.TextPrimary,
						TextMuted:      pal.BorderSubtle,
						SurfaceOverlay: pal.SurfaceBase,
						SurfaceCanvas:  pal.SurfaceCanvas,
						SurfaceHover:   pal.SurfaceHover,
						SurfacePressed: pal.SurfacePressed,
						SurfaceInset:   pal.SurfaceRaised,
						DangerText:     colorcore.RGBA8{R: 220, G: 50, B: 50, A: 255},
						DangerFill:     colorcore.RGBA8{R: 200, G: 30, B: 30, A: 255},
						OnDangerFill:   colorcore.RGBA8{R: 255, G: 255, B: 255, A: 255},
						DangerOnFill:   colorcore.RGBA8{R: 255, G: 255, B: 255, A: 255},
						SelectionMark:  pal.SelectionMark,
					}
					gotRow := themerecipe.ToolbarOverflowRow(&tok, op, toolbarcore.OverflowFaceInput{Danger: true, Highlighted: true})
					wantRow := toolbarcore.ResolveOverflowFace(op, toolbarcore.OverflowFaceInput{
						Danger:             true,
						Highlighted:        true,
						FlatResting:        flat,
						ContrastNormalText: theme.ContrastNormalText,
					})
					if gotRow.Mark != theme.SRGBA8(wantRow.Mark.R, wantRow.Mark.G, wantRow.Mark.B, wantRow.Mark.A) {
						t.Fatalf("ToolbarOverflowRow mark mismatch (flat=%t)", flat)
					}
				}
			}
		}
	}
}

func TestNavRecipesZeroAllocations(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	black := theme.Resolve(theme.AppearanceBlack, false)
	tone := dark.Status.Warning
	fin := toolbarcore.FilterFaceInput{Selected: true, Hovered: true, FocusVisible: true}

	cases := []struct {
		name string
		fn   func()
	}{
		{"StackPanelSurface/OLEDTucked", func() { _ = themerecipe.StackPanelSurface(black, true, 1) }},
		{"FloatingPanelBorderOverride/NoOp", func() { _ = themerecipe.FloatingPanelBorderOverride(light) }},
		{"ListInsetSurface", func() { _ = themerecipe.ListInsetSurface(dark) }},
		{"ChromeSurface", func() { _ = themerecipe.ChromeSurface(dark) }},
		{"StrokeBorderWidth", func() { _ = themerecipe.StrokeBorderWidth(black) }},
		{"ActivePillColors", func() { _, _ = themerecipe.ActivePillColors(black, tone) }},
		{"NeutralAccentPair", func() { _, _ = themerecipe.NeutralAccentPair(light) }},
		{"PathRowSelectionMark", func() { _ = themerecipe.PathRowSelectionMark(black, 0, 0, 120, 34, false) }},
		{"ConfirmActionStyle/NoOp", func() { _ = themerecipe.ConfirmActionStyle(light, false, false) }},
		{"StrokeSelectionOutline", func() { _ = themerecipe.StrokeSelectionOutline(black) }},
		{"StrokeControlRadius/NoOp", func() { _ = themerecipe.StrokeControlRadius(light) }},
		{"FlatSelectedRowOverlay", func() {
			_ = themerecipe.FlatSelectedRowOverlay(black, black.Native, black.Selection, s.Color{}, black.Surface.Canvas, true, false)
		}},
		{"GripRestingFill", func() { _ = themerecipe.GripRestingFill(dark, false) }},
		{"DisclosureHoverMark", func() { _ = themerecipe.DisclosureHoverMark(black, 0, 0, 120, 32, 6, false, false) }},
		{"SubNavPill", func() { _ = themerecipe.SubNavPill(black, true, false) }},
		{"SubNavCountBadge", func() { _ = themerecipe.SubNavCountBadge(black) }},
		{"SubNavTabPerimeter", func() { _ = themerecipe.SubNavTabPerimeter(black, true, false, false, true, false) }},
		{"PluckedTabSeam", func() { _ = themerecipe.PluckedTabSeam(dark, true) }},
		{"PluckedTabWidths", func() { _ = themerecipe.PluckedTabWidths(black) }},
		{"SelectedTabBackground", func() { _ = themerecipe.SelectedTabBackground(black, true, false, false, true, false) }},
		{"DeckTabIdleBorder", func() { _ = themerecipe.DeckTabIdleBorder(black, false, true, false) }},
		{"TabStripSeam", func() { _ = themerecipe.TabStripSeam(dark) }},
		{"AnimatedPillSelectedMarkInk", func() { _ = themerecipe.AnimatedPillSelectedMarkInk(dark, dark.Text.Primary, s.Transparent) }},
		{"SolidTagFace", func() { _ = themerecipe.SolidTagFace(dark, tone, true, false) }},
		{"UndoActiveBorder", func() { _ = themerecipe.UndoActiveBorder(black, false, false, true, true, false, true, false) }},
		{"UndoRetractColors", func() { _ = themerecipe.UndoRetractColors(black, false, false, true, true, false, false) }},
		{"ControlFocusRing", func() { _ = themerecipe.ControlFocusRing(black, -3) }},
		{"StrokeFocusRingOverlay", func() { _ = themerecipe.StrokeFocusRingOverlay(black, 0, 0, 40, 28, black.Radius.Control) }},
		{"ToolbarFilterCutout", func() { _ = themerecipe.ToolbarFilterCutout(light, fin, light.Surface.Canvas) }},
		{"ToolbarFilterWash", func() { _ = themerecipe.ToolbarFilterWash(light, fin) }},
		{"ToolbarFilterOverlay", func() { _, _ = themerecipe.ToolbarFilterOverlay(black, fin, 0, 0, 80, 28) }},
	}
	for _, tc := range cases {
		if n := testing.AllocsPerRun(100, tc.fn); n != 0 {
			t.Errorf("%s allocs/op = %g, want 0", tc.name, n)
		}
	}
}
