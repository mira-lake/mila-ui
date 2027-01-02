package planreview_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/x/planreview"
)

const (
	summaryOpenerLabel  = "Open plan · Review"
	trailingOpenerLabel = "Open plan in panel"
	detailOpenerLabel   = "Open plan"
)

func mountHistoryReview(t *testing.T, phase planreview.Phase) *reviewFixture {
	t.Helper()
	p := ready("Summary\n\nFirst paragraph")
	p.Phase = phase
	f := &reviewFixture{
		plan:    ui.NewSignal(p),
		visible: ui.NewSignal(false),
	}
	f.Harness = testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(440)).Children(func() {
				planreview.Card(&f.state, planreview.CardOptions{
					Plan:   f.plan.Get,
					OnOpen: func() { f.visible.Set(true) },
				})
			})
			ui.Show(f.visible, func() {
				ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
					planreview.Panel(&f.state, planreview.PanelOptions{
						Plan:    f.plan.Get,
						OnClose: func() { f.visible.Set(false) },
					})
				})
			})
		})
	}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
	f.SetLocale("en")
	f.SettleFrames(4)
	return f
}

func TestCollapsedHistoryCardReturnsFocusToHeaderOpener(t *testing.T) {
	for _, phase := range []struct {
		name   string
		phase  planreview.Phase
		header string
	}{
		{"decided", planreview.Decided, "Plan Review Execution started"},
		{"replaced", planreview.Replaced, "Plan Review Revision requested"},
	} {
		for _, opener := range []struct {
			name  string
			label string
		}{
			{"summary", summaryOpenerLabel},
			{"trailing", trailingOpenerLabel},
		} {
			for _, closeBy := range []string{"escape", "close_button", "close_enter"} {
				t.Run(phase.name+"/"+opener.name+"/"+closeBy, func(t *testing.T) {
					f := mountHistoryReview(t, phase.phase)
					if f.MustAccessByRole(ui.RoleDisclosure, phase.header).Expanded {
						t.Fatal("history card started expanded")
					}
					f.MustFocus(opener.label)
					f.Key(0, ui.KeyEnter)
					f.SettleFrames(4)
					if !f.visible.Peek() {
						t.Fatalf("keyboard activation on %q did not open panel", opener.label)
					}
					f.MustFocus("Close panel")
					switch closeBy {
					case "escape":
						f.Key(0, ui.KeyEscape)
					case "close_button":
						f.MustClick("Close panel")
					case "close_enter":
						f.Key(0, ui.KeyEnter)
					}
					f.SettleFrames(4)
					if f.visible.Peek() {
						t.Fatal("panel did not close")
					}
					if f.MustAccessByRole(ui.RoleDisclosure, phase.header).Expanded {
						t.Fatal("closing panel expanded the collapsed history card")
					}
					if !f.MustAccessByRole(ui.RoleButton, opener.label).Focused {
						t.Fatalf("focus did not return to %q", opener.label)
					}
				})
			}
		}
	}
}

func TestExpandedCardReturnsFocusToActivatingOpener(t *testing.T) {
	for _, opener := range []struct {
		name  string
		label string
	}{
		{"summary", summaryOpenerLabel},
		{"trailing", trailingOpenerLabel},
		{"detail", detailOpenerLabel},
	} {
		for _, closeBy := range []string{"escape", "close_button"} {
			t.Run(opener.name+"/"+closeBy, func(t *testing.T) {
				f := mountReview(t)
				f.visible.Set(false)
				f.SettleFrames(4)

				f.MustFocus(opener.label)
				f.Key(0, ui.KeyEnter)
				f.SettleFrames(4)
				if !f.visible.Peek() {
					t.Fatalf("keyboard activation on %q did not open panel", opener.label)
				}
				f.MustFocus("Close panel")
				if closeBy == "escape" {
					f.Key(0, ui.KeyEscape)
				} else {
					f.MustClick("Close panel")
				}
				f.SettleFrames(4)
				if f.visible.Peek() {
					t.Fatal("panel did not close")
				}
				if !f.MustAccessByRole(ui.RoleButton, opener.label).Focused {
					t.Fatalf("focus did not return to %q", opener.label)
				}
			})
		}
	}

	t.Run("programmatic_reopen_falls_back_to_detail", func(t *testing.T) {
		f := mountReview(t)
		f.visible.Set(false)
		f.SettleFrames(4)

		f.MustFocus(summaryOpenerLabel)
		f.Key(0, ui.KeyEnter)
		f.SettleFrames(4)
		f.MustFocus("Close panel")
		f.Key(0, ui.KeyEscape)
		f.SettleFrames(4)
		if !f.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
			t.Fatal("first close did not return focus to summary link")
		}

		// A later programmatic open has no recorded trigger and falls back to detail.
		f.visible.Set(true)
		f.SettleFrames(4)
		f.MustFocus("Close panel")
		f.Key(0, ui.KeyEscape)
		f.SettleFrames(4)
		if !f.MustAccessByRole(ui.RoleButton, detailOpenerLabel).Focused {
			t.Fatal("programmatic open did not fall back to detail opener")
		}
	})
}

