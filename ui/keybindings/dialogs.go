package keybindings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// renderProtectedDialog wraps surface.Dialog with a dialog-local open proxy,
// synchronous anchor disable checking, and capture-phase input authorization so
// neither zero-frame ancestor disable nor non-primary capture transfer on the
// header close button can falsely dismiss the host open signal.
func renderProtectedDialog(
	env *panelEnv,
	st *State,
	openSig *ui.Signal[bool],
	o surface.DialogOptions,
	onAuthorizedDismiss func(),
	body, actions func(),
	scroll *ui.ScrollState,
) {
	c := env.c
	openProxy := ui.NewSignal(ui.Untrack(openSig.Get))
	ui.Watch(openSig.Get, func(on, _ bool) {
		if openProxy.Peek() != on {
			openProxy.Set(on)
		}
	})

	syncHostDisabled := func() bool {
		return env.hostDisabled.Get() || env.probe.SyncDisabled()
	}

	var (
		lastPressButton = -1
		pressedOwner    any
		pressedEdges    uint64
		blockDismiss    bool
		blockGen        uint64
	)

	o.DisabledFunc = syncHostDisabled
	o.Configure = func(panel ui.Element) {
		panel.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				lastPressButton = ev.Button
				if ev.Button == 0 {
					blockDismiss = false
					pressedOwner = env.readStateOwner()
					pressedEdges = env.probe.DisabledEdges()
				}
			case ui.InputPointerUp:
				if ev.Button != 0 {
					return
				}
				if !ev.Canceled {
					edgesOK := pressedEdges == env.probe.DisabledEdges()
					ownerOK := pressedOwner == env.readStateOwner()
					disNow := env.probe.SyncDisabled() || env.hostDisabled.Peek()
					if lastPressButton != 0 || !edgesOK || !ownerOK || disNow {
						blockDismiss = true
						blockGen++
						g := blockGen
						c.Post(func() {
							if blockGen == g {
								blockDismiss = false
							}
						})
					}
				}
				lastPressButton = -1
				pressedOwner = nil
			case ui.InputKeyDown:
				lastPressButton = -1
				pressedOwner = nil
				if env.probe.SyncDisabled() || env.hostDisabled.Peek() || ui.Untrack(env.activeState.Get) != st {
					blockDismiss = true
					blockGen++
					g := blockGen
					c.Post(func() {
						if blockGen == g {
							blockDismiss = false
						}
					})
				} else {
					blockDismiss = false
				}
			}
		})
	}
	o.OnDismiss = func() {
		if blockDismiss || env.probe.SyncDisabled() || env.hostDisabled.Peek() || ui.Untrack(env.activeState.Get) != st {
			blockDismiss = false
			if openSig.Peek() {
				openProxy.Set(true)
			}
			return
		}
		if onAuthorizedDismiss != nil {
			onAuthorizedDismiss()
		}
		openSig.Set(false)
	}

	surface.Dialog(openProxy, o, body, actions, scroll)
}

