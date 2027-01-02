package diffviewer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

// DiffCounts supplies observed line counts without constructing a diff.
// Partial counts are lower bounds, marked with ≥, never estimates of the complete comparison.
// Unknown, pending, binary, uncountable and invalid statuses ignore the counts.
type DiffCounts struct {
	// Added is the observed added line count.
	Added uint64
	// Deleted is the observed deleted line count.
	Deleted uint64
	// Status describes completeness and countability for Added and Deleted.
	Status StatsStatus
}

// CountsValue accepts either a static DiffCounts value or a func() DiffCounts
// getter (for example counts.Get on a signal or memo).
type CountsValue interface {
	DiffCounts | func() DiffCounts
}

// DiffStatsOptions configures visual presentation and accessibility for DiffStats.
type DiffStatsOptions struct {
	// Variant selects StatsNumbers, StatsBar, or StatsCompact presentation.
	Variant StatsVariant
	// Label sets the accessible name for the statistics group or trigger.
	Label prop.Text
	// CountWidth reserves a minimum width for each numeric column, right aligned.
	// Use one measured width across a summary and its rows; zero fits each value.
	CountWidth float32
	// OmitZero visually omits +0 when Added == 0 && Deleted > 0 and −0 when
	// Deleted == 0 && Added > 0 while keeping accessible labels and values exact.
	// When both counts are zero, standard zero handling renders both.
	OmitZero bool
}

type statsReading struct {
	counts                        DiffCounts
	variant                       StatsVariant
	countWidth                    float32
	omitZero                      bool
	summary                       diffviewercore.StatsValue
	cells                         [5]diffviewercore.BarCellKind
	label, status, detail, locale string
}

func statsMemo(read func() *statsReading) *ui.Memo[*statsReading] {
	return ui.NewMemoFunc(read, func(a, b *statsReading) bool { return *a == *b })
}

func reading(counts DiffCounts, o DiffStatsOptions, resolvedLabel, locale string) *statsReading {
	cw := o.CountWidth
	if !diffviewercore.ValidCountWidth(cw) {
		cw = 0
	}
	st := diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(counts.Status))
	counts.Status = StatsStatus(st)
	status := i18n.TextFor(locale, diffviewercore.StatsStatusKey(st), nil)
	summary := diffviewercore.FormatStatsValue(counts.Added, counts.Deleted, st, status)
	name := resolvedLabel
	if name == "" {
		name = i18n.TextFor(locale, "inlineStatsLabel", nil)
	}
	r := &statsReading{
		counts:     counts,
		variant:    o.Variant,
		countWidth: cw,
		omitZero:   o.OmitZero,
		summary:    summary,
		label:      name,
		status:     status,
		detail:     status,
		locale:     locale,
	}
	if summary.Counted {
		r.detail = r.exact(summary.Added, summary.Deleted)
	}
	if o.Variant == StatsBar {
		r.cells = diffviewercore.ClassifyBarCells(counts.Added, counts.Deleted, st)
	}
	return r
}

func (r *statsReading) exact(add, del string) string {
	return r.status + ": " + i18n.TextFor(r.locale, "inlineStatsExact", map[string]any{"added": add, "deleted": del})
}

func interactive(v StatsVariant) bool { return v == StatsCompact || v == StatsBar }

func countsReader(v any) func() DiffCounts {
	switch x := v.(type) {
	case func() DiffCounts:
		if x != nil {
			return x
		}
	case DiffCounts:
		return func() DiffCounts { return x }
	}
	return func() DiffCounts { return DiffCounts{} }
}

// DiffStats presents caller-observed counts. Compact and bar variants open
// a selectable detail with an exact, ungrouped copy action. Disable the control
// via native Element.Disabled on the returned element or an ancestor container.
func DiffStats[V CountsValue](counts V, o DiffStatsOptions) ui.Element {
	return mountDiffStats(countsReader(counts), o)
}

func mountDiffStats(read func() DiffCounts, o DiffStatsOptions) ui.Element {
	c := ui.Current()
	r := statsMemo(func() *statsReading {
		return reading(read(), o, prop.ReadText(o.Label), i18n.ResolveLocaleIn(c))
	})
	if interactive(o.Variant) {
		open := ui.NewSignal(false)
		root := statsView(r, open, nil)
		statsPopup(root, r, open)
		return root
	}
	return statsView(r, nil, nil)
}

