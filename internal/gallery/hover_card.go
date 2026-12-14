package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var hoverCardIDs = []string{
	"hover-card-inline",
	"hover-card-handoff",
	"hover-card-placement",
}

const hoverCardBasePage = 620

func hoverCardIndex(id string) int { return slices.Index(hoverCardIDs, id) }

func hoverCardCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "hoverCard"+key, args...)
}

type hoverCardCodeKey struct {
	Locale            string
	Placement         string
	Disabled, Reduced bool
}

type hoverCardDemo struct {
	Scope                           hovercard.Scope
	bindRowLabels                   func(index int, title, meta ui.Element)
	LastOpened, Selected, Placement *ui.Signal[string]
	Activations                     *ui.Signal[int]
	Disabled, Reduced               *ui.Signal[bool]
	code                            exampleCodeCache
}

type hoverCardFamily struct {
	Forms    [3]hoverCardDemo
	Modules  [3]hoverCardDemo
	Previews [3]hoverCardDemo
}

func (d *hoverCardDemo) ensureSeeded() {
	if d.Selected != nil {
		return
	}
	d.Selected = ui.NewSignal("overlay-timing-audit")
	d.Placement = ui.NewSignal("bottom")
	d.Activations = ui.NewSignal(0)
	d.LastOpened = ui.NewSignal("")
	d.Disabled = ui.NewSignal(false)
	d.Reduced = ui.NewSignal(false)
}

func hoverCardPlacement(key string) (hovercard.Placement, string) {
	switch key {
	case "top":
		return hovercard.Top, "hovercard.Top"
	case "end":
		return hovercard.EndStart, "hovercard.EndStart"
	case "start":
		return hovercard.StartStart, "hovercard.StartStart"
	default:
		return hovercard.BottomStart, "hovercard.BottomStart"
	}
}

type hoverTint func(*theme.Tokens) style.Color

func hoverBrand(t *theme.Tokens) style.Color     { return t.Brand.Primary }
func hoverSecondary(t *theme.Tokens) style.Color { return t.Text.Secondary }
func hoverAccent(*theme.Tokens) style.Color      { return style.Palette.Accent }
func hoverSuccess(*theme.Tokens) style.Color     { return style.Palette.Success }

// Summary takes a fixed icon color. Keep its content in sync with the current palette.
func hoverCardSummary(tint hoverTint, o hovercard.SummaryOptions) {
	mount.Keyed(theme.Color(tint), func(col style.Color) {
		o.IconColor = col
		hovercard.Summary(o)
	})
}

func hoverCardButton(label string, content func()) ui.Element {
	b := button.Button(label, button.Options{
		Style:   button.Style{Variant: button.Quiet},
		Content: content,
	}).Style(style.Height(style.Auto))
	ui.Watch(theme.TokensOf().Get, func(t, _ *theme.Tokens) {
		b.FocusRing(t.Mode != theme.AppearanceBlack)
	})
	return b
}

// Inline reference chips have the same dimensions as compact attachments.
func (d *hoverCardDemo) triggerChip(id, label string, icon *ui.SVG, tint hoverTint) ui.Element {
	b := hoverCardButton(label, func() {
		ui.Icon(icon).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(theme.Color(tint))).AccessHidden(true)
		ui.Text(label).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.Text), style.SingleLine(true))
	}).Style(style.Height(26), style.Padding(0, 8), style.Gap(6), style.Align(style.Center), style.Cursor(style.CursorPointer))
	b.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		bg, border := tok.Surface.Raised, tok.Border.Control
		hover, hoverBorder := tok.Surface.Hover, tok.Border.Strong
		pressed, pressedBorder := tok.Surface.Pressed, tok.Border.Strong
		if d.Scope.ActiveID() == id {
			bg, border = tok.Selection.Surface, tok.Selection.Border
			hover, hoverBorder = bg, border
		}
		var focus style.Attr
		if tok.Mode == theme.AppearanceBlack {
			bg, hover, pressed = tok.Surface.Canvas, tok.Surface.Canvas, tok.Surface.Canvas
			pressedBorder = tok.Action.SecondaryBorderPressed
			focus = style.Focused(style.BorderColor(tok.Focus.Ring))
			if tok.Focus.Width > theme.BorderWidthStrong {
				focus = style.Of(focus, style.FocusVisible(style.Shadow(style.BoxShadow{Spread: tok.Focus.Width - 1, Inset: true, Color: tok.Focus.Ring})))
			}
		}
		return style.Of(style.Radius(tok.Radius.Control), style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border), tok.Shadow.Subtle.Attr(),
			style.Hover(style.Background(hover), style.BorderColor(hoverBorder)), style.Pressed(style.Background(pressed), style.BorderColor(pressedBorder)), focus)
	}))

	return b
}

