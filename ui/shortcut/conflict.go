package shortcut

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

type conflictLookup struct {
	bindingID     string
	scope         string
	conflictFunc  func(candidate Chord, selfID, selfScope string) *Conflict
	bindingIndex  func() *BindingIndex
	bindings      func() []Binding
	scopesOverlap func(scopeA, scopeB string) bool
}

func (l conflictLookup) resolve(candidate Chord, track bool) (shortcutcore.Conflict, bool) {
	cand := toCoreChord(candidate).Normalized()
	if cand.IsZero() {
		return shortcutcore.Conflict{}, false
	}
	if l.conflictFunc != nil {
		var conf *Conflict
		if track {
			conf = l.conflictFunc(fromCoreChord(cand), l.bindingID, l.scope)
		} else {
			conf = ui.Untrack(func() *Conflict {
				return l.conflictFunc(fromCoreChord(cand), l.bindingID, l.scope)
			})
		}
		if conf == nil {
			return shortcutcore.Conflict{}, false
		}
		return toCoreConflict(*conf), true
	}
	if l.bindingIndex != nil {
		var idx *BindingIndex
		if track {
			idx = l.bindingIndex()
		} else {
			idx = ui.Untrack(l.bindingIndex)
		}
		if idx != nil && idx.core != nil {
			return idx.core.FirstConflict(cand, l.bindingID, l.scope)
		}
	}
	if l.bindings != nil {
		var bs []Binding
		if track {
			bs = l.bindings()
		} else {
			bs = ui.Untrack(l.bindings)
		}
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
	gen                   uint64
	value                 *ui.Signal[Chord]
	lookup                conflictLookup
	platform              func() Platform
	suppressRes           func() bool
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

func (st *recorderController) recordCandidate(candidate Chord) {
	state := st.mountedState
	if state == nil || !st.alive || st.duplicateMount {
		return
	}
	valSig := st.mountedValue
	previous := boundChord(valSig)
	lookup := st.snapshotLookup()
	conflict, hasConflict := lookup.resolve(candidate, false)
	if !state.core.CanCompleteCapture() {
		return
	}
	if previous != boundChord(valSig) {
		state.Cancel()
		return
	}
	if !hasConflict || previous == candidate {
		st.commit(candidate, ChangeRecorded, nil, false)
		return
	}
	gen := state.core.EnterPendingConflict(lookup.bindingID, lookup.scope, toCoreChord(previous), toCoreChord(candidate), conflict)
	state.pendingUI = &pendingConflictUI{
		gen:         gen,
		value:       valSig,
		lookup:      lookup,
		platform:    st.readPlatform,
		suppressRes: st.readSuppressReserved,
		onChange:    st.o.OnChange,
		ownerCtx:    st.c,
		ownerCtrl:   st,
	}
	state.bump()
	st.c.Announce(conflictText(st.c, conflict))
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
		}
		s.bump()
		if c != nil {
			c.Announce(conflictText(c, next.Conflict))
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
	current, hasCurrent := pui.lookup.resolve(fromCoreChord(pending.Candidate), false)
	res, next := s.core.RefreshPending(gen, toCoreChord(boundChord(pui.value)), current, hasCurrent)
	s.applyPendingState(c, gen, res, next)
}

func (s *RecorderState) refreshPendingWith(c *ui.Context, current shortcutcore.Conflict, hasCurrent bool) {
	pending, ok := s.core.Pending()
	if !ok || s.pendingUI == nil || s.pendingUI.gen != pending.Gen {
		s.Cancel()
		return
	}
	gen := pending.Gen
	pui := s.pendingUI
	res, next := s.core.RefreshPending(gen, toCoreChord(boundChord(pui.value)), current, hasCurrent)
	s.applyPendingState(c, gen, res, next)
}

func (s *RecorderState) confirmPending(c *ui.Context, gen uint64, fallbackOpts RecorderOptions, readPlatform func() Platform, readSuppress func() bool) {
	pending, ok := s.core.Pending()
	if !ok || pending.Gen != gen || s.pendingUI == nil || s.pendingUI.gen != gen {
		return
	}
	pui := s.pendingUI
	current, hasCurrent := pui.lookup.resolve(fromCoreChord(pending.Candidate), false)
	res, next := s.core.ConfirmPending(gen, toCoreChord(boundChord(pui.value)), current, hasCurrent)
	switch res {
	case shortcutcore.PendingCanceled, shortcutcore.PendingReplaced:
		s.applyPendingState(c, gen, res, next)
	case shortcutcore.PendingConfirmRecorded:
		plat := PlatformAuto
		if readPlatform != nil {
			plat = ui.Untrack(readPlatform)
		} else if pui.platform != nil {
			plat = ui.Untrack(pui.platform)
		}
		suppress := false
		if readSuppress != nil {
			suppress = ui.Untrack(readSuppress)
		} else if pui.suppressRes != nil {
			suppress = ui.Untrack(pui.suppressRes)
		}
		onChange := fallbackOpts.OnChange
		if onChange == nil {
			onChange = pui.onChange
		}
		commitRecorderChange(c, pui.value, s, pui.lookup.bindingID, pui.lookup.scope, plat, suppress, onChange, fromCoreChord(next.Candidate), ChangeRecorded, nil, true)
		if pui.ownerCtrl != nil {
			pui.ownerCtrl.applyPendingFocus()
		}
	case shortcutcore.PendingConfirmUseAnyway:
		plat := PlatformAuto
		if readPlatform != nil {
			plat = ui.Untrack(readPlatform)
		} else if pui.platform != nil {
			plat = ui.Untrack(pui.platform)
		}
		suppress := false
		if readSuppress != nil {
			suppress = ui.Untrack(readSuppress)
		} else if pui.suppressRes != nil {
			suppress = ui.Untrack(pui.suppressRes)
		}
		onChange := fallbackOpts.OnChange
		if onChange == nil {
			onChange = pui.onChange
		}
		conf := fromCoreConflict(next.Conflict)
		commitRecorderChange(c, pui.value, s, pui.lookup.bindingID, pui.lookup.scope, plat, suppress, onChange, fromCoreChord(next.Candidate), ChangeUseAnyway, &conf, true)
		if pui.ownerCtrl != nil {
			pui.ownerCtrl.applyPendingFocus()
		}
	}
}

// ConflictBanner renders the full-width inline confirmation alert when state.HasConflict() is true.
// Multi-column settings rows can set RecorderOptions.HideConflictBanner and place ConflictBanner
// as a row-level footer spanning both label and shortcut columns. Pass the recording
// value, BindingID and Scope. The recorder supplies the current conflict lookup.
// A nil state renders no banner.
func ConflictBanner(value *ui.Signal[Chord], state *RecorderState, o RecorderOptions) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	readVal := func() *ui.Signal[Chord] {
		if o.ValueFunc != nil {
			return o.ValueFunc()
		}
		return value
	}
	readState := func() *RecorderState {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return state
	}
	readID := func() string {
		if o.BindingIDFunc != nil {
			return o.BindingIDFunc()
		}
		return o.BindingID
	}
	readScope := func() string {
		if o.ScopeFunc != nil {
			return o.ScopeFunc()
		}
		return o.Scope
	}
	readPlatform := func() Platform {
		if o.PlatformFunc != nil {
			return o.PlatformFunc()
		}
		return o.Platform
	}
	readSize := func() theme.ControlSize {
		if o.SizeFunc != nil {
			return o.SizeFunc()
		}
		return o.Size
	}
	readOwnDis := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readSuppress := func() bool {
		if o.SuppressReservedWarningFunc != nil {
			return o.SuppressReservedWarningFunc()
		}
		return o.SuppressReservedWarning
	}
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	host := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(s.Percent(100)), s.MinWidth(0))
	alive := true

	var reconcile func()
	probe := attachDisabledProbe(host, false, func(disabled bool) bool {
		if !disabled {
			return false
		}
		st := ui.Untrack(readState)
		return st != nil && st.hasConflictPeek()
	}, func(disabled bool, changed bool) {
		if !alive || !changed {
			return
		}
		if disabled && reconcile != nil {
			reconcile()
		}
	})
	tokReader := probe.Tokens()

	ui.OnCleanup(func() { alive = false })

	reconcile = func() {
		if !alive {
			return
		}
		st := ui.Untrack(readState)
		if st == nil || !st.hasConflictPeek() {
			return
		}
		valSig := ui.Untrack(readVal)
		id := ui.Untrack(readID)
		scope := ui.Untrack(readScope)
		dis := ui.Untrack(readOwnDis) || probe.Peek()
		if dis || winHidden.Peek() || !st.ownsPending(valSig, id, scope) {
			st.Cancel()
			return
		}
		if !winActive.Peek() && !st.hasActivePeerWindow(c) {
			st.Cancel()
			return
		}
		if st.pendingUI != nil && st.pendingUI.ownerCtx != c {
			st.refreshPending(c)
		}
	}

	type bannerWatchSnap struct {
		st         *RecorderState
		rev        uint64
		valSig     *ui.Signal[Chord]
		val        Chord
		id         string
		scope      string
		ownDis     bool
		winHidden  bool
		winActive  bool
		hasCurrent bool
		current    shortcutcore.Conflict
	}
	watchInit := false
	ui.Watch(func() bannerWatchSnap {
		st := readState()
		var rev uint64
		var curConf shortcutcore.Conflict
		var hasConf bool
		if st != nil {
			rev = st.ensureRev().Get()
			if p, ok := st.core.Pending(); ok && st.pendingUI != nil && st.pendingUI.ownerCtx != c {
				curConf, hasConf = st.pendingUI.lookup.resolve(fromCoreChord(p.Candidate), true)
			}
		}
		vs := readVal()
		var cur Chord
		if vs != nil {
			cur = vs.Get()
		}
		return bannerWatchSnap{
			st:         st,
			rev:        rev,
			valSig:     vs,
			val:        cur,
			id:         readID(),
			scope:      readScope(),
			ownDis:     readOwnDis(),
			winHidden:  winHidden.Get(),
			winActive:  winActive.Get(),
			hasCurrent: hasConf,
			current:    curConf,
		}
	}, func(next, _ bannerWatchSnap) {
		if !alive {
			return
		}
		if !watchInit {
			watchInit = true
			if next.st != nil && next.st.hasConflictPeek() {
				reconcile()
			}
			return
		}
		reconcile()
		if next.st != nil && next.st.hasConflictPeek() && next.st.pendingUI != nil && next.st.pendingUI.ownerCtx != c {
			next.st.refreshPendingWith(c, next.current, next.hasCurrent)
		}
	})

	type conflictBannerKey struct {
		show  bool
		state *RecorderState
		value *ui.Signal[Chord]
		id    string
		scope string
	}

	// Mount key includes live state and binding identity so swapping between
	// two states that both hold pending conflicts remounts the banner cleanly.
	host.Children(func() {
		ui.DynamicOn(func() conflictBannerKey {
			st := readState()
			if st == nil || !st.HasConflict() {
				return conflictBannerKey{}
			}
			return conflictBannerKey{
				show:  true,
				state: st,
				value: readVal(),
				id:    readID(),
				scope: readScope(),
			}
		}, func(k conflictBannerKey) {
			if !k.show || k.state == nil {
				return
			}
			renderConflictBanner(c, k.state, o, conflictBannerReaders{
				tokReader:    tokReader,
				probe:        probe,
				readOwnDis:   readOwnDis,
				readPlatform: readPlatform,
				readSize:     readSize,
				readSuppress: readSuppress,
				reduced:      reduced,
				matchesLive: func(st *RecorderState) bool {
					if ui.Untrack(readState) != st {
						return false
					}
					return st.ownsPending(ui.Untrack(readVal), ui.Untrack(readID), ui.Untrack(readScope))
				},
			})
		})
	})

	return host
}

