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

func TestIndependentMemoNotSuppressedAcrossProbeInterleavings(t *testing.T) {
	for _, chain := range []string{"rootU-chain", "direct-memoU-chain"} {
		for _, mode := range []string{
			"before-C-frame",
			"after-C-frame-and-outside-rootU-get",
			"same-batch-cycle-then-publish",
			"same-batch-publish-then-cycle",
		} {
			t.Run(chain+"/"+mode, func(t *testing.T) {
				modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
				sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
				var rootC ui.Reader[*theme.Tokens]
				winC := testkit.New(t, func() {
					theme.Adopt(modeC)
					rootC = theme.TokensOf()
					ui.Show(tryCycle, func() { theme.AdoptTokens(warmCopyMemo(rootC)) })
					ui.Button("BatchGo").OnClick(func() {
						next := *theme.Resolve(theme.AppearanceDark, false)
						if mode == "same-batch-publish-then-cycle" {
							sigW.Set(&next)
							tryCycle.Set(true)
						} else {
							tryCycle.Set(true)
							sigW.Set(&next)
						}
					})
				}, testkit.WithoutTheme())

				var memoU *ui.Memo[*theme.Tokens]
				winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					memoU = warmReduceMotionMemo(rootC)
					return memoU
				})
				lightU := overrideWin(winU, ctxU, false)

				winV, ctxV, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					if chain == "direct-memoU-chain" {
						return warmCopyMemo(memoU)
					}
					return warmReduceMotionMemo(rootU)
				})
				lightV := overrideWin(winV, ctxV, false)

				winW, ctxW, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmCopyMemo(sigW)
				})
				overrideWin(winW, ctxW, false)

				switch mode {
				case "before-C-frame":
					tryCycle.Set(true)
					next := *theme.Resolve(theme.AppearanceDark, false)
					sigW.Set(&next)
					winW.Frame()
				case "after-C-frame-and-outside-rootU-get":
					tryCycle.Set(true)
					winC.Frame()
					idleFrames(100, winC, winU, winV, winW)
					_ = rootU.Get()
					next := *theme.Resolve(theme.AppearanceDark, false)
					sigW.Set(&next)
					winW.Frame()
				default:
					winC.MustClick("BatchGo")
					winW.Frame()
				}

				if !ui.Untrack(ctxW.Theme).Dark {
					t.Fatalf("%s/%s: independent Window W failed to restore Dark on first equal-value publication", chain, mode)
				}
				if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
					t.Fatalf("%s/%s: sibling U lost Light override: got=%p dark=%t want=%p", chain, mode, got, got.Dark, lightU)
				}
				if got := ui.Untrack(ctxV.Theme); got != lightV || got.Dark {
					t.Fatalf("%s/%s: chained sibling V lost Light override: got=%p dark=%t want=%p", chain, mode, got, got.Dark, lightV)
				}

				idleFrames(100, winC, winU, winV, winW)
				if !ui.Untrack(ctxW.Theme).Dark {
					t.Fatalf("%s/%s: Window W drifted from Dark after 100 idle frames", chain, mode)
				}
				if ui.Untrack(ctxU.Theme) != lightU || ui.Untrack(ctxV.Theme) != lightV {
					t.Fatalf("%s/%s: sibling overrides drifted after 100 idle frames: U_dark=%t V_dark=%t",
						chain, mode, ui.Untrack(ctxU.Theme).Dark, ui.Untrack(ctxV.Theme).Dark)
				}

				modeC.Set(theme.AppearanceBlack)
				frameAll(winC, winU, winV, winW)
				if rootC.Peek().Mode != theme.AppearanceBlack || rootU.Peek().Mode != theme.AppearanceBlack || rootV.Peek().Mode != theme.AppearanceBlack {
					t.Fatalf("%s/%s: after modeC->Black: C=%v U=%v V=%v want Black",
						chain, mode, rootC.Peek().Mode, rootU.Peek().Mode, rootV.Peek().Mode)
				}
			})
		}
	}
}

