package pathpicker

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowActions struct {
	onSelect   func(item rankedItem)
	onDrill    func(item rankedItem)
	onConfirm  func(item rankedItem)
	onFavorite func(item rankedItem)
	available  func() bool
}

func renderEntryRow(v *view, iconPalette icons.FileTypePalette, index int, kind listingKind, rowH float32, act rowActions) {
	o, tok := v.Options, *v.tok
	c, state := o.host.c, o.host.state
	item := v.sess.items[index]
	entry := item.Entry
	active := ui.NewMemo(func() bool { return o.host.view.Get().sess.activeIdx == index })
	disabled := o.Disabled || !item.Selectable
	browser := kind == browserList
	if browser && state.create.Pending {
		disabled = true
	}
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(rowH), s.Shrink(0), s.Padding(3, 8, 3, 10), s.Align(s.Center), s.Gap(6)).KeepFocus()
	if browser {
		row.Style(s.Padding(1, 4, 1, 10), s.Gap(2))
	}
	hover := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	row.OnHover(func(in bool) {
		hover.Set(in)
		if !in {
			pressed.Set(false)
		}
		if kind == completionList && in && !disabled && !active.Peek() && state.lastHoverPath != entry.Path && o.host.allowed() {
			state.lastHoverPath = entry.Path
			state.activeRowPath = entry.Path
			state.activeRowManual = true
			state.changed()
		}
	})
	styleSelectableRow(o.host, row, active.Get, pressed.Get, disabled)
	ui.Watch(active.Get, func(on, _ bool) {
		if on && state.scrollToActive {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			state.scrollToActive = false
		}
	})
	row.Children(func() {
		// One hit target selects the entry across its name and metadata.
		mainBtn := button.Button(entry.Name, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}, Content: func() {
			if browser {
				renderBrowserEntry(o, tok, iconPalette, item, active, disabled)
				return
			}
			ui.DynamicOn(active.Get, func(isActive bool) {
				tok := *o.host.view.Peek().tok
				// Context rows are non-selectable, so disabled covers both disabled
				// and context rows and keeps their icons at 0% neutral monochrome.
				iconTint := o.IconTint
				if disabled {
					iconTint = theme.TintPercent(0)
				}
				if entry.IsDir {
					iconPalette.DrawFolder(isActive && !disabled, 15, iconTint)
				} else {
					iconPalette.DrawFile(entry.Name, 15, iconTint)
				}

				renderHighlightedName(tok, entry.Name, item.Spans, isActive, disabled)

				if entry.IsDir && (entry.GitRepo || entry.GitBranch != "") {
					renderGitBadge(c, tok, entry.GitBranch, isActive)
				}

				if item.ContextRow {
					ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerContextFileHint", nil)).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary), s.SingleLine(true), s.Shrink(0)).AccessHidden(true)
				}
			})
		}}).Disabled(disabled).Style(s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Start), s.Gap(8)).
			Role(ui.RoleOption).AccessSelected(active.Get).DimDisabled(false).KeepFocus().TabStop(false)
		if entry.GitBranch != "" {
			mainBtn.Description(entry.GitBranch)
		}
		// The whole row supplies hover and press feedback. The embedded
		// button only carries the native hit target and click count.
		mainBtn.Style(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent), s.Scale(1)))
		if browser {
			mainBtn.Style(s.Gap(9), s.PaddingEnd(6))
			bindBrowserRow(o.host, mainBtn, pressed, item, act, disabled)
		} else {
			o.host.activation(mainBtn, pressed, func(clicks int) {
				if disabled {
					return
				}
				if act.available != nil && !act.available() {
					return
				}
				if clicks == 2 {
					if entry.IsDir {
						act.onDrill(item)
					} else if o.Mode == ModeFile {
						act.onConfirm(item)
					}
					return
				}
				if act.onSelect != nil {
					act.onSelect(item)
				}
			})
		}

		// Compact tabular file size in file-selection mode.
		if !entry.IsDir && o.Mode == ModeFile && (entry.Size > 0 || entry.SizeKnown) {
			if sz := pathcore.FormatCompactSize(entry.Size); sz != "" {
				ui.Text(sz).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Shrink(0)).AccessHidden(true)
			}
		}

		if browser {
			if entry.IsDir && !disabled {
				renderBrowserActions(v, item, active, hover, act)
			}
			return
		}

		if entry.IsDir && o.OnToggleFavorite != nil && !o.Disabled {
			ui.Show(func() bool { return hover.Get() || item.Favorite || active.Get() }, func() {
				renderFavoriteButton(o, c, entry.Name, item.Favorite, o.ReduceMotion, func() {
					if act.available != nil && !act.available() {
						return
					}
					if act.onFavorite != nil {
						act.onFavorite(item)
					}
				})
			})
		}

		if entry.IsDir && !disabled && act.onDrill != nil {
			ui.DynamicOn(active.Get, func(isActive bool) {
				renderDrillButton(o, c, isActive, o.ReduceMotion, func() {
					if act.available != nil && !act.available() {
						return
					}
					act.onDrill(item)
				})
			})
		}
	})
}

