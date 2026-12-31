package shortcut

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ScopesCollide reports the default scope-overlap rule used when RecorderOptions.ScopesOverlap is nil.
// Scopes are trimmed and compared case-insensitively. Global scopes ("",
// "Always", "global", "*") overlap every scope.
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

type conflictLookup struct {
	bindingID     string
	scope         string
	conflictFunc  func(candidate Chord, selfID, selfScope string) *Conflict
	bindingIndex  func() *BindingIndex
	bindings      func() []Binding
	scopesOverlap func(scopeA, scopeB string) bool
}

func (l conflictLookup) resolve(candidate Chord) (shortcutcore.Conflict, bool) {
	cand := toCoreChord(candidate).Normalized()
	if cand.IsZero() {
		return shortcutcore.Conflict{}, false
	}
	if l.conflictFunc != nil {
		conf := l.conflictFunc(fromCoreChord(cand), l.bindingID, l.scope)
		if conf == nil {
			return shortcutcore.Conflict{}, false
		}
		return toCoreConflict(*conf), true
	}
	if l.bindingIndex != nil {
		idx := l.bindingIndex()
		if idx != nil && idx.core != nil {
			return idx.core.FirstConflict(cand, l.bindingID, l.scope)
		}
	}
	if l.bindings != nil {
		bs := l.bindings()
		for _, b := range bs {
			if conf, ok := shortcutcore.MatchBindingConflict(cand, l.bindingID, l.scope, toCoreBinding(b), l.scopesOverlap); ok {
				return conf, true
			}
		}
	}
	return shortcutcore.Conflict{}, false
}

type bannerRegistration struct {
	ctx *ui.Context
	el  ui.Element
}

// pendingConflictUI attaches UI-only owner context and host lookup callbacks to
// the active conflict generation held in RecorderState.core.
type pendingConflictUI struct {
	first                 shortcutcore.Conflict
	reset                 *shortcutcore.RowReset
	gen                   uint64
	confirmingGen         uint64
	value                 *ui.Signal[Chord]
	lookup                conflictLookup
	platform              Platform
	suppressRes           bool
	onChange              func(ChangeDetail)
	ownerCtx              *ui.Context
	ownerCtrl             *recorderController
	bannerRefs            int
	banners               []bannerRegistration
	replacingFocus        bool
	hadFocusBeforeReplace bool
}

func (p *pendingConflictUI) registerBanner(ctx *ui.Context, el ui.Element) {
	if p == nil || ctx == nil || !el.Valid() {
		return
	}
	p.banners = append(p.banners, bannerRegistration{ctx: ctx, el: el})
}

func (p *pendingConflictUI) unregisterBanner(ctx *ui.Context, el ui.Element) {
	if p == nil {
		return
	}
	for i := len(p.banners) - 1; i >= 0; i-- {
		if p.banners[i].ctx == ctx && p.banners[i].el == el {
			p.banners = append(p.banners[:i], p.banners[i+1:]...)
			return
		}
	}
}

func (s *RecorderState) hasActivePeerWindow(self *ui.Context) bool {
	if s == nil || s.pendingUI == nil {
		return false
	}
	pui := s.pendingUI
	if pui.ownerCtx != nil && pui.ownerCtx != self && pui.ownerCtx.WindowActive().Peek() && !pui.ownerCtx.WindowHidden().Peek() {
		return true
	}
	for _, b := range pui.banners {
		if b.ctx != nil && b.ctx != self && b.el.Valid() && b.ctx.WindowActive().Peek() && !b.ctx.WindowHidden().Peek() {
			return true
		}
	}
	return false
}

func (s *RecorderState) anyBannerFocusWithin(ctx *ui.Context) bool {
	if s == nil || s.pendingUI == nil || ctx == nil {
		return false
	}
	for _, b := range s.pendingUI.banners {
		if b.ctx == ctx && b.el.Valid() && ui.Untrack(b.el.FocusWithin) {
			return true
		}
	}
	return false
}

func (s *RecorderState) inConfirmationFlow(ctx *ui.Context) bool {
	if s == nil || s.pendingUI == nil || ctx == nil {
		return false
	}
	pui := s.pendingUI
	if pui.ownerCtrl != nil && pui.ownerCtx == ctx && pui.ownerCtrl.outer.Valid() && ui.Untrack(pui.ownerCtrl.outer.FocusWithin) {
		return true
	}
	return s.anyBannerFocusWithin(ctx)
}

