package taskcard_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
)

func TestTaskCardHeldEscapeDoesNotCloseOuterDialog(t *testing.T) {
	dlgOpen := ui.NewSignal(true)
	st := taskcard.NewState()
	st.SetExpanded(true)

	h := testkit.New(t, func() {
		surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Outer dialog")}, func() {
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "t-esc",
					ID:          "a-esc",
					Title:       "Inspect schema",
					Target:      "Worker A",
					Instruction: "Check tables",
				},
				Content: func() {
					ui.Button("Inside action")
				},
			})
		}, nil, nil)
	}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Inside action")

	h.KeyPress(0, ui.KeyEscape)
	if st.IsExpanded() {
		t.Fatal("initial Escape did not collapse card")
	}
	if !h.Focused("Inspect schema") {
		t.Fatal("collapsing card with Escape did not return focus to header trigger")
	}
	if !dlgOpen.Peek() {
		t.Fatal("initial Escape closed outer dialog")
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !dlgOpen.Peek() {
		t.Fatal("held Escape leaked from collapsed card to outer dialog")
	}

	h.Key(0, ui.KeyEscape)
	if dlgOpen.Peek() {
		t.Fatal("fresh Escape after release did not close outer dialog")
	}
}

func TestTaskCardInnerPopoverRepeatEscapeKeepsCardExpanded(t *testing.T) {
	st := taskcard.NewState()
	st.SetExpanded(true)
	popOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		taskcard.Card(st, taskcard.Options{
			Attempt: taskcard.Attempt{
				TaskID:      "t-pop",
				ID:          "a-pop",
				Title:       "Run checks",
				Target:      "Worker B",
				Instruction: "Verify output",
			},
			Content: func() {
				anchor := ui.Button("Open hint").OnClick(func() { popOpen.Set(true) })
				ui.PopoverBase(anchor, popOpen, func(panel ui.Element) {
					ui.Button("Hint detail")
				}, ui.Placement{Side: ui.SideBottom})
			},
		})
	}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustClick("Open hint")
	if !popOpen.Peek() {
		t.Fatal("precondition: inner popover did not open")
	}
	h.MustFocus("Hint detail")

	h.KeyPress(0, ui.KeyEscape)
	if popOpen.Peek() {
		t.Fatal("initial Escape did not close inner popover")
	}
	if !st.IsExpanded() {
		t.Fatal("initial Escape collapsed outer card alongside inner popover")
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !st.IsExpanded() {
		t.Fatal("inherited Escape repeat after dismissing inner popover collapsed outer card")
	}

	h.Key(0, ui.KeyEscape)
	if st.IsExpanded() {
		t.Fatal("fresh Escape did not collapse card")
	}
}

func TestTaskCardThreeLayerEscapeIsolation(t *testing.T) {
	dlgOpen := ui.NewSignal(true)
	st := taskcard.NewState()
	st.SetExpanded(true)
	popOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Outer dialog")}, func() {
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "t-3layer",
					ID:          "a-3layer",
					Title:       "Inspect pipeline",
					Target:      "Worker B",
					Instruction: "Verify nested overlay",
				},
				Content: func() {
					anchor := ui.Button("Open hint").OnClick(func() { popOpen.Set(true) })
					ui.PopoverBase(anchor, popOpen, func(panel ui.Element) {
						ui.Button("Hint detail")
					}, ui.Placement{Side: ui.SideBottom})
				},
			})
		}, nil, nil)
	}, testkit.WithSize(560, 440), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustClick("Open hint")
	if !popOpen.Peek() {
		t.Fatal("precondition: inner popover did not open")
	}
	h.MustFocus("Hint detail")

	h.KeyPress(0, ui.KeyEscape)
	if popOpen.Peek() || !st.IsExpanded() || !dlgOpen.Peek() {
		t.Fatalf("first Escape state: popover=%v card=%v dialog=%v", popOpen.Peek(), st.IsExpanded(), dlgOpen.Peek())
	}

	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if popOpen.Peek() || !st.IsExpanded() || !dlgOpen.Peek() {
		t.Fatalf("held Escape leaked across layers: popover=%v card=%v dialog=%v", popOpen.Peek(), st.IsExpanded(), dlgOpen.Peek())
	}
	if !h.Focused("Open hint") {
		t.Fatal("held Escape moved focus away from inner popover anchor")
	}

	h.Key(0, ui.KeyEscape)
	if st.IsExpanded() || !dlgOpen.Peek() {
		t.Fatalf("second fresh Escape state: card=%v dialog=%v", st.IsExpanded(), dlgOpen.Peek())
	}
	if !h.Focused("Inspect pipeline") {
		t.Fatal("collapsing card did not focus header trigger")
	}

	h.Key(0, ui.KeyEscape)
	if dlgOpen.Peek() {
		t.Fatal("third fresh Escape did not close outer dialog")
	}
}

