package hovercard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Metric represents a single read-only figure and label pair inside Summary.
type Metric struct {
	// Value is the formatted primary metric figure rendered above Label.
	Value string
	// Label describes the metric shown beneath Value.
	Label string
}

// SummaryOptions configures the structured read-only Summary layout for file,
// session, link, and inline reference previews.
type SummaryOptions struct {
	// Icon renders an 18 DIP glyph inside a subtle 36x36 rounded container when non-nil.
	Icon *ui.SVG
	// IconColor tints Icon and its subtle container fill; zero uses theme secondary text.
	IconColor s.Color
	// Leading renders a custom leading visual when Icon is nil.
	Leading func()
	// Title is the primary bold heading of the preview card.
	Title prop.Text
	// Subtitle is the secondary metadata line (such as a file path, branch, or URL host).
	Subtitle prop.Text
	// Monospace renders Subtitle in the system monospace family for paths, hashes, or URLs.
	Monospace bool
	// Status renders an optional trailing read-only badge or status indicator in the header.
	Status func()
	// Body is the read-only summary paragraph describing the referenced item.
	Body prop.Text
	// Extra renders optional supplementary read-only lines (such as diff statistics or tags).
	Extra func()
	// Metrics renders hairline-separated compact value/caption columns with tabular numerals.
	Metrics []Metric
	// FooterIcon renders an optional 13 DIP muted glyph beside Footer.
	FooterIcon *ui.SVG
	// Footer is a quiet single-line caption at the bottom of the card (such as relative time).
	Footer prop.Text
}

func memoText(src prop.Text) (*ui.Memo[string], *ui.Memo[bool]) {
	if src == nil {
		return nil, nil
	}
	txt := ui.NewMemo(src)
	has := ui.NewMemo(func() bool { return txt.Get() != "" })
	return txt, has
}

func renderStatusSlot(status func(), noShrink bool, cond *ui.Memo[bool]) {
	if status == nil {
		return
	}
	build := func() {
		row := ui.Row().Style(s.Align(s.Center))
		if noShrink {
			row.Style(s.NoShrink(true))
		}
		row.Children(status)
	}
	if cond == nil {
		build()
		return
	}
	ui.Show(cond, build)
}