func renderHoverCardPreview(index int, d *hoverCardDemo) {
	c := ui.Current()
	d.ensureSeeded()

	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(124), style.Padding(10, 0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		surface.Card(surface.CardInfo).Style(style.MaxWidth(480), style.MinWidth(0), style.Padding(18, 22)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				switch index {
				case 0:

					chip := d.triggerChip("preview-router", "internal/http/router.go", icons.Must("file-code"), hoverBrand)
					hovercard.HoverCard(chip, hovercard.Options{
						ID:    "preview-router",
						Scope: &d.Scope,
					}, func() {
						hoverCardSummary(hoverBrand, hovercard.SummaryOptions{
							Icon:       icons.Must("file-code"),
							Title:      hoverCardCopy(c.Locale(), "RefFileTitle"),
							Subtitle:   "internal/http/router.go",
							Monospace:  true,
							Body:       hoverCardCopy(c.Locale(), "RefFileBody"),
							FooterIcon: icons.Must("clock"),
							Footer:     hoverCardCopy(c.Locale(), "RefFileFooter"),
						})
					})
				case 1:
					for i, item := range []struct {
						id, label, icon string
						tint            hoverTint
					}{
						{"preview-s0", "feat/hover-corridor", "terminal", hoverAccent},
						{"preview-s1", "router.go", "file-code", hoverBrand},
					} {
						chip := d.triggerChip(item.id, item.label, icons.Must(item.icon), item.tint)
						titleKey := fmt.Sprintf("Row%dTitle", i*2)
						bodyKey := fmt.Sprintf("Row%dBody", i*2)
						hovercard.HoverCard(chip, hovercard.Options{
							ID:    item.id,
							Scope: &d.Scope,
						}, func() {
							hoverCardSummary(item.tint, hovercard.SummaryOptions{
								Icon:      icons.Must(item.icon),
								Title:     hoverCardCopy(c.Locale(), titleKey),
								Subtitle:  item.label,
								Monospace: true,
								Body:      hoverCardCopy(c.Locale(), bodyKey),
							})
						})
					}
				default:

					chip := d.triggerChip("preview-manifest", hoverCardCopy(c.Locale(), "ManifestTrigger"), icons.Must("sliders-horizontal"), hoverAccent)
					hovercard.HoverCard(chip, hovercard.Options{
						ID:        "preview-manifest",
						Scope:     &d.Scope,
						Placement: hovercard.Top,
					}, func() {
						hoverCardSummary(hoverAccent, hovercard.SummaryOptions{
							Icon:      icons.Must("sliders-horizontal"),
							Title:     hoverCardCopy(c.Locale(), "ManifestTitle"),
							Subtitle:  "mygo.json",
							Monospace: true,
							Body:      hoverCardCopy(c.Locale(), "ManifestBody"),
						})
					})
				}
			})
		})
	})
}