func TestTaskCardEscapeRejectedByHostWatchKeepsFocus(t *testing.T) {
	for _, watchOrder := range []string{"watch-before-card", "watch-after-card"} {
		for _, origin := range []string{"inside-body", "session-footer"} {
			t.Run(watchOrder+"/"+origin, func(t *testing.T) {
				st := taskcard.NewState()
				st.SetExpanded(true)
				h := testkit.New(t, func() {
					installWatch := func() {
						ui.Watch(st.IsExpanded, func(next, prev bool) {
							if prev && !next {
								st.SetExpanded(true)
							}
						})
					}
					if watchOrder == "watch-before-card" {
						installWatch()
					}
					taskcard.Card(st, taskcard.Options{
						Attempt: taskcard.Attempt{
							TaskID:      "t-reject",
							ID:          "a-reject",
							Title:       "Guarded task",
							Target:      "Worker R",
							Instruction: "Locked open",
						},
						Content: func() {
							ui.Button("Inside action")
						},
						Actions: taskcard.Actions{
							Session:  prop.Str("Open session"),
							OnIntent: func(taskcard.Intent) {},
						},
					})
					if watchOrder == "watch-after-card" {
						installWatch()
					}
				}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				targetLabel := "Inside action"
				if origin == "session-footer" {
					targetLabel = "Open session"
				}
				h.MustFocus(targetLabel)

				h.Key(0, ui.KeyEscape)
				h.Frame()

				if !st.IsExpanded() {
					t.Fatal("host Watch did not keep card expanded")
				}
				if !h.Focused(targetLabel) {
					t.Fatalf("rejected Escape stole focus from %q (header focused=%v)", targetLabel, h.Focused("Guarded task"))
				}
			})
		}
	}

	t.Run("footer-escape-collapses-and-focuses-header", func(t *testing.T) {
		st := taskcard.NewState()
		st.SetExpanded(true)
		h := testkit.New(t, func() {
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "t-foot",
					ID:          "a-foot",
					Title:       "Footer escape",
					Target:      "Worker F",
					Instruction: "Body",
				},
				Actions: taskcard.Actions{
					Session:  prop.Str("Open session"),
					OnIntent: func(taskcard.Intent) {},
				},
			})
		}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Open session")

		h.Key(0, ui.KeyEscape)
		if st.IsExpanded() {
			t.Fatal("Escape from footer button did not collapse card")
		}
		if !h.Focused("Footer escape") {
			t.Fatal("Escape from footer button did not focus header trigger")
		}
	})

	t.Run("host-focus-redirect-on-collapse-preserved", func(t *testing.T) {
		st := taskcard.NewState()
		st.SetExpanded(true)
		var outside ui.Element
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				outside = ui.Button("Outside")
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{
						TaskID:      "t-redir",
						ID:          "a-redir",
						Title:       "Redirect task",
						Target:      "Worker X",
						Instruction: "Body",
					},
					Actions: taskcard.Actions{
						Session:  prop.Str("Open session"),
						OnIntent: func(taskcard.Intent) {},
					},
				})
				ui.Watch(st.IsExpanded, func(next, prev bool) {
					if prev && !next && outside.Valid() {
						outside.Focus()
					}
				})
			})
		}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Open session")

		h.Key(0, ui.KeyEscape)
		h.Frame()
		if st.IsExpanded() {
			t.Fatal("card did not collapse")
		}
		if !h.Focused("Outside") {
			t.Fatalf("Escape overrode host focus redirect (header focused=%v)", h.Focused("Redirect task"))
		}
	})
}

