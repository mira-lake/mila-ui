package threadpanel_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCollaborationKeyboardUnsubscribePreservesFocus(t *testing.T) {
	var state threadpanel.CollaborationState
	initial := &threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "cur",
				Title:        "Current Session",
				Relation:     session.CollabRelationCurrent,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
			},
			{
				ID:           "worker-1",
				ParentID:     "cur",
				Title:        "Worker Child",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
		},
	}
	data := ui.NewSignal(initial)

	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnOpenInTab: func(string) {},
			OnStop:      func(string) {},
			OnToggleSubscription: func(id string, sub bool) {
				cur := data.Peek()
				next := *cur
				next.Members = append([]threadpanel.CollabMember(nil), cur.Members...)
				for i := range next.Members {
					if next.Members[i].ID == id {
						if sub {
							next.Members[i].Subscription = session.CollabSubscriptionSubscribed
						} else {
							next.Members[i].Subscription = session.CollabSubscriptionUnwatched
						}
					}
				}
				data.Set(&next)
			},
		})
	}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
	if !ok {
		t.Fatal("missing Worker Child row")
	}
	tt.ClickAt(row.Bounds.Center())
	tt.Frame()

	tt.Key(0, ui.KeyTab) // Open in tab
	tt.Frame()
	if !tt.Focused("Open in tab: Worker Child") {
		t.Fatal("expected Tab to move to Open in tab")
	}
	tt.Key(0, ui.KeyTab) // Unsubscribe
	tt.Frame()
	if !tt.Focused("Unsubscribe: Worker Child") {
		t.Fatal("expected Tab to move to Unsubscribe")
	}

	if _, ok := tt.Find("Hold to stop: Worker Child"); !ok {
		t.Fatal("expected Hold to stop button present before Unsubscribe")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	if !tt.Focused("Subscribe: Worker Child") {
		t.Fatalf("keyboard Enter on Unsubscribe dropped focus from Subscribe button; access=%s", formatAccess(tt))
	}
	if _, stopStillThere := tt.Find("Hold to stop: Worker Child"); stopStillThere {
		t.Fatal("expected Hold to stop button to hide after Unsubscribe")
	}

	// Shift+Tab should still navigate back cleanly to Open in tab -> row.
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Open in tab: Worker Child") {
		t.Fatal("expected Shift+Tab from Subscribe to reach Open in tab")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if r, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child"); !ok || !r.Focused {
		t.Fatal("expected Shift+Tab from Open in tab to return to Worker Child row")
	}
}