func statsView(data ui.Reader[*statsReading], open *ui.Signal[bool], colors func() theme.DiffTokens) ui.Element {
	name := func() string { return data.Get().label }
	var root ui.Element
	isOpen := func() bool { return open != nil && open.Get() }
	if open != nil {
		root = button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Compact}, Content: func() {}}).
			Style(s.Padding(0, 4), s.AlignSelf(s.Start), theme.Style(func(tok *theme.Tokens) s.Attr {
				if !open.Get() {
					return s.Attr{}
				}
				return s.Of(s.Background(tok.Selection.Surface), s.BorderColor(tok.Selection.Outline))
			}))
	} else {
		root = ui.Row().Role(ui.RoleGroup).Label(name).Style(s.Wrap(true))
	}
	root.Style(s.MinWidth(0), s.Align(s.Center), s.Dynamic(func() s.Attr {
		if data.Get().variant == StatsBar {
			return s.Gap(2)
		}
		return s.Gap(4)
	})).Value(func() string { return data.Get().summary.Value }).Description(func() string {
		if isOpen() {
			return data.Get().detail
		}
		return ""
	}).
		Tooltip(func() string {
			if isOpen() {
				return ""
			}
			return data.Get().detail
		})
	root.Children(func() { statsContent(data, isOpen, colors) })
	return root
}

const (
	statsShapeBar = 1 << iota
	statsShapePartial
	statsShapeAdded
	statsShapeDeleted
	statsShapeBadge
	statsShapeUnavailable
)

func statsContent(data ui.Reader[*statsReading], isOpen func() bool, colors func() theme.DiffTokens) {
	mount.KeyedInt(func() int {
		r := data.Get()
		c := r.counts
		bar := r.variant == StatsBar
		if !r.summary.Counted {
			if bar && c.Status == StatsPending {
				return statsShapeBar
			}
			mask := statsShapeUnavailable
			if c.Status == StatsBinary || c.Status == StatsUncountable {
				mask |= statsShapeBadge
			}
			return mask
		}
		a, d := diffviewercore.StatsCountVisibility(c.Added, c.Deleted, r.omitZero)
		mask := 0
		if bar {
			mask |= statsShapeBar
		}
		if c.Status == StatsPartial {
			mask |= statsShapePartial
		}
		if !bar && a {
			mask |= statsShapeAdded
		}
		if !bar && d {
			mask |= statsShapeDeleted
		}
		return mask
	}, func(mask int) {
		muted := theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(statsTriggerInk(tok, tok.Text.Muted, isOpen())))
		})
		if mask&statsShapeUnavailable != 0 {
			el := ui.Text(func() string {
				r := data.Get()
				if !interactive(r.variant) {
					return r.summary.Value
				}
				key, lit := diffviewercore.CompactStatusShort(r.summary.Status, r.summary.Value)
				if key != "" {
					return i18n.TextFor(r.locale, key, nil)
				}
				return lit
			}).Style(muted, s.SingleLine(true)).AccessHidden(true)
			if mask&statsShapeBadge != 0 {
				el.Style(s.FontWeight(500), s.Padding(1, 4), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Of(s.FontSize(tok.Typography.Micro), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), s.Radius(tok.Radius.Small))
				}))
			}
			return
		}
		if mask&statsShapePartial != 0 {
			ui.Text("≥").Style(muted).AccessHidden(true)
		}
		if mask&statsShapeBar != 0 {
			for i := range 5 {
				ui.Box().Style(s.Width(5), s.Height(8), theme.Style(func(tok *theme.Tokens) s.Attr {
					cell := data.Get().cells[i]
					ink, bright := themerecipe.DiffStatsPendingInks(tok)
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
				if add {
					return "+" + diffviewercore.CountLabel(r.counts.Added, r.summary.Added, r.variant == StatsCompact)
				}
				return "−" + diffviewercore.CountLabel(r.counts.Deleted, r.summary.Deleted, r.variant == StatsCompact)
			}).Style(s.FontFeatures("tnum"), s.SingleLine(true), theme.Style(func(tok *theme.Tokens) s.Attr {
				r := data.Get()
				c := r.counts
				diff := tok.Diff
				if colors != nil {
					diff = colors()
				}
				ink := tok.Text.Muted
				if add && c.Added > 0 {
					ink = diff.AddedText
				} else if !add && c.Deleted > 0 {
					ink = diff.DeletedText
				}
				var width s.Attr
				if diffviewercore.ValidCountWidth(r.countWidth) {
					width = s.Of(s.MinWidth(r.countWidth), s.TextAlign(s.End))
				}
				return s.Of(width, s.FontSize(tok.Typography.Caption), s.TextColor(statsTriggerInk(tok, ink, isOpen())))
			})).AccessHidden(true)
		}
		if mask&statsShapeAdded != 0 {
			count(true)
		}
		if mask&statsShapeDeleted != 0 {
			count(false)
		}
	})
}

type statsEscapeGuardKey uint64