func TestLastWithTokensWindowCloseReleasesDetachedProbeAndContext(t *testing.T) {
	sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	winW, ctxW, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
		return warmCopyMemo(sigW)
	})
	overrideWin(winW, ctxW, false)

	var weakWinC weak.Pointer[testkit.Harness]
	var weakCtxC weak.Pointer[ui.Context]

	t.Run("ephemeral-with-tokens-window", func(t *testing.T) {
		seedRoot, tryCycle := ui.NewSignal(true), ui.NewSignal(false)
		var root ui.Reader[*theme.Tokens]
		var ctxC *ui.Context
		winC := testkit.New(t, func() {
			ctxC = ui.Current()
			ui.Show(seedRoot, func() {
				theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
				root = theme.TokensOf()
			})
			theme.WithTokens(ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false)), func() {
				ui.Box()
			})
			ui.Show(tryCycle, func() {
				theme.AdoptTokens(warmCopyMemo(root))
			})
		}, testkit.WithoutTheme())
		weakWinC = weak.Make(winC)
		weakCtxC = weak.Make(ctxC)

		seedRoot.Set(false)
		winC.Frame()
		tryCycle.Set(true)
		_ = root.Get()
		// Deliberately skip winC.Frame() so close runs while probe clear is still pending.
	})

	for range 10 {
		winW.Frame()
		runtime.GC()
	}

	if got := theme.ActiveScopeCount(); got != 1 {
		t.Fatalf("ActiveScopeCount after closing ephemeral window = %d, want 1", got)
	}
	if weakWinC.Value() != nil || weakCtxC.Value() != nil {
		t.Fatalf("closed window retained after last WithTokens unmount: win=%t ctx=%t",
			weakWinC.Value() != nil, weakCtxC.Value() != nil)
	}

	next := *theme.Resolve(theme.AppearanceDark, false)
	sigW.Set(&next)
	winW.Frame()
	if !ui.Untrack(ctxW.Theme).Dark {
		t.Fatal("independent Window W failed to restore Dark after closed window's detached probe")
	}
}

type dynamicMixedReader struct {
	remote *ui.Signal[ui.Reader[*theme.Tokens]]
	sigU   *ui.Signal[*theme.Tokens]
}

func (r *dynamicMixedReader) Get() *theme.Tokens {
	if rem := r.remote.Get(); rem != nil && rem.Get().ReduceMotion {
		return theme.Resolve(theme.AppearanceBlack, false)
	}
	return r.sigU.Get()
}

func (r *dynamicMixedReader) Peek() *theme.Tokens {
	if rem := r.remote.Peek(); rem != nil && rem.Peek().ReduceMotion {
		return theme.Resolve(theme.AppearanceBlack, false)
	}
	return r.sigU.Peek()
}