func TestHeldEscapeAfterHeaderOpenerClose(t *testing.T) {
	t.Run("expanded_card_stays_open_on_held_escape", func(t *testing.T) {
		const header = "Plan Review Your decision"
		for _, opener := range []struct {
			name  string
			label string
		}{
			{"summary", summaryOpenerLabel},
			{"trailing", trailingOpenerLabel},
		} {
			t.Run(opener.name, func(t *testing.T) {
				f := mountReview(t)
				f.visible.Set(false)
				f.SettleFrames(4)

				f.MustFocus(opener.label)
				f.Key(0, ui.KeyEnter)
				f.SettleFrames(4)
				f.MustFocus("Close panel")
				f.KeyPress(0, ui.KeyEscape)
				f.SettleFrames(3)
				f.KeyRepeat(0, ui.KeyEscape)
				f.KeyRelease(0, ui.KeyEscape)
				if f.visible.Peek() || !f.MustAccessByRole(ui.RoleDisclosure, header).Expanded || !f.MustAccessByRole(ui.RoleButton, opener.label).Focused {
					t.Fatalf("held Escape collapsed card or lost focus on %q", opener.label)
				}
				f.Key(0, ui.KeyEscape)
				f.SettleFrames(3)
				if f.MustAccessByRole(ui.RoleDisclosure, header).Expanded {
					t.Fatal("fresh Escape did not collapse card")
				}
			})
		}
	})

	t.Run("collapsed_history_card_blocks_held_escape_leak", func(t *testing.T) {
		for _, opener := range []struct {
			name  string
			label string
		}{
			{"summary", summaryOpenerLabel},
			{"trailing", trailingOpenerLabel},
		} {
			t.Run(opener.name, func(t *testing.T) {
				var st planreview.State
				p := ready("Summary\n\nFirst paragraph")
				p.Phase = planreview.Decided
				visible := ui.NewSignal(false)
				outerEscapes := 0
				h := testkit.New(t, func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEscape && k.Mods == 0 {
							outerEscapes++
							return true
						}
						return false
					}).Children(func() {
						ui.Column().Style(s.Width(440)).Children(func() {
							planreview.Card(&st, planreview.CardOptions{
								Plan:   func() *planreview.Plan { return p },
								OnOpen: func() { visible.Set(true) },
							})
						})
						ui.Show(visible, func() {
							ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
								planreview.Panel(&st, planreview.PanelOptions{
									Plan:    func() *planreview.Plan { return p },
									OnClose: func() { visible.Set(false) },
								})
							})
						})
					})
				}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(4)

				h.MustFocus(opener.label)
				h.Key(0, ui.KeyEnter)
				h.SettleFrames(4)
				h.MustFocus("Close panel")
				h.KeyPress(0, ui.KeyEscape)
				h.SettleFrames(3)
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				if visible.Peek() || outerEscapes != 0 || !h.MustAccessByRole(ui.RoleButton, opener.label).Focused {
					t.Fatalf("held Escape leaked (outer=%d, visible=%v)", outerEscapes, visible.Peek())
				}
				h.Key(0, ui.KeyEscape)
				if outerEscapes != 1 {
					t.Fatalf("fresh Escape did not reach outer container: got %d", outerEscapes)
				}
			})
		}
	})
}

