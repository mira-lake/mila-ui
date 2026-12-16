package card_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallDeferredSummaryAndTrailingCallbacksValidateLiveState(t *testing.T) {
	t.Run("summary-link-press-mutate-release", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			mutate    func(summary *ui.Signal[string], lateDisabled *ui.Signal[bool])
			wantCalls int
		}{
			{
				name:   "clears-summary",
				mutate: func(summary *ui.Signal[string], _ *ui.Signal[bool]) { summary.Set("") },
			},
			{
				name: "late-parent-disabled",
				mutate: func(_ *ui.Signal[string], lateDisabled *ui.Signal[bool]) {
					lateDisabled.Set(true)
				},
			},
			{
				name:      "normal-click",
				mutate:    func(_ *ui.Signal[string], _ *ui.Signal[bool]) {},
				wantCalls: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				calls := 0
				summary := ui.NewSignal("main.go")
				lateDisabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(lateDisabled).Children(func() {
						card.ToolCall(open, card.ToolCallOptions{
							Style:            card.ToolCallOutlined,
							Name:             prop.Str("Edit"),
							Summary:          summary.Get,
							OpenSummaryLabel: prop.Str("Open main.go"),
							OnOpenSummary:    func() { calls++ },
							Icon:             icons.FilePenLine(),
							Succeeded:        prop.True,
						})
					})
				}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.Frame()

				btn, ok := tt.AccessByRole(ui.RoleButton, "Open main.go")
				if !ok {
					t.Fatal("missing summary link button")
				}
				pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				tt.Press(pt, 0)
				tc.mutate(summary, lateDisabled)
				tt.Release(pt)

				if calls != tc.wantCalls {
					t.Fatalf("%s: calls=%d (want %d)", tc.name, calls, tc.wantCalls)
				}
			})
		}
	})

	t.Run("trailing-action-press-mutate-release", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			mutate   func(act *ui.Signal[*card.ToolCallAction], lateDisabled *ui.Signal[bool], swapped *int)
			wantOld  int
			wantSwap int
		}{
			{
				name:   "removes-trailing-action",
				mutate: func(act *ui.Signal[*card.ToolCallAction], _ *ui.Signal[bool], _ *int) { act.Set(nil) },
			},
			{
				name: "clears-trailing-onclick",
				mutate: func(act *ui.Signal[*card.ToolCallAction], _ *ui.Signal[bool], _ *int) {
					cp := *act.Peek()
					cp.OnClick = nil
					act.Set(&cp)
				},
			},
			{
				name: "clears-trailing-icon",
				mutate: func(act *ui.Signal[*card.ToolCallAction], _ *ui.Signal[bool], _ *int) {
					cp := *act.Peek()
					cp.Icon = nil
					act.Set(&cp)
				},
			},
			{
				name: "late-parent-disabled",
				mutate: func(_ *ui.Signal[*card.ToolCallAction], lateDisabled *ui.Signal[bool], _ *int) {
					lateDisabled.Set(true)
				},
			},
			{
				name: "swaps-trailing-onclick",
				mutate: func(act *ui.Signal[*card.ToolCallAction], _ *ui.Signal[bool], swapped *int) {
					cp := *act.Peek()
					cp.OnClick = func() { *swapped++ }
					act.Set(&cp)
				},
				wantSwap: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				oldCalls, swappedCalls := 0, 0
				lateDisabled := ui.NewSignal(false)
				actSig := ui.NewSignal(&card.ToolCallAction{
					Icon:    icons.FileDiff(),
					Label:   "Open diff",
					OnClick: func() { oldCalls++ },
				})
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(lateDisabled).Children(func() {
						card.ToolCall(open, card.ToolCallOptions{
							Style:          card.ToolCallOutlined,
							Name:           prop.Str("Edit"),
							Summary:        prop.Str("main.go"),
							Icon:           icons.FilePenLine(),
							Succeeded:      prop.True,
							TrailingAction: actSig.Get,
							Detail:         func() { ui.Text("body") },
						})
					})
				}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.Frame()

				btn, ok := tt.AccessByRole(ui.RoleButton, "Open diff")
				if !ok {
					t.Fatal("missing trailing action button")
				}
				pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
				tt.Press(pt, 0)
				tc.mutate(actSig, lateDisabled, &swappedCalls)
				tt.Release(pt)

				if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
					t.Fatalf("%s: old=%d (want %d), swapped=%d (want %d)", tc.name, oldCalls, tc.wantOld, swappedCalls, tc.wantSwap)
				}
			})
		}
	})
}