// An untracked async read alone returns the zero value before loading.
// A suspended probe stops before setting ready.
func (l conflictLookup) resolveNow(candidate Chord) (conflict shortcutcore.Conflict, found, ready bool) {
	// Host conflict callbacks can write signals and must run outside a probe.
	if l.conflictFunc != nil {
		readers.Untrack(func() { conflict, found = l.resolve(candidate) })
		return conflict, found, true
	}
	pending := ui.Untrack(func() bool {
		return ui.IsPending(func() {
			conflict, found = l.resolve(candidate)
			ready = true
		})
	})
	return conflict, found, ready && !pending
}

// Read after earlier host posts and apply in the same turn so another post
// cannot change the binding between confirmation and delivery.
func (l conflictLookup) resolvePosted(c *ui.Context, candidate Chord, current func() bool, apply func(shortcutcore.Conflict, bool, bool)) {
	c.Post(func() {
		if !current() {
			return
		}
		conflict, found, ready := l.resolveNow(candidate)
		if !current() {
			return
		}
		apply(conflict, found, ready)
	})
}

func (st *recorderController) recordCandidate(candidate Chord) {
	state := st.mountedState
	if state == nil || !st.alive || st.duplicateMount {
		return
	}
	valSig := st.mountedValue
	previous := boundChord(valSig)
	lookup := st.snapshotLookup()
	if lookup.conflictFunc == nil && lookup.bindings == nil && lookup.bindingIndex == nil {
		st.commit(candidate, ChangeRecorded, nil, false)
		return
	}
	if !state.core.BeginCheck() {
		return
	}
	identity, rev := st.identityGen, state.generation
	valid := func() bool {
		focused := mount.FocusedEnabled(st.trigger, st.effDisabled)
		if state.generation != rev || !state.recordingPeek() {
			return false
		}
		if !st.alive || st.mountedState != state || st.identityGen != identity || !st.identityMatchesLive() ||
			!st.isInteractive() || previous != boundChord(valSig) || !focused {
			state.Cancel()
			return false
		}
		return true
	}
	lookup.resolvePosted(st.c, candidate, valid, func(conflict shortcutcore.Conflict, hasConflict, ready bool) {
		if !ready {
			state.core.EndCheck()
			return
		}
		if !hasConflict || previous == candidate {
			st.commit(candidate, ChangeRecorded, nil, false)
			return
		}
		st.showConflict(lookup, previous, candidate, conflict, nil)
	})
}

func (state *RecorderState) requestReset(reset shortcutcore.RowReset) {
	if state.mount == nil {
		return
	}
	st := state.mount.owner
	if st == nil || !st.alive || !st.isInteractive() || !st.identityMatchesLive() {
		return
	}
	candidate := readResetChord(st.o.ResetValue)
	lookup := st.snapshotLookup()
	lookup.scope = reset.Scope
	conflict, found, ready := lookup.resolveNow(candidate)
	if !ready {
		return
	}
	st.trigger.Focus()
	if !found {
		reset.Confirm(conflict, found)
		return
	}
	st.showConflict(lookup, boundChord(st.mountedValue), candidate, conflict, &reset)
}

func (st *recorderController) showConflict(lookup conflictLookup, previous, candidate Chord, conflict shortcutcore.Conflict, reset *shortcutcore.RowReset) {
	state := st.mountedState
	gen := state.core.EnterPendingConflict(st.boundID, st.boundScope, toCoreChord(previous), toCoreChord(candidate), conflict)
	state.pendingUI = &pendingConflictUI{
		first:       shortcutcore.PanelFor(state).First,
		reset:       reset,
		gen:         gen,
		value:       st.mountedValue,
		lookup:      lookup,
		platform:    st.o.Platform,
		suppressRes: st.o.SuppressReservedWarning,
		onChange:    st.o.OnChange,
		ownerCtx:    st.c,
		ownerCtrl:   st,
	}
	state.bump()
	st.c.Announce(state.pendingText(st.c, conflict))
}

func (s *RecorderState) hasPendingGen(gen uint64) bool {
	return s != nil && s.core.HasPendingGen(gen) && s.pendingUI != nil && s.pendingUI.gen == gen
}

