package diffviewer

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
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
}

func statsText(c *ui.Context, o DiffStatsOptions) (value, detail string, counted bool) {
	keys := [...]string{"inlineStatsUnknown", "inlineStatsComplete", "inlineStatsPartial", "inlineStatsPending", "inlineStatsBinary", "inlineStatsUncountable"}
	status := o.Status
	if int(status) >= len(keys) {
		status = StatsUnknown
	}
	detail = i18n.Text(c, keys[status], nil)
	counted = status == StatsComplete || status == StatsPartial
	if !counted {
		return detail, detail, false
	}
	value = fmt.Sprintf("+%d −%d", o.Added, o.Deleted)
	detail += ": " + i18n.Text(c, "inlineStatsExact", map[string]any{"added": strconv.FormatUint(o.Added, 10), "deleted": strconv.FormatUint(o.Deleted, 10)})
	return value, detail, true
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

func groupedCount(n uint64) string {
	digits := strconv.FormatUint(n, 10)
	var b strings.Builder
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	return b.String()
}

func statisticsBar(c *ui.Context, o DiffStatsOptions) {
	green, red := statsCells(o.Added, o.Deleted)
	for i := range 5 {
		color := c.Theme().Border
		if o.Status == StatsPending {
			if i%2 == 0 {
				color = c.Theme().TextMuted.Alpha(.5)
			}
		} else if i < green {
			color = c.Theme().Success
		} else if i < green+red {
			color = c.Theme().Danger
		}
		ui.Box(c).Size(5, 8).Radius(1).Background(color).AccessHidden(true)
	}
}

// DiffStats renders standalone change statistics using caller-supplied facts.
// Bar and compact forms are native buttons with exact values in their semantic
// tree and a native popover opened by pointer, Enter or Space and closed by Escape.
// Detail text is selectable; copy writes exact ungrouped counts with ≥ for partial data.
// No DiffState, document, clock or business action is created. Key each instance
// before construction; retain no returned element beyond the current build.
func DiffStats(c *ui.Context, o DiffStatsOptions) ui.Element {
	value, detail, counted := statsText(c, o)
	t, services := c.Theme(), c.Services()
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "inlineStatsLabel", nil)
	}
	var root ui.Element
	interactive := o.Variant == StatsBar || o.Variant == StatsCompact
	if interactive {
		root = button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
			Height(24).Padding(0, 4).MinWidth(0).Gap(4).AlignItems(ui.Center).AlignSelf(ui.Start)
	} else {
		root = ui.Row(c).MinWidth(0).Gap(4).AlignItems(ui.Center)
	}
	if o.Variant == StatsBar {
		root.Gap(2)
	}
	root.Label(label).Value(value).Description(detail).Tooltip(detail)
	open := ui.Local(root, "statistics-detail", func() bool { return false })
	if interactive && *open {
		root.Background(t.SurfaceHover)
	}
	if !interactive {
		root.Role(ui.RoleGroup).Wrap()
	}
	root.Children(func() {
		if !counted {
			if o.Variant == StatsBar && o.Status == StatsPending {
				statisticsBar(c, DiffStatsOptions{Status: StatsPending})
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
				default:
					if o.Status > StatsUncountable {
						text = "—"
					}
				}
			}
			e := ui.Text(c, text).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().AccessHidden(true)
			if compact && (o.Status == StatsBinary || o.Status == StatsUncountable) {
				e.FontSize(10).FontWeight(500).Padding(1, 4).Border(1, t.Border).Radius(3)
			}
			return
		}
		if o.Status == StatsPartial {
			ui.Text(c, "≥").FontSize(theme.FontCaption).TextColor(t.TextMuted).AccessHidden(true)
		}
		if o.Variant == StatsBar {
			statisticsBar(c, o)
		} else {
			added, deleted := strconv.FormatUint(o.Added, 10), strconv.FormatUint(o.Deleted, 10)
			if o.Variant == StatsCompact {
				added, deleted = compactCount(o.Added), compactCount(o.Deleted)
			}
			addInk, deleteInk := t.TextMuted, t.TextMuted
			if o.Added > 0 {
				addInk = t.Success
			}
			if o.Deleted > 0 {
				deleteInk = t.Danger
			}
			ui.Text(c, "+"+added).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(addInk).SingleLine().AccessHidden(true)
			ui.Text(c, "−"+deleted).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(deleteInk).SingleLine().AccessHidden(true)
		}
	})
	if interactive {
		root.Expanded(*open).OnClick(func() { *open = !*open })
		ui.PopoverBase(c, root, open, func(panel ui.Element) {
			w, _ := c.Size()
			surface.StyleFloating(c, panel, nil).Column().MaxWidth(max(0, min(280, w-24))).MinWidth(0).
				Padding(10, 12).Gap(6).Radius(6).Border(1, t.Border).Margin(4, 0, 0, 0).AttachEdgeMargin(12)
			ui.Text(c, label).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			display := detail
			if counted {
				key := "inlineStatsComplete"
				if o.Status == StatsPartial {
					key = "inlineStatsPartial"
				}
				display = i18n.Text(c, key, nil) + ": " + i18n.Text(c, "inlineStatsExact", map[string]any{"added": groupedCount(o.Added), "deleted": groupedCount(o.Deleted)})
			}
			ui.Text(c, display).MinWidth(0).FontSize(theme.FontBody).FontFeatures("tnum").Selectable()
			copied := value
			if o.Status == StatsPartial {
				copied = "≥ " + value
			}
			button.Button(c.Key("copy"), i18n.Text(c, "inlineStatsCopy", nil), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: !counted}}).
				AlignSelf(ui.Start).OnClick(func() { services.WriteClipboard(copied) })
		})
	}
	return root
}