func TestLongLivedWatchDoesNotRetainClosedProbeWindows(t *testing.T) {
	t.Run("independent-watch-across-100-closed-windows", func(t *testing.T) {
		sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
		winW, ctxW, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
			return warmCopyMemo(sigW)
		})
		overrideWin(winW, ctxW, false)

		weakWins := make([]weak.Pointer[testkit.Harness], 0, 100)
		weakCtxs := make([]weak.Pointer[ui.Context], 0, 100)
		for i := range 100 {
			t.Run(fmt.Sprintf("c-%03d", i), func(t *testing.T) {
				tryCycle := ui.NewSignal(false)
				var rootC ui.Reader[*theme.Tokens]
				var ctxC *ui.Context
				winC := testkit.New(t, func() {
					ctxC = ui.Current()
					theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
					rootC = theme.TokensOf()
					ui.Show(tryCycle, func() { theme.AdoptTokens(warmCopyMemo(rootC)) })
				}, testkit.WithoutTheme())
				weakWins = append(weakWins, weak.Make(winC))
				weakCtxs = append(weakCtxs, weak.Make(ctxC))

				tryCycle.Set(true)
				_ = rootC.Get()

				next := *theme.Resolve(theme.AppearanceDark, false)
				sigW.Set(&next)
				winW.Frame()
				if !ui.Untrack(ctxW.Theme).Dark {
					t.Fatalf("iteration %d: independent Window W suppressed equal-value publication", i)
				}
				overrideWin(winW, ctxW, false)
			})
		}

		idleFrames(100, winW)
		for range 10 {
			runtime.GC()
		}
		aliveWins, aliveCtxs := 0, 0
		for i := range weakWins {
			if weakWins[i].Value() != nil {
				aliveWins++
			}
			if weakCtxs[i].Value() != nil {
				aliveCtxs++
			}
		}
		if aliveWins != 0 || aliveCtxs != 0 {
			t.Fatalf("independent long-lived Watch retained closed probe windows: wins=%d/100 ctxs=%d/100", aliveWins, aliveCtxs)
		}

		next := *theme.Resolve(theme.AppearanceDark, false)
		sigW.Set(&next)
		winW.Frame()
		if !ui.Untrack(ctxW.Theme).Dark {
			t.Fatal("independent Window W stopped restoring Dark after 100 closed probe windows")
		}
	})

	t.Run("mixed-watch-across-20-closed-windows", func(t *testing.T) {
		remoteSig := ui.NewSignal[ui.Reader[*theme.Tokens]](nil)
		sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
		winU, ctxU, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
			return &dynamicMixedReader{remote: remoteSig, sigU: sigU}
		})
		overrideWin(winU, ctxU, false)

		weakWins := make([]weak.Pointer[testkit.Harness], 0, 20)
		weakCtxs := make([]weak.Pointer[ui.Context], 0, 20)
		for i := range 20 {
			t.Run(fmt.Sprintf("mixed-c-%02d", i), func(t *testing.T) {
				tryCycle := ui.NewSignal(false)
				var rootC ui.Reader[*theme.Tokens]
				var ctxC *ui.Context
				winC := testkit.New(t, func() {
					ctxC = ui.Current()
					theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
					rootC = theme.TokensOf()
					ui.Show(tryCycle, func() { theme.AdoptTokens(warmCopyMemo(rootC)) })
				}, testkit.WithoutTheme())
				weakWins = append(weakWins, weak.Make(winC))
				weakCtxs = append(weakCtxs, weak.Make(ctxC))

				remoteSig.Set(rootC)
				winU.Frame()
				tryCycle.Set(true)
				winC.Frame()
				winU.Frame()
				if ui.Untrack(ctxU.Theme).Dark {
					t.Fatalf("iteration %d: mixed Window U lost Light override on remote probe", i)
				}

				next := *theme.Resolve(theme.AppearanceDark, false)
				sigU.Set(&next)
				winU.Frame()
				if !ui.Untrack(ctxU.Theme).Dark {
					t.Fatalf("iteration %d: mixed Window U swallowed first equal-value publication", i)
				}
				overrideWin(winU, ctxU, false)
				remoteSig.Set(nil)
				winU.Frame()
			})
		}

		for range 10 {
			winU.Frame()
			runtime.GC()
		}
		aliveWins, aliveCtxs := 0, 0
		for i := range weakWins {
			if weakWins[i].Value() != nil {
				aliveWins++
			}
			if weakCtxs[i].Value() != nil {
				aliveCtxs++
			}
		}
		if aliveWins != 0 || aliveCtxs != 0 {
			t.Fatalf("mixed long-lived Watch retained closed probe windows via seenProbe/lastProbeSig: wins=%d/20 ctxs=%d/20", aliveWins, aliveCtxs)
		}

		next := *theme.Resolve(theme.AppearanceDark, false)
		sigU.Set(&next)
		winU.Frame()
		if !ui.Untrack(ctxU.Theme).Dark {
			t.Fatal("mixed Window U failed to restore Dark after 20 closed probe windows")
		}
	})
}