func renderAddDialog(env *panelEnv, st *State) {
	c := env.c
	ownerCheck := env.readStateOwner
	syncHostDisabled := func() bool {
		return env.hostDisabled.Get() || env.activeState.Get() != st || env.probe.SyncDisabled()
	}
	syncHostDisabledPeek := func() bool {
		return env.hostDisabled.Peek() || ui.Untrack(env.activeState.Get) != st || env.probe.SyncDisabled()
	}

	renderProtectedDialog(env, st, st.AddOpenSignal(), surface.DialogOptions{
		TitleFunc:       func() string { return kbTextIn(c, "AddDialogTitle") },
		DescriptionFunc: func() string { return kbTextIn(c, "AddDialogDesc") },
		Icon:            icons.Keyboard(),
		Width:           460,
	}, func() {
		st.AddRecorder.Cancel()
	}, func() {
		groupChoicesMemo := ui.NewMemoFunc(func() []picker.SelectOption {
			return env.meta.Get().groupChoices
		}, nil)
		hasGroupsMemo := ui.NewMemo(func() bool {
			return len(groupChoicesMemo.Get()) > 0
		})
		whenChoicesMemo := ui.NewMemoFunc(func() []picker.SelectOption {
			return env.meta.Get().whenChoices
		}, nil)
		hasScopesMemo := ui.NewMemo(func() bool {
			return len(whenChoicesMemo.Get()) > 0
		})

		effectiveGroupMemo := ui.NewMemo(func() string {
			return effectiveAddGroup(st.AddGroup(), env.data.Get().Groups)
		})
		effectiveScopeMemo := ui.NewMemo(func() string {
			return effectiveAddScope(st.AddScope(), env.data.Get().Scopes)
		})

		groupPickerSig := ui.NewSignal(ui.Untrack(effectiveGroupMemo.Get))
		ui.Watch(effectiveGroupMemo.Get, func(next, _ string) {
			groupPickerSig.Set(next)
		})
		scopePickerSig := ui.NewSignal(ui.Untrack(effectiveScopeMemo.Get))
		ui.Watch(effectiveScopeMemo.Get, func(next, _ string) {
			scopePickerSig.Set(next)
		})

		ui.Watch(st.AddRecorder.HasConflict, func(has, _ bool) {
			if !has {
				st.addConflictBlockedSignal().Set(false)
			}
		})

		titleInvalidMemo := ui.NewMemo(func() bool {
			return st.AddError() != "" && strings.TrimSpace(st.AddTitle()) == ""
		})
		addErrorTextMemo := ui.NewMemo(func() string {
			if st.AddRecorder.HasConflict() && st.addConflictBlockedSignal().Get() {
				return kbTextIn(c, "AddErrorResolveConflict")
			}
			return st.AddError()
		})
		hasAddErrorMemo := ui.NewMemo(func() bool {
			return addErrorTextMemo.Get() != ""
		})

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				ui.Text(func() string { return kbTextIn(c, "FieldCommand") }).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary))
					}),
				)
				ed := input.Input(st.AddTitleSignal(), input.Options{
					LabelFunc:       func() string { return kbTextIn(c, "FieldCommand") },
					PlaceholderFunc: func() string { return kbTextIn(c, "FieldCommandPlaceholder") },
					InvalidFunc:     titleInvalidMemo.Get,
					DisabledFunc:    env.hostDisabled.Get,
				})
				ed.AutoFocus()
				ed.OnKey(func(ev ui.KeyEvent) bool {
					return ev.Key == ui.KeyEnter && ui.Untrack(ed.Composing)
				})
				ed.OnChange(func() {
					if st.AddErrorSignal().Peek() != "" {
						st.SetAddError("")
					}
				})
				ed.OnSubmit(func() {
					if ui.Untrack(ed.Composing) || env.probe.SyncDisabled() || env.hostDisabled.Peek() || env.activeState.Peek() != st {
						return
					}
					st.submitAddIn(c, env.data.Peek(), env.o)
				})
			})

			ui.Show(hasGroupsMemo, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.Text(func() string { return kbTextIn(c, "FieldGroup") }).Style(
						s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary))
						}),
					)
					picker.Select(groupPickerSig, groupChoicesMemo, picker.SelectOptions{
						LabelFunc:        func() string { return kbTextIn(c, "FieldGroup") },
						DisabledFunc:     env.hostDisabled.Get,
						ReduceMotionFunc: env.reduced.Get,
						OnChange: func() {
							if env.probe.SyncDisabled() || env.hostDisabled.Peek() || env.activeState.Peek() != st {
								groupPickerSig.Set(effectiveAddGroup(st.AddGroupSignal().Peek(), env.data.Peek().Groups))
								return
							}
							st.SetAddGroup(groupPickerSig.Peek())
						},
					})
				})
			})

			ui.Show(hasScopesMemo, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.Text(func() string { return kbTextIn(c, "WhenLabel") }).Style(
						s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary))
						}),
					)
					picker.Select(scopePickerSig, whenChoicesMemo, picker.SelectOptions{
						LabelFunc:        func() string { return kbTextIn(c, "WhenLabel") },
						DisabledFunc:     env.hostDisabled.Get,
						ReduceMotionFunc: env.reduced.Get,
						OnChange: func() {
							if env.probe.SyncDisabled() || env.hostDisabled.Peek() || env.activeState.Peek() != st {
								scopePickerSig.Set(effectiveAddScope(st.AddScopeSignal().Peek(), env.data.Peek().Scopes))
								return
							}
							if !st.changeAddScopeIn(c, env.data.Peek(), env.o, scopePickerSig.Peek()) {
								scopePickerSig.Set(effectiveAddScope(st.AddScopeSignal().Peek(), env.data.Peek().Scopes))
							}
						},
					})
				})
			})

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				ui.Text(func() string { return kbTextIn(c, "FieldShortcut") }).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary))
					}),
				)
				// Stage recorded chords in a dialog-local signal so zero-frame anchor
				// disable or state swaps can never mutate the public AddChordSignal
				// before authorization succeeds.
				addChordDraft := ui.NewSignal(ui.Untrack(st.AddChordSignal().Get))
				readers.WatchSnapshot(st.AddChordSignal().Get, func(next, _ shortcut.Chord) {
					if addChordDraft.Peek() != next {
						addChordDraft.Set(next)
					}
				})
				showAddClearMemo := ui.NewMemo(func() bool {
					return !env.hostDisabled.Get() && !st.AddRecorder.Recording() && !st.AddChord().IsZero()
				})
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(4)).Children(func() {
					shortcut.Recorder(addChordDraft, &st.AddRecorder, shortcut.RecorderOptions{
						BindingID:         "",
						ScopeFunc:         effectiveScopeMemo.Get,
						LabelFunc:         func() string { return kbTextIn(c, "FieldShortcut") },
						PlatformFunc:      env.readPlatform,
						Clearable:         true,
						HideActionButtons: true,
						DisabledFunc:      syncHostDisabled,
						ReduceMotionFunc:  env.reduced.Get,
						BindingIndexFunc:  func() *shortcut.BindingIndex { return env.meta.Get().bindingIndex },
						ScopesOverlap:     env.o.ScopesOverlap,
						OnChange: func(detail shortcut.ChangeDetail) {
							if syncHostDisabledPeek() {
								addChordDraft.Set(st.AddChordSignal().Peek())
								st.AddRecorder.Cancel()
								st.AddRecorder.DismissNotice()
								return
							}
							st.SetAddChord(detail.Current)
							st.clearAddConfirmation()
							if detail.Reason == shortcut.ChangeUseAnyway {
								d := env.data.Peek()
								curScope := effectiveAddScope(st.AddScopeSignal().Peek(), d.Scopes)
								conflicts := FindConflicts(d.Items, "", curScope, detail.Current, env.o.ScopesOverlap)
								st.addConfirmation.Record(curScope, toCoreChord(detail.Current), conflictIdentities(conflicts))
							}
							st.SetAddError("")
						},
					}).Style(s.Grow(1), s.MinWidth(0))

					ui.Show(showAddClearMemo, func() {
						clearLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutClear", nil) }
						clearBtn := button.Button(clearLabel, button.Options{
							Icon: icons.X(),
							Style: button.Style{
								Variant:          button.Quiet,
								Size:             button.Small,
								IconOnly:         true,
								DisabledFunc:     env.hostDisabled.Get,
								ReduceMotionFunc: env.reduced.Get,
							},
						}).Tooltip(clearLabel).Style(
							s.NoShrink(true),
							s.Width(26),
							s.Height(26),
							s.Dynamic(func() s.Attr {
								tok := env.tokens.Get()
								return s.Of(
									s.TextColor(tok.Text.Muted),
									s.Hover(s.TextColor(tok.Text.Primary)),
									s.Focused(s.TextColor(tok.Text.Primary)),
								)
							}),
						)
						clearGuard := attachPressReleaseGuard(clearBtn, env.probe, syncHostDisabledPeek, ownerCheck)
						clearBtn.OnClick(func() {
							if !clearGuard.AllowClick() || syncHostDisabledPeek() {
								return
							}
							st.AddRecorder.Cancel()
							st.AddRecorder.DismissNotice()
							st.SetAddChord(shortcut.Chord{})
							st.clearAddConfirmation()
							st.SetAddError("")
							c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutCleared", nil))
						})
					})
				})
				ui.Text(func() string { return kbTextIn(c, "ShortcutHint") }).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})

			ui.Show(hasAddErrorMemo, func() {
				ui.Text(addErrorTextMemo).Role(ui.RoleAlert).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
					}),
				)
			})
		})
	}, func() {
		cancelBtn := button.Button(func() string { return kbTextIn(c, "DialogCancel") }, button.Options{
			Style: button.Style{
				Variant:          button.Quiet,
				DisabledFunc:     env.hostDisabled.Get,
				ReduceMotionFunc: env.reduced.Get,
			},
		})
		cancelGuard := attachPressReleaseGuard(cancelBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
		cancelBtn.OnClick(func() {
			if !cancelGuard.AllowClick() || env.activeState.Peek() != st {
				return
			}
			st.AddRecorder.Cancel()
			st.SetAddOpen(false)
		})

		saveDisabledMemo := ui.NewMemo(func() bool {
			return env.o.OnAdd == nil || env.hostDisabled.Get()
		})
		saveBtn := button.Button(func() string { return kbTextIn(c, "DialogSave") }, button.Options{
			Style: button.Style{
				Variant:          button.Primary,
				DisabledFunc:     saveDisabledMemo.Get,
				ReduceMotionFunc: env.reduced.Get,
			},
		}).KeepFocus()
		saveGuard := attachPressReleaseGuard(saveBtn, env.probe, saveDisabledMemo.Peek, ownerCheck)
		saveBtn.OnClick(func() {
			if !saveGuard.AllowClick() || env.activeState.Peek() != st {
				return
			}
			st.submitAddIn(c, env.data.Peek(), env.o)
		})
	}, st.AddScroll())
}