type conflictBannerReaders struct {
	tokReader    ui.Reader[*theme.Tokens]
	probe        *disabledProbe
	readOwnDis   func() bool
	readPlatform func() Platform
	readSize     func() theme.ControlSize
	readSuppress func() bool
	reduced      ui.Reader[bool]
	matchesLive  func(*RecorderState) bool
}

type pendingSnap struct {
	pending shortcutcore.PendingConflict
	ok      bool
}

func renderConflictBanner(c *ui.Context, state *RecorderState, o RecorderOptions, r conflictBannerReaders) {
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	pendingMemo := ui.NewMemo(func() pendingSnap {
		state.track()
		p, ok := state.core.Pending()
		if !ok || state.pendingUI == nil || state.pendingUI.gen != p.Gen {
			return pendingSnap{}
		}
		return pendingSnap{pending: p, ok: true}
	})

	initSnap := pendingMemo.Peek()
	if !initSnap.ok {
		return
	}
	initPending := initSnap.pending

	// Track mounted banner references per pendingUI so moving inline <-> footer
	// in the same frame preserves the conflict, while genuine unmount discards it.
	mountedPUI := state.pendingUI
	mountedGen := initPending.Gen
	bannerAlive := true
	var banner ui.Element
	if mountedPUI != nil {
		mountedPUI.bannerRefs++
	}
	ui.OnCleanup(func() {
		bannerAlive = false
		pui := mountedPUI
		gen := mountedGen
		if pui != nil {
			pui.unregisterBanner(c, banner)
			pui.bannerRefs--
		}
		c.Post(func() {
			if state.pendingUI == pui && pui != nil && pui.bannerRefs <= 0 {
				state.discardPending(gen)
			}
		})
	})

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
			s.Dynamic(func() s.Attr {
				tok := r.tokReader.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				padY, padX := float32(8), float32(12)
				if r.readSize() == button.Small {
					padY, padX = 6, 10
				}
				return s.Of(
					s.Padding(padY, padX),
					s.Radius(tok.Radius.Control),
					s.Background(tok.Status.Warning.Surface),
					s.BorderColor(tok.Status.Warning.Border),
				)
			}),
		).
		Role(ui.RoleAlert)

	if mountedPUI != nil {
		mountedPUI.registerBanner(c, banner)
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
		if p, ok := state.core.Pending(); ok {
			state.discardPending(p.Gen)
		}
	})

	banner.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if !state.hasConflictPeek() || (r.matchesLive != nil && !r.matchesLive(state)) {
			return false
		}
		if !ev.Repeat {
			pui := state.pendingUI
			state.cancelWithEscape(true)
			if pui != nil && pui.ownerCtrl != nil {
				pui.ownerCtrl.applyPendingFocus()
			}
		}
		return true
	})

	canActFor := func(gen uint64, releaseBlocked func() bool) bool {
		if releaseBlocked != nil && releaseBlocked() {
			return false
		}
		if r.matchesLive != nil && !r.matchesLive(state) {
			return false
		}
		if !state.hasPendingGen(gen) || (guard != nil && !guard()) {
			return false
		}
		if ui.Untrack(r.readOwnDis) || r.probe.Peek() || winHidden.Peek() || (!winActive.Peek() && !state.hasActivePeerWindow(c)) {
			state.Cancel()
			return false
		}
		if pui := state.pendingUI; pui != nil && pui.ownerCtrl != nil {
			owner := pui.ownerCtrl
			if !owner.alive || !owner.bindingMatchesLive() {
				state.Cancel()
				return false
			}
			if pui.ownerCtx == c && (owner.isUnavailable() || !owner.outer.Valid()) {
				state.Cancel()
				return false
			}
		}
		return true
	}

	genList := ui.NewMemoFunc(func() []uint64 {
		snap := pendingMemo.Get()
		if !snap.ok {
			return nil
		}
		return []uint64{snap.pending.Gen}
	}, slices.Equal)

	banner.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(180), s.MaxWidth(s.Percent(100)), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icons.TriangleAlert()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := r.tokReader.Get()
						if tok == nil {
							tok = theme.TokensPtrFor(nil)
						}
						return s.TextColor(tok.Status.Warning.Text)
					}),
				).AccessHidden(true)
				renderKeys(func() Chord {
					snap := pendingMemo.Get()
					if !snap.ok {
						return Chord{}
					}
					return fromCoreChord(snap.pending.Candidate)
				}, KeysOptions{
					PlatformFunc: r.readPlatform,
					Size:         CapSmall,
				}, false, r.tokReader)
			})
			ui.Text(func() string {
				snap := pendingMemo.Get()
				if !snap.ok {
					return ""
				}
				return conflictText(c, snap.pending.Conflict)
			}).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := r.tokReader.Get()
					if tok == nil {
						tok = theme.TokensPtrFor(nil)
					}
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Warning.Text),
					)
				}),
			)
		})

		ui.For(genList, func(gen uint64) string {
			return "shortcut-conflict-actions-" + strconv.FormatUint(gen, 10)
		}, func(gen uint64) {
			hadBannerFocus := banner.Valid() && ui.Untrack(banner.FocusWithin)
			if !hadBannerFocus && mountedPUI != nil && mountedPUI.hadFocusBeforeReplace {
				hadBannerFocus = true
				mountedPUI.hadFocusBeforeReplace = false
			}
			actions := ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceMicro))
			var keepBtn ui.Element
			actions.Children(func() {
				useBtn := button.Button(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutUseAnyway", nil)
				}, button.Options{
					Style: button.Style{
						Variant:          button.Neutral,
						Size:             button.Small,
						ReduceMotionFunc: r.reduced.Get,
					},
				}).Key("use-anyway")
				useBlocked := attachSelfReleaseGuard(useBtn, r.probe)
				useBtn.OnClick(func() {
					if canActFor(gen, useBlocked) {
						state.confirmPending(c, gen, o, r.readPlatform, r.readSuppress)
					}
				})

				keepBtn = button.Button(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutKeepCurrent", nil)
				}, button.Options{
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						ReduceMotionFunc: r.reduced.Get,
					},
				}).Key("cancel-conflict")
				keepBlocked := attachSelfReleaseGuard(keepBtn, r.probe)
				keepBtn.OnClick(func() {
					if canActFor(gen, keepBlocked) {
						pui := state.pendingUI
						state.cancelRestoreFocus()
						if pui != nil && pui.ownerCtrl != nil {
							pui.ownerCtrl.applyPendingFocus()
						}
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
					if keepBtn.Valid() && banner.Valid() && !ui.Untrack(actions.FocusWithin) {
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

func appendActiveConflicts(dst []shortcutcore.Conflict, current Chord, bindingID, scope string, o RecorderOptions, activeConflicts []Conflict, idx *BindingIndex, bindings []Binding) []shortcutcore.Conflict {
	cand := toCoreChord(current).Normalized()
	if cand.IsZero() {
		return dst
	}
	if activeConflicts != nil {
		for _, conf := range activeConflicts {
			dst = append(dst, toCoreConflict(conf))
		}
		return dst
	}
	if o.ConflictFunc != nil {
		// Respect custom host conflict rules instead of contradicting them with Bindings.
		return dst
	}
	if idx != nil && idx.core != nil {
		return idx.core.AppendConflicts(dst, cand, bindingID, scope)
	}
	for _, b := range bindings {
		if conf, ok := shortcutcore.MatchBindingConflict(cand, bindingID, scope, toCoreBinding(b), o.ScopesOverlap); ok {
			dst = append(dst, conf)
		}
	}
	return dst
}

func activeConflictsText(c *ui.Context, current Chord, bindingID, scope string, o RecorderOptions, activeConflicts []Conflict, idx *BindingIndex, bindings []Binding) string {
	var buf [4]shortcutcore.Conflict
	conflicts := appendActiveConflicts(buf[:0], current, bindingID, scope, o, activeConflicts, idx, bindings)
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
	readSmall func() bool,
	readMsg func() string,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	badge := ui.Row().Key("active-conflict").
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.BorderWidth(theme.BorderWidthBase),
			s.Dynamic(func() s.Attr {
				tok := tokReader.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				sz := float32(22)
				if readSmall() {
					sz = 20
				}
				bg := tok.Surface.Inset
				border := tok.ControlInsetBorder()
				if hoveredSig.Get() {
					bg = tok.Surface.Hover
				}
				return s.Of(
					s.Width(sz),
					s.Height(sz),
					s.Radius(tok.Radius.Small),
					s.Background(bg),
					s.BorderColor(border),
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
			s.Dynamic(func() s.Attr {
				tok := tokReader.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				iconSize := float32(13)
				if readSmall() {
					iconSize = 12
				}
				ink := tok.Text.Muted
				if hoveredSig.Get() {
					ink = tok.Text.Secondary
				}
				return s.Of(
					s.Width(iconSize),
					s.Height(iconSize),
					s.TextColor(ink),
				)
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
