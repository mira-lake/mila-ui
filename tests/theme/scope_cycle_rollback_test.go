package theme_test

import (
	"fmt"
	"runtime"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func warmReduceMotionMemo(src ui.Reader[*theme.Tokens]) *ui.Memo[*theme.Tokens] {
	m := ui.NewMemo(func() *theme.Tokens {
		next := *src.Get()
		next.ReduceMotion = true
		return &next
	})
	_ = m.Peek()
	return m
}

func warmCopyMemo(src ui.Reader[*theme.Tokens]) *ui.Memo[*theme.Tokens] {
	m := ui.NewMemo(func() *theme.Tokens { return src.Get() })
	_ = m.Peek()
	return m
}

func watchThemeCounts(ctx *ui.Context, resamples, callbacks *int) {
	ui.Watch(func() *ui.Theme { *resamples++; return ctx.Theme() }, func(_, _ *ui.Theme) { *callbacks++ })
}

func newSeededCycleWindow(t *testing.T, setup func(ctx *ui.Context), onTry func(root ui.Reader[*theme.Tokens])) (*testkit.Harness, *ui.Context, *ui.Signal[bool], *ui.Signal[bool]) {
	t.Helper()
	seedAdopt := ui.NewSignal(true)
	tryCycle := ui.NewSignal(false)
	var root ui.Reader[*theme.Tokens]
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		if setup != nil {
			setup(ctx)
		}
		ui.Show(seedAdopt, func() { theme.Adopt(ui.NewSignal(theme.AppearanceDark)); root = theme.TokensOf() })
		ui.Show(tryCycle, func() { onTry(root) })
	}, testkit.WithoutTheme())
	return h, ctx, seedAdopt, tryCycle
}

func recoverPanic(fn func()) (caught any) {
	defer func() { caught = recover() }()
	fn()
	return nil
}

func newAdoptedWin(t *testing.T, makeSrc func() ui.Reader[*theme.Tokens]) (*testkit.Harness, *ui.Context, ui.Reader[*theme.Tokens]) {
	t.Helper()
	var ctx *ui.Context
	var root ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() { ctx = ui.Current(); theme.AdoptTokens(makeSrc()); root = theme.TokensOf() }, testkit.WithoutTheme())
	return h, ctx, root
}

func newModeWin(t *testing.T, mode *ui.Signal[theme.AppearanceMode], onShow *ui.Signal[bool], showFn func(ui.Reader[*theme.Tokens])) (*testkit.Harness, *ui.Context, ui.Reader[*theme.Tokens]) {
	t.Helper()
	var ctx *ui.Context
	var root ui.Reader[*theme.Tokens]
	h := testkit.New(t, func() {
		ctx = ui.Current()
		theme.Adopt(mode)
		root = theme.TokensOf()
		if onShow != nil {
			ui.Show(onShow, func() { showFn(root) })
		}
	}, testkit.WithoutTheme())
	return h, ctx, root
}

func overrideWin(h *testkit.Harness, ctx *ui.Context, dark bool) *ui.Theme {
	ov := theme.Theme(dark)
	ctx.SetTheme(ov)
	h.Frame()
	return ov
}

func frameAll(wins ...*testkit.Harness) {
	for _, w := range wins {
		if w != nil {
			w.Frame()
		}
	}
}

func idleFrames(n int, wins ...*testkit.Harness) {
	for range n {
		frameAll(wins...)
	}
}

func TestCrossWindowCleanMemoWithRootReaderRejectsCycle(t *testing.T) {
	t.Run("two-window-clean-memo-root-reader", func(t *testing.T) {
		modeB, adoptA := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		var tokA ui.Reader[*theme.Tokens]
		winB, ctxB, tokB := newModeWin(t, modeB, adoptA, func(ui.Reader[*theme.Tokens]) {
			before := ui.Untrack(ui.Current().Theme)
			theme.AdoptTokens(tokA)
			if ui.Untrack(ui.Current().Theme) != before {
				t.Error("rejected cross-window clean memo cycle changed Window B's native pointer")
			}
		})
		winA, _, rootA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(tokB) })
		tokA = rootA
		if tokB.Peek().Mode != theme.AppearanceDark || tokA.Peek().Mode != theme.AppearanceDark {
			t.Fatalf("initial modes mismatch: B=%v A=%v", tokB.Peek().Mode, tokA.Peek().Mode)
		}
		adoptA.Set(true)
		winB.Frame()
		modeB.Set(theme.AppearanceLight)
		frameAll(winB, winA)
		if ui.Untrack(ctxB.Theme).Dark {
			t.Fatal("cross-window cycle overwrote Window B's binding: native theme stayed Dark after modeB->Light")
		}
		if tokB.Peek().Mode != theme.AppearanceLight || tokA.Peek().Mode != theme.AppearanceLight {
			t.Fatalf("after modeB->Light: B=%v A=%v, want Light/Light", tokB.Peek().Mode, tokA.Peek().Mode)
		}
	})

	t.Run("three-window-clean-memo-chain", func(t *testing.T) {
		modeC, adoptB := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		var tokB ui.Reader[*theme.Tokens]
		winC, _, tokC := newModeWin(t, modeC, adoptB, func(ui.Reader[*theme.Tokens]) { theme.AdoptTokens(tokB) })
		winA, _, tokA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(tokC) })
		winB, _, rootB := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return tokA })
		tokB = rootB
		adoptB.Set(true)
		winC.Frame()
		modeC.Set(theme.AppearanceLight)
		frameAll(winC, winA, winB)
		for i, r := range []ui.Reader[*theme.Tokens]{tokC, tokA, tokB} {
			if r.Peek().Mode != theme.AppearanceLight {
				t.Fatalf("window %d lost modeC binding: mode=%v, want Light", i, r.Peek().Mode)
			}
		}
	})

	t.Run("hidden-override-clean-memo-root-reader", func(t *testing.T) {
		modeB, adoptA := ui.NewSignal(theme.AppearanceLight), ui.NewSignal(false)
		var tokA ui.Reader[*theme.Tokens]
		winB, _, tokB := newModeWin(t, modeB, adoptA, func(ui.Reader[*theme.Tokens]) { theme.AdoptTokens(tokA) })
		winA, ctxA, rootA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(tokB) })
		tokA = rootA
		overrideWin(winA, ctxA, true)
		adoptA.Set(true)
		winB.Frame()
		modeB.Set(theme.AppearanceBlack)
		frameAll(winB, winA)
		if tokB.Peek().Mode != theme.AppearanceBlack {
			t.Fatalf("hidden cross-window clean memo cycle overwrote Window B's binding: mode=%v", tokB.Peek().Mode)
		}
	})
}