func TestCollaborationStopRemovalHandsOffFocus(t *testing.T) {
	t.Run("child-session-hands-off-to-toggle", func(t *testing.T) {
		var state threadpanel.CollaborationState
		makeData := func(canStop bool) *threadpanel.CollaborationData {
			return &threadpanel.CollaborationData{
				CurrentID: "cur",
				Members: []threadpanel.CollabMember{
					{
						ID:           "worker-1",
						ParentID:     "cur",
						Title:        "Worker Child",
						Relation:     session.CollabRelationChildSession,
						Subscription: session.CollabSubscriptionSubscribed,
						Tone:         session.Running,
						CanStop:      canStop,
					},
				},
			}
		}
		data := ui.NewSignal(makeData(true))
		tt := panelTester(t, func() {
			threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
				OnStop:               func(string) {},
				OnToggleSubscription: func(string, bool) {},
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
		if !ok {
			t.Fatal("missing Worker Child row")
		}
		tt.ClickAt(row.Bounds.Center())
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Unsubscribe
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Hold to stop
		tt.Frame()
		if !tt.Focused("Hold to stop: Worker Child") {
			t.Fatalf("expected Hold to stop focused; access=%s", formatAccess(tt))
		}

		data.Set(makeData(false))
		tt.Frame()
		tt.Frame()

		if !tt.Focused("Unsubscribe: Worker Child") {
			t.Fatalf("expected focus handoff to Unsubscribe when Hold to stop disappears; access=%s", formatAccess(tt))
		}
	})

	t.Run("subagent-hands-off-to-row", func(t *testing.T) {
		var state threadpanel.CollaborationState
		makeData := func(canStop bool) *threadpanel.CollaborationData {
			return &threadpanel.CollaborationData{
				CurrentID: "cur",
				Members: []threadpanel.CollabMember{
					{
						ID:           "sub-1",
						ParentID:     "cur",
						Title:        "Lint Subagent",
						Relation:     session.CollabRelationSubagent,
						Subscription: session.CollabSubscriptionSubscribed,
						Tone:         session.Running,
						CanStop:      canStop,
					},
				},
			}
		}
		data := ui.NewSignal(makeData(true))
		tt := panelTester(t, func() {
			threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
				OnStop: func(string) {},
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Lint Subagent")
		if !ok {
			t.Fatal("missing Lint Subagent row")
		}
		tt.ClickAt(row.Bounds.Center())
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Hold to stop
		tt.Frame()
		if !tt.Focused("Hold to stop: Lint Subagent") {
			t.Fatalf("expected Hold to stop focused on subagent; access=%s", formatAccess(tt))
		}

		data.Set(makeData(false))
		tt.Frame()
		tt.Frame()

		r, ok := tt.AccessByRole(ui.RoleTreeItem, "Lint Subagent")
		if !ok || !r.Focused {
			t.Fatalf("expected focus handoff to subagent row when Hold to stop disappears; access=%s", formatAccess(tt))
		}
	})
}

func TestOverviewArtifactDetailsPopoverKeepFocusPreservesEditor(t *testing.T) {
	for _, mode := range []string{"close-button", "escape"} {
		t.Run(mode, func(t *testing.T) {
			var state threadpanel.OverviewState
			data := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
			draft := ui.NewSignal("")
			tt := panelTester(t, func() {
				ui.Row().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
					ui.TextInput(draft).Label("Composer Editor").Style(s.Width(220), s.Height(36))
					ui.Box().KeepFocus().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
						threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
					})
				})
			}, 700, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click("Composer Editor"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.Focused("Composer Editor") {
				t.Fatal("expected Composer Editor focused initially")
			}

			if err := tt.Click("Artifact details: Review specification"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			if !state.ArtifactDetailsOpen("specification") {
				t.Fatal("artifact details popover did not open")
			}

			if mode == "close-button" {
				if err := tt.Click("Close artifact details"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			tt.Frame()

			if state.ArtifactDetailsOpen("specification") {
				t.Fatal("artifact details popover did not close")
			}
			if !tt.Focused("Composer Editor") {
				t.Fatalf("closing artifact details in KeepFocus container stole focus from Composer Editor; access=%s", formatAccess(tt))
			}
		})
	}
}

func TestOverviewArtifactDetailsPopoverNormalReturnsToAnchor(t *testing.T) {
	for _, mode := range []string{"close-button", "escape"} {
		t.Run(mode, func(t *testing.T) {
			var state threadpanel.OverviewState
			data := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
			tt := panelTester(t, func() {
				threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
			}, 440, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			const trigger = "Artifact details: Review specification"
			if err := tt.Click(trigger); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			if !state.ArtifactDetailsOpen("specification") {
				t.Fatal("artifact details popover did not open")
			}

			if mode == "close-button" {
				if err := tt.Click("Close artifact details"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			tt.Frame()

			if state.ArtifactDetailsOpen("specification") {
				t.Fatal("artifact details popover did not close")
			}
			if !tt.Focused(trigger) {
				t.Fatalf("expected focus returned to %q after %s; access=%s", trigger, mode, formatAccess(tt))
			}
		})
	}
}

func TestCollaborationHeldEnterOnUnsubscribeDoesNotResubscribe(t *testing.T) {
	var state threadpanel.CollaborationState
	data := ui.NewSignal(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "worker-1",
				ParentID:     "cur",
				Title:        "Worker Child",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
		},
	})
	calls := 0
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnStop: func(string) {},
			OnToggleSubscription: func(id string, sub bool) {
				calls++
				cur := data.Peek()
				next := *cur
				next.Members = append([]threadpanel.CollabMember(nil), cur.Members...)
				for i := range next.Members {
					if next.Members[i].ID == id {
						if sub {
							next.Members[i].Subscription = session.CollabSubscriptionSubscribed
						} else {
							next.Members[i].Subscription = session.CollabSubscriptionUnwatched
						}
					}
				}
				data.Set(&next)
			},
		})
	}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
	if !ok {
		t.Fatal("missing Worker Child row")
	}
	tt.ClickAt(row.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyTab) // Unsubscribe
	tt.Frame()
	if !tt.Focused("Unsubscribe: Worker Child") {
		t.Fatal("expected Unsubscribe focused")
	}

	tt.KeyPress(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if calls != 1 || data.Peek().Members[0].Subscription != session.CollabSubscriptionUnwatched {
		t.Fatalf("after initial KeyPress(Enter): calls=%d sub=%v", calls, data.Peek().Members[0].Subscription)
	}

	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()
	if calls != 1 || data.Peek().Members[0].Subscription != session.CollabSubscriptionUnwatched {
		t.Fatalf("held Enter repeated and re-subscribed: calls=%d sub=%v", calls, data.Peek().Members[0].Subscription)
	}

	// A fresh Enter press should re-subscribe cleanly.
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if calls != 2 || data.Peek().Members[0].Subscription != session.CollabSubscriptionSubscribed {
		t.Fatalf("fresh Enter press did not re-subscribe: calls=%d sub=%v", calls, data.Peek().Members[0].Subscription)
	}
}

func TestOverviewArtifactDetailsPopoverUnfocusedOpenReturnsToAnchor(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		motionName := "normal-motion"
		if reduceMotion {
			motionName = "reduced-motion"
		}
		for _, mode := range []string{"escape", "close-button"} {
			t.Run(motionName+"/"+mode, func(t *testing.T) {
				var state threadpanel.OverviewState
				data := threadpanel.OverviewData{Artifacts: sampleOverviewData().Artifacts[:1]}
				var ctx *ui.Context
				tt := panelTester(t, func() {
					ctx = ui.Current()
					threadpanel.Overview(&state, ui.NewSignal(&data), threadpanel.OverviewOptions{})
				}, 440, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduceMotion}})
				tt.SetLocale("en")
				tt.Frame()

				if ui.Untrack(ctx.Root().FocusWithin) || ctx.FocusInOverlay() {
					t.Fatal("expected initially unfocused window before programmatic open")
				}

				state.OpenArtifactDetails("specification")
				tt.Frame()
				tt.Frame()
				if !state.ArtifactDetailsOpen("specification") {
					t.Fatal("artifact details popover did not open")
				}

				if mode == "escape" {
					tt.Key(0, ui.KeyEscape)
				} else {
					if err := tt.Click("Close artifact details"); err != nil {
						t.Fatal(err)
					}
				}
				tt.Advance(time.Second)

				const trigger = "Artifact details: Review specification"
				if state.ArtifactDetailsOpen("specification") {
					t.Fatal("artifact details popover did not close")
				}
				if !tt.Focused(trigger) {
					t.Fatalf("expected fallback focus to %q after %s (%s); rootWithin=%v overlay=%v",
						trigger, mode, motionName, ui.Untrack(ctx.Root().FocusWithin), ctx.FocusInOverlay())
				}
			})
		}
	}
}

func TestCollaborationSameFrameAppendPreservesTrailingActionFocus(t *testing.T) {
	t.Run("stop-removed-with-sibling-append", func(t *testing.T) {
		var state threadpanel.CollaborationState
		data := ui.NewSignal(&threadpanel.CollaborationData{
			CurrentID: "cur",
			Members: []threadpanel.CollabMember{
				{
					ID:           "worker-1",
					ParentID:     "cur",
					Title:        "Worker Child",
					Relation:     session.CollabRelationChildSession,
					Subscription: session.CollabSubscriptionSubscribed,
					Tone:         session.Running,
					CanStop:      true,
				},
			},
		})
		tt := panelTester(t, func() {
			threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
				OnStop:               func(string) {},
				OnToggleSubscription: func(string, bool) {},
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
		if !ok {
			t.Fatal("missing Worker Child row")
		}
		tt.ClickAt(row.Bounds.Center())
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Unsubscribe
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Hold to stop
		tt.Frame()
		if !tt.Focused("Hold to stop: Worker Child") {
			t.Fatal("expected Hold to stop focused")
		}

		data.Set(&threadpanel.CollaborationData{
			CurrentID: "cur",
			Members: []threadpanel.CollabMember{
				{
					ID:           "worker-1",
					ParentID:     "cur",
					Title:        "Worker Child",
					Relation:     session.CollabRelationChildSession,
					Subscription: session.CollabSubscriptionSubscribed,
					Tone:         session.Running,
					CanStop:      false,
				},
				{
					ID:           "worker-2",
					ParentID:     "cur",
					Title:        "Sibling Worker",
					Relation:     session.CollabRelationChildSession,
					Subscription: session.CollabSubscriptionSubscribed,
					Tone:         session.Running,
					CanStop:      true,
				},
			},
		})
		tt.Frame()
		tt.Frame()

		if !tt.Focused("Unsubscribe: Worker Child") {
			t.Fatalf("expected focus on Unsubscribe: Worker Child across same-frame append remount; access=%s", formatAccess(tt))
		}
	})

	t.Run("unsubscribe-enter-with-sibling-append", func(t *testing.T) {
		var state threadpanel.CollaborationState
		data := ui.NewSignal(&threadpanel.CollaborationData{
			CurrentID: "cur",
			Members: []threadpanel.CollabMember{
				{
					ID:           "worker-1",
					ParentID:     "cur",
					Title:        "Worker Child",
					Relation:     session.CollabRelationChildSession,
					Subscription: session.CollabSubscriptionSubscribed,
					Tone:         session.Running,
					CanStop:      true,
				},
			},
		})
		tt := panelTester(t, func() {
			threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
				OnStop: func(string) {},
				OnToggleSubscription: func(id string, sub bool) {
					nextSub := session.CollabSubscriptionUnwatched
					if sub {
						nextSub = session.CollabSubscriptionSubscribed
					}
					data.Set(&threadpanel.CollaborationData{
						CurrentID: "cur",
						Members: []threadpanel.CollabMember{
							{
								ID:           "worker-1",
								ParentID:     "cur",
								Title:        "Worker Child",
								Relation:     session.CollabRelationChildSession,
								Subscription: nextSub,
								Tone:         session.Running,
								CanStop:      true,
							},
							{
								ID:           "worker-2",
								ParentID:     "cur",
								Title:        "Sibling Worker",
								Relation:     session.CollabRelationChildSession,
								Subscription: session.CollabSubscriptionSubscribed,
								Tone:         session.Running,
								CanStop:      true,
							},
						},
					})
				},
			})
		}, 420, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
		if !ok {
			t.Fatal("missing Worker Child row")
		}
		tt.ClickAt(row.Bounds.Center())
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Frame()
		tt.Key(0, ui.KeyTab) // Unsubscribe
		tt.Frame()
		if !tt.Focused("Unsubscribe: Worker Child") {
			t.Fatal("expected Unsubscribe focused")
		}

		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()

		if !tt.Focused("Subscribe: Worker Child") {
			t.Fatalf("expected focus on Subscribe: Worker Child across same-frame append remount; access=%s", formatAccess(tt))
		}
	})
}

func TestCollaborationUnsubscribeClearingCanStopKeepsButtonPosition(t *testing.T) {
	var state threadpanel.CollaborationState
	data := ui.NewSignal(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "worker-1",
				ParentID:     "cur",
				Title:        "Stoppable Worker",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
			{
				ID:           "worker-2",
				ParentID:     "cur",
				Title:        "NonStoppable Worker",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      false,
			},
		},
	})
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnStop: func(string) {},
			OnToggleSubscription: func(id string, sub bool) {
				cur := data.Peek()
				next := *cur
				next.Members = append([]threadpanel.CollabMember(nil), cur.Members...)
				for i := range next.Members {
					if next.Members[i].ID == id {
						next.Members[i].Subscription = session.CollabSubscriptionUnwatched
						next.Members[i].CanStop = false
					}
				}
				data.Set(&next)
			},
		})
	}, 460, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row1, ok := tt.AccessByRole(ui.RoleTreeItem, "Stoppable Worker")
	if !ok {
		t.Fatal("missing Stoppable Worker")
	}
	tt.MoveTo(row1.Bounds.Center())
	tt.Frame()
	before1, ok := tt.Find("Unsubscribe: Stoppable Worker")
	if !ok {
		t.Fatal("missing Unsubscribe button for Stoppable Worker")
	}

	row2, ok := tt.AccessByRole(ui.RoleTreeItem, "NonStoppable Worker")
	if !ok {
		t.Fatal("missing NonStoppable Worker")
	}
	tt.MoveTo(row2.Bounds.Center())
	tt.Frame()
	before2, ok := tt.Find("Unsubscribe: NonStoppable Worker")
	if !ok {
		t.Fatal("missing Unsubscribe button for NonStoppable Worker")
	}
	if before2.Center().X <= before1.Center().X {
		t.Fatalf("expected non-stoppable row button to sit flush right without extra spacer: stoppable=%v nonStoppable=%v", before1, before2)
	}

	tt.MoveTo(row1.Bounds.Center())
	tt.Frame()
	tt.ClickAt(before1.Center())
	tt.Frame()
	tt.Frame()

	after1, ok := tt.Find("Subscribe: Stoppable Worker")
	if !ok {
		t.Fatal("missing Subscribe button after dual-field unsubscribe")
	}
	if after1.Center().X != before1.Center().X {
		t.Fatalf("subscription button shifted horizontally when unsubscribe also cleared CanStop: before=%v after=%v", before1, after1)
	}
}