func renderJSONDialog(env *panelEnv, st *State) {
	c := env.c
	ownerCheck := env.readStateOwner

	jsonTextMemo := ui.NewMemo(func() string {
		if !st.JSONOpen() {
			return ""
		}
		formatJSON := env.o.FormatJSON
		if formatJSON == nil {
			formatJSON = FormatOverridesJSON
		}
		return formatJSON(env.data.Get().Items)
	})
	showEmptyHintMemo := ui.NewMemo(func() bool {
		return env.meta.Get().modifiedCount == 0
	})
	showResetMemo := ui.NewMemo(func() bool {
		return env.o.OnResetAll != nil && env.meta.Get().modifiedCount > 0
	})

	renderProtectedDialog(env, st, st.JSONOpenSignal(), surface.DialogOptions{
		TitleFunc:       func() string { return kbTextIn(c, "JSONDialogTitle") },
		DescriptionFunc: func() string { return kbTextIn(c, "JSONDialogDesc") },
		Icon:            icons.Braces(),
		Width:           520,
	}, nil, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Children(func() {
			ui.Show(showEmptyHintMemo, func() {
				ui.Text(func() string { return kbTextIn(c, "JSONEmptyHint") }).Style(
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(12, 14),
				s.Dynamic(func() s.Attr {
					tok := env.tokens.Get()
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.Background(tok.Surface.Inset),
						s.BorderWidth(theme.BorderWidthBase),
						s.BorderColor(tok.Border.Base),
					)
				}),
			).Children(func() {
				ui.Text(jsonTextMemo).Style(
					s.LineHeight(1.55),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.Font(tok.Typography.MonoFont),
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Primary),
						)
					}),
				)
			})
		})
	}, func() {
		ui.Show(showResetMemo, func() {
			resetBtn := button.Button(func() string { return kbTextIn(c, "ResetModified") }, button.Options{
				Icon: icons.RotateCcw(),
				Style: button.Style{
					Variant:          button.Quiet,
					DisabledFunc:     env.hostDisabled.Get,
					ReduceMotionFunc: env.reduced.Get,
				},
			})
			resetGuard := attachPressReleaseGuard(resetBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
			resetBtn.OnClick(func() {
				if !resetGuard.AllowClick() || env.activeState.Peek() != st || env.o.OnResetAll == nil {
					return
				}
				st.CancelAll()
				env.o.OnResetAll()
				if st.jsonCloseEl.Valid() {
					st.jsonCloseEl.Focus()
				}
			})
		})

		button.CopyButton(
			func() string { return kbTextIn(c, "CopyJSON") },
			jsonTextMemo,
			button.CopyButtonOptions{
				Style: button.Style{
					Variant:          button.Neutral,
					DisabledFunc:     env.hostDisabled.Get,
					ReduceMotionFunc: env.reduced.Get,
				},
			},
		)

		closeBtn := button.Button(func() string { return kbTextIn(c, "DialogClose") }, button.Options{
			Style: button.Style{
				Variant:          button.Neutral,
				DisabledFunc:     env.hostDisabled.Get,
				ReduceMotionFunc: env.reduced.Get,
			},
		})
		st.jsonCloseEl = closeBtn
		closeBtn.AutoFocus()
		closeGuard := attachPressReleaseGuard(closeBtn, env.probe, env.hostDisabled.Peek, ownerCheck)
		closeBtn.OnClick(func() {
			if !closeGuard.AllowClick() || env.activeState.Peek() != st {
				return
			}
			st.SetJSONOpen(false)
		})
	}, st.JSONScroll())
}