func TestSiblingDirtyMemoPanicIsolatedFromCycleAdoption(t *testing.T) {
	t.Run("step-a-dirty-unrelated-memo", func(t *testing.T) {
		modeC, showBlack := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		dirtyW := ui.NewSignal(false)
		var rootC ui.Reader[*theme.Tokens]
		var innerCaught any

		winC := testkit.New(t, func() {
			theme.Adopt(modeC)
			rootC = theme.TokensOf()
			ui.Show(showBlack, func() {
				innerCaught = recoverPanic(func() {
					theme.Adopt(ui.NewSignal(theme.AppearanceBlack))
				})
			})
			ui.Button("Go").OnClick(func() {
				showBlack.Set(true)
				dirtyW.Set(true)
			})
		}, testkit.WithoutTheme())

		var memoW *ui.Memo[*theme.Tokens]
		testkit.New(t, func() {
			memoW = ui.NewMemo(func() *theme.Tokens {
				if dirtyW.Get() {
					panic("other-business")
				}
				return theme.Resolve(theme.AppearanceDark, false)
			})
			_ = memoW.Peek()
			theme.AdoptTokens(memoW)
		}, testkit.WithoutTheme())

		outerCaught := recoverPanic(func() { winC.MustClick("Go") })
		if innerCaught != nil {
			t.Fatalf("unrelated dirty Memo interrupted Window C's Adopt: innerCaught=%v", innerCaught)
		}
		if got := rootC.Peek().Mode; got != theme.AppearanceBlack {
			t.Fatalf("Window C did not adopt Black: mode=%v", got)
		}
		if outerCaught != "other-business" {
			t.Fatalf("outer handler caught = %v, want \"other-business\"", outerCaught)
		}
		if got := recoverPanic(func() { _ = memoW.Peek() }); got != "other-business" {
			t.Fatalf("memoW.Peek() caught = %v, want \"other-business\"", got)
		}
	})

	t.Run("step-c-probed-memo-panics", func(t *testing.T) {
		modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
		var rootC ui.Reader[*theme.Tokens]
		var innerCaught any
		armed := false

		testkit.New(t, func() {
			theme.Adopt(modeC)
			rootC = theme.TokensOf()
			ui.Show(tryCycle, func() {
				innerCaught = recoverPanic(func() {
					theme.AdoptTokens(warmCopyMemo(rootC))
				})
			})
		}, testkit.WithoutTheme())

		var memoW *ui.Memo[*theme.Tokens]
		testkit.New(t, func() {
			memoW = ui.NewMemo(func() *theme.Tokens {
				tok := rootC.Get()
				if armed {
					panic("other-business")
				}
				next := *tok
				next.ReduceMotion = true
				return &next
			})
			_ = memoW.Peek()
			theme.AdoptTokens(memoW)
		}, testkit.WithoutTheme())

		armed = true
		outerCaught := recoverPanic(func() { tryCycle.Set(true) })
		if innerCaught != nil {
			t.Fatalf("probed sibling Memo panic leaked into Window C's AdoptTokens: innerCaught=%v", innerCaught)
		}
		if outerCaught != "other-business" {
			t.Fatalf("outer flush caught = %v, want \"other-business\"", outerCaught)
		}
		if got := recoverPanic(func() { _ = memoW.Peek() }); got != "other-business" {
			t.Fatalf("memoW.Peek() caught = %v, want \"other-business\"", got)
		}
	})

	t.Run("stacked-second-peek-and-sibling-panic", func(t *testing.T) {
		darkReduced := *theme.Resolve(theme.AppearanceDark, false)
		darkReduced.ReduceMotion = true
		sigC, tryCycle := ui.NewSignal(&darkReduced), ui.NewSignal(false)
		var rootC, reader ui.Reader[*theme.Tokens]
		var innerCaught any
		armed := false
		peekCount := 0

		testkit.New(t, func() {
			theme.AdoptTokens(sigC)
			rootC = theme.TokensOf()
			ui.Show(tryCycle, func() {
				innerCaught = recoverPanic(func() {
					theme.AdoptTokens(reader)
				})
			})
		}, testkit.WithoutTheme())

		var memoW *ui.Memo[*theme.Tokens]
		testkit.New(t, func() {
			memoW = ui.NewMemo(func() *theme.Tokens {
				tok := rootC.Get()
				if armed {
					panic("W-business")
				}
				next := *tok
				return &next
			})
			_ = memoW.Peek()
			theme.AdoptTokens(memoW)
		}, testkit.WithoutTheme())

		m := warmCopyMemo(rootC)
		reader = &hookTokensReader{src: m, onPeek: func() {
			peekCount++
			if peekCount == 2 {
				_ = m.Peek()
				panic("C-business")
			}
		}}

		armed = true
		outerCaught := recoverPanic(func() { tryCycle.Set(true) })
		if peekCount != 2 {
			t.Fatalf("Window C reader Peek count = %d, want 2", peekCount)
		}
		if innerCaught != "C-business" {
			t.Fatalf("Window C inner panic = %v, want \"C-business\" (sibling panic must not overwrite it)", innerCaught)
		}
		if outerCaught != "W-business" {
			t.Fatalf("outer flush caught = %v, want \"W-business\"", outerCaught)
		}
		if got := recoverPanic(func() { _ = memoW.Peek() }); got != "W-business" {
			t.Fatalf("memoW.Peek() caught = %v, want \"W-business\"", got)
		}
	})
}