func TestCollaborationHeldEnterAcrossStopHandoffDoesNotTriggerOpen(t *testing.T) {
	for _, withOpenInTab := range []bool{true, false} {
		name := "on-open-row"
		if withOpenInTab {
			name = "on-open-in-tab"
		}
		t.Run(name, func(t *testing.T) {
			var state threadpanel.CollaborationState
			data := ui.NewSignal(&threadpanel.CollaborationData{
				CurrentID: "cur",
				Members: []threadpanel.CollabMember{
					{
						ID:           "worker-1",
						ParentID:     "cur",
						Title:        "Worker Child",
						Relation:     session.CollabRelationChildSession,
						Subscription: session.CollabSubscriptionSubscribed,
						Tone:         session.Running,
						CanStop:      true,
					},
				},
			})
			openCalls, openTabCalls := 0, 0
			opts := threadpanel.CollaborationOptions{
				OnOpen: func(string) { openCalls++ },
				OnStop: func(string) {},
			}
			if withOpenInTab {
				opts.OnOpenInTab = func(string) { openTabCalls++ }
			}
			tt := panelTester(t, func() {
				threadpanel.CollaborationPanel(&state, data, opts)
			}, 580, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
			if !ok {
				t.Fatal("missing Worker Child row")
			}
			tt.ClickAt(row.Bounds.Center())
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if withOpenInTab {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
			}
			if !tt.Focused("Hold to stop: Worker Child") {
				t.Fatalf("expected Hold to stop focused; access=%s", formatAccess(tt))
			}

			openCalls, openTabCalls = 0, 0
			tt.KeyPress(0, ui.KeyEnter)
			tt.Frame()

			data.Set(&threadpanel.CollaborationData{
				CurrentID: "cur",
				Members: []threadpanel.CollabMember{
					{
						ID:           "worker-1",
						ParentID:     "cur",
						Title:        "Worker Child",
						Relation:     session.CollabRelationChildSession,
						Subscription: session.CollabSubscriptionSubscribed,
						Tone:         session.Running,
						CanStop:      false,
					},
					{
						ID:           "worker-2",
						ParentID:     "cur",
						Title:        "Sibling Worker",
						Relation:     session.CollabRelationChildSession,
						Subscription: session.CollabSubscriptionSubscribed,
						Tone:         session.Running,
						CanStop:      true,
					},
				},
			})
			tt.Frame()
			tt.Frame()
			tt.Frame()

			if openCalls != 0 || openTabCalls != 0 {
				t.Fatalf("handoff itself triggered open callbacks: open=%d openTab=%d", openCalls, openTabCalls)
			}
			if withOpenInTab {
				if !tt.Focused("Open in tab: Worker Child") {
					t.Fatalf("expected handoff to Open in tab; access=%s", formatAccess(tt))
				}
			} else if r, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child"); !ok || !r.Focused {
				t.Fatalf("expected handoff to Worker Child row; access=%s", formatAccess(tt))
			}

			tt.KeyRepeat(0, ui.KeyEnter)
			tt.Frame()
			tt.KeyRepeat(0, ui.KeyEnter)
			tt.Frame()
			tt.KeyRelease(0, ui.KeyEnter)
			tt.Frame()

			if openCalls != 0 || openTabCalls != 0 {
				t.Fatalf("inherited KeyRepeat(Enter) after Stop handoff triggered callbacks: open=%d openTab=%d", openCalls, openTabCalls)
			}

			// A fresh Enter press after release must still activate the target normally.
			tt.KeyPress(0, ui.KeyEnter)
			tt.KeyRelease(0, ui.KeyEnter)
			tt.Frame()
			if withOpenInTab {
				if openTabCalls != 1 || openCalls != 0 {
					t.Fatalf("fresh Enter on Open in tab: got openTab=%d open=%d, want 1/0", openTabCalls, openCalls)
				}
			} else if openCalls != 1 || openTabCalls != 0 {
				t.Fatalf("fresh Enter on row: got open=%d openTab=%d, want 1/0", openCalls, openTabCalls)
			}
		})
	}
}

