package shortcut

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ScopesCollide reports the default scope-overlap rule used when RecorderOptions.ScopesOverlap is nil.
// Global scopes ("", "Always", "always", "global", "*") overlap all scopes, and identical scope strings overlap.
func ScopesCollide(scopeA, scopeB string) bool {
	a := strings.TrimSpace(scopeA)
	b := strings.TrimSpace(scopeB)
	if isGlobalScope(a) || isGlobalScope(b) {
		return true
	}
	return strings.EqualFold(a, b)
}

func isGlobalScope(scope string) bool {
	return scope == "" || scope == "*" || strings.EqualFold(scope, "always") || strings.EqualFold(scope, "global")
}

// BindingIndex pre-indexes a binding snapshot by normalized chord so lists of
// recorders can check pending and persistent conflicts without scanning every
// binding on each row.
type BindingIndex struct {
	byChord map[Chord][]Binding
	overlap func(scopeA, scopeB string) bool
}

// IndexBindings builds a read-only BindingIndex over bindings using scopesOverlap.
// When scopesOverlap is nil, ScopesCollide is used.
func IndexBindings(bindings []Binding, scopesOverlap func(scopeA, scopeB string) bool) *BindingIndex {
	if scopesOverlap == nil {
		scopesOverlap = ScopesCollide
	}
	idx := &BindingIndex{overlap: scopesOverlap}
	if len(bindings) == 0 {
		return idx
	}
	idx.byChord = make(map[Chord][]Binding, len(bindings))
	for _, b := range bindings {
		n := b.Chord.Normalized()
		if n.IsZero() {
			continue
		}
		b.Chord = n
		idx.byChord[n] = append(idx.byChord[n], b)
	}
	return idx
}

// FirstConflict returns the first overlapping binding in idx for chord, or nil.
func (idx *BindingIndex) FirstConflict(chord Chord, selfID, selfScope string) *Conflict {
	if idx == nil || len(idx.byChord) == 0 {
		return nil
	}
	n := chord.Normalized()
	if n.IsZero() {
		return nil
	}
	for _, b := range idx.byChord[n] {
		if selfID != "" && b.ID == selfID {
			continue
		}
		if idx.overlap(selfScope, b.Scope) {
			return &Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope}
		}
	}
	return nil
}

// Conflicts returns all overlapping bindings in idx for chord in snapshot order.
func (idx *BindingIndex) Conflicts(chord Chord, selfID, selfScope string) []Conflict {
	if idx == nil || len(idx.byChord) == 0 {
		return nil
	}
	n := chord.Normalized()
	if n.IsZero() {
		return nil
	}
	var out []Conflict
	for _, b := range idx.byChord[n] {
		if selfID != "" && b.ID == selfID {
			continue
		}
		if idx.overlap(selfScope, b.Scope) {
			out = append(out, Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope})
		}
	}
	return out
}

func resolveConflict(candidate Chord, o RecorderOptions) *Conflict {
	if candidate.IsZero() {
		return nil
	}
	if o.ConflictFunc != nil {
		return o.ConflictFunc(candidate, o.BindingID, o.Scope)
	}
	if o.BindingIndex != nil {
		return o.BindingIndex.FirstConflict(candidate, o.BindingID, o.Scope)
	}
	if len(o.Bindings) == 0 {
		return nil
	}
	overlap := o.ScopesOverlap
	if overlap == nil {
		overlap = ScopesCollide
	}
	for _, b := range o.Bindings {
		if o.BindingID != "" && b.ID == o.BindingID {
			continue
		}
		if b.Chord.IsZero() || !b.Chord.Equal(candidate) {
			continue
		}
		if overlap(o.Scope, b.Scope) {
			return &Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope}
		}
	}
	return nil
}

// Each displayed conflict has its own button identity, including when a new
// recording produces the same candidate on the same binding.
type pendingConflict struct {
	value     *Chord
	previous  Chord
	candidate Chord
	conflict  Conflict
	options   RecorderOptions
	window    ui.Services
	recorder  *ui.Handle
}

func (s *RecorderState) recordCandidate(c *ui.Context, value *Chord, o RecorderOptions, candidate Chord) {
	previous := boundChord(value)
	conflict := resolveConflict(candidate, o)
	if !s.recording || s.justStarted {
		return
	}
	if previous != boundChord(value) {
		s.Cancel()
		return
	}
	if conflict == nil || previous == candidate {
		commitRecorderChange(c, value, s, o, candidate, ChangeRecorded, nil, false)
		return
	}
	s.Cancel()
	s.pending = &pendingConflict{
		value: value, previous: previous, candidate: candidate, conflict: *conflict,
		options: o, window: c.Services(),
	}
	s.notice = NoticeNone
	c.Announce(conflictText(c, *conflict))
}