func TestTaskCardFlushCollapseBlocksBodyActions(t *testing.T) {
	newCard := func(t *testing.T) (*testkit.Harness, *taskcard.State, *int) {
		t.Helper()
		st := taskcard.NewState()
		st.SetExpanded(true)
		calls := 0
		h := testkit.New(t, func() {
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{Title: "Task", Instruction: "Body"},
				Content: func() {
					ui.Button("Run").OnClick(func() { calls++ })
				},
			})
		}, testkit.WithSize(440, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		return h, st, &calls
	}

	t.Run("press-collapse-flush-release", func(t *testing.T) {
		h, st, calls := newCard(t)
		p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
		h.Press(p, 0)
		st.SetExpanded(false)
		ui.Flush()
		h.Release(p)
		if *calls != 0 {
			t.Fatalf("collapsed body button fired on release after Flush: calls=%d", *calls)
		}
	})

	t.Run("press-collapse-flush-reopen-release", func(t *testing.T) {
		h, st, calls := newCard(t)
		p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
		h.Press(p, 0)
		st.SetExpanded(false)
		ui.Flush()
		st.SetExpanded(true)
		h.Frame()
		h.Release(p)
		if *calls != 0 {
			t.Fatalf("reopened body button fired stale press after Flush collapse: calls=%d", *calls)
		}
	})

	t.Run("focus-collapse-flush-enter", func(t *testing.T) {
		h, st, calls := newCard(t)
		h.MustFocus("Run")
		st.SetExpanded(false)
		ui.Flush()
		h.Key(0, ui.KeyEnter)
		if *calls != 0 {
			t.Fatalf("collapsed body button fired on Enter after Flush: calls=%d", *calls)
		}
	})
}

func TestTaskCardDynamicContentUnmountRestoresHeaderFocus(t *testing.T) {
	for _, trigger := range []string{"escape", "programmatic"} {
		t.Run(trigger, func(t *testing.T) {
			st := taskcard.NewState()
			st.SetExpanded(true)
			h := testkit.New(t, func() {
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{
						TaskID:      "t-dyn",
						ID:          "a-dyn",
						Title:       "Dynamic task",
						Target:      "Worker D",
						Instruction: "Body",
					},
					Content: func() {
						ui.Show(st.IsExpanded, func() {
							ui.Button("Inside")
						})
					},
				})
			}, testkit.WithSize(480, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Inside")

			if trigger == "escape" {
				h.Key(0, ui.KeyEscape)
			} else {
				st.SetExpanded(false)
			}
			h.Frame()
			h.Frame()

			if st.IsExpanded() {
				t.Fatal("card did not collapse")
			}
			if !h.Focused("Dynamic task") {
				t.Fatalf("%s collapse of dynamic Content did not restore focus to header trigger", trigger)
			}
		})
	}
}

func TestTaskCardProgrammaticCollapsePreservesHostBlurAndRedirect(t *testing.T) {
	t.Run("collapse-flush-then-blur", func(t *testing.T) {
		st := taskcard.NewState()
		st.SetExpanded(true)
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{Title: "Blur task", Instruction: "Body"},
				Content: func() { ui.Button("Inside") },
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Inside")

		st.SetExpanded(false)
		ui.Flush()
		c.Blur()
		h.Frame()
		h.Frame()

		if h.Focused("Blur task") {
			t.Fatal("programmatic collapse overrode host c.Blur() after Flush")
		}
	})

	for _, watchOrder := range []string{"watch-before-card", "watch-after-card"} {
		t.Run("watch-blur/"+watchOrder, func(t *testing.T) {
			st := taskcard.NewState()
			st.SetExpanded(true)
			var c *ui.Context
			h := testkit.New(t, func() {
				c = ui.Current()
				installWatch := func() {
					ui.Watch(st.IsExpanded, func(next, prev bool) {
						if prev && !next {
							c.Blur()
						}
					})
				}
				if watchOrder == "watch-before-card" {
					installWatch()
				}
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{Title: "Watch blur", Instruction: "Body"},
					Content: func() { ui.Button("Inside") },
				})
				if watchOrder == "watch-after-card" {
					installWatch()
				}
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus("Inside")

			st.SetExpanded(false)
			h.Frame()
			h.Frame()

			if h.Focused("Watch blur") {
				t.Fatalf("%s: programmatic collapse overrode host Watch c.Blur()", watchOrder)
			}
		})
	}
}