func TestCollaborationSiblingAppendKeepsStopFocusWhenStillStoppable(t *testing.T) {
	var state threadpanel.CollaborationState
	data := ui.NewSignal(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "worker-1",
				ParentID:     "cur",
				Title:        "Worker Child",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
		},
	})
	openCalls, openTabCalls := 0, 0
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnOpen:      func(string) { openCalls++ },
			OnOpenInTab: func(string) { openTabCalls++ },
			OnStop:      func(string) {},
		})
	}, 580, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker Child")
	if !ok {
		t.Fatal("missing Worker Child row")
	}
	tt.ClickAt(row.Bounds.Center())
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Frame()
	tt.Key(0, ui.KeyTab) // Open in tab
	tt.Frame()
	tt.Key(0, ui.KeyTab) // Hold to stop
	tt.Frame()
	if !tt.Focused("Hold to stop: Worker Child") {
		t.Fatalf("expected Hold to stop focused; access=%s", formatAccess(tt))
	}

	openCalls, openTabCalls = 0, 0
	tt.KeyPress(0, ui.KeyEnter)
	tt.Frame()

	data.Set(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "worker-1",
				ParentID:     "cur",
				Title:        "Worker Child",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
			{
				ID:           "worker-2",
				ParentID:     "cur",
				Title:        "Sibling Worker",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
		},
	})
	tt.Frame()
	tt.Frame()
	tt.Frame()

	if !tt.Focused("Hold to stop: Worker Child") {
		t.Fatalf("expected focus to stay on Hold to stop across sibling append when CanStop remains true; access=%s", formatAccess(tt))
	}

	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()

	if openCalls != 0 || openTabCalls != 0 {
		t.Fatalf("unexpected open callbacks while Stop remained valid: open=%d openTab=%d", openCalls, openTabCalls)
	}
}