func renderHighlightedName(
	tok theme.Tokens,
	name string,
	spans []pathcore.MatchSpan,
	active bool,
	muted bool,
) ui.Element {
	baseColor := tok.Text.Primary
	baseWeight := s.Weight(500)
	if muted {
		baseColor = tok.Text.Muted
		baseWeight = 400
	} else if active {
		baseWeight = 600
	}

	if len(spans) == 0 {
		return ui.Text(name).Style(s.FontSize(tok.Typography.Label), s.FontWeight(baseWeight), s.TextColor(baseColor), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).AccessHidden(true)
	}

	if !utf8.ValidString(name) {
		name = string([]rune(name))
	}
	runeIndex, byteIndex := 0, 0
	byteOffset := func(target int) int {
		for runeIndex < target && byteIndex < len(name) {
			_, size := utf8.DecodeRuneInString(name[byteIndex:])
			byteIndex += size
			runeIndex++
		}
		return byteIndex
	}
	rich := make([]ui.Span, 0, len(spans)*2+1)
	matchInk := tok.Selection.Mark
	if muted {
		matchInk = tok.Text.Secondary
	}
	pos := 0
	for _, sp := range spans {
		start := byteOffset(sp.Start)
		end := byteOffset(sp.End)
		if start > pos {
			rich = append(rich, ui.Span{
				Text:  name[pos:start],
				Style: s.Of(s.TextColor(baseColor), s.FontWeight(s.Weight(baseWeight))),
			})
		}
		if end > start {
			spn := ui.Span{
				Text:  name[start:end],
				Style: s.Of(s.TextColor(matchInk), s.FontWeight(s.Weight(700))),
			}
			if !tok.Traits.FlatRestingSurfaces && !muted {
				spn.Style = s.Of(spn.Style, s.Background(tok.Selection.TextSurface))
			}
			rich = append(rich, spn)
		}
		pos = end
	}
	if pos < len(name) {
		rich = append(rich, ui.Span{
			Text:  name[pos:],
			Style: s.Of(s.TextColor(baseColor), s.FontWeight(s.Weight(baseWeight))),
		})
	}
	return ui.Spans(rich).Style(s.FontSize(tok.Typography.Label), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).AccessHidden(true)
}

func renderGitBadge(c *ui.Context, tok theme.Tokens, branch string, emphasized bool) {
	label := strings.TrimSpace(branch)
	if label == "" {
		label = "git"
	}
	tone := tok.Accent.Teal
	bg := neutralFace(tok, tok.Surface.Hover)
	edge := tok.Border.Subtle
	ink := tok.Text.Muted
	iconInk := tone.Mark
	if emphasized {
		bg = neutralFace(tok, tone.Surface)
		edge = tone.Border
		ink = tone.Text
	}

	ui.Row().Style(s.Shrink(0), s.MaxWidth(120), s.Height(20), s.Padding(0, 6), s.Gap(3), s.Align(s.Center), s.Radius(tok.Radius.Small), s.Background(bg), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge)).AccessHidden(true).Children(func() {
		ui.Icon(icons.GitBranch()).Style(s.Width(10.5), s.Height(10.5), s.TextColor(iconInk), s.Shrink(0))
		ui.Text(label).Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontWeight(500), s.TextColor(ink), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
	})
}

func renderFavoriteButton(o Options, c *ui.Context, name string, favorited, reduced bool, onClick func()) ui.Element {
	labelKey := "pathPickerAddFavorite"
	if favorited {
		labelKey = "pathPickerRemoveFavorite"
	}
	label := i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
	btn := button.IconButton(label+" "+name, icons.Star(), button.Style{
		Variant: button.Quiet, Size: button.Compact, Selected: prop.Flag(favorited),
	}).AccessSelected(favorited).Tooltip(label).KeepFocus().TabStop(false)
	o.host.click(btn, onClick)
	return btn
}