func (s *RecorderState) ownsPending(value *ui.Signal[Chord], bindingID, scope string) bool {
	return s != nil && s.pendingUI != nil && s.pendingUI.value == value &&
		s.core.PendingMatches(bindingID, scope, toCoreChord(boundChord(value)))
}

func (s *RecorderState) discardPending(gen uint64) {
	if s != nil && s.core.DiscardPending(gen) {
		s.pendingUI = nil
		s.bump()
	}
}

func (s *RecorderState) applyPendingState(c *ui.Context, gen uint64, res shortcutcore.PendingResolution, next shortcutcore.PendingConflict) {
	switch res {
	case shortcutcore.PendingCanceled:
		s.pendingUI = nil
		s.bump()
	case shortcutcore.PendingReplaced:
		if s.pendingUI != nil && s.pendingUI.gen == gen {
			hadFocus := false
			for _, b := range s.pendingUI.banners {
				if b.el.Valid() && ui.Untrack(b.el.FocusWithin) {
					hadFocus = true
					break
				}
			}
			s.pendingUI.hadFocusBeforeReplace = hadFocus
			s.pendingUI.replacingFocus = hadFocus
			s.pendingUI.gen = next.Gen
			s.pendingUI.first = shortcutcore.PanelFor(s).First
		}
		s.bump()
		if c != nil {
			c.Announce(s.pendingText(c, next.Conflict))
		}
	}
}

func (s *RecorderState) refreshPending(c *ui.Context) {
	pending, ok := s.core.Pending()
	if !ok || s.pendingUI == nil || s.pendingUI.gen != pending.Gen {
		s.Cancel()
		return
	}
	gen := pending.Gen
	pui := s.pendingUI
	current, hasCurrent, ready := pui.lookup.resolveNow(fromCoreChord(pending.Candidate))
	if !ready {
		return
	}
	res, next := s.core.RefreshPending(gen, toCoreChord(boundChord(pui.value)), current, hasCurrent)
	s.applyPendingState(c, gen, res, next)
}

// A lookup may reenter the recorder. Apply its result only to the
// pending candidate that was sampled before the host callback.
type conflictSample struct {
	owner   *pendingConflictUI
	gen     uint64
	current shortcutcore.Conflict
	found   bool
}

func (s *RecorderState) sampleConflict(lookup conflictLookup) conflictSample {
	p, ok := s.core.Pending()
	if !ok || s.pendingUI == nil {
		return conflictSample{}
	}
	sample := conflictSample{owner: s.pendingUI, gen: p.Gen}
	if reset := sample.owner.reset; reset != nil && !reset.Valid() {
		return sample
	}
	if lookup.conflictFunc == nil {
		defer ignoreUnavailableBindings()
	}
	sample.current, sample.found = lookup.resolve(fromCoreChord(p.Candidate))
	return sample
}

func (s *RecorderState) applySample(c *ui.Context, sample conflictSample) {
	if s.pendingUI != sample.owner || !s.hasPendingGen(sample.gen) {
		return
	}
	res, next := s.core.RefreshPending(sample.gen, toCoreChord(boundChord(sample.owner.value)), sample.current, sample.found)
	s.applyPendingState(c, sample.gen, res, next)
}

func (s *RecorderState) finishPrompt(c *ui.Context) {
	pui := s.pendingUI
	if pui == nil || pui.ownerCtx != c {
		s.Cancel()
		return
	}
	s.cancelRestoreFocus()
	if pui.ownerCtrl != nil {
		pui.ownerCtrl.applyPendingFocus()
	}
}

