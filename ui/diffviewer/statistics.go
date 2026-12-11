package diffviewer

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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

func statisticsBar(c *ui.Context, o DiffStatsOptions, tok *theme.Tokens, diff theme.DiffTokens) {
	cells := diffviewercore.ClassifyBarCells(o.Added, o.Deleted, diffviewercore.StatsStatus(o.Status))
	emptyColor := tok.Border.Base
	pendingBright := tok.Border.Strong
	if tok.Traits.FlatRestingSurfaces && !tok.HighContrast {
		// On pure black OLED surfaces, elevate neutral cells so all 5 squares remain crisp.
		emptyColor = tok.Border.Strong
		pendingBright = tok.Text.Muted
	}
	for _, kind := range cells {
		color := emptyColor
		switch kind {
		case diffviewercore.BarCellPendingBright:
			color = pendingBright
		case diffviewercore.BarCellAdded:
			color = diff.AddedText
		case diffviewercore.BarCellDeleted:
			color = diff.DeletedText
		}
		ui.Box(c).Size(5, 8).Radius(tok.Radius.Micro).Background(color).AccessHidden(true)
	}
}

// DiffStats renders standalone change statistics using caller-supplied facts.
// Bar and compact forms are native buttons with exact values in their semantic
// tree and a native popover opened by pointer, Enter or Space and closed by Escape.
// Detail text is selectable; copy writes exact ungrouped counts with ≥ for partial data.
// No DiffState, document, clock or business action is created. Key each instance
// before construction; retain no returned element beyond the current build.
func DiffStats(c *ui.Context, o DiffStatsOptions) ui.Element {
	tok := theme.TokensOf(c)
	return diffStats(c, o, &tok, tok.Diff)
}

func resolveStatsValue(c *ui.Context, o DiffStatsOptions) (statusText string, summary diffviewercore.StatsValue) {
	st := diffviewercore.NormalizeStatsStatus(diffviewercore.StatsStatus(o.Status))
	statusText = i18n.Text(c, diffviewercore.StatsStatusKey(st), nil)
	return statusText, diffviewercore.FormatStatsValue(o.Added, o.Deleted, st, statusText)
}

func diffStats(c *ui.Context, o DiffStatsOptions, tok *theme.Tokens, diff theme.DiffTokens) ui.Element {
	statusText, summary := resolveStatsValue(c, o)
	return diffStatsWithValue(c, o, statusText, summary, tok, diff)
}

