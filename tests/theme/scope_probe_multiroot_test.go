package theme_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func warmMultiRootMemo(rootC, rootW ui.Reader[*theme.Tokens], readCFirst bool) *ui.Memo[*theme.Tokens] {
	m := ui.NewMemo(func() *theme.Tokens {
		var c, w *theme.Tokens
		if readCFirst {
			c = rootC.Get()
			w = rootW.Get()
		} else {
			w = rootW.Get()
			c = rootC.Get()
		}
		next := *c
		next.ReduceMotion = w.ReduceMotion
		return &next
	})
	_ = m.Peek()
	return m
}

func TestMultiRootReaderDoesNotSuppressIndependentPublish(t *testing.T) {
	t.Run("memo-W-peek-hook", func(t *testing.T) {
		for _, readCFirst := range []bool{true, false} {
			orderName := "W-then-C"
			if readCFirst {
				orderName = "C-then-W"
			}
			for _, emitAt := range []int{1, 2, 3} {
				t.Run(fmt.Sprintf("%s/peek-%d", orderName, emitAt), func(t *testing.T) {
					for round := range 20 {
						t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
							sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
							peeks := 0
							modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
							winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
								theme.AdoptTokens(&hookTokensReader{
									src: warmCopyMemo(r),
									onPeek: func() {
										peeks++
										if peeks == emitAt {
											next := *sigW.Peek()
											sigW.Set(&next)
										}
									},
								})
							})
							winW, ctxW, rootW := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
								return warmCopyMemo(sigW)
							})
							overrideWin(winW, ctxW, false)

							winV, _, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
								return warmMultiRootMemo(rootC, rootW, readCFirst)
							})

							peeks = 0
							tryCycle.Set(true)
							idleFrames(100, winC, winW, winV)
							if peeks != 3 {
								t.Fatalf("%s peek-%d: peeks=%d, want 3", orderName, emitAt, peeks)
							}
							if !ui.Untrack(ctxW.Theme).Dark {
								t.Fatalf("%s peek-%d: Window W failed to restore Dark", orderName, emitAt)
							}
						})
					}
				})
			}
		}
	})

	t.Run("signal-W-C-then-W-peek-hook", func(t *testing.T) {
		for _, emitAt := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("peek-%d", emitAt), func(t *testing.T) {
				for round := range 10 {
					t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
						sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
						peeks := 0
						modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
						winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
							theme.AdoptTokens(&hookTokensReader{
								src: warmCopyMemo(r),
								onPeek: func() {
									peeks++
									if peeks == emitAt {
										next := *sigW.Peek()
										sigW.Set(&next)
									}
								},
							})
						})
						winW, ctxW, rootW := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
							return sigW
						})
						overrideWin(winW, ctxW, false)

						winV, _, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
							return warmMultiRootMemo(rootC, rootW, true)
						})

						peeks = 0
						tryCycle.Set(true)
						idleFrames(100, winC, winW, winV)
						if peeks != 3 {
							t.Fatalf("signal-W peek-%d: peeks=%d, want 3", emitAt, peeks)
						}
						if !ui.Untrack(ctxW.Theme).Dark {
							t.Fatalf("signal-W peek-%d: Window W failed to restore Dark", emitAt)
						}
					})
				}
			})
		}
	})

	t.Run("equal-copy-W-C-then-W-peek-hook", func(t *testing.T) {
		for round := range 10 {
			t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
				sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
				peeks := 0
				modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
				winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
					theme.AdoptTokens(&hookTokensReader{
						src: warmCopyMemo(r),
						onPeek: func() {
							peeks++
							if peeks == 3 {
								next := *sigW.Peek()
								sigW.Set(&next)
							}
						},
					})
				})
				winW, ctxW, rootW := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmCopyMemo(sigW)
				})
				eqDark := overrideWin(winW, ctxW, true)

				winV, _, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
					return warmMultiRootMemo(rootC, rootW, true)
				})

				peeks = 0
				tryCycle.Set(true)
				idleFrames(100, winC, winW, winV)
				if peeks != 3 {
					t.Fatalf("equal-copy-W: peeks=%d, want 3", peeks)
				}
				if got := ui.Untrack(ctxW.Theme); got == eqDark {
					t.Fatalf("equal-copy-W: Window W did not restore adopted native pointer after independent publish")
				}
			})
		}
	})

	t.Run("same-batch-onclick", func(t *testing.T) {
		for _, readCFirst := range []bool{true, false} {
			for _, publishFirst := range []bool{false, true} {
				name := fmt.Sprintf("readCFirst=%t/publishFirst=%t", readCFirst, publishFirst)
				t.Run(name, func(t *testing.T) {
					for round := range 5 {
						t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
							sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
							modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
							var rootC ui.Reader[*theme.Tokens]
							winC := testkit.New(t, func() {
								theme.Adopt(modeC)
								rootC = theme.TokensOf()
								ui.Show(tryCycle, func() { theme.AdoptTokens(warmCopyMemo(rootC)) })
								ui.Button("Go").OnClick(func() {
									next := *sigW.Peek()
									if publishFirst {
										sigW.Set(&next)
										tryCycle.Set(true)
									} else {
										tryCycle.Set(true)
										sigW.Set(&next)
									}
								})
							}, testkit.WithoutTheme())
							winW, ctxW, rootW := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
								return warmCopyMemo(sigW)
							})
							overrideWin(winW, ctxW, false)
							winV, _, _ := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
								return warmMultiRootMemo(rootC, rootW, readCFirst)
							})

							winC.MustClick("Go")
							idleFrames(100, winC, winW, winV)
							if !ui.Untrack(ctxW.Theme).Dark {
								t.Fatalf("%s: Window W failed to restore Dark", name)
							}
						})
					}
				})
			}
		}
	})
}