func TestPanelCloseAfterPlanVersionSwitchOrCardUnmount(t *testing.T) {
	t.Run("switch_to_collapsed_version_while_open", func(t *testing.T) {
		f := mountHistoryReview(t, planreview.Decided)
		f.MustFocus(summaryOpenerLabel)
		f.Key(0, ui.KeyEnter)
		f.SettleFrames(4)

		v2 := *f.plan.Peek()
		v2.Version = "2"
		v2.Phase = planreview.Replaced
		f.plan.Set(&v2)
		f.SettleFrames(4)

		f.MustFocus("Close panel")
		f.Key(0, ui.KeyEscape)
		f.SettleFrames(4)
		if f.visible.Peek() {
			t.Fatal("panel did not close after version switch")
		}
		if f.MustAccessByRole(ui.RoleDisclosure, "Plan Review Revision requested").Expanded {
			t.Fatal("closing panel expanded the replacement history card")
		}
		if f.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
			t.Fatal("closing panel focused the replacement card without an opener")
		}
	})

	t.Run("switch_version_inside_on_close_does_not_steal_focus", func(t *testing.T) {
		var st planreview.State
		v1 := ready("First version")
		v1.Phase = planreview.Decided
		v2 := ready("Second version")
		v2.Version = "2"
		live := ui.NewSignal(v1)
		visible := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(440)).Children(func() {
					planreview.Card(&st, planreview.CardOptions{
						Plan:   live.Get,
						OnOpen: func() { visible.Set(true) },
					})
				})
				ui.Show(visible, func() {
					ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
						planreview.Panel(&st, planreview.PanelOptions{
							Plan: live.Get,
							OnClose: func() {
								visible.Set(false)
								live.Set(v2)
							},
						})
					})
				})
			})
		}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustFocus(summaryOpenerLabel)
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(4)
		h.MustFocus("Close panel")
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(4)
		if visible.Peek() {
			t.Fatal("panel did not close")
		}
		if h.MustAccessByRole(ui.RoleButton, detailOpenerLabel).Focused || h.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
			t.Fatal("stale close callback focused controls on the new plan version")
		}
	})

	t.Run("unmount_card_while_panel_open", func(t *testing.T) {
		var st planreview.State
		p := ready("First paragraph")
		p.Phase = planreview.Decided
		showCard := ui.NewSignal(true)
		visible := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(440)).Children(func() {
					button.Button("Outside", button.Options{Style: button.Style{Size: button.Small}})
					ui.Show(showCard, func() {
						planreview.Card(&st, planreview.CardOptions{
							Plan:   func() *planreview.Plan { return p },
							OnOpen: func() { visible.Set(true) },
						})
					})
				})
				ui.Show(visible, func() {
					ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
						planreview.Panel(&st, planreview.PanelOptions{
							Plan:    func() *planreview.Plan { return p },
							OnClose: func() { visible.Set(false) },
						})
					})
				})
			})
		}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustFocus(trailingOpenerLabel)
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(4)
		showCard.Set(false)
		h.SettleFrames(4)
		h.MustFocus("Close panel")
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(4)
		if visible.Peek() || h.Focused("Outside") {
			t.Fatalf("unexpected state after unmounted card close: visible=%v outside=%v", visible.Peek(), h.Focused("Outside"))
		}
	})

	t.Run("host_reopens_panel_during_close", func(t *testing.T) {
		var st planreview.State
		p := ready("First paragraph")
		p.Phase = planreview.Decided
		visible := ui.NewSignal(false)
		reopen := true
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(440)).Children(func() {
					planreview.Card(&st, planreview.CardOptions{
						Plan:   func() *planreview.Plan { return p },
						OnOpen: func() { visible.Set(true) },
					})
				})
				ui.Show(visible, func() {
					ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
						planreview.Panel(&st, planreview.PanelOptions{
							Plan: func() *planreview.Plan { return p },
							OnClose: func() {
								visible.Set(false)
								if reopen {
									reopen = false
									ui.Flush()
									visible.Set(true)
								}
							},
						})
					})
				})
			})
		}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(4)

		h.MustFocus(summaryOpenerLabel)
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(4)
		h.MustFocus("Close panel")
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(4)
		if !visible.Peek() {
			t.Fatal("host reopen did not keep panel mounted")
		}
		if h.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
			t.Fatal("stale close callback pulled focus away from reopened panel")
		}
	})
}

