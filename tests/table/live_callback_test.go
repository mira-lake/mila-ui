package table_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
)

func TestPageNavDeferredCallbacksRevalidateLiveStateOnPointerAndKeyboard(t *testing.T) {
	t.Run("next-button-live-mutations", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			mutate      func(page, count *int, busy, disabled *bool, cb *func(int), extra *[]int)
			wantOld     []int
			wantSwapped []int
		}{
			{
				name: "reach-last-page",
				mutate: func(page, _ *int, _, _ *bool, _ *func(int), _ *[]int) {
					*page = 5
				},
			},
			{
				name: "shrink-page-count-to-current",
				mutate: func(_, count *int, _, _ *bool, _ *func(int), _ *[]int) {
					*count = 3
				},
			},
			{
				name: "shrink-page-count-to-zero",
				mutate: func(_, count *int, _, _ *bool, _ *func(int), _ *[]int) {
					*count = 0
				},
			},
			{
				name: "become-busy",
				mutate: func(_, _ *int, busy, _ *bool, _ *func(int), _ *[]int) {
					*busy = true
				},
			},
			{
				name: "become-disabled",
				mutate: func(_, _ *int, _, disabled *bool, _ *func(int), _ *[]int) {
					*disabled = true
				},
			},
			{
				name: "clear-callback",
				mutate: func(_, _ *int, _, _ *bool, cb *func(int), _ *[]int) {
					*cb = nil
				},
			},
			{
				name: "advance-live-page-and-swap-callback",
				mutate: func(page, _ *int, _, _ *bool, cb *func(int), extra *[]int) {
					*page = 4
					*cb = func(next int) { *extra = append(*extra, next) }
				},
				wantSwapped: []int{5},
			},
		} {
			for _, trigger := range []string{"pointer", "keyboard"} {
				t.Run(tc.name+"/"+trigger, func(t *testing.T) {
					page, count := 3, 5
					busy, disabled := false, false
					var oldIntents, swappedIntents []int
					cb := func(next int) { oldIntents = append(oldIntents, next) }

					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Fill().Padding(16).Children(func() {
							table.PageNav(c.Key("pager"), table.PageNavOptions{
								Page:         page,
								PageCount:    count,
								Busy:         busy,
								Disabled:     disabled,
								ReduceMotion: true,
								OnPageChange: cb,
							})
						})
					}, 480, 140)
					tt.SetLocale("en")

					nextBtn, ok := tt.AccessByRole(ui.RoleButton, "Next page")
					if !ok {
						t.Fatal("missing Next page button")
					}
					if trigger == "pointer" {
						x, y := nextBtn.Bounds.X+nextBtn.Bounds.W/2, nextBtn.Bounds.Y+nextBtn.Bounds.H/2
						tt.Press(x, y)
						tc.mutate(&page, &count, &busy, &disabled, &cb, &swappedIntents)
						tt.Release(x, y)
					} else {
						// Tab across Previous + 5 page slots -> Next page.
						for range 7 {
							tt.Key(0, ui.KeyTab)
						}
						if !tt.Focused("Next page") {
							t.Fatal("Next page did not receive keyboard focus")
						}
						tc.mutate(&page, &count, &busy, &disabled, &cb, &swappedIntents)
						tt.Key(0, ui.KeyEnter)
					}

					if !slices.Equal(oldIntents, tc.wantOld) || !slices.Equal(swappedIntents, tc.wantSwapped) {
						t.Fatalf("old=%v swapped=%v, want old=%v swapped=%v", oldIntents, swappedIntents, tc.wantOld, tc.wantSwapped)
					}
				})
			}
		}
	})

	t.Run("page-button-live-mutations", func(t *testing.T) {
		for _, mutation := range []string{"become-current", "out-of-bounds", "late-parent-disabled", "swap-callback"} {
			t.Run(mutation, func(t *testing.T) {
				page, count := 1, 5
				lateDisabled := false
				var oldIntents, swappedIntents []int
				cb := func(next int) { oldIntents = append(oldIntents, next) }

				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Padding(16).Children(func() {
						table.PageNav(c.Key("pager"), table.PageNavOptions{
							Page:         page,
							PageCount:    count,
							ReduceMotion: true,
							OnPageChange: cb,
						})
					}).Disabled(lateDisabled)
				}, 480, 140)
				tt.SetLocale("en")

				btn4, ok := tt.AccessByRole(ui.RoleButton, "Page 4")
				if !ok {
					t.Fatal("missing Page 4 button")
				}
				x, y := btn4.Bounds.X+btn4.Bounds.W/2, btn4.Bounds.Y+btn4.Bounds.H/2
				tt.Press(x, y)
				switch mutation {
				case "become-current":
					page = 4
				case "out-of-bounds":
					count = 3
				case "late-parent-disabled":
					lateDisabled = true
				case "swap-callback":
					cb = func(next int) { swappedIntents = append(swappedIntents, next) }
				}
				tt.Release(x, y)

				if mutation == "swap-callback" {
					if len(oldIntents) != 0 || !slices.Equal(swappedIntents, []int{4}) {
						t.Fatalf("swap-callback: old=%v swapped=%v, want [] [4]", oldIntents, swappedIntents)
					}
				} else if len(oldIntents) != 0 || len(swappedIntents) != 0 {
					t.Fatalf("%s unexpectedly emitted intents: old=%v swapped=%v", mutation, oldIntents, swappedIntents)
				}
			})
		}
	})
}