func renderHoverCardInline(d *hoverCardDemo) {
	c := ui.Current()
	d.ensureSeeded()

	locale := c.Locale()

	activate := func(target string) {
		d.LastOpened.Set(target)
		d.Activations.Set(d.Activations.Peek() + 1)
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(4, 0, 20, 0)).Children(func() {
		surface.Card(surface.CardInfo).Style(style.Width(style.Fill), style.MaxWidth(580), style.MinWidth(0), style.Padding(18, 20), style.Gap(14)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(hoverCardCopy(locale, "NoteHeading")).Style(style.FontSize(15), style.FontWeight(600))

				ui.Text(hoverCardCopy(locale, "NoteLead")).Style(style.FontSize(13), style.LineHeight(1.55), style.TextColor(theme.Color(hoverSecondary)))
			})

			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.GapX(8), style.GapY(8), style.Align(style.Center)).Children(func() {
				fileChip := d.triggerChip("ref-file", "internal/http/router.go", icons.Must("file-code"), hoverBrand)
				fileChip.OnClick(func() { activate("internal/http/router.go") })
				hovercard.HoverCard(fileChip, func() hovercard.Options {
					return hovercard.Options{
						ID:           "ref-file",
						Scope:        &d.Scope,
						Disabled:     d.Disabled.Get(),
						ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					hoverCardSummary(hoverBrand, hovercard.SummaryOptions{
						Icon:      icons.Must("file-code"),
						Title:     hoverCardCopy(locale, "RefFileTitle"),
						Subtitle:  "internal/http/router.go",
						Monospace: true,
						Status: func() {
							diffviewer.DiffStats(diffviewer.DiffStatsOptions{
								Added:   48,
								Deleted: 11,
								Status:  diffviewer.StatsComplete,
							})
						},
						Body: hoverCardCopy(locale, "RefFileBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefFileMetric0Val"), Label: hoverCardCopy(locale, "RefFileMetric0Label")},
							{Value: hoverCardCopy(locale, "RefFileMetric1Val"), Label: hoverCardCopy(locale, "RefFileMetric1Label")},
						},
						FooterIcon: icons.Must("clock"),
						Footer:     hoverCardCopy(locale, "RefFileFooter"),
					})
				})

				sessChip := d.triggerChip("ref-session", "overlay-focus-audit", icons.Must("terminal"), hoverAccent)
				sessChip.OnClick(func() { activate("overlay-focus-audit") })
				hovercard.HoverCard(sessChip, func() hovercard.Options {
					return hovercard.Options{
						ID:           "ref-session",
						Scope:        &d.Scope,
						Disabled:     d.Disabled.Get(),
						ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					hoverCardSummary(hoverAccent, hovercard.SummaryOptions{
						Icon:      icons.Must("terminal"),
						Title:     hoverCardCopy(locale, "RefSessionTitle"),
						Subtitle:  "feat/overlay-focus",
						Monospace: true,
						Status: func() {
							tag.Tag(hoverCardCopy(locale, "RefSessionTag"), tag.Options{Tone: func() tag.Tone { return tag.TagSuccess }})
						},
						Body: hoverCardCopy(locale, "RefSessionBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefSessionMetric0Val"), Label: hoverCardCopy(locale, "RefSessionMetric0Label")},
							{Value: hoverCardCopy(locale, "RefSessionMetric1Val"), Label: hoverCardCopy(locale, "RefSessionMetric1Label")},
						},
						FooterIcon: icons.Must("git-branch"),
						Footer:     hoverCardCopy(locale, "RefSessionFooter"),
					})
				})

				specChip := d.triggerChip("ref-spec", "surface.Popover", icons.Must("link-2"), hoverSecondary)
				specChip.OnClick(func() { activate("ui/surface/surface.go") })
				hovercard.HoverCard(specChip, func() hovercard.Options {
					return hovercard.Options{
						ID:           "ref-spec",
						Scope:        &d.Scope,
						Disabled:     d.Disabled.Get(),
						ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					hoverCardSummary(hoverSecondary, hovercard.SummaryOptions{
						Icon:      icons.Must("link-2"),
						Title:     hoverCardCopy(locale, "RefSpecTitle"),
						Subtitle:  "ui/surface/surface.go",
						Monospace: true,
						Body:      hoverCardCopy(locale, "RefSpecBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefSpecMetric0Val"), Label: hoverCardCopy(locale, "RefSpecMetric0Label")},
							{Value: hoverCardCopy(locale, "RefSpecMetric1Val"), Label: hoverCardCopy(locale, "RefSpecMetric1Label")},
						},
						FooterIcon: icons.Must("book-open"),
						Footer:     hoverCardCopy(locale, "RefSpecFooter"),
					})
				})
			})

			ui.Text(hoverCardCopy(locale, "InlineHint")).Style(cardCaption(), style.TextColor(style.Palette.TextMuted))
		})
	})
}

