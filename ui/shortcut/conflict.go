package shortcut

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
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
	return shortcutcore.ScopesCollide(scopeA, scopeB)
}

func toCoreBinding(b Binding) shortcutcore.Binding {
	return shortcutcore.Binding{
		ID:    b.ID,
		Label: b.Label,
		Scope: b.Scope,
		Chord: toCoreChord(b.Chord),
	}
}

func toCoreConflict(c Conflict) shortcutcore.Conflict {
	return shortcutcore.Conflict{ID: c.ID, Label: c.Label, Scope: c.Scope}
}

func fromCoreConflict(c shortcutcore.Conflict) Conflict {
	return Conflict{ID: c.ID, Label: c.Label, Scope: c.Scope}
}

// BindingIndex pre-indexes a binding snapshot by normalized chord so lists of
// recorders can check pending and persistent conflicts without scanning every
// binding on each row.
type BindingIndex struct {
	core *shortcutcore.BindingIndex
}

// IndexBindings builds a read-only BindingIndex over bindings using scopesOverlap.
// When scopesOverlap is nil, ScopesCollide is used.
func IndexBindings(bindings []Binding, scopesOverlap func(scopeA, scopeB string) bool) *BindingIndex {
	return &BindingIndex{
		core: shortcutcore.IndexBindingsFunc(len(bindings), func(i int) shortcutcore.Binding {
			return toCoreBinding(bindings[i])
		}, scopesOverlap),
	}
}

// FirstConflict returns the first overlapping binding in idx for chord, or nil.
func (idx *BindingIndex) FirstConflict(chord Chord, selfID, selfScope string) *Conflict {
	if idx == nil || idx.core == nil {
		return nil
	}
	conf, ok := idx.core.FirstConflict(toCoreChord(chord), selfID, selfScope)
	if !ok {
		return nil
	}
	out := fromCoreConflict(conf)
	return &out
}

// Conflicts returns all overlapping bindings in idx for chord in snapshot order.
func (idx *BindingIndex) Conflicts(chord Chord, selfID, selfScope string) []Conflict {
	if idx == nil || idx.core == nil {
		return nil
	}
	var buf [4]shortcutcore.Conflict
	matches := idx.core.AppendConflicts(buf[:0], toCoreChord(chord), selfID, selfScope)
	if len(matches) == 0 {
		return nil
	}
	out := make([]Conflict, len(matches))
	for i, m := range matches {
		out[i] = fromCoreConflict(m)
	}
	return out
}

func resolveConflict(candidate Chord, o RecorderOptions) (shortcutcore.Conflict, bool) {
	cand := toCoreChord(candidate).Normalized()
	if cand.IsZero() {
		return shortcutcore.Conflict{}, false
	}
	if o.ConflictFunc != nil {
		conf := o.ConflictFunc(fromCoreChord(cand), o.BindingID, o.Scope)
		if conf == nil {
			return shortcutcore.Conflict{}, false
		}
		return toCoreConflict(*conf), true
	}
	if o.BindingIndex != nil && o.BindingIndex.core != nil {
		return o.BindingIndex.core.FirstConflict(cand, o.BindingID, o.Scope)
	}
	for _, b := range o.Bindings {
		if conf, ok := shortcutcore.MatchBindingConflict(cand, o.BindingID, o.Scope, toCoreBinding(b), o.ScopesOverlap); ok {
			return conf, true
		}
	}
	return shortcutcore.Conflict{}, false
}

// pendingConflictUI attaches UI-only handles and host lookup options to the
// active conflict generation held in RecorderState.core.
type pendingConflictUI struct {
	gen      uint64
	value    *Chord
	options  RecorderOptions
	window   ui.Services
	recorder *ui.Handle
}

type pendingConflictOwner struct {
	state *RecorderState
	gen   uint64
}

func discardPendingOwner(owner pendingConflictOwner) {
	if owner.state != nil {
		owner.state.discardPending(owner.gen)
	}
}

func (s *RecorderState) recordCandidate(c *ui.Context, value *Chord, o RecorderOptions, candidate Chord) {
	previous := boundChord(value)
	conflict, hasConflict := resolveConflict(candidate, o)
	if !s.core.CanCompleteCapture() {
		return
	}
	if previous != boundChord(value) {
		s.Cancel()
		return
	}
	if !hasConflict || previous == candidate {
		commitRecorderChange(c, value, s, o, candidate, ChangeRecorded, nil, false)
		return
	}
	gen := s.core.EnterPendingConflict(o.BindingID, o.Scope, toCoreChord(previous), toCoreChord(candidate), conflict)
	s.pendingUI = &pendingConflictUI{
		gen:     gen,
		value:   value,
		options: o,
		window:  c.Services(),
	}
	c.Announce(conflictText(c, conflict))
}

