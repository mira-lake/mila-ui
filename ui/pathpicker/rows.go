package pathpicker

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowActions struct {
	onSelect  func(item rankedItem, rowKey string)
	onDrill   func(item rankedItem)
	onConfirm func(item rankedItem)
	available func() bool
}

func captureEntry(peekItem func() (rankedItem, bool)) func() func() bool {
	return func() func() bool {
		it, ok := peekItem()
		if !ok || !it.Selectable {
			return readers.False
		}
		wantPath, wantDir := it.Entry.Path, it.Entry.IsDir
		return func() bool {
			cur, ok := peekItem()
			return ok && cur.Selectable && cur.Entry.Path == wantPath && cur.Entry.IsDir == wantDir
		}
	}
}

func renderEntryRow(h *binding, rowKey string, kind listingKind, rowH float32, act rowActions, content ui.Reader[*listing]) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	browser := kind == browserList

	curItem := func() rankedItem {
		it, _, _ := content.Get().itemByKey(rowKey)
		return it
	}
	peekItem := func() (rankedItem, bool) {
		it, _, ok := h.view.Peek().sess.itemByKey(rowKey)
		return it, ok
	}
	active := ui.NewMemo(func() bool {
		v := h.view.Get()
		_, idx, ok := v.sess.itemByKey(rowKey)
		return ok && v.sess.activeIdx == idx
	})
	rowDisabled := ui.NewMemo(func() bool {
		v := h.view.Get()
		it, _, ok := v.sess.itemByKey(rowKey)
		return !ok || v.disabled || !it.Selectable || !state.canActivate()
	})

	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(rowH), s.Shrink(0), s.Padding(s.Pad(3, 8, 3, 10).Logical()), s.Align(s.Center), s.Gap(6)).KeepFocus()
	if browser {
		row.Style(s.Padding(s.Pad(1, 4, 1, 10).Logical()), s.Gap(2))
	}
	hover := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	row.OnHover(func(in bool) {
		hover.Set(in)
		if !in {
			if kind == completionList && state.lastHoverPath == rowKey {
				state.lastHoverPath = ""
			}
			pressed.Set(false)
		}
	})
	// Reopening under a stationary pointer must not override a keyboard choice.
	if kind == completionList {
		row.OnPointerMove(func(_, _ float32) {
			if rowDisabled.Peek() || active.Peek() || !h.allowed() {
				return
			}
			if it, ok := peekItem(); ok && state.lastHoverPath != rowKey {
				state.lastHoverPath = rowKey
				state.activeRowPath = it.Entry.Path
				state.activeRowKey = rowKey
				state.activeListing = h.view.Peek().sess.listing
				state.activeRowManual = true
				state.changed()
			}
		})
	}
	styleSelectableRow(h, row, active, pressed, rowDisabled)

	row.Children(func() {
		iconSize := float32(15)
		if browser {
			iconSize = 17
		}
		// One hit target selects the entry across its name and metadata.
		mainBtn := button.Button(func() string { return curItem().Entry.Name }, button.Options{
			Style: button.Style{Size: button.Small, Variant: button.Quiet, NoTabStop: true},
			Content: func() {
				renderRowIcon(h, curItem, active, rowDisabled, iconSize)
				renderHighlightedName(h, curItem, active, rowDisabled, browser)
				ui.Show(func() bool {
					e := curItem().Entry
					return e.IsDir && (e.GitRepo || e.GitBranch != "")
				}, func() {
					renderGitBranchBadge(h, func() string { return curItem().Entry.GitBranch }, active, rowDisabled, browser)
				})
				ui.Show(func() bool { return curItem().ContextRow }, func() {
					ui.Text(i18n.Live(c, "pathPickerContextFileHint")).Style(
						paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens), s.SingleLine(true), s.Shrink(0),
					).AccessHidden(true)
				})
			},
		}).Disabled(rowDisabled).
			Description(func() string { return curItem().Entry.GitBranch }).
			Style(s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Start), s.Gap(8)).
			Role(ui.RoleOption).AccessSelected(active).DimDisabled(false).KeepFocus()

		// The whole row supplies hover and press feedback. The embedded
		// button only carries the native hit target and click count.
		mainBtn.Style(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent), s.Scale(1)))
		if browser {
			mainBtn.Style(s.Gap(9), s.PaddingEnd(6))
		}
		if kind != completionList {
			bindBrowserRow(h, rowKey, mainBtn, pressed, peekItem, act, rowDisabled)
		} else {
			// A completion commits on the first valid release, regardless of
			// the native press count, provided the pressed entry kept its path and kind.
			h.activation(mainBtn, pressed, rowDisabled, captureEntry(peekItem), func(int) {
				if item, ok := peekItem(); ok && item.Selectable && (act.available == nil || act.available()) {
					act.onSelect(item, rowKey)
				}
			})
		}

		// Compact tabular file size in file-selection mode.
		if h.opts.Mode == ModeFile {
			sizeText := ui.NewMemo(func() string {
				e := curItem().Entry
				if e.IsDir || (e.Size <= 0 && !e.SizeKnown) {
					return ""
				}
				return pathcore.FormatCompactSize(e.Size)
			})
			ui.Show(func() bool { return sizeText.Get() != "" }, func() {
				ui.Text(sizeText).Style(
					paintutil.MicroSize(tokens), s.FontFeatures("tnum"), paintutil.MutedText(tokens), s.SingleLine(true), s.Shrink(0),
				).AccessHidden(true)
			})
		}

		var fav ui.Reader[bool]
		if h.opts.OnToggleFavorite != nil {
			fav = ui.NewMemo(func() bool {
				sess := h.view.Get().sess
				item, i, ok := sess.itemByKey(rowKey)
				if !ok || sess.listing != state.listing {
					return false
				}
				idx := sess.items[i].Index
				return state.cache.IsFavorite(sess.index.EntryKey(idx), item.Entry.Favorite)
			})
		}
		if browser {
			ui.Show(func() bool { return curItem().Entry.IsDir && !rowDisabled.Get() }, func() {
				renderBrowserActions(h, curItem, peekItem, active, hover, fav, act)
			})
			return
		}

		if fav != nil {
			ui.Show(func() bool {
				v := h.view.Get()
				it, _, ok := v.sess.itemByKey(rowKey)
				return ok && it.Entry.IsDir && !v.disabled && (hover.Get() || fav.Get() || active.Get())
			}, func() {
				renderFavoriteButton(h, curItem, peekItem, act, fav)
			})
		}

		if act.onDrill != nil {
			ui.Show(func() bool { return curItem().Entry.IsDir && !rowDisabled.Get() }, func() {
				renderDrillButton(h, curItem, peekItem, active, act)
			})
		}
	})
}

