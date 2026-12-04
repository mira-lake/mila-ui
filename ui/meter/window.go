package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// basic panel's host-owned disclosure and budget contract.
// ReserveLabel optionally names Usage.Buffer more precisely; the library does
// not infer whether it reserves output or automatic compaction. Threshold is an
// optional fraction in (0,1], not an automatic execution policy. OnCompact is an intent only;
// the host owns execution, request matching and publishing subsequent snapshots.
// Model and Reasoning are short host-localized identity labels; ModelIcon is an
// optional read-only brand mark. They share one noninteractive metadata tag.
// CategoriesExpanded optionally retains the category list's independent
// disclosure preference; nil uses window-local state, initially expanded.
type ContextWindowOptions struct {
	Usage                         ContextUsageOptions
	CategoriesExpanded            *bool
	Model, ReserveLabel           string
	ModelIcon                     *ui.SVG
	Reasoning                     string
	Threshold                     float64
	Compaction                    ContextCompaction
	OnCompact                     func()
	CompactDisabled, ReduceMotion bool
}

type contextWindowMetric struct {
	amount float64
	known  bool
}
type contextWindowMetrics [4]contextWindowMetric

type contextWindowLocal struct {
	inspection      usageInspection
	initialized     bool
	categoriesOpen  bool
	categoryTrigger *ui.Handle
	categoryPanel   *ui.Handle
	from, target    contextWindowMetrics
	fromColors      [contextWindowCells]ui.Color
	cells           [contextWindowCells]contextWindowCell
	grid            contextWindowGeometry
	progress        float32
	active          usageItemKey
	hasActive       bool
	compaction      contextCompactionStatus
	receiptReveal   bool
}

// ContextWindow adds an approximate occupancy map and host-reported compaction
// to the basic context readings. Totals remain visible during inspection and
// folding. Key it to the original object/window and keep Usage's preferences on
// that model. No content is read, removed, summarized or persisted by this view.
func ContextWindow(c *ui.Context, v ContextSnapshot, o ContextWindowOptions) ui.Element {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	tok := theme.TokensOf(c)
	emptyTrack, trackRadius := meterEmptyTrackColor(tok, false), capacityTrackRadius(4, tok.Radius.Control)
	trackSurface, trackOutline := tok.Surface.Base, tok.Border.Strong
	caption, muted, summarySurface := tok.Typography.Caption, tok.Text.Tertiary, tok.Surface.Subtle
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	s := ui.Local(root, "context-window", func() contextWindowLocal {
		return contextWindowLocal{
			categoryTrigger: handlepool.Local(c, root, "category-trigger-handle"),
			categoryPanel:   handlepool.Local(c, root, "category-panel-handle"),
		}
	})
	disabled, observe := watchDisabled(c, root)
	defer observe()
	paused := disabled || motionPaused(c, root)
	reduced := motion.Reduced(c, o.ReduceMotion) || paused
	rows, items, notices := contextUsageDataFor(c, v, o.Usage, "windowMismatch", "windowOver")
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
		s.categoriesOpen = true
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
	if s.compaction.observe(c.Now(), o.Compaction) {
		s.receiptReveal = o.Compaction.Phase == ContextCompactionDone
	}
	open := o.Usage.Expanded == nil || *o.Usage.Expanded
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
			tag.Tag(c, o.Model, tag.Options{Icon: o.ModelIcon, Borderless: true}).
				MinHeight(20).Background(summarySurface).Tooltip(label).Children(func() {
				if o.Reasoning != "" {
					ui.Text(c, "· "+o.Reasoning).FontSize(caption).
						TextColor(muted).SingleLine().Shrink(0)
				}
			})
		}
	}
	return root.Children(func() {
		card.ExpandableCard(c, o.Usage.Expanded, card.ExpandableCardOptions{Title: i18n.Text(c, "usageContext", nil), Icon: icons.CircleDot(), Summary: summary, Overview: func() {
			clearInspection()
			contextWindowSummary(c, v, display, open)
			if v.CategoriesEstimated {
				contextUsageEstimateCaption(c)
			}
			used, limit, known := contextUsageTrackReading(v, items)
			if !open && known {
				options := usageTrackOptions{Height: 4, Gap: 1, Used: used, Limit: v.Window.Amount, ReduceMotion: reduced}
				if o.Compaction.Phase == ContextCompactionRunning && contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
					epoch := s.compaction.phaseAt
					options.decorate = func(p *ui.Painter, box ui.Rect, item usageTrackItem, still bool) {
						amount := contextWindowTarget(item, o.Compaction.Targets)
						if amount == 0 {
							return
						}
						box.W *= float32(amount / item.value)
						paintCompactionStrip(p, ambientPace, box, item.color, trackSurface, trackOutline, epoch, still)
					}
				}
				track, _ := usageTrack(c, items, limit, &s.inspection, &hovered, &focused, options)
				if v.CategoriesEstimated {
					track.Background(emptyTrack).Radius(trackRadius)
				}
			}
			if v.CategoriesEstimated {
				notices.render(c)
			}
		}}, func() {
			clearInspection()
			contextWindowGrid(c, v, o, s, items, &hovered, reduced, disabled)
			contextWindowCategories(c, v, rows, items, o, s, &hovered, &focused, reduced)
			if !v.CategoriesEstimated {
				notices.render(c)
			}
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceInline).AlignItems(ui.Center).Padding(theme.SpaceInline, 0, 0).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					available := ui.Text(c, i18n.Text(c, "windowAvailable", map[string]any{"amount": contextWindowDisplayed(v.Remaining, display[2], s.progress)})).FontSize(caption).FontFeatures("tnum")
					s.compaction.describeLastReceipt(c, available)
					if o.Usage.Buffer != nil {
						label := o.ReserveLabel
						if label == "" {
							label = i18n.Text(c, "usageBuffer", nil)
						}
						ui.Text(c, label+" · "+contextWindowDisplayed(*o.Usage.Buffer, display[3], s.progress)).FontSize(caption).TextColor(muted).FontFeatures("tnum")
					}
				})
				if o.OnCompact != nil {
					s.compaction.button(c, o.CompactDisabled, reduced, paused || !open).MinWidth(148).OnClick(o.OnCompact)
				}
			})
		})
		if o.Compaction.Phase != ContextCompactionIdle || o.Compaction.Detail != "" {
			contextWindowStatus(c, o.Compaction)
		}

		meta := nonemptyStrings(v.Scope, v.Basis, v.At, v.SourceLabel, v.Detail)
		if len(meta) > 0 {
			ui.Text(c, strings.Join(meta, " · ")).FontSize(caption).TextColor(muted).Selectable()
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
	tok := theme.TokensOf(c)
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
			contextWindowPercent(c, reading).FontSize(tok.Typography.Section).FontWeight(600)
			ui.Text(c, i18n.Text(c, "usageUsed", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			ui.Text(c, contextUsageAmount(used)+" / "+contextUsageAmount(window)).Grow(1).MinWidth(0).TextAlign(ui.End).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).FontFeatures("tnum")
		} else {
			ui.Text(c, contextUsageAmount(used)).FontSize(tok.Typography.Title).FontWeight(600).FontFeatures("tnum")
			ui.Text(c, "/ "+contextUsageAmount(window)).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).FontFeatures("tnum")
			c.Key("context-percent")
			contextWindowPercent(c, reading)
		}
	})
}