func TestRejectedCyclicAdoptTokensPreservesSystemFollowAndExplicitHostTheme(t *testing.T) {
	t.Run("unadopted-window-keeps-system-dark-light-follow", func(t *testing.T) {
		h, ctx, seedAdopt, tryCycle := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
			theme.AdoptTokens(warmReduceMotionMemo(root))
			if theme.HasScope() {
				t.Error("rejected cycle left a window scope registration")
			}
		})
		seedAdopt.Set(false)
		h.Frame()
		h.SetDark(false)
		if ui.Untrack(ctx.Theme).Dark {
			t.Fatal("precondition: unadopted window should follow light OS theme")
		}
		tryCycle.Set(true)
		h.Frame()
		h.SetDark(true)
		if !ui.Untrack(ctx.Theme).Dark {
			t.Fatal("rejected cyclic AdoptTokens detached unadopted window from OS dark theme following")
		}
		h.SetDark(false)
		if ui.Untrack(ctx.Theme).Dark {
			t.Fatal("rejected cyclic AdoptTokens detached unadopted window from OS light theme following")
		}
	})

	t.Run("custom-set-themes-keeps-system-follow", func(t *testing.T) {
		customLight, customDark := theme.Theme(false), theme.Theme(true)
		h, ctx, seedAdopt, tryCycle := newSeededCycleWindow(t, func(ctx *ui.Context) {
			ctx.SetThemes(customLight, customDark)
		}, func(root ui.Reader[*theme.Tokens]) {
			theme.AdoptTokens(warmReduceMotionMemo(root))
		})
		seedAdopt.Set(false)
		h.Frame()
		h.SetDark(false)
		if ui.Untrack(ctx.Theme) != customLight {
			t.Fatal("precondition: window should follow custom SetThemes light theme")
		}
		tryCycle.Set(true)
		h.Frame()
		h.SetDark(true)
		if ui.Untrack(ctx.Theme) != customDark {
			t.Fatal("rejected cyclic AdoptTokens detached SetThemes window from dark OS follow")
		}
		h.SetDark(false)
		if ui.Untrack(ctx.Theme) != customLight {
			t.Fatal("rejected cyclic AdoptTokens detached SetThemes window from light OS follow")
		}
	})

	t.Run("explicit-host-set-theme-stays-pinned", func(t *testing.T) {
		hostTheme := theme.Theme(false)
		h, ctx, seedAdopt, tryCycle := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
			theme.AdoptTokens(warmReduceMotionMemo(root))
		})
		seedAdopt.Set(false)
		h.Frame()
		ctx.SetTheme(hostTheme)
		h.Frame()
		tryCycle.Set(true)
		h.Frame()
		if ui.Untrack(ctx.Theme) != hostTheme {
			t.Fatal("rejected cyclic AdoptTokens did not restore explicit host theme pointer")
		}
		h.SetDark(true)
		if ui.Untrack(ctx.Theme) != hostTheme || ui.Untrack(ctx.Theme).Dark {
			t.Fatal("rejected cyclic AdoptTokens cleared explicit host SetTheme lock")
		}
	})

	t.Run("explicit-system-equal-theme-stays-pinned-without-native-watch-churn", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			clone bool
		}{{"same-pointer", false}, {"equal-copy", true}} {
			t.Run(tc.name, func(t *testing.T) {
				var memo *ui.Memo[*theme.Tokens]
				resamples, callbacks := 0, 0
				h, ctx, seedAdopt, tryCycle := newSeededCycleWindow(t, func(ctx *ui.Context) {
					watchThemeCounts(ctx, &resamples, &callbacks)
				}, func(root ui.Reader[*theme.Tokens]) {
					memo = warmReduceMotionMemo(root)
					theme.AdoptTokens(memo)
					if theme.HasScope() {
						t.Error("rejected cyclic AdoptTokens left a scope registration")
					}
				})
				seedAdopt.Set(false)
				h.Frame()
				h.SetDark(false)
				want := ui.Untrack(ctx.Theme)
				if tc.clone {
					cp := *want
					want = &cp
				}
				ctx.SetTheme(want)
				h.Frame()

				resamples, callbacks = 0, 0
				tryCycle.Set(true)
				h.Frame()
				if got := ui.Untrack(ctx.Theme); got != want {
					t.Fatalf("rejected cyclic AdoptTokens changed explicit native pointer: got=%p want=%p", got, want)
				}
				if resamples != 0 || callbacks != 0 {
					t.Fatalf("rejected cyclic AdoptTokens mutated native theme: resamples=%d callbacks=%d", resamples, callbacks)
				}
				h.SetDark(true)
				if got := ui.Untrack(ctx.Theme); got != want || got.Dark {
					t.Fatalf("rejected cyclic AdoptTokens lost explicit theme lock on SetDark(true): got=%p dark=%t want=%p",
						got, got.Dark, want)
				}
				if memo == nil || memo.Peek().Mode != theme.AppearanceLight || !memo.Peek().ReduceMotion {
					t.Fatalf("rejected probe polluted memo cache: %+v", memo.Peek())
				}
			})
		}
	})

	t.Run("last-with-tokens-unmount-keeps-detached-root-cycle-detection", func(t *testing.T) {
		seedAdopt := ui.NewSignal(true)
		showLocal := ui.NewSignal(true)
		tryCycle := ui.NewSignal(false)
		var root ui.Reader[*theme.Tokens]
		var memo *ui.Memo[*theme.Tokens]
		var ctx *ui.Context
		resamples, callbacks := 0, 0
		var hasScopeAfter bool

		h := testkit.New(t, func() {
			ctx = ui.Current()
			watchThemeCounts(ctx, &resamples, &callbacks)
			ui.Show(seedAdopt, func() { theme.Adopt(ui.NewSignal(theme.AppearanceDark)); root = theme.TokensOf() })
			ui.Show(showLocal, func() {
				theme.WithTokens(ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false)), func() { ui.Box() })
			})
			ui.Show(tryCycle, func() { theme.AdoptTokens(memo); hasScopeAfter = theme.HasScope() })
		}, testkit.WithoutTheme())

		// Unmount root adoption while WithTokens still keeps windowScope alive.
		seedAdopt.Set(false)
		h.Frame()
		h.SetDark(false)

		// Build and warm memo reading the detached root while WithTokens is still mounted.
		memo = warmReduceMotionMemo(root)

		// Now unmount the last WithTokens so windowScope retires, then Peek again.
		showLocal.Set(false)
		h.Frame()
		_ = memo.Peek()

		before := ui.Untrack(ctx.Theme)
		resamples, callbacks = 0, 0
		tryCycle.Set(true)
		h.Frame()

		if hasScopeAfter || theme.ActiveScopeCount() != 0 {
			t.Fatalf("expected cyclic AdoptTokens after WithTokens unmount to be rejected: hasScope=%t active=%d",
				hasScopeAfter, theme.ActiveScopeCount())
		}
		if got := ui.Untrack(ctx.Theme); got != before {
			t.Fatalf("rejected cycle mutated native pointer: got=%p want=%p", got, before)
		}
		if resamples != 0 || callbacks != 0 {
			t.Fatalf("rejected cycle touched native theme: resamples=%d callbacks=%d", resamples, callbacks)
		}
		h.SetDark(true)
		if !ui.Untrack(ctx.Theme).Dark {
			t.Fatal("window lost OS dark-theme follow after rejecting detached-root cycle")
		}
	})
}