func TestTaskCardEscapeQueuedPostReopenBlocksStalePress(t *testing.T) {
	t.Run("queued-post-reopen-cancels-press", func(t *testing.T) {
		st := taskcard.NewState()
		st.SetExpanded(true)
		calls := 0
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{Title: "Queued reopen", Instruction: "Body"},
				Content: func() {
					ui.Button("Run").OnClick(func() { calls++ })
				},
			})
		}, testkit.WithSize(440, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustFocus("Run")
		p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
		h.Press(p, 0)
		c.Post(func() {
			ui.Flush()
			if st.IsExpanded() {
				t.Error("precondition: still open")
				return
			}
			st.SetExpanded(true)
		})
		h.KeyPress(0, ui.KeyEscape)
		ui.Flush()
		h.Release(p)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()

		if calls != 0 {
			t.Fatalf("Escape collapse followed by queued Post reopen fired stale press: calls=%d", calls)
		}
	})

	t.Run("queued-post-blur-preserved", func(t *testing.T) {
		st := taskcard.NewState()
		st.SetExpanded(true)
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{Title: "Queued blur", Instruction: "Body"},
				Content: func() {
					ui.Button("Run")
				},
			})
		}, testkit.WithSize(440, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustFocus("Run")
		c.Post(func() {
			ui.Flush()
			c.Blur()
		})
		h.Key(0, ui.KeyEscape)
		h.Frame()

		if st.IsExpanded() {
			t.Fatal("card did not collapse")
		}
		if h.Focused("Queued blur") {
			t.Fatal("Escape overrode queued Post c.Blur()")
		}
	})
}

