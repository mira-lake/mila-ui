package architecture_test

import "testing"

func TestFrameworkCompensationGateFixtures(t *testing.T) {
	t.Run(ruleManualWatchDiffBoilerplate, func(t *testing.T) {
		fixtureTracks(t, `import (
	sdk "github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)
type snap struct{ a, b bool }
func check(sigA, sigB *sdk.Signal[bool], serial *sdk.Signal[uint64], tokens sdk.Reader[*theme.Tokens]) {
	// 1. WatchUint64 with manual multi-value cur*/last* diff + rev++ => flagged.
	var (
		inited bool
		curA   bool
		curB   bool
		rev    uint64
	)
	readers.WatchUint64(func() uint64 {
		a, b := sigA.Get(), sigB.Get()
		if !inited || a != curA || b != curB {
			curA, curB = a, b
			inited = true
			rev++
		}
		return rev
	}, func(_, _ uint64) {})

	// 2. WatchUint64 with manual struct diff + rev++ => flagged.
	var (
		curSnap snap
		ready   bool
		seq     uint64
	)
	readers.WatchUint64(func() uint64 {
		next := snap{a: sigA.Get(), b: sigB.Get()}
		if !ready || next != curSnap {
			ready = true
			curSnap = next
			seq++
		}
		return seq
	}, func(_, _ uint64) {})

	// 3. Effect with manual multi-value last* diff => flagged.
	var lastA, lastB bool
	sdk.Effect(func() {
		a, b := sigA.Get(), sigB.Get()
		if a == lastA && b == lastB {
			return
		}
		lastA, lastB = a, b
	})

	// 4. Effect with watchInit + single snapshot diff => flagged.
	var (
		state     snap
		watchInit bool
	)
	sdk.Effect(func() {
		next := snap{a: sigA.Get(), b: sigB.Get()}
		if watchInit && next == state {
			return
		}
		state = next
		watchInit = true
	})

	// 5. WatchUint64 with outer struct-field diff + st.rev++ => flagged.
	var st struct {
		inited bool
		lastA  bool
		lastB  bool
		rev    uint64
	}
	readers.WatchUint64(func() uint64 {
		a, b := sigA.Get(), sigB.Get()
		if !st.inited || st.lastA != a || st.lastB != b {
			st.lastA, st.lastB = a, b
			st.inited = true
			st.rev++
		}
		return st.rev
	}, func(_, _ uint64) {})

	// 6. Effect with outer struct-field diff => flagged.
	var effSt struct {
		lastA bool
		lastB bool
	}
	sdk.Effect(func() {
		a, b := sigA.Get(), sigB.Get()
		if effSt.lastA == a && effSt.lastB == b {
			return
		}
		effSt.lastA, effSt.lastB = a, b
	})

	// Allowed: direct reader WatchUint64, pure TokenStamp WatchUint64, pure bitpack WatchUint64.
	readers.WatchUint64(serial.Get, func(_, _ uint64) {})
	readers.WatchUint64(func() uint64 { return paintutil.TokenStamp(tokens.Get()) }, func(_, _ uint64) {})
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if sigA.Get() {
			bits |= 1
		}
		return bits
	}, func(_, _ uint64) {})

	// Allowed: simple Effect without manual multi-value diff (compares against constant).
	var openID string
	sdk.Effect(func() {
		_ = sigA.Get()
		if openID != "" {
			openID = ""
		}
	})
}`, func(t *testing.T, f productionFile) {
			if got := scanManualWatchDiffBoilerplate(f, nil, "ui/sample/sample.go"); len(got) != 6 {
				t.Errorf("manual_watch_diff_boilerplate = %d (%v), want 6", len(got), got)
			}
		})
	})

	t.Run(ruleEventHandlerFlush, func(t *testing.T) {
		fixtureTracks(t, `import sdk "github.com/egoist/mygo/ui"
type other struct{}
func (other) Flush() {}
func check() {
	sdk.Flush()
	flush := sdk.Flush
	flush()
	other{}.Flush()
}`, func(t *testing.T, f productionFile) {
			if got := scanEventHandlerFlush(f, nil, "ui/sample/sample.go"); len(got) != 2 {
				t.Errorf("event_handler_flush = %d (%v), want 2", len(got), got)
			}
		})
	})

	t.Run(ruleAtomicIdentityCounter, func(t *testing.T) {
		fixtureTracks(t, `import "sync/atomic"
var pkgCounter atomic.Uint64
var pkgSigned atomic.Int64
var pkgInferred = new(atomic.Uint64)
var pkgBool atomic.Bool
// Per-instance struct fields and function-local atomics are excluded.
type holder struct {
	seq   atomic.Uint64
	flag  atomic.Bool
}
func check() {
	local := atomic.Uint64{}
	ptr := new(atomic.Int64)
	_, _ = local.Load(), ptr.Load()
}`, func(t *testing.T, f productionFile) {
			if got := scanAtomicIdentityCounters(f, nil, "ui/sample/sample.go"); len(got) != 3 {
				t.Errorf("atomic_identity_counter = %d (%v), want 3", len(got), got)
			}
		})
	})

	t.Run(ruleDisabledProbeNow, func(t *testing.T) {
		fixtureTracks(t, `import (
	sdk "github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)
func isDisabledNow() bool { return false }
func check(el, probe sdk.Element) {
	_ = paintutil.DisabledNow(el, probe)
	probeFn := paintutil.DisabledNow
	_ = probeFn(el, probe)
	_ = isDisabledNow()
}`, func(t *testing.T, f productionFile) {
			if got := scanDisabledProbeNow(f, nil, "ui/sample/sample.go"); len(got) != 2 {
				t.Errorf("disabled_probe_now = %d (%v), want 2", len(got), got)
			}
		})
	})
}
