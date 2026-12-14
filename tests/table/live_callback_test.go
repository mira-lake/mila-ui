package table_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPageNavDeferredCallbacksRevalidateLiveStateOnPointerAndKeyboard(t *testing.T) {
	t.Run("next-button-live-mutations", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			mutate func(page, count *ui.Signal[int], busy, disabled *ui.Signal[bool])
		}{
			{
				name: "reach-last-page",
				mutate: func(page, _ *ui.Signal[int], _, _ *ui.Signal[bool]) {
					page.Set(5)
				},
			},
			{
				name: "shrink-page-count-to-current",
				mutate: func(_, count *ui.Signal[int], _, _ *ui.Signal[bool]) {
					count.Set(3)
				},
			},
			{
				name: "shrink-page-count-to-zero",
				mutate: func(_, count *ui.Signal[int], _, _ *ui.Signal[bool]) {
					count.Set(0)
				},
			},
			{
				name: "become-busy",
				mutate: func(_, _ *ui.Signal[int], busy, _ *ui.Signal[bool]) {
					busy.Set(true)
				},
			},
			{
				name: "become-disabled",
				mutate: func(_, _ *ui.Signal[int], _, disabled *ui.Signal[bool]) {
					disabled.Set(true)
				},
			},
		} {
			for _, trigger := range []string{"pointer", "keyboard"} {
				t.Run(tc.name+"/"+trigger, func(t *testing.T) {
					var intents []int
					page := ui.NewSignal(3)
					count := ui.NewSignal(5)
					busy := ui.NewSignal(false)
					disabled := ui.NewSignal(false)

					h := testkit.New(t, func() {
						ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
							table.PageNav(page.Get, count.Get, table.PageNavOptions{
								Busy:         busy.Get,
								OnPageChange: func(next int) { intents = append(intents, next) },
							}).Disabled(disabled)
						})
					}, testkit.WithSize(480, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()

					nextBtn := h.MustAccessByRole(ui.RoleButton, "Next page")
					if trigger == "pointer" {
						p := pt(nextBtn.Bounds.X+nextBtn.Bounds.W/2, nextBtn.Bounds.Y+nextBtn.Bounds.H/2)
						h.Press(p, 0)
						tc.mutate(page, count, busy, disabled)
						h.Release(p)
					} else {
						for range 7 {
							h.Key(0, ui.KeyTab)
						}
						if !h.Focused("Next page") {
							t.Fatal("Next page did not receive keyboard focus")
						}
						tc.mutate(page, count, busy, disabled)
						h.Frame()
						h.Key(0, ui.KeyEnter)
					}

					if len(intents) != 0 {
						t.Fatalf("unexpected intents=%v, want none", intents)
					}
				})
			}
		}
	})

	t.Run("page-button-live-mutations", func(t *testing.T) {
		for _, mutation := range []string{"become-current", "out-of-bounds", "late-parent-disabled", "late-root-disabled"} {
			t.Run(mutation, func(t *testing.T) {
				lateDisabled := ui.NewSignal(false)
				rootDisabled := ui.NewSignal(false)
				page := ui.NewSignal(1)
				count := ui.NewSignal(5)
				var intents []int

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(lateDisabled).Children(func() {
						table.PageNav(page.Get, count.Get, table.PageNavOptions{
							OnPageChange: func(next int) { intents = append(intents, next) },
						}).Disabled(rootDisabled)
					})
				}, testkit.WithSize(480, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				btn4 := h.MustAccessByRole(ui.RoleButton, "Page 4")
				p := pt(btn4.Bounds.X+btn4.Bounds.W/2, btn4.Bounds.Y+btn4.Bounds.H/2)
				h.Press(p, 0)
				switch mutation {
				case "become-current":
					page.Set(4)
				case "out-of-bounds":
					count.Set(3)
				case "late-parent-disabled":
					lateDisabled.Set(true)
				case "late-root-disabled":
					rootDisabled.Set(true)
				}
				h.Release(p)

				if len(intents) != 0 {
					t.Fatalf("%s unexpectedly emitted intents: %v", mutation, intents)
				}
			})
		}
	})
}