func TestCrossWindowCleanMemoBeforeOverriddenMiddleWindow(t *testing.T) {
	t.Run("cyclic-direct-middle-override", func(t *testing.T) {
		modeC, adoptA := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		var rootA ui.Reader[*theme.Tokens]
		winC, ctxC, rootC := newModeWin(t, modeC, adoptA, func(ui.Reader[*theme.Tokens]) {
			before := ui.Untrack(ui.Current().Theme)
			theme.AdoptTokens(rootA)
			if ui.Untrack(ui.Current().Theme) != before {
				t.Error("rejected cycle replaced Window C's native pointer")
			}
		})
		winB, ctxB, rootB := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return rootC })
		overrideWin(winB, ctxB, false)
		var memoA *ui.Memo[*theme.Tokens]
		winA, _, tokA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { memoA = warmCopyMemo(rootB); return memoA })
		rootA = tokA
		if rootA.Peek().Mode != theme.AppearanceLight || rootC.Peek().Mode != theme.AppearanceDark {
			t.Fatalf("precondition mismatch: A=%v C=%v", rootA.Peek().Mode, rootC.Peek().Mode)
		}
		adoptA.Set(true)
		winC.Frame()
		modeC.Set(theme.AppearanceBlack)
		frameAll(winC, winB, winA)
		if got := rootC.Peek().Mode; got != theme.AppearanceBlack || theme.ModeOf(ui.Untrack(ctxC.Theme)) != theme.AppearanceBlack {
			t.Fatalf("Window C lost modeC binding after cycle through overridden middle window: semantic=%v native=%v",
				got, theme.ModeOf(ui.Untrack(ctxC.Theme)))
		}
		if memoA.Peek().Mode != theme.AppearanceBlack {
			t.Fatalf("Window A did not follow republished middle window: A=%v", memoA.Peek().Mode)
		}
	})

	t.Run("cyclic-memo-behind-middle-override", func(t *testing.T) {
		modeC, adoptA := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		var rootA ui.Reader[*theme.Tokens]
		winC, ctxC, rootC := newModeWin(t, modeC, adoptA, func(ui.Reader[*theme.Tokens]) {
			before := ui.Untrack(ui.Current().Theme)
			theme.AdoptTokens(rootA)
			if ui.Untrack(ui.Current().Theme) != before {
				t.Error("rejected nested hidden-memo cycle replaced Window C's native pointer")
			}
		})
		winB, ctxB, rootB := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(rootC) })
		lightOverride := overrideWin(winB, ctxB, false)
		var memoA *ui.Memo[*theme.Tokens]
		winA, ctxA, tokA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { memoA = warmCopyMemo(rootB); return memoA })
		rootA = tokA
		beforeA, beforeC := ui.Untrack(ctxA.Theme), ui.Untrack(ctxC.Theme)
		if rootA.Peek().Mode != theme.AppearanceLight || rootB.Peek().Mode != theme.AppearanceLight || rootC.Peek().Mode != theme.AppearanceDark {
			t.Fatalf("precondition mismatch: A=%v B=%v C=%v", rootA.Peek().Mode, rootB.Peek().Mode, rootC.Peek().Mode)
		}

		sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
		winU, ctxU, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return ui.NewMemo(func() *theme.Tokens { return sigU.Get() }) })
		overrideWin(winU, ctxU, false)

		adoptA.Set(true)
		winC.Frame()
		if got := ui.Untrack(ctxB.Theme); got != lightOverride || got.Dark {
			t.Fatalf("rejected nested cycle overwrote Window B's explicit Light override: got=%p dark=%t want=%p", got, got.Dark, lightOverride)
		}
		if got := ui.Untrack(ctxA.Theme); got != beforeA || got.Dark {
			t.Fatalf("rejected nested cycle mutated Window A's native theme: got=%p dark=%t want=%p", got, got.Dark, beforeA)
		}
		if got := ui.Untrack(ctxC.Theme); got != beforeC {
			t.Fatalf("rejected nested cycle mutated Window C's native theme: got=%p want=%p", got, beforeC)
		}
		if memoA.Peek().Mode != theme.AppearanceLight || rootA.Peek().Mode != theme.AppearanceLight ||
			rootB.Peek().Mode != theme.AppearanceLight || rootC.Peek().Mode != theme.AppearanceDark {
			t.Fatalf("post-rejection modes drifted before real publication: memoA=%v A=%v B=%v C=%v want Light/Light/Light/Dark",
				memoA.Peek().Mode, rootA.Peek().Mode, rootB.Peek().Mode, rootC.Peek().Mode)
		}
		idleFrames(100, winC, winB, winA)
		if ui.Untrack(ctxB.Theme) != lightOverride || rootA.Peek().Mode != theme.AppearanceLight || rootB.Peek().Mode != theme.AppearanceLight || rootC.Peek().Mode != theme.AppearanceDark {
			t.Fatalf("idle frames drifted after rejected nested cycle: B_dark=%t A=%v B=%v C=%v",
				ui.Untrack(ctxB.Theme).Dark, rootA.Peek().Mode, rootB.Peek().Mode, rootC.Peek().Mode)
		}

		modeC.Set(theme.AppearanceBlack)
		frameAll(winC, winB, winA)
		if got := rootC.Peek().Mode; got != theme.AppearanceBlack || theme.ModeOf(ui.Untrack(ctxC.Theme)) != theme.AppearanceBlack {
			t.Fatalf("Window C lost modeC binding after nested hidden-memo cycle: semantic=%v native=%v", got, theme.ModeOf(ui.Untrack(ctxC.Theme)))
		}
		if rootB.Peek().Mode != theme.AppearanceBlack || rootA.Peek().Mode != theme.AppearanceBlack {
			t.Fatalf("real modeC->Black publication failed to reach B/A: B=%v A=%v", rootB.Peek().Mode, rootA.Peek().Mode)
		}
		equalDark := *theme.Resolve(theme.AppearanceDark, false)
		sigU.Set(&equalDark)
		winU.Frame()
		if !ui.Untrack(ctxU.Theme).Dark {
			t.Fatal("unrelated overridden window failed to restore on genuine equal-value publication")
		}
	})

	t.Run("non-cyclic-control-with-overridden-middle-window", func(t *testing.T) {
		modeD := ui.NewSignal(theme.AppearanceDark)
		winD, _, rootD := newModeWin(t, modeD, nil, nil)
		winB, ctxB, rootB := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return rootD })
		overrideWin(winB, ctxB, false)
		var memoA *ui.Memo[*theme.Tokens]
		winA, _, rootA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { memoA = warmCopyMemo(rootB); return memoA })
		winC, _, rootC := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return rootA })
		if rootC.Peek().Mode != theme.AppearanceLight || memoA.Peek().Mode != theme.AppearanceLight {
			t.Fatalf("non-cyclic adoption through overridden middle window mismatch: C=%v A=%v want Light", rootC.Peek().Mode, memoA.Peek().Mode)
		}
		modeD.Set(theme.AppearanceBlack)
		frameAll(winD, winB, winA, winC)
		if rootC.Peek().Mode != theme.AppearanceBlack || rootA.Peek().Mode != theme.AppearanceBlack {
			t.Fatalf("after modeD->Black: C=%v A=%v want Black/Black", rootC.Peek().Mode, rootA.Peek().Mode)
		}
	})
}

