package composer

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultDraftBoxSlots             = 2
	maxDraftBoxBarSlots              = 4
	maxDraftBoxPreviewItems          = 4
	draftPreviewHoldDuration         = 10 * theme.DurationFast
	draftIndicatorHeight     float32 = 18
	draftIndicatorGap        float32 = 6
	draftPreviewMaxWidth     float32 = 520
)

// DraftBoxOptions configures the multi-slot draft box inside Composer.
// The zero value enables a two-slot cyclic draft box switched with Alt+Up and
// Alt+Down, displaying a top-right status indicator when another slot holds
// content or a non-primary slot is active, and a brief read-only preview bar on
// each slot switch.
type DraftBoxOptions struct {
	// Disabled turns off multi-slot switching and reverts Composer to single-draft
	// behavior, ignoring slot-switch shortcuts and hiding the indicator and preview.
	Disabled bool
	// Slots sets the number of cyclic draft slots. Values <= 0 default to 2;
	// a value of 1 disables multi-slot cycling.
	Slots int
	// PrevShortcut overrides the keyboard shortcut that switches to the previous
	// draft slot. The zero value defaults to Alt+Up.
	PrevShortcut shortcut.Chord
	// NextShortcut overrides the keyboard shortcut that switches to the next
	// draft slot. The zero value defaults to Alt+Down.
	NextShortcut shortcut.Chord
	// HidePreview suppresses the temporary floating slot preview shown above
	// Composer when switching between draft slots.
	HidePreview bool
	// OnSlotChange runs after the active draft slot changes via keyboard shortcut,
	// receiving the newly active zero-based slot index.
	OnSlotChange func(index int)
}

// DraftSlotSummary describes the current contents of one draft box slot.
type DraftSlotSummary struct {
	Index           int
	Active          bool
	HasContent      bool
	Preview         string
	ReferenceCount  int
	AttachmentCount int
}

// DefaultDraftPrevShortcut returns the default shortcut (Alt+Up) for switching
// to the previous draft slot.
func DefaultDraftPrevShortcut() shortcut.Chord {
	return shortcut.NewChord(ui.Alt, ui.KeyUp)
}

// DefaultDraftNextShortcut returns the default shortcut (Alt+Down) for
// switching to the next draft slot.
func DefaultDraftNextShortcut() shortcut.Chord {
	return shortcut.NewChord(ui.Alt, ui.KeyDown)
}

type draftBoxState struct {
	active          int
	limit           int
	slots           []composercore.DraftSnapshot
	previewUntil    time.Time
	previewVisible  bool
	previewSlots    int
	pendingAnnounce bool
}

func resolveDraftBoxSlots(opts DraftBoxOptions) int {
	if opts.Disabled {
		return 1
	}
	if opts.Slots <= 0 {
		return defaultDraftBoxSlots
	}
	return opts.Slots
}

func resolveDraftShortcuts(opts DraftBoxOptions) (prev, next shortcut.Chord) {
	prev = opts.PrevShortcut.Normalized()
	if prev.IsZero() {
		prev = DefaultDraftPrevShortcut()
	}
	next = opts.NextShortcut.Normalized()
	if next.IsZero() {
		next = DefaultDraftNextShortcut()
	}
	return prev, next
}

func (s *State) effectiveDraftLimit(limit int) int {
	if limit > 0 {
		return limit
	}
	if s != nil && s.draftBox.limit > 0 {
		return s.draftBox.limit
	}
	return defaultDraftBoxSlots
}

// DraftSlotIndex returns the zero-based index of the active draft box slot.
func (s *State) DraftSlotIndex() int {
	if s == nil || s.draftBox.active < 0 {
		return 0
	}
	return s.draftBox.active
}

// DraftSlotSummaries returns a snapshot of the first slots draft box entries.
// When slots <= 0, the last configured slot count (or default 2) is used.
func (s *State) DraftSlotSummaries(slots int) []DraftSlotSummary {
	if s == nil {
		return nil
	}
	count := s.effectiveDraftLimit(slots)
	out := make([]DraftSlotSummary, count)
	for i := range count {
		if i == s.draftBox.active {
			out[i] = s.activeDraftSlotSummary(i)
			continue
		}
		var snap composercore.DraftSnapshot
		if i < len(s.draftBox.slots) {
			snap = s.draftBox.slots[i]
		}
		out[i] = draftSlotSummaryFromSnapshot(i, false, snap)
	}
	return out
}