func diffStatsWithValue(c *ui.Context, o DiffStatsOptions, statusText string, summary diffviewercore.StatsValue, tok *theme.Tokens, diff theme.DiffTokens) ui.Element {
	o.Status = StatsStatus(summary.Status)
	detail := statusText
	if summary.Counted {
		detail = statusText + ": " + i18n.Text(c, "inlineStatsExact", map[string]any{"added": summary.Added, "deleted": summary.Deleted})
	}
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "inlineStatsLabel", nil)
	}
	var root ui.Element
	interactive := o.Variant == StatsBar || o.Variant == StatsCompact
	if interactive {
		// One disclosure target wraps both independently colored statistics and the distribution bar.
		root = button.Button(c, label, button.Options{
			Style:   button.Style{Variant: button.Quiet, Size: button.Compact},
			Content: func() {},
		}).Padding(0, 4).MinWidth(0).Gap(4).AlignItems(ui.Center).AlignSelf(ui.Start)
	} else {
		root = ui.Row(c).MinWidth(0).Gap(4).AlignItems(ui.Center)
	}
	if o.Variant == StatsBar {
		root.Gap(2)
	}
	root.Label(label).Value(summary.Value).Description(detail)
	open := ui.Local(root, "statistics-detail", func() bool { return false })
	if interactive && c.WindowHidden() {
		root.Disabled(true)
	}
	if !interactive || root.IsDisabled() {
		*open = false
	}
	// A hidden route suspends its mounted disclosure. A laid-out trigger
	// scrolled outside its clip retires the disclosure.
	var available func() bool
	if *open && (root.InView() || root.LayoutBounds().H > 0) {
		available = overlay.WatchAnchor(c, root, open, nil)
	}
	if available == nil {
		root.Tooltip(detail)
	} else {
		root.Background(tok.Selection.Surface)
		if tok.Traits.StrongBorders {
			root.BorderColor(tok.Selection.Border)
		}
	}
	if !interactive {
		root.Role(ui.RoleGroup).Wrap()
	}
	muted := statsTriggerInk(tok, tok.Text.Muted, available != nil)
	root.Children(func() {
		if !summary.Counted {
			if o.Variant == StatsBar && o.Status == StatsPending {
				statisticsBar(c, DiffStatsOptions{Status: StatsPending}, tok, diff)
				return
			}
			text := summary.Value
			if interactive {
				if key, lit := diffviewercore.CompactStatusShort(summary.Status, summary.Value); key != "" {
					text = i18n.Text(c, key, nil)
				} else {
					text = lit
				}
			}
			e := ui.Text(c, text).FontSize(tok.Typography.Caption).TextColor(muted).SingleLine().AccessHidden(true)
			if o.Status == StatsBinary || o.Status == StatsUncountable {
				e.FontSize(tok.Typography.Micro).FontWeight(500).Padding(1, 4).Border(theme.BorderWidthBase, tok.Border.Base).Radius(tok.Radius.Small)
			}
			return
		}
		if o.Status == StatsPartial {
			ui.Text(c, "≥").FontSize(tok.Typography.Caption).TextColor(muted).AccessHidden(true)
		}
		if o.Variant == StatsBar {
			statisticsBar(c, o, tok, diff)
		} else {
			addText, deleteText := diffviewercore.FormatCountLabels(
				o.Added, o.Deleted, summary.Added, summary.Deleted, diffviewercore.StatsVariant(o.Variant),
			)
			addInk, deleteInk := muted, muted
			if o.Added > 0 {
				addInk = statsTriggerInk(tok, diff.AddedText, available != nil)
			}
			if o.Deleted > 0 {
				deleteInk = statsTriggerInk(tok, diff.DeletedText, available != nil)
			}
			showAdded, showDeleted := diffviewercore.StatsCountVisibility(o.Added, o.Deleted, o.OmitZero)
			validW := diffviewercore.ValidCountWidth(o.CountWidth)
			if showAdded {
				addLabel := ui.Text(c, "+"+addText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(addInk).SingleLine().AccessHidden(true)
				if validW {
					addLabel.MinWidth(o.CountWidth).TextAlign(ui.End)
				}
			}
			if showDeleted {
				deleteLabel := ui.Text(c, "−"+deleteText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(deleteInk).SingleLine().AccessHidden(true)
				if validW {
					deleteLabel.MinWidth(o.CountWidth).TextAlign(ui.End)
				}
			}
		}
	})
	if interactive {
		toggle := func() { *open = !*open }
		root.Expanded(available != nil).OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
		if available == nil {
			return root
		}
		closeDetail := func() {
			if available() {
				*open = false
				root.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		// Pointer/keyboard opening keeps focus on the trigger. Consume
		// Escape here before an enclosing collapsible section sees it.
		root.OnShortcut(0, ui.KeyEscape, closeDetail)
		// Overlay siblings (including focus tooltips) appear and disappear.
		// Key the popup to its retained owner rather than its overlay position.
		c.Key("dv-stats-pop-" + strconv.FormatUint(root.ID(), 16))
		panel := surface.PopoverWith(c, root, open, surface.PopoverOptions{
			AutoWidth: true,
			MaxWidth:  280,
			Padding:   10,
			Gap:       6,
		}, func() {
			ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			display := detail
			if summary.Counted {
				display = statusText + ": " + i18n.Text(c, "inlineStatsExact", map[string]any{
					"added":   diffviewercore.GroupedCount(summary.Added),
					"deleted": diffviewercore.GroupedCount(summary.Deleted),
				})
			}
			ui.Text(c, display).MinWidth(0).FontSize(tok.Typography.Body).FontFeatures("tnum").Selectable()
			copied := summary.PrefixedValue
			copy := button.Button(c.Key("copy"), i18n.Text(c, "inlineStatsCopy", nil), button.Options{Icon: icons.Copy(), Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: !summary.Counted}}).
				Margin(2, 0, 0, 0).AlignSelf(ui.Start)
			status := clipboard.BindWhen(c, copy, copied, func() string { return copied }, 2*time.Second, available)
			if key := status.FeedbackKey(); key != "" {
				copy.Description(i18n.Text(c, key, nil))
			}
		})
		if panel.Valid() {
			panel.Margin(4, 0, 0, 0)
			// Focus within this panel takes Escape before the topmost overlay.
			panel.OnShortcut(0, ui.KeyEscape, closeDetail)
		}
	}
	return root
}

func statsTriggerInk(tok *theme.Tokens, ink ui.Color, open bool) ui.Color {
	if !open {
		return ink
	}
	s := tok.Surface
	// A trigger can sit on a regular panel or on translucent floating
	// material. Fit to the face closest to the normal text polarity.
	bg := theme.Composite(tok.Selection.Surface, s.Canvas)
	for _, host := range [...]ui.Color{
		theme.Composite(s.Base, s.Canvas),
		theme.Composite(s.Overlay, theme.ContrastPole(s.Canvas)),
	} {
		candidate := theme.Composite(tok.Selection.Surface, host)
		if theme.ContrastRatio(tok.Selection.Text, candidate) < theme.ContrastRatio(tok.Selection.Text, bg) {
			bg = candidate
		}
	}
	return paintutil.FitInk(ink, bg, theme.ContrastNormalText, tok.Selection.Text)
}