func (p *pendingConflict) owns(value *Chord, o RecorderOptions) bool {
	return p.value == value && p.options.BindingID == o.BindingID && p.options.Scope == o.Scope && p.previous == boundChord(value)
}

func (s *RecorderState) discard(p *pendingConflict) {
	if s.pending == p {
		s.Cancel()
	}
}

// A footer can stay enabled and mounted when its recorder leaves the view.
// The layout watch also observes a Disabled call applied after Recorder returns.
func (p *pendingConflict) bindRecorder(c *ui.Context, outer ui.Element, state *RecorderState) {
	if !overlay.WatchAnchorLayout(c, outer, outer, nil) {
		state.Cancel()
		return
	}
	p.recorder = handlepool.Local(c, outer, "mila-shortcut-conflict-owner")
	outer.Bind(p.recorder)
}

// lookup retires the displayed action if the host changed during detection.
func (p *pendingConflict) lookup(c *ui.Context, state *RecorderState) *Conflict {
	current := resolveConflict(p.candidate, p.options)
	if state.pending != p {
		return nil
	}
	switch {
	case p.previous != boundChord(p.value):
		state.Cancel()
	case current != nil && *current != p.conflict:
		next := *p
		next.conflict = *current
		state.pending = &next
		c.Announce(conflictText(c, *current))
	}
	return current
}

func (p *pendingConflict) refresh(c *ui.Context, state *RecorderState) {
	if p.lookup(c, state) == nil {
		state.discard(p)
	}
}

func (p *pendingConflict) confirm(c *ui.Context, state *RecorderState, o RecorderOptions) {
	current := p.lookup(c, state)
	if state.pending != p {
		return
	}
	if current == nil {
		commitRecorderChange(c, p.value, state, o, p.candidate, ChangeRecorded, nil, true)
		return
	}
	conflict := *current
	commitRecorderChange(c, p.value, state, o, p.candidate, ChangeUseAnyway, &conflict, true)
}

// ConflictBanner renders the full-width inline confirmation alert when state.HasConflict() is true.
// Multi-column settings rows can set RecorderOptions.HideConflictBanner and place ConflictBanner
// as a row-level footer spanning both label and shortcut columns. Pass the recording
// value, BindingID and Scope. The recorder supplies the current conflict lookup.
// A nil state renders no banner.
func ConflictBanner(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	if state.HasConflict() {
		p := state.pending
		if o.Disabled || c.WindowHidden() || !p.owns(value, o) {
			state.Cancel()
		} else if p.window != c.Services() {
			// An independently built footer can observe a live lookup while the recorder is idle.
			p.refresh(c, state)
		}
	}
	if !state.HasConflict() {
		empty := ui.Box(c).Size(0, 0).AccessHidden(true)
		mount.Bind(c, empty, "mila-shortcut-conflict-banner", (*pendingConflict)(nil), nil)
		return empty
	}
	return renderConflictBanner(c, state, o)
}

func renderConflictBanner(c *ui.Context, state *RecorderState, o RecorderOptions) ui.Element {
	tok := theme.TokensOf(c)
	p := state.pending
	msg := conflictText(c, p.conflict)
	padY, padX := float32(8), float32(12)
	if o.Size == button.Small {
		padY, padX = 6, 10
	}
	banner := ui.Row(c).
		FillWidth().
		MaxWidthPercent(100).
		MinWidth(0).
		Wrap().
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(8).
		Padding(padY, padX).
		Radius(tok.Radius.Control).
		Background(tok.Status.Warning.Surface).
		Border(1, tok.Status.Warning.Border).
		Role(ui.RoleAlert)

	guard := overlay.WatchAnchor(c, banner, nil, func() { state.discard(p) })
	if guard == nil {
		mount.Bind(c, banner, "mila-shortcut-conflict-banner", (*pendingConflict)(nil), nil)
		return banner.Hidden(true)
	}
	mount.Bind(c, banner, "mila-shortcut-conflict-banner", p, state.discard)
	canAct := func() bool {
		if state.pending != p || !guard() {
			return false
		}
		if p.recorder != nil && p.window == c.Services() {
			owner := c.Resolve(*p.recorder)
			if !owner.Valid() || owner.IsDisabled() {
				state.Cancel()
				return false
			}
		}
		return true
	}
	if banner.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		state.cancelWithEscape(true)
	}

	type conflictActionsOwner struct {
		pending *pendingConflict
		gen     uint64
	}
	actionsOwner := ui.Local(banner, "mila-shortcut-conflict-actions-gen", func() conflictActionsOwner {
		return conflictActionsOwner{pending: p, gen: 1}
	})
	if actionsOwner.pending != p {
		actionsOwner.pending = p
		actionsOwner.gen++
	}
	actionsGen := actionsOwner.gen

	banner.Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).MaxWidthPercent(100).Gap(4).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, icons.TriangleAlert()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Status.Warning.Text).Shrink(0).AccessHidden(true)
				Keys(c, p.candidate, KeysOptions{Platform: o.Platform, Size: CapSmall})
			})
			ui.Text(c, msg).FontSize(tok.Typography.Caption).TextColor(tok.Status.Warning.Text).FillWidth().MinWidth(0)
		})
		actions := ui.Row(c.Key("shortcut-conflict-actions-" + strconv.FormatUint(actionsGen, 10))).Shrink(0).Wrap().AlignItems(ui.Center).Gap(theme.SpaceMicro)
		actions.Children(func() {
			c.Key("use-anyway")
			useLabel := i18n.Text(c, "shortcutUseAnyway", nil)
			button.Button(c, useLabel, button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				if canAct() {
					p.confirm(c, state, o)
				}
			})
			c.Key("cancel-conflict")
			keepLabel := i18n.Text(c, "shortcutKeepCurrent", nil)
			keep := button.Button(c, keepLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				if canAct() {
					state.Cancel()
					state.focusTrigger = true
				}
			})
			// When the focused actions are replaced, keep Escape within this alert.
			if banner.FocusWithin() && !actions.FocusWithin() {
				keep.Focus()
			}
		})
	})
	return banner
}