func renderRowIcon(h *binding, curItem func() rankedItem, active, rowDisabled ui.Reader[bool], size float32) {
	// Key on (isDir, disabled) so selection changes update the folder contour in place.
	mode := func() uint8 {
		var bits uint8
		if curItem().Entry.IsDir {
			bits |= 1
		}
		if rowDisabled.Get() {
			bits |= 2
		}
		return bits
	}
	ui.DynamicOn(mode, func(bits uint8) {
		isDir := bits&1 != 0
		disabled := bits&2 != 0
		tint := h.opts.IconTint
		if disabled {
			tint = theme.TintPercent(0)
		}
		if isDir {
			icons.DrawFolder(func() bool { return active.Get() && !rowDisabled.Get() }, size, tint)
		} else {
			icons.DrawFileType(func() string { return curItem().Entry.Name }, size, tint)
		}
	})
}

func renderHighlightedName(
	h *binding,
	curItem func() rankedItem,
	active, rowDisabled ui.Reader[bool],
	browser bool,
) {
	tokens := h.gate.tokens
	attrs := []s.Attr{s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")}
	if browser {
		attrs = append(attrs, paintutil.BodySize(tokens), s.Grow(1))
	} else {
		attrs = append(attrs, paintutil.LabelSize(tokens))
	}
	ui.Spans(func() []ui.Span {
		tok := tokens.Get()
		it := curItem()
		muted := rowDisabled.Get()
		emphasized := !browser && active.Get()
		return buildNameSpans(tok, it.Entry.Name, it.Spans, emphasized, muted)
	}).Style(attrs...).AccessHidden(true)
}

func buildNameSpans(tok *theme.Tokens, name string, spans []pathcore.MatchSpan, active, muted bool) []ui.Span {
	if name == "" {
		return nil
	}
	baseColor := tok.Text.Primary
	baseWeight := s.Weight(500)
	if muted {
		baseColor = tok.Text.Muted
		baseWeight = 400
	} else if active {
		baseWeight = 600
	}
	if len(spans) == 0 {
		return []ui.Span{{Text: name, Style: s.Of(s.TextColor(baseColor), s.FontWeight(baseWeight))}}
	}
	if !utf8.ValidString(name) {
		name = string([]rune(name))
	}
	ranges := make([]searchmatch.SpanRange, 0, len(spans))
	runeIndex, byteIndex := 0, 0
	byteOffset := func(target int) int {
		for runeIndex < target && byteIndex < len(name) {
			_, size := utf8.DecodeRuneInString(name[byteIndex:])
			byteIndex += size
			runeIndex++
		}
		return byteIndex
	}
	for _, sp := range spans {
		start := byteOffset(sp.Start)
		end := byteOffset(sp.End)
		if end > start {
			ranges = append(ranges, searchmatch.SpanRange{Start: start, End: end})
		}
	}
	if muted {
		return searchmatch.SpansForRanges(name, ranges, *tok, baseColor, tok.Surface.Canvas)
	}
	rowFill := tok.Surface.Canvas
	if active {
		rowFill = tok.Selection.Surface
	}
	return searchmatch.SpansForRanges(name, ranges, *tok, baseColor, rowFill)
}

var branchTransition = motion.ColorTransition(theme.DurationFast)

func renderGitBranchBadge(h *binding, readBranch func() string, active, disabled ui.Reader[bool], pill bool) {
	tokens := h.gate.tokens
	label := func() string {
		if trimmed := strings.TrimSpace(readBranch()); trimmed != "" {
			return trimmed
		}
		return "git"
	}
	var transition s.Attr
	iconSize := float32(10.5)
	textSize := paintutil.MicroSize(tokens)
	chip := ui.Row().Style(
		s.Align(s.Center),
		s.BorderWidth(theme.BorderWidthBase),
		s.Background(func() s.Color {
			tok := tokens.Get()
			if !active.Get() {
				return tok.RestingSurface(tok.Surface.Hover)
			}
			if pill {
				return tok.Accent.Teal.SurfaceHover
			}
			return tok.RestingSurface(tok.Accent.Teal.Surface)
		}),
		s.BorderColor(func() s.Color {
			tok := tokens.Get()
			if active.Get() {
				return tok.Accent.Teal.Border
			}
			return tok.Border.Subtle
		}),
	).AccessHidden(true)
	if pill {
		iconSize = 12
		textSize = paintutil.CaptionSize(tokens)
		instant := func() bool {
			return h.reduced.Get() || h.view.Get().disabled || h.gate.layoutDisabled.Get().Width > 0 || h.c.WindowHidden().Get() || !h.c.WindowActive().Get()
		}
		transition = motion.Animate(branchTransition, instant)
		chip.Style(
			s.Height(21), s.MaxWidth(s.Percent(38)), s.MinWidth(0), s.Padding(0, 7), s.Gap(4),
			s.Radius(func() float32 { return tokens.Get().Radius.Pill }),
			transition,
		)
	} else {
		chip.Style(
			s.Shrink(0), s.MaxWidth(120), s.Height(20), s.Padding(0, 6), s.Gap(3),
			s.Radius(func() float32 { return tokens.Get().Radius.Small }),
		)
	}
	chip.Children(func() {
		ui.Icon(icons.GitBranch()).Style(
			s.Width(iconSize), s.Height(iconSize), s.Shrink(0),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if pill && disabled.Get() {
					return tok.Disabled.Icon
				}
				return tok.Accent.Teal.Mark
			}),
		)
		ui.Text(label).Style(
			s.Font(func() string { return tokens.Get().Typography.MonoFont }),
			textSize,
			s.FontWeight(500),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if active.Get() {
					return tok.Accent.Teal.Text
				}
				return tok.Text.Muted
			}),
			transition,
			s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"),
		)
	})
}