func TestExpandableCardAndToolCallDisclosureCallbacksValidateLiveState(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		mode := "animated"
		if reduced {
			mode = "reduced"
		}
		t.Run("expandable/"+mode, func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				mutate   func(lateDisabled *ui.Signal[bool])
				wantOpen bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpen: false,
				},
				{
					name:     "normal-click-toggles-once",
					mutate:   func(_ *ui.Signal[bool]) {},
					wantOpen: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					open := ui.NewSignal(false)
					lateDisabled := ui.NewSignal(false)
					var cardEl ui.Element
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(360), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							theme.WithReducedMotion(ui.NewSignal(reduced), func() {
								cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{
									Title: prop.Str("Panel"),
								}, func() { ui.Box().Style(s.Width(s.Fill), s.Height(80)) })
							})
						})
					}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceLight))
					tt := h.Tester
					tt.Frame()
					closedH := cardEl.Bounds().H

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Panel")
					if !ok {
						t.Fatal("missing disclosure trigger")
					}
					pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
					tt.Press(pt, 0)
					tc.mutate(lateDisabled)
					tt.Release(pt)

					if open.Peek() != tc.wantOpen {
						t.Fatalf("%s: open=%v (want %v)", tc.name, open.Peek(), tc.wantOpen)
					}
					if tc.name == "normal-click-toggles-once" && !reduced {
						tt.Advance(60 * time.Millisecond)
						tt.Frame()
						midH := cardEl.Bounds().H
						tt.Advance(time.Second)
						tt.Frame()
						openH := cardEl.Bounds().H
						if midH <= closedH+1 || midH >= openH-1 || tt.FrameRequested() || tt.Timers() != 0 {
							t.Fatalf("non-reduced ExpandableCard lost smooth native disclosure progress: closed=%.1f mid=%.1f open=%.1f req=%v timers=%d",
								closedH, midH, openH, tt.FrameRequested(), tt.Timers())
						}
					}
				})
			}
		})

		t.Run("toolcall/"+mode, func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				mutate   func(lateDisabled *ui.Signal[bool])
				wantOpen bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpen: false,
				},
				{
					name:     "normal-click-toggles-once",
					mutate:   func(_ *ui.Signal[bool]) {},
					wantOpen: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					open := ui.NewSignal(false)
					lateDisabled := ui.NewSignal(false)
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							theme.WithReducedMotion(ui.NewSignal(reduced), func() {
								card.ToolCall(open, card.ToolCallOptions{
									Style:     card.ToolCallOutlined,
									Name:      prop.Str("Command"),
									Summary:   prop.Str("go test"),
									Status:    prop.Str("Done"),
									Succeeded: prop.True,
									Detail:    func() { ui.Text("Detail body") },
								})
							})
						})
					}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight))
					tt := h.Tester
					tt.Frame()

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Command go test Done")
					if !ok {
						t.Fatal("missing ToolCall disclosure trigger")
					}
					pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
					tt.Press(pt, 0)
					tc.mutate(lateDisabled)
					tt.Release(pt)

					if open.Peek() != tc.wantOpen {
						t.Fatalf("%s: open=%v (want %v)", tc.name, open.Peek(), tc.wantOpen)
					}
					if tc.name == "normal-click-toggles-once" {
						if !reduced {
							if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
								t.Fatal("non-reduced ToolCall click did not schedule disclosure transition")
							}
							tt.Advance(time.Second)
						}
						if tt.FrameRequested() || tt.Timers() != 0 || !tt.HasText("Detail body") {
							t.Fatalf("ToolCall did not settle open: req=%v timers=%d visible=%v", tt.FrameRequested(), tt.Timers(), tt.HasText("Detail body"))
						}
					}
				})
			}
		})
	}

	t.Run("toolgroup-header-late-parent-disabled", func(t *testing.T) {
		state := card.NewToolGroupState()
		lateDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
				card.ToolGroup(state, card.ToolGroupOptions{
					Header: card.ToolCallOptions{Name: prop.Str("Process"), Summary: prop.Str("2 calls"), Status: prop.Str("Done"), Succeeded: prop.True},
					Rows:   func() { ui.Text("Child") },
				})
			})
		}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.Frame()

		trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Process 2 calls Done")
		if !ok || !trig.Expanded {
			t.Fatalf("expected initially open ToolGroup disclosure, ok=%v expanded=%v", ok, trig.Expanded)
		}
		pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
		tt.Press(pt, 0)
		lateDisabled.Set(true)
		tt.Release(pt)

		after, ok := tt.AccessByRole(ui.RoleDisclosure, "Process 2 calls Done")
		if !ok || !after.Expanded {
			t.Fatalf("late-parent-disabled ToolGroup disclosure collapsed: ok=%v expanded=%v", ok, after.Expanded)
		}
	})

	t.Run("toolcall-escape-honors-late-parent-disabled", func(t *testing.T) {
		open := ui.NewSignal(true)
		lateDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
				card.ToolCall(open, card.ToolCallOptions{
					Style:     card.ToolCallOutlined,
					Name:      prop.Str("Command"),
					Summary:   prop.Str("go test"),
					Status:    prop.Str("Done"),
					Succeeded: prop.True,
					Detail: func() {
						ui.Button("Inspect")
					},
				})
			})
		}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		if err := tt.Click("Inspect"); err != nil {
			t.Fatal(err)
		}
		lateDisabled.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		if !open.Peek() {
			t.Fatal("Escape closed a ToolCall whose ancestor became disabled")
		}
	})
}

