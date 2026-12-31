package settings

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
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// AutoSaveSwitchOptions supplies host callbacks for a [PreferenceField][bool].
// OnSave runs only after an explicit toggle or retry; the host performs
// persistence and delivers the detached original request to field.Receive.
// OnCheck reconciles an unknown result without replaying the write.
// Direct mutations to exported fields on [PreferenceField] (such as Known,
// ReadOnly, State, or Detail) become visible reactively after calling
// field.Refresh().
//
// Chain .Disabled(...) directly on the returned Element or an ancestor to
// disable the autosave switch, and wrap in theme.WithReducedMotion for scoped
// reduced motion.
type AutoSaveSwitchOptions struct {
	// Title supplies the primary localized label for the switch row and its group.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Card wraps the underlying toggle.SwitchRow in card framing when true.
	Card bool
	// OnSave handles explicit toggle or retry persistence requests; nil locks editing.
	OnSave func(PreferenceChange)
	// OnCheck asks the host to check persisted state. For a pending request,
	// pass the result and the original token to field.Receive. A zero token
	// means there is no pending request, as when the host set SaveUnknown
	// without calling Begin. In that case set the result on the field
	// directly and call field.Refresh().
	OnCheck func(PreferenceRequest)
}

// AutoSaveSwitch composes toggle.SwitchRow with preference receipt ownership.
// Retain and initialize field once outside rendering, with its real owner/ID
// and Known state. Saving serializes input; failure retains the attempted value
// and permits retry. Unknown blocks new writes until the host reconciles. An
// unloaded or nil field is shown as unknown, never a fabricated Off switch.
// Close on disposal.
func AutoSaveSwitch(field *PreferenceField[bool], o AutoSaveSwitchOptions) ui.Element {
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

	saving := func() bool {
		return field.State == status.Saving || (field.State != status.SaveUnknown && field.PendingRequest().Request != 0)
	}
	canEdit := func() bool {
		return field.Known && !fieldLocked() && !saving() && field.State != status.SaveUnknown
	}
	send := func() {
		// A new request must not display a prior attempt's error or success detail.
		field.Detail = ""
		change := field.Begin("save")
		if change.Request != 0 {
			o.OnSave(change)
		}
		field.Refresh()
	}

	bindRecoveryAction := func(
		btn ui.Element,
		eligible func() bool,
		action func(),
	) {
		blocked := mount.GuardTargetRelease(btn, func() func() bool {
			okAtPress := alive && !isRootDisabledSync() && eligible()
			ver, value := field.Version, field.Value
			req := field.PendingRequest()
			st := field.State
			return func() bool {
				return okAtPress &&
					field.Version == ver && field.Value == value &&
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

			isUnknown := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.SaveUnknown
			})
			isSaving := ui.NewMemo(func() bool {
				_ = field.Revision()
				return saving()
			})
			isFailed := ui.NewMemo(func() bool {
				_ = field.Revision()
				return field.State == status.SaveFailed
			})
			rowDisabled := ui.NewMemo(func() bool {
				_ = field.Revision()
				return fieldLocked()
			})

			// Hold the keyboard position without turning static feedback into
			// a focus target or introducing another Tab stop.
			anchor := ui.Box().Style(s.Position(s.Absolute), s.Size(0)).
				TabStop(false).FocusRing(false).AccessHidden(true)
			var retryBtn, checkBtn ui.Element
			showRetry := func() bool {
				_ = field.Revision()
				return !saving() && (field.State == status.SaveFailed || field.State == status.Unsaved)
			}
			rowSwitch := toggle.SwitchRow(
				boundSig,
				toggle.SwitchRowOptions{
					Title:       o.Title,
					Description: o.Description,
					Warning:     isUnknown.Get,
					Card:        o.Card,
					Switch: toggle.SwitchOptions{
						Busy:    isSaving.Get,
						Invalid: isFailed.Get,
						Locked:  isUnknown.Get,
					},
				},
			)
			rowSwitch.Disabled(rowDisabled.Get)
			readers.WatchUint64(field.Revision, func(_, _ uint64) {
				if boundSig.Peek() != field.Value {
					boundSig.Set(field.Value)
				}
				// Hand off before Show removes the focused recovery action.
				leaving := retryBtn.Focused() && !showRetry() || checkBtn.Focused() && !isUnknown.Peek()
				if !leaving && !anchor.Focused() {
					return
				}
				if canEdit() {
					rowSwitch.Focus(ui.FocusOptions{PreventScroll: true})
				} else if leaving {
					anchor.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
			rowSwitch.OnChange(func() {
				if !alive || isRootDisabledSync() || !canEdit() {
					if alive && boundSig.Peek() != field.Value {
						boundSig.Set(field.Value)
					}
					return
				}
				if rowSwitch.Focused() {
					anchor.Focus(ui.FocusOptions{PreventScroll: true})
				}
				field.Edit(boundSig.Peek())
				send()
			})

			readState := func() status.SaveState {
				_ = field.Revision()
				return field.State
			}
			detailSig := ui.NewSignal("")
			ui.Watch(func() string {
				_ = field.Revision()
				_ = i18n.ResolveLocaleIn(c)
				return field.ReceiptDetail()
			}, func(next, _ string) {
				detailSig.Set(next)
			})
			showFeedback := ui.NewMemo(func() bool {
				return readState() != status.Unchanged || detailSig.Get() != ""
			})
			fbWrap := ui.Box().Hidden(func() bool { return !showFeedback.Get() })
			fbWrap.Children(func() {
				status.SaveFeedback(readState, detailSig)
			})
			rowSwitch.DescribedBy(fbWrap)

			ui.Show(showRetry, func() {
				retryBtn = button.Button(
					i18n.Live(c, "switchRetry"),
					button.Options{Style: button.Style{Size: button.Small}},
				).Disabled(rowDisabled.Get).Style(s.AlignSelf(s.Start))
				bindRecoveryAction(retryBtn, func() bool {
					return canEdit() && (field.State == status.SaveFailed || field.State == status.Unsaved)
				}, send)
			})

			if o.OnCheck != nil {
				ui.Show(isUnknown, func() {
					checkDis := ui.NewMemo(func() bool {
						_ = field.Revision()
						return field.Closed()
					})
					checkBtn = button.Button(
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
