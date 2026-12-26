package diffviewer

import (
	"strings"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	maxGutterShapeCacheEntries = 2048
	maxGutterWordCacheKeyBytes = 256
	maxGutterWordCacheBytes    = 64 * 1024
)

type gutterShapeEnv struct {
	font    editor.Font
	scale   float32
	rtl     bool
	hasSys  bool
	textGen uint64
}

type gutterWrapSideCache struct {
	ver     uint64
	wrapW   float32
	oneH    float32
	rows    map[int]int
	lastLn  int
	lastRow int
	hasLast bool
}

func (c *gutterWrapSideCache) reset(ver uint64, wrapW, oneH float32) {
	c.ver, c.wrapW, c.oneH = ver, wrapW, oneH
	clear(c.rows)
	c.hasLast = false
}

func (c *gutterWrapSideCache) wrappedRows(p *ui.Painter, buf *editor.Buffer, line int, fontStyle st.Attr, wrapW, oneH float32) int {
	if buf == nil || line < 0 || line >= buf.LineCount() || !(wrapW > 0) || !(oneH > 0) {
		return 1
	}
	ver := buf.Version()
	if ver != c.ver || wrapW != c.wrapW || oneH != c.oneH {
		c.reset(ver, wrapW, oneH)
	}
	if c.hasLast && c.lastLn == line {
		return c.lastRow
	}
	if r, ok := c.rows[line]; ok {
		c.lastLn, c.lastRow, c.hasLast = line, r, true
		return r
	}
	text := buf.Line(line)
	rows := 1
	if text != "" {
		rows = diffviewercore.WrappedRowCount(p.ShapeText(text, fontStyle, wrapW).Height, oneH)
	}
	if c.rows == nil {
		c.rows = make(map[int]int)
	} else if len(c.rows) >= maxGutterShapeCacheEntries {
		clear(c.rows)
	}
	c.rows[line] = rows
	c.lastLn, c.lastRow, c.hasLast = line, rows, true
	return rows
}

type gutterWordWidthEntry struct {
	key   string
	width float32
}

type gutterTextCache struct {
	env       gutterShapeEnv
	widths    map[string]gutterWordWidthEntry
	wordBytes int
	lastText  string
	lastWidth float32
	hasLast   bool
	oldWrap   gutterWrapSideCache
	newWrap   gutterWrapSideCache
}

func (c *gutterTextCache) wordWidth(p *ui.Painter, text string, fontStyle st.Attr) float32 {
	if text == "" {
		return 0
	}
	if c.hasLast && c.lastText == text {
		return c.lastWidth
	}
	if len(text) <= maxGutterWordCacheKeyBytes {
		if entry, ok := c.widths[text]; ok {
			c.lastText, c.lastWidth, c.hasLast = entry.key, entry.width, true
			return entry.width
		}
	}
	w := p.ShapeText(text, fontStyle, 0).Width
	if len(text) > maxGutterWordCacheKeyBytes {
		return w
	}
	key := strings.Clone(text)
	if c.widths == nil {
		c.widths = make(map[string]gutterWordWidthEntry)
	} else if len(c.widths) >= maxGutterShapeCacheEntries || c.wordBytes+len(key) > maxGutterWordCacheBytes {
		clear(c.widths)
		c.wordBytes = 0
	}
	c.widths[key] = gutterWordWidthEntry{key: key, width: w}
	c.wordBytes += len(key)
	c.lastText, c.lastWidth, c.hasLast = key, w, true
	return w
}

func (local *viewer) paintGutter(input ui.Element) {
	s := local.d
	dirReader := mount.WatchDirection(local.c, input)
	ui.OnCleanup(func() {
		local.textCache = nil
		local.splitWord = diffviewercore.SplitWordCache{}
		local.gutterBands = nil
		local.fillerStripes = nil
		local.wordHighlights = nil
		local.annHeights = nil
		local.annHeightsGen = 0
	})
	readers.WatchUint64(func() uint64 {
		ob := local.observed.Get()
		if !ob.comparing && (!local.config.Get().noBackground || local.o.Controls || !local.o.HideStatus) {
			local.statsNow()
		}
		return ob.gen
	}, func(_, _ uint64) { input.Repaint() })
	input.DrawOver(func(p *ui.Painter, r ui.Rect) {
		// Exit frames can outlive the caches and the state may be remounted.
		if mounted[s] != local {
			return
		}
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
		bg, added, deleted := def.Background, def.Added, def.Deleted
		if s.Theme != nil {
			if s.Theme.Background != (st.Color{}) {
				bg = s.Theme.Background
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
		fontStyle := codechrome.EditorFontAttr(font)
		hunks := local.stats.Hunks

		r = local.codeViewport(r)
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
		var (
			hasSys  bool
			textGen uint64
		)
		if sys := local.c.TextSystem(); sys != nil {
			hasSys = true
			textGen = sys.Generation()
		}
		env := gutterShapeEnv{
			font:    font,
			scale:   p.Scale(),
			rtl:     dirReader.Peek() == ui.RightToLeft,
			hasSys:  hasSys,
			textGen: textGen,
		}
		if local.textCache == nil || local.textCache.env != env {
			local.splitWord = diffviewercore.SplitWordCache{}
			local.textCache = &gutterTextCache{env: env}
		}
		textCache := local.textCache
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
		pane := local.splitPaneLayout(r.X, r.W, gutterW, charW, s.SplitPercent, themeTrackW, unified)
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
				stripe := tok.Border.Hairline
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
					OldScrollX:        s.ScrollX(editor.DiffOld),
					NewScrollX:        s.ScrollX(editor.DiffNew),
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
					return textCache.wordWidth(p, text, fontStyle)
				},
			)
			for _, hl := range local.wordHighlights {
				tint := wordAddTint
				if hl.Side == diffviewercore.SideOld {
					tint = wordDelTint
				}
				p.Fill(fromCoreRect(hl.Rect).Intersect(r), tint, 3)
			}
		}

		if !needGutter || s.NoBackground || s.NoLineNumbers || !(gutterW > 0) {
			return
		}
		sel, hasSel := s.SelectedLines()
		var annHeights map[diffviewercore.AnnotationKey]float64
		if s.Wrap && len(s.Annotations) > 0 {
			if local.annHeightsGen != local.cfgGen || local.annHeights == nil {
				if local.annHeights == nil {
					local.annHeights = make(map[diffviewercore.AnnotationKey]float64, len(s.Annotations))
				} else {
					clear(local.annHeights)
				}
				for _, a := range s.Annotations {
					if isValidAnnotationHeight(a.Height) {
						local.annHeights[diffviewercore.AnnotationKey{Side: toCoreSide(a.Side), Line: a.Line}] += float64(a.Height)
					}
				}
				local.annHeightsGen = local.cfgGen
			}
			annHeights = local.annHeights
		} else if local.annHeightsGen != 0 {
			clear(local.annHeights)
			local.annHeightsGen = 0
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
				if side == diffviewercore.SideOld {
					return textCache.oldWrap.wrappedRows(p, s.Old, line, fontStyle, wrapW, oneLineH)
				}
				return textCache.newWrap.wrappedRows(p, s.New, line, fontStyle, wrapW, oneLineH)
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

func diffWordOverlayTone(tone theme.Tone, tok *theme.Tokens) st.Color {
	if tok.Traits.FlatRestingSurfaces {
		return theme.WithAlpha8(tone.Mark, 64)
	}
	return tone.SurfacePressed
}