func (s *State) activeDraftSlotSummary(index int) DraftSlotSummary {
	fileCount := 0
	if s.activeFiles != nil {
		fileCount = s.activeFiles.Len()
	} else if s.internalFiles != nil {
		fileCount = s.internalFiles.Len()
	}
	attCount := fileCount + len(s.pastedSnippets) + len(s.IncludedDraftAttachments())
	hasContent := strings.TrimSpace(s.Text) != "" || len(s.refs) > 0 || attCount > 0 || len(s.draftAttachments) > 0
	return DraftSlotSummary{
		Index:           index,
		Active:          true,
		HasContent:      hasContent,
		Preview:         draftFirstLinePreview(s.Text, 48),
		ReferenceCount:  len(s.refs),
		AttachmentCount: attCount,
	}
}

func draftSlotSummaryFromSnapshot(index int, active bool, snap composercore.DraftSnapshot) DraftSlotSummary {
	return DraftSlotSummary{
		Index:           index,
		Active:          active,
		HasContent:      snap.HasContent(),
		Preview:         draftFirstLinePreview(snap.Text, 48),
		ReferenceCount:  len(snap.References),
		AttachmentCount: len(snap.Attachments),
	}
}

func draftFirstLinePreview(text string, maxRunes int) string {
	for line := range strings.SplitSeq(text, "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if trimmed == "" {
			continue
		}
		collapsed := strings.Join(strings.FieldsFunc(trimmed, unicode.IsSpace), " ")
		if maxRunes <= 0 || utf8.RuneCountInString(collapsed) <= maxRunes {
			return collapsed
		}
		n := 0
		for i := range collapsed {
			if n == maxRunes-1 {
				return collapsed[:i] + "…"
			}
			n++
		}
		return collapsed
	}
	return ""
}

// SelectDraftSlot switches the active editor draft to zero-based slot index,
// isolating text, structured references, pasted snippets, draft attachments,
// and attachment files per slot. It returns false when index is already active,
// negative, an orchestration checkout is active, or attachments are preparing.
func (s *State) SelectDraftSlot(index int) bool {
	if s == nil || index < 0 || index == s.draftBox.active || s.HasActiveCheckout() {
		return false
	}
	if s.activeFiles != nil && s.activeFiles.PendingAsync() {
		return false
	}
	need := max(s.draftBox.active, index) + 1
	if len(s.draftBox.slots) < need {
		grown := make([]composercore.DraftSnapshot, need)
		copy(grown, s.draftBox.slots)
		s.draftBox.slots = grown
	}
	s.draftBox.slots[s.draftBox.active] = s.captureDraftSnapshot(true)
	next := s.draftBox.slots[index].Clone()
	s.draftBox.slots[index] = composercore.DraftSnapshot{}
	s.draftBox.active = index
	s.applyDraftSnapshot(next)
	return true
}

// StepDraftSlot cycles the active draft slot by delta modulo slots (defaulting
// to the last configured slot count or 2 when slots <= 0).
func (s *State) StepDraftSlot(delta, slots int) bool {
	if s == nil || delta == 0 {
		return false
	}
	count := s.effectiveDraftLimit(slots)
	if count < 2 {
		return false
	}
	cur := s.draftBox.active
	if cur < 0 || cur >= count {
		cur = 0
	}
	target := (cur + delta) % count
	if target < 0 {
		target += count
	}
	return s.SelectDraftSlot(target)
}

// ClearAllDraftSlots clears the active draft, discards every inactive draft
// slot, and returns the active slot index to 0.
func (s *State) ClearAllDraftSlots() {
	if s == nil {
		return
	}
	s.ClearDraft()
	s.draftBox = draftBoxState{limit: s.draftBox.limit}
}

func (s *State) syncDraftBox(opts DraftBoxOptions) {
	if s == nil {
		return
	}
	slots := resolveDraftBoxSlots(opts)
	s.draftBox.limit = slots
	if opts.Disabled || slots < 2 {
		s.dismissDraftPreview()
		return
	}
	if s.draftBox.active >= slots && !s.HasActiveCheckout() {
		s.SelectDraftSlot(0)
	}
}