func renderHoverCardHandoff(d *hoverCardDemo) {
	c := ui.Current()
	d.ensureSeeded()

	locale := c.Locale()

	type rowSpec struct {
		id, icon string
		tint     hoverTint
		mono     bool
		idx      int
	}
	rows := []rowSpec{
		{"overlay-timing-audit", "terminal", hoverAccent, false, 0},
		{"wasm-bundle-trim", "cpu", hoverSuccess, false, 1},
		{"internal/http/router.go", "file-code", hoverBrand, true, 2},
		{"cmd/gallery/main.go", "file-code", hoverSecondary, true, 3},
	}

	size := c.Size()
	justify := func() style.Alignment {
		if w := size.Get().Width; w > 0 && w < 960 {
			return style.Start
		}
		return style.Center
	}
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(228), style.Align(style.Start), style.Justify(justify)).Children(func() {
		surface.Card(surface.CardInfo).Style(style.Width(style.Fill), style.MaxWidth(396), style.MinWidth(0), style.Padding(12), style.Gap(8)).Children(func() {
			ui.Text(hoverCardCopy(locale, "ListHeading")).
				Style(cardCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Margin(2, 4, 2, 4))

			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
				for _, r := range rows {
					title := hoverCardCopy(locale, fmt.Sprintf("Row%dTitle", r.idx))
					meta := hoverCardCopy(locale, fmt.Sprintf("Row%dMeta", r.idx))
					sub := hoverCardCopy(locale, fmt.Sprintf("Row%dSub", r.idx))
					body := hoverCardCopy(locale, fmt.Sprintf("Row%dBody", r.idx))
					rowBtn := hoverCardButton(title, func() {
						ui.Icon(icons.Must(r.icon)).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.TextColor(theme.Color(r.tint)))
						txt := ui.Text(title).Style(style.Grow(1), style.MinWidth(0), style.FontSize(13), style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
						if r.mono {
							txt.Style(hoverCardMono())
						}
						// Reserve a permanent trailing indicator slot so activating a
						// preview never shifts the timestamp or shrinks title width.
						ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
							stamp := ui.Text(meta).Style(style.NoShrink(true), cardCaption(), style.FontFeatures("tnum"), paintutil.MutedText(theme.TokensOf()))
							if d.bindRowLabels != nil {
								d.bindRowLabels(r.idx, txt, stamp)
							}
							ui.Box().Style(style.Width(2.5), style.Height(16), style.NoShrink(true), theme.Style(func(tok *theme.Tokens) style.Attr {
								col := style.Transparent
								if d.Scope.ActiveID() == r.id {
									col = tok.Selection.Mark
								}
								return style.Of(style.Radius(tok.Radius.Micro), style.Background(col))
							}))
						})
					}).Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(40), style.Padding(8, 6, 8, 10), style.Gap(10), style.Align(style.Center), style.Justify(style.Start), style.Cursor(style.CursorPointer))
					rowBtn.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						black := tok.Mode == theme.AppearanceBlack
						active := d.Scope.ActiveID() == r.id
						bg, border := style.Transparent, style.Transparent
						hover, hoverBorder := tok.Surface.Hover, tok.Border.Subtle
						pressed, pressedBorder := tok.Surface.Pressed, tok.Border.Strong
						var focus style.Attr
						if black {
							hover, hoverBorder = tok.Surface.Canvas, tok.Border.Strong
							pressed, pressedBorder = tok.Surface.Canvas, tok.Action.SecondaryBorderPressed
							focus = style.FocusVisible(style.Background(tok.Surface.Canvas), style.BorderColor(tok.Focus.Ring))
						}
						if active {
							bg, border = tok.Selection.Surface, tok.Selection.Border
							if black {
								bg = tok.Surface.Canvas
							}
							hover, hoverBorder = bg, border
						} else if d.Selected.Get() == r.id {
							bg, border = tok.Surface.Subtle, tok.Border.Subtle
							if black {
								bg, border = tok.Surface.Canvas, tok.Border.Base
							}
						}
						return style.Of(style.Radius(tok.Radius.Card), style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border),
							style.Hover(style.Background(hover), style.BorderColor(hoverBorder)), focus, style.Pressed(style.Background(pressed), style.BorderColor(pressedBorder)))
					}))

					rowBtn.OnClick(func() {
						d.Selected.Set(r.id)
					})

					hovercard.HoverCard(rowBtn, func() hovercard.Options {
						return hovercard.Options{
							ID:           r.id,
							Scope:        &d.Scope,
							Placement:    hovercard.EndStart,
							ReduceMotion: d.Reduced.Get(),
						}
					}, func() {
						hoverCardSummary(r.tint, hovercard.SummaryOptions{
							Icon:       icons.Must(r.icon),
							Title:      title,
							Subtitle:   sub,
							Monospace:  true,
							Body:       body,
							FooterIcon: icons.Must("clock"),
							Footer:     meta,
						})
					})
				}
			})
		})
	})
}