func (s *RecorderState) hasPendingGen(gen uint64) bool {
	return s != nil && s.core.HasPendingGen(gen) && s.pendingUI != nil && s.pendingUI.gen == gen
}

func (s *RecorderState) ownsPending(value *Chord, o RecorderOptions) bool {
	return s != nil && s.pendingUI != nil && s.pendingUI.value == value &&
		s.core.PendingMatches(o.BindingID, o.Scope, toCoreChord(boundChord(value)))
}

func (s *RecorderState) discardPending(gen uint64) {
	if s != nil && s.core.DiscardPending(gen) {
		s.pendingUI = nil
	}
}

// A footer can stay enabled and mounted when its recorder leaves the view.
// The layout watch also observes a Disabled call applied after Recorder returns.
func (s *RecorderState) bindPendingRecorder(c *ui.Context, outer ui.Element) {
	if !overlay.WatchAnchorLayout(c, outer, outer, nil) {
		s.Cancel()
		return
	}
	if s.pendingUI != nil {
		s.pendingUI.recorder = handlepool.Local(c, outer, "mila-shortcut-conflict-owner")
		outer.Bind(s.pendingUI.recorder)
	}
}

func (s *RecorderState) applyPendingState(c *ui.Context, gen uint64, res shortcutcore.PendingResolution, next shortcutcore.PendingConflict) {
	switch res {
	case shortcutcore.PendingCanceled:
		s.pendingUI = nil
	case shortcutcore.PendingReplaced:
		if s.pendingUI != nil && s.pendingUI.gen == gen {
			s.pendingUI.gen = next.Gen
		}
		c.Announce(conflictText(c, next.Conflict))
	}
}

func (s *RecorderState) refreshPending(c *ui.Context) {
	pending, ok := s.core.Pending()
	if !ok || s.pendingUI == nil || s.pendingUI.gen != pending.Gen {
		s.Cancel()
		return
	}
	gen := pending.Gen
	valPtr, lookupOpts := s.pendingUI.value, s.pendingUI.options
	current, hasCurrent := resolveConflict(fromCoreChord(pending.Candidate), lookupOpts)
	res, next := s.core.RefreshPending(gen, toCoreChord(boundChord(valPtr)), current, hasCurrent)
	s.applyPendingState(c, gen, res, next)
}

func (s *RecorderState) confirmPending(c *ui.Context, gen uint64, o RecorderOptions) {
	pending, ok := s.core.Pending()
	if !ok || pending.Gen != gen || s.pendingUI == nil || s.pendingUI.gen != gen {
		return
	}
	valPtr, lookupOpts := s.pendingUI.value, s.pendingUI.options
	current, hasCurrent := resolveConflict(fromCoreChord(pending.Candidate), lookupOpts)
	res, next := s.core.ConfirmPending(gen, toCoreChord(boundChord(valPtr)), current, hasCurrent)
	switch res {
	case shortcutcore.PendingCanceled, shortcutcore.PendingReplaced:
		s.applyPendingState(c, gen, res, next)
	case shortcutcore.PendingConfirmRecorded:
		commitRecorderChange(c, valPtr, s, o, fromCoreChord(next.Candidate), ChangeRecorded, nil, true)
	case shortcutcore.PendingConfirmUseAnyway:
		conf := fromCoreConflict(next.Conflict)
		commitRecorderChange(c, valPtr, s, o, fromCoreChord(next.Candidate), ChangeUseAnyway, &conf, true)
	}
}

// ConflictBanner renders the full-width inline confirmation alert when state.HasConflict() is true.
// Multi-column settings rows can set RecorderOptions.HideConflictBanner and place ConflictBanner
// as a row-level footer spanning both label and shortcut columns. Pass the recording
// value, BindingID and Scope. The recorder supplies the current conflict lookup.
// A nil state renders no banner.
func ConflictBanner(c *ui.Context, value *Chord, state *RecorderState, o RecorderOptions) ui.Element {
	if state.HasConflict() {
		if o.Disabled || c.WindowHidden() || !state.ownsPending(value, o) {
			state.Cancel()
		} else if state.pendingUI != nil && state.pendingUI.window != c.Services() {
			// An independently built footer can observe a live lookup while the recorder is idle.
			state.refreshPending(c)
		}
	}
	if !state.HasConflict() {
		empty := ui.Box(c).Size(0, 0).AccessHidden(true)
		mount.Bind(c, empty, "mila-shortcut-conflict-banner", pendingConflictOwner{}, nil)
		return empty
	}
	return renderConflictBanner(c, state, o)
}

