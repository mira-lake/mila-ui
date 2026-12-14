package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SwitchRowOptions adds wrapping caller-owned text to the same native switch.
// The whole row is one input target and one Tab stop. Icon is optional leading
// decoration for scanning a settings list and never becomes another input or
// focus stop. Card adds a shared border and selected surface; Error is associated
// with the switch and implies Invalid.
type SwitchRowOptions struct {
	Switch      SwitchOptions
	Icon        func() *ui.SVG
	Title       prop.Text
	Description prop.Text
	Error       prop.Text
	Card        bool
}

// SwitchRow places descriptive text at the start and the switch at the end.
// Description and error share the title's visible content edge, including in
// cards. The keyboard focus ring stays on the switch track rather than wrapping
// the entire row.
func SwitchRow(on *ui.Signal[bool], o SwitchRowOptions) ui.Element {
	return switchRow(on, o, nil, nil, nil)
}

func switchRow(
	on *ui.Signal[bool],
	o SwitchRowOptions,
	retainText func() bool,
	dimTextOverride func() bool,
	cardBorderOverride func(*theme.Tokens) s.Color,
) ui.Element {
	var readInvalid prop.Bool
	if o.Switch.Invalid != nil || o.Error != nil {
		readInvalid = func() bool {
			return prop.ReadBool(o.Switch.Invalid) || prop.ReadText(o.Error) != ""
		}
	}
	readRetain := func() bool {
		return retainText != nil && retainText()
	}

	core := buildSwitchCore(on, o.Switch, false, false, o.Title, readInvalid)
	e := core.el
	e.FocusRing(false)
	e.Style(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.MinHeight(36),
		s.Gap(theme.SpaceSection),
		s.Align(s.Start),
	)
	textDimmed := ui.NewMemo(func() bool {
		if dimTextOverride != nil {
			return dimTextOverride()
		}
		return core.effectiveDisabled.Get() && !readRetain()
	})
	if o.Card {
		e.Style(s.Dynamic(func() s.Attr {
			tok := core.tokens.Get()
			retain := readRetain()
			unavailable := textDimmed.Get()
			bg := s.Transparent
			border := tok.Border.Control
			if unavailable {
				bg = tok.Disabled.Surface
				border = tok.Disabled.Border
			} else if core.readOn() {
				bg = tok.Surface.Base
			}
			if cardBorderOverride != nil {
				if ov := cardBorderOverride(tok); ov.A != 0 {
					border = ov
				}
			}
			base := s.Of(
				s.Padding(theme.SpaceControl),
				s.Radius(tok.Radius.Control),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(border),
				s.Background(bg),
			)
			if retain {
				return base
			}
			return s.Of(
				base,
				s.Disabled(s.Background(tok.Disabled.Surface), s.BorderColor(tok.Disabled.Border)),
			)
		}))
	} else {
		e.Style(
			s.Padding(0),
			s.Radius(theme.RadiusPill),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
			s.Background(s.Transparent),
		)
	}

	e.Children(func() {
		ui.Row().Style(
			s.MinWidth(0),
			s.Grow(1),
			s.Gap(theme.SpaceControl),
			s.Align(s.Start),
		).Children(func() {
			if o.Icon != nil {
				ui.Show(func() bool { return o.Icon() != nil }, func() {
					ui.Box().Style(
						s.Height(36),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
					).Children(func() {
						ui.DynamicOn(o.Icon, func(g *ui.SVG) {
							if g == nil {
								return
							}
							ui.Icon(g).Style(
								s.Width(theme.IconLarge),
								s.Height(theme.IconLarge),
								s.Dynamic(func() s.Attr {
									tok := core.tokens.Get()
									if readRetain() {
										return s.TextColor(tok.Text.Muted)
									}
									if textDimmed.Get() {
										return s.TextColor(tok.Disabled.Text)
									}
									return s.Of(s.TextColor(tok.Text.Muted), s.Disabled(s.TextColor(tok.Disabled.Text)))
								}),
							).AccessHidden(true)
						})
					})
				})
			}

			ui.Column().Style(
				s.MinWidth(0),
				s.Grow(1),
				s.PaddingY(7),
				s.Gap(theme.SpaceMicro),
			).Children(func() {
				titleEl := mount.Text(o.Title,
					paintutil.BodySize(core.tokens),
					s.FontWeight(500),
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := core.tokens.Get()
						if readRetain() {
							return s.TextColor(tok.Text.Primary)
						}
						if textDimmed.Get() {
							return s.TextColor(tok.Disabled.Text)
						}
						return s.Of(s.TextColor(tok.Text.Primary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}),
				)
				e.LabelledBy(titleEl)

				if o.Description != nil {
					hasDesc := ui.NewMemo(func() bool { return o.Description() != "" })
					help := ui.Text(o.Description).Style(
						paintutil.CaptionSize(core.tokens),
						s.LineHeight(1.6),
						s.Dynamic(func() s.Attr {
							tok := core.tokens.Get()
							if readRetain() {
								return s.TextColor(tok.Text.Muted)
							}
							if textDimmed.Get() {
								return s.TextColor(tok.Disabled.Text)
							}
							return s.Of(s.TextColor(tok.Text.Muted), s.Disabled(s.TextColor(tok.Disabled.Text)))
						}),
					).Hidden(func() bool { return !hasDesc.Get() })
					e.DescribedBy(help)
				}

				if o.Error != nil {
					hasErr := ui.NewMemo(func() bool { return o.Error() != "" })
					errEl := ui.Text(o.Error).Style(
						paintutil.DangerCaption(core.tokens),
						s.LineHeight(1.6),
					).Hidden(func() bool { return !hasErr.Get() })
					e.ErrorMessage(errEl)
				}
			})
		})

		ui.Box().Style(
			s.Height(36),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			mountSwitchFace(core, true)
		})
	})

	return e
}

