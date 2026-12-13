package diffviewer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StatsStatus describes the completeness and countability of caller data.
type StatsStatus uint8

const (
	// StatsUnknown means no observation is available; it is the zero value.
	StatsUnknown StatsStatus = iota
	// StatsComplete means both supplied counts cover the complete comparison.
	StatsComplete
	// StatsPartial means counts cover only the observed part of a comparison.
	StatsPartial
	// StatsPending means counting has not finished; supplied counts are ignored.
	StatsPending
	// StatsBinary means the comparison is binary, with no line counts.
	StatsBinary
	// StatsUncountable means line counts do not apply for another reason.
	StatsUncountable
)

// StatsVariant selects the independent statistics presentation.
type StatsVariant uint8

const (
	// StatsNumbers shows exact addition and deletion counts, wrapping if needed.
	StatsNumbers StatsVariant = iota
	// StatsBar shows a five-cell overview; activation reveals exact counts.
	StatsBar
	// StatsCompact shows abbreviated figures; activation reveals exact counts.
	StatsCompact
)

// DiffStatsOptions supplies observed line counts without constructing a diff.
// Partial counts are lower bounds, marked with ≥, never estimates of the complete comparison.
// Unknown, pending, binary, uncountable and invalid statuses ignore the counts.
type DiffStatsOptions struct {
	Added, Deleted uint64
	Status         StatsStatus
	Variant        StatsVariant
	Label          string
	// CountWidth reserves a minimum width for each numeric column, right aligned.
	// Use one measured width across a summary and its rows; zero fits each value.
	CountWidth float32
	// OmitZero visually omits +0 when Added == 0 && Deleted > 0 and −0 when
	// Deleted == 0 && Added > 0 while keeping accessible labels and values exact.
	// When both counts are zero, standard zero handling renders both.
	OmitZero bool
}

type statsReading struct {
	options                       DiffStatsOptions
	summary                       diffviewercore.StatsValue
	label, status, detail, locale string
}

func statsMemo(read func() *statsReading) *ui.Memo[*statsReading] {
	return ui.NewMemoFunc(read, func(a, b *statsReading) bool { return *a == *b })
}

func reading(o DiffStatsOptions, locale string) *statsReading {
	if !diffviewercore.ValidCountWidth(o.CountWidth) {
		o.CountWidth = 0
	}
	st := diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(o.Status))
	o.Status = StatsStatus(st)
	status := i18n.TextFor(locale, diffviewercore.StatsStatusKey(st), nil)
	summary := diffviewercore.FormatStatsValue(o.Added, o.Deleted, st, status)
	name := o.Label
	if name == "" {
		name = i18n.TextFor(locale, "inlineStatsLabel", nil)
	}
	r := &statsReading{o, summary, name, status, status, locale}
	if summary.Counted {
		r.detail = r.exact(summary.Added, summary.Deleted)
	}
	return r
}
func (r statsReading) exact(add, del string) string {
	return r.status + ": " + i18n.TextFor(r.locale, "inlineStatsExact", map[string]any{"added": add, "deleted": del})
}
func interactive(v StatsVariant) bool { return v == StatsCompact || v == StatsBar }

// DiffStats presents caller-observed counts. Compact and bar variants open
// a selectable detail with an exact, ungrouped copy action.
func DiffStats(o DiffStatsOptions) ui.Element {
	c := ui.Current()
	r := statsMemo(func() *statsReading { return reading(o, i18n.ResolveLocaleIn(c)) })
	return statsView(r, interactive(o.Variant), nil)
}

// DiffStatsFunc follows a snapshot of caller-observed statistics. Switching
// between compact and bar preserves an open disclosure. Switching to numbers
// retires it. The returned container can be sized or disabled independently.
func DiffStatsFunc(read func() DiffStatsOptions) ui.Element {
	c := ui.Current()
	r := statsMemo(func() *statsReading { return reading(read(), i18n.ResolveLocaleIn(c)) })
	return ui.Row().Style(s.MinWidth(0)).Children(func() {
		ui.DynamicOn(func() bool { return interactive(r.Get().options.Variant) }, func(on bool) { statsView(r, on, nil) })
	})
}

