package keybindings

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/keybindingscore"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderDialogField(tokens ui.Reader[*theme.Tokens], label prop.Text, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		ui.Text(label).Style(
			s.FontWeight(500),
			paintutil.CaptionSize(tokens),
			paintutil.PrimaryText(tokens),
		)
		body()
	})
}

func renderAddDialog(env *panelEnv, st *State) {
	c := env.c
	// Pressing Cancel or Clear can commit a composing title on blur.
	// Only Save acts on the title itself.
	captureDialog := func() func() bool {
		gen := st.addGeneration
		return func() bool { return st.addOpen.Peek() && gen == st.addGeneration }
	}
	captureChord := func() func() bool {
		sameDialog := captureDialog()
		chord := st.addChord.Peek()
		return func() bool { return sameDialog() && chord == st.addChord.Peek() }
	}
	captureDraft := func() func() bool {
		before := st.draft(*env.data.Peek())
		return func() bool { return before == st.draft(*env.data.Peek()) }
	}
	dialogDisabled := func() bool {
		return env.effDisabled.Get() || env.disabledNow()
	}

	ui.Watch(func() string { return i18n.ResolveLocaleIn(c) }, func(locale, _ string) {
		if st.addError.Peek() == st.errorText {
			st.localizeValidation(locale)
		}
	})
	surface.Dialog(st.AddOpenSignal(), surface.DialogOptions{
		Title:       kbText(c, "AddDialogTitle"),
		Description: kbText(c, "AddDialogDesc"),
		Icon:        icons.Keyboard(),
		Width:       460,
		OnDismiss: func() {
			st.AddRecorder.Cancel()
		},
	}, func() {
		groupChoices := func() []picker.SelectOption { return env.meta.Get().groupChoices }
		whenChoices := func() []picker.SelectOption { return env.meta.Get().whenChoices }

		effectiveGroupMemo := ui.NewMemo(func() string {
			return effectiveAddGroup(st.AddGroup(), env.data.Get().Groups)
		})
		effectiveScopeMemo := ui.NewMemo(func() string {
			return st.draftScope(env.data.Get().Scopes)
		})

		groupPickerSig := ui.NewSignal(effectiveGroupMemo.Peek())
		ui.Watch(effectiveGroupMemo.Get, func(next, _ string) {
			groupPickerSig.Set(next)
		})
		scopePickerSig := ui.NewSignal("")
		ui.Watch(func() string {
			return env.meta.Get().selectedScope(effectiveScopeMemo.Get())
		}, func(next, _ string) {
			scopePickerSig.Set(next)
		})

		readers.WatchBool(func() bool { return st.AddRecorder.HasConflict() }, func(has, _ bool) {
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

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
			renderDialogField(env.tokens, kbText(c, "FieldCommand"), func() {
				titleDraft := ui.NewSignal(st.AddTitleSignal().Peek())
				ui.Watch(func() string { return st.AddTitle() }, func(next, _ string) { titleDraft.Set(next) })
				ed := input.Input(titleDraft, input.Options{
					Label:       kbText(c, "FieldCommand"),
					Placeholder: kbText(c, "FieldCommandPlaceholder"),
					Invalid:     titleInvalidMemo.Get,
				})
				ed.Disabled(env.effDisabled.Get)
				ed.AutoFocus()
				ed.OnKey(func(ev ui.KeyEvent) bool {
					return ev.Key == ui.KeyEnter && ui.Untrack(ed.Composing)
				})
				ed.OnChange(func() {
					if env.disabledNow() {
						titleDraft.Set(st.AddTitleSignal().Peek())
						return
					}
					st.SetAddTitle(titleDraft.Peek())
					if st.AddErrorSignal().Peek() != "" {
						st.SetAddError("")
					}
				})
				ed.OnSubmit(func() {
					if ui.Untrack(ed.Composing) || env.disabledNow() {
						return
					}
					st.submitAddIn(c, *env.data.Peek(), env.o)
				})
			})

			ui.Show(func() bool {
				return len(groupChoices()) > 0
			}, func() {
				renderDialogField(env.tokens, kbText(c, "FieldGroup"), func() {
					picker.Select(groupPickerSig, groupChoices, picker.SelectOptions{
						Label: kbText(c, "FieldGroup"),
						OnChange: func() {
							if env.disabledNow() {
								groupPickerSig.Set(effectiveAddGroup(st.AddGroupSignal().Peek(), env.data.Peek().Groups))
								return
							}
							st.SetAddGroup(groupPickerSig.Peek())
						},
					}).Disabled(env.effDisabled.Get).Style(s.Width(s.Fill), s.MinWidth(0))
				})
			})

			ui.Show(func() bool {
				return len(whenChoices()) > 0
			}, func() {
				renderDialogField(env.tokens, kbText(c, "WhenLabel"), func() {
					picker.Select(scopePickerSig, whenChoices, picker.SelectOptions{
						Label:         kbText(c, "WhenLabel"),
						MissingLabels: missingScopeLabels(scopePickerSig),
						OnChange: func() {
							if env.disabledNow() {
								scopePickerSig.Set(env.meta.Peek().selectedScope(effectiveScopeMemo.Peek()))
								return
							}
							if !st.changeAddScopeIn(c, *env.data.Peek(), env.o, pickerScope(scopePickerSig.Peek())) {
								scopePickerSig.Set(env.meta.Peek().selectedScope(effectiveScopeMemo.Peek()))
							}
						},
					}).Disabled(env.effDisabled.Get).Style(s.Width(s.Fill), s.MinWidth(0))
				})
			})

			renderDialogField(env.tokens, kbText(c, "FieldShortcut"), func() {
				// Stage recorded chords in a dialog-local signal so zero-frame anchor
				// disable can never mutate the public AddChordSignal before authorization succeeds.
				var displayed []shortcut.Conflict
				var banner *shortcut.Conflict
				addChordDraft := ui.NewSignal(st.AddChordSignal().Peek())
				readers.WatchUint64(func() uint64 {
					return packChord(st.AddChordSignal().Get())
				}, func(raw, _ uint64) {
					next := unpackChord(raw)
					if addChordDraft.Peek() != next {
						addChordDraft.Set(next)
					}
				})

				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(4)).Children(func() {
					clearFocus := mount.HandoffOnRemoval{PreventScroll: true}
					policy := shortcutcore.PanelFor(&st.AddRecorder)
					policy.Enabled, policy.Transfer = true, env.o.ReplaceOnConflict
					shortcut.Recorder(addChordDraft, &st.AddRecorder, shortcut.RecorderOptions{
						Scope:             effectiveScopeMemo.Get,
						Label:             kbText(c, "FieldShortcut"),
						Platform:          env.o.Platform,
						Clearable:         true,
						HideActionButtons: true,
						ConflictFunc: func(ch shortcut.Chord, _, scope string) *shortcut.Conflict {
							displayed = env.meta.Get().bindingIndex.Conflicts(ch, "", scope)
							banner = panelConflict(policy, displayed)
							return banner
						},
						ActiveConflicts: func() []shortcut.Conflict {
							return env.meta.Get().bindingIndex.Conflicts(addChordDraft.Get(), "", effectiveScopeMemo.Get())
						},
						ScopesOverlap: env.o.ScopesOverlap,
						OnChange: func(detail shortcut.ChangeDetail) {
							if env.disabledNow() {
								addChordDraft.Set(st.AddChordSignal().Peek())
								st.AddRecorder.Cancel()
								st.AddRecorder.DismissNotice()
								return
							}
							st.SetAddChord(detail.Current)
							st.clearAddConfirmation()
							if detail.Reason == shortcut.ChangeUseAnyway && banner != nil && detail.Conflict != nil && *detail.Conflict == *banner {
								ids := make([]keybindingscore.ConflictIdentity, len(displayed))
								for i, conflict := range displayed {
									ids[i] = keybindingscore.ConflictIdentity{ID: conflict.ID, Scope: conflict.Scope}
								}
								st.addConfirmation.Record(detail.Scope, toCoreChord(detail.Current), ids)
							}
							st.SetAddError("")
						},
					}).Disabled(dialogDisabled).Style(s.Grow(1), s.MinWidth(0))
					clearFocus.Bind(policy.Trigger)

					ui.Show(func() bool {
						return !env.effDisabled.Get() && !st.AddRecorder.Recording() && !st.AddChord().IsZero()
					}, func() {
						clearLabel := i18n.Live(c, "shortcutClear")
						clearBtn := button.Button(clearLabel, button.Options{
							Icon: icons.X,
							Style: button.Style{
								Variant:  button.Quiet,
								Size:     button.Small,
								IconOnly: true,
							},
						}).Disabled(env.effDisabled.Get).Tooltip(clearLabel).Style(
							s.NoShrink(true),
							s.Width(26),
							s.Height(26),
							kbMutedActionStyle(),
						)
						clearFocus.Watch(clearBtn)
						bindPanelAction(clearBtn, env, nil, captureChord, func() {
							st.AddRecorder.Cancel()
							st.AddRecorder.DismissNotice()
							st.SetAddChord(shortcut.Chord{})
							st.clearAddConfirmation()
							st.SetAddError("")
							c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutCleared", nil))
						})
					})
				})
				ui.Text(kbText(c, "ShortcutHint")).Style(
					paintutil.Caption(env.tokens),
				)
			})

			ui.Show(func() bool {
				return addErrorTextMemo.Get() != ""
			}, func() {
				ui.Text(addErrorTextMemo).Role(ui.RoleAlert).Style(
					paintutil.DangerCaption(env.tokens),
				)
			})
		})
	}, func() {
		cancelBtn := button.Button(kbText(c, "DialogCancel"), button.Options{
			Style: button.Style{
				Variant: button.Quiet,
			},
		}).Disabled(env.effDisabled.Get)
		bindPanelAction(cancelBtn, env, nil, captureDialog, func() {
			st.AddRecorder.Cancel()
			st.SetAddOpen(false)
		})

		saveDisabledMemo := ui.NewMemo(func() bool {
			return env.o.OnAdd == nil || env.effDisabled.Get()
		})
		saveBtn := button.Button(kbText(c, "DialogSave"), button.Options{
			Style: button.Style{
				Variant: button.Primary,
			},
		}).Disabled(saveDisabledMemo.Get).KeepFocus()
		bindPanelAction(saveBtn, env, saveDisabledMemo.Peek, captureDraft, func() {
			st.submitAddIn(c, *env.data.Peek(), env.o)
		})
	}, st.AddScroll())
}