func TestHostFocusMoveInOnCloseIsPreserved(t *testing.T) {
	for _, deferred := range []bool{false, true} {
		mode := "sync"
		if deferred {
			mode = "posted"
		}
		for _, opener := range []struct {
			name  string
			label string
		}{
			{"summary", summaryOpenerLabel},
			{"trailing", trailingOpenerLabel},
		} {
			t.Run(mode+"/"+opener.name, func(t *testing.T) {
				var st planreview.State
				p := ready("First paragraph")
				p.Phase = planreview.Decided
				visible := ui.NewSignal(false)
				var hostTarget ui.Element
				h := testkit.New(t, func() {
					c := ui.Current()
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Column().Style(s.Width(440)).Children(func() {
							hostTarget = button.Button("Host target", button.Options{Style: button.Style{Size: button.Small}})
							planreview.Card(&st, planreview.CardOptions{
								Plan:   func() *planreview.Plan { return p },
								OnOpen: func() { visible.Set(true) },
							})
						})
						ui.Show(visible, func() {
							ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
								planreview.Panel(&st, planreview.PanelOptions{
									Plan: func() *planreview.Plan { return p },
									OnClose: func() {
										visible.Set(false)
										if deferred {
											c.Post(func() { hostTarget.Focus() })
										} else {
											hostTarget.Focus()
										}
									},
								})
							})
						})
					})
				}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(4)

				h.MustFocus(opener.label)
				h.Key(0, ui.KeyEnter)
				h.SettleFrames(4)
				h.MustFocus("Close panel")
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(4)
				if visible.Peek() {
					t.Fatal("panel did not close")
				}
				if !h.Focused("Host target") {
					t.Fatalf("panel close overwrote host focus (%s/%s)", mode, opener.name)
				}
			})
		}
	}
}

func TestIncompleteDraftBlocksCloseFromHeaderOpener(t *testing.T) {
	f := mountReview(t)
	f.visible.Set(false)
	f.SettleFrames(4)

	f.MustFocus(summaryOpenerLabel)
	f.Key(0, ui.KeyEnter)
	f.SettleFrames(4)

	f.selectBlock("First paragraph", false, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("~~~go\nwork")
	f.MustClick("Close panel")
	f.SettleFrames(3)
	if !f.visible.Peek() || !f.HasText("Close the unfinished block") || !f.Focused("Edit block") {
		t.Fatal("incomplete draft failed to block close or keep focus")
	}

	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Corrected")
	f.MustClick("Close panel")
	f.SettleFrames(4)
	if f.visible.Peek() {
		t.Fatal("panel did not close after completing draft")
	}
	if !f.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
		t.Fatal("focus did not return to summary link after closing completed draft")
	}
}

func TestCollapsedHistoryCardAddsNoExtraTabStops(t *testing.T) {
	var st planreview.State
	p := ready("Summary\n\nFirst paragraph")
	p.Phase = planreview.Decided
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(440)).Children(func() {
			button.Button("Before", button.Options{Style: button.Style{Size: button.Small}})
			planreview.Card(&st, planreview.CardOptions{
				Plan:   func() *planreview.Plan { return p },
				OnOpen: func() {},
			})
			button.Button("After", button.Options{Style: button.Style{Size: button.Small}})
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Before")
	var stops []string
	for range 6 {
		h.Key(0, ui.KeyTab)
		for _, n := range h.AccessAll() {
			if n.Focused {
				stops = append(stops, n.Name)
				break
			}
		}
		if len(stops) > 0 && stops[len(stops)-1] == "After" {
			break
		}
	}
	want := []string{
		"Plan Review Execution started",
		summaryOpenerLabel,
		trailingOpenerLabel,
		"After",
	}
	if len(stops) != len(want) {
		t.Fatalf("tab stops = %v, want %v", stops, want)
	}
	for i := range want {
		if stops[i] != want[i] {
			t.Fatalf("tab stops = %v, want %v", stops, want)
		}
	}
}

func TestCloseDisposingSharedPlanReaderDoesNotPanic(t *testing.T) {
	var st planreview.State
	all := ui.NewSignal(true)
	visible := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Show(all, func() {
			p := ready("Summary\n\nFirst paragraph")
			p.Phase = planreview.Decided
			records := []*planreview.Plan{p}
			ui.OnCleanup(func() { records = nil })
			read := func() *planreview.Plan { return records[0] }
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(440)).Children(func() {
					planreview.Card(&st, planreview.CardOptions{
						Plan:   read,
						OnOpen: func() { visible.Set(true) },
					})
				})
				ui.Show(visible, func() {
					ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
						planreview.Panel(&st, planreview.PanelOptions{
							Plan:    read,
							OnClose: func() { all.Set(false) },
						})
					})
				})
			})
		})
	}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus(summaryOpenerLabel)
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !visible.Peek() {
		t.Fatal("panel did not open")
	}
	h.MustFocus("Close panel")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(4)
	if all.Peek() {
		t.Fatal("shared view did not unmount")
	}
}

