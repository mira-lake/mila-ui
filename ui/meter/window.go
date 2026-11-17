package meter

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
	"time"
)

// ContextCompactionPhase is a host-reported operation fact. Rendering and time
// never advance it. Failed and Cancelled do not edit the supplied snapshot.
type ContextCompactionPhase uint8

const (
	ContextCompactionIdle ContextCompactionPhase = iota
	ContextCompactionRunning
	ContextCompactionDone
	ContextCompactionFailed
	ContextCompactionCancelled
)

// ContextCompactionTarget identifies the older prefix being folded within one
// category. Amount shares the snapshot's unit and must be positive, finite and
// no larger than that category. Omit unknown ranges: they are not guessed.
type ContextCompactionTarget struct {
	CategoryID string
	Amount     float64
}

// ContextCompaction describes one original request. ID follows its host request,
// Targets identify affected content, and SummaryCategoryID identifies the result
// category. Released is explicitly supplied, not inferred from a total decrease
// that might include unrelated file removal. Detail is caller-localized text.
type ContextCompaction struct {
	ID                string
	Phase             ContextCompactionPhase
	Targets           []ContextCompactionTarget
	SummaryCategoryID string
	Released          ContextAmount
	Detail            string
}

// ContextWindowOptions configures an advanced context view. Usage shares the
// basic panel's host-owned disclosure, budget and file metadata contract.
// ReserveLabel optionally names Usage.Buffer more precisely; the library does
// not infer whether it reserves output or automatic compaction. Threshold is an
// optional fraction in (0,1], not an automatic execution policy. FilesCategoryID
// locates an inline file disclosure by stable ID. OnCompact is an intent only;
// the host owns execution, request matching and publishing subsequent snapshots.
// Model and Reasoning are short host-localized identity labels; ModelIcon is an
// optional read-only brand mark. They share one noninteractive metadata tag.
type ContextWindowOptions struct {
	Usage                                ContextUsageOptions
	Model, ReserveLabel, FilesCategoryID string
	ModelIcon                            *ui.SVG
	Reasoning                            string
	Threshold                            float64
	Compaction                           ContextCompaction
	OnCompact                            func()
	CompactDisabled, ReduceMotion        bool
}

type contextWindowMetric struct {
	amount float64
	known  bool
}
type contextWindowMetrics [4]contextWindowMetric

type contextWindowLocal struct {
	inspection             usageInspection
	filesOpen, initialized bool
	from, target           contextWindowMetrics
	fromColors             [contextWindowCells]ui.Color
	cells                  [contextWindowCells]contextWindowCell
	grid                   contextWindowGeometry
	progress               float32
	active                 usageItemKey
	hasActive              bool
	operationID            string
	phase                  ContextCompactionPhase
	phaseAt                time.Time
	receiptReveal          bool
}