func (s *RecorderState) confirmPending(c *ui.Context, gen uint64, fallbackOpts RecorderOptions, valid func(uint64) bool) {
	pending, ok := s.core.Pending()
	if !ok || pending.Gen != gen || s.pendingUI == nil || s.pendingUI.gen != gen {
		return
	}
	pui := s.pendingUI
	if pui.confirmingGen == gen {
		return
	}
	pui.confirmingGen = gen
	pui.lookup.resolvePosted(c, fromCoreChord(pending.Candidate), func() bool {
		if s.pendingUI != pui || !s.hasPendingGen(gen) {
			return false
		}
		if !valid(gen) {
			s.discardPending(gen)
			return false
		}
		return true
	}, func(current shortcutcore.Conflict, hasCurrent, ready bool) {
		if !ready {
			pui.confirmingGen = 0
			return
		}
		res, next := s.core.ConfirmPending(gen, toCoreChord(boundChord(pui.value)), current, hasCurrent)
		switch res {
		case shortcutcore.PendingCanceled, shortcutcore.PendingReplaced:
			s.applyPendingState(c, gen, res, next)
		case shortcutcore.PendingConfirmRecorded, shortcutcore.PendingConfirmUseAnyway:
			if pui.reset != nil {
				s.finishPrompt(c)
				pui.reset.Confirm(current, hasCurrent)
				return
			}
			plat := fallbackOpts.Platform
			if plat == PlatformAuto {
				plat = pui.platform
			}
			suppress := fallbackOpts.SuppressReservedWarning || pui.suppressRes
			onChange := fallbackOpts.OnChange
			if onChange == nil {
				onChange = pui.onChange
			}
			reason := ChangeRecorded
			var conflict *Conflict
			if res == shortcutcore.PendingConfirmUseAnyway {
				reason = ChangeUseAnyway
				conflict = new(fromCoreConflict(next.Conflict))
			}
			sameWindow := pui.ownerCtx == c
			commitRecorderChange(c, pui.value, s, pui.lookup.bindingID, pui.lookup.scope, plat, suppress, onChange, fromCoreChord(next.Candidate), reason, conflict, sameWindow, pui.ownerCtrl)
		}
	})
}

// ConflictBanner renders the full-width inline confirmation alert when state.HasConflict() is true.
// Multi-column settings rows can set RecorderOptions.HideConflictBanner and place ConflictBanner
// as a row-level footer spanning both label and shortcut columns. ConflictBanner consumes
// BindingID, Scope, Platform, Size, SuppressReservedWarning, and OnChange from o while the
// owning Recorder supplies the active conflict lookup. A nil state renders no banner.
func ConflictBanner(value *ui.Signal[Chord], state *RecorderState, o RecorderOptions) ui.Element {
	host := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(s.Percent(100)), s.MinWidth(0))
	if state == nil {
		return host
	}

	c := ui.Current()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	alive := true
	ui.OnCleanup(func() { alive = false })

	tokReader := paintutil.ObserveTheme(host)
	effDisabled := observeDisabled(host)
	disProbe := paintutil.DisabledProbe(host)

	isDisabledNow := func() bool {
		return paintutil.DisabledNow(host, disProbe)
	}
	liveIdentity := func() (id, scope string) {
		readers.Untrack(func() {
			id = prop.ReadText(o.BindingID)
			scope = prop.ReadText(o.Scope)
		})
		return id, scope
	}
	identityKey := func() actionSnapshot {
		id, scope := liveIdentity()
		return actionSnapshot{id: id, scope: scope, value: boundChord(value)}
	}
	pendingMatches := func() bool {
		id, scope := liveIdentity()
		return state.hasConflictPeek() && state.ownsPending(value, id, scope)
	}

	reconcile := func(sample conflictSample) {
		if !alive || !state.hasConflictPeek() {
			return
		}
		if isDisabledNow() || effDisabled.Peek() || winHidden.Peek() || !pendingMatches() {
			state.Cancel()
			return
		}
		if !winActive.Peek() && !state.hasActivePeerWindow(c) {
			state.Cancel()
			return
		}
		if state.pendingUI != nil && state.pendingUI.ownerCtx != c {
			state.applySample(c, sample)
		}
	}

	type conflictSnap struct {
		rev                 uint64
		val                 Chord
		id, scope           string
		dis, hidden, active bool
		sample              conflictSample
	}
	readers.WatchAny(func() any {
		rev := state.ensureRev().Get()
		var cur Chord
		if value != nil {
			cur = value.Get()
		}
		id := prop.ReadText(o.BindingID)
		scope := prop.ReadText(o.Scope)
		effDis := effDisabled.Get()
		winHid := winHidden.Get()
		winAct := winActive.Get()

		var sample conflictSample
		if pui := state.pendingUI; pui != nil && pui.ownerCtx != c {
			sample = state.sampleConflict(pui.lookup)
		}
		return conflictSnap{
			rev:    rev,
			val:    cur,
			id:     id,
			scope:  scope,
			dis:    effDis,
			hidden: winHid,
			active: winAct,
			sample: sample,
		}
	}, func(nextRaw, prevRaw any) {
		if !alive {
			return
		}
		reconcile(nextRaw.(conflictSnap).sample)
	})

	host.Children(func() {
		mount.KeyedString(func() string {
			if !state.HasConflict() {
				return ""
			}
			id := prop.ReadText(o.BindingID)
			return strconv.Itoa(len(id)) + ":" + id + prop.ReadText(o.Scope)
		}, func(k string) {
			if k == "" {
				return
			}
			renderConflictBanner(c, state, o, conflictBannerEnv{
				tokReader:     tokReader,
				isDisabledNow: isDisabledNow,
				identityKey:   identityKey,
				matchesLive:   func(st *RecorderState) bool { return st == state && pendingMatches() },
			})
		})
	})

	return host
}

