package card_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallDeferredSummaryAndTrailingCallbacksValidateLiveState(t *testing.T) {
	t.Run("summary-link-press-mutate-release", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			mutate   func(summary *ui.Signal[string], onOpen *ui.Signal[func()], lateDisabled *ui.Signal[bool], swapped *int)
			wantOld  int
			wantSwap int
		}{
			{
				name:   "clears-callback",
				mutate: func(_ *ui.Signal[string], onOpen *ui.Signal[func()], _ *ui.Signal[bool], _ *int) { onOpen.Set(nil) },
			},
			{
				name:   "clears-summary",
				mutate: func(summary *ui.Signal[string], _ *ui.Signal[func()], _ *ui.Signal[bool], _ *int) { summary.Set("") },
			},
			{
				name: "late-parent-disabled",
				mutate: func(_ *ui.Signal[string], _ *ui.Signal[func()], lateDisabled *ui.Signal[bool], _ *int) {
					lateDisabled.Set(true)
				},
			},
			{
				name: "swaps-callback",
				mutate: func(_ *ui.Signal[string], onOpen *ui.Signal[func()], _ *ui.Signal[bool], swapped *int) {
					onOpen.Set(func() { *swapped++ })
				},
				wantSwap: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				oldCalls, swappedCalls := 0, 0
				summary := ui.NewSignal("main.go")
				onOpen := ui.NewSignalFunc[func()](func() { oldCalls++ }, nil)
				lateDisabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(lateDisabled).Children(func() {
						card.ToolCall(open, card.ToolCallOptions{
							Style:             card.ToolCallOutlined,
							Name:              "Edit",
							SummaryFunc:       summary.Get,
							OpenSummaryLabel:  "Open main.go",
							OnOpenSummaryFunc: onOpen.Get,
							Icon:              icons.FilePenLine(),
							Succeeded:         true,
							ReduceMotion:      true,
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
				tc.mutate(summary, onOpen, lateDisabled, &swappedCalls)
				tt.Release(pt)

				if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
					t.Fatalf("%s: old=%d (want %d), swapped=%d (want %d)", tc.name, oldCalls, tc.wantOld, swappedCalls, tc.wantSwap)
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
						card.ToolCallHeader(open, card.ToolCallOptions{
							Style:              card.ToolCallOutlined,
							Name:               "Edit",
							Summary:            "main.go",
							Icon:               icons.FilePenLine(),
							Succeeded:          true,
							ReduceMotion:       true,
							TrailingActionFunc: actSig.Get,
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
				name      string
				mutate    func(openA, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], hasContent, lateDisabled *ui.Signal[bool])
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], _, lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpenA: false,
				},
				{
					name: "removes-content",
					mutate: func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], hasContent, _ *ui.Signal[bool]) {
						hasContent.Set(false)
					},
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) { ptr.Set(nil) },
					wantOpenA: false,
				},
				{
					// Same-dispatch owner swap blocks stale release on both old and new owners.
					name: "swaps-expanded-pointer",
					mutate: func(_, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) {
						ptr.Set(openB)
					},
					wantOpenA: false,
					wantOpenB: false,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA := ui.NewSignal(false)
					openB := ui.NewSignal(false)
					ptr := ui.NewSignal(openA)
					hasContent := ui.NewSignal(true)
					lateDisabled := ui.NewSignal(false)
					var cardEl ui.Element
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(360), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							cardEl = card.ExpandableCard(nil, card.ExpandableCardOptions{
								ExpandedFunc: ptr.Get,
								Title:        "Panel",
								ReduceMotion: reduced,
								ContentFunc: func() func() {
									if !hasContent.Get() {
										return nil
									}
									return func() { ui.Box().Style(s.Width(s.Fill), s.Height(80)) }
								},
							}, nil)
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
					tc.mutate(openA, openB, ptr, hasContent, lateDisabled)
					tt.Release(pt)

					if openA.Peek() != tc.wantOpenA || openB.Peek() != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA.Peek(), tc.wantOpenA, openB.Peek(), tc.wantOpenB)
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
				name      string
				mutate    func(openA, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], hasDetail, lateDisabled *ui.Signal[bool])
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], _, lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpenA: false,
				},
				{
					name: "removes-detail",
					mutate: func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], hasDetail, _ *ui.Signal[bool]) {
						hasDetail.Set(false)
					},
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) { ptr.Set(nil) },
					wantOpenA: false,
				},
				{
					name: "swaps-expanded-pointer",
					mutate: func(_, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) {
						ptr.Set(openB)
					},
					wantOpenA: false,
					wantOpenB: false,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], _, _ *ui.Signal[bool]) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA := ui.NewSignal(false)
					openB := ui.NewSignal(false)
					ptr := ui.NewSignal(openA)
					hasDetail := ui.NewSignal(true)
					lateDisabled := ui.NewSignal(false)
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							card.ToolCall(nil, card.ToolCallOptions{
								ExpandedFunc: ptr.Get,
								Style:        card.ToolCallOutlined,
								Name:         "Command",
								Summary:      "go test",
								Status:       "Done",
								Succeeded:    true,
								ReduceMotion: reduced,
								DetailFunc: func() func() {
									if !hasDetail.Get() {
										return nil
									}
									return func() { ui.Text("Detail body") }
								},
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
					tc.mutate(openA, openB, ptr, hasDetail, lateDisabled)
					tt.Release(pt)

					if openA.Peek() != tc.wantOpenA || openB.Peek() != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA.Peek(), tc.wantOpenA, openB.Peek(), tc.wantOpenB)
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

	for _, split := range []bool{false, true} {
		kind := "plain"
		if split {
			kind = "split-layer"
		}
		t.Run("toolcall-header/"+kind, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				mutate    func(openA, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], lateDisabled *ui.Signal[bool])
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _ *ui.Signal[bool]) { ptr.Set(nil) },
					wantOpenA: false,
				},
				{
					name:      "swaps-expanded-pointer",
					mutate:    func(_, openB *ui.Signal[bool], ptr *ui.Signal[*ui.Signal[bool]], _ *ui.Signal[bool]) { ptr.Set(openB) },
					wantOpenA: false,
					wantOpenB: false,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *ui.Signal[bool], _ *ui.Signal[*ui.Signal[bool]], _ *ui.Signal[bool]) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA := ui.NewSignal(false)
					openB := ui.NewSignal(false)
					ptr := ui.NewSignal(openA)
					lateDisabled := ui.NewSignal(false)
					h := testkit.New(t, func() {
						o := card.ToolCallOptions{
							ExpandedFunc: ptr.Get,
							Name:         "Edit",
							NameWidth:    80,
							Summary:      "main.go",
							Status:       "Done",
							Succeeded:    true,
						}
						if split {
							o.OnOpenSummary = func() {}
							o.OpenSummaryLabel = "Open main.go"
							o.TrailingAction = &card.ToolCallAction{
								Icon:    icons.FileDiff(),
								Label:   "Open diff",
								OnClick: func() {},
							}
						}
						ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							card.ToolCallHeader(nil, o)
						})
					}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight))
					tt := h.Tester
					tt.Frame()

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Edit main.go Done")
					if !ok {
						t.Fatal("missing ToolCallHeader disclosure trigger")
					}
					pt := ui.Point{X: trig.Bounds.X + 36, Y: trig.Bounds.Y + trig.Bounds.H/2}
					tt.Press(pt, 0)
					tc.mutate(openA, openB, ptr, lateDisabled)
					tt.Release(pt)

					if openA.Peek() != tc.wantOpenA || openB.Peek() != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA.Peek(), tc.wantOpenA, openB.Peek(), tc.wantOpenB)
					}
					if tc.name == "normal-click-toggles-once" {
						if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
							t.Fatal("non-reduced ToolCallHeader click did not schedule chevron animation")
						}
						tt.Advance(time.Second)
						if tt.FrameRequested() || tt.Timers() != 0 {
							t.Fatal("ToolCallHeader chevron animation did not settle")
						}
					}
				})
			}
		})
	}

	t.Run("toolcall-header/plain-caller-element-focus-and-space", func(t *testing.T) {
		open := ui.NewSignal(false)
		lateDisabled := ui.NewSignal(false)
		var hdrEl ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
				hdrEl = card.ToolCallHeader(open, card.ToolCallOptions{
					Name:         "Edit",
					Summary:      "main.go",
					Status:       "Done",
					Succeeded:    true,
					ReduceMotion: true,
				})
			})
		}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.Key(0, ui.KeyTab)
		if !ui.Untrack(hdrEl.Focused) {
			t.Fatal("caller Element did not observe focus on plain ToolCallHeader")
		}
		tt.Key(0, ui.KeySpace)
		if !open.Peek() {
			t.Fatal("Space did not toggle plain ToolCallHeader")
		}
		lateDisabled.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		if !open.Peek() {
			t.Fatal("Space toggled plain ToolCallHeader after late parent disabled")
		}
	})

	t.Run("toolgroup-header-late-parent-disabled", func(t *testing.T) {
		state := card.NewToolGroupState()
		lateDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Disabled(lateDisabled).Children(func() {
				card.ToolGroup(state, card.ToolGroupOptions{
					Header: card.ToolCallOptions{Name: "Process", Summary: "2 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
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
					Style:        card.ToolCallOutlined,
					Name:         "Command",
					Summary:      "go test",
					Status:       "Done",
					Succeeded:    true,
					ReduceMotion: true,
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
						Header:      card.ToolCallOptions{Name: "Process", Summary: "5 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
						FiltersFunc: filters.Get,
						Rows:        func() { ui.Text("Child") },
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

func BenchmarkToolCallRebuild(b *testing.B) {
	open := ui.NewSignal(false)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			card.ToolCall(open, card.ToolCallOptions{
				Style:            card.ToolCallOutlined,
				Name:             "Edit",
				NameWidth:        84,
				Summary:          "ui/card/tool_call_header.go",
				OpenSummaryLabel: "Open tool_call_header.go",
				OnOpenSummary:    func() {},
				DiffStats:        &card.ToolCallDiffStats{Added: 24, Deleted: 3},
				TrailingAction:   &card.ToolCallAction{Icon: icons.FileDiff(), Label: "Open diff", OnClick: func() {}},
				Icon:             icons.FilePenLine(),
				Status:           "Done",
				Elapsed:          "0.2 s",
				Succeeded:        true,
				ReduceMotion:     true,
				Detail:           func() { ui.Text("detail body") },
			})
		})
	}, testkit.WithSize(460, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.Frame()
	}
}

func BenchmarkToolGroupRebuild(b *testing.B) {
	state := card.NewToolGroupState()
	filters := []card.ToolGroupFilter{
		{ID: "read", Label: "Read", Count: 3, Priority: card.ToolGroupFilterCompleted},
		{ID: "edit", Label: "Edit", Count: 2, Priority: card.ToolGroupFilterRunning},
		{ID: "approval", Label: "Approvals", Count: 1, Priority: card.ToolGroupFilterPending},
	}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			card.ToolGroup(state, card.ToolGroupOptions{
				Header:  card.ToolCallOptions{Name: "Execution", Summary: "6 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
				Filters: filters,
				Rows: func() {
					card.ToolCall(nil, card.ToolCallOptions{Name: "Read", Summary: "a.go", Succeeded: true, ReduceMotion: true})
					card.ToolCall(nil, card.ToolCallOptions{Name: "Edit", Summary: "b.go", Succeeded: true, ReduceMotion: true})
				},
			})
		})
	}, testkit.WithSize(620, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.Frame()
	}
}
