package theme

import (
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type probeReadState struct {
	parent     *probeReadState
	consume    func(*ui.Signal[uint64], uint64) bool
	onHint     func(*windowScope, *Tokens)
	hitSig     *ui.Signal[uint64]
	probeEpoch uint64
}

var (
	// UI-thread only state coordinating synthetic cycle probes with live
	// window watches without mutating native themes or scanning unrelated readers.
	probeEpoch           uint64
	activeProbeRead      *probeReadState
	probeBypassedCurrent bool
)

// Guard the call into a host reader, which may itself delegate to TokensOf.
// The initial Peek rejects an indirect cycle before replacing the old source.
// A delegate that starts looping later falls back to the native palette.
func (sc *windowScope) sample(src ui.Reader[*Tokens], track bool) (*Tokens, bool) {
	return sc.sampleObserved(src, track, nil)
}

func (sc *windowScope) sampleObserved(src ui.Reader[*Tokens], track bool, observed *bool) (*Tokens, bool) {
	prevReading, prevCycled := sc.reading, sc.cycled
	sc.reading, sc.cycled = true, false
	defer func() {
		if sc.cycled && observed != nil {
			*observed = true
		}
		sc.reading = prevReading
		sc.cycled = prevCycled
	}()
	var tok *Tokens
	if track {
		tok = src.Get()
	} else {
		tok = src.Peek()
	}
	return tok, sc.cycled
}

func (r *rootTokensReader) source(hops int, read func() *ui.Theme, track bool) (*windowScope, ui.Reader[*Tokens], *ui.Theme) {
	c := r.c.Value()
	if c == nil {
		return nil, nil, nil
	}
	var native *ui.Theme
	if track {
		native = read()
	} else {
		native = ui.Untrack(read)
	}
	sc, binding := r.scope(hops)
	if track && sc != nil && sc.probe != nil {
		sc.probe.Get()
	}
	if sc == nil || native != binding.rootNative {
		native = windowTheme(c, read)
	}
	if sc == nil {
		return nil, nil, native
	}
	if sc.reading {
		if track && sc.cycleReset != nil {
			sc.cycleReset.Get()
		}
		sc.cycled = true
		return sc, nil, native
	}
	if binding.root == nil {
		return sc, nil, native
	}
	if !binding.matches(native) {
		if probingCycle {
			if track {
				probeBypassReset.Get()
				probeBypassedCurrent = true
			}
		} else {
			if track {
				trackHiddenProbes(sc, binding.root)
			}
			return sc, nil, native
		}
	}
	if track && !probingCycle && native != binding.rootNative {
		// The host owns this equal copy. Cleanup must keep its pointer,
		// so it cannot rely on a SetTheme notification to wake readers.
		scopesMu.Lock()
		if sc.detached == nil {
			sc.detached = ui.NewSignal(false).OwnedWrite()
		}
		detached := sc.detached
		scopesMu.Unlock()
		detached.Get()
	}
	return sc, binding.root, native
}

func pushProbeRead(consume func(*ui.Signal[uint64], uint64) bool) *probeReadState {
	st := &probeReadState{parent: activeProbeRead, consume: consume}
	activeProbeRead = st
	return st
}

func popProbeRead(st *probeReadState) {
	if st != nil {
		activeProbeRead = st.parent
	}
}

func probeSignalFor(sc *windowScope) *ui.Signal[uint64] {
	if sc != nil {
		return sc.probe
	}
	return nil
}

func findProbeConsumer(st *probeReadState) func(*ui.Signal[uint64], uint64) bool {
	for ; st != nil; st = st.parent {
		if st.consume != nil {
			return st.consume
		}
	}
	return nil
}

func consumeProbeForSeen(seen *map[weak.Pointer[ui.Signal[uint64]]]uint64, sig *ui.Signal[uint64], epoch uint64) bool {
	if sig == nil || epoch == 0 {
		return false
	}
	if seen == nil {
		return true
	}
	key := weak.Make(sig)
	m := *seen
	if m != nil && m[key] == epoch {
		return false
	}
	if m == nil {
		m = make(map[weak.Pointer[ui.Signal[uint64]]]uint64, 2)
		*seen = m
	} else {
		for k := range m {
			if k.Value() == nil {
				delete(m, k)
			}
		}
	}
	m[key] = epoch
	return true
}

func consumeWith(consume func(*ui.Signal[uint64], uint64) bool, sig *ui.Signal[uint64], epoch uint64) bool {
	if sig == nil || epoch == 0 {
		return false
	}
	if consume == nil {
		return true
	}
	return consume(sig, epoch)
}

func markActiveProbeRead(sig *ui.Signal[uint64], epoch uint64) {
	if activeProbeRead == nil || epoch == 0 {
		return
	}
	if !consumeWith(findProbeConsumer(activeProbeRead), sig, epoch) {
		return
	}
	if epoch > activeProbeRead.probeEpoch {
		activeProbeRead.probeEpoch = epoch
		activeProbeRead.hitSig = sig
	}
}

func deliverProbeHit(sig *ui.Signal[uint64], epoch uint64) {
	if activeProbeRead == nil || epoch == 0 {
		return
	}
	markActiveProbeRead(sig, epoch)
}

func propagateHiddenProbe(child *probeReadState, sig *ui.Signal[uint64], epoch uint64, alreadyConsumed bool) {
	if child == nil || child.parent == nil || epoch == 0 {
		return
	}
	if !alreadyConsumed && !consumeWith(findProbeConsumer(child.parent), sig, epoch) {
		return
	}
	if epoch > child.parent.probeEpoch {
		child.parent.probeEpoch = epoch
		child.parent.hitSig = sig
	}
}

func scheduleProbeClear(c *ui.Context, sc *windowScope, epoch uint64) {
	if c == nil || sc == nil || epoch == 0 {
		return
	}
	if epoch > sc.probeClearEpoch {
		sc.probeClearEpoch = epoch
	}
	ui.OnCleanup(func() {
		scopesMu.Lock()
		empty := sc.empty()
		scopesMu.Unlock()
		if empty && sc.probeBump <= epoch {
			sc.probeBump = 0
		}
	})
	if sc.probeClearPosted {
		return
	}
	sc.probeClearPosted = true
	// First post drains any reactive work deferred by a panic while probeBump
	// is still active; second post clears probe state in the same frame batch.
	c.Post(func() {})
	c.Post(func() {
		clearPostedProbe(sc, epoch)
	})
}

func clearPostedProbe(sc *windowScope, minEpoch uint64) {
	if sc == nil {
		return
	}
	maxEpoch := max(minEpoch, sc.probeClearEpoch)
	sc.probeClearEpoch = 0
	sc.probeClearPosted = false
	if sc.probeBump <= maxEpoch {
		sc.probeBump = 0
	}
}

func sampleWatchSource(sc *windowScope, src ui.Reader[*Tokens], consume func(*ui.Signal[uint64], uint64) bool) (*Tokens, bool, *probeReadState) {
	state := pushProbeRead(consume)
	defer popProbeRead(state)
	tok, cycled := sc.sample(src, true)
	return tok, cycled, state
}

func resolveWatchProbe(sc *windowScope, tok *Tokens, state *probeReadState, consume func(*ui.Signal[uint64], uint64) bool) (weak.Pointer[ui.Signal[uint64]], uint64) {
	if state != nil && state.probeEpoch != 0 {
		if state.hitSig != nil {
			return weak.Make(state.hitSig), state.probeEpoch
		}
		return weak.Pointer[ui.Signal[uint64]]{}, state.probeEpoch
	}
	if tok != nil && tok == sc.lastProbeTok.Value() && sc.lastProbeEpoch != 0 {
		sig := sc.lastProbeSig.Value()
		if sig == nil || consumeWith(consume, sig, sc.lastProbeEpoch) {
			return sc.lastProbeSig, sc.lastProbeEpoch
		}
	}
	return weak.Pointer[ui.Signal[uint64]]{}, 0
}

func sampleInitialTokens(c *ui.Context, sc *windowScope, norm ui.Reader[*Tokens], startGen uint64) (*Tokens, bool) {
	cycledFound := false
	panicking := true
	key := weak.Make(c)
	defer func() {
		if !panicking || !cycledFound {
			return
		}
		scopesMu.Lock()
		stillCurrent := scopes[key] == sc && sc.rootGen == startGen
		scopesMu.Unlock()
		if stillCurrent {
			bumpCycleResetOnly(sc)
		}
	}()
	tok, cycled := sc.sampleObserved(norm, false, &cycledFound)
	panicking = false
	return tok, cycled
}

func bumpProbeSignal(sig *ui.Signal[uint64]) {
	if sig == nil {
		return
	}
	probeEpoch++
	sig.Set(probeEpoch)
}

func bumpSyntheticProbe(sc *windowScope, sig *ui.Signal[uint64]) {
	if sig == nil {
		return
	}
	probeEpoch++
	v := probeEpoch
	if sc != nil {
		sc.probeBump = v
	}
	sig.Set(v)
}

func bumpCycleResetOnly(sc *windowScope) {
	if sc != nil && sc.cycleReset != nil {
		probeEpoch++
		sc.cycleReset.Set(probeEpoch)
	}
}

func bumpSyntheticCycleReset(sc *windowScope) {
	if sc != nil && sc.cycleReset != nil {
		probeEpoch++
		v := probeEpoch
		sc.probeBump = v
		sc.cycleReset.Set(v)
	}
}

func probeBumpEpoch(sc *windowScope) uint64 {
	if sc == nil || sc.probeBump == 0 {
		return 0
	}
	if (sc.probe != nil && sc.probe.Peek() == sc.probeBump) ||
		(sc.cycleReset != nil && sc.cycleReset.Peek() == sc.probeBump) {
		return sc.probeBump
	}
	return 0
}

func clearScopeProbeState(sc *windowScope) {
	sc.probeBump = 0
	sc.probeClearEpoch = 0
	sc.lastCleanTok = weak.Pointer[Tokens]{}
	sc.lastSourceTok = weak.Pointer[Tokens]{}
	sc.lastProbeTok = weak.Pointer[Tokens]{}
	sc.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
	sc.lastProbeEpoch = 0
}

func setLastProbe(sc *windowScope, tok *Tokens, sig *ui.Signal[uint64], epoch uint64) {
	sc.lastSourceTok = weak.Make(tok)
	sc.lastProbeTok = weak.Make(tok)
	if sig != nil {
		sc.lastProbeSig = weak.Make(sig)
	} else {
		sc.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
	}
	sc.lastProbeEpoch = epoch
}

func emitProbeHint(parent *probeReadState, sc *windowScope, src ui.Reader[*Tokens], tok *Tokens) {
	if sc == nil || tok == nil || unwrapMemoReader(src) == nil {
		return
	}
	for st := parent; st != nil; st = st.parent {
		if st.onHint != nil {
			st.onHint(sc, tok)
			return
		}
	}
}

func recordRootDelivery(sc *windowScope, tok *Tokens, bumpSig *ui.Signal[uint64], bumpEpoch uint64) {
	if probingCycle || sc == nil || sc.reading {
		return
	}
	prev := sc.lastCleanTok.Value()
	if bumpEpoch != 0 && prev != nil && tok == prev {
		sig := bumpSig
		if sig == nil {
			sig = probeSignalFor(sc)
		}
		deliverProbeHit(sig, bumpEpoch)
		return
	}
	if tok != prev {
		sc.lastCleanTok = weak.Make(tok)
		sc.probeBump = 0
	}
}

func sampleRootSource(sc *windowScope, src ui.Reader[*Tokens], bumpSig *ui.Signal[uint64], bumpEpoch uint64) *Tokens {
	if activeProbeRead == nil {
		tok, cycled := sc.sample(src, true)
		if !cycled {
			recordRootSourceDelivery(sc, src, tok, bumpSig, bumpEpoch, nil)
		}
		return tok
	}
	child := pushProbeRead(nil)
	defer popProbeRead(child)
	tok, cycled := sc.sample(src, true)
	if !cycled {
		recordRootSourceDelivery(sc, src, tok, bumpSig, bumpEpoch, child)
	}
	return tok
}

func recordRootSourceDelivery(sc *windowScope, src ui.Reader[*Tokens], tok *Tokens, bumpSig *ui.Signal[uint64], bumpEpoch uint64, child *probeReadState) {
	if probingCycle || sc == nil || sc.reading {
		return
	}
	if tok != nil && tok == sc.lastProbeTok.Value() && sc.lastProbeEpoch != 0 {
		if child != nil {
			propagateHiddenProbe(child, sc.lastProbeSig.Value(), sc.lastProbeEpoch, false)
		} else {
			deliverProbeHit(sc.lastProbeSig.Value(), sc.lastProbeEpoch)
		}
		return
	}
	prevClean := sc.lastCleanTok.Value()
	if bumpEpoch != 0 && prevClean != nil && tok == prevClean {
		sig := bumpSig
		if sig == nil {
			sig = probeSignalFor(sc)
		}
		if child != nil {
			propagateHiddenProbe(child, sig, bumpEpoch, false)
		} else {
			deliverProbeHit(sig, bumpEpoch)
		}
		return
	}
	if child != nil && child.probeEpoch != 0 && tok != nil {
		prev := sc.lastSourceTok.Value()
		if prev == nil {
			prev = prevClean
		}
		if prev != nil && tok.EqualValues(*prev) {
			setLastProbe(sc, tok, child.hitSig, child.probeEpoch)
			sc.lastCleanTok = weak.Make(tok)
			propagateHiddenProbe(child, child.hitSig, child.probeEpoch, true)
			return
		}
	} else if child != nil && child.parent != nil && child.parent.probeEpoch != 0 && tok != nil {
		// Upstream memo validation may have evaluated src before memo.fn read
		// this root, or the caller may have read a probe-hit root first. Record
		// only a verification-ordering hint so unrelated publications survive.
		prev := sc.lastSourceTok.Value()
		if prev == nil {
			prev = prevClean
		}
		if prev != nil && tok.EqualValues(*prev) {
			emitProbeHint(child.parent, sc, src, tok)
			sc.lastCleanTok = weak.Make(tok)
			return
		}
	}
	sc.lastCleanTok = weak.Make(tok)
	sc.probeBump = 0
	if tok != prevClean {
		sc.lastProbeTok = weak.Pointer[Tokens]{}
		sc.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
		sc.lastProbeEpoch = 0
	}
}

type normalizedTokensReader struct {
	src ui.Reader[*Tokens]
}

// Get reads the source tokens or the fallback set and tracks dependencies.
func (r *normalizedTokensReader) Get() *Tokens {
	if tok := r.src.Get(); tok != nil {
		return tok
	}
	return fallbackTokensPtr
}

// Peek reads the source tokens or the fallback set without subscribing.
func (r *normalizedTokensReader) Peek() *Tokens {
	if tok := r.src.Peek(); tok != nil {
		return tok
	}
	return fallbackTokensPtr
}

func normalizeTokensReader(r ui.Reader[*Tokens]) ui.Reader[*Tokens] {
	if readers.IsNil(r) {
		return nil
	}
	switch r.(type) {
	case *normalizedTokensReader, *rootTokensReader:
		return r
	default:
		return &normalizedTokensReader{src: r}
	}
}

func unwrapReader(r ui.Reader[*Tokens], mounted *ui.Theme) ui.Reader[*Tokens] {
	for hops := 0; ; hops++ {
		switch x := r.(type) {
		case *normalizedTokensReader:
			r = x.src
		case *rootTokensReader:
			if mounted == nil {
				return r
			}
			var src ui.Reader[*Tokens]
			if _, binding := x.scope(hops); binding.matches(mounted) {
				src = binding.root
			}
			if src == nil {
				return r
			}
			r = src
		default:
			return r
		}
	}
}

func sameReader(a, b ui.Reader[*Tokens], mounted *ui.Theme) bool {
	// A normalized reader can be shared even if its source cannot be compared.
	if readers.Same(a, b) {
		return true
	}
	return readers.Same(unwrapReader(a, mounted), unwrapReader(b, mounted))
}

// Check registered links under scopesMu, including those temporarily hidden
// by a native theme override. Restoring the override can reactivate them.
func cyclesToWindowLocked(c *ui.Context, root *rootTokensReader) bool {
	seen := map[weak.Pointer[ui.Context]]bool{weak.Make(c): true}
	for root != nil {
		if seen[root.c] {
			return true
		}
		seen[root.c] = true
		sc := scopes[root.c]
		if sc == nil || sc.root == nil {
			break
		}
		root, _ = sc.root.(*rootTokensReader)
	}
	return false
}

// trackHiddenSource subscribes the active computation to a non-root source
// hidden behind a temporary native override while ignoring MyGo's async status
// panics so the overridden window stays synchronous.
func trackHiddenSource(owner *windowScope, src ui.Reader[*Tokens]) {
	if owner == nil || src == nil {
		return
	}
	if owner.reading {
		owner.cycled = true
		return
	}
	child := pushProbeRead(nil)
	defer popProbeRead(child)
	defer func() {
		if r := recover(); r != nil {
			readers.Untrack(func() { ui.IsPending(func() { panic(r) }) })
		}
	}()
	tok, cycled := owner.sample(src, true)
	if cycled {
		return
	}
	if tok != nil && tok == owner.lastProbeTok.Value() && owner.lastProbeEpoch != 0 {
		propagateHiddenProbe(child, owner.lastProbeSig.Value(), owner.lastProbeEpoch, false)
		return
	}
	if child.probeEpoch != 0 {
		prev := owner.lastSourceTok.Value()
		if tok != nil && prev != nil && tok.EqualValues(*prev) {
			setLastProbe(owner, tok, child.hitSig, child.probeEpoch)
			propagateHiddenProbe(child, child.hitSig, child.probeEpoch, true)
			return
		}
	} else if child.parent != nil && child.parent.probeEpoch != 0 {
		// Upstream memo validation may have evaluated src before memo.fn
		// entered trackHiddenSource, or the caller may have read another
		// probe-hit root first. Record only a verification-ordering hint
		// (never setLastProbe) so unrelated windows keep real publications.
		prev := owner.lastSourceTok.Value()
		if tok != nil && prev != nil && tok.EqualValues(*prev) {
			emitProbeHint(child.parent, owner, src, tok)
			return
		}
	}
	if prev := owner.lastSourceTok.Value(); prev != nil && tok != prev {
		owner.lastProbeTok = weak.Pointer[Tokens]{}
		owner.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
		owner.lastProbeEpoch = 0
	}
}

// trackHiddenProbes subscribes the active reactive computation to the probe
// edges along a hidden registered root chain behind a temporary native
// override without altering the returned override or scanning unrelated windows.
func trackHiddenProbes(owner *windowScope, src ui.Reader[*Tokens]) {
	seen := map[weak.Pointer[ui.Context]]bool{}
	for {
		root, ok := src.(*rootTokensReader)
		if !ok {
			trackHiddenSource(owner, src)
			return
		}
		if seen[root.c] {
			return
		}
		seen[root.c] = true
		c := root.c.Value()
		if c == nil {
			return
		}
		scopesMu.Lock()
		next := scopes[root.c]
		if next == nil {
			next = getOrCreateScopeLocked(c)
		}
		probe := next.probe
		nextSrc := next.root
		scopesMu.Unlock()
		if probe != nil {
			probe.Get()
		}
		if nextSrc == nil {
			return
		}
		owner = next
		src = nextSrc
	}
}

// refreshCleanAfterProbe re-evaluates norm cleanly once probing ends so memos
// refreshed due to a rejected cycle tag their per-window weak probe cache
// before the reactive flush invokes downstream window watches.
func refreshCleanAfterProbe(norm ui.Reader[*Tokens]) {
	if norm == nil {
		return
	}
	state := pushProbeRead(nil)
	defer popProbeRead(state)
	var owner *windowScope
	src := norm
	for hops := 0; ; hops++ {
		root, ok := src.(*rootTokensReader)
		if !ok {
			break
		}
		sc, binding := root.scope(hops)
		if sc == nil || binding.root == nil {
			return
		}
		owner = sc
		src = binding.root
	}
	var tok *Tokens
	var cycled bool
	if owner != nil {
		tok, cycled = owner.sample(src, false)
	} else {
		tok = src.Peek()
	}
	if !cycled && owner != nil && state.probeEpoch != 0 && tok != nil {
		if prev := owner.lastSourceTok.Value(); prev != nil && tok.EqualValues(*prev) {
			setLastProbe(owner, tok, state.hitSig, state.probeEpoch)
		}
	}
}

type memoProbeCandidate struct {
	sc          *windowScope
	root        ui.Reader[*Tokens]
	memo        *ui.Memo[*Tokens]
	preTok      *Tokens
	postTok     *Tokens
	hitSig      *ui.Signal[uint64]
	hitEpoch    uint64
	pass1Proven bool
	ambiguous   bool
	hinted      bool
}

func unwrapMemoReader(r ui.Reader[*Tokens]) *ui.Memo[*Tokens] {
	if n, ok := r.(*normalizedTokensReader); ok {
		r = n.src
	}
	m, _ := r.(*ui.Memo[*Tokens])
	return m
}

func peekMemoSafe(sc *windowScope, memo *ui.Memo[*Tokens]) (tok *Tokens, ok bool) {
	defer func() {
		if recover() != nil {
			tok, ok = nil, false
		}
	}()
	t, cycled := sc.sample(memo, false)
	if cycled || t == nil {
		return nil, false
	}
	return t, true
}

func peekMemoWithProbe(sc *windowScope, memo *ui.Memo[*Tokens]) (*Tokens, bool, *probeReadState) {
	return peekMemoWithProbeHint(sc, memo, nil)
}

func peekMemoWithProbeHint(sc *windowScope, memo *ui.Memo[*Tokens], onHint func(*windowScope, *Tokens)) (*Tokens, bool, *probeReadState) {
	state := pushProbeRead(nil)
	state.onHint = onHint
	defer popProbeRead(state)
	tok, ok := peekMemoSafe(sc, memo)
	return tok, ok, state
}

func candidateLive(cand *memoProbeCandidate) bool {
	scopesMu.Lock()
	live := scopes[cand.sc.rootReader.c] == cand.sc && cand.sc.root == cand.root && !cand.sc.reading
	scopesMu.Unlock()
	return live
}

func snapshotMemoScopes(exclude *windowScope) []memoProbeCandidate {
	type entry struct {
		sc   *windowScope
		root ui.Reader[*Tokens]
		memo *ui.Memo[*Tokens]
	}
	scopesMu.Lock()
	var raw []entry
	for _, other := range scopes {
		if other == nil || other == exclude || other.root == nil || other.reading {
			continue
		}
		if memo := unwrapMemoReader(other.root); memo != nil {
			raw = append(raw, entry{sc: other, root: other.root, memo: memo})
		}
	}
	scopesMu.Unlock()
	if len(raw) == 0 {
		return nil
	}
	var out []memoProbeCandidate
	for _, e := range raw {
		scopesMu.Lock()
		live := scopes[e.sc.rootReader.c] == e.sc && e.sc.root == e.root && !e.sc.reading
		scopesMu.Unlock()
		if !live {
			continue
		}
		preTok, ok := peekMemoSafe(e.sc, e.memo)
		if !ok {
			continue
		}
		prev := e.sc.lastSourceTok.Value()
		if prev == nil {
			prev = e.sc.lastCleanTok.Value()
		}
		// Exclude memos that already moved to a new pointer before the probe
		// (for example, an independent publication in the same batch).
		if prev != nil && preTok != prev {
			continue
		}
		out = append(out, memoProbeCandidate{sc: e.sc, root: e.root, memo: e.memo, preTok: preTok})
	}
	return out
}

// refreshAffectedMemoScopes identifies candidate *ui.Memo scopes refreshed by
// the current synthetic cycle probe using at most one shared verification bump
// (<= 2*N evaluations). Shared verification assumes participating memo
// computations follow a pure read contract and do not mutate unrelated window
// signals as side effects.
func refreshAffectedMemoScopes(sc *windowScope, probe *ui.Signal[uint64], candidates []memoProbeCandidate) {
	var pass1Hints map[*windowScope]*Tokens
	recordHint := func(target *windowScope, tok *Tokens) {
		if pass1Hints == nil {
			pass1Hints = make(map[*windowScope]*Tokens, 4)
		}
		pass1Hints[target] = tok
	}

	hasAmbiguous := false
	for i := range candidates {
		cand := &candidates[i]
		if !candidateLive(cand) {
			continue
		}
		postTok, ok, state := peekMemoWithProbeHint(cand.sc, cand.memo, recordHint)
		if !ok || postTok == cand.preTok || !postTok.EqualValues(*cand.preTok) {
			continue
		}
		cand.postTok = postTok
		if state.probeEpoch != 0 {
			cand.pass1Proven = true
			cand.hitSig = state.hitSig
			cand.hitEpoch = state.probeEpoch
			// Record immediately so downstream root-chained memos visited later
			// in Pass 1 inherit direct probe evidence right away.
			setLastProbe(cand.sc, postTok, state.hitSig, state.probeEpoch)
		} else if cand.sc.lastProbeTok.Value() == postTok && cand.sc.lastProbeEpoch != 0 {
			cand.pass1Proven = true
			cand.hitSig = cand.sc.lastProbeSig.Value()
			cand.hitEpoch = cand.sc.lastProbeEpoch
		} else {
			cand.ambiguous = true
			hasAmbiguous = true
		}
	}

	if !hasAmbiguous {
		pass1Hints = nil
		for i := range candidates {
			cand := &candidates[i]
			if cand.pass1Proven && cand.hitEpoch != 0 && cand.postTok != nil && candidateLive(cand) {
				setLastProbe(cand.sc, cand.postTok, cand.hitSig, cand.hitEpoch)
			}
		}
		return
	}

	// Classify hinted ambiguous candidates from stack-local Pass 1 hints so
	// no hint state ever persists on any windowScope after Pass 1 ends.
	if pass1Hints != nil {
		for i := range candidates {
			cand := &candidates[i]
			if cand.ambiguous && pass1Hints[cand.sc] == cand.postTok {
				cand.hinted = true
			}
		}
		pass1Hints = nil
	}

	// Pass 1 left every candidate memo clean and no host hook runs before
	// Phase 2a, so one shared bump of sc's probe signal only dirties memos
	// that genuinely depend on sc. Verify unhinted ambiguous candidates first,
	// then hinted hidden sources, and finally pass1Proven candidates.
	bumpSyntheticProbe(sc, probe)
	extraSig := probeSignalFor(sc)
	extraEpoch := probeEpoch

	sawHitInAmbiguous := false
	verifyAmbiguous := func(cand *memoProbeCandidate) {
		if !candidateLive(cand) {
			return
		}
		verifyTok, ok, state := peekMemoWithProbe(cand.sc, cand.memo)
		if !ok || !verifyTok.EqualValues(*cand.preTok) {
			return
		}
		if state.probeEpoch != 0 {
			sawHitInAmbiguous = true
			setLastProbe(cand.sc, verifyTok, state.hitSig, state.probeEpoch)
		} else if cand.sc.lastProbeTok.Value() == verifyTok && cand.sc.lastProbeEpoch == extraEpoch {
			sawHitInAmbiguous = true
		} else if verifyTok == cand.postTok {
			// Remained clean across the synthetic bump: independent of sc.
			return
		} else if sawHitInAmbiguous {
			// Downstream member of a direct memo chain refreshed by an earlier
			// ambiguous candidate in this phase.
			setLastProbe(cand.sc, verifyTok, extraSig, extraEpoch)
		}
	}

	// Phase 2a-1: eliminate unhinted independent ambiguous windows before any
	// hinted hidden source runs its second Get.
	for i := range candidates {
		if cand := &candidates[i]; cand.ambiguous && !cand.hinted {
			verifyAmbiguous(cand)
		}
	}

	// Phase 2a-2: verify hinted hidden sources under the same shared bump;
	// unrelated pure memos stay clean and are dropped.
	for i := range candidates {
		if cand := &candidates[i]; cand.ambiguous && cand.hinted {
			verifyAmbiguous(cand)
		}
	}

	// Phase 2b: now that all independent ambiguous windows have been eliminated,
	// synchronize final cached pointers for pass1Proven candidates.
	for i := range candidates {
		cand := &candidates[i]
		if !cand.pass1Proven || !candidateLive(cand) {
			continue
		}
		finalTok, ok, state := peekMemoWithProbe(cand.sc, cand.memo)
		if !ok || !finalTok.EqualValues(*cand.preTok) {
			if cand.sc.lastProbeTok.Value() == cand.postTok {
				cand.sc.lastProbeTok = weak.Pointer[Tokens]{}
				cand.sc.lastProbeSig = weak.Pointer[ui.Signal[uint64]]{}
				cand.sc.lastProbeEpoch = 0
			}
			continue
		}
		hitSig, hitEpoch := cand.hitSig, cand.hitEpoch
		if state.probeEpoch != 0 {
			hitSig, hitEpoch = state.hitSig, state.probeEpoch
		} else if cand.sc.lastProbeTok.Value() == finalTok && cand.sc.lastProbeEpoch != 0 {
			hitSig, hitEpoch = cand.sc.lastProbeSig.Value(), cand.sc.lastProbeEpoch
		} else if finalTok != cand.postTok || cand.hitSig == extraSig {
			hitSig, hitEpoch = extraSig, extraEpoch
		}
		setLastProbe(cand.sc, finalTok, hitSig, hitEpoch)
	}
}

// detectIndirectCycle invalidates clean memos depending directly or
// transitively on window c via c's per-window probe signal—without mutating
// c.SetTheme or probing unrelated custom readers—and re-samples norm to expose
// indirect cycles. When a cycle, override bypass, or panic occurs, affected
// memos are invalidated and tagged cleanly in place once probing ends.
func detectIndirectCycle(c *ui.Context, sc *windowScope, probe *ui.Signal[uint64], norm ui.Reader[*Tokens], startGen uint64) bool {
	candidates := snapshotMemoScopes(sc)

	bumpSyntheticProbe(sc, probe)

	cycledFound := false
	panicking := true
	prevBypassed := probeBypassedCurrent
	probeBypassedCurrent = false
	key := weak.Make(c)
	defer func() {
		bypassed := probeBypassedCurrent
		probeBypassedCurrent = prevBypassed
		if !cycledFound && !bypassed && !panicking {
			return
		}
		scopesMu.Lock()
		stillCurrent := scopes[key] == sc && sc.rootGen == startGen
		scopesMu.Unlock()
		if !stillCurrent {
			return
		}
		if cycledFound {
			bumpSyntheticCycleReset(sc)
		}
		if bypassed {
			bumpProbeSignal(probeBypassReset)
		}
		if cycledFound && !panicking {
			refreshCleanAfterProbe(norm)
		}
		refreshAffectedMemoScopes(sc, probe, candidates)
	}()

	prevProbing := probingCycle
	probingCycle = true
	defer func() { probingCycle = prevProbing }()

	_, cycled := sc.sampleObserved(norm, false, &cycledFound)
	panicking = false
	return cycled
}