func statsView(data ui.Reader[*statsReading], buttonMode bool, colors func() theme.DiffTokens) ui.Element {
	name := func() string { return data.Get().label }
	var root ui.Element
	open := ui.NewSignal(false)
	if buttonMode {
		root = button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Compact}, Content: func() {}}).
			Style(s.Padding(0, 4), s.AlignSelf(s.Start), theme.Style(func(tok *theme.Tokens) s.Attr {
				if !open.Get() {
					return s.Attr{}
				}
				if tok.Traits.StrongBorders {
					return s.Of(s.Background(tok.Selection.Surface), s.BorderColor(tok.Selection.Border))
				}
				return s.Background(tok.Selection.Surface)
			}))
	} else {
		root = ui.Row().Role(ui.RoleGroup).Label(name).Style(s.Wrap(true))
	}
	root.Style(s.MinWidth(0), s.Align(s.Center), s.Dynamic(func() s.Attr {
		if data.Get().options.Variant == StatsBar {
			return s.Gap(2)
		}
		return s.Gap(4)
	})).Value(func() string { return data.Get().summary.Value }).Description(func() string {
		if open.Get() {
			return data.Get().detail
		}
		return ""
	}).
		Tooltip(func() string {
			if open.Get() {
				return ""
			}
			return data.Get().detail
		})
	root.Children(func() { statsContent(data, open, colors) })
	if buttonMode {
		statsPopup(root, data, open)
	}
	return root
}

func statsContent(data ui.Reader[*statsReading], open ui.Reader[bool], colors func() theme.DiffTokens) {
	type shape struct{ bar, partial, added, deleted, badge, unavailable bool }
	mount.Keyed(func() shape {
		r := data.Get()
		o := r.options
		bar := o.Variant == StatsBar
		if !r.summary.Counted {
			if bar && o.Status == StatsPending {
				return shape{bar: true}
			}
			return shape{unavailable: true, badge: o.Status == StatsBinary || o.Status == StatsUncountable}
		}
		a, d := diffviewercore.StatsCountVisibility(o.Added, o.Deleted, o.OmitZero)
		return shape{bar: bar, partial: o.Status == StatsPartial, added: !bar && a, deleted: !bar && d}
	}, func(k shape) {
		muted := theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(statsTriggerInk(tok, tok.Text.Muted, open.Get())))
		})
		if k.unavailable {
			el := ui.Text(func() string {
				r := data.Get()
				if !interactive(r.options.Variant) {
					return r.summary.Value
				}
				key, lit := diffviewercore.CompactStatusShort(r.summary.Status, r.summary.Value)
				if key != "" {
					return i18n.TextFor(r.locale, key, nil)
				}
				return lit
			}).Style(muted, s.SingleLine(true)).AccessHidden(true)
			if k.badge {
				el.Style(s.FontWeight(500), s.Padding(1, 4), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Typography.Micro), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), s.Radius(tok.Radius.Small))
				}))
			}
			return
		}
		if k.partial {
			ui.Text("≥").Style(muted).AccessHidden(true)
		}
		if k.bar {
			for i := range 5 {
				ui.Box().Style(s.Width(5), s.Height(8), theme.Style(func(tok *theme.Tokens) s.Attr {
					o := data.Get().options
					cell := diffviewercore.ClassifyBarCells(o.Added, o.Deleted, diffviewercore.StatsStatus(o.Status))[i]
					ink, bright := tok.Border.Base, tok.Border.Strong
					if tok.Traits.FlatRestingSurfaces && !tok.HighContrast {
						ink, bright = tok.Border.Strong, tok.Text.Muted
					}
					switch cell {
					case diffviewercore.BarCellPendingBright:
						ink = bright
					case diffviewercore.BarCellAdded:
						ink = tok.Diff.AddedText
					case diffviewercore.BarCellDeleted:
						ink = tok.Diff.DeletedText
					}
					return s.Of(s.Radius(tok.Radius.Micro), s.Background(ink))
				})).AccessHidden(true)
			}
			return
		}
		count := func(add bool) {
			ui.Text(func() string {
				r := data.Get()
				o := r.options
				a, d := diffviewercore.FormatCountLabels(o.Added, o.Deleted, r.summary.Added, r.summary.Deleted, diffviewercore.StatsVariant(o.Variant))
				if add {
					return "+" + a
				}
				return "−" + d
			}).Style(s.FontFeatures("tnum"), s.SingleLine(true), theme.Style(func(tok *theme.Tokens) s.Attr {
				o := data.Get().options
				diff := tok.Diff
				if colors != nil {
					diff = colors()
				}
				ink := tok.Text.Muted
				if add && o.Added > 0 {
					ink = diff.AddedText
				} else if !add && o.Deleted > 0 {
					ink = diff.DeletedText
				}
				var width s.Attr
				if diffviewercore.ValidCountWidth(o.CountWidth) {
					width = s.Of(s.MinWidth(o.CountWidth), s.TextAlign(s.End))
				}
				return s.Of(width, s.FontSize(tok.Typography.Caption), s.TextColor(statsTriggerInk(tok, ink, open.Get())))
			})).AccessHidden(true)
		}
		if k.added {
			count(true)
		}
		if k.deleted {
			count(false)
		}
	})
}

