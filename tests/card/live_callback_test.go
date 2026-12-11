package card_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallDeferredSummaryAndTrailingCallbacksValidateLiveState(t *testing.T) {
	t.Run("summary-link-press-mutate-release", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			mutate   func(o *card.ToolCallOptions, lateDisabled *bool, swapped *int)
			wantOld  int
			wantSwap int
		}{
			{
				name:   "clears-callback",
				mutate: func(o *card.ToolCallOptions, _ *bool, _ *int) { o.OnOpenSummary = nil },
			},
			{
				name:   "clears-summary",
				mutate: func(o *card.ToolCallOptions, _ *bool, _ *int) { o.Summary = "" },
			},
			{
				name:   "late-parent-disabled",
				mutate: func(_ *card.ToolCallOptions, lateDisabled *bool, _ *int) { *lateDisabled = true },
			},
			{
				name: "swaps-callback",
				mutate: func(o *card.ToolCallOptions, _ *bool, swapped *int) {
					o.OnOpenSummary = func() { *swapped++ }
				},
				wantSwap: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := false
				oldCalls, swappedCalls := 0, 0
				lateDisabled := false
				opts := card.ToolCallOptions{
					Style:            card.ToolCallOutlined,
					Name:             "Edit",
					Summary:          "main.go",
					OpenSummaryLabel: "Open main.go",
					OnOpenSummary:    func() { oldCalls++ },
					Icon:             icons.FilePenLine(),
					Succeeded:        true,
					ReduceMotion:     true,
				}
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).FillWidth().Padding(12).Children(func() {
						card.ToolCall(c.Key("call"), &open, opts)
					}).Disabled(lateDisabled)
				}, 420, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()

				btn, ok := tt.AccessByRole(ui.RoleButton, "Open main.go")
				if !ok {
					t.Fatal("missing summary link button")
				}
				x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.Press(x, y)
				tc.mutate(&opts, &lateDisabled, &swappedCalls)
				tt.Release(x, y)

				if oldCalls != tc.wantOld || swappedCalls != tc.wantSwap {
					t.Fatalf("%s: old=%d (want %d), swapped=%d (want %d)", tc.name, oldCalls, tc.wantOld, swappedCalls, tc.wantSwap)
				}
			})
		}
	})

	t.Run("trailing-action-press-mutate-release", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			mutate   func(o *card.ToolCallOptions, lateDisabled *bool, swapped *int)
			wantOld  int
			wantSwap int
		}{
			{
				name:   "removes-trailing-action",
				mutate: func(o *card.ToolCallOptions, _ *bool, _ *int) { o.TrailingAction = nil },
			},
			{
				name:   "clears-trailing-onclick",
				mutate: func(o *card.ToolCallOptions, _ *bool, _ *int) { o.TrailingAction.OnClick = nil },
			},
			{
				name:   "clears-trailing-icon",
				mutate: func(o *card.ToolCallOptions, _ *bool, _ *int) { o.TrailingAction.Icon = nil },
			},
			{
				name:   "late-parent-disabled",
				mutate: func(_ *card.ToolCallOptions, lateDisabled *bool, _ *int) { *lateDisabled = true },
			},
			{
				name: "swaps-trailing-onclick",
				mutate: func(o *card.ToolCallOptions, _ *bool, swapped *int) {
					o.TrailingAction.OnClick = func() { *swapped++ }
				},
				wantSwap: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := false
				oldCalls, swappedCalls := 0, 0
				lateDisabled := false
				opts := card.ToolCallOptions{
					Style:        card.ToolCallOutlined,
					Name:         "Edit",
					Summary:      "main.go",
					Icon:         icons.FilePenLine(),
					Succeeded:    true,
					ReduceMotion: true,
					TrailingAction: &card.ToolCallAction{
						Icon:    icons.FileDiff(),
						Label:   "Open diff",
						OnClick: func() { oldCalls++ },
					},
				}
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).FillWidth().Padding(12).Children(func() {
						card.ToolCallHeader(c.Key("hdr"), &open, opts)
					}).Disabled(lateDisabled)
				}, 420, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()

				btn, ok := tt.AccessByRole(ui.RoleButton, "Open diff")
				if !ok {
					t.Fatal("missing trailing action button")
				}
				x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
				tt.Press(x, y)
				tc.mutate(&opts, &lateDisabled, &swappedCalls)
				tt.Release(x, y)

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
				mutate    func(openA, openB *bool, ptr **bool, hasContent, lateDisabled *bool)
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name:      "late-parent-disabled",
					mutate:    func(_, _ *bool, _ **bool, _, lateDisabled *bool) { *lateDisabled = true },
					wantOpenA: false,
				},
				{
					name:      "removes-content",
					mutate:    func(_, _ *bool, _ **bool, hasContent, _ *bool) { *hasContent = false },
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *bool, ptr **bool, _, _ *bool) { *ptr = nil },
					wantOpenA: false,
				},
				{
					name:      "swaps-expanded-pointer",
					mutate:    func(_, openB *bool, ptr **bool, _, _ *bool) { *ptr = openB },
					wantOpenA: false,
					wantOpenB: true,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *bool, _ **bool, _, _ *bool) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA, openB := false, false
					ptr := &openA
					hasContent, lateDisabled := true, false
					var cardBounds ui.Rect
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						var content func()
						if hasContent {
							content = func() { ui.Box(c).FillWidth().Height(80) }
						}
						ui.Column(c).Width(360).Padding(8).Children(func() {
							cardBounds = card.ExpandableCard(c.Key("exp"), ptr, card.ExpandableCardOptions{
								Title:        "Panel",
								ReduceMotion: reduced,
							}, content).Bounds()
						}).Disabled(lateDisabled)
					}, 420, 220)
					tt.Frame()
					closedH := cardBounds.H

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Panel")
					if !ok {
						t.Fatal("missing disclosure trigger")
					}
					x, y := trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2
					tt.Press(x, y)
					tc.mutate(&openA, &openB, &ptr, &hasContent, &lateDisabled)
					tt.Release(x, y)

					if openA != tc.wantOpenA || openB != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA, tc.wantOpenA, openB, tc.wantOpenB)
					}
					if tc.name == "normal-click-toggles-once" && !reduced {
						tt.Advance(60 * time.Millisecond)
						tt.Frame()
						midH := cardBounds.H
						tt.Advance(time.Second)
						tt.Frame()
						openH := cardBounds.H
						if midH <= closedH+1 || midH >= openH-1 || tt.FramePending() {
							t.Fatalf("non-reduced ExpandableCard lost smooth native disclosure progress: closed=%.1f mid=%.1f open=%.1f pending=%v",
								closedH, midH, openH, tt.FramePending())
						}
					}
				})
			}
		})

		t.Run("toolcall/"+mode, func(t *testing.T) {
			for _, tc := range []struct {
				name      string
				mutate    func(openA, openB *bool, ptr **bool, hasDetail, lateDisabled *bool)
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name:      "late-parent-disabled",
					mutate:    func(_, _ *bool, _ **bool, _, lateDisabled *bool) { *lateDisabled = true },
					wantOpenA: false,
				},
				{
					name:      "removes-detail",
					mutate:    func(_, _ *bool, _ **bool, hasDetail, _ *bool) { *hasDetail = false },
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *bool, ptr **bool, _, _ *bool) { *ptr = nil },
					wantOpenA: false,
				},
				{
					name:      "swaps-expanded-pointer",
					mutate:    func(_, openB *bool, ptr **bool, _, _ *bool) { *ptr = openB },
					wantOpenA: false,
					wantOpenB: true,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *bool, _ **bool, _, _ *bool) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA, openB := false, false
					ptr := &openA
					hasDetail, lateDisabled := true, false
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						var detail func()
						if hasDetail {
							detail = func() { ui.Text(c, "Detail body") }
						}
						ui.Column(c).FillWidth().Padding(8).Children(func() {
							card.ToolCall(c.Key("call"), ptr, card.ToolCallOptions{
								Style:        card.ToolCallOutlined,
								Name:         "Command",
								Summary:      "go test",
								Status:       "Done",
								Succeeded:    true,
								ReduceMotion: reduced,
								Detail:       detail,
							})
						}).Disabled(lateDisabled)
					}, 420, 160)
					tt.Frame()

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Command go test Done")
					if !ok {
						t.Fatal("missing ToolCall disclosure trigger")
					}
					x, y := trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2
					tt.Press(x, y)
					tc.mutate(&openA, &openB, &ptr, &hasDetail, &lateDisabled)
					tt.Release(x, y)

					if openA != tc.wantOpenA || openB != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA, tc.wantOpenA, openB, tc.wantOpenB)
					}
					if tc.name == "normal-click-toggles-once" {
						if !reduced {
							if !tt.FramePending() {
								t.Fatal("non-reduced ToolCall click did not schedule disclosure transition")
							}
							tt.Advance(time.Second)
						}
						if tt.FramePending() || !tt.HasText("Detail body") {
							t.Fatalf("ToolCall did not settle open: pending=%v visible=%v", tt.FramePending(), tt.HasText("Detail body"))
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
				mutate    func(openA, openB *bool, ptr **bool, lateDisabled *bool)
				wantOpenA bool
				wantOpenB bool
			}{
				{
					name:      "late-parent-disabled",
					mutate:    func(_, _ *bool, _ **bool, lateDisabled *bool) { *lateDisabled = true },
					wantOpenA: false,
				},
				{
					name:      "nils-expanded-pointer",
					mutate:    func(_, _ *bool, ptr **bool, _ *bool) { *ptr = nil },
					wantOpenA: false,
				},
				{
					name:      "swaps-expanded-pointer",
					mutate:    func(_, openB *bool, ptr **bool, _ *bool) { *ptr = openB },
					wantOpenA: false,
					wantOpenB: true,
				},
				{
					name:      "normal-click-toggles-once",
					mutate:    func(_, _ *bool, _ **bool, _ *bool) {},
					wantOpenA: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					openA, openB := false, false
					ptr := &openA
					lateDisabled := false
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						o := card.ToolCallOptions{
							Name:      "Edit",
							NameWidth: 80,
							Summary:   "main.go",
							Status:    "Done",
							Succeeded: true,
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
						ui.Column(c).FillWidth().Padding(8).Children(func() {
							card.ToolCallHeader(c.Key("hdr"), ptr, o)
						}).Disabled(lateDisabled)
					}, 420, 100)
					tt.Frame()

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Edit main.go Done")
					if !ok {
						t.Fatal("missing ToolCallHeader disclosure trigger")
					}
					// Click the passive name column so split-layer clicks hit the disclosure, not the summary link.
					x, y := trig.Bounds.X+36, trig.Bounds.Y+trig.Bounds.H/2
					tt.Press(x, y)
					tc.mutate(&openA, &openB, &ptr, &lateDisabled)
					tt.Release(x, y)

					if openA != tc.wantOpenA || openB != tc.wantOpenB {
						t.Fatalf("%s: openA=%v (want %v), openB=%v (want %v)", tc.name, openA, tc.wantOpenA, openB, tc.wantOpenB)
					}
					if tc.name == "normal-click-toggles-once" {
						if !tt.FramePending() {
							t.Fatal("non-reduced ToolCallHeader click did not schedule chevron animation")
						}
						tt.Advance(time.Second)
						if tt.FramePending() {
							t.Fatal("ToolCallHeader chevron animation did not settle")
						}
					}
				})
			}
		})
	}

	t.Run("toolcall-header/plain-caller-bind-focus-and-space", func(t *testing.T) {
		open := false
		lateDisabled := false
		var callerHandle ui.Handle
		var focused bool
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).FillWidth().Padding(8).Children(func() {
				card.ToolCallHeader(c.Key("plain-bind"), &open, card.ToolCallOptions{
					Name:         "Edit",
					Summary:      "main.go",
					Status:       "Done",
					Succeeded:    true,
					ReduceMotion: true,
				}).Bind(&callerHandle)
			}).Disabled(lateDisabled)
			focused = callerHandle.Focused(c)
		}, 420, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Key(0, ui.KeyTab)
		if !focused {
			t.Fatal("caller Handle did not observe focus on plain ToolCallHeader")
		}
		tt.Key(0, ui.KeySpace)
		if !open {
			t.Fatal("Space did not toggle plain ToolCallHeader")
		}
		lateDisabled = true
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		if !open {
			t.Fatal("Space toggled plain ToolCallHeader after late parent disabled")
		}
	})

	t.Run("toolgroup-header-late-parent-disabled", func(t *testing.T) {
		var state card.ToolGroupState
		lateDisabled := false
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).FillWidth().Padding(8).Children(func() {
				card.ToolGroup(c.Key("grp-disc"), &state, card.ToolGroupOptions{
					Header: card.ToolCallOptions{Name: "Process", Summary: "2 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
					Rows:   func() { ui.Text(c, "Child") },
				})
			}).Disabled(lateDisabled)
		}, 420, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Process 2 calls Done")
		if !ok || !trig.Expanded {
			t.Fatalf("expected initially open ToolGroup disclosure, ok=%v expanded=%v", ok, trig.Expanded)
		}
		x, y := trig.Bounds.X+trig.Bounds.W/2, trig.Bounds.Y+trig.Bounds.H/2
		tt.Press(x, y)
		lateDisabled = true
		tt.Release(x, y)

		after, ok := tt.AccessByRole(ui.RoleDisclosure, "Process 2 calls Done")
		if !ok || !after.Expanded {
			t.Fatalf("late-parent-disabled ToolGroup disclosure collapsed: ok=%v expanded=%v", ok, after.Expanded)
		}
	})

	t.Run("toolcall-escape-honors-late-parent-disabled", func(t *testing.T) {
		open := true
		lateDisabled := false
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).FillWidth().Padding(8).Children(func() {
				card.ToolCall(c.Key("esc"), &open, card.ToolCallOptions{
					Style:        card.ToolCallOutlined,
					Name:         "Command",
					Summary:      "go test",
					Status:       "Done",
					Succeeded:    true,
					ReduceMotion: true,
					Detail: func() {
						ui.Button(c.Key("inner"), "Inspect")
					},
				})
			}).Disabled(lateDisabled)
		}, 420, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		if err := tt.Click("Inspect"); err != nil {
			t.Fatal(err)
		}
		lateDisabled = true
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		if !open {
			t.Fatal("Escape closed a ToolCall whose ancestor became disabled")
		}
	})
}