func renderFavoriteButton(h *binding, curItem func() rankedItem, peekItem func() (rankedItem, bool), act rowActions, fav ui.Reader[bool]) ui.Element {
	c := h.c
	tokens := h.gate.tokens

	tip := func() string {
		if fav.Get() {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerRemoveFavorite", nil)
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerAddFavorite", nil)
	}
	label := func() string {
		return tip() + " " + curItem().Entry.Name
	}
	btn := button.Button(label, button.Options{
		Icon: func() *ui.SVG {
			if fav.Get() {
				return icons.StarFilled()
			}
			return icons.Star()
		},
		Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, Selected: fav.Get, NoTabStop: true},
	}).AccessSelected(fav.Get).Tooltip(tip).KeepFocus().Style(
		s.Background(s.Transparent),
		s.Dynamic(func() s.Attr {
			if fav.Get() {
				return s.TextColor(tokens.Get().Accent.Amber.Text)
			}
			return s.Attr{}
		}),
	)
	// A press dismisses the native tooltip until the pointer leaves. Keep
	// the next action visible while the pointer rests on this same star.
	hovered := false
	showTip := ui.NewSignal(false)
	hideTip := func() { showTip.Set(false) }
	btn.OnHover(func(in bool) {
		hovered = in
		if !in {
			hideTip()
		}
	})
	ui.Show(showTip, func() {
		ui.Watch(h.help.Get, func(open, _ bool) {
			if open {
				hideTip()
			}
		})
		ui.AttachTo(btn, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}, func(panel ui.Element) {
			panel.Role(ui.RoleTooltip).Label(tip).IgnoreInput(true).Style(paintutil.LabelTipStyle(tokens))
			ui.Text(tip)
		})
	})
	h.clickTarget(btn, func() func() bool {
		before, ok := peekItem()
		if !ok {
			return readers.False
		}
		path, favorite := before.Entry.Path, fav.Peek()
		return func() bool {
			v := h.syncView()
			item, ok := peekItem()
			return ok && fav.Peek() == favorite && pathcore.EqualPath(item.Entry.Path, path, v.sess.style)
		}
	}, func() {
		if act.available != nil && !act.available() {
			return
		}
		if item, ok := peekItem(); ok {
			showTip.Set(hovered)
			h.opts.OnToggleFavorite(item.Entry.Path, !fav.Peek())
		}
	})
	return btn
}