type conflictBannerEnv struct {
	tokReader     ui.Reader[*theme.Tokens]
	isDisabledNow func() bool
	identityKey   func() actionSnapshot
	matchesLive   func(*RecorderState) bool
}

type pendingSnap struct {
	pending shortcutcore.PendingConflict
	ok      bool
}

func renderConflictBanner(c *ui.Context, state *RecorderState, o RecorderOptions, env conflictBannerEnv) {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	pendingMemo := ui.NewMemoFunc(func() *pendingSnap {
		state.track()
		p, ok := state.core.Pending()
		if !ok || state.pendingUI == nil || state.pendingUI.gen != p.Gen {
			return &pendingSnap{}
		}
		return &pendingSnap{pending: p, ok: true}
	}, func(a, b *pendingSnap) bool { return *a == *b })

	initSnap := pendingMemo.Peek()
	if !initSnap.ok {
		return
	}

	// Track mounted banner references per pendingUI so moving inline <-> footer
	// in the same frame preserves the conflict, while genuine unmount discards it.
	mountedPUI := state.pendingUI
	bannerAlive := true
	var banner ui.Element
	if mountedPUI != nil {
		mountedPUI.bannerRefs++
	}
	ui.OnCleanup(func() {
		bannerAlive = false
		pui := mountedPUI
		if pui != nil {
			pui.unregisterBanner(c, banner)
			pui.bannerRefs--
		}
		c.Post(func() {
			if state.pendingUI == pui && pui != nil && pui.bannerRefs <= 0 {
				state.discardPending(pui.gen)
			}
		})
	})

	padY, padX := float32(8), float32(12)
	if o.Size == button.Small {
		padY, padX = 6, 10
	}

	banner = ui.Row().
		Style(
			s.Width(s.Fill),
			s.MaxWidth(s.Percent(100)),
			s.MinWidth(0),
			s.Wrap(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(8),
			s.BorderWidth(theme.BorderWidthBase),
			s.Padding(padY, padX),
			paintutil.ControlRadius(env.tokReader),
			s.Background(func() s.Color { return env.tokReader.Get().Status.Warning.Surface }),
			s.BorderColor(func() s.Color { return env.tokReader.Get().Status.Warning.Border }),
		).
		Role(ui.RoleAlert)

	if mountedPUI != nil {
		mountedPUI.registerBanner(c, banner)
		if mountedPUI.ownerCtx == c {
			// Reveal the decision before visibility checks retire a clipped banner.
			banner.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	}

	bannerFocusInit := false
	ui.Watch(banner.FocusWithin, func(in, prev bool) {
		if !bannerAlive {
			return
		}
		if !bannerFocusInit {
			bannerFocusInit = true
			return
		}
		if prev && !in && state.hasConflictPeek() && state.pendingUI == mountedPUI && mountedPUI != nil && !mountedPUI.replacingFocus {
			if !state.inConfirmationFlow(c) {
				state.Cancel()
			}
		}
	})

	guard := overlay.WatchAnchor(banner, nil, func() {
		// A removed slot may be replaced this turn. The reference count above
		// handles final removal after the replacement has had a chance to mount.
		if p, ok := state.core.Pending(); ok && banner.Valid() {
			state.discardPending(p.Gen)
		}
	})

	banner.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if !state.hasConflictPeek() || (env.matchesLive != nil && !env.matchesLive(state)) {
			return false
		}
		if !ev.Repeat {
			pui := state.pendingUI
			if pui != nil && pui.ownerCtx == c {
				state.cancelWithEscape(true)
				if pui.ownerCtrl != nil {
					pui.ownerCtrl.applyPendingFocus()
				}
			} else {
				state.Cancel()
			}
		}
		return true
	})

	canActFor := func(gen uint64) bool {
		if !bannerAlive || state.pendingUI != mountedPUI || !state.hasPendingGen(gen) {
			return false
		}
		if env.matchesLive != nil && !env.matchesLive(state) {
			return false
		}
		if guard != nil && !guard() {
			return false
		}
		if (env.isDisabledNow != nil && env.isDisabledNow()) || winHidden.Peek() || (!winActive.Peek() && !state.hasActivePeerWindow(c)) {
			state.Cancel()
			return false
		}
		if pui := state.pendingUI; pui != nil && pui.ownerCtrl != nil {
			owner := pui.ownerCtrl
			if !owner.alive || owner.mountedState != state || !owner.identityMatchesLive() || !state.ownsPending(owner.mountedValue, owner.boundID, owner.boundScope) {
				state.Cancel()
				return false
			}
			if owner.isUnavailable() || !owner.outer.Valid() {
				state.Cancel()
				return false
			}
		}
		return true
	}

	genList := func() []string {
		snap := pendingMemo.Get()
		if !snap.ok {
			return nil
		}
		return []string{"shortcut-conflict-actions-" + strconv.FormatUint(snap.pending.Gen, 10)}
	}

	warningTextColor := func() s.Color { return env.tokReader.Get().Status.Warning.Text }

	banner.Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(180), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icons.TriangleAlert()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.TextColor(warningTextColor),
				).AccessHidden(true)
				mountKeyCaps(func() Chord {
					snap := pendingMemo.Get()
					if !snap.ok {
						return Chord{}
					}
					return fromCoreChord(snap.pending.Candidate)
				}, KeysOptions{
					Platform: o.Platform,
					Size:     CapSmall,
				}, false, env.tokReader).Style(s.NoShrink(false), s.MinWidth(0), s.Wrap(true), s.Grow(1), s.Basis(0))
			})
			ui.Text(func() string {
				snap := pendingMemo.Get()
				if !snap.ok {
					return ""
				}
				return state.pendingText(c, snap.pending.Conflict)
			}).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				paintutil.CaptionSize(env.tokReader),
				s.TextColor(warningTextColor),
			)
		})

		mount.ForStrings(genList, func(string) {
			gen := pendingMemo.Peek().pending.Gen
			hadBannerFocus := banner.Valid() && ui.Untrack(banner.FocusWithin)
			if !hadBannerFocus && mountedPUI != nil && mountedPUI.hadFocusBeforeReplace {
				hadBannerFocus = true
				mountedPUI.hadFocusBeforeReplace = false
			}
			actions := ui.Row().Style(s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
			var keepBtn ui.Element
			actions.Children(func() {
				keepBtn = button.Button(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutKeepCurrent", nil)
				}, button.Options{
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Small,
					},
				}).Key("cancel-conflict")
				keepBlocked := bindActionGuard(keepBtn, env.isDisabledNow, env.identityKey)
				keepBtn.OnClick(func() {
					if !keepBlocked() && canActFor(gen) {
						state.finishPrompt(c)
					}
				})

				useBtn := button.Button(func() string {
					key := "shortcutUseAnyway"
					if policy := shortcutcore.PanelFor(state); policy.Enabled {
						key = "shortcutShare"
						if policy.Transfer {
							key = "shortcutTransfer"
						}
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				}, button.Options{
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Small,
					},
				}).Key("use-anyway")
				useBlocked := bindActionGuard(useBtn, env.isDisabledNow, env.identityKey)
				useBtn.OnClick(func() {
					if !useBlocked() && canActFor(gen) {
						// An accessibility action can activate without first taking focus.
						hadFocus := ui.Untrack(useBtn.Focused)
						state.confirmPending(c, gen, o, func(gen uint64) bool {
							focused := mount.FocusedEnabled(useBtn, nil)
							return (!hadFocus || focused) && canActFor(gen)
						})
					}
				})
			})
			// When focused conflict actions are replaced by a newer conflict
			// generation, keep Escape focus inside the alert on Keep current.
			if hadBannerFocus && keepBtn.Valid() {
				if mountedPUI != nil {
					mountedPUI.replacingFocus = true
				}
				c.Post(func() {
					if keepBtn.Valid() && banner.Valid() && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
						keepBtn.Focus()
					}
					if mountedPUI != nil {
						mountedPUI.replacingFocus = false
					}
					if bannerAlive && state.hasConflictPeek() && state.pendingUI == mountedPUI && !state.inConfirmationFlow(c) {
						state.Cancel()
					}
				})
			} else if mountedPUI != nil && mountedPUI.replacingFocus {
				mountedPUI.replacingFocus = false
			}
		})
	})
}