func TestIndependentPublicationBetweenProbeSnapshotsNotSuppressed(t *testing.T) {
	for _, chain := range []string{"rootU-chain", "direct-memoU-chain"} {
		for _, publishOnPeek := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("%s/peek-%d", chain, publishOnPeek), func(t *testing.T) {
				modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
				sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
				peekCount := 0
				winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
					hook := &hookTokensReader{
						src: warmCopyMemo(r),
						onPeek: func() {
							peekCount++
							if peekCount == publishOnPeek {
								next := *sigW.Peek()
								sigW.Set(&next)
							}
						},
					}
					theme.AdoptTokens(hook)
				})

				var memoU *ui.Memo[*theme.Tokens]
				winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					memoU = warmReduceMotionMemo(rootC)
					return memoU
				})
				lightU := overrideWin(winU, ctxU, false)

				winV, ctxV, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					if chain == "direct-memoU-chain" {
						return warmCopyMemo(memoU)
					}
					return warmReduceMotionMemo(rootU)
				})
				lightV := overrideWin(winV, ctxV, false)

				winW, ctxW, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmCopyMemo(sigW)
				})
				overrideWin(winW, ctxW, false)

				tryCycle.Set(true)
				idleFrames(100, winC, winU, winV, winW)

				if peekCount != 3 {
					t.Fatalf("hook Peek count = %d, want 3", peekCount)
				}
				if !ui.Untrack(ctxW.Theme).Dark {
					t.Fatalf("%s/peek-%d: independent Window W equal-value publication during probe was suppressed", chain, publishOnPeek)
				}
				if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
					t.Fatalf("%s/peek-%d: sibling U lost Light override: got=%p dark=%t want=%p", chain, publishOnPeek, got, got.Dark, lightU)
				}
				if got := ui.Untrack(ctxV.Theme); got != lightV || got.Dark {
					t.Fatalf("%s/peek-%d: chained sibling V lost Light override: got=%p dark=%t want=%p", chain, publishOnPeek, got, got.Dark, lightV)
				}

				modeC.Set(theme.AppearanceBlack)
				frameAll(winC, winU, winV, winW)
				if rootC.Peek().Mode != theme.AppearanceBlack || rootU.Peek().Mode != theme.AppearanceBlack || rootV.Peek().Mode != theme.AppearanceBlack {
					t.Fatalf("%s/peek-%d: after modeC->Black: C=%v U=%v V=%v want Black",
						chain, publishOnPeek, rootC.Peek().Mode, rootU.Peek().Mode, rootV.Peek().Mode)
				}
			})
		}
	}
}

func TestUnadoptedDetachedProbeCloseDoesNotSwallowOtherWindowMixedPublish(t *testing.T) {
	t.Run("single-unadopted-window-close-without-frame", func(t *testing.T) {
		seedD := ui.NewSignal(true)
		var rootD ui.Reader[*theme.Tokens]
		winD := testkit.New(t, func() {
			ui.Show(seedD, func() {
				theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
				rootD = theme.TokensOf()
			})
		}, testkit.WithoutTheme())
		seedD.Set(false)
		winD.Frame()

		remoteSig := ui.NewSignal[ui.Reader[*theme.Tokens]](nil)
		sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
		var ctxU *ui.Context
		winU := testkit.New(t, func() {
			ctxU = ui.Current()
			theme.AdoptTokens(&dynamicMixedReader{remote: remoteSig, sigU: sigU})
			ui.Button("BindAndPublish").OnClick(func() {
				remoteSig.Set(rootD)
				next := *theme.Resolve(theme.AppearanceDark, false)
				sigU.Set(&next)
			})
		}, testkit.WithoutTheme())
		overrideWin(winU, ctxU, false)

		t.Run("ephemeral-unadopted-C", func(t *testing.T) {
			winC, _, seedC, tryC := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
				theme.AdoptTokens(warmCopyMemo(root))
			})
			seedC.Set(false)
			winC.Frame()
			tryC.Set(true)
			// Deliberately close winC without calling winC.Frame().
		})

		for range 10 {
			runtime.GC()
		}
		idleFrames(100, winD, winU)
		if got := theme.ActiveScopeCount(); got != 1 {
			t.Fatalf("ActiveScopeCount after closing unadopted window = %d, want 1", got)
		}

		winU.MustClick("BindAndPublish")
		idleFrames(100, winU)
		if !ui.Untrack(ctxU.Theme).Dark {
			t.Fatal("stale detached probe from closed unadopted Window C swallowed Window U's first mixed equal-value publication")
		}
	})

	for _, reverse := range []bool{false, true} {
		name := "two-unadopted-windows-forward-close"
		if reverse {
			name = "two-unadopted-windows-reverse-close"
		}
		t.Run(name, func(t *testing.T) {
			seedD := ui.NewSignal(true)
			var rootD ui.Reader[*theme.Tokens]
			winD := testkit.New(t, func() {
				ui.Show(seedD, func() {
					theme.AdoptTokens(ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)))
					rootD = theme.TokensOf()
				})
			}, testkit.WithoutTheme())
			seedD.Set(false)
			winD.Frame()

			remoteSig := ui.NewSignal[ui.Reader[*theme.Tokens]](nil)
			sigU := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
			var ctxU *ui.Context
			winU := testkit.New(t, func() {
				ctxU = ui.Current()
				theme.AdoptTokens(&dynamicMixedReader{remote: remoteSig, sigU: sigU})
				ui.Button("BindAndPublish").OnClick(func() {
					remoteSig.Set(rootD)
					next := *theme.Resolve(theme.AppearanceDark, false)
					sigU.Set(&next)
				})
			}, testkit.WithoutTheme())
			overrideWin(winU, ctxU, false)

			c1, _, seed1, try1 := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
				theme.AdoptTokens(warmCopyMemo(root))
			})
			c2, _, seed2, try2 := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
				theme.AdoptTokens(warmCopyMemo(root))
			})
			seed1.Set(false)
			c1.Frame()
			seed2.Set(false)
			c2.Frame()

			// Both unadopted windows reject cycles without a subsequent Frame().
			try1.Set(true)
			try2.Set(true)
			if reverse {
				c2.Close()
				c1.Close()
			} else {
				c1.Close()
				c2.Close()
			}
			for range 10 {
				runtime.GC()
			}
			idleFrames(100, winD, winU)
			if got := theme.ActiveScopeCount(); got != 1 {
				t.Fatalf("ActiveScopeCount after closing both unadopted windows = %d, want 1", got)
			}

			winU.MustClick("BindAndPublish")
			idleFrames(100, winU)
			if !ui.Untrack(ctxU.Theme).Dark {
				t.Fatalf("%s: stale detached probe swallowed Window U's first mixed equal-value publication", name)
			}
		})
	}
}

