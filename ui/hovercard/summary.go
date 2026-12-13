package hovercard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/divider"
)

// Metric represents a single read-only figure and label pair inside Summary.
type Metric struct {
	Value string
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
	Title string
	// Subtitle is the secondary metadata line (such as a file path, branch, or URL host).
	Subtitle string
	// Monospace renders Subtitle in the system monospace family for paths, hashes, or URLs.
	Monospace bool
	// Status renders an optional trailing read-only badge or status indicator in the header.
	Status func()
	// Body is the read-only summary paragraph describing the referenced item.
	Body string
	// Extra renders optional supplementary read-only lines (such as diff statistics or tags).
	Extra func()
	// Metrics renders hairline-separated compact value/caption columns with tabular numerals.
	Metrics []Metric
	// FooterIcon renders an optional 13 DIP muted glyph beside Footer.
	FooterIcon *ui.SVG
	// Footer is a quiet single-line caption at the bottom of the card (such as relative time).
	Footer string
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
	root.Children(func() {
		if o.Icon != nil || o.Leading != nil || o.Title != "" || o.Subtitle != "" || o.Status != nil {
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
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							col := paintutil.TokenColor(tok, o.IconColor)
							return s.Of(
								s.Radius(tok.Radius.Card),
								tok.IconWellStyle(col),
							)
						}),
					)
					well.Children(func() {
						ui.Icon(o.Icon).Style(
							s.Width(18),
							s.Height(18),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								col := paintutil.TokenColor(tok, o.IconColor)
								return s.TextColor(tok.IconWellGlyph(col))
							}),
						)
					})
				} else if o.Leading != nil {
					o.Leading()
				}
				if o.Title != "" || o.Subtitle != "" || o.Status != nil {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						if o.Title != "" {
							ui.Row().Style(
								s.Width(s.Percent(100)),
								s.MinWidth(0),
								s.Gap(8),
								s.Align(s.Start),
							).Children(func() {
								ui.Text(o.Title).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.FontWeight(s.Semibold),
									s.LineHeight(1.32),
									s.Balance(true),
									s.MaxLines(2),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										return s.Of(
											s.FontSize(tok.Typography.Body),
											s.TextColor(tok.Text.Primary),
										)
									}),
								).Selectable()
								if o.Subtitle == "" && o.Status != nil {
									ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(o.Status)
								}
							})
						}
						if o.Subtitle != "" {
							ui.Row().Style(
								s.Width(s.Percent(100)),
								s.MinWidth(0),
								s.Gap(8),
								s.Align(s.Center),
							).Children(func() {
								ui.Text(o.Subtitle).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										if o.Monospace {
											return s.Of(
												s.FontSize(tok.Typography.Caption),
												s.TextColor(tok.Text.Secondary),
												s.Font(tok.Typography.MonoFont),
											)
										}
										return s.Of(
											s.FontSize(tok.Typography.Caption),
											s.TextColor(tok.Text.Secondary),
										)
									}),
								).Selectable()
								if o.Status != nil {
									ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(o.Status)
								}
							})
						} else if o.Title == "" && o.Status != nil {
							ui.Row().Style(s.Align(s.Center)).Children(o.Status)
						}
					})
				}
			})
		}

		if o.Body != "" {
			ui.Text(o.Body).Style(
				s.LineHeight(1.52),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Label),
						s.TextColor(tok.Text.Secondary),
					)
				}),
			).Selectable()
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
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Body),
									s.TextColor(tok.Text.Primary),
								)
							}),
						).Selectable()
						ui.Text(m.Label).Style(
							paintutil.Caption(tokens),
						)
					})
				}
			})
		}

		if o.Footer != "" {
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
				ui.Text(o.Footer).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.FontFeatures("tnum"),
					s.SingleLine(true),
					s.Ellipsis("…"),
					paintutil.Caption(tokens),
				)
			})
		}
	})
	return root
}
