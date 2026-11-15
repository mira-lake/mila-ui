package hovercard

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Metric represents a single read-only figure and label pair inside Summary.
type Metric struct {
	Value string
	Label string
}

// SummaryOptions configures the structured read-only Summary layout for file,
// session, link, and inline reference previews.
type SummaryOptions struct {
	// Icon renders a 18 DIP glyph inside a subtle 36x36 rounded container when non-nil.
	Icon *ui.SVG
	// IconColor tints Icon and its subtle container fill; zero uses theme secondary text.
	IconColor ui.Color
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
func Summary(c *ui.Context, o SummaryOptions) ui.Element {
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	root.Children(func() {
		if o.Icon != nil || o.Leading != nil || o.Title != "" || o.Subtitle != "" || o.Status != nil {
			ui.Row(c).FillWidth().MinWidth(0).Gap(10).AlignItems(ui.Start).Children(func() {
				if o.Icon != nil {
					tint := o.IconColor
					if tint.A == 0 {
						tint = pal.Secondary
					}
					bgAlpha := float32(0.10)
					if t.Dark {
						bgAlpha = 0.16
					}
					ui.Row(c).Size(36, 36).Shrink(0).Radius(9).
						AlignItems(ui.Center).Justify(ui.Center).
						Background(tint.Alpha(bgAlpha)).
						Border(1, tint.Alpha(bgAlpha*1.35)).
						Children(func() {
							ui.Icon(c, o.Icon).Size(18, 18).TextColor(tint)
						})
				} else if o.Leading != nil {
					o.Leading()
				}
				if o.Title != "" || o.Subtitle != "" || o.Status != nil {
					ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
						if o.Title != "" {
							ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
								ui.Text(c, o.Title).
									Grow(1).
									MinWidth(0).
									FontSize(theme.FontBody).
									FontWeight(600).
									LineHeight(1.32).
									TextColor(t.Text).
									Balance().
									MaxLines(2).
									Selectable()
								if o.Subtitle == "" && o.Status != nil {
									ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(o.Status)
								}
							})
						}
						if o.Subtitle != "" {
							ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
								sub := ui.Text(c, o.Subtitle).
									Grow(1).
									MinWidth(0).
									FontSize(theme.FontCaption).
									TextColor(pal.Secondary).
									SingleLine().
									Ellipsis("…").
									Selectable()
								if o.Monospace {
									sub.Font("monospace")
								}
								if o.Status != nil {
									ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(o.Status)
								}
							})
						} else if o.Title == "" && o.Status != nil {
							ui.Row(c).AlignItems(ui.Center).Children(o.Status)
						}
					})
				}
			})
		}

		if o.Body != "" {
			ui.Text(c, o.Body).
				FontSize(13).
				LineHeight(1.52).
				TextColor(pal.Secondary).
				Selectable()
		}

		if o.Extra != nil {
			ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(o.Extra)
		}

		if len(o.Metrics) > 0 {
			ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.60))
			ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(22).GapY(8).Children(func() {
				for i, m := range o.Metrics {
					c.Key(i)
					ui.Column(c).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, m.Value).
							FontSize(theme.FontBody).
							FontWeight(600).
							FontFeatures("tnum").
							TextColor(t.Text).
							Selectable()
						ui.Text(c, m.Label).
							FontSize(theme.FontCaption).
							TextColor(t.TextMuted)
					})
				}
			})
		}

		if o.Footer != "" {
			foot := ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center)
			if len(o.Metrics) == 0 {
				foot.Margin(2, 0, 0, 0)
			}
			foot.Children(func() {
				if o.FooterIcon != nil {
					ui.Icon(c, o.FooterIcon).Size(13, 13).Shrink(0).TextColor(t.TextMuted)
				}
				ui.Text(c, o.Footer).
					Grow(1).
					MinWidth(0).
					FontSize(theme.FontCaption).
					FontFeatures("tnum").
					TextColor(t.TextMuted).
					SingleLine().
					Ellipsis("…")
			})
		}
	})
	return root
}
