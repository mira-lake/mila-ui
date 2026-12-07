package diffviewer

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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

func compactCount(n uint64) string {
	for _, unit := range []struct {
		div    uint64
		suffix string
	}{{1_000_000_000_000_000_000, "E"}, {1_000_000_000_000_000, "P"}, {1_000_000_000_000, "T"}, {1_000_000_000, "G"}, {1_000_000, "M"}, {1_000, "k"}} {
		if n >= unit.div {
			return strconv.FormatUint(n/unit.div, 10) + unit.suffix
		}
	}
	return strconv.FormatUint(n, 10)
}

func statsCells(added, deleted uint64) (green, red int) {
	// Convert before addition: the caller's two uint64 counts may overflow a sum.
	total := float64(added) + float64(deleted)
	if total == 0 {
		return 0, 0
	}
	filled := min(5, max(1, int(math.Ceil(math.Log10(total+1)*2))))
	if added > 0 && deleted > 0 {
		filled = max(2, filled)
	}
	green = int(math.Round(float64(added) / total * float64(filled)))
	// Preserve both signs even when a minority is too small to round to a cell.
	if added > 0 && deleted > 0 && filled >= 2 {
		green = min(filled-1, max(1, green))
	}
	return green, filled - green
}

func groupedCount(digits string) string {
	var b strings.Builder
	b.Grow(len(digits) + (len(digits)-1)/3)
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	return b.String()
}

