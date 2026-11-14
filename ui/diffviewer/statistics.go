package diffviewer

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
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
// Partial counts are lower bounds, never estimates of the complete comparison.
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
	green = int(math.Round(float64(added) / total * float64(filled)))
	// Preserve both signs even when a minority is too small to round to a cell.
	if added > 0 && deleted > 0 && filled >= 2 {
		green = min(filled-1, max(1, green))
	}
	return green, filled - green
}

// DiffStats renders standalone change statistics using caller-supplied facts.
// Bar and compact forms are native buttons with exact values in their semantic
// tree and a native popover opened by pointer, Enter or Space and closed by Escape.
// No DiffState, document, clock or business action is created. Key each instance
// before construction; retain no returned element beyond the current build.
func DiffStats(c *ui.Context, o DiffStatsOptions) ui.Element {
	value, detail, counted := statsText(c, o)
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
		root.Gap(1)
	}
	root.Label(label).Value(value).Description(detail).Tooltip(detail)
	if !interactive {
		root.Role(ui.RoleGroup).Wrap()
	}
	root.Children(func() {
		if !counted {
			ui.Text(c, value).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
			return
		}
		if o.Variant == StatsBar {
			green, red := statsCells(o.Added, o.Deleted)
			for i := range 5 {
				color := c.Theme().Border
				if i < green {
					color = c.Theme().Success
				} else if i < green+red {
					color = c.Theme().Danger
				}
				ui.Box(c).Size(6, 6).Radius(1).Background(color).AccessHidden(true)
			}
		} else {
			added, deleted := strconv.FormatUint(o.Added, 10), strconv.FormatUint(o.Deleted, 10)
			if o.Variant == StatsCompact {
				added, deleted = compactCount(o.Added), compactCount(o.Deleted)
			}
			ui.Text(c, "+"+added).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().Success).SingleLine().AccessHidden(true)
			ui.Text(c, "−"+deleted).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().Danger).SingleLine().AccessHidden(true)
		}
		if o.Status == StatsPartial {
			ui.Text(c, "…").FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).AccessHidden(true)
		}
	})
	if interactive {
		open := ui.Local(root, "statistics-detail", func() bool { return false })
		root.Expanded(*open).OnClick(func() { *open = !*open })
		ui.Popover(c, root, open, func() {
			ui.Text(c, detail).MaxWidth(240).FontSize(theme.FontCaption)
		})
	}
	return root
}