// AutoSaveSwitchOptions supplies host callbacks for a PreferenceField[bool].
// OnSave runs only after an explicit toggle or retry; the host performs
// persistence and delivers the detached original request to field.Receive.
// OnCheck reconciles that same unknown request; it must not replay the write.
// Direct mutations to exported fields on PreferenceField (such as Known,
// ReadOnly, State, or Detail) become visible reactively after calling
// field.Refresh().
//
// Chain .Disabled(...) directly on the returned Element or an ancestor to
// disable the autosave switch, and wrap in theme.WithReducedMotion for scoped
// reduced motion.
type AutoSaveSwitchOptions struct {
	Title       prop.Text
	Description prop.Text
	Card        bool
	OnSave      func(status.PreferenceChange)
	OnCheck     func(status.PreferenceRequest)
}

// AutoSaveSwitch composes SwitchRow with preference receipt ownership.
// Retain and initialize field once outside rendering, with its real owner/ID
// and Known state. Saving serializes input; failure retains the attempted value
// and permits retry. Unknown blocks new writes until the host reconciles. An
// unloaded or nil field is shown as unknown, never a fabricated Off switch.
// Close on disposal.
func AutoSaveSwitch(field *status.PreferenceField[bool], o AutoSaveSwitchOptions) ui.Element {
	c := ui.Current()
	alive := true

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleGroup)
	mount.BindLabel(root, o.Title)

	tokens := paintutil.ObserveTheme(root)
	if field == nil {
		root.Children(func() {
			mount.Text(o.Title, paintutil.PrimaryBody(tokens), s.FontWeight(500))
			ui.Text(i18n.Live(c, "switchNotLoaded")).Style(paintutil.Caption(tokens)).Role(ui.RoleStatus)
		})
		return root
	}

	rootDisabled := paintutil.EffectiveDisabled(root)
	rootSentinel := paintutil.DisabledProbe(root)
	ui.OnCleanup(func() {
		alive = false
		rootSentinel = ui.Element{}
	})
	isRootDisabledSync := func() bool {
		ui.Flush()
		return paintutil.DisabledNow(root, rootSentinel)
	}

	fieldKnown := ui.NewMemo(func() bool {
		_ = field.Revision()
		return field.Known
	})

	fieldLocked := func() bool {
		return field.ReadOnly || field.Closed() || o.OnSave == nil
	}

	send := func(requireRetryState bool) {
		if !alive || isRootDisabledSync() || fieldLocked() || o.OnSave == nil || !field.Known ||
			field.State == status.Saving || field.State == status.SaveUnknown {
			return
		}
		if requireRetryState && field.State != status.SaveFailed && field.State != status.Unsaved {
			return
		}
		// A new request must not display a prior attempt's error or success detail.
		field.Detail = ""
		change := field.Begin("save")
		o.OnSave(change)
		field.Refresh()
	}

	bindRecoveryAction := func(
		btn ui.Element,
		eligible func() bool,
		action func(),
	) {
		blocked := mount.GuardTargetRelease(btn, nil, func() func() bool {
			okAtPress := alive && !isRootDisabledSync() && eligible()
			ver := field.Version
			req := field.PendingRequest()
			st := field.State
			return func() bool {
				return okAtPress &&
					field.Version == ver &&
					field.PendingRequest() == req &&
					field.State == st
			}
		})
		btn.OnClick(func() {
			if blocked() || !alive || isRootDisabledSync() || !eligible() {
				return
			}
			action()
		})
	}

	root.Children(func() {
		ui.Show(func() bool { return !fieldKnown.Get() }, func() {
			mount.Text(o.Title, paintutil.PrimaryBody(tokens), s.FontWeight(500))
			ui.Text(i18n.Live(c, "switchNotLoaded")).Style(paintutil.Caption(tokens)).Role(ui.RoleStatus)
		})

		ui.Show(fieldKnown, func() {
			boundSig := ui.NewSignal(field.Value).OwnedWrite()
			readers.WatchUint64(func() uint64 {
				return field.Revision()
			}, func(_, _ uint64) {
				if boundSig.Peek() != field.Value {
					boundSig.Set(field.Value)
				}
			})

			isUnknown := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.SaveUnknown
			})
			isSaving := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.Saving
			})
			isFailed := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.SaveFailed
			})
			rowDisabled := ui.NewMemo(func() bool {
				_ = field.Revision()
				return fieldLocked() || field.State == status.SaveUnknown
			})
			retainText := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.SaveUnknown && !fieldLocked() && !rootDisabled.Get()
			})
			dimText := ui.NewMemo(func() bool {
				_ = field.Revision()
				return fieldLocked() || rootDisabled.Get()
			})

			rowSwitch := switchRow(
				boundSig,
				SwitchRowOptions{
					Title:       o.Title,
					Description: o.Description,
					Card:        o.Card,
					Switch: SwitchOptions{
						Busy:    isSaving.Get,
						Invalid: isFailed.Get,
					},
				},
				retainText.Get,
				dimText.Get,
				func(tok *theme.Tokens) s.Color {
					if isUnknown.Get() && o.Card {
						return tok.Status.Warning.Mark
					}
					return s.Color{}
				},
			)
			rowSwitch.Disabled(rowDisabled.Get)
			rowSwitch.OnChange(func() {
				if !alive || isRootDisabledSync() || fieldLocked() ||
					field.State == status.Saving || field.State == status.SaveUnknown {
					return
				}
				field.Edit(boundSig.Peek())
				send(false)
			})

			readState := func() status.SaveState {
				_ = field.Revision()
				return field.State
			}
			readDetail := func() string {
				_ = field.Revision()
				return field.ReceiptDetailIn(c)
			}
			showFeedback := ui.NewMemo(func() bool {
				return readState() != status.Unchanged || readDetail() != ""
			})
			fbWrap := ui.Box().Hidden(func() bool { return !showFeedback.Get() })
			fbWrap.Children(func() {
				status.SaveFeedback(readState, readDetail)
			})
			rowSwitch.DescribedBy(fbWrap)

			ui.Show(func() bool {
				_ = field.Revision()
				return field.State == status.SaveFailed || field.State == status.Unsaved
			}, func() {
				retryDis := ui.NewMemo(func() bool {
					_ = field.Revision()
					return fieldLocked()
				})
				retryBtn := button.Button(
					i18n.Live(c, "switchRetry"),
					button.Options{Style: button.Style{Size: button.Small}},
				).Disabled(retryDis.Get).Style(s.AlignSelf(s.Start))
				bindRecoveryAction(retryBtn, func() bool {
					return !fieldLocked() && field.Known && (field.State == status.SaveFailed || field.State == status.Unsaved)
				}, func() {
					send(true)
				})
			})

			if o.OnCheck != nil {
				ui.Show(func() bool {
					_ = field.Revision()
					return field.State == status.SaveUnknown
				}, func() {
					checkDis := ui.NewMemo(func() bool {
						_ = field.Revision()
						return field.Closed()
					})
					checkBtn := button.Button(
						i18n.Live(c, "switchCheck"),
						button.Options{Style: button.Style{Size: button.Small}},
					).Disabled(checkDis.Get).Style(s.AlignSelf(s.Start))
					bindRecoveryAction(checkBtn, func() bool {
						return !field.Closed() && field.State == status.SaveUnknown
					}, func() {
						o.OnCheck(field.PendingRequest())
						field.Refresh()
					})
				})
			}
		})
	})

	return root
}