func TestPaginationDeferredCallbacksRevalidateLiveState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		mutate func(page *ui.Signal[int], hasMore, busy, rootDis, lateDis *ui.Signal[bool])
	}{
		{
			name:   "previous-reaches-first-page",
			target: "Previous page",
			mutate: func(page *ui.Signal[int], _, _, _, _ *ui.Signal[bool]) {
				page.Set(1)
			},
		},
		{
			name:   "previous-becomes-busy",
			target: "Previous page",
			mutate: func(_ *ui.Signal[int], _, busy, _, _ *ui.Signal[bool]) {
				busy.Set(true)
			},
		},
		{
			name:   "previous-late-parent-disabled",
			target: "Previous page",
			mutate: func(_ *ui.Signal[int], _, _, _, lateDis *ui.Signal[bool]) {
				lateDis.Set(true)
			},
		},
		{
			name:   "next-exhausts-has-more",
			target: "Next page",
			mutate: func(_ *ui.Signal[int], hasMore, _, _, _ *ui.Signal[bool]) {
				hasMore.Set(false)
			},
		},
		{
			name:   "next-becomes-disabled",
			target: "Next page",
			mutate: func(_ *ui.Signal[int], _, _, rootDis, _ *ui.Signal[bool]) {
				rootDis.Set(true)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			page := ui.NewSignal(2)
			hasMore := ui.NewSignal(true)
			busy := ui.NewSignal(false)
			rootDisabled := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Disabled(lateDisabled).Children(func() {
					table.Pagination(table.PageOptions{
						Page:       page.Get,
						PageSize:   func() int { return 10 },
						Loaded:     func() int { return 10 },
						Total:      func() int { return 50 },
						HasMore:    hasMore.Get,
						Busy:       busy.Get,
						OnPrevious: func() { calls++ },
						OnNext:     func() { calls++ },
					}).Disabled(rootDisabled)
				})
			}, testkit.WithSize(640, 140), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			h.Frame()

			btn := h.MustAccessByRole(ui.RoleButton, tc.target)
			p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
			h.Press(p, 0)
			tc.mutate(page, hasMore, busy, rootDisabled, lateDisabled)
			h.Release(p)

			if calls != 0 {
				t.Fatalf("%s: calls=%d, want 0", tc.name, calls)
			}
		})
	}
}

func TestPageNavPointerPressSurvivesUnrelatedKey(t *testing.T) {
	var pages []int
	h := testkit.New(t, func() {
		table.PageNav(3, 5, table.PageNavOptions{
			OnPageChange: func(next int) { pages = append(pages, next) },
		})
	}, testkit.WithSize(480, 140), testkit.WithReduceMotion(true))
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

func TestPaginationDisabledContract(t *testing.T) {
	calls := 0
	busy := ui.NewSignal(false)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return table.Pagination(table.PageOptions{
				Page:       func() int { return 2 },
				PageSize:   func() int { return 10 },
				Loaded:     func() int { return 10 },
				Total:      func() int { return 50 },
				HasMore:    prop.True,
				Busy:       busy.Get,
				OnPrevious: func() { calls++ },
				OnNext:     func() { calls++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			busy.Set(true)
			h.Frame()
			busy.Set(false)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if next, ok := h.AccessByRole(ui.RoleButton, "下一页"); ok {
				h.ClickAt(next.Bounds.Center())
			}
		},
		Fires: func() int { return calls },
	})
}

func TestPageNavDisabledContract(t *testing.T) {
	calls := 0
	page := ui.NewSignal(2)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return table.PageNav(page.Get, 6, table.PageNavOptions{
				Label:        prop.Str("Pages"),
				OnPageChange: func(int) { calls++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			page.Set(3)
			h.Frame()
			page.Set(2)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if next, ok := h.AccessByRole(ui.RoleButton, "下一页"); ok {
				h.ClickAt(next.Bounds.Center())
			}
		},
		Fires: func() int { return calls },
	})
}