type hookTokensReader struct {
	src    ui.Reader[*theme.Tokens]
	onGet  func()
	onPeek func()
}

func (r *hookTokensReader) Get() *theme.Tokens {
	if r.onGet != nil {
		r.onGet()
	}
	return r.src.Get()
}
func (r *hookTokensReader) Peek() *theme.Tokens {
	if r.onPeek != nil {
		r.onPeek()
	}
	return r.src.Peek()
}

func TestUnrelatedWindowAdoptionDoesNotInvokeOverriddenWindowReader(t *testing.T) {
	darkSig := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	var ctxB, ctxC *ui.Context
	var rootB, rootC ui.Reader[*theme.Tokens]
	peekInC, getInC := 0, 0
	armed := false

	readerB := &hookTokensReader{
		src: darkSig,
		onGet: func() {
			if armed && ctxC != nil && ui.Current() == ctxC {
				getInC++
			}
		},
		onPeek: func() {
			if armed && ctxC != nil && ui.Current() == ctxC {
				peekInC++
				theme.AdoptTokens(nil)
			}
		},
	}

	winB := testkit.New(t, func() {
		ctxB = ui.Current()
		theme.AdoptTokens(readerB)
		rootB = theme.TokensOf()
		ui.Watch(func() *theme.Tokens { return rootB.Get() }, func(_, _ *theme.Tokens) {})
	}, testkit.WithoutTheme())
	ctxB.SetTheme(theme.Theme(false))
	winB.Frame()

	armed = true
	var hasScopeC bool
	winC := testkit.New(t, func() {
		ctxC = ui.Current()
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		hasScopeC = theme.HasScope()
		rootC = theme.TokensOf()
	}, testkit.WithoutTheme())
	armed = false
	winC.Frame()

	if peekInC != 0 || getInC != 0 {
		t.Fatalf("unrelated Window C adoption invoked Window B's hidden reader: peek=%d get=%d", peekInC, getInC)
	}
	if !hasScopeC || !ui.Untrack(ctxC.Theme).Dark || rootC.Peek().Mode != theme.AppearanceDark {
		t.Fatalf("unrelated Window C adoption was disrupted: hasScope=%t dark=%t mode=%v",
			hasScopeC, ui.Untrack(ctxC.Theme).Dark, rootC.Peek().Mode)
	}
}