func TestProgrammaticOpenAfterDirectPanelUnmountClearsStaleOpener(t *testing.T) {
	for _, tc := range []struct {
		name         string
		phase        planreview.Phase
		openerLabel  string
		activateKey  ui.Key
		wantFallback bool
	}{
		{"decided_collapsed", planreview.Decided, trailingOpenerLabel, ui.KeySpace, false},
		{"ready_expanded", planreview.Ready, summaryOpenerLabel, ui.KeyEnter, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st planreview.State
			p := ready("Summary\n\nFirst paragraph")
			p.Phase = tc.phase
			visible := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(440)).Children(func() {
						button.Button("Outside", button.Options{Style: button.Style{Size: button.Small}})
						planreview.Card(&st, planreview.CardOptions{
							Plan:   func() *planreview.Plan { return p },
							OnOpen: func() { visible.Set(true) },
						})
					})
					ui.Show(visible, func() {
						ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
							planreview.Panel(&st, planreview.PanelOptions{
								Plan:    func() *planreview.Plan { return p },
								OnClose: func() { visible.Set(false) },
							})
						})
					})
				})
			}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)

			h.MustFocus(tc.openerLabel)
			h.Key(0, tc.activateKey)
			h.SettleFrames(4)
			if !visible.Peek() {
				t.Fatalf("activating %q did not open panel", tc.openerLabel)
			}

			// Host directly hides panel without invoking OnClose, then reopens programmatically.
			visible.Set(false)
			h.SettleFrames(4)
			h.MustFocus("Outside")
			visible.Set(true)
			h.SettleFrames(4)

			h.MustFocus("Close panel")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if visible.Peek() {
				t.Fatal("panel did not close")
			}
			if h.MustAccessByRole(ui.RoleButton, tc.openerLabel).Focused {
				t.Fatalf("stale header opener %q leaked into programmatic reopen", tc.openerLabel)
			}
			if tc.wantFallback && !h.MustAccessByRole(ui.RoleButton, detailOpenerLabel).Focused {
				t.Fatal("expanded card programmatic reopen did not fall back to detail opener")
			}
		})
	}
}

func TestSecondCloseAfterSyncReopenClearsStaleOpener(t *testing.T) {
	for _, tc := range []struct {
		name         string
		phase        planreview.Phase
		wantFallback bool
	}{
		{"decided_collapsed", planreview.Decided, false},
		{"ready_expanded", planreview.Ready, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st planreview.State
			p := ready("Summary\n\nFirst paragraph")
			p.Phase = tc.phase
			visible := ui.NewSignal(false)
			reopenOnce := true
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(440)).Children(func() {
						planreview.Card(&st, planreview.CardOptions{
							Plan:   func() *planreview.Plan { return p },
							OnOpen: func() { visible.Set(true) },
						})
					})
					ui.Show(visible, func() {
						ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
							planreview.Panel(&st, planreview.PanelOptions{
								Plan: func() *planreview.Plan { return p },
								OnClose: func() {
									visible.Set(false)
									if reopenOnce {
										reopenOnce = false
										ui.Flush()
										visible.Set(true)
									}
								},
							})
						})
					})
				})
			}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)

			h.MustFocus(summaryOpenerLabel)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)

			// First close triggers synchronous host reopen.
			h.MustFocus("Close panel")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if !visible.Peek() || h.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
				t.Fatal("first close did not keep reopened panel cleanly")
			}

			// Second close closes the programmatically reopened panel.
			h.MustFocus("Close panel")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if visible.Peek() {
				t.Fatal("second close did not close panel")
			}
			if h.MustAccessByRole(ui.RoleButton, summaryOpenerLabel).Focused {
				t.Fatal("stale header opener survived synchronous reopen into second close")
			}
			if tc.wantFallback && !h.MustAccessByRole(ui.RoleButton, detailOpenerLabel).Focused {
				t.Fatal("expanded card second close did not fall back to detail opener")
			}
		})
	}
}