func TestPaginationDeferredCallbacksRevalidateLiveState(t *testing.T) {
	for _, tc := range []struct {
		name     string
		target   string
		mutate   func(o *table.PageOptions, lateDisabled *bool, swapped *int)
		wantOld  int
		wantSwap int
	}{
		{
			name:   "previous-reaches-first-page",
			target: "Previous page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.Page = 1 },
		},
		{
			name:   "previous-switches-to-load-more",
			target: "Previous page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.More = true },
		},
		{
			name:   "previous-becomes-busy",
			target: "Previous page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.Busy = true },
		},
		{
			name:   "previous-late-parent-disabled",
			target: "Previous page",
			mutate: func(_ *table.PageOptions, lateDisabled *bool, _ *int) { *lateDisabled = true },
		},
		{
			name:   "next-exhausts-has-more",
			target: "Next page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.HasMore = false },
		},
		{
			name:   "next-becomes-disabled",
			target: "Next page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.Disabled = true },
		},
		{
			name:   "next-clears-callback",
			target: "Next page",
			mutate: func(o *table.PageOptions, _ *bool, _ *int) { o.OnNext = nil },
		},
		{
			name:   "next-swaps-callback",
			target: "Next page",
			mutate: func(o *table.PageOptions, _ *bool, swapped *int) {
				o.OnNext = func() { *swapped++ }
			},
			wantSwap: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldCalls, swappedCalls := 0, 0
			lateDisabled := false
			opts := table.PageOptions{
				Page:       2,
				PageSize:   10,
				Loaded:     10,
				Total:      50,
				HasMore:    true,
				OnPrevious: func() { oldCalls++ },
				OnNext:     func() { oldCalls++ },
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					table.Pagination(c.Key("pagination"), opts)
				}).Disabled(lateDisabled)
			}, 640, 140)
			tt.SetLocale("en")

			btn, ok := tt.AccessByRole(ui.RoleButton, tc.target)
			if !ok {
				t.Fatalf("missing %q button", tc.target)
			}
			x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			tt.Press(x, y)
			tc.mutate(&opts, &lateDisabled, &swappedCalls)
			tt.Release(x, y)

			if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
				t.Fatalf("%s: old=%d swapped=%d, want old=%d swapped=%d", tc.name, oldCalls, swappedCalls, tc.wantOld, tc.wantSwap)
			}
		})
	}
}

func TestPaginationAndPageNavRepeatedRenderStableAllocs(t *testing.T) {
	t.Run("Pagination", func(t *testing.T) {
		prevCB := func() {}
		nextCB := func() {}
		build := func(withCallbacks bool) *ui.Tester {
			opts := table.PageOptions{
				Page:     3,
				PageSize: 25,
				Loaded:   25,
				Total:    200,
				HasMore:  true,
			}
			if withCallbacks {
				opts.OnPrevious = prevCB
				opts.OnNext = nextCB
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					table.Pagination(c.Key("pagination"), opts)
				})
			}, 640, 120)
			for range 10 {
				tt.Frame()
			}
			return tt
		}

		noCB := build(false)
		withCB := build(true)
		baseAllocs := testing.AllocsPerRun(50, func() { noCB.Frame() })
		firstAllocs := testing.AllocsPerRun(50, func() { withCB.Frame() })
		laterAllocs := testing.AllocsPerRun(50, func() { withCB.Frame() })

		// Cached bound click callbacks must add zero extra allocations per render
		// over the callback-free footer and remain flat across repeated batches.
		if firstAllocs > baseAllocs {
			t.Fatalf("Pagination with live callbacks allocated more than baseline: withCB=%.1f baseline=%.1f", firstAllocs, baseAllocs)
		}
		if laterAllocs > firstAllocs+1 {
			t.Fatalf("Pagination repeated render allocations grew: first=%.1f later=%.1f", firstAllocs, laterAllocs)
		}
	})

	t.Run("PageNav", func(t *testing.T) {
		onChange := func(int) {}
		build := func(withCallback bool) *ui.Tester {
			opts := table.PageNavOptions{
				Page:         5,
				PageCount:    20,
				ReduceMotion: true,
			}
			if withCallback {
				opts.OnPageChange = onChange
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Children(func() {
					table.PageNav(c.Key("pager"), opts)
				})
			}, 480, 120)
			for range 10 {
				tt.Frame()
			}
			return tt
		}

		noCB := build(false)
		withCB := build(true)
		baseAllocs := testing.AllocsPerRun(50, func() { noCB.Frame() })
		firstAllocs := testing.AllocsPerRun(50, func() { withCB.Frame() })
		laterAllocs := testing.AllocsPerRun(50, func() { withCB.Frame() })

		// Cached arrow and slot callbacks must add zero extra allocations per
		// render beyond the static non-interactive button tree.
		if firstAllocs > baseAllocs {
			t.Fatalf("PageNav with live callbacks allocated more than baseline: withCB=%.1f baseline=%.1f", firstAllocs, baseAllocs)
		}
		if laterAllocs > firstAllocs+1 {
			t.Fatalf("PageNav repeated render allocations grew: first=%.1f later=%.1f", firstAllocs, laterAllocs)
		}
	})
}