func hoverCardMono() style.Attr {
	return theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) })
}

func renderHoverCardPlacement(d *hoverCardDemo) {
	c := ui.Current()
	d.ensureSeeded()

	locale := c.Locale()
	size := c.Size()
	surface.Card(surface.CardInfo).Style(style.Width(style.Fill), style.MaxWidth(680), style.MinWidth(0), style.Padding(0), style.Gap(0)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(0), style.Align(style.Stretch)).Children(func() {
			ui.DynamicOn(func() bool {
				w := size.Get().Width
				return w > 0 && w < 620
			}, func(narrow bool) {
				rail := ui.Column().Style(style.MinWidth(0), style.Padding(14), style.Gap(8), style.BorderColor(style.Palette.Border.Alpha(0.55)))
				if narrow {
					rail.Style(style.Width(style.Fill), style.BorderWidth(0, 0, 1, 0))
				} else {
					rail.Style(style.Width(148), style.NoShrink(true), style.BorderWidth(0, 1, 0, 0))
				}
				rail.Children(func() {
					ui.Text(hoverCardCopy(locale, "PlaceLabel")).
						Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.Margin(0, 4, 2, 4))

					opts := []struct{ id, key string }{
						{"bottom", "PlaceBottom"},
						{"top", "PlaceTop"},
						{"end", "PlaceEnd"},
						{"start", "PlaceStart"},
					}
					var list ui.Element
					if narrow {
						list = ui.Row().Style(style.Wrap(true), style.Gap(6))
					} else {
						list = ui.Column().Style(style.Gap(3))
					}
					list.Style(style.Width(style.Fill)).Children(func() {
						for _, opt := range opts {
							lbl := hoverCardCopy(locale, opt.key)
							selected := func() bool { return d.Placement.Get() == opt.id }
							b := button.Button(lbl, button.Options{
								Style: button.Style{Variant: button.Quiet, Selected: selected},
								Content: func() {
									ui.Text(lbl).Style(style.FontSize(12), style.FontWeight(func() style.Weight {
										if selected() {
											return 600
										}
										return 400
									}), style.SingleLine(true))
								},
							}).
								Style(style.Height(style.Auto), style.MinHeight(28), style.Padding(5, 9), style.Radius(6), style.Align(style.Center), style.Justify(style.Start)).
								Role(ui.RoleRadio)
							if !narrow {
								b.Style(style.Width(style.Fill))
							}
							b.Style(theme.Style(func(t *theme.Tokens) style.Attr {
								bg, fg, border := style.Transparent, t.Text.Secondary, style.Transparent
								hover := style.Palette.SurfaceHover
								if selected() {
									bg, fg, border = style.Palette.Surface, style.Palette.Text, style.Palette.Border.Alpha(0.85)
									hover = bg
								}
								return style.Of(style.Background(bg), style.TextColor(fg), style.BorderWidth(1), style.BorderColor(border),
									style.Hover(style.Background(hover), style.BorderColor(border), style.TextColor(style.Palette.Text)))
							}))
							b.OnClick(func() { d.Placement.Set(opt.id) })
						}
					})
				})
			})

			ui.Row().Style(style.Grow(1), style.MinWidth(220), style.Wrap(true), style.Gap(14), style.Padding(36, 20, 40, 20), style.Align(style.Center), style.Justify(style.Center), style.MinHeight(156)).Children(func() {
				mBtn := d.triggerChip("manifest", hoverCardCopy(locale, "ManifestTrigger"), icons.Must("sliders-horizontal"), hoverAccent)
				hovercard.HoverCard(mBtn, func() hovercard.Options {
					placement, _ := hoverCardPlacement(d.Placement.Get())
					return hovercard.Options{
						ID:           "manifest",
						Scope:        &d.Scope,
						Placement:    placement,
						ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					hoverCardSummary(hoverAccent, hovercard.SummaryOptions{
						Icon:      icons.Must("sliders-horizontal"),
						Title:     hoverCardCopy(locale, "ManifestTitle"),
						Subtitle:  "mygo.json",
						Monospace: true,
						Body:      hoverCardCopy(locale, "ManifestBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "ManifestMetric0Val"), Label: hoverCardCopy(locale, "ManifestMetric0Label")},
							{Value: hoverCardCopy(locale, "ManifestMetric1Val"), Label: hoverCardCopy(locale, "ManifestMetric1Label")},
						},
						FooterIcon: icons.Must("compass"),
						Footer:     hoverCardCopy(locale, "ManifestFooter"),
					})
				})

				lBtn := d.triggerChip("verification-log", hoverCardCopy(locale, "LogTrigger"), icons.Must("scroll-text"), hoverBrand)
				hovercard.HoverCard(lBtn, func() hovercard.Options {
					placement, _ := hoverCardPlacement(d.Placement.Get())
					return hovercard.Options{
						ID:           "verification-log",
						Scope:        &d.Scope,
						Placement:    placement,
						MaxHeight:    208,
						ReduceMotion: d.Reduced.Get(),
					}
				}, func() {
					hoverCardSummary(hoverBrand, hovercard.SummaryOptions{
						Icon:      icons.Must("scroll-text"),
						Title:     hoverCardCopy(locale, "LogTitle"),
						Subtitle:  hoverCardCopy(locale, "LogSub"),
						Monospace: true,
						Extra: func() {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(0.60)), style.Margin(0, 0, 2, 0))
							for i := range 8 {
								ui.Text(hoverCardCopy(locale, fmt.Sprintf("LogLine%d", i))).
									Style(style.FontSize(12), style.LineHeight(1.5), hoverCardMono(), style.TextColor(theme.Color(hoverSecondary))).
									Selectable()
							}
						},
					})
				})
			})
		})
	})
}