func TestMultiRootReaderWithDirectChainedXPreservesOverrides(t *testing.T) {
	for round := range 40 {
		t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
			modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
			winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
				theme.AdoptTokens(warmCopyMemo(r))
			})
			var memoU *ui.Memo[*theme.Tokens]
			winU, ctxU, rootU := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
				memoU = warmReduceMotionMemo(rootC)
				return memoU
			})
			lightU := overrideWin(winU, ctxU, false)

			winX, ctxX, rootX := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
				return warmReduceMotionMemo(memoU)
			})
			lightX := overrideWin(winX, ctxX, false)

			winV, _, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
				return warmMultiRootMemo(rootU, rootX, true)
			})

			tryCycle.Set(true)
			idleFrames(100, winC, winU, winX, winV)
			if got := ui.Untrack(ctxU.Theme); got != lightU || got.Dark {
				t.Fatalf("Window U lost Light override: got=%p dark=%t want=%p", got, got.Dark, lightU)
			}
			if got := ui.Untrack(ctxX.Theme); got != lightX || got.Dark {
				t.Fatalf("Window X lost Light override: got=%p dark=%t want=%p", got, got.Dark, lightX)
			}

			modeC.Set(theme.AppearanceBlack)
			frameAll(winC, winU, winX, winV)
			if rootU.Peek().Mode != theme.AppearanceBlack || rootX.Peek().Mode != theme.AppearanceBlack || rootV.Peek().Mode != theme.AppearanceBlack {
				t.Fatalf("did not converge to Black: U=%v X=%v V=%v", rootU.Peek().Mode, rootX.Peek().Mode, rootV.Peek().Mode)
			}
		})
	}
}

func TestDirectMemoChainWithMultiRootConsumerScalesLinearly(t *testing.T) {
	for _, depth := range []int{4, 8, 16, 32} {
		t.Run(fmt.Sprintf("depth-%d", depth), func(t *testing.T) {
			for round := range 5 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
					winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
						theme.AdoptTokens(warmCopyMemo(r))
					})

					runs := 0
					wins := make([]*testkit.Harness, 0, depth+2)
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

					winV, _, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
						m := ui.NewMemo(func() *theme.Tokens {
							next := *roots[0].Get()
							for _, r := range roots[1:] {
								next.ReduceMotion = next.ReduceMotion || r.Get().ReduceMotion
							}
							return &next
						})
						_ = m.Peek()
						return m
					})
					wins = append(wins, winV)

					runs = 0
					tryCycle.Set(true)
					if maxRuns := 2 * depth; runs > maxRuns {
						t.Fatalf("depth=%d direct memo chain with multi-root consumer recomputed %d times, want <= %d", depth, runs, maxRuns)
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
					if rootV.Peek().Mode != theme.AppearanceBlack {
						t.Fatalf("depth=%d multi-root consumer V did not converge to Black: %v", depth, rootV.Peek().Mode)
					}
				})
			}
		})
	}
}

func TestMultiRootExcludedMemoRestoresCleanly(t *testing.T) {
	for _, wEqualDark := range []bool{false, true} {
		name := "W-light-override"
		if wEqualDark {
			name = "W-equal-dark-host"
		}
		t.Run(name, func(t *testing.T) {
			for round := range 20 {
				t.Run(fmt.Sprintf("round-%d", round), func(t *testing.T) {
					sigW := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false)).OwnedWrite()
					peeks := 0
					modeC, tryCycle := ui.NewSignal(theme.AppearanceDark), ui.NewSignal(false)
					winC, _, rootC := newModeWin(t, modeC, tryCycle, func(r ui.Reader[*theme.Tokens]) {
						theme.AdoptTokens(&hookTokensReader{
							src: warmCopyMemo(r),
							onPeek: func() {
								peeks++
								if peeks == 1 {
									next := *sigW.Peek()
									sigW.Set(&next)
								}
							},
						})
					})
					winW, ctxW, rootW := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
						return warmCopyMemo(sigW)
					})
					hostW := overrideWin(winW, ctxW, wEqualDark)

					winV, _, rootV := newAdoptedWin(t, func() ui.Reader[*theme.Tokens] {
						m := ui.NewMemo(func() *theme.Tokens {
							c := rootC.Get()
							w := rootW.Get()
							if w.ReduceMotion {
								return w
							}
							return c
						})
						_ = m.Peek()
						return m
					})

					peeks = 0
					tryCycle.Set(true)
					idleFrames(100, winC, winW, winV)
					if peeks != 3 {
						t.Fatalf("%s: peeks=%d, want 3", name, peeks)
					}
					if gotW := ui.Untrack(ctxW.Theme); !gotW.Dark || gotW == hostW {
						t.Fatalf("%s: excluded Window W did not restore adopted Dark pointer (got=%p dark=%t host=%p)",
							name, gotW, gotW.Dark, hostW)
					}

					modeC.Set(theme.AppearanceBlack)
					frameAll(winC, winW, winV)
					if rootV.Peek().Mode != theme.AppearanceBlack {
						t.Fatalf("%s: Window V did not converge to Black: %v", name, rootV.Peek().Mode)
					}
				})
			}
		})
	}
}