func contextWindowPercent(c *ui.Context, v ContextSnapshot) ui.Element {
	ratio, known := contextPercentRatio(v)
	tok := theme.TokensOf(c)
	return contextPercent(c, v, false).FontSize(tok.Typography.Caption).Shrink(0).
		Padding(2, 6).Radius(tok.Radius.Small).Background(contextPercentTone(tok, ratio, known).Surface)
}

type contextCompactionStatus struct {
	operationID string
	phase       ContextCompactionPhase
	phaseAt     time.Time
	lastReceipt ContextCompaction
}

func (s *contextCompactionStatus) observe(now time.Time, o ContextCompaction) bool {
	changed := s.operationID != o.ID || s.phase != o.Phase
	if changed {
		s.operationID, s.phase, s.phaseAt = o.ID, o.Phase, now
	}
	switch o.Phase {
	case ContextCompactionDone, ContextCompactionFailed, ContextCompactionCancelled:
		s.lastReceipt = ContextCompaction{Phase: o.Phase, Detail: o.Detail, Released: o.Released}
	}
	return changed
}

func (s *contextCompactionStatus) describeLastReceipt(c *ui.Context, e ui.Element) {
	if s.lastReceipt.Phase != ContextCompactionIdle {
		receipt := i18n.Text(c, "windowLastCompaction", map[string]any{"receipt": contextWindowReceiptText(c, s.lastReceipt)})
		e.Focusable().TabStop(true).Description(receipt).Tooltip(receipt)
	}
}

func (s *contextCompactionStatus) button(c *ui.Context, disabled, reduced, paused bool) ui.Element {
	label, glyph := "windowCompact", icons.Minimize2()
	var remaining time.Duration
	switch s.phase {
	case ContextCompactionRunning:
		label = "windowSummarizing"
	case ContextCompactionDone:
		remaining = s.phaseAt.Add(850 * time.Millisecond).Sub(c.Now())
		if remaining > 0 {
			glyph = icons.Check()
		}
	case ContextCompactionFailed:
		glyph = icons.CircleAlert()
	}
	action := button.PixelButton(c, i18n.Text(c, label, nil), button.PixelButtonOptions{
		SummaryGlyph: true, Icon: glyph, Style: button.Style{
			Variant: button.Neutral, Size: button.Small, Busy: s.phase == ContextCompactionRunning,
			Disabled: disabled, ReduceMotion: reduced || paused,
		},
	})
	if !action.InView() {
		action.ClipInset(0, 0, 0, 0, 0)
	} else if !paused && remaining > 0 {
		c.After(remaining)
	}
	return action
}

func contextWindowReceiptText(c *ui.Context, o ContextCompaction) string {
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
	return label
}

func contextWindowStatus(c *ui.Context, o ContextCompaction) {
	// Retain the explicit receipt for assistive technology without a visible
	// result row, a second spinner or any contribution to the card's geometry.
	ui.Box(c).Absolute().Size(0, 0).Role(ui.RoleStatus).Label(contextWindowReceiptText(c, o))
}