func hoverCardSource(index int, language string, key hoverCardCodeKey) string {
	switch index {
	case 1:
		return fmt.Sprintf(`var scope hovercard.Scope
for _, item := range items {
    row := button.Button(item.Title, button.Options{})
    row.OnClick(func() { selected = item.ID })
    hovercard.HoverCard(row, hovercard.Options{
        ID:           item.ID,
        Scope:        &scope,
        Placement:    hovercard.EndStart,
        ReduceMotion: %t,
    }, func() {
        hovercard.Summary(hovercard.SummaryOptions{
            Icon:      item.Icon,
            Title:     item.Title,
            Subtitle:  item.Subtitle,
            Monospace: true,
            Body:      item.Summary,
            Footer:    item.Updated,
        })
    })
}`, key.Reduced)
	case 2:
		_, placeSym := hoverCardPlacement(key.Placement)
		return fmt.Sprintf(`trigger := button.Button(%q, button.Options{})
hovercard.HoverCard(trigger, hovercard.Options{
    ID:           "verification-log",
    Placement:    %s,
    MaxHeight:    208,
    ReduceMotion: %t,
}, func() {
    hovercard.Summary(hovercard.SummaryOptions{
        Icon:      icons.Must("scroll-text"),
        Title:     %q,
        Subtitle:  %q,
        Monospace: true,
        Extra: func() {
            for _, line := range logLines {
                ui.Text(line).Style(style.FontSize(12), theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) })).Selectable()
            }
        },
    })
})`, hoverCardCopy(language, "LogTrigger"), placeSym, key.Reduced, hoverCardCopy(language, "LogTitle"), hoverCardCopy(language, "LogSub"))
	default:
		return fmt.Sprintf(`chip := button.Button("internal/http/router.go", button.Options{})
chip.OnClick(func() { openFile("internal/http/router.go") })
hovercard.HoverCard(chip, hovercard.Options{
    ID:           "ref-file",
    Scope:        &scope,
    Disabled:     %t,
    ReduceMotion: %t,
}, func() {
    hovercard.Summary(hovercard.SummaryOptions{
        Icon:       icons.Must("file-code"),
        Title:      %q,
        Subtitle:   "internal/http/router.go",
        Monospace:  true,
        Body:       %q,
        Metrics:    []hovercard.Metric{{Value: %q, Label: %q}},
        FooterIcon: icons.Must("clock"),
        Footer:     %q,
    })
})`, key.Disabled, key.Reduced,
			hoverCardCopy(language, "RefFileTitle"),
			hoverCardCopy(language, "RefFileBody"),
			hoverCardCopy(language, "RefFileMetric0Val"),
			hoverCardCopy(language, "RefFileMetric0Label"),
			hoverCardCopy(language, "RefFileFooter"))
	}
}

