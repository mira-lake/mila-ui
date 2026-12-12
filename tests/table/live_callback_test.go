package table_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageNavDeferredCallbacksRevalidateLiveStateOnPointerAndKeyboard(t *testing.T) {
	t.Run("next-button-live-mutations", func(t *testing.T) {
		for _, tc := range []struct {
			name        string
			mutate      func(opts *ui.Signal[table.PageNavOptions], extra *[]int)
			wantOld     []int
			wantSwapped []int
		}{
			{
				name: "reach-last-page",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.Page = 5
					opts.Set(o)
				},
			},
			{
				name: "shrink-page-count-to-current",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.PageCount = 3
					opts.Set(o)
				},
			},
			{
				name: "shrink-page-count-to-zero",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.PageCount = 0
					opts.Set(o)
				},
			},
			{
				name: "become-busy",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.Busy = true
					opts.Set(o)
				},
			},
			{
				name: "become-disabled",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.Disabled = true
					opts.Set(o)
				},
			},
			{
				name: "clear-callback",
				mutate: func(opts *ui.Signal[table.PageNavOptions], _ *[]int) {
					o := opts.Peek()
					o.OnPageChange = nil
					opts.Set(o)
				},
			},
			{
				name: "advance-live-page-and-swap-callback",
				mutate: func(opts *ui.Signal[table.PageNavOptions], extra *[]int) {
					o := opts.Peek()
					o.Page = 4
					o.OnPageChange = func(next int) { *extra = append(*extra, next) }
					opts.Set(o)
				},
				wantSwapped: []int{5},
			},
		} {
			for _, trigger := range []string{"pointer", "keyboard"} {
				t.Run(tc.name+"/"+trigger, func(t *testing.T) {
					var oldIntents, swappedIntents []int
					optsSig := ui.NewSignalFunc(table.PageNavOptions{
						Page:         3,
						PageCount:    5,
						ReduceMotion: true,
						OnPageChange: func(next int) { oldIntents = append(oldIntents, next) },
					}, nil)

					h := testkit.New(t, func() {
						ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
							table.PageNav(optsSig)
						})
					}, testkit.WithSize(480, 140), testkit.WithMode(theme.AppearanceLight))
					h.SetLocale("en")
					h.Frame()

					nextBtn := h.MustAccessByRole(ui.RoleButton, "Next page")
					if trigger == "pointer" {
						p := pt(nextBtn.Bounds.X+nextBtn.Bounds.W/2, nextBtn.Bounds.Y+nextBtn.Bounds.H/2)
						h.Press(p, 0)
						tc.mutate(optsSig, &swappedIntents)
						h.Release(p)
					} else {
						for range 7 {
							h.Key(0, ui.KeyTab)
						}
						if !h.Focused("Next page") {
							t.Fatal("Next page did not receive keyboard focus")
						}
						tc.mutate(optsSig, &swappedIntents)
						h.Frame()
						h.Key(0, ui.KeyEnter)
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
				lateDisabled := ui.NewSignal(false)
				var oldIntents, swappedIntents []int
				optsSig := ui.NewSignalFunc(table.PageNavOptions{
					Page:         1,
					PageCount:    5,
					ReduceMotion: true,
					OnPageChange: func(next int) { oldIntents = append(oldIntents, next) },
				}, nil)

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(lateDisabled).Children(func() {
						table.PageNav(optsSig)
					})
				}, testkit.WithSize(480, 140), testkit.WithMode(theme.AppearanceLight))
				h.SetLocale("en")
				h.Frame()

				btn4 := h.MustAccessByRole(ui.RoleButton, "Page 4")
				p := pt(btn4.Bounds.X+btn4.Bounds.W/2, btn4.Bounds.Y+btn4.Bounds.H/2)
				h.Press(p, 0)
				switch mutation {
				case "become-current":
					o := optsSig.Peek()
					o.Page = 4
					optsSig.Set(o)
				case "out-of-bounds":
					o := optsSig.Peek()
					o.PageCount = 3
					optsSig.Set(o)
				case "late-parent-disabled":
					lateDisabled.Set(true)
				case "swap-callback":
					o := optsSig.Peek()
					o.OnPageChange = func(next int) { swappedIntents = append(swappedIntents, next) }
					optsSig.Set(o)
				}
				h.Release(p)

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
		mutate   func(opts *ui.Signal[table.PageOptions], lateDisabled *ui.Signal[bool], swapped *int)
		wantOld  int
		wantSwap int
	}{
		{
			name:   "previous-reaches-first-page",
			target: "Previous page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.Page = 1
				opts.Set(o)
			},
		},
		{
			name:   "previous-switches-to-load-more",
			target: "Previous page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.More = true
				opts.Set(o)
			},
		},
		{
			name:   "previous-becomes-busy",
			target: "Previous page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.Busy = true
				opts.Set(o)
			},
		},
		{
			name:   "previous-late-parent-disabled",
			target: "Previous page",
			mutate: func(_ *ui.Signal[table.PageOptions], lateDisabled *ui.Signal[bool], _ *int) {
				lateDisabled.Set(true)
			},
		},
		{
			name:   "next-exhausts-has-more",
			target: "Next page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.HasMore = false
				opts.Set(o)
			},
		},
		{
			name:   "next-becomes-disabled",
			target: "Next page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.Disabled = true
				opts.Set(o)
			},
		},
		{
			name:   "next-clears-callback",
			target: "Next page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], _ *int) {
				o := opts.Peek()
				o.OnNext = nil
				opts.Set(o)
			},
		},
		{
			name:   "next-swaps-callback",
			target: "Next page",
			mutate: func(opts *ui.Signal[table.PageOptions], _ *ui.Signal[bool], swapped *int) {
				o := opts.Peek()
				o.OnNext = func() { *swapped++ }
				opts.Set(o)
			},
			wantSwap: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldCalls, swappedCalls := 0, 0
			lateDisabled := ui.NewSignal(false)
			optsSig := ui.NewSignalFunc(table.PageOptions{
				Page:       2,
				PageSize:   10,
				Loaded:     10,
				Total:      50,
				HasMore:    true,
				OnPrevious: func() { oldCalls++ },
				OnNext:     func() { oldCalls++ },
			}, nil)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(lateDisabled).Children(func() {
					table.Pagination(optsSig)
				})
			}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			h.Frame()

			btn := h.MustAccessByRole(ui.RoleButton, tc.target)
			p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			h.Press(p, 0)
			tc.mutate(optsSig, lateDisabled, &swappedCalls)
			h.Release(p)

			if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
				t.Fatalf("%s: old=%d swapped=%d, want old=%d swapped=%d", tc.name, oldCalls, swappedCalls, tc.wantOld, tc.wantSwap)
			}
		})
	}
}

func TestPageNavPointerPressSurvivesUnrelatedKey(t *testing.T) {
	var pages []int
	h := testkit.New(t, func() {
		table.PageNav(table.PageNavOptions{
			Page: 3, PageCount: 5, ReduceMotion: true,
			OnPageChange: func(next int) { pages = append(pages, next) },
		})
	}, testkit.WithSize(480, 140))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Next page")
	p := h.MustAccessByRole(ui.RoleButton, "Next page").Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyF7)
	h.Release(p)
	h.Frame()
	if !slices.Equal(pages, []int{4}) {
		t.Fatalf("page requests = %v, want one request for page 4", pages)
	}
}