func renderConflictBanner(c *ui.Context, state *RecorderState, o RecorderOptions) ui.Element {
	pending, ok := state.core.Pending()
	if !ok || state.pendingUI == nil || state.pendingUI.gen != pending.Gen {
		empty := ui.Box(c).Size(0, 0).AccessHidden(true)
		mount.Bind(c, empty, "mila-shortcut-conflict-banner", pendingConflictOwner{}, nil)
		return empty
	}
	tok := theme.TokensOf(c)
	gen := pending.Gen
	owner := pendingConflictOwner{state: state, gen: gen}
	msg := conflictText(c, pending.Conflict)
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

	guard := overlay.WatchAnchor(c, banner, nil, func() { state.discardPending(gen) })
	if guard == nil {
		mount.Bind(c, banner, "mila-shortcut-conflict-banner", pendingConflictOwner{}, nil)
		return banner.Hidden(true)
	}
	mount.Bind(c, banner, "mila-shortcut-conflict-banner", owner, discardPendingOwner)
	canAct := func() bool {
		if !state.hasPendingGen(gen) || !guard() {
			return false
		}
		if banner.IsDisabled() || c.WindowHidden() {
			state.Cancel()
			return false
		}
		if pui := state.pendingUI; pui != nil && pui.recorder != nil && pui.window == c.Services() {
			ownerEl := c.Resolve(*pui.recorder)
			if !ownerEl.Valid() || ownerEl.IsDisabled() {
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
		owner pendingConflictOwner
		gen   uint64
	}
	actionsOwner := ui.Local(banner, "mila-shortcut-conflict-actions-gen", func() conflictActionsOwner {
		return conflictActionsOwner{owner: owner, gen: 1}
	})
	if actionsOwner.owner != owner {
		actionsOwner.owner = owner
		actionsOwner.gen++
	}
	actionsGen := actionsOwner.gen

	banner.Children(func() {
		ui.Column(c).Grow(1).MinWidth(180).MaxWidthPercent(100).Gap(4).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, icons.TriangleAlert()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Status.Warning.Text).Shrink(0).AccessHidden(true)
				Keys(c, fromCoreChord(pending.Candidate), KeysOptions{Platform: o.Platform, Size: CapSmall})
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
					state.confirmPending(c, gen, o)
				}
			})
			c.Key("cancel-conflict")
			keepLabel := i18n.Text(c, "shortcutKeepCurrent", nil)
			keep := button.Button(c, keepLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion},
			}).OnClick(func() {
				if canAct() {
					state.cancelRestoreFocus()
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

func appendActiveConflicts(dst []shortcutcore.Conflict, current Chord, o RecorderOptions) []shortcutcore.Conflict {
	cand := toCoreChord(current).Normalized()
	if cand.IsZero() {
		return dst
	}
	if o.ActiveConflicts != nil {
		for _, conf := range o.ActiveConflicts {
			dst = append(dst, toCoreConflict(conf))
		}
		return dst
	}
	if o.ConflictFunc != nil {
		// Respect custom host conflict rules instead of contradicting them with Bindings.
		return dst
	}
	if o.BindingIndex != nil && o.BindingIndex.core != nil {
		return o.BindingIndex.core.AppendConflicts(dst, cand, o.BindingID, o.Scope)
	}
	for _, b := range o.Bindings {
		if conf, ok := shortcutcore.MatchBindingConflict(cand, o.BindingID, o.Scope, toCoreBinding(b), o.ScopesOverlap); ok {
			dst = append(dst, conf)
		}
	}
	return dst
}

func activeConflictsText(c *ui.Context, current Chord, o RecorderOptions) string {
	var buf [4]shortcutcore.Conflict
	conflicts := appendActiveConflicts(buf[:0], current, o)
	switch len(conflicts) {
	case 0:
		return ""
	case 1:
		return conflictText(c, conflicts[0])
	default:
		return i18n.Text(c, "shortcutConflict", map[string]any{"action": shortcutcore.JoinConflictLabels(conflicts)})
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
	border := tok.ControlInsetBorder()
	ink := tok.Text.Muted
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

func conflictText(c *ui.Context, conf shortcutcore.Conflict) string {
	action, scope := shortcutcore.ConflictLabel(conf)
	if scope != "" {
		return i18n.Text(c, "shortcutConflictScope", map[string]any{"action": action, "scope": scope})
	}
	return i18n.Text(c, "shortcutConflict", map[string]any{"action": action})
}