func (s *State) hoverCardSections(index int) documentDetail {
	d := &s.HoverCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.HoverCards.Modules[index]
	}
	d.ensureSeeded()
	locale := s.locale
	module := s.Browser.ModuleStageOnly
	moduleID := s.Browser.Module
	buildCode := func() string {
		key := hoverCardCodeKey{Locale: locale, Placement: d.Placement.Get(), Disabled: d.Disabled.Get(), Reduced: d.Reduced.Get()}
		if d.code.matches(key) {
			return d.code.text
		}
		return d.code.store(key, hoverCardSource(index, locale, key))
	}
	var feedback func()
	if index < 2 {
		feedback = func() {
			active := func() bool {
				if index == 0 {
					return d.LastOpened.Get() != ""
				}
				return d.Scope.IsOpen()
			}
			message := func() string {
				if index == 0 {
					if !active() {
						return hoverCardCopy(locale, "FeedbackIdle")
					}
					return hoverCardCopy(locale, "FeedbackOpened", map[string]any{"target": d.LastOpened.Get(), "count": d.Activations.Get()})
				}
				label := d.Scope.ActiveID()
				if label == "" {
					label = hoverCardCopy(locale, "ListNone")
				}
				return hoverCardCopy(locale, "ListFeedback", map[string]any{"selected": d.Selected.Get(), "active": label})
			}
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				if index == 0 {
					ui.Show(active, func() {
						ui.Icon(icons.Must("circle-check")).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.Success))
					})
				}
				ui.Text(message).Role(ui.RoleStatus).Style(cardCaption(), style.FontFeatures("tnum"), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
					if active() {
						return t.Text.Secondary
					}
					return style.Palette.TextMuted
				})))
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: hoverCardCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				mount := func() {
					switch index {
					case 1:
						renderHoverCardHandoff(d)
					case 2:
						renderHoverCardPlacement(d)
					default:
						renderHoverCardInline(d)
					}
				}
				if module && s.Browser.ModuleStageHidden {
					return
				}
				if w := s.window; w != nil {
					ui.Show(func() bool {
						route := *w.route.Get()
						if module {
							return route.mode == "module" && route.module == moduleID
						}
						return route.mode == "" && route.page == hoverCardBasePage+index
					}, mount)
				} else if s.Mode == "" || module {
					mount()
				}
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(hoverCardCopy(locale, "Reduced"))})
					if index == 0 {
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(hoverCardCopy(locale, "Disabled"))})
					}
				})
			},
			Feedback: feedback,
		}},
		BuildCode: buildCode,
	}
}

func hoverCardCatalogEntry(index int) CatalogEntry {
	id := hoverCardIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            hoverCardBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "悬浮卡片",
		Category:         "反馈与状态",
		Topic:            "hover-card",
		Guide:            "hover-card",
		sourceFile:       "hover_card.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.hoverCardSections(index) },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.hoverCardSections(index), d.ContentWidth)
		},
	}
}