func statsPopup(root ui.Element, data ui.Reader[*statsReading], open *ui.Signal[bool]) {
	c := ui.Current()
	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.Attach(root)
	indicator, _ := paintutil.PassiveCanvas(root, paintutil.WatchDisabledStyle)
	size := indicator.Size()
	disabled := probe.IsDisabledSync
	hidden := c.WindowHidden()
	inView := root.InView(ui.InViewOptions{})
	// Hidden subtrees suspend the disclosure. Scrolling it off screen
	// dismisses it even while a descendant holds focus.
	ui.Watch(func() bool { return hidden.Get() || size.Get().Width > 0 || !inView.Get() }, func(away, _ bool) {
		if away && open.Peek() && (hidden.Peek() || disabled() || root.Shown().Empty()) {
			open.Set(false)
		}
	})
	root.Expanded(open)
	bindAllowed(root, allowAction(root, probe, data.Peek), func() { open.Set(!open.Peek()) })
	closeDetail := func() {
		if open.Peek() && !disabled() {
			open.Set(false)
			root.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && open.Peek() {
			closeDetail()
			return true
		}
		return false
	})
	surface.PopoverWith(root, open, surface.PopoverOptions{
		AutoWidth: true, MaxWidth: 280, Padding: 10, Gap: 6,
		Configure: func(panel ui.Element) { panel.OnShortcut(0, ui.KeyEscape, closeDetail) },
	}, func() {
		ui.Text(func() string { return data.Get().label }).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		}))
		ui.Text(func() string {
			r := data.Get()
			if !r.summary.Counted {
				return r.status
			}
			return r.exact(diffviewercore.GroupedCount(r.summary.Added), diffviewercore.GroupedCount(r.summary.Deleted))
		}).Style(s.MinWidth(0), s.FontFeatures("tnum"), theme.Style(func(tok *theme.Tokens) s.Attr { return s.FontSize(tok.Typography.Body) })).Selectable()
		type receipt struct{ label, counts string }
		source := ui.NewMemoFunc(func() *receipt {
			r := data.Get()
			return &receipt{r.label, r.summary.PrefixedValue}
		}, func(a, b *receipt) bool { return *a == *b })
		blocked := ui.NewMemo(func() bool { return !data.Get().summary.Counted })
		copy := button.Button(label("inlineStatsCopy"), button.Options{Icon: icons.Copy(), Style: button.Style{Variant: button.Neutral, Size: button.Small, DisabledFunc: blocked.Get}}).Style(s.Margin(2, 0, 0, 0), s.AlignSelf(s.Start))
		allow := activation(copy, source.Peek)
		status := clipboard.Bind(copy, func() string { return source.Peek().counts }, clipboard.Options[*receipt]{
			Source: source, Duration: 2 * time.Second, Disabled: blocked,
			Allow: func() bool { return allow() && open.Peek() && !disabled() && inView.Peek() },
		})
		copy.Description(func() string {
			if key := status.Get().FeedbackKey(); key != "" {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
			}
			return ""
		})
	})
}

func statsTriggerInk(tok *theme.Tokens, ink s.Color, open bool) s.Color {
	if !open {
		return ink
	}
	surf := tok.Surface
	// A trigger can sit on a regular panel or on translucent floating
	// material. Fit to the face closest to the normal text polarity.
	bg := theme.Composite(tok.Selection.Surface, surf.Canvas)
	for _, host := range [...]s.Color{
		theme.Composite(surf.Base, surf.Canvas),
		theme.Composite(surf.Overlay, theme.ContrastPole(surf.Canvas)),
	} {
		candidate := theme.Composite(tok.Selection.Surface, host)
		if theme.ContrastRatio(tok.Selection.Text, candidate) < theme.ContrastRatio(tok.Selection.Text, bg) {
			bg = candidate
		}
	}
	// Leave room for the interactive surface tint under antialiased glyphs.
	return paintutil.FitInk(ink, bg, theme.ContrastNormalText+.6, tok.Selection.Text)
}