func TestToolGroupFilterActionValidatesLiveFiltersAndDisabledState(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mutate     func(filters *[]card.ToolGroupFilter, lateDisabled *bool)
		wantFilter string
	}{
		{
			name: "filter-removed-before-release",
			mutate: func(filters *[]card.ToolGroupFilter, _ *bool) {
				*filters = []card.ToolGroupFilter{{ID: "edit", Label: "Edit", Count: 2}}
			},
			wantFilter: "",
		},
		{
			name: "filter-count-drops-to-zero",
			mutate: func(filters *[]card.ToolGroupFilter, _ *bool) {
				(*filters)[0].Count = 0
			},
			wantFilter: "",
		},
		{
			name: "late-parent-disabled",
			mutate: func(_ *[]card.ToolGroupFilter, lateDisabled *bool) {
				*lateDisabled = true
			},
			wantFilter: "",
		},
		{
			name:       "live-filter-still-valid",
			mutate:     func(_ *[]card.ToolGroupFilter, _ *bool) {},
			wantFilter: "read",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state card.ToolGroupState
			lateDisabled := false
			filters := []card.ToolGroupFilter{
				{ID: "read", Label: "Read", Count: 3},
				{ID: "edit", Label: "Edit", Count: 2},
			}
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).FillWidth().Padding(8).Children(func() {
					card.ToolGroup(c.Key("grp"), &state, card.ToolGroupOptions{
						Header:  card.ToolCallOptions{Name: "Process", Summary: "5 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
						Filters: filters,
						Rows:    func() { ui.Text(c, "Child") },
					})
				}).Disabled(lateDisabled)
			}, 600, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			btn, ok := tt.AccessByRole(ui.RoleToggleButton, "Read 3")
			if !ok {
				t.Fatal("missing Read 3 filter button")
			}
			x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			tt.Press(x, y)
			tc.mutate(&filters, &lateDisabled)
			tt.Release(x, y)

			if state.Filter() != tc.wantFilter {
				t.Fatalf("%s: Filter() = %q, want %q", tc.name, state.Filter(), tc.wantFilter)
			}
		})
	}
}