// ContextWindow adds an approximate occupancy map and host-reported compaction
// to the basic context readings. Totals remain visible during inspection and
// folding. Key it to the original object/window and keep Usage's preferences on
// that model. No content is read, removed, summarized or persisted by this view.
func ContextWindow(c *ui.Context, v ContextSnapshot, o ContextWindowOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	s := ui.Local(root, "context-window", func() contextWindowLocal { return contextWindowLocal{} })
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	rows, items, note := contextUsageDataFor(c, v, o.Usage, "windowMismatch", "windowOver")
	if o.ReserveLabel != "" {
		for i := range rows {
			if rows[i].key.kind == 3 {
				rows[i].label = o.ReserveLabel
			}
		}
		for i := range items {
			if items[i].key.kind == 3 {
				items[i].label = o.ReserveLabel
			}
		}
	}
	s.inspection.reconcile(items)
	cells := contextWindowMap(c, v, items)
	target := contextWindowValues(v, o.Usage.Buffer)
	if !s.initialized {
		s.initialized = true
		s.from = target
		s.target = target
		s.cells = cells
		s.progress = 1
		for i := range cells {
			s.fromColors[i] = cells[i].color
		}
		root.Jump("snapshot", 1)
	} else if target != s.target || cells != s.cells {
		s.receiptReveal = false
		s.from = contextWindowLerp(s.from, s.target, s.progress)
		for i := range cells {
			s.fromColors[i] = s.fromColors[i].Mix(s.cells[i].color, contextWindowCellProgress(i, s.progress))
		}
		s.target = target
		s.cells = cells
		if reduced || !contextWindowSameKnown(s.from, target) {
			s.from = target
			root.Jump("snapshot", 1)
		} else {
			root.Jump("snapshot", 0)
		}
	}
	if reduced {
		s.progress = root.Jump("snapshot", 1)
	} else {
		s.progress = root.AnimateTo("snapshot", 1, ui.Animation{Duration: 620 * time.Millisecond})
	}
	display := contextWindowLerp(s.from, s.target, s.progress)
	if s.operationID != o.Compaction.ID || s.phase != o.Compaction.Phase {
		s.operationID = o.Compaction.ID
		s.phase = o.Compaction.Phase
		s.phaseAt = c.Now()
		s.receiptReveal = o.Compaction.Phase == ContextCompactionDone
	}
	open := o.Usage.Expanded == nil || *o.Usage.Expanded
	filesOpen := o.Usage.FilesExpanded
	if filesOpen == nil {
		filesOpen = &s.filesOpen
	}
	hovered, focused := -1, -1
	clearInspection := func() {
		if s.inspection.hasPinned {
			c.OnShortcut(0, ui.KeyEscape, func() { s.inspection.hasPinned = false; s.inspection.suppressFocus = true })
		}
	}
	var summary func()
	if o.Model != "" {
		summary = func() {
			label := o.Model
			if o.Reasoning != "" {
				label += " · " + o.Reasoning
			}
			tag.Tag(c, o.Model, tag.TagOptions{Icon: o.ModelIcon, Borderless: true}).
				MinHeight(20).Background(c.Theme().Text.Alpha(.06)).Tooltip(label).Children(func() {
				if o.Reasoning != "" {
					ui.Text(c, "· "+o.Reasoning).FontSize(theme.FontCaption).
						TextColor(c.Theme().TextMuted).SingleLine().Shrink(0)
				}
			})
		}
	}
	return root.Children(func() {
		card.ExpandableCard(c, o.Usage.Expanded, card.ExpandableCardOptions{Title: i18n.Text(c, "usageContext", nil), Icon: icons.CircleDot(), Summary: summary, Overview: func() {
			clearInspection()
			contextWindowSummary(c, v, display, open)
			if !open && contextWindowAmountValid(v.Used) && contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
				usageTrack(c, items, math.Max(v.Window.Amount, v.Used.Amount), UsageMeterOptions{Used: v.Used.Amount, Limit: v.Window.Amount}, &s.inspection, &hovered, &focused, usageTrackGeometry{Height: 4, Gap: 1})
			}
		}}, func() {
			clearInspection()
			contextWindowGrid(c, v, o, s, items, &hovered, reduced)
			noteRow := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).Justify(ui.SpaceBetween)
			contextWindowLegend(c, rows, items, o, s, filesOpen, &hovered, &focused)
			noteRow.Children(func() {
				active := -1
				if s.hasActive {
					for i, item := range items {
						if item.key == s.active {
							active = i
							break
						}
					}
				}
				label := i18n.Text(c, "windowCellUnknown", nil)
				if contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
					label = i18n.Text(c, "windowCell", map[string]any{"amount": contextUsageAmount(ContextAmount{Known: true, Amount: v.Window.Amount / contextWindowCells})})
				}
				if active >= 0 {
					value := v.Used
					for _, row := range rows {
						if row.key == items[active].key {
							value = row.value
							break
						}
					}
					label = items[active].label + " · " + contextUsageAmount(value)
				}
				ui.Text(c, label).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				if contextWindowThreshold(o.Threshold) {
					ui.Text(c, i18n.Text(c, "windowThreshold", map[string]any{"percent": strings.TrimSuffix(fmt.Sprintf("%.1f", o.Threshold*100), ".0")})).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				}
			})
			if note != "" {
				ui.Text(c, note).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
			}
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Padding(theme.SpaceInline, 0, 0).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, i18n.Text(c, "windowAvailable", map[string]any{"amount": contextWindowDisplayed(v.Remaining, display[2], s.progress)})).FontSize(theme.FontCaption).FontFeatures("tnum")
					if o.Usage.Buffer != nil {
						label := o.ReserveLabel
						if label == "" {
							label = i18n.Text(c, "usageBuffer", nil)
						}
						ui.Text(c, label+" · "+contextWindowDisplayed(*o.Usage.Buffer, display[3], s.progress)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).FontFeatures("tnum")
					}
				})
				if o.OnCompact != nil {
					label := i18n.Text(c, "windowCompact", nil)
					glyph := icons.Minimize2()
					if o.Compaction.Phase == ContextCompactionDone {
						glyph = icons.Check()
					} else if o.Compaction.Phase == ContextCompactionFailed {
						glyph = icons.CircleAlert()
					}
					button.LoadingButton(c, label, button.ButtonOptions{Icon: glyph, Style: button.ButtonStyle{
						Variant: button.Neutral, Size: button.Small,
						Busy: o.Compaction.Phase == ContextCompactionRunning, Disabled: o.CompactDisabled, ReduceMotion: reduced,
					}}).MinWidth(112).OnClick(o.OnCompact)
				}
			})
		})
		if o.Compaction.Phase != ContextCompactionIdle || o.Compaction.Detail != "" {
			contextWindowStatus(c, o.Compaction)
		}

		meta := nonemptyStrings(v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail)
		if len(meta) > 0 {
			ui.Text(c, strings.Join(meta, " · ")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
		}
	})
}