func TestEmptyWindowCycleProbeDoesNotDisturbSubscriberOfOtherEmptyWindow(t *testing.T) {
	for _, frameC := range []bool{true, false} {
		name := "without-C-frame"
		if frameC {
			name = "with-C-frame"
		}
		t.Run(name, func(t *testing.T) {
			for round := range 5 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					seedD := ui.NewSignal(true)
					var rootD ui.Reader[*theme.Tokens]
					winD := testkit.New(t, func() {
						ui.Show(seedD, func() {
							theme.Adopt(ui.NewSignal(theme.AppearanceDark))
							rootD = theme.TokensOf()
						})
					}, testkit.WithoutTheme())
					seedD.Set(false)
					winD.Frame()
					winD.SetDark(true)
					winD.Frame()

					winC, _, seedC, tryC := newSeededCycleWindow(t, nil, func(root ui.Reader[*theme.Tokens]) {
						theme.AdoptTokens(warmCopyMemo(root))
					})
					seedC.Set(false)
					winC.Frame()

					memoRuns := 0
					winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
						m := ui.NewMemo(func() *theme.Tokens {
							memoRuns++
							next := *rootD.Get()
							next.ReduceMotion = true
							return &next
						})
						_ = m.Peek()
						return m
					})
					if !ui.Untrack(ctxU.Theme).Dark {
						t.Fatal("precondition: Window U should start Dark following Window D")
					}
					lightU := overrideWin(winU, ctxU, false)
					idleFrames(100, winD, winU)
					if ui.Untrack(ctxU.Theme) != lightU {
						t.Fatal("precondition: Window U should retain Light pointer before Window C probes")
					}

					memoRuns = 0
					tryC.Set(true)
					if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
						t.Fatalf("Window C empty-scope rejection overwrote Window U's Light override immediately: got=%p dark=%t want=%p",
							got, got.Dark, lightU)
					}
					if memoRuns != 0 {
						t.Fatalf("Window C empty-scope rejection unnecessarily recomputed Window U's memo %d times", memoRuns)
					}
					if frameC {
						idleFrames(100, winD, winU, winC)
					} else {
						idleFrames(100, winD, winU)
					}
					if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
						t.Fatalf("Window U lost Light override during 100 idle frames: got=%p dark=%t want=%p",
							got, got.Dark, lightU)
					}
					if memoRuns != 0 {
						t.Fatalf("Window U memo ran %d times during idle frames after Window C rejection", memoRuns)
					}

					winD.SetDark(false)
					frameAll(winD, winU)
					if rootU.Peek().Mode != theme.AppearanceLight {
						t.Fatalf("Window U stopped following Window D OS light switch: mode=%v", rootU.Peek().Mode)
					}
				})
			}
		})
	}
}