func TestPanelReplacementInsideOnOpenKeepsNewOpener(t *testing.T) {
	var st planreview.State
	p := ready("Summary\n\nFirst paragraph")
	p.Phase = planreview.Decided
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(440)).Children(func() {
				planreview.Card(&st, planreview.CardOptions{
					Plan: func() *planreview.Plan { return p },
					OnOpen: func() {
						visible.Set(false)
						ui.Flush()
						visible.Set(true)
					},
				})
			})
			ui.Show(visible, func() {
				ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
					planreview.Panel(&st, planreview.PanelOptions{
						Plan:    func() *planreview.Plan { return p },
						OnClose: func() { visible.Set(false) },
					})
				})
			})
		})
	}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus(trailingOpenerLabel)
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	h.MustFocus("Close panel")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(4)
	if visible.Peek() || !h.MustAccessByRole(ui.RoleButton, trailingOpenerLabel).Focused {
		t.Fatal("old panel cleanup cleared the opener recorded for the replacement panel")
	}
}

func TestBatchedPanelReplacementKeepsNewOpener(t *testing.T) {
	for _, tc := range []struct {
		name  string
		phase planreview.Phase
	}{
		{"decided_collapsed", planreview.Decided},
		{"ready_expanded", planreview.Ready},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st planreview.State
			p := ready("Summary\n\nFirst paragraph")
			p.Phase = tc.phase
			seq := ui.NewSignal(0)
			mounts, unmounts := 0, 0
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(440)).Children(func() {
						planreview.Card(&st, planreview.CardOptions{
							Plan:   func() *planreview.Plan { return p },
							OnOpen: func() { seq.Set(seq.Peek() + 1) },
						})
					})
					ui.DynamicOn(seq.Get, func(n int) {
						if n == 0 {
							return
						}
						mounts++
						ui.OnCleanup(func() { unmounts++ })
						ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
							planreview.Panel(&st, planreview.PanelOptions{
								Plan:    func() *planreview.Plan { return p },
								OnClose: func() { seq.Set(0) },
							})
						})
					})
				})
			}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)

			h.MustFocus(summaryOpenerLabel)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)
			if seq.Peek() != 1 || mounts != 1 || unmounts != 0 {
				t.Fatalf("after first open: seq=%d mounts=%d unmounts=%d", seq.Peek(), mounts, unmounts)
			}

			// Default batched update replaces the mounted panel without an explicit ui.Flush.
			h.MustFocus(trailingOpenerLabel)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)
			if seq.Peek() != 2 || mounts != 2 || unmounts != 1 {
				t.Fatalf("after batched replace: seq=%d mounts=%d unmounts=%d", seq.Peek(), mounts, unmounts)
			}

			h.MustFocus("Close panel")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if seq.Peek() != 0 || unmounts != 2 {
				t.Fatalf("after close: seq=%d unmounts=%d", seq.Peek(), unmounts)
			}
			if !h.MustAccessByRole(ui.RoleButton, trailingOpenerLabel).Focused {
				t.Fatalf("closing batched replacement panel did not return focus to %q", trailingOpenerLabel)
			}
		})
	}
}

func TestReusedPanelOpenerClearedOnDirectUnmount(t *testing.T) {
	for _, tc := range []struct {
		name         string
		phase        planreview.Phase
		wantFallback bool
	}{
		{"decided_collapsed", planreview.Decided, false},
		{"ready_expanded", planreview.Ready, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st planreview.State
			p := ready("Summary\n\nFirst paragraph")
			p.Phase = tc.phase
			visible := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(440)).Children(func() {
						button.Button("Outside", button.Options{Style: button.Style{Size: button.Small}})
						planreview.Card(&st, planreview.CardOptions{
							Plan:   func() *planreview.Plan { return p },
							OnOpen: func() { visible.Set(true) },
						})
					})
					ui.Show(visible, func() {
						ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
							planreview.Panel(&st, planreview.PanelOptions{
								Plan:    func() *planreview.Plan { return p },
								OnClose: func() { visible.Set(false) },
							})
						})
					})
				})
			}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)

			// Activate trailing opener while the existing panel is reused in place.
			h.MustFocus(trailingOpenerLabel)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(4)

			// Direct unmount must still clear the opener claimed by the reused panel.
			visible.Set(false)
			h.SettleFrames(4)
			h.MustFocus("Outside")
			visible.Set(true)
			h.SettleFrames(4)

			h.MustFocus("Close panel")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(4)
			if visible.Peek() {
				t.Fatal("panel did not close")
			}
			if h.MustAccessByRole(ui.RoleButton, trailingOpenerLabel).Focused {
				t.Fatal("reused panel opener leaked into subsequent programmatic open")
			}
			if tc.wantFallback && !h.MustAccessByRole(ui.RoleButton, detailOpenerLabel).Focused {
				t.Fatal("expanded card programmatic open did not fall back to detail opener")
			}
		})
	}
}