func renderJSONDialog(env *panelEnv, st *State) {
	c := env.c

	jsonTextMemo := ui.NewMemo(func() string {
		if !st.JSONOpen() {
			return ""
		}
		items := env.data.Get().Items
		if env.o.FormatJSON == nil {
			return FormatOverridesJSON(items)
		}
		// Row entries point into the snapshot. A formatter may sort its input.
		return env.o.FormatJSON(cloneData(Data{Items: items}).Items)
	})

	surface.Dialog(st.JSONOpenSignal(), surface.DialogOptions{
		Title:       kbText(c, "JSONDialogTitle"),
		Description: kbText(c, "JSONDialogDesc"),
		Icon:        icons.Braces(),
		Width:       520,
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Children(func() {
			ui.Show(func() bool {
				return env.meta.Get().modifiedCount == 0
			}, func() {
				ui.Text(kbText(c, "JSONEmptyHint")).Style(
					paintutil.Caption(env.tokens),
				)
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(12, 14),
				paintutil.ControlRadius(env.tokens),
				paintutil.SurfaceInset(env.tokens),
				paintutil.HairlineBorder(env.tokens),
			).Children(func() {
				ui.Text(jsonTextMemo).Style(
					s.LineHeight(1.55),
					s.Font(func() string { return env.tokens.Get().Typography.MonoFont }),
					paintutil.CaptionSize(env.tokens),
					paintutil.PrimaryText(env.tokens),
				)
			})
		})
	}, func() {
		resetFocus := mount.HandoffOnRemoval{PreventScroll: true}
		ui.Show(func() bool {
			return env.o.OnResetAll != nil && env.meta.Get().modifiedCount > 0
		}, func() {
			resetBtn := button.Button(kbText(c, "ResetModified"), button.Options{
				Icon: icons.RotateCcw,
				Style: button.Style{
					Variant: button.Quiet,
				},
			}).Disabled(env.effDisabled.Get)
			bindResetAll(resetBtn, env, st, &resetFocus)
		})

		button.CopyButton(
			kbText(c, "CopyJSON"),
			jsonTextMemo,
			button.CopyButtonOptions{
				Style: button.Style{
					Variant: button.Neutral,
				},
			},
		).Disabled(env.effDisabled.Get)

		closeBtn := button.Button(kbText(c, "DialogClose"), button.Options{
			Style: button.Style{
				Variant: button.Neutral,
			},
		}).Disabled(env.effDisabled.Get)
		resetFocus.Bind(closeBtn)
		closeBtn.AutoFocus()
		bindButtonClick(closeBtn, env, nil, func() {
			st.SetJSONOpen(false)
		})
	}, st.JSONScroll())
}

func panelConflict(policy *shortcutcore.Panel[ui.Element], items []shortcut.Conflict) *shortcut.Conflict {
	if len(items) == 0 {
		policy.First = shortcutcore.Conflict{}
		return nil
	}
	first := items[0]
	policy.First = shortcutcore.Conflict{ID: first.ID, Scope: first.Scope, Label: first.Label}
	return conflictBanner(items)
}

// Include every affected binding in the displayed conflict. The recorder
// compares the identity again on release, including changes to hidden IDs.
func conflictBanner(items []shortcut.Conflict) *shortcut.Conflict {
	if len(items) == 0 {
		return nil
	}
	if len(items) == 1 {
		it := items[0]
		// Escape the aggregate prefix so a literal ID can never identify a list.
		id := it.ID
		if strings.HasPrefix(id, "[") {
			id = "[" + id
		}
		return &shortcut.Conflict{ID: id, Label: it.Label, Scope: it.Scope}
	}
	var id strings.Builder
	id.WriteByte('[')
	labels := make([]shortcutcore.Conflict, len(items))
	for i, it := range items {
		id.WriteString(strconv.Quote(it.ID))
		id.WriteString(strconv.Quote(it.Scope))
		id.WriteString(strconv.Quote(it.Label))
		labels[i] = shortcutcore.Conflict{ID: it.ID, Scope: it.Scope, Label: it.Label}
	}
	id.WriteByte(']')
	return &shortcut.Conflict{ID: id.String(), Label: strconv.Itoa(len(items)) + " · " + shortcutcore.JoinConflictLabels(labels)}
}