func TestDirectMemoChainVerificationScalesLinearly(t *testing.T) {
	for _, depth := range []int{4, 8, 16, 32} {
		t.Run(fmt.Sprintf("depth-%d", depth), func(t *testing.T) {
			modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
			winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
				theme.AdoptTokens(warmCopyMemo(r))
			})

			runs := 0
			wins := make([]*testkit.Harness, 0, depth+1)
			wins = append(wins, winC)
			ctxs := make([]*ui.Context, 0, depth)
			roots := make([]ui.Reader[*theme.Tokens], 0, depth)
			wantLights := make([]*ui.Theme, 0, depth)

			var prev ui.Reader[*theme.Tokens] = rootC
			for range depth {
				src := prev
				var curMemo *ui.Memo[*theme.Tokens]
				w, c, r := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					curMemo = ui.NewMemo(func() *theme.Tokens {
						runs++
						next := *src.Get()
						next.ReduceMotion = true
						return &next
					})
					_ = curMemo.Peek()
					return curMemo
				})
				light := overrideWin(w, c, false)
				wins = append(wins, w)
				ctxs = append(ctxs, c)
				roots = append(roots, r)
				wantLights = append(wantLights, light)
				prev = curMemo
			}

			runs = 0
			tryCycle.Set(true)
			if maxRuns := 2 * depth; runs > maxRuns {
				t.Fatalf("depth=%d direct memo chain recomputed %d times on single cycle rejection, want <= %d", depth, runs, maxRuns)
			}
			for i := range depth {
				if got := ui.Untrack(ctxs[i].Theme); got != wantLights[i] || got.Dark {
					t.Fatalf("depth=%d layer %d lost Light override immediately: got=%p dark=%t want=%p", depth, i, got, got.Dark, wantLights[i])
				}
			}
			frameAll(wins...)
			for i := range depth {
				if got := ui.Untrack(ctxs[i].Theme); got != wantLights[i] || got.Dark {
					t.Fatalf("depth=%d layer %d lost Light override after Frame: got=%p dark=%t want=%p", depth, i, got, got.Dark, wantLights[i])
				}
			}

			modeC.Set(theme.AppearanceBlack)
			frameAll(wins...)
			for i := range depth {
				if roots[i].Peek().Mode != theme.AppearanceBlack || theme.ModeOf(ui.Untrack(ctxs[i].Theme)) != theme.AppearanceBlack {
					t.Fatalf("depth=%d layer %d did not converge to Black: semantic=%v native=%v",
						depth, i, roots[i].Peek().Mode, theme.ModeOf(ui.Untrack(ctxs[i].Theme)))
				}
			}
		})
	}
}

func TestDormantWindowNilAndWithTokensDoNotDisturbRootSubscriber(t *testing.T) {
	for _, withSubtree := range []bool{false, true} {
		name := "repeat-adopt-nil"
		if withSubtree {
			name = "mount-unmount-with-tokens"
		}
		t.Run(name, func(t *testing.T) {
			for round := range 10 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					seedD, secondD := ui.NewSignal(true), ui.NewSignal(false)
					blackSig := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))
					var rootD ui.Reader[*theme.Tokens]
					winD := testkit.New(t, func() {
						ui.Show(seedD, func() { theme.Adopt(ui.NewSignal(theme.AppearanceDark)); rootD = theme.TokensOf() })
						ui.Show(secondD, func() {
							if withSubtree {
								theme.WithTokens(blackSig, func() { ui.Box() })
							} else {
								theme.AdoptTokens(nil)
							}
						})
					}, testkit.WithoutTheme())
					seedD.Set(false)
					winD.Frame()
					winD.SetDark(true)
					winD.Frame()

					gets := 0
					winU, ctxU, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
						return warmReduceMotionMemo(&hookTokensReader{src: rootD, onGet: func() { gets++ }})
					})
					lightU, rootPtr := overrideWin(winU, ctxU, false), rootD.Peek()
					gets = 0

					secondD.Set(true)
					winD.Frame()
					if withSubtree {
						if gets != 0 {
							t.Fatalf("mounting WithTokens on dormant window recomputed root subscriber %d times", gets)
						}
						secondD.Set(false)
						winD.Frame()
					}
					idleFrames(100, winD, winU)
					if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark || gets != 0 || rootD.Peek() != rootPtr {
						t.Fatalf("%s: theme=%p(dark=%t) want=%p gets=%d rootPtrMatch=%t", name, got, got.Dark, lightU, gets, rootD.Peek() == rootPtr)
					}
				})
			}
		})
	}
}