func BenchmarkToolCallRebuild(b *testing.B) {
	open := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolCall(c.Key("call"), &open, card.ToolCallOptions{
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
				Detail:           func() { ui.Text(c, "detail body") },
			})
		})
	}, 460, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkToolGroupRebuild(b *testing.B) {
	var state card.ToolGroupState
	filters := []card.ToolGroupFilter{
		{ID: "read", Label: "Read", Count: 3, Priority: card.ToolGroupFilterCompleted},
		{ID: "edit", Label: "Edit", Count: 2, Priority: card.ToolGroupFilterRunning},
		{ID: "approval", Label: "Approvals", Count: 1, Priority: card.ToolGroupFilterPending},
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolGroup(c.Key("grp"), &state, card.ToolGroupOptions{
				Header:  card.ToolCallOptions{Name: "Execution", Summary: "6 calls", Status: "Done", Succeeded: true, ReduceMotion: true},
				Filters: filters,
				Rows: func() {
					card.ToolCall(c.Key("r1"), nil, card.ToolCallOptions{Name: "Read", Summary: "a.go", Succeeded: true, ReduceMotion: true})
					card.ToolCall(c.Key("r2"), nil, card.ToolCallOptions{Name: "Edit", Summary: "b.go", Succeeded: true, ReduceMotion: true})
				},
			})
		})
	}, 620, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}
