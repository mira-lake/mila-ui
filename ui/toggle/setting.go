package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SwitchRowOptions adds wrapping caller-owned text to the same native switch.
// The whole row is one input target and one Tab stop. Icon is optional leading
// decoration for scanning a settings list and never becomes another input or
// focus stop. Card adds a shared border and selected surface; Error is associated
// with the switch and implies Invalid. Optional *Func fields override their
// static counterparts reactively when non-nil.
type SwitchRowOptions struct {
	Switch          SwitchOptions
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	Title           string
	TitleFunc       func() string
	Description     string
	DescriptionFunc func() string
	Error           string
	ErrorFunc       func() string
	Card            bool
	CardFunc        func() bool
}

// SwitchRow places descriptive text at the start and the switch at the end.
// Description and error share the title's visible content edge, including in
// cards. The keyboard focus ring stays on the switch track rather than wrapping
// the entire row.
func SwitchRow(on ui.Reader[bool], o SwitchRowOptions) ui.Element {
	root, _ := switchRow(on, o, nil, nil)
	return root
}

func switchRow(
	on ui.Reader[bool],
	o SwitchRowOptions,
	retainText func() bool,
	cardBorderOverride func(*theme.Tokens) s.Color,
) (ui.Element, ui.Element) {
	readTitle, titleDyn := readers.Option(o.Title, o.TitleFunc)
	readDesc, _ := readers.Option(o.Description, o.DescriptionFunc)
	readErr, _ := readers.Option(o.Error, o.ErrorFunc)
	readIcon, _ := readers.Option(o.Icon, o.IconFunc)
	readCard, _ := readers.Option(o.Card, o.CardFunc)
	readSwitchInvalid, _ := readers.Option(o.Switch.Invalid, o.Switch.InvalidFunc)

	readInvalid := func() bool {
		return readSwitchInvalid() || readErr() != ""
	}
	readRetain := func() bool {
		if retainText != nil {
			return retainText()
		}
		return false
	}

	core := buildSwitchCore(on, o.Switch, false, false, readTitle, readInvalid, true)
	e := core.el
	e.FocusRing(false)
	e.Style(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.MinHeight(36),
		s.Gap(theme.SpaceSection),
		s.Align(s.Start),
		s.Dynamic(func() s.Attr {
			tok := core.tokens.Get()
			if !readCard() {
				return s.Of(
					s.Padding(0),
					s.Radius(theme.RadiusPill),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Background(s.Transparent),
				)
			}
			unavailable := core.effectiveDisabled.Get() && !readRetain()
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
			return s.Of(
				s.Padding(theme.SpaceControl),
				s.Radius(tok.Radius.Control),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(border),
				s.Background(bg),
			)
		}),
	)

	textDimmed := ui.NewMemo(func() bool {
		return core.effectiveDisabled.Get() && !readRetain()
	})
	hasIcon := ui.NewMemo(func() bool { return readIcon() != nil })
	hasDesc := ui.NewMemo(func() bool { return readDesc() != "" })
	hasErr := ui.NewMemo(func() bool { return readErr() != "" })

	e.Children(func() {
		ui.Row().Style(
			s.MinWidth(0),
			s.Grow(1),
			s.Gap(theme.SpaceControl),
			s.Align(s.Start),
		).Children(func() {
			ui.Show(hasIcon, func() {
				ui.Box().Style(
					s.Height(36),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
				).Children(func() {
					ui.DynamicOn(readIcon, func(g *ui.SVG) {
						if g == nil {
							return
						}
						ui.Icon(g).Style(
							s.Width(theme.IconLarge),
							s.Height(theme.IconLarge),
							s.Dynamic(func() s.Attr {
								tok := core.tokens.Get()
								ink := tok.Text.Muted
								if textDimmed.Get() {
									ink = tok.Disabled.Text
								}
								return s.TextColor(ink)
							}),
						).AccessHidden(true)
					})
				})
			})

			ui.Column().Style(
				s.MinWidth(0),
				s.Grow(1),
				s.PaddingY(7),
				s.Gap(theme.SpaceMicro),
			).Children(func() {
				titleStyle := s.Dynamic(func() s.Attr {
					tok := core.tokens.Get()
					ink := tok.Text.Primary
					if textDimmed.Get() {
						ink = tok.Disabled.Text
					}
					return s.Of(
						s.FontSize(tok.Typography.Body),
						s.FontWeight(500),
						s.LineHeight(1.5),
						s.TextColor(ink),
					)
				})
				var titleEl ui.Element
				if titleDyn {
					titleEl = ui.Text(readTitle).Style(titleStyle)
				} else {
					titleEl = ui.Text(o.Title).Style(titleStyle)
				}
				e.LabelledBy(titleEl)

				help := ui.Text(readDesc).Style(
					s.Dynamic(func() s.Attr {
						tok := core.tokens.Get()
						ink := tok.Text.Muted
						if textDimmed.Get() {
							ink = tok.Disabled.Text
						}
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.LineHeight(1.6),
							s.TextColor(ink),
						)
					}),
				).Hidden(func() bool { return !hasDesc.Get() })
				e.DescribedBy(help)

				errEl := ui.Text(readErr).Style(
					s.Dynamic(func() s.Attr {
						tok := core.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.LineHeight(1.6),
							s.TextColor(tok.Status.Danger.Text),
						)
					}),
				).Hidden(func() bool { return !hasErr.Get() })
				e.ErrorMessage(errEl)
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

	return core.root, e
}

// AutoSaveSwitchOptions supplies host callbacks for a PreferenceField[bool].
// OnSave runs only after an explicit toggle or retry; the host performs
// persistence and delivers the detached original request to field.Receive.
// OnCheck reconciles that same unknown request; it must not replay the write.
// Supply FieldFunc (reading a host revision signal) to push external field
// mutations such as Receive, Edit, or Close into the mounted switch.
type AutoSaveSwitchOptions struct {
	FieldFunc        func() *status.PreferenceField[bool]
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Card             bool
	CardFunc         func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnSave           func(status.PreferenceChange)
	OnSaveFunc       func() func(status.PreferenceChange)
	OnCheck          func(status.PreferenceRequest)
	OnCheckFunc      func() func(status.PreferenceRequest)
}

// AutoSaveSwitch composes SwitchRow with preference receipt ownership.
// Retain and initialize field once outside rendering, with its real owner/ID
// and Known state. Saving serializes input; failure retains the attempted value
// and permits retry. Unknown blocks new writes until the host reconciles. An
// unloaded or nil field is shown as unknown, never a fabricated Off switch.
// Close on disposal.
func AutoSaveSwitch(field *status.PreferenceField[bool], o AutoSaveSwitchOptions) ui.Element {
	c := ui.Current()
	readTitle, titleDyn := readers.Option(o.Title, o.TitleFunc)
	readDesc, _ := readers.Option(o.Description, o.DescriptionFunc)
	readCard, _ := readers.Option(o.Card, o.CardFunc)
	readDisOpt, _ := readers.Option(o.Disabled, o.DisabledFunc)
	readReduceOpt, _ := readers.Option(o.ReduceMotion, o.ReduceMotionFunc)
	readOnSave := readers.Replacement(o.OnSave, o.OnSaveFunc)
	readOnCheck := readers.Replacement(o.OnCheck, o.OnCheckFunc)

	localRev := ui.NewSignal(uint64(0)).OwnedWrite()
	bumpLocal := func() {
		localRev.Set(localRev.Peek() + 1)
	}

	var (
		readFieldRaw func() *status.PreferenceField[bool]
		fieldEvalGen uint64
	)
	if o.FieldFunc != nil {
		m := ui.NewMemoFunc(func() *status.PreferenceField[bool] {
			fieldEvalGen++
			return o.FieldFunc()
		}, nil)
		readFieldRaw = m.Get
	} else {
		readFieldRaw = func() *status.PreferenceField[bool] { return field }
	}
	readField := func() *status.PreferenceField[bool] {
		_ = localRev.Get()
		return readFieldRaw()
	}
	peekField := func() *status.PreferenceField[bool] {
		return ui.Untrack(readFieldRaw)
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleGroup)
	if titleDyn {
		root.Label(readTitle)
	} else if o.Title != "" {
		root.Label(o.Title)
	}
	rootProbe := paintutil.ObserveHost(root)
	tokens := rootProbe.Tokens()

	// Maintain one per-field *ui.Signal[bool] so swapping FieldFunc rotates
	// Switch's ValueFunc identity and retires any in-flight press or drag.
	boundSigOut := ui.NewSignal[ui.Reader[bool]](nil).OwnedWrite()
	var (
		boundField   *status.PreferenceField[bool]
		boundSig     *ui.Signal[bool]
		lastRawField = ui.Untrack(readFieldRaw)
		fieldSwapGen uint64
	)
	syncFieldSig := func(f *status.PreferenceField[bool]) {
		if f != lastRawField {
			lastRawField = f
			fieldSwapGen++
		}
		if f == nil || !f.Known {
			boundField = nil
			boundSig = nil
			if boundSigOut.Peek() != nil {
				boundSigOut.Set(nil)
			}
			return
		}
		if f != boundField || boundSig == nil {
			boundField = f
			boundSig = ui.NewSignal(f.Value).OwnedWrite()
			boundSigOut.Set(boundSig)
			return
		}
		if boundSig.Peek() != f.Value {
			boundSig.Set(f.Value)
		}
	}
	syncFieldSig(ui.Untrack(readField))
	ui.Watch(func() [2]any {
		f := readField()
		if f == nil {
			return [2]any{nil, [2]bool{}}
		}
		return [2]any{f, [2]bool{f.Known, f.Value}}
	}, func(_ [2]any, _ [2]any) {
		syncFieldSig(ui.Untrack(readField))
	})

	fieldKnown := ui.NewMemo(func() bool {
		f := readField()
		return f != nil && f.Known
	})
	fieldNotKnown := ui.NewMemo(func() bool {
		return !fieldKnown.Get()
	})

	isDisabled := func(f *status.PreferenceField[bool]) bool {
		return readDisOpt() || f == nil || f.ReadOnly || f.Closed() || readOnSave() == nil
	}
	peekDisabled := func(f *status.PreferenceField[bool]) bool {
		return ui.Untrack(readDisOpt) || f == nil || f.ReadOnly || f.Closed() || ui.Untrack(readOnSave) == nil
	}

	type fieldGestureSnap struct {
		field   *status.PreferenceField[bool]
		ref     status.PreferenceRef
		id      string
		version uint64
		value   bool
		state   status.SaveState
		detail  string
		pending status.PreferenceRequest
		swapGen uint64
		evalGen uint64
	}
	captureFieldSnap := func(f *status.PreferenceField[bool]) fieldGestureSnap {
		if f == nil {
			return fieldGestureSnap{swapGen: fieldSwapGen, evalGen: fieldEvalGen}
		}
		return fieldGestureSnap{
			field:   f,
			ref:     f.Ref,
			id:      f.ID,
			version: f.Version,
			value:   f.Value,
			state:   f.State,
			detail:  f.Detail,
			pending: f.PendingRequest(),
			swapGen: fieldSwapGen,
			evalGen: fieldEvalGen,
		}
	}

	send := func(expected *status.PreferenceField[bool], requireRetryState bool) {
		f := peekField()
		onSave := ui.Untrack(readOnSave)
		if expected != nil && f != expected {
			return
		}
		if rootProbe.IsDisabledSync() || peekDisabled(f) || onSave == nil || !f.Known || f.State == status.Saving || f.State == status.SaveUnknown {
			return
		}
		if requireRetryState && f.State != status.SaveFailed && f.State != status.Unsaved {
			return
		}
		// A new request must not display a prior attempt's error or success detail.
		f.Detail = ""
		change := f.Begin("save")
		bumpLocal()
		onSave(change)
		bumpLocal()
	}

	root.Children(func() {
		ui.Show(fieldNotKnown, func() {
			if titleDyn {
				ui.Text(readTitle).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Primary))
				}))
			} else {
				ui.Text(o.Title).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(500), s.TextColor(tok.Text.Primary))
				}))
			}
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "switchNotLoaded", nil)
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			})).Role(ui.RoleStatus)
		})

		ui.Show(fieldKnown, func() {
			isUnknown := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && f.State == status.SaveUnknown
			})
			isSaving := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && f.State == status.Saving
			})
			isFailed := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && f.State == status.SaveFailed
			})
			rowDisabled := ui.NewMemo(func() bool {
				f := readField()
				return isDisabled(f) || (f != nil && f.State == status.SaveUnknown)
			})
			retainText := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && f.State == status.SaveUnknown && !isDisabled(f) && !rootProbe.Get()
			})

			rowRoot, rowSwitch := switchRow(
				nil,
				SwitchRowOptions{
					TitleFunc:       readTitle,
					DescriptionFunc: readDesc,
					CardFunc:        readCard,
					Switch: SwitchOptions{
						ValueFunc:        boundSigOut.Get,
						DisabledFunc:     rowDisabled.Get,
						BusyFunc:         isSaving.Get,
						InvalidFunc:      isFailed.Get,
						ReduceMotionFunc: readReduceOpt,
					},
				},
				retainText.Get,
				func(tok *theme.Tokens) s.Color {
					if isUnknown.Get() && readCard() {
						return tok.Status.Warning.Mark
					}
					return s.Color{}
				},
			)
			rowRoot.OnChange(func() {
				f := peekField()
				if rootProbe.IsDisabledSync() || peekDisabled(f) || f.State == status.Saving || f.State == status.SaveUnknown {
					return
				}
				if boundSig == nil || boundField != f {
					return
				}
				f.Edit(boundSig.Peek())
				bumpLocal()
				send(f, false)
			})

			readState := func() status.SaveState {
				f := readField()
				if f == nil {
					return status.Unchanged
				}
				return f.State
			}
			readDetail := func() string {
				f := readField()
				if f == nil {
					return ""
				}
				return f.ReceiptDetailIn(c)
			}
			showFeedback := ui.NewMemo(func() bool {
				return readState() != status.Unchanged || readDetail() != ""
			})
			fbWrap := ui.Box().Hidden(func() bool { return !showFeedback.Get() })
			fbWrap.Children(func() {
				status.SaveFeedback(readState, readDetail)
			})
			rowSwitch.DescribedBy(fbWrap)

			showRetry := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && (f.State == status.SaveFailed || f.State == status.Unsaved)
			})
			ui.Show(showRetry, func() {
				retryDis := ui.NewMemo(func() bool {
					return isDisabled(readField())
				})
				retryBtn := button.Button(
					func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "switchRetry", nil) },
					button.Options{
						Style: button.Style{
							Size:             button.Small,
							DisabledFunc:     retryDis.Get,
							ReduceMotionFunc: readReduceOpt,
						},
					},
				).Style(s.AlignSelf(s.Start))
				var (
					retryPrim        bool
					retryBlocked     bool
					retryPressSnap   fieldGestureSnap
					retryCommitSnap  fieldGestureSnap
					retryFromPointer bool
				)
				retryBtn.OnKey(func(ui.KeyEvent) bool {
					retryBlocked = false
					retryFromPointer = false
					retryCommitSnap = fieldGestureSnap{}
					return false
				})
				retryBtn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							f := peekField()
							if rootProbe.IsDisabledSync() || peekDisabled(f) || f == nil || !f.Known || (f.State != status.SaveFailed && f.State != status.Unsaved) {
								retryPrim = false
								retryPressSnap = fieldGestureSnap{}
								return
							}
							retryPrim = true
							retryBlocked = false
							retryPressSnap = captureFieldSnap(f)
						} else {
							retryPrim = false
							retryPressSnap = fieldGestureSnap{}
						}
					case ui.PointerRelease:
						if ev.Button == 0 {
							f := peekField()
							curSnap := captureFieldSnap(f)
							ok := retryPrim &&
								retryPressSnap.field != nil &&
								curSnap == retryPressSnap &&
								!rootProbe.IsDisabledSync() &&
								!peekDisabled(f) &&
								f.Known &&
								(f.State == status.SaveFailed || f.State == status.Unsaved)
							if ok {
								retryFromPointer = true
								retryCommitSnap = retryPressSnap
							} else {
								retryFromPointer = false
								retryCommitSnap = fieldGestureSnap{}
								retryBlocked = true
								c.Post(func() { retryBlocked = false })
							}
							retryPrim = false
							retryPressSnap = fieldGestureSnap{}
						}
					case ui.PointerCancel:
						retryPrim = false
						retryBlocked = false
						retryFromPointer = false
						retryPressSnap = fieldGestureSnap{}
						retryCommitSnap = fieldGestureSnap{}
					}
				})
				retryBtn.OnClick(func() {
					if retryBlocked {
						retryBlocked = false
						return
					}
					if retryFromPointer {
						retryFromPointer = false
						f := peekField()
						expSnap := retryCommitSnap
						retryCommitSnap = fieldGestureSnap{}
						if expSnap.field == nil || captureFieldSnap(f) != expSnap {
							return
						}
						send(expSnap.field, true)
						return
					}
					send(nil, true)
				})
			})

			showCheck := ui.NewMemo(func() bool {
				f := readField()
				return f != nil && f.State == status.SaveUnknown && readOnCheck() != nil
			})
			ui.Show(showCheck, func() {
				checkDis := ui.NewMemo(func() bool {
					f := readField()
					return readDisOpt() || f == nil || f.Closed()
				})
				checkBtn := button.Button(
					func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "switchCheck", nil) },
					button.Options{
						Style: button.Style{
							Size:             button.Small,
							DisabledFunc:     checkDis.Get,
							ReduceMotionFunc: readReduceOpt,
						},
					},
				).Style(s.AlignSelf(s.Start))
				var (
					checkPrim        bool
					checkBlocked     bool
					checkPressSnap   fieldGestureSnap
					checkCommitSnap  fieldGestureSnap
					checkFromPointer bool
				)
				checkBtn.OnKey(func(ui.KeyEvent) bool {
					checkBlocked = false
					checkFromPointer = false
					checkCommitSnap = fieldGestureSnap{}
					return false
				})
				checkBtn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 {
							f := peekField()
							if rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || f == nil || f.Closed() || f.State != status.SaveUnknown || ui.Untrack(readOnCheck) == nil {
								checkPrim = false
								checkPressSnap = fieldGestureSnap{}
								return
							}
							checkPrim = true
							checkBlocked = false
							checkPressSnap = captureFieldSnap(f)
						} else {
							checkPrim = false
							checkPressSnap = fieldGestureSnap{}
						}
					case ui.PointerRelease:
						if ev.Button == 0 {
							f := peekField()
							curSnap := captureFieldSnap(f)
							ok := checkPrim &&
								checkPressSnap.field != nil &&
								curSnap == checkPressSnap &&
								!rootProbe.IsDisabledSync() &&
								!ui.Untrack(readDisOpt) &&
								!f.Closed() &&
								f.State == status.SaveUnknown
							if ok {
								checkFromPointer = true
								checkCommitSnap = checkPressSnap
							} else {
								checkFromPointer = false
								checkCommitSnap = fieldGestureSnap{}
								checkBlocked = true
								c.Post(func() { checkBlocked = false })
							}
							checkPrim = false
							checkPressSnap = fieldGestureSnap{}
						}
					case ui.PointerCancel:
						checkPrim = false
						checkBlocked = false
						checkFromPointer = false
						checkPressSnap = fieldGestureSnap{}
						checkCommitSnap = fieldGestureSnap{}
					}
				})
				checkBtn.OnClick(func() {
					if checkBlocked {
						checkBlocked = false
						return
					}
					f := peekField()
					if checkFromPointer {
						checkFromPointer = false
						expSnap := checkCommitSnap
						checkCommitSnap = fieldGestureSnap{}
						if expSnap.field == nil || captureFieldSnap(f) != expSnap {
							return
						}
					}
					onCheck := ui.Untrack(readOnCheck)
					if rootProbe.IsDisabledSync() || ui.Untrack(readDisOpt) || f == nil || f.Closed() || f.State != status.SaveUnknown || onCheck == nil {
						return
					}
					onCheck(f.PendingRequest())
					bumpLocal()
				})
			})
		})
	})

	return root
}