func TestVerificationSecondIndependentPublishNotMisattributed(t *testing.T) {
	runDoublePublish := func(t *testing.T, withV bool, rounds int) {
		for round := range rounds {
			t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
				sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
				emitW := func() { next := *sigW.Peek(); sigW.Set(&next) }
				peeks, runs := 0, 0
				modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
				winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
					theme.AdoptTokens(&hookTokensReader{src: warmCopyMemo(r), onPeek: func() {
						peeks++
						if peeks == 3 {
							emitW()
						}
					}})
				})
				winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmReduceMotionMemo(&hookTokensReader{src: rootC, onGet: func() {
						runs++
						if runs == 2 {
							emitW()
						}
					}})
				})
				lightU := overrideWin(winU, ctxU, false)
				winW, ctxW, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmCopyMemo(sigW) })
				overrideWin(winW, ctxW, false)
				wins := []*testkit.Harness{winC, winU, winW}
				var ctxV *ui.Context
				var lightV *ui.Theme
				if withV {
					var winV *testkit.Harness
					winV, ctxV, _ = newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmReduceMotionMemo(rootU) })
					lightV = overrideWin(winV, ctxV, false)
					wins = append(wins, winV)
				}

				peeks, runs = 0, 0
				tryCycle.Set(true)
				idleFrames(100, wins...)
				if !ui.Untrack(ctxW.Theme).Dark {
					t.Fatalf("Window W failed to restore Dark (runs=%d peeks=%d)", runs, peeks)
				}
				if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
					t.Fatalf("Window U lost Light override: got=%p dark=%t want=%p", got, got.Dark, lightU)
				}
				if ctxV != nil {
					if got := ui.Untrack(ctxV.Theme); got != lightV || got.Dark {
						t.Fatalf("Window V lost Light override: got=%p dark=%t want=%p", got, got.Dark, lightV)
					}
				}
				if runs != 2 || peeks != 3 {
					t.Fatalf("probe hook counts: runs=%d (want 2) peeks=%d (want 3)", runs, peeks)
				}
			})
		}
	}

	t.Run("U-and-W-double-publish", func(t *testing.T) { runDoublePublish(t, false, 20) })
	t.Run("U-rootU-V-and-W-double-publish", func(t *testing.T) { runDoublePublish(t, true, 10) })
	t.Run("independent-ambiguous-W1-publishes-W2", func(t *testing.T) {
		for round := range 10 {
			t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
				sigW1 := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
				sigW2 := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
				peeks, w1Runs, armed := 0, 0, false
				modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
				winC, _, _ := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
					theme.AdoptTokens(&hookTokensReader{src: warmCopyMemo(r), onPeek: func() {
						peeks++
						if peeks == 3 {
							next := *sigW1.Peek()
							sigW1.Set(&next)
						}
					}})
				})
				winW1, ctxW1, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmCopyMemo(&hookTokensReader{src: sigW1, onGet: func() {
						if armed {
							w1Runs++
							if w1Runs == 1 {
								next := *sigW2.Peek()
								sigW2.Set(&next)
							}
						}
					}})
				})
				winW2, ctxW2, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] { return warmCopyMemo(sigW2) })
				overrideWin(winW1, ctxW1, false)
				overrideWin(winW2, ctxW2, false)

				armed, peeks, w1Runs = true, 0, 0
				tryCycle.Set(true)
				idleFrames(100, winC, winW1, winW2)
				if !ui.Untrack(ctxW1.Theme).Dark || !ui.Untrack(ctxW2.Theme).Dark {
					t.Fatalf("independent ambiguous windows failed to restore Dark: W1=%t W2=%t",
						ui.Untrack(ctxW1.Theme).Dark, ui.Untrack(ctxW2.Theme).Dark)
				}
			})
		}
	})
}

func TestManyWithTokensOnlyWindowsCloseCleanly(t *testing.T) {
	const count = 100
	weakWins := make([]weak.Pointer[testkit.Harness], count)
	weakCtxs := make([]weak.Pointer[ui.Context], count)
	t.Run("mount-and-close", func(st *testing.T) {
		blackSig := ui.NewSignal(theme.Resolve(theme.AppearanceBlack, false))
		wins := make([]*testkit.Harness, count)
		for i := range count {
			var ctx *ui.Context
			wins[i] = testkit.New(st, func() { ctx = ui.Current(); theme.WithTokens(blackSig, func() { ui.Box() }) }, testkit.WithoutTheme())
			weakWins[i], weakCtxs[i] = weak.Make(wins[i]), weak.Make(ctx)
		}
		if got := theme.ActiveScopeCount(); got != count {
			st.Fatalf("ActiveScopeCount with %d WithTokens windows = %d", count, got)
		}
	})
	for range 10 {
		runtime.GC()
	}
	if got := theme.ActiveScopeCount(); got != 0 {
		t.Fatalf("ActiveScopeCount after closing %d windows = %d, want 0", count, got)
	}
	for i := range count {
		if weakWins[i].Value() != nil || weakCtxs[i].Value() != nil {
			t.Fatalf("closed WithTokens window %d retained after GC", i)
		}
	}
}