func TestReentrantAdoptTokensDuringSamplingAbortsOuterCommit(t *testing.T) {
	t.Run("reentrant-clear-direct-and-cross-window", func(t *testing.T) {
		darkTok := *theme.Resolve(theme.AppearanceDark, false)
		darkTok.ReduceMotion = true
		sourceB := ui.NewSignal(&darkTok)
		trigger, peekCount := false, 0
		readerB := &hookTokensReader{src: sourceB, onPeek: func() {
			if trigger {
				peekCount++
				if peekCount == 2 {
					theme.AdoptTokens(nil)
				}
			}
		}}
		winB, _, rootB := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return readerB })
		winB.Frame()

		trigger = true
		var ctxA *ui.Context
		var hasScopeAfter bool
		var tokA ui.Reader[*theme.Tokens]
		winA := testkit.New(t, func() {
			ctxA = ui.Current()
			theme.AdoptTokens(rootB)
			hasScopeAfter, tokA = theme.HasScope(), theme.TokensOf()
		}, testkit.WithoutTheme())
		trigger = false
		winA.Frame()
		if hasScopeAfter || ui.Untrack(ctxA.Theme).Dark || tokA.Peek().ReduceMotion {
			t.Fatalf("outer AdoptTokens did not abort cleanly after reentrant nil: hasScope=%t dark=%t reduce=%t",
				hasScopeAfter, ui.Untrack(ctxA.Theme).Dark, tokA.Peek().ReduceMotion)
		}
		sourceB.Set(theme.Resolve(theme.AppearanceBlack, false))
		frameAll(winB, winA)
		if ui.Untrack(ctxA.Theme).Dark {
			t.Fatal("stale watch from aborted AdoptTokens still updated Window A's native theme")
		}
	})

	t.Run("reentrant-replace-keeps-inner-successor", func(t *testing.T) {
		blackTok := *theme.Resolve(theme.AppearanceBlack, false)
		blackTok.ReduceMotion = true
		innerSrc := ui.NewSignal(&blackTok)
		outerSrc := ui.NewSignal(theme.Resolve(theme.AppearanceLight, false))
		replaced := false
		hook := &hookTokensReader{src: outerSrc, onPeek: func() {
			if !replaced {
				replaced = true
				theme.AdoptTokens(innerSrc)
			}
		}}
		h, ctx, tok := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return hook })
		h.Frame()
		if theme.ModeOf(ui.Untrack(ctx.Theme)) != theme.AppearanceBlack || tok.Peek().Mode != theme.AppearanceBlack || !tok.Peek().ReduceMotion {
			t.Fatalf("outer AdoptTokens clobbered inner replacement: native=%v semantic=%v reduce=%t",
				theme.ModeOf(ui.Untrack(ctx.Theme)), tok.Peek().Mode, tok.Peek().ReduceMotion)
		}
		outerSrc.Set(theme.Resolve(theme.AppearanceDark, false))
		h.Frame()
		if tok.Peek().Mode != theme.AppearanceBlack {
			t.Fatalf("aborted outer source updated window: mode=%v want Black", tok.Peek().Mode)
		}
		innerSrc.Set(theme.Resolve(theme.AppearanceDark, false))
		h.Frame()
		if tok.Peek().Mode != theme.AppearanceDark || theme.ModeOf(ui.Untrack(ctx.Theme)) != theme.AppearanceDark {
			t.Fatalf("inner replacement lost live subscription: semantic=%v native=%v", tok.Peek().Mode, theme.ModeOf(ui.Untrack(ctx.Theme)))
		}
	})

	t.Run("reentrant-second-peek-adopts-overridden-root", func(t *testing.T) {
		modeB := ui.NewSignal(theme.AppearanceDark)
		winB, ctxB, rootB := newModeWin(t, modeB, nil, nil)
		overrideWin(winB, ctxB, false)
		outerSrc := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))
		peekCount := 0
		hook := &hookTokensReader{src: outerSrc, onPeek: func() {
			peekCount++
			if peekCount == 2 {
				theme.AdoptTokens(rootB)
			}
		}}
		winA, ctxA, tokA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return hook })
		if gotNative, gotSem := theme.ModeOf(ui.Untrack(ctxA.Theme)), tokA.Peek().Mode; gotNative != theme.AppearanceLight || gotSem != theme.AppearanceLight {
			t.Fatalf("second-peek reentrant AdoptTokens(rootB) split native/semantic: native=%v semantic=%v want Light/Light", gotNative, gotSem)
		}
		outerSrc.Set(theme.Resolve(theme.AppearanceDark, false))
		winA.Frame()
		if gotNative, gotSem := theme.ModeOf(ui.Untrack(ctxA.Theme)), tokA.Peek().Mode; gotNative != theme.AppearanceLight || gotSem != theme.AppearanceLight {
			t.Fatalf("after outerSrc change, Window A drifted: native=%v semantic=%v want Light/Light", gotNative, gotSem)
		}
		modeB.Set(theme.AppearanceBlack)
		frameAll(winB, winA)
		if gotNative, gotSem := theme.ModeOf(ui.Untrack(ctxA.Theme)), tokA.Peek().Mode; gotNative != theme.AppearanceBlack || gotSem != theme.AppearanceBlack {
			t.Fatalf("Window A did not follow republished Window B: native=%v semantic=%v want Black/Black", gotNative, gotSem)
		}
	})
}