func resolveActiveConflicts(current Chord, o RecorderOptions) []Conflict {
	if current.IsZero() {
		return nil
	}
	if o.ActiveConflicts != nil {
		return o.ActiveConflicts
	}
	if o.ConflictFunc != nil {
		// Respect custom host conflict rules instead of contradicting them with Bindings.
		return nil
	}
	if o.BindingIndex != nil {
		return o.BindingIndex.Conflicts(current, o.BindingID, o.Scope)
	}
	if len(o.Bindings) == 0 {
		return nil
	}
	overlap := o.ScopesOverlap
	if overlap == nil {
		overlap = ScopesCollide
	}
	var out []Conflict
	for _, b := range o.Bindings {
		if o.BindingID != "" && b.ID == o.BindingID {
			continue
		}
		if b.Chord.IsZero() || !b.Chord.Equal(current) {
			continue
		}
		if overlap(o.Scope, b.Scope) {
			out = append(out, Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope})
		}
	}
	return out
}

func activeConflictsText(c *ui.Context, conflicts []Conflict) string {
	switch len(conflicts) {
	case 0:
		return ""
	case 1:
		return conflictText(c, conflicts[0])
	default:
		parts := make([]string, len(conflicts))
		for i, conf := range conflicts {
			action := strings.TrimSpace(conf.Label)
			if action == "" {
				action = conf.ID
			}
			scope := strings.TrimSpace(conf.Scope)
			if scope != "" && !isGlobalScope(scope) {
				parts[i] = action + " (" + scope + ")"
			} else {
				parts[i] = action
			}
		}
		return i18n.Text(c, "shortcutConflict", map[string]any{"action": strings.Join(parts, ", ")})
	}
}

func renderActiveConflictBadgeShell(c *ui.Context, tok theme.Tokens, small bool) ui.Element {
	size, iconSize := float32(22), float32(13)
	if small {
		size, iconSize = 20, 12
	}
	c.Key("active-conflict")
	badge := ui.Row(c).
		Size(size, size).
		Shrink(0).
		Radius(tok.Radius.Small).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Role(ui.RoleStatus)
	bg := tok.Surface.Inset
	border := tok.Border.Subtle
	ink := tok.Text.Muted
	if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
		border = tok.Border.Control
	}
	if badge.Hovered() {
		bg = tok.Surface.Hover
		ink = tok.Text.Secondary
	}
	badge.Background(bg).Border(theme.BorderWidthBase, border)
	badge.Children(func() {
		ui.Icon(c, icons.TriangleAlert()).Size(iconSize, iconSize).TextColor(ink).Shrink(0).AccessHidden(true)
	})
	return badge
}

func renderActiveConflictBadge(c *ui.Context, tok theme.Tokens, small bool, msg string) ui.Element {
	return renderActiveConflictBadgeShell(c, tok, small).Label(msg).Description(msg).Tooltip(msg)
}

func conflictText(c *ui.Context, conf Conflict) string {
	action := strings.TrimSpace(conf.Label)
	if action == "" {
		action = conf.ID
	}
	scope := strings.TrimSpace(conf.Scope)
	if scope != "" && !isGlobalScope(scope) {
		return i18n.Text(c, "shortcutConflictScope", map[string]any{"action": action, "scope": scope})
	}
	return i18n.Text(c, "shortcutConflict", map[string]any{"action": action})
}