// Summary builds a structured read-only preview layout inside a HoverCard.
// All rendered elements are non-focusable read-only text and visuals; text is
// selectable for copying paths or summaries without moving keyboard focus.
func Summary(o SummaryOptions) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Percent(100)),
		s.MinWidth(0),
		s.Gap(12),
	)
	tokens := paintutil.ObserveTheme(root)

	titleText, hasTitle := memoText(o.Title)
	subtitleText, hasSubtitle := memoText(o.Subtitle)
	readTitle := func() bool { return hasTitle != nil && hasTitle.Get() }
	readSubtitle := func() bool { return hasSubtitle != nil && hasSubtitle.Get() }

	renderHeader := func() {
		ui.Row().Style(
			s.Width(s.Percent(100)),
			s.MinWidth(0),
			s.Gap(10),
			s.Align(s.Start),
		).Children(func() {
			if o.Icon != nil {
				well := ui.Row().Style(
					s.Width(36),
					s.Height(36),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
					paintutil.CardRadius(tokens),
					paintutil.IconWell(tokens, o.IconColor),
				)
				well.Children(func() {
					ui.Icon(o.Icon).Style(
						s.Width(18),
						s.Height(18),
						s.TextColor(func() s.Color {
							tok := tokens.Get()
							return tok.IconWellGlyph(paintutil.TokenColor(tok, o.IconColor))
						}),
					)
				})
			} else if o.Leading != nil {
				o.Leading()
			}

			if o.Title != nil || o.Subtitle != nil || o.Status != nil {
				showMeta := ui.NewMemo(func() bool {
					return o.Status != nil || readTitle() || readSubtitle()
				})
				ui.Show(showMeta, func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						if hasTitle != nil {
							var showTitleStatus *ui.Memo[bool]
							if o.Status != nil && hasSubtitle != nil {
								showTitleStatus = ui.NewMemo(func() bool { return !hasSubtitle.Get() })
							}
							ui.Show(hasTitle, func() {
								ui.Row().Style(
									s.Width(s.Percent(100)),
									s.MinWidth(0),
									s.Gap(8),
									s.Align(s.Start),
								).Children(func() {
									ui.Text(titleText.Get).Style(
										s.Grow(1),
										s.MinWidth(0),
										s.FontWeight(s.Semibold),
										s.LineHeight(1.32),
										s.Balance(true),
										s.MaxLines(2),
										paintutil.PrimaryBody(tokens),
									).Selectable()
									renderStatusSlot(o.Status, true, showTitleStatus)
								})
							})
						}
						if hasSubtitle != nil {
							ui.Show(hasSubtitle, func() {
								ui.Row().Style(
									s.Width(s.Percent(100)),
									s.MinWidth(0),
									s.Gap(8),
									s.Align(s.Center),
								).Children(func() {
									sub := ui.Text(subtitleText.Get).Style(
										s.Grow(1),
										s.MinWidth(0),
										s.SingleLine(true),
										s.Ellipsis("…"),
										paintutil.SecondaryCaption(tokens),
									).Selectable()
									if o.Monospace {
										sub.Style(s.Font(func() string { return tokens.Get().Typography.MonoFont }))
									}
									renderStatusSlot(o.Status, true, nil)
								})
							})
						}
						if o.Status != nil {
							var showSoloStatus *ui.Memo[bool]
							if hasTitle != nil || hasSubtitle != nil {
								showSoloStatus = ui.NewMemo(func() bool { return !readTitle() && !readSubtitle() })
							}
							renderStatusSlot(o.Status, false, showSoloStatus)
						}
					})
				})
			}
		})
	}

	root.Children(func() {
		if o.Icon != nil || o.Leading != nil || o.Status != nil {
			renderHeader()
		} else if hasTitle != nil || hasSubtitle != nil {
			showHeader := ui.NewMemo(func() bool { return readTitle() || readSubtitle() })
			ui.Show(showHeader, renderHeader)
		}

		if bodyText, hasBody := memoText(o.Body); hasBody != nil {
			ui.Show(hasBody, func() {
				ui.Text(bodyText.Get).Style(
					s.LineHeight(1.52),
					paintutil.SecondaryLabel(tokens),
				).Selectable()
			})
		}

		if o.Extra != nil {
			ui.Column().Style(
				s.Width(s.Percent(100)),
				s.MinWidth(0),
				s.Gap(6),
			).Children(o.Extra)
		}

		if len(o.Metrics) > 0 {
			divider.Divider(divider.Options{Decorative: true})
			ui.Row().Style(
				s.Width(s.Percent(100)),
				s.MinWidth(0),
				s.Wrap(true),
				s.GapX(22),
				s.GapY(8),
			).Children(func() {
				for i, m := range o.Metrics {
					ui.Column().Key(i).Style(s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(m.Value).Style(
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							paintutil.PrimaryBody(tokens),
						).Selectable()
						ui.Text(m.Label).Style(
							paintutil.Caption(tokens),
						)
					})
				}
			})
		}

		if footerText, hasFooter := memoText(o.Footer); hasFooter != nil {
			ui.Show(hasFooter, func() {
				foot := ui.Row().Style(
					s.Width(s.Percent(100)),
					s.MinWidth(0),
					s.Gap(6),
					s.Align(s.Center),
				)
				if len(o.Metrics) == 0 {
					foot.Style(s.MarginTop(2))
				}
				foot.Children(func() {
					if o.FooterIcon != nil {
						ui.Icon(o.FooterIcon).Style(
							s.Width(13),
							s.Height(13),
							s.NoShrink(true),
							paintutil.MutedText(tokens),
						)
					}
					ui.Text(footerText.Get).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.FontFeatures("tnum"),
						s.SingleLine(true),
						s.Ellipsis("…"),
						paintutil.Caption(tokens),
					)
				})
			})
		}
	})
	return root
}