func renderDrillButton(h *binding, curItem func() rankedItem, peekItem func() (rankedItem, bool), active ui.Reader[bool], act rowActions) {
	c := h.c
	ui.DynamicOn(active.Get, func(isActive bool) {
		tip := i18n.Live(c, "pathPickerOpenFolder")
		label := func() string {
			if name := curItem().Entry.Name; name != "" {
				return tip() + " " + name
			}
			return tip()
		}
		style := button.Style{Variant: button.Quiet, Size: button.Compact, NoTabStop: true}
		var drill ui.Element
		if isActive {
			drill = button.Button("Tab", button.Options{
				EndIcon: func() *ui.SVG { return forwardChevron(h.gate.dir.Get()) },
				Style:   style,
			}).Label(label)
		} else {
			style.IconOnly = true
			drill = button.Button(label, button.Options{
				Icon:  func() *ui.SVG { return forwardChevron(h.gate.dir.Get()) },
				Style: style,
			})
		}
		drill.Tooltip(tip).KeepFocus()
		h.bindDrill(drill, ui.Untrack(curItem).Entry.Path, peekItem, act)
	})
}

func renderLoadingSkeleton(h *binding, compact bool) {
	c := h.c
	tokens := h.gate.tokens
	rows := 5
	if compact {
		rows = 3
	}
	radius := tokens.Peek().Radius.Small

	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 8), s.Gap(6)).Role(ui.RoleStatus).
		Label(i18n.Live(c, "pathPickerLoading")).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(2, 4, 6, 4)).Children(func() {
			h.loadingIndicator()
			ui.Text(i18n.Live(c, "pathPickerLoading")).Style(paintutil.CaptionSize(tokens), paintutil.MutedText(tokens), s.SingleLine(true))
		})
		widths := []float32{168, 220, 144, 196, 158}
		skelStyle := skeleton.Style{Animation: skeleton.Static}
		for i := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Height(entryRowHeight), s.Padding(0, 8), s.Align(s.Center), s.Gap(10)).Children(func() {
				skeleton.Block(skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  16,
					Height: 16,
					Radius: radius,
				}).Style(s.Shrink(0))
				skeleton.Block(skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  widths[i%len(widths)],
					Height: 12,
					Radius: radius,
				})
			})
		}
	})
}