func TestToolGroupFilterActionValidatesLiveFiltersAndDisabledState(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mutate     func(filters *ui.Signal[[]card.ToolGroupFilter], lateDisabled *ui.Signal[bool])
		wantFilter string
	}{
		{
			name: "filter-removed-before-release",
			mutate: func(filters *ui.Signal[[]card.ToolGroupFilter], _ *ui.Signal[bool]) {
				filters.Set([]card.ToolGroupFilter{{ID: "edit", Label: "Edit", Count: 2}})
			},
			wantFilter: "",
		},
		{
			name: "filter-count-drops-to-zero",
			mutate: func(filters *ui.Signal[[]card.ToolGroupFilter], _ *ui.Signal[bool]) {
				filters.Set([]card.ToolGroupFilter{
					{ID: "read", Label: "Read", Count: 0},
					{ID: "edit", Label: "Edit", Count: 2},
				})
			},
			wantFilter: "",
		},
		{
			name: "late-parent-disabled",
			mutate: func(_ *ui.Signal[[]card.ToolGroupFilter], lateDisabled *ui.Signal[bool]) {
				lateDisabled.Set(true)
			},
			wantFilter: "",
		},
		{
			name:       "live-filter-still-valid",
			mutate:     func(_ *ui.Signal[[]card.ToolGroupFilter], _ *ui.Signal[bool]) {},
			wantFilter: "read",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := card.NewToolGroupState()
			lateDisabled := ui.NewSignal(false)
			filters := ui.NewSignalFunc([]card.ToolGroupFilter{
				{ID: "read", Label: "Read", Count: 3},
				{ID: "edit", Label: "Edit", Count: 2},
			}, nil)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
					card.ToolGroup(state, card.ToolGroupOptions{
						Header:  card.ToolCallOptions{Name: prop.Str("Process"), Summary: prop.Str("5 calls"), Status: prop.Str("Done"), Succeeded: prop.True},
						Filters: filters.Get,
						Rows:    func() { ui.Text("Child") },
					})
				})
			}, testkit.WithSize(600, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()

			btn, ok := tt.AccessByRole(ui.RoleToggleButton, "Read 3")
			if !ok {
				t.Fatal("missing Read 3 filter button")
			}
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.Press(pt, 0)
			tc.mutate(filters, lateDisabled)
			tt.Release(pt)

			if state.Filter() != tc.wantFilter {
				t.Fatalf("%s: Filter() = %q, want %q", tc.name, state.Filter(), tc.wantFilter)
			}
		})
	}
}

// BenchmarkToolCallWarmFrame measures steady-state warm frames for a settled
// ToolCall header.
func BenchmarkToolCallWarmFrame(b *testing.B) {
	open := ui.NewSignal(false)
	stats := &card.ToolCallDiffStats{Added: 24, Deleted: 3}
	action := &card.ToolCallAction{Icon: icons.FileDiff(), Label: "Open diff", OnClick: func() {}}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			card.ToolCall(open, card.ToolCallOptions{
				Style:            card.ToolCallOutlined,
				Name:             prop.Str("Edit"),
				NameWidth:        84,
				Summary:          prop.Str("ui/card/tool_call_header.go"),
				OpenSummaryLabel: prop.Str("Open tool_call_header.go"),
				OnOpenSummary:    func() {},
				DiffStats:        func() *card.ToolCallDiffStats { return stats },
				TrailingAction:   func() *card.ToolCallAction { return action },
				Icon:             icons.FilePenLine(),
				Status:           prop.Str("Done"),
				Elapsed:          prop.Str("0.2 s"),
				Succeeded:        prop.True,
				Detail:           func() { ui.Text("detail body") },
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}

// BenchmarkToolGroupWarmFrame measures steady-state warm frames for a settled
// ToolGroup with filters and rows.
func BenchmarkToolGroupWarmFrame(b *testing.B) {
	state := card.NewToolGroupState()
	filters := []card.ToolGroupFilter{
		{ID: "read", Label: "Read", Count: 3, Priority: card.ToolGroupFilterCompleted},
		{ID: "edit", Label: "Edit", Count: 2, Priority: card.ToolGroupFilterRunning},
		{ID: "approval", Label: "Approvals", Count: 1, Priority: card.ToolGroupFilterPending},
	}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			card.ToolGroup(state, card.ToolGroupOptions{
				Header:  card.ToolCallOptions{Name: prop.Str("Execution"), Summary: prop.Str("6 calls"), Status: prop.Str("Done"), Succeeded: prop.True},
				Filters: func() []card.ToolGroupFilter { return filters },
				Rows: func() {
					card.ToolCall(nil, card.ToolCallOptions{Name: prop.Str("Read"), Summary: prop.Str("a.go"), Succeeded: prop.True})
					card.ToolCall(nil, card.ToolCallOptions{Name: prop.Str("Edit"), Summary: prop.Str("b.go"), Succeeded: prop.True})
				},
			})
		})
	}, testkit.WithSize(620, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}