func statisticsBar(c *ui.Context, o DiffStatsOptions, tok theme.Tokens, diff theme.DiffTokens) {
	green, red := statsCells(o.Added, o.Deleted)
	emptyColor := tok.Border.Base
	pendingBright := tok.Border.Strong
	if tok.Mode == theme.AppearanceBlack && !tok.HighContrast {
		// On pure black OLED surfaces, elevate neutral cells so all 5 squares remain crisp.
		emptyColor = tok.Border.Strong
		pendingBright = tok.Text.Muted
	}
	for i := range 5 {
		color := emptyColor
		if o.Status == StatsPending {
			if i%2 == 0 {
				color = pendingBright
			}
		} else if i < green {
			color = diff.AddedText
		} else if i < green+red {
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
	return diffStats(c, o, tok, tok.Diff)
}

var statsStatusKeys = [...]string{
	"inlineStatsUnknown",
	"inlineStatsComplete",
	"inlineStatsPartial",
	"inlineStatsPending",
	"inlineStatsBinary",
	"inlineStatsUncountable",
}

func normalizeStatsStatus(s StatsStatus) StatsStatus {
	if int(s) >= len(statsStatusKeys) {
		return StatsUnknown
	}
	return s
}

type statsSummary struct {
	status        StatsStatus
	statusText    string
	value         string
	prefixedValue string
	detail        string
	added         string
	deleted       string
	counted       bool
}

func summarizeStats(c *ui.Context, o DiffStatsOptions) statsSummary {
	status := normalizeStatsStatus(o.Status)
	statusText := i18n.Text(c, statsStatusKeys[status], nil)
	out := statsSummary{
		status:        status,
		statusText:    statusText,
		value:         statusText,
		prefixedValue: statusText,
		detail:        statusText,
		counted:       status == StatsComplete || status == StatsPartial,
	}
	if out.counted {
		// Share decimal strings within this build, never across caller updates.
		out.added = strconv.FormatUint(o.Added, 10)
		out.deleted = strconv.FormatUint(o.Deleted, 10)
		out.value = "+" + out.added + " −" + out.deleted
		out.prefixedValue = out.value
		if status == StatsPartial {
			out.prefixedValue = "≥ " + out.value
		}
		out.detail = statusText + ": " + i18n.Text(c, "inlineStatsExact", map[string]any{"added": out.added, "deleted": out.deleted})
	}
	return out
}

func diffStats(c *ui.Context, o DiffStatsOptions, tok theme.Tokens, diff theme.DiffTokens) ui.Element {
	summary := summarizeStats(c, o)
	o.Status = summary.status
	statusText := summary.statusText
	value, detail := summary.value, summary.detail
	counted := summary.counted
	added, deleted := summary.added, summary.deleted
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "inlineStatsLabel", nil)
	}
	var root ui.Element
	interactive := o.Variant == StatsBar || o.Variant == StatsCompact
	if interactive {
		// One disclosure target wraps both independently colored statistics and the distribution bar.
		root = button.StyleButton(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet, Size: button.Compact}).
			Padding(0, 4).MinWidth(0).Gap(4).AlignItems(ui.Center).AlignSelf(ui.Start)
	} else {
		root = ui.Row(c).MinWidth(0).Gap(4).AlignItems(ui.Center)
	}
	if o.Variant == StatsBar {
		root.Gap(2)
	}
	root.Label(label).Value(value).Description(detail)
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
		if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
			root.BorderColor(tok.Selection.Border)
		}
	}
	if !interactive {
		root.Role(ui.RoleGroup).Wrap()
	}
	muted := statsTriggerInk(tok, tok.Text.Muted, available != nil)
	root.Children(func() {
		if !counted {
			if o.Variant == StatsBar && o.Status == StatsPending {
				statisticsBar(c, DiffStatsOptions{Status: StatsPending}, tok, diff)
				return
			}
			text := value
			compact := o.Variant == StatsBar || o.Variant == StatsCompact
			if compact {
				switch o.Status {
				case StatsBinary:
					text = i18n.Text(c, "inlineStatsBinaryShort", nil)
				case StatsUncountable:
					text = i18n.Text(c, "inlineStatsUncountableShort", nil)
				case StatsUnknown:
					text = "—"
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
			addText, deleteText := added, deleted
			if o.Variant == StatsCompact {
				addText, deleteText = compactCount(o.Added), compactCount(o.Deleted)
			}
			addInk, deleteInk := muted, muted
			if o.Added > 0 {
				addInk = statsTriggerInk(tok, diff.AddedText, available != nil)
			}
			if o.Deleted > 0 {
				deleteInk = statsTriggerInk(tok, diff.DeletedText, available != nil)
			}
			showAdded := !o.OmitZero || o.Added > 0 || o.Deleted == 0
			showDeleted := !o.OmitZero || o.Deleted > 0 || o.Added == 0
			if showAdded {
				addLabel := ui.Text(c, "+"+addText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(addInk).SingleLine().AccessHidden(true)
				if o.CountWidth > 0 && o.CountWidth <= math.MaxFloat32 {
					addLabel.MinWidth(o.CountWidth).TextAlign(ui.End)
				}
			}
			if showDeleted {
				deleteLabel := ui.Text(c, "−"+deleteText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(deleteInk).SingleLine().AccessHidden(true)
				if o.CountWidth > 0 && o.CountWidth <= math.MaxFloat32 {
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
		ui.PopoverBase(c, root, open, func(panel ui.Element) {
			// Focus within this panel takes Escape before the topmost overlay.
			panel.OnShortcut(0, ui.KeyEscape, closeDetail)
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				closeDetail()
			}
			w, _ := c.Size()
			tok.ApplyFloating(panel).Column().MaxWidth(max(0, min(280, w-24))).MinWidth(0).
				Padding(10, 12).Gap(6).Margin(4, 0, 0, 0).AttachEdgeMargin(12)
			ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			display := detail
			if counted {
				display = statusText + ": " + i18n.Text(c, "inlineStatsExact", map[string]any{"added": groupedCount(added), "deleted": groupedCount(deleted)})
			}
			ui.Text(c, display).MinWidth(0).FontSize(tok.Typography.Body).FontFeatures("tnum").Selectable()
			copied := summary.prefixedValue
			copy := button.Button(c.Key("copy"), i18n.Text(c, "inlineStatsCopy", nil), button.Options{Icon: icons.Copy(), Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: !counted}}).
				Margin(2, 0, 0, 0).AlignSelf(ui.Start)
			status := clipboard.BindWhen(c, copy, copied, func() string { return copied }, 2*time.Second, available)
			if key := status.FeedbackKey(); key != "" {
				copy.Description(i18n.Text(c, key, nil))
			}
		})
	}
	return root
}

func statsTriggerInk(tok theme.Tokens, ink ui.Color, open bool) ui.Color {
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