type statusCardSpec struct {
	icon            *ui.SVG
	tone            func(*theme.Tokens) theme.Tone
	title           prop.Text
	detail          prop.Text
	errorText       string
	pathPreview     string
	primaryLabel    prop.Text
	primaryAction   func()
	primaryBusy     bool
	primaryDisabled bool
	secondLabel     prop.Text
	secondAction    func()
	secondDisabled  bool
}

func renderStatusCard(h *binding, spec statusCardSpec, compact bool, available func() bool) {
	tokens := h.gate.tokens
	padV := float32(28)
	if compact {
		padV = 14
	}
	toneOf := spec.tone
	if toneOf == nil {
		toneOf = func(tok *theme.Tokens) theme.Tone { return tok.Status.Neutral }
	}

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(padV, 16), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleStatus).Children(func() {
		if spec.icon != nil {
			wellSize := float32(36)
			iconSize := float32(18)
			if compact {
				wellSize = 30
				iconSize = 15
			}
			well := ui.Box().Style(
				s.Width(wellSize), s.Height(wellSize), s.Align(s.Center), s.Justify(s.Center),
				paintutil.CardRadius(tokens),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if tok == nil {
						return s.Attr{}
					}
					return tok.IconWellStyle(paintutil.TokenColor(tok, toneOf(tok).Mark))
				}),
			).AccessHidden(true)
			well.Children(func() {
				ui.Icon(spec.icon).Style(
					s.Width(iconSize), s.Height(iconSize),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						return tok.IconWellGlyph(toneOf(tok).Mark)
					}),
				)
			})
		}

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
			if spec.title != nil {
				ui.Text(spec.title).Style(paintutil.LabelSize(tokens), s.FontWeight(600), paintutil.PrimaryText(tokens), s.TextAlign(s.Center))
			}
			if spec.detail != nil {
				ui.Text(spec.detail).Style(paintutil.CaptionSize(tokens), paintutil.MutedText(tokens), s.LineHeight(theme.LineHeightCaption), s.TextAlign(s.Center))
			}
			if spec.pathPreview != "" {
				tag.Tag(spec.pathPreview, tag.Options{
					Size:      tag.Micro,
					Monospace: true,
					Color:     func() s.Color { return toneOf(tokens.Get()).Mark },
				}).Style(
					s.MaxWidth(s.Percent(96)), s.Padding(3, 8),
					s.Background(func() s.Color {
						tok := tokens.Get()
						return tok.RestingSurface(toneOf(tok).Surface)
					}),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(func() s.Color { return toneOf(tokens.Get()).Border }),
				)
			}
			if spec.errorText != "" {
				ui.Text(spec.errorText).Role(ui.RoleAlert).Style(paintutil.CaptionSize(tokens), paintutil.DangerText(tokens), s.LineHeight(theme.LineHeightCaption), s.TextAlign(s.Center))
			}
		})

		if spec.primaryAction != nil || spec.secondAction != nil {
			ui.Row().Style(s.MaxWidth(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				action := func(label prop.Text, variant button.Variant, busy, disabled bool, run func()) {
					if run == nil {
						return
					}
					btn := button.Button(label, button.Options{Style: button.Style{
						Variant: variant, Size: button.Small, Busy: prop.Flag(busy),
					}}).Disabled(disabled).Style(s.MaxWidth(s.Fill), s.MinWidth(0))
					h.click(btn, func() {
						if available == nil || available() {
							run()
						}
					})
				}
				action(spec.secondLabel, button.Quiet, false, spec.secondDisabled, spec.secondAction)
				action(spec.primaryLabel, button.Neutral, spec.primaryBusy, spec.primaryDisabled, spec.primaryAction)
			})
		}
	})
}