func TestCollaborationRemovedMemberPrunesStopSpacerHistory(t *testing.T) {
	var state threadpanel.CollaborationState
	data := ui.NewSignal(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "w",
				ParentID:     "cur",
				Title:        "Worker W",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      true,
			},
		},
	})
	tt := panelTester(t, func() {
		threadpanel.CollaborationPanel(&state, data, threadpanel.CollaborationOptions{
			OnStop:               func(string) {},
			OnToggleSubscription: func(string, bool) {},
		})
	}, 580, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Replace with only non-stoppable member n for a full frame so w departs.
	data.Set(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "n",
				ParentID:     "cur",
				Title:        "Worker N",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      false,
			},
		},
	})
	tt.Frame()
	tt.Frame()

	// Re-add w with CanStop: false alongside n; neither row should reserve a stop spacer.
	data.Set(&threadpanel.CollaborationData{
		CurrentID: "cur",
		Members: []threadpanel.CollabMember{
			{
				ID:           "w",
				ParentID:     "cur",
				Title:        "Worker W",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      false,
			},
			{
				ID:           "n",
				ParentID:     "cur",
				Title:        "Worker N",
				Relation:     session.CollabRelationChildSession,
				Subscription: session.CollabSubscriptionSubscribed,
				Tone:         session.Running,
				CanStop:      false,
			},
		},
	})
	tt.Frame()
	tt.Frame()

	rowW, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker W")
	if !ok {
		t.Fatal("missing Worker W")
	}
	tt.MoveTo(rowW.Bounds.Center())
	tt.Frame()
	btnW, ok := tt.Find("Unsubscribe: Worker W")
	if !ok {
		t.Fatal("missing Unsubscribe: Worker W")
	}

	rowN, ok := tt.AccessByRole(ui.RoleTreeItem, "Worker N")
	if !ok {
		t.Fatal("missing Worker N")
	}
	tt.MoveTo(rowN.Bounds.Center())
	tt.Frame()
	btnN, ok := tt.Find("Unsubscribe: Worker N")
	if !ok {
		t.Fatal("missing Unsubscribe: Worker N")
	}

	if btnW.X != btnN.X {
		t.Fatalf("departed member w retained stale stop spacer after re-adding with CanStop=false: w=%v n=%v", btnW, btnN)
	}
}