func contextWindowAmountValid(v ContextAmount) bool {
	return v.Known && contextFinite(v.Amount) && v.Amount >= 0
}
func contextWindowValues(v ContextSnapshot, buffer *ContextAmount) contextWindowMetrics {
	values := [4]ContextAmount{v.Used, v.Window, v.Remaining, {Known: true}}
	if buffer != nil {
		values[3] = *buffer
	}
	var out contextWindowMetrics
	for i, v := range values {
		if contextWindowAmountValid(v) {
			out[i] = contextWindowMetric{v.Amount, true}
		}
	}
	return out
}
func contextWindowSameKnown(a, b contextWindowMetrics) bool {
	for i := range a {
		if a[i].known != b[i].known {
			return false
		}
	}
	return true
}
func contextWindowLerp(a, b contextWindowMetrics, p float32) contextWindowMetrics {
	var out contextWindowMetrics
	for i := range a {
		out[i] = b[i]
		if a[i].known && b[i].known {
			out[i].amount = a[i].amount + (b[i].amount-a[i].amount)*float64(p)
		}
	}
	return out
}
func contextWindowDisplayed(v ContextAmount, m contextWindowMetric, p float32) string {
	if p < 1 && m.known {
		v.Amount = m.amount
		v.Text = ""
	}
	return contextUsageAmount(v)
}
func contextWindowThreshold(v float64) bool { return contextFinite(v) && v > 0 && v <= 1 }

func contextWindowSummary(c *ui.Context, v ContextSnapshot, m contextWindowMetrics, expanded bool) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Baseline).Children(func() {
		// All headline/budget readouts use one native transition progress.
		used := v.Used
		if m[0].known {
			used.Amount = m[0].amount
			if used.Amount != v.Used.Amount {
				used.Text = ""
			}
		}
		window := v.Window
		if m[1].known {
			window.Amount = m[1].amount
			if window.Amount != v.Window.Amount {
				window.Text = ""
			}
		}
		reading := v
		reading.Used, reading.Window = used, window
		if used.Amount != v.Used.Amount || window.Amount != v.Window.Amount {
			reading.Percent = ""
		}
		if !expanded {
			c.Key("context-percent")
			// The shared numeric progress already interpolates this reading.
			contextWindowPercent(c, reading).FontSize(theme.FontSection).FontWeight(600)
			ui.Text(c, i18n.Text(c, "usageUsed", nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			ui.Text(c, contextUsageAmount(used)+" / "+contextUsageAmount(window)).Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).FontFeatures("tnum")
		} else {
			ui.Text(c, contextUsageAmount(used)).FontSize(theme.FontTitle).FontWeight(600).FontFeatures("tnum")
			ui.Text(c, "/ "+contextUsageAmount(window)).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).FontFeatures("tnum")
			c.Key("context-percent")
			contextWindowPercent(c, reading)
		}
	})
}

func contextWindowPercent(c *ui.Context, v ContextSnapshot) ui.Element {
	alpha := float32(.11)
	if c.Theme().Dark {
		alpha = .16
	}
	return contextPercent(c, v, false).FontSize(theme.FontCaption).Shrink(0).
		Padding(2, 6).Radius(5).Background(ContextPercentColor(c, v).Alpha(alpha))
}

func contextWindowStatus(c *ui.Context, o ContextCompaction) {
	label := i18n.Text(c, "indicatorUnknown", nil)
	if o.Phase == ContextCompactionIdle {
		label = o.Detail
	}
	switch o.Phase {
	case ContextCompactionRunning:
		label = i18n.Text(c, "windowRunning", nil)
	case ContextCompactionDone:
		label = i18n.Text(c, "windowCompleted", nil)
		if contextWindowAmountValid(o.Released) {
			label = i18n.Text(c, "windowReleased", map[string]any{"amount": contextUsageAmount(o.Released)})
		}
	case ContextCompactionFailed:
		label = i18n.Text(c, "windowFailed", nil)
	case ContextCompactionCancelled:
		label = i18n.Text(c, "windowCancelled", nil)
	}
	if o.Detail != "" && o.Phase != ContextCompactionIdle {
		label += " · " + o.Detail
	}
	// Retain the explicit receipt for assistive technology without a visible
	// result row, a second spinner or any contribution to the card's geometry.
	ui.Box(c).Absolute().Size(0, 0).Role(ui.RoleStatus).Label(label)
}
