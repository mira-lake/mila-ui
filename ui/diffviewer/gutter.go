package diffviewer

import (
	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (local *viewer) paintGutter(input ui.Element) {
	s := local.d
	readers.WatchSnapshot(func() *observation {
		ob := local.observed.Get()
		if !ob.comparing && (!local.config.Get().noBackground || local.controls() || !local.hideStatus()) {
			local.statsNow()
		}
		return ob
	}, func(_, _ *observation) { input.Repaint() })
	input.DrawOver(func(p *ui.Painter, r ui.Rect) {
		face := p.Theme()
		tok := theme.TokensPtrFor(face)
		if s.Old == nil || s.New == nil || s.Comparing() {
			return
		}
		flags := diffviewercore.EvaluateRenderFlags(
			toCoreLayout(s.Layout),
			toCoreIndicators(s.Indicators),
			toCoreInline(s.Inline),
			s.NoBackground,
			s.NoLineNumbers,
			s.Wrap,
			false,
			true,
			local.stats.Comparing,
			s.Old.Len(),
			s.New.Len(),
		)
		needGutter := flags.NeedGutter
		needEmptyOldFiller := flags.NeedEmptyOldFiller
		needClassicSplitWords := flags.NeedClassicSplitWords
		if local.stats.Comparing || len(local.stats.Hunks) == 0 || (!needGutter && !needEmptyOldFiller && !needClassicSplitWords) {
			return
		}
		def := editor.DefaultTheme(face)
		bg, fg, added, deleted := def.Background, def.Text, def.Added, def.Deleted
		if s.Theme != nil {
			if s.Theme.Background != (st.Color{}) {
				bg = s.Theme.Background
			}
			if s.Theme.Text != (st.Color{}) {
				fg = s.Theme.Text
			}
			if s.Theme.Added != (st.Color{}) {
				added = s.Theme.Added
			}
			if s.Theme.Deleted != (st.Color{}) {
				deleted = s.Theme.Deleted
			}
		}
		var addTint, delTint st.Color
		if needGutter {
			dark := codechrome.IsDarkBackgroundInTheme(face, bg)
			addTint = codechrome.SolveDiffGutterTintInTheme(face, bg, added, dark)
			delTint = codechrome.SolveDiffGutterTintInTheme(face, bg, deleted, dark)
			if addTint.A == 0 && delTint.A == 0 {
				needGutter = false
			}
		}
		if !needGutter && !needEmptyOldFiller && !needClassicSplitWords {
			return
		}
		wordDelTint := diffWordOverlayTone(tok.Status.Danger, tok)
		wordAddTint := diffWordOverlayTone(tok.Status.Success, tok)
		font := codechrome.EditorFont(s.Font)
		hunks := local.stats.Hunks

		if r.W <= 0 || r.H <= 0 || len(hunks) == 0 {
			return
		}
		vis := p.Visible()
		if vis.W <= 0 || vis.H <= 0 {
			return
		}
		localTop, localBottom, ok := diffviewercore.VisibleLocalRange(r.Y, r.H, vis.Y, vis.H)
		if !ok {
			return
		}
		charW, oneLineH := codechrome.MeasureCharSize(p, font)
		gutterW := diffviewercore.GutterWidth(charW, s.Old.LineCount(), s.New.LineCount(), s.NoLineNumbers)
		scrollY := s.ScrollY()
		layout := toCoreLayout(s.Layout)
		unified := layout == diffviewercore.LayoutUnified
		classicIndicators := s.Indicators == editor.DiffClassic
		var themeTrackW float32
		if face != nil {
			themeTrackW = face.ScrollbarStyle.TrackWidth
		}
		trackW := diffviewercore.TrackWidth(s.NoScrollbars, s.FitContent, themeTrackW)
		pane := diffviewercore.ComputePaneLayout(
			r.X, r.W, gutterW, charW, s.SplitPercent, face.Space(10), trackW,
			unified, classicIndicators,
		)
		lh := codechrome.LineHeight(font, s.LineHeight, p.Scale())
		lineTop := stateLineTop(s)

		if needEmptyOldFiller && !s.NoBackground && !unified && s.Old.Len() == 0 && s.New.Len() > 0 {
			plan := diffviewercore.PlanEmptyOldSideFiller(
				toCoreRect(r), localTop, localBottom, hunks, gutterW, pane.OldW, lh, scrollY, lineTop,
			)
			if plan.HasClear && bg.A > 0 {
				p.Fill(fromCoreRect(plan.ClearRect), bg, 0)
			}
			if plan.HasFill {
				stripe := bg.Mix(fg, 0.07)
				if stripe.A > 0 {
					p.Clip(fromCoreRect(plan.FillRect), 0, func() {
						local.fillerStripes = diffviewercore.FillerStripes(local.fillerStripes, toCoreRect(p.Visible()), plan.Corner)
						for i := range local.fillerStripes {
							p.StrokePolyline(local.fillerStripes[i][:], 1, stripe)
						}
					})
				}
			}
		}

		if needClassicSplitWords && !s.NoBackground && !unified && !s.Wrap && s.Inline != editor.DiffInlineNone &&
			s.Old != nil && s.New != nil && (wordDelTint.A > 0 || wordAddTint.A > 0) {
			oldTabSize := diffviewercore.SideTabSize(s.TabSize, bufferLangTabSize(s.Old))
			newTabSize := diffviewercore.SideTabSize(s.TabSize, bufferLangTabSize(s.New))
			local.wordHighlights = diffviewercore.ProjectSplitWordHighlights(
				local.wordHighlights,
				&local.splitWord,
				diffviewercore.SplitWordProjectParams{
					StageY:            r.Y,
					LocalTop:          localTop,
					LocalBottom:       localBottom,
					ScrollY:           scrollY,
					LineHeight:        lh,
					GutterW:           gutterW,
					CharW:             charW,
					TrackW:            trackW,
					NoLineNumbers:     s.NoLineNumbers,
					ClassicIndicators: classicIndicators,
					Pane:              pane,
					CacheKey: diffviewercore.SplitWordCacheKey{
						OldVer:     s.Old.Version(),
						NewVer:     s.New.Version(),
						Inline:     toCoreInline(s.Inline),
						FontFamily: font.Family,
						FontSize:   font.Size,
						FontWeight: font.Weight,
						FontItalic: font.Italic,
						OldTabSize: oldTabSize,
						NewTabSize: newTabSize,
						Scale:      p.Scale(),
					},
					WantOld: wordDelTint.A > 0,
					WantNew: wordAddTint.A > 0,
				},
				hunks,
				lineTop,
				func(side diffviewercore.Side, line int) string {
					if side == diffviewercore.SideOld {
						return s.Old.Line(line)
					}
					return s.New.Line(line)
				},
				func(text string) float32 {
					return p.ShapeText(text, fontAttr(font), 0).Width
				},
			)
			for _, hl := range local.wordHighlights {
				tint := wordAddTint
				if hl.Side == diffviewercore.SideOld {
					tint = wordDelTint
				}
				p.Fill(fromCoreRect(hl.Rect), tint, 3)
			}
		}

		if !needGutter || s.NoBackground || s.NoLineNumbers || !(gutterW > 0) {
			return
		}
		sel, hasSel := s.SelectedLines()
		var annHeights map[diffviewercore.AnnotationKey]float64
		if s.Wrap && len(s.Annotations) > 0 {
			if local.annHeights == nil {
				local.annHeights = make(map[diffviewercore.AnnotationKey]float64, len(s.Annotations))
			} else {
				clear(local.annHeights)
			}
			for _, a := range s.Annotations {
				if a.Height > 0 {
					local.annHeights[diffviewercore.AnnotationKey{Side: toCoreSide(a.Side), Line: a.Line}] += float64(a.Height)
				}
			}
			annHeights = local.annHeights
		} else if len(local.annHeights) > 0 {
			clear(local.annHeights)
		}

		local.gutterBands = diffviewercore.ProjectGutterBands(
			local.gutterBands,
			diffviewercore.GutterProjectParams{
				StageRect:         toCoreRect(r),
				LocalTop:          localTop,
				LocalBottom:       localBottom,
				ScrollY:           scrollY,
				LineHeight:        lh,
				GutterW:           gutterW,
				CharW:             charW,
				TrackW:            trackW,
				Layout:            layout,
				ClassicIndicators: classicIndicators,
				Wrap:              s.Wrap,
				Pane:              pane,
				WantOld:           delTint.A > 0,
				WantNew:           addTint.A > 0,
				HasSelection:      hasSel,
				Selection: diffviewercore.LineRange{
					Side:  toCoreSide(sel.Side),
					Start: sel.Start,
					End:   sel.End,
				},
			},
			hunks,
			annHeights,
			lineTop,
			func(side diffviewercore.Side, line int, wrapW float32) int {
				buf := s.New
				if side == diffviewercore.SideOld {
					buf = s.Old
				}
				return wrappedLineRows(p, buf, line, font, wrapW, oneLineH)
			},
		)
		for _, band := range local.gutterBands {
			tint := addTint
			if band.Side == diffviewercore.SideOld {
				tint = delTint
			}
			p.Fill(fromCoreRect(band.Rect), tint, 0)
		}
	})
}

func bufferLangTabSize(buf *editor.Buffer) int {
	if buf != nil {
		if lang := buf.Language(); lang != nil {
			return lang.TabSize
		}
	}
	return 0
}

func wrappedLineRows(p *ui.Painter, buf *editor.Buffer, line int, font editor.Font, wrapW, oneH float32) int {
	if buf == nil || line < 0 || line >= buf.LineCount() || !(wrapW > 0) || !(oneH > 0) {
		return 1
	}
	text := buf.Line(line)
	if text == "" {
		return 1
	}
	return diffviewercore.WrappedRowCount(p.ShapeText(text, fontAttr(font), wrapW).Height, oneH)
}

func fontAttr(font editor.Font) st.Attr {
	return st.Of(st.Font(font.Family), st.FontSize(font.Size), st.FontWeight(st.Weight(font.Weight)), st.Italic(font.Italic), st.FontFeatures(font.Features))
}

func diffWordOverlayTone(tone theme.Tone, tok *theme.Tokens) st.Color {
	if tok.Traits.FlatRestingSurfaces {
		return theme.WithAlpha8(tone.Mark, 64)
	}
	return tone.SurfacePressed
}