func appendActiveConflicts(dst []shortcutcore.Conflict, current Chord, bindingID, scope string, o RecorderOptions) []shortcutcore.Conflict {
	cand := toCoreChord(current).Normalized()
	if cand.IsZero() {
		return dst
	}
	if o.ActiveConflicts != nil {
		for _, conf := range o.ActiveConflicts() {
			dst = append(dst, toCoreConflict(conf))
		}
		return dst
	}
	if o.ConflictFunc != nil {
		// Respect custom host conflict rules instead of contradicting them with Bindings.
		return dst
	}
	defer ignoreUnavailableBindings()
	if idx := readBindingIndexPtr(o.BindingIndex); idx != nil && idx.core != nil {
		return idx.core.AppendConflicts(dst, cand, bindingID, scope)
	}
	for _, b := range readBindingsSlice(o.Bindings) {
		if conf, ok := shortcutcore.MatchBindingConflict(cand, bindingID, scope, toCoreBinding(b), o.ScopesOverlap); ok {
			dst = append(dst, conf)
		}
	}
	return dst
}

func activeConflictsText(c *ui.Context, current Chord, bindingID, scope string, o RecorderOptions) string {
	var buf [4]shortcutcore.Conflict
	conflicts := appendActiveConflicts(buf[:0], current, bindingID, scope, o)
	switch len(conflicts) {
	case 0:
		return ""
	case 1:
		return conflictText(c, conflicts[0])
	default:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutConflict", map[string]any{"action": shortcutcore.JoinConflictLabels(conflicts)})
	}
}