func TestColdMemoRejectedCycleDoesNotCacheFallback(t *testing.T) {
	darkReduced := *theme.Resolve(theme.AppearanceDark, false)
	darkReduced.ReduceMotion = true
	source := ui.NewSignal(&darkReduced)
	var root ui.Reader[*theme.Tokens]
	var memo *ui.Memo[*theme.Tokens]
	h := testkit.New(t, func() {
		ctx := ui.Current()
		theme.AdoptTokens(source)
		root = theme.TokensOf()
		before := ui.Untrack(ctx.Theme)
		memo = ui.NewMemo(func() *theme.Tokens { return root.Get() })
		theme.AdoptTokens(memo)
		if ui.Untrack(ctx.Theme) != before {
			t.Error("rejected cold-memo cycle mutated native theme pointer")
		}
	}, testkit.WithoutTheme())
	h.Frame()
	if !root.Peek().ReduceMotion {
		t.Fatal("original root lost ReduceMotion binding")
	}
	if !memo.Peek().ReduceMotion {
		t.Fatalf("cold memo cached fallback after cycle rejection: got ReduceMotion=%t want true", memo.Peek().ReduceMotion)
	}
}

func TestIndependentEqualPublicationNotSuppressedByRemoteProbe(t *testing.T) {
	for _, warm := range []bool{false, true} {
		for _, mode := range []string{"same-window-watch", "outside-window-get"} {
			t.Run(fmt.Sprintf("warm=%t/%s", warm, mode), func(t *testing.T) {
				tryCycle := ui.NewSignal(false)
				var rootC ui.Reader[*theme.Tokens]
				winC := testkit.New(t, func() {
					theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
					rootC = theme.TokensOf()
					ui.Show(tryCycle, func() {
						m := ui.NewMemo(func() *theme.Tokens { return rootC.Get() })
						if warm {
							_ = m.Peek()
						}
						theme.AdoptTokens(m)
					})
				}, testkit.WithoutTheme())

				sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
				var ctxU *ui.Context
				winU := testkit.New(t, func() {
					ctxU = ui.Current()
					theme.AdoptTokens(ui.NewMemo(func() *theme.Tokens { return sigU.Get() }))
					if mode == "same-window-watch" {
						ui.Watch(func() *theme.Tokens { return rootC.Get() }, func(_, _ *theme.Tokens) {})
					}
				}, testkit.WithoutTheme())
				overrideWin(winU, ctxU, false)

				if mode == "outside-window-get" {
					_ = rootC.Get()
				}
				tryCycle.Set(true)
				winC.Frame()
				if mode == "outside-window-get" {
					_ = rootC.Get()
				}
				idleFrames(100, winC, winU)
				next := *theme.Resolve(theme.AppearanceDark, false)
				sigU.Set(&next)
				winU.Frame()
				if !ui.Untrack(ctxU.Theme).Dark {
					t.Fatalf("first equal-value publication on independent Window U was suppressed (warm=%t mode=%s)", warm, mode)
				}
			})
		}
	}
}

func TestMultiLayerAlternatingOverridePreservedOnCycleRejection(t *testing.T) {
	for _, layers := range []int{2, 5} {
		t.Run(fmt.Sprintf("layers=%d", layers), func(t *testing.T) {
			modeC, adoptA := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
			var rootA ui.Reader[*theme.Tokens]
			winC, ctxC, rootC := newModeWin(t, modeC, adoptA, func(ui.Reader[*theme.Tokens]) { theme.AdoptTokens(rootA) })
			wins, ctxs, roots := []*testkit.Harness{winC}, []*ui.Context{ctxC}, []ui.Reader[*theme.Tokens]{rootC}
			wantPtrs, wantModes := []*ui.Theme{ui.Untrack(ctxC.Theme)}, []theme.AppearanceMode{theme.AppearanceDark}

			prevRoot := rootC
			for i := range layers {
				src, first := prevRoot, i == 0
				w, c, r := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					m := ui.NewMemo(func() *theme.Tokens {
						next := *src.Get()
						if first {
							next.ReduceMotion = true
						}
						return &next
					})
					_ = m.Peek()
					return m
				})
				ov := overrideWin(w, c, i%2 == 1)
				mode := theme.AppearanceLight
				if i%2 == 1 {
					mode = theme.AppearanceDark
				}
				wins, ctxs, roots = append(wins, w), append(ctxs, c), append(roots, r)
				wantPtrs, wantModes = append(wantPtrs, ov), append(wantModes, mode)
				prevRoot = r
			}
			winA, ctxA, tokA := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmCopyMemo(prevRoot) })
			rootA = tokA
			wins, ctxs, roots = append(wins, winA), append(ctxs, ctxA), append(roots, rootA)
			wantPtrs, wantModes = append(wantPtrs, ui.Untrack(ctxA.Theme)), append(wantModes, wantModes[len(wantModes)-1])

			adoptA.Set(true)
			winC.Frame()
			checkAll := func(stage string) {
				t.Helper()
				for i := range wins {
					if got := ui.Untrack(ctxs[i].Theme); got != wantPtrs[i] {
						t.Fatalf("%s: window %d native pointer changed: got=%p dark=%t want=%p", stage, i, got, got.Dark, wantPtrs[i])
					}
					if got := roots[i].Peek().Mode; got != wantModes[i] {
						t.Fatalf("%s: window %d mode=%v want=%v", stage, i, got, wantModes[i])
					}
				}
			}
			checkAll("after-rejection")
			idleFrames(100, wins...)
			checkAll("after-100-idle-frames")
			modeC.Set(theme.AppearanceBlack)
			frameAll(wins...)
			for i := range wins {
				if roots[i].Peek().Mode != theme.AppearanceBlack || theme.ModeOf(ui.Untrack(ctxs[i].Theme)) != theme.AppearanceBlack {
					t.Fatalf("after modeC->Black: window %d semantic=%v native=%v want Black", i, roots[i].Peek().Mode, theme.ModeOf(ui.Untrack(ctxs[i].Theme)))
				}
			}
		})
	}
}