func TestTaskCardEscapePreservesHostWatchBlur(t *testing.T) {
	for _, watchOrder := range []string{"watch-before-card", "watch-after-card"} {
		for _, origin := range []string{"inside-body", "session-footer"} {
			t.Run(watchOrder+"/"+origin, func(t *testing.T) {
				st := taskcard.NewState()
				st.SetExpanded(true)
				var c *ui.Context
				h := testkit.New(t, func() {
					c = ui.Current()
					installWatch := func() {
						ui.Watch(st.IsExpanded, func(next, prev bool) {
							if prev && !next {
								c.Blur()
							}
						})
					}
					if watchOrder == "watch-before-card" {
						installWatch()
					}
					taskcard.Card(st, taskcard.Options{
						Attempt: taskcard.Attempt{
							TaskID:      "t-wblur",
							ID:          "a-wblur",
							Title:       "Escape blur",
							Target:      "Worker B",
							Instruction: "Body",
						},
						Content: func() {
							ui.Button("Run")
						},
						Actions: taskcard.Actions{
							Session:  prop.Str("Open session"),
							OnIntent: func(taskcard.Intent) {},
						},
					})
					if watchOrder == "watch-after-card" {
						installWatch()
					}
				}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				targetLabel := "Run"
				if origin == "session-footer" {
					targetLabel = "Open session"
				}
				h.MustFocus(targetLabel)

				h.Key(0, ui.KeyEscape)
				h.Frame()

				if st.IsExpanded() {
					t.Fatal("card did not collapse")
				}
				for _, item := range h.AccessAll() {
					if item.Focused {
						t.Fatalf("%s/%s: Escape overrode host Watch c.Blur() with focused %q", watchOrder, origin, item.Name)
					}
				}
			})
		}
	}
}

func TestTaskCardTriggerHeldEnterDoesNotOscillate(t *testing.T) {
	st := taskcard.NewState()
	h := testkit.New(t, func() {
		taskcard.Card(st, taskcard.Options{
			Attempt: taskcard.Attempt{
				TaskID:      "t-enter",
				ID:          "a-enter",
				Title:       "Deploy build",
				Target:      "Worker C",
				Instruction: "Push artifact",
			},
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Deploy build")

	h.KeyPress(0, ui.KeyEnter)
	if !st.IsExpanded() {
		t.Fatal("initial Enter did not expand card")
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !st.IsExpanded() {
		t.Fatal("held Enter oscillated disclosure back to collapsed")
	}

	h.KeyPress(0, ui.KeyEnter)
	if st.IsExpanded() {
		t.Fatal("fresh Enter did not collapse card")
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if st.IsExpanded() {
		t.Fatal("held Enter oscillated disclosure back to expanded")
	}
}

func TestTaskCardDynamicSessionRemovalFocusHandoff(t *testing.T) {
	t.Run("disclosable-to-trigger", func(t *testing.T) {
		st := taskcard.NewState()
		sessionLabel := ui.NewSignal("Open session")
		h := testkit.New(t, func() {
			taskcard.Card(st, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "t-sess",
					ID:          "a-sess",
					Title:       "Sync repository",
					Target:      "Worker D",
					Instruction: "Fetch latest branch",
				},
				Actions: taskcard.Actions{
					Session:  sessionLabel.Get,
					OnIntent: func(taskcard.Intent) {},
				},
			})
		}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Open session")

		h.KeyPress(0, ui.KeyEnter)
		sessionLabel.Set("")
		h.Frame()

		if !h.Focused("Sync repository") {
			t.Fatal("removing focused dynamic Session button did not hand focus to header trigger")
		}
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if st.IsExpanded() {
			t.Fatal("inherited Enter repeat toggled header trigger after handoff")
		}
		h.Key(0, ui.KeyEnter)
		if !st.IsExpanded() {
			t.Fatal("fresh Enter did not expand card after handoff")
		}
	})

	t.Run("non-disclosable-to-adjacent", func(t *testing.T) {
		sessionLabel := ui.NewSignal("Open session")
		h := testkit.New(t, func() {
			taskcard.Card(nil, taskcard.Options{
				Attempt: taskcard.Attempt{
					TaskID:      "t-sess-nil",
					ID:          "a-sess-nil",
					Title:       "Static card",
					Target:      "Worker E",
					Instruction: "Copyable payload",
				},
				Labels: taskcard.Labels{Copy: prop.Str("Copy instruction")},
				Actions: taskcard.Actions{
					Session:  sessionLabel.Get,
					OnIntent: func(taskcard.Intent) {},
				},
			})
		}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SetClipboard("initial")
		h.MustFocus("Open session")

		h.KeyPress(0, ui.KeyEnter)
		sessionLabel.Set("")
		h.Frame()

		if !h.Focused("Copy instruction") {
			t.Fatal("removing focused Session button on non-disclosable card did not hand focus to adjacent Copy button")
		}
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if h.Clipboard() != "initial" {
			t.Fatal("inherited Enter repeat activated adjacent Copy button after handoff")
		}
	})

	t.Run("external-focus-preserved", func(t *testing.T) {
		st := taskcard.NewState()
		sessionLabel := ui.NewSignal("Open session")
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.Button("Outside")
				taskcard.Card(st, taskcard.Options{
					Attempt: taskcard.Attempt{
						TaskID:      "t-ext",
						ID:          "a-ext",
						Title:       "External focus test",
						Target:      "Worker F",
						Instruction: "Body",
					},
					Actions: taskcard.Actions{
						Session:  sessionLabel.Get,
						OnIntent: func(taskcard.Intent) {},
					},
				})
			})
		}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Outside")

		sessionLabel.Set("")
		h.Frame()
		if !h.Focused("Outside") {
			t.Fatal("removing unfocused Session button stole external focus")
		}
	})

	t.Run("host-blur-preserved", func(t *testing.T) {
		for _, order := range []string{"blur-before-clear", "clear-flush-then-blur"} {
			t.Run(order, func(t *testing.T) {
				st := taskcard.NewState()
				sessionLabel := ui.NewSignal("Open session")
				var c *ui.Context
				h := testkit.New(t, func() {
					c = ui.Current()
					taskcard.Card(st, taskcard.Options{
						Attempt: taskcard.Attempt{
							TaskID:      "t-blur",
							ID:          "a-blur",
							Title:       "Blur preservation test",
							Target:      "Worker G",
							Instruction: "Body",
						},
						Actions: taskcard.Actions{
							Session:  sessionLabel.Get,
							OnIntent: func(taskcard.Intent) {},
						},
					})
				}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.MustFocus("Open session")

				if order == "blur-before-clear" {
					c.Blur()
					sessionLabel.Set("")
				} else {
					sessionLabel.Set("")
					ui.Flush()
					c.Blur()
				}
				h.Frame()
				h.Frame()

				if h.Focused("Blur preservation test") {
					t.Fatalf("%s: handoff overrode host c.Blur()", order)
				}
			})
		}
	})
}