func (s *State) triggerDraftPreview(now time.Time, slots int) {
	if s == nil {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}
	s.draftBox.previewUntil = now.Add(draftPreviewHoldDuration)
	s.draftBox.previewVisible = true
	s.draftBox.previewSlots = slots
}

func (s *State) dismissDraftPreview() {
	if s == nil {
		return
	}
	s.draftBox.previewUntil = time.Time{}
}

func (s *State) clearDraftPreviewImmediate() {
	if s == nil {
		return
	}
	s.draftBox.previewUntil = time.Time{}
	s.draftBox.previewVisible = false
	s.draftBox.pendingAnnounce = false
}

func (s *State) hasOtherNonEmptyDraftSlot(slots int) bool {
	if s == nil {
		return false
	}
	for i := range slots {
		if i == s.draftBox.active {
			continue
		}
		if i < len(s.draftBox.slots) && s.draftBox.slots[i].HasContent() {
			return true
		}
	}
	return false
}

func handleDraftBoxKey(k ui.TextKey, now time.Time, state *State, o Options) bool {
	if state == nil || o.Disabled || o.ReadOnly || o.DraftBox.Disabled || state.HasActiveCheckout() {
		return false
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots < 2 {
		return false
	}
	pressed := shortcut.NewChord(k.Mods, k.Key)
	if pressed.IsZero() {
		return false
	}
	prev, next := resolveDraftShortcuts(o.DraftBox)
	delta := 0
	switch {
	case pressed.Equal(next):
		delta = 1
	case pressed.Equal(prev):
		delta = -1
	default:
		return false
	}

	// Preserve any same-frame edits in the native editor before snapshotting.
	if live := k.Text(); live != state.Text {
		state.Text = live
		state.reconcileRefsWithCaret(-1)
	}
	if !state.StepDraftSlot(delta, slots) {
		return false
	}
	k.SetText(state.Text)
	state.draftBox.pendingAnnounce = true
	if !o.DraftBox.HidePreview {
		state.triggerDraftPreview(now, slots)
	}
	if o.DraftBox.OnSlotChange != nil {
		o.DraftBox.OnSlotChange(state.draftBox.active)
	}
	return true
}

func draftSlotAccent(tok theme.Tokens, palette composerPalette, planMode bool) ui.Color {
	if planMode {
		return palette.plan.Mark
	}
	if tok.Mode == theme.AppearanceBlack {
		return tok.Selection.Mark
	}
	return tok.Action.Primary
}

func renderDraftSlotIndicator(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	expandRevealed bool,
	reduced bool,
) {
	if state == nil || o.DraftBox.Disabled || state.HasActiveCheckout() {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if slots < 2 {
		return
	}
	active := state.DraftSlotIndex()
	if active == 0 && !state.hasOtherNonEmptyDraftSlot(slots) {
		return
	}

	summaries := state.DraftSlotSummaries(slots)
	accent := draftSlotAccent(tok, palette, state.PlanMode)
	label := i18n.Text(c, "composerDraftIndicatorLabel", map[string]any{
		"current": active + 1,
		"total":   slots,
	})

	targetEnd := float32(0)
	if expandRevealed && !o.DisableExpand {
		targetEnd = composerExpandBadgeSize + draftIndicatorGap
	}

	c.Key("draft-slot-indicator")
	ind := ui.Row(c).
		Absolute().Top(2).ZIndex(1).
		Height(draftIndicatorHeight).Padding(0, 4).Radius(theme.RadiusSmall).
		AlignItems(ui.Center).Gap(3).
		Background(palette.surface).
		IgnoreInput(true).
		Role(ui.RoleStatus).Label(label)
	if tok.Mode == theme.AppearanceBlack {
		ind.Background(tok.Surface.Canvas)
	}

	endOffset := targetEnd
	if reduced {
		ind.Jump("draft-ind-end", targetEnd)
	} else {
		endOffset = ind.AnimateTo("draft-ind-end", targetEnd, ui.Animation{
			Duration: theme.DurationFast,
			Ease:     ui.EaseOut,
		})
	}
	ind.End(endOffset)

	ind.Children(func() {
		if slots <= maxDraftBoxBarSlots {
			filledNeutral := tok.Text.Secondary
			emptyNeutral := tok.Border.Strong
			if tok.HighContrast || tok.Mode == theme.AppearanceBlack {
				filledNeutral = tok.Text.Primary
				emptyNeutral = tok.Text.Muted
			}
			for _, slot := range summaries {
				c.Key(fmt.Sprintf("draft-bar-%d", slot.Index))
				switch {
				case slot.Active && slot.HasContent:
					ui.Box(c).Size(3.5, 12).Radius(theme.RadiusPill).Background(accent).AccessHidden(true)
				case slot.Active:
					fill := tok.Selection.Surface
					if state.PlanMode {
						fill = palette.plan.Surface
					}
					if tok.Mode == theme.AppearanceBlack {
						fill = tok.Surface.Canvas
					}
					ui.Box(c).Size(3.5, 12).Radius(theme.RadiusPill).Background(fill).Border(1, accent).AccessHidden(true)
				case slot.HasContent:
					ui.Box(c).Size(3, 10).Radius(theme.RadiusPill).Background(filledNeutral).AccessHidden(true)
				default:
					ui.Box(c).Size(3, 7).Radius(theme.RadiusPill).Background(emptyNeutral).AccessHidden(true)
				}
			}
			return
		}

		c.Key("draft-ring")
		progressring.Ring(c, progressring.Options{
			Total:        slots,
			Completed:    active + 1,
			MaxSegments:  1,
			Size:         16,
			StrokeWidth:  2,
			Color:        accent,
			ReduceMotion: true,
			Label:        label,
		})
		ui.Text(c, fmt.Sprintf("%d/%d", active+1, slots)).
			FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
			TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
	})
}

func visibleDraftPreviewWindow(summaries []DraftSlotSummary, active int) (window []DraftSlotSummary, clippedStart, clippedEnd bool) {
	n := len(summaries)
	if n <= maxDraftBoxPreviewItems {
		return summaries, false, false
	}
	start := max(0, active-1)
	if start+maxDraftBoxPreviewItems > n {
		start = n - maxDraftBoxPreviewItems
	}
	end := start + maxDraftBoxPreviewItems
	return summaries[start:end], start > 0, end < n
}

func renderDraftSlotPreview(
	c *ui.Context,
	card ui.Element,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	reduced bool,
) {
	if state == nil {
		return
	}
	slots := resolveDraftBoxSlots(o.DraftBox)
	if o.Disabled || o.DraftBox.Disabled || o.DraftBox.HidePreview || slots < 2 ||
		state.HasActiveCheckout() || c.WindowHidden() || !card.InView() {
		state.clearDraftPreviewImmediate()
		return
	}

	now := c.Now()
	holding := !state.draftBox.previewUntil.IsZero() && now.Before(state.draftBox.previewUntil)
	if holding {
		c.After(state.draftBox.previewUntil.Sub(now))
	} else if !state.draftBox.previewVisible {
		return
	}

	targetAlpha := float32(0)
	if holding {
		targetAlpha = 1
	}

	summaries := state.DraftSlotSummaries(slots)
	active := state.DraftSlotIndex()
	window, clippedStart, clippedEnd := visibleDraftPreviewWindow(summaries, active)
	prevChord, nextChord := resolveDraftShortcuts(o.DraftBox)
	shortcutHint := prevChord.Format(shortcut.PlatformAuto) + " / " + nextChord.Format(shortcut.PlatformAuto)

	winW, _ := c.Size()
	panelW := card.Bounds().W
	if panelW <= 0 {
		panelW = draftPreviewMaxWidth
	}
	panelW = min(panelW, draftPreviewMaxWidth)
	if winW > 24 {
		panelW = min(panelW, winW-24)
	}
	if panelW < 220 {
		panelW = 220
	}

	overlay.Owner(c, &state.draftBox).Children(func() {
		c.Key("draft-slot-preview")
		panel := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleStatus).
			Width(panelW).Padding(8, 10).Gap(6).Clip()
		tok.ApplyFloating(panel, o.Appearance)

		alpha := targetAlpha
		if reduced {
			panel.Jump("draft-pv-alpha", targetAlpha)
		} else {
			dur := theme.DurationFast
			ease := ui.EaseOut
			if !holding {
				dur = overlay.ExitDuration
				ease = ui.EaseIn
			}
			alpha = panel.AnimateTo("draft-pv-alpha", targetAlpha, ui.Animation{Duration: dur, Ease: ease})
		}
		if alpha <= 0.01 && !holding {
			state.draftBox.previewVisible = false
			panel.Hidden(true)
			return
		}

		gap := 6 + (1-alpha)*4
		panel.Opacity(alpha).AttachEdgeMargin(12).
			AttachTo(card, ui.AnchorTop, ui.AnchorBottom).
			Margin(0, 0, gap, 0)

		panel.Children(func() {
			// Compact header row
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, icons.Layers()).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "composerDraftBoxTitle", nil)).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()
					ui.Text(c, fmt.Sprintf("%d/%d", active+1, slots)).
						FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
				})
				ui.Text(c, shortcutHint).
					FontSize(theme.FontMicro).FontWeight(500).TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			})

			// Horizontal strip of compact slot previews
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
				if clippedStart {
					ui.Text(c, "…").FontSize(theme.FontMicro).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				}
				for _, slot := range window {
					c.Key(fmt.Sprintf("draft-pv-slot-%d", slot.Index))
					bg, border, numBg, numInk, textInk := tok.Surface.Subtle, tok.Border.Subtle, tok.Surface.Base, tok.Text.Muted, tok.Text.Secondary
					if slot.Active {
						bg, border, numBg, numInk, textInk = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark, actionText(tok), tok.Selection.Text
						if tok.Mode == theme.AppearanceBlack {
							bg = tok.Surface.Canvas
							numBg = tok.Surface.Canvas
							numInk = tok.Selection.Text
						}
					} else if tok.Mode == theme.AppearanceBlack {
						bg = tok.Surface.Canvas
						numBg = tok.Surface.Canvas
					}

					cell := ui.Row(c).Grow(1).MinWidth(0).Height(26).Padding(0, 7).Radius(theme.RadiusControl).
						AlignItems(ui.Center).Gap(5).Background(bg).Border(1, border)
					cell.Children(func() {
						numBadge := ui.Row(c).Size(15, 15).Radius(theme.RadiusSmall).
							Background(numBg).AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
						if tok.Mode == theme.AppearanceBlack && slot.Active {
							numBadge.Border(1, tok.Selection.Border)
						}
						numBadge.Children(func() {
							ui.Text(c, fmt.Sprintf("%d", slot.Index+1)).
								FontSize(theme.FontMicro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
								TextColor(numInk).SingleLine()
						})

						summary := slot.Preview
						if summary == "" {
							if slot.AttachmentCount > 0 {
								summary = i18n.Text(c, "composerDraftAttachmentOnly", map[string]any{"count": slot.AttachmentCount})
							} else {
								summary = i18n.Text(c, "composerDraftEmpty", nil)
								if !slot.Active {
									textInk = tok.Text.Muted
								}
							}
						}
						ui.Text(c, summary).FontSize(theme.FontCaption).
							FontWeight(map[bool]int{true: 600, false: 400}[slot.Active]).
							TextColor(textInk).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")

						if slot.AttachmentCount > 0 && slot.Preview != "" {
							ui.Row(c).AlignItems(ui.Center).Gap(2).Shrink(0).Children(func() {
								ui.Icon(c, icons.Paperclip()).Size(10, 10).TextColor(tok.Text.Muted).AccessHidden(true)
								ui.Text(c, fmt.Sprintf("%d", slot.AttachmentCount)).
									FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
							})
						}
					})
				}
				if clippedEnd {
					ui.Text(c, "…").FontSize(theme.FontMicro).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				}
			})
		})
	})
}

// DraftBoxShortcutRows returns localized shortcut rows describing the active
// draft-box slot switching bindings for settings guides and popovers. It returns
// nil when the draft box is disabled or configured with fewer than 2 slots.
func DraftBoxShortcutRows(c *ui.Context, opts DraftBoxOptions) []ShortcutRow {
	if opts.Disabled || resolveDraftBoxSlots(opts) < 2 {
		return nil
	}
	prev, next := resolveDraftShortcuts(opts)
	keys := prev.Format(shortcut.PlatformAuto) + " / " + next.Format(shortcut.PlatformAuto)
	return []ShortcutRow{{
		Keys:   keys,
		Action: i18n.Text(c, "composerShortcutDraftSlots", nil),
	}}
}