type staticTokensReader struct{ tok *theme.Tokens }

func (r *staticTokensReader) Get() *theme.Tokens  { return r.tok }
func (r *staticTokensReader) Peek() *theme.Tokens { return r.tok }

func TestSupersededWatchReleasesOldTokens(t *testing.T) {
	replace := ui.NewSignal(false)
	var weakTok weak.Pointer[theme.Tokens]
	h := testkit.New(t, func() {
		next := *theme.Resolve(theme.AppearanceDark, false)
		weakTok = weak.Make(&next)
		theme.AdoptTokens(&staticTokensReader{tok: &next})
		ui.Show(replace, func() { theme.Adopt(ui.NewSignal(theme.AppearanceBlack)) })
	}, testkit.WithoutTheme())
	h.Frame()
	replace.Set(true)
	for range 10 {
		h.Frame()
		runtime.GC()
	}
	runtime.KeepAlive(h)
	if weakTok.Value() != nil {
		t.Fatal("superseded WatchSnapshot closure retained old *theme.Tokens across GC")
	}
}

func TestSiblingBranchOverridePreservedOnCycleRejection(t *testing.T) {
	for _, kind := range []string{"warm-memo", "cross-window-rootA"} {
		t.Run(kind, func(t *testing.T) {
			modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
			var rootA ui.Reader[*theme.Tokens]
			winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
				if kind == "warm-memo" {
					theme.AdoptTokens(warmCopyMemo(r))
				} else {
					theme.AdoptTokens(rootA)
				}
			})
			var winA *testkit.Harness
			if kind == "cross-window-rootA" {
				winA, _, rootA = newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmCopyMemo(rootC) })
			}
			winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(rootC) })
			lightU := overrideWin(winU, ctxU, false)
			winV, ctxV, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(rootU) })
			darkV := overrideWin(winV, ctxV, true)

			tryCycle.Set(true)
			winC.Frame()
			if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
				t.Fatalf("after C.Frame: sibling U lost Light override: got=%p dark=%t want=%p", got, got.Dark, lightU)
			}
			if got := ui.Untrack(ctxV.Theme); got != darkV || !got.Dark {
				t.Fatalf("after C.Frame: chained sibling V lost Dark override: got=%p dark=%t want=%p", got, got.Dark, darkV)
			}
			idleFrames(100, winC, winU, winV, winA)
			if ui.Untrack(ctxU.Theme) != lightU || ui.Untrack(ctxV.Theme) != darkV {
				t.Fatalf("after 100 idle frames: sibling overrides drifted: U_dark=%t V_dark=%t", ui.Untrack(ctxU.Theme).Dark, ui.Untrack(ctxV.Theme).Dark)
			}
			if winC.FrameRequested() || winU.FrameRequested() || winV.FrameRequested() {
				t.Fatalf("unexpected pending frame requests after settle: C=%t U=%t V=%t", winC.FrameRequested(), winU.FrameRequested(), winV.FrameRequested())
			}
			modeC.Set(theme.AppearanceBlack)
			frameAll(winC, winU, winV)
			if rootU.Peek().Mode != theme.AppearanceBlack || rootV.Peek().Mode != theme.AppearanceBlack {
				t.Fatalf("after modeC->Black: U=%v V=%v want Black/Black", rootU.Peek().Mode, rootV.Peek().Mode)
			}
		})
	}
}

type mixedTokensReader struct {
	rootC ui.Reader[*theme.Tokens]
	sigU  *ui.Signal[*theme.Tokens]
}

func (r *mixedTokensReader) Get() *theme.Tokens {
	if r.rootC.Get().ReduceMotion {
		return theme.Resolve(theme.AppearanceBlack, false)
	}
	return r.sigU.Get()
}
func (r *mixedTokensReader) Peek() *theme.Tokens {
	if r.rootC.Peek().ReduceMotion {
		return theme.Resolve(theme.AppearanceBlack, false)
	}
	return r.sigU.Peek()
}