func renderDrillButton(o Options, c *ui.Context, isActive, reduced bool, onClick func()) {
	label := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerOpenFolder", nil)
	style := button.Style{Variant: button.Quiet, Size: button.Compact}
	var drill ui.Element
	if isActive {
		drill = button.Button("Tab", button.Options{EndIcon: func() *ui.SVG { return forwardChevron(peekDirection(c)) }, Style: style}).Label(label)
	} else {
		drill = button.IconButton(label, forwardChevron(peekDirection(c)), style)
	}
	drill.Tooltip(label).KeepFocus().TabStop(false)
	o.host.click(drill, onClick)
}

func renderLoadingSkeleton(h *binding, tok theme.Tokens, compact bool) {
	c := h.c
	rows := 5
	if compact {
		rows = 3
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(8, 8), s.Gap(6)).Role(ui.RoleStatus).
		Label(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerLoading", nil)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Padding(2, 4, 6, 4)).Children(func() {
			h.loadingIndicator()
			ui.Text(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerLoading", nil)).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true))
		})
		widths := []float32{168, 220, 144, 196, 158}
		skelStyle := skeleton.Style{Animation: skeleton.Static}
		for i := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Height(entryRowHeight), s.Padding(0, 8), s.Align(s.Center), s.Gap(10)).Children(func() {
				skeleton.Block(skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  16,
					Height: 16,
					Radius: tok.Radius.Small,
				}).Style(s.Shrink(0))
				skeleton.Block(skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  widths[i%len(widths)],
					Height: 12,
					Radius: tok.Radius.Small,
				})
			})
		}
	})
}

type statusCardSpec struct {
	icon            *ui.SVG
	tone            theme.Tone
	title           string
	detail          string
	errorText       string
	pathPreview     string
	primaryLabel    string
	primaryAction   func()
	primaryBusy     bool
	primaryDisabled bool
	secondLabel     string
	secondAction    func()
}

func renderStatusCard(o Options, c *ui.Context, tok theme.Tokens, spec statusCardSpec, reduced, compact bool, available func() bool) {
	padV := float32(28)
	if compact {
		padV = 14
	}

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(padV, 16), s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleStatus).Children(func() {
		if spec.icon != nil {
			wellSize := float32(36)
			iconSize := float32(18)
			if compact {
				wellSize = 30
				iconSize = 15
			}
			well := ui.Box().Style(s.Width(wellSize), s.Height(wellSize), s.Align(s.Center), s.Justify(s.Center), s.Radius(tok.Radius.Card)).AccessHidden(true)
			well.Style(tok.IconWellStyle(spec.tone.Mark))
			well.Children(func() {
				ui.Icon(spec.icon).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(tok.IconWellGlyph(spec.tone.Mark)))
			})
		}

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(spec.title).Style(s.FontSize(tok.Typography.Label), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.TextAlign(s.Center))
			if spec.detail != "" {
				ui.Text(spec.detail).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.LineHeight(theme.LineHeightCaption), s.TextAlign(s.Center))
			}
			if spec.pathPreview != "" {
				mark := spec.tone.Mark
				tag.Tag(spec.pathPreview, tag.Options{
					Size:      tag.TagMicro,
					Monospace: true,
					Color:     func() s.Color { return mark },
				}).Style(s.MaxWidth(s.Percent(96)), s.Padding(3, 8), s.Background(neutralFace(tok, spec.tone.Surface)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(spec.tone.Border))
			}
			if spec.errorText != "" {
				ui.Text(spec.errorText).Role(ui.RoleAlert).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text), s.LineHeight(theme.LineHeightCaption), s.TextAlign(s.Center))
			}
		})

		if spec.primaryAction != nil || spec.secondAction != nil {
			ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				action := func(label string, variant button.Variant, busy, disabled bool, run func()) {
					if run == nil {
						return
					}

					btn := button.Button(label, button.Options{Style: button.Style{
						Variant: variant, Size: button.Small, Busy: prop.Flag(busy),
					}}).Disabled(disabled)
					o.host.click(btn, func() {
						if available == nil || available() {
							run()
						}
					})
				}
				action(spec.primaryLabel, button.Neutral, spec.primaryBusy, spec.primaryDisabled, spec.primaryAction)
				action(spec.secondLabel, button.Quiet, false, false, spec.secondAction)
			})
		}
	})
}
