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
	if got := themerecipe.ConfirmActionStyle(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("ConfirmActionStyle(nil) = %v", got)
	}
	if got := themerecipe.StrokeControlRadius(nil); got != (s.Attr{}) {
		t.Fatalf("StrokeControlRadius(nil) = %v", got)
	}
	if edge, inset := themerecipe.FlatSelectedRowOverlay(nil, nil, theme.SelectionTokens{}, s.Color{}, false, true, false, false); edge != (s.Color{}) || inset != 0 {
		t.Fatalf("FlatSelectedRowOverlay(nil) = %v, %v", edge, inset)
	}
	if got := themerecipe.GripRestingFill(nil, false); got != (s.Color{}) {
		t.Fatalf("GripRestingFill(nil) = %v", got)
	}
	if got := themerecipe.DisclosureHoverMark(nil, 0, 0, 100, 32, 6, false, false); got.W > 0 {
		t.Fatalf("DisclosureHoverMark(nil) drew: %+v", got)
	}
	if got := themerecipe.StackedValuePillAttr(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("StackedValuePillAttr(nil) = %v", got)
	}
	if got := themerecipe.ResetActionAttr(nil, true, false); got != (s.Attr{}) {
		t.Fatalf("ResetActionAttr(nil) = %v", got)
	}
	if f, e, m, r, in, draw := themerecipe.SubNavPill(nil, true, false); f != (s.Color{}) || e != (s.Color{}) || m != (s.Color{}) || r != 0 || in != 0 || draw {
		t.Fatalf("SubNavPill(nil) = %v,%v,%v,%v,%v,%t", f, e, m, r, in, draw)
	}
	if got := themerecipe.SubNavCountBadge(nil); got.DrawPlainCount {
		t.Fatalf("SubNavCountBadge(nil) = %+v", got)
	}
	if got := themerecipe.PluckedTabSeam(nil, true); got != (s.Color{}) {
		t.Fatalf("PluckedTabSeam(nil) = %v", got)
	}
	if sel, inact := themerecipe.PluckedTabWidths(nil); sel != 2 || inact != 1.5 {
		t.Fatalf("PluckedTabWidths(nil) = %v, %v", sel, inact)
	}
	if got := themerecipe.SelectedTabBackground(nil, false, false, false, false, false); got != (s.Color{}) {
		t.Fatalf("SelectedTabBackground(nil) = %v", got)
	}
	if got := themerecipe.DeckTabIdleBorder(nil, false, true, false); got != s.Transparent {
		t.Fatalf("DeckTabIdleBorder(nil) = %v", got)
	}
	fg := s.RGB(10, 20, 30)
	if got := themerecipe.AnimatedPillSelectedMarkInk(nil, fg, s.Color{}); got != fg {
		t.Fatalf("AnimatedPillSelectedMarkInk(nil) = %v", got)
	}
	if bg, ink, _, _, _ := themerecipe.SolidTagFace(nil, tone, true, false); bg != tone.Fill || ink != tone.OnFill {
		t.Fatalf("SolidTagFace(nil) = %v, %v", bg, ink)
	}
	if got := themerecipe.UndoPendingIconAttr(nil); got != (s.Attr{}) {
		t.Fatalf("UndoPendingIconAttr(nil) = %v", got)
	}
	if got := themerecipe.UndoActiveBorder(nil, false, false, true, true, false, true, false); got != s.Transparent {
		t.Fatalf("UndoActiveBorder(nil) = %v", got)
	}
	if wb, wbd, sb := themerecipe.UndoRetractColors(nil, false, false, true, true, false, false); wb != s.Transparent || wbd != s.Transparent || sb != s.Transparent {
		t.Fatalf("UndoRetractColors(nil) = %v, %v, %v", wb, wbd, sb)
	}
	if got := themerecipe.ToolbarFilterAttr(nil, toolbarcore.FilterFaceInput{}); got != (s.Attr{}) {
		t.Fatalf("ToolbarFilterAttr(nil) = %v", got)
	}
	if got := themerecipe.ToolbarFilterCutout(nil, toolbarcore.FilterFaceInput{}, fg); got != fg {
		t.Fatalf("ToolbarFilterCutout(nil) = %v", got)
	}
	if _, draw := themerecipe.ToolbarFilterWash(nil, toolbarcore.FilterFaceInput{}); draw {
		t.Fatalf("ToolbarFilterWash(nil) drew")
	}
	if u, r := themerecipe.ToolbarFilterOverlay(nil, toolbarcore.FilterFaceInput{}, 0, 0, 80, 28); u.W > 0 || r.Width > 0 {
		t.Fatalf("ToolbarFilterOverlay(nil) = %+v, %+v", u, r)
	}
	if got := themerecipe.ToolbarOverflowTriggerAttr(nil, true, true, false, false); got != (s.Attr{}) {
		t.Fatalf("ToolbarOverflowTriggerAttr(nil) = %v", got)
	}
	if got := themerecipe.StrokeFocusRingOverlay(nil, 0, 0, 28, 28, 6); got.Width > 0 {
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

					// SelectionMark: path picker geometry under StrokeElevation.
					pm := themerecipe.SelectionMark(&tok, true, 3, 5, 3, 1.5)
					if (pm.Width > 0) != stroke || (stroke && (pm.InsetX != 3 || pm.InsetY != 5 || pm.Width != 3 || pm.Radius != 1.5 || pm.Color != tok.Selection.Mark)) {
						t.Fatalf("SelectionMark(stroke=%t) = %+v", stroke, pm)
					}

					// DisclosureHoverMark: flat vs card, LTR vs RTL.
					for _, flatSurf := range []bool{false, true} {
						for _, rtl := range []bool{false, true} {
							m := themerecipe.DisclosureHoverMark(&tok, 10, 20, 100, 32, 6, flatSurf, rtl)
							if (m.W > 0) != stroke {
								t.Fatalf("DisclosureHoverMark draw=%t, want %t", m.W > 0, stroke)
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
							_, _, _, _, markInset, drawBorder := themerecipe.SubNavPill(&tok, vert, dis)
							wantBorder := !stroke || !vert
							wantInset := float32(3)
							if stroke {
								wantInset = 2
							}
							if drawBorder != wantBorder || markInset != wantInset {
								t.Fatalf("SubNavPill(stroke=%t,vert=%t,dis=%t) = drawBorder=%t, inset=%v", stroke, vert, dis, drawBorder, markInset)
							}
						}
					}

					// SubNavCountBadge: exact FlatRestingSurfaces.
					if cb := themerecipe.SubNavCountBadge(&tok); cb.DrawPlainCount != flat {
						t.Fatalf("SubNavCountBadge(flat=%t) = %+v", flat, cb)
					}

					// DeckTabIdleBorder vs buttonface.ResolveActionFace.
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

					// FlatSelectedRowOverlay: custom accent with native override across flush, inset, and subtle trays.
					accent := s.Palette.Accent
					for _, surf := range []struct {
						name         string
						flush, inset bool
					}{
						{"flush", true, false},
						{"inset", false, true},
						{"subtle", false, false},
					} {
						ovEdge, ovInset := themerecipe.FlatSelectedRowOverlay(&tok, native, tok.Selection, accent, surf.flush, surf.inset, true, false)
						if !stroke {
							if ovEdge != (s.Color{}) || ovInset != 0 {
								t.Fatalf("non-stroke FlatSelectedRowOverlay(%s) = %v, %v", surf.name, ovEdge, ovInset)
							}
							continue
						}
						trayBg := tok.Surface.Canvas
						if !surf.flush {
							trayFill := tok.Surface.Subtle
							if surf.inset {
								trayFill = tok.Surface.Inset
							}
							trayBg = theme.Composite(paintutil.Color(tok.Native, trayFill), paintutil.Color(tok.Native, tok.Surface.Canvas))
						}
						bg := theme.Composite(paintutil.Color(native, tok.Selection.SurfaceHover), paintutil.Color(native, trayBg))
						wantEdge := paintutil.Color(native, paintutil.FitInk(
							paintutil.Color(tok.Native, tok.Selection.Border),
							paintutil.Color(tok.Native, bg),
							theme.ContrastNonText+0.05,
							paintutil.Color(tok.Native, tok.Selection.Mark),
						))
						if ovEdge != wantEdge || ovInset != 2 {
							t.Fatalf("stroke FlatSelectedRowOverlay(%s) = (%v, %v), want (%v, 2)", surf.name, ovEdge, ovInset, wantEdge)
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

					// PluckedTabSeam.
					for _, compact := range []bool{false, true} {
						want := tok.Border.Subtle
						if stroke || (compact && mode == theme.AppearanceDark) {
							want = tok.Border.Hairline
						}
						if got := themerecipe.PluckedTabSeam(&tok, compact); got != want {
							t.Fatalf("PluckedTabSeam(%q,stroke=%t,compact=%t) = %v, want %v", mode, stroke, compact, got, want)
						}
					}

					// PluckedTabWidths.
					selW, inactW := themerecipe.PluckedTabWidths(&tok)
					if hc && (selW != 2.25 || inactW != 1.75) {
						t.Fatalf("PluckedTabWidths(hc=true) = %v, %v", selW, inactW)
					}
					if !hc && (selW != 2 || inactW != 1.5) {
						t.Fatalf("PluckedTabWidths(hc=false) = %v, %v", selW, inactW)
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
					bg, ink, edge, hoverBg, pressBg := themerecipe.SolidTagFace(&tok, wt, true, false)
					if mode != theme.AppearanceLight {
						wantPress := paintutil.FitInk(wt.Fill, tok.Surface.Canvas, theme.ContrastAAA, wt.Mark)
						if bg != wt.Mark || ink != tok.Surface.Canvas || edge != wt.Mark || hoverBg != wt.Text || pressBg != wantPress {
							t.Fatalf("SolidTagFace(%q,warning) = %v,%v,%v,%v,%v", mode, bg, ink, edge, hoverBg, pressBg)
						}
					} else if bg != wt.Fill || ink != wt.OnFill {
						t.Fatalf("SolidTagFace(light,warning) = %v,%v", bg, ink)
					}
					// Custom color always uses standard solid fill even on dark warning.
					cbg, cink, _, _, _ := themerecipe.SolidTagFace(&tok, wt, true, true)
					if cbg != wt.Fill || cink != wt.OnFill {
						t.Fatalf("SolidTagFace(custom) = %v,%v", cbg, cink)
					}

					// UndoActiveBorder & UndoRetractColors.
					if got := themerecipe.UndoActiveBorder(&tok, false, false, true, true, true, false, false); got != tok.Status.Success.Border {
						t.Fatalf("UndoActiveBorder(succeeded) = %v", got)
					}
					wellBg, wellBorder, _ := themerecipe.UndoRetractColors(&tok, false, false, true, true, false, false)
					if stroke && (wellBorder != tok.Border.Subtle || wellBg != s.Transparent) {
						t.Fatalf("UndoRetractColors(stroke=true) = %v, %v", wellBg, wellBorder)
					}
					if !stroke && (wellBg != tok.Action.GhostPressed || wellBorder != s.Transparent) {
						t.Fatalf("UndoRetractColors(stroke=false) = %v, %v", wellBg, wellBorder)
					}

					// StrokeFocusRingOverlay.
					ovRing := themerecipe.StrokeFocusRingOverlay(&tok, 4, 8, 40, 28, tok.Radius.Control)
					if (ovRing.Width > 0) != stroke {
						t.Fatalf("StrokeFocusRingOverlay(stroke=%t) = %+v", stroke, ovRing)
					}

					// ToolbarFilterOverlay: selected+focused vs unselected+focused vs NaN guard.
					fin := toolbarcore.FilterFaceInput{Selected: true, FocusVisible: true}
					u, r := themerecipe.ToolbarFilterOverlay(&tok, fin, 10, 10, 80, 28)
					if u.W <= 0 || (r.Width > 0) != stroke {
						t.Fatalf("ToolbarFilterOverlay(selected,stroke=%t) = %+v, %+v", stroke, u, r)
					}
					finUn := toolbarcore.FilterFaceInput{Selected: false, FocusVisible: true}
					uUn, rUn := themerecipe.ToolbarFilterOverlay(&tok, finUn, 10, 10, 80, 28)
					if uUn.W > 0 || (rUn.Width > 0) != stroke {
						t.Fatalf("ToolbarFilterOverlay(unselected,stroke=%t) = %+v, %+v", stroke, uUn, rUn)
					}
					uNaN, rNaN := themerecipe.ToolbarFilterOverlay(&tok, fin, float32(math.NaN()), 10, 80, 28)
					if uNaN.W > 0 || rNaN.Width > 0 {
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
					_, inlineCutout := themerecipe.ToolbarInlineFace(&tok, pal, inInline)
					wantInline := toolbarcore.ResolveInlineFace(pal, toolbarcore.InlineFaceInput{
						Variant:         toolbarcore.VariantSubtle,
						Chrome:          true,
						DarkMode:        mode == theme.AppearanceDark,
						StrokeElevation: stroke,
					})
					if inlineCutout != theme.SRGBA8(wantInline.Cutout.R, wantInline.Cutout.G, wantInline.Cutout.B, wantInline.Cutout.A) {
						t.Fatalf("ToolbarInlineFace cutout mismatch in %q", mode)
					}
					_, switchCutout := themerecipe.ToolbarSwitchFace(&tok, pal, toolbarcore.SwitchFaceInput{Subtle: true, Chrome: true})
					wantSwitch := toolbarcore.ResolveSwitchFace(pal, toolbarcore.SwitchFaceInput{
						Subtle:   true,
						Chrome:   true,
						DarkMode: mode == theme.AppearanceDark,
					})
					if switchCutout != theme.SRGBA8(wantSwitch.Cutout.R, wantSwitch.Cutout.G, wantSwitch.Cutout.B, wantSwitch.Cutout.A) {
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
					_, _, rowMark, _ := themerecipe.ToolbarOverflowRow(&tok, op, toolbarcore.OverflowFaceInput{Danger: true, Highlighted: true})
					wantRow := toolbarcore.ResolveOverflowFace(op, toolbarcore.OverflowFaceInput{
						Danger:             true,
						Highlighted:        true,
						FlatResting:        flat,
						ContrastNormalText: theme.ContrastNormalText,
					})
					if rowMark != theme.SRGBA8(wantRow.Mark.R, wantRow.Mark.G, wantRow.Mark.B, wantRow.Mark.A) {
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
		{"ActivePillColors", func() { _, _ = themerecipe.ActivePillColors(black, tone) }},
		{"NeutralAccentPair", func() { _, _ = themerecipe.NeutralAccentPair(light) }},
		{"SelectionMark", func() { _ = themerecipe.SelectionMark(black, true, 3, 5, 3, 1.5) }},
		{"ConfirmActionStyle/NoOp", func() { _ = themerecipe.ConfirmActionStyle(light, false, false) }},
		{"StrokeControlRadius/NoOp", func() { _ = themerecipe.StrokeControlRadius(light) }},
		{"FlatSelectedRowOverlay/LightInset", func() {
			_, _ = themerecipe.FlatSelectedRowOverlay(light, light.Native, light.Selection, s.Hex("#B88CFF"), false, true, true, false)
		}},
		{"FlatSelectedRowOverlay/BlackInset", func() {
			_, _ = themerecipe.FlatSelectedRowOverlay(black, black.Native, black.Selection, s.Hex("#B88CFF"), false, true, true, false)
		}},
		{"GripRestingFill", func() { _ = themerecipe.GripRestingFill(dark, false) }},
		{"DisclosureHoverMark", func() { _ = themerecipe.DisclosureHoverMark(black, 0, 0, 120, 32, 6, false, false) }},
		{"SubNavPill", func() { _, _, _, _, _, _ = themerecipe.SubNavPill(black, true, false) }},
		{"SubNavCountBadge", func() { _ = themerecipe.SubNavCountBadge(black) }},
		{"PluckedTabSeam", func() { _ = themerecipe.PluckedTabSeam(dark, true) }},
		{"PluckedTabWidths", func() { _, _ = themerecipe.PluckedTabWidths(black) }},
		{"SelectedTabBackground", func() { _ = themerecipe.SelectedTabBackground(black, true, false, false, true, false) }},
		{"DeckTabIdleBorder", func() { _ = themerecipe.DeckTabIdleBorder(black, false, true, false) }},
		{"AnimatedPillSelectedMarkInk", func() { _ = themerecipe.AnimatedPillSelectedMarkInk(dark, dark.Text.Primary, s.Transparent) }},
		{"SolidTagFace", func() { _, _, _, _, _ = themerecipe.SolidTagFace(dark, tone, true, false) }},
		{"UndoActiveBorder", func() { _ = themerecipe.UndoActiveBorder(black, false, false, true, true, false, true, false) }},
		{"UndoRetractColors", func() { _, _, _ = themerecipe.UndoRetractColors(black, false, false, true, true, false, false) }},
		{"StrokeFocusRingOverlay", func() { _ = themerecipe.StrokeFocusRingOverlay(black, 0, 0, 40, 28, black.Radius.Control) }},
		{"ToolbarFilterCutout", func() { _ = themerecipe.ToolbarFilterCutout(light, fin, light.Surface.Canvas) }},
		{"ToolbarFilterWash", func() { _, _ = themerecipe.ToolbarFilterWash(light, fin) }},
		{"ToolbarFilterOverlay", func() { _, _ = themerecipe.ToolbarFilterOverlay(black, fin, 0, 0, 80, 28) }},
	}
	for _, tc := range cases {
		if n := testing.AllocsPerRun(100, tc.fn); n != 0 {
			t.Errorf("%s allocs/op = %g, want 0", tc.name, n)
		}
	}
}

func TestFlatSelectedRowOverlayHonorsNativeOverride(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	override := *tok.Native
	override.Border = s.RGB(0, 220, 120)
	override.Accent = s.RGB(0, 220, 120)
	override.Selection = s.RGBA(0, 60, 40, 0.25)

	sel := tok.Selection
	sel.Border = s.Palette.Border
	sel.Mark = s.Palette.Accent
	sel.Surface = s.Palette.Selection
	sel.SurfaceHover = s.Palette.Selection

	edge, inset := themerecipe.FlatSelectedRowOverlay(tok, &override, sel, s.Palette.Accent, false, true, true, false)
	if inset != 2 || edge.G < 180 {
		t.Fatalf("FlatSelectedRowOverlay ignored native override: edge=%v inset=%v", edge, inset)
	}
}

func TestNavRecipesNonFiniteFloatGuards(t *testing.T) {
	black := theme.Resolve(theme.AppearanceBlack, false)
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))

	t.Run("DisclosureHoverMark", func(t *testing.T) {
		mPad := themerecipe.DisclosureHoverMark(black, 10, 20, 100, 32, nan32, false, false)
		if math.IsNaN(float64(mPad.Y)) || math.IsNaN(float64(mPad.H)) || math.IsInf(float64(mPad.Y), 0) || math.IsInf(float64(mPad.H), 0) {
			t.Fatalf("DisclosureHoverMark(padY=NaN) returned non-finite geometry: %+v", mPad)
		}
		for _, bad := range [][4]float32{
			{nan32, 20, 100, 32},
			{10, nan32, 100, 32},
			{10, 20, posInf32, 32},
			{10, 20, 100, posInf32},
			{math.MaxFloat32, 20, math.MaxFloat32, 32},
		} {
			if m := themerecipe.DisclosureHoverMark(black, bad[0], bad[1], bad[2], bad[3], 6, false, false); m.W != 0 {
				t.Fatalf("DisclosureHoverMark(%v) drew: %+v", bad, m)
			}
		}
	})

	t.Run("StrokeFocusRingOverlay", func(t *testing.T) {
		for _, bad := range [][4]float32{
			{nan32, 0, 40, 28},
			{0, nan32, 40, 28},
			{0, 0, nan32, 28},
			{0, 0, posInf32, 28},
			{0, 0, 40, negInf32},
			{0, 0, 0, 28},
			{math.MaxFloat32, 0, math.MaxFloat32, 28},
		} {
			if ring := themerecipe.StrokeFocusRingOverlay(black, bad[0], bad[1], bad[2], bad[3], 6); ring != (themerecipe.FocusOverlayPlan{}) {
				t.Fatalf("StrokeFocusRingOverlay(%v) = %+v, want empty", bad, ring)
			}
		}
		ringRad := themerecipe.StrokeFocusRingOverlay(black, 4, 8, 40, 28, nan32)
		if ringRad.Width <= 0 || math.IsNaN(float64(ringRad.Radius)) || math.IsInf(float64(ringRad.Radius), 0) {
			t.Fatalf("StrokeFocusRingOverlay(radius=NaN) = %+v", ringRad)
		}
	})

	t.Run("ToolbarFilterOverlaySelectedAndOpen", func(t *testing.T) {
		for _, in := range []toolbarcore.FilterFaceInput{
			{Selected: true, FocusVisible: true},
			{Open: true, FocusVisible: true},
		} {
			for _, bad := range [][4]float32{
				{0, 0, 0, 28},
				{0, 0, 40, 0},
				{0, 0, -4, 28},
				{nan32, 0, 40, 28},
				{math.MaxFloat32, 0, math.MaxFloat32, 28},
			} {
				_, ring := themerecipe.ToolbarFilterOverlay(black, in, bad[0], bad[1], bad[2], bad[3])
				if ring != (themerecipe.FocusOverlayPlan{}) {
					t.Fatalf("ToolbarFilterOverlay(in=%+v, rect=%v) = %+v, want empty", in, bad, ring)
				}
			}
			_, okRing := themerecipe.ToolbarFilterOverlay(black, in, 10, 12, 80, 28)
			if okRing.Width <= 0 || okRing.W <= 80 || okRing.H <= 28 || okRing.Ring != black.Focus.Ring || okRing.Halo != (s.Color{}) {
				t.Fatalf("ToolbarFilterOverlay(in=%+v, valid) = %+v", in, okRing)
			}
		}
	})
}