func renderActiveConflictBadge(
	tokReader ui.Reader[*theme.Tokens],
	small bool,
	readMsg func() string,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	sz := float32(22)
	iconSize := float32(13)
	if small {
		sz = 20
		iconSize = 12
	}
	badge := ui.Row().Key("active-conflict").
		Style(
			s.NoShrink(true),
			s.Width(sz),
			s.Height(sz),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				tok := tokReader.Get()
				bg := tok.Surface.Inset
				if hoveredSig.Get() {
					bg = tok.Surface.Hover
				}
				return s.Of(
					s.Radius(tok.Radius.Small),
					s.Background(bg),
					s.BorderColor(tok.ControlInsetBorder()),
				)
			}),
		).
		Role(ui.RoleStatus).
		Label(readMsg).
		Tooltip(readMsg).
		OnHover(func(in bool) { hoveredSig.Set(in) })

	badge.Children(func() {
		ui.Icon(icons.TriangleAlert()).Style(
			s.NoShrink(true),
			s.Width(iconSize),
			s.Height(iconSize),
			s.TextColor(func() s.Color {
				tok := tokReader.Get()
				if hoveredSig.Get() {
					return tok.Text.Secondary
				}
				return tok.Text.Muted
			}),
		).AccessHidden(true)
	})
	return badge
}

func conflictText(c *ui.Context, conf shortcutcore.Conflict) string {
	action, scope := shortcutcore.ConflictLabel(conf)
	if scope != "" {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutConflictScope", map[string]any{"action": action, "scope": scope})
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutConflict", map[string]any{"action": action})
}

func (state *RecorderState) pendingText(c *ui.Context, conf shortcutcore.Conflict) string {
	policy := shortcutcore.PanelFor(state)
	if !policy.Enabled {
		return conflictText(c, conf)
	}
	key := "shortcutShare"
	if policy.Transfer {
		key = "shortcutTransfer"
	}
	switch {
	case strings.HasPrefix(conf.ID, `["`):
		key += "Many"
	case strings.TrimSpace(conf.Label) == "":
		key += "Unnamed"
	default:
		key += "Named"
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{"action": conf.Label})
}