func TestMixedCustomReaderRestoresOnFirstEqualPublication(t *testing.T) {
	for _, kind := range []string{"cold-memo", "warm-memo", "cross-window-rootA"} {
		t.Run(kind, func(t *testing.T) {
			sigC, tryCycle := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)), ui.NewSignal(false)
			var rootC, rootA ui.Reader[*theme.Tokens]
			winC := testkit.New(t, func() {
				theme.AdoptTokens(sigC)
				rootC = theme.TokensOf()
				ui.Show(tryCycle, func() {
					switch kind {
					case "cold-memo":
						theme.AdoptTokens(ui.NewMemo(func() *theme.Tokens { return rootC.Get() }))
					case "warm-memo":
						theme.AdoptTokens(warmCopyMemo(rootC))
					default:
						theme.AdoptTokens(rootA)
					}
				})
			}, testkit.WithoutTheme())
			var winA *testkit.Harness
			if kind == "cross-window-rootA" {
				winA, _, rootA = newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmCopyMemo(rootC) })
			}

			sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
			winU, ctxU, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return &mixedTokensReader{rootC: rootC, sigU: sigU} })
			overrideWin(winU, ctxU, false)

			tryCycle.Set(true)
			winC.Frame()
			idleFrames(100, winC, winU, winA)
			if ui.Untrack(ctxU.Theme).Dark {
				t.Fatal("mixed reader lost Light override before real sigU publication")
			}
			for attempt := 1; attempt <= 3; attempt++ {
				if attempt > 1 {
					overrideWin(winU, ctxU, false)
				}
				next := *theme.Resolve(theme.AppearanceDark, false)
				sigU.Set(&next)
				winU.Frame()
				if !ui.Untrack(ctxU.Theme).Dark {
					t.Fatalf("attempt %d: equal-value sigU publication was swallowed after %s rejection", attempt, kind)
				}
			}
			reduced := *theme.Resolve(theme.AppearanceDark, false)
			reduced.ReduceMotion = true
			sigC.Set(&reduced)
			frameAll(winC, winU)
			if theme.ModeOf(ui.Untrack(ctxU.Theme)) != theme.AppearanceBlack {
				t.Fatalf("mixed reader failed to follow rootC ReduceMotion->Black: got %v", theme.ModeOf(ui.Untrack(ctxU.Theme)))
			}
		})
	}
}

func TestWatchSamplePanicDoesNotLeakProbeStack(t *testing.T) {
	darkSig := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	for i := range 2 {
		arm := ui.NewSignal(false)
		testkit.New(t, func() {
			ui.Show(arm, func() {
				theme.AdoptTokens(&hookTokensReader{src: darkSig, onGet: func() { panic("business") }})
			})
		}, testkit.WithoutTheme())
		if caught := recoverPanic(func() { arm.Set(true) }); caught != "business" {
			t.Fatalf("window %d: recovered panic = %v, want \"business\"", i, caught)
		}
	}

	modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
	winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) { theme.AdoptTokens(warmCopyMemo(r)) })
	winU, ctxU, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(rootC) })
	lightU := overrideWin(winU, ctxU, false)

	sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	var ctxW *ui.Context
	winW := testkit.New(t, func() {
		ctxW = ui.Current()
		theme.AdoptTokens(ui.NewMemo(func() *theme.Tokens { return sigW.Get() }))
		rootW := theme.TokensOf()
		ui.Watch(func() *theme.Tokens { return rootW.Get() }, func(_, _ *theme.Tokens) {})
	}, testkit.WithoutTheme())
	overrideWin(winW, ctxW, false)

	tryCycle.Set(true)
	_ = rootC.Get()
	winC.Frame()
	if ui.Untrack(ctxU.Theme) != lightU {
		t.Fatal("leaked probe stack prevented sibling override preservation after Watch sample panics")
	}
	next := *theme.Resolve(theme.AppearanceDark, false)
	sigW.Set(&next)
	winW.Frame()
	if !ui.Untrack(ctxW.Theme).Dark {
		t.Fatal("leaked probe stack suppressed independent equal-value publication after Watch sample panics")
	}
}

func TestSecondPeekCycleThenPanicInvalidatesFallbackCache(t *testing.T) {
	for _, mountA := range []bool{true, false} {
		name := "standalone-memo"
		if mountA {
			name = "mounted-on-A"
		}
		t.Run(name, func(t *testing.T) {
			darkReduced := *theme.Resolve(theme.AppearanceDark, false)
			darkReduced.ReduceMotion = true
			sigC, tryCycle := ui.NewSignal(&darkReduced), ui.NewSignal(false)
			var rootC, rootA, reader ui.Reader[*theme.Tokens]
			winC := testkit.New(t, func() {
				theme.AdoptTokens(sigC)
				rootC = theme.TokensOf()
				ui.Show(tryCycle, func() { theme.AdoptTokens(reader) })
			}, testkit.WithoutTheme())

			var m *ui.Memo[*theme.Tokens]
			var winA *testkit.Harness
			if mountA {
				winA, _, rootA = newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { m = warmCopyMemo(rootC); return m })
			} else {
				m = warmCopyMemo(rootC)
			}
			peekCount := 0
			reader = &hookTokensReader{src: m, onPeek: func() {
				peekCount++
				if peekCount == 2 {
					_ = m.Peek()
					panic("business")
				}
			}}

			if caught := recoverPanic(func() { tryCycle.Set(true) }); caught != "business" {
				t.Fatalf("recovered panic = %v, want \"business\"", caught)
			}
			if peekCount != 2 {
				t.Fatalf("panicking reader Peek count = %d, want 2 (cleanup must not re-invoke panicking reader)", peekCount)
			}
			idleFrames(100, winC, winA)
			if !rootC.Peek().ReduceMotion {
				t.Fatal("Window C lost ReduceMotion after second-peek panic")
			}
			if !m.Peek().ReduceMotion {
				t.Fatal("surviving Memo cached fallback ReduceMotion=false after second-peek cycle panic")
			}
			if mountA && !rootA.Peek().ReduceMotion {
				t.Fatal("Window A cached fallback ReduceMotion=false after second-peek cycle panic")
			}
		})
	}
}