func statsPopup(root ui.Element, data ui.Reader[*statsReading], open *ui.Signal[bool]) {
	c := ui.Current()
	alive := true
	escHold := ui.NewSignal(false).OwnedWrite()
	ui.OnCleanup(func() {
		alive = false
		escHold.Set(false)
	})
	readers.WatchBool(func() bool {
		return escHold.Get() && (!c.KeyDown(ui.KeyEscape) || !c.WindowActive().Get() || c.WindowHidden().Get())
	}, func(release, _ bool) {
		if release {
			escHold.Set(false)
		}
	})
	ui.Show(escHold, func() {
		overlay.Owner(statsEscapeGuardKey(root.ID()), func(layer ui.Element) {
			layer.AccessHidden(true).OverlayShortcut(0, ui.KeyEscape, func() {
				if !ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
					escHold.Set(false)
				}
			})
		})
	})
	dis := trackDisabled(root)
	avail := overlay.TrackAvailability(root, dis.eff, nil)
	// Hidden subtrees suspend the disclosure. Scrolling it off screen
	// dismisses it even while a descendant holds focus.
	ui.Watch(func() bool {
		if !open.Get() {
			return false
		}
		a := avail.Get()
		return a.Hidden || a.Inactive || a.Disabled || a.IgnoreInput || (!a.InView && root.Shown().Empty())
	}, func(closeNow, _ bool) {
		if closeNow {
			open.Set(false)
		}
	})
	root.Expanded(open)
	allowRoot := func() bool {
		return root.Valid() && avail.Peek().CanAct() && !dis.now() && !root.Shown().Empty()
	}
	toggle := func() { open.Set(!open.Peek()) }
	mount.BindRootGuardedClick(root, allowRoot, toggle)
	root.OnShortcut(0, ui.KeyEnter, func() {
		if allowRoot() {
			toggle()
		}
	})
	var escape mount.EscapePress
	var panelEl ui.Element
	restoreRootFocus := func() {
		c.Post(func() {
			if !alive || open.Peek() || !allowRoot() {
				return
			}
			winRoot := c.Root()
			if !(winRoot.Valid() && ui.Untrack(winRoot.FocusWithin)) && !c.FocusInOverlay() && !c.FocusTakesText() {
				root.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}
	closeDetail := func() {
		if open.Peek() && !dis.now() {
			escape.Take()
			if ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
				escHold.Set(true)
			}
			open.Set(false)
			restoreRootFocus()
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && open.Peek() && !dis.now() {
			if !k.Repeat {
				closeDetail()
			}
			return true
		}
		return escape.Handle(k)
	})
	surface.PopoverWith(root, open, surface.PopoverOptions{
		AutoWidth: true, MaxWidth: 280, Padding: 10, Gap: 6,
		Configure: func(panel ui.Element) {
			panelEl = panel
			ui.OnCleanup(func() {
				if panelEl == panel {
					panelEl = ui.Element{}
				}
			})
			escape.Panel(panel)
			panel.OnShortcut(0, ui.KeyEscape, closeDetail).OverlayShortcut(0, ui.KeyEscape, closeDetail)
		},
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
		copyLabel := func() string {
			r := data.Get()
			if r.counts.Status == StatsPartial {
				return i18n.TextFor(r.locale, "inlineStatsCopyLower", nil)
			}
			return i18n.TextFor(r.locale, "inlineStatsCopy", nil)
		}
		var copyBtn ui.Element
		ui.OnCleanup(func() { copyBtn = ui.Element{} })
		readers.WatchBool(blocked.Get, func(off, _ bool) {
			if off && copyBtn.Valid() && ui.Untrack(copyBtn.Focused) && open.Peek() && !dis.now() {
				if panelEl.Valid() {
					panelEl.Focusable().TabStop(false).FocusRing(false).Focus(ui.FocusOptions{PreventScroll: true})
				} else if allowRoot() {
					root.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		})
		copyBtn = buttonface.LiveButton(copyLabel, buttonface.ContentOptions{
			Icon:  icons.Copy,
			Style: buttonface.Style{Variant: buttonface.Neutral, Size: buttonface.Small},
		}, buttonface.StyleOpts{InsetFocusRing: true}).Disabled(blocked.Get).Style(s.Margin(2, 0, 0, 0), s.AlignSelf(s.Start))
		allow := allowAction(copyBtn, dis, func() any { return source.Peek() })
		status := clipboard.Bind(copyBtn, func() string { return source.Peek().counts }, clipboard.Options[*receipt]{
			Source: source, Duration: 2 * time.Second, Disabled: blocked,
			Allow: func() bool { return allow() && open.Peek() && avail.Peek().CanAct() && !dis.now() },
		})
		copyBtn.Description(func() string {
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
