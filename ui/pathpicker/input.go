package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PathInput renders a single-line form path input with an anchored
// completion popover and a joined trailing browse trigger that
// opens [PathPickerDialog].
//
// Bind value to a caller-owned *ui.Signal[string] and retain state on the window model.
// An edit writes its resolved path to value before notifying OnChange.
// A separator that completes a directory reports the completed path once.
// Mounting with an empty value leaves the form field untouched while keeping
// the default browse directory ready for completion or the modal dialog.
// Navigating inside the browse dialog operates on an isolated draft state so
// cancelling never mutates value; only explicit confirmation writes back.
// A nil value, nil state, or closed state returns an empty element.
func PathInput(value *ui.Signal[string], state *State, o InputOptions) ui.Element {
	if state == nil || state.closed || value == nil {
		return ui.Element{}
	}
	controlH := inputControlSize(o.Compact).Height()
	frame := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(controlH), s.Align(s.Center)).DimDisabled(false)
	g := mountGate(frame)
	h := bind(g, state, value, nil, nil, o)
	h.escape.Bind(frame)
	h.control(frame)
	h.mountField(frame, controlH)
	return frame
}

func (h *binding) mountField(frame ui.Element, controlH float32) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	frame.Children(func() {
		type fieldStatus struct {
			disabled, willCreate, offerCreate, notFound bool
		}
		var status fieldStatus
		statusVersion := readers.VersionMemo(func() bool {
			v := h.view.Get()
			next := fieldStatus{disabled: v.disabled}
			if !v.disabled {
				next.willCreate = v.sess.target.WillCreate
				next.offerCreate = v.sess.offerCreate
				next.notFound = !next.willCreate && v.pathMissing()
			}
			if next == status {
				return false
			}
			status = next
			return true
		})
		mount.KeyedUint64(statusVersion.Get, func(uint64) {
			v := status
			leadIcon := icons.FolderOpen()
			switch {
			case v.willCreate || v.offerCreate:
				leadIcon = icons.FolderPlus()
			case v.notFound:
				leadIcon = icons.FolderX()
			case h.opts.Mode == ModeFile:
				leadIcon = icons.File()
			}
			ui.Box().Style(s.PaddingStart(10), s.PaddingEnd(6), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
				ui.Icon(leadIcon).Style(s.Width(15), s.Height(15), s.TextColor(func() s.Color {
					tok := tokens.Get()
					switch {
					case v.disabled:
						return tok.Disabled.Icon
					case v.willCreate || v.offerCreate:
						return tok.Status.Info.Mark
					case v.notFound:
						return tok.Status.Warning.Mark
					default:
						return tok.Text.Muted
					}
				}))
			})
		})
		h.mountEditor(false)
		mount.KeyedUint64(statusVersion.Get, func(uint64) {
			v := status
			if v.willCreate {
				plusIcon := icons.Plus()
				tag.Tag(i18n.Live(c, "pathPickerCreateConfirm"), tag.Options{
					Size:  tag.Micro,
					Icon:  func() *ui.SVG { return plusIcon },
					Color: func() s.Color { return tokens.Get().Status.Info.Mark },
				}).Style(
					s.Height(20), s.Padding(0, 6), s.MarginEnd(4), s.Gap(3),
					s.Background(func() s.Color { tok := tokens.Get(); return tok.RestingSurface(tok.Status.Info.Surface) }),
					s.BorderWidth(theme.BorderWidthBase),
					s.BorderColor(func() s.Color { return tokens.Get().Status.Info.Border }),
				).Tooltip(i18n.Live(c, "pathPickerWillCreateHint"))
			} else if v.notFound {
				ui.Box().Style(s.Width(20), s.Height(20), s.MarginEnd(4), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).
					Tooltip(i18n.Live(c, "pathPickerNotFound")).Children(func() {
					ui.Icon(icons.TriangleAlert()).Style(
						s.Width(13), s.Height(13),
						s.TextColor(func() s.Color { return tokens.Get().Status.Warning.Mark }),
					).AccessHidden(true)
				})
			}
		})
		// The browse button keeps focus as the field changes between a known
		// directory, a new location and an invalid path.
		if !h.opts.HideBrowseButton {
			divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: controlH - 12, Decorative: true}).
				Style(s.Background(func() s.Color { return tokens.Get().Border.Separator }))

			browseLabel := i18n.Live(c, "pathPickerBrowse")
			browseDisabled := ui.NewMemo(func() bool {
				v := h.view.Get()
				return v.disabled || v.readOnly || !state.canActivate()
			})
			btn := button.Button(browseLabel, button.Options{Icon: icons.FolderOpen, Style: button.Style{
				Size: button.Compact, Variant: button.Quiet, IconOnly: h.opts.Compact,
			}}).Disabled(browseDisabled.Get).Tooltip(browseLabel).Style(s.Height(controlH - 2))
			h.click(btn, func() {
				if !readers.PeekBool(h.opts.ReadOnly) {
					state.OpenDialog()
				}
			})
		}
		renderPathCompletionPopover(h, frame)
		h.attached()
	})
	ui.Watch(func() bool {
		v := h.view.Get()
		return h.editor != nil && h.editor.Focused() && !v.disabled && !v.readOnly && !h.browse.Get() && !(state.popupDismissed && state.dismissedText == state.inputText)
	}, func(open, _ bool) {
		state.popupOpen = open
		h.popup.Set(open)
		if open {
			state.cache.ResetFavoriteOrder()
			state.changed()
		} else {
			state.helpOpen = false
			h.help.Set(false)
		}
	})
}

func (h *binding) attached() {
	state := h.state
	mount.KeyedUint64(h.browseGen.Get, func(gen uint64) {
		if gen == 0 {
			return
		}
		v := h.view.Peek()
		draft := state.ensureDialogDraft(v.sess.parts, v.sess.style, h.opts.OnLoadDirectory == nil)
		dlgOpen := ui.NewSignal(true)
		ui.Watch(func() bool {
			return h.browseGen.Get() == gen && !state.closed && !h.view.Get().readOnly
		}, func(want, _ bool) {
			if !want && dlgOpen.Peek() {
				dlgOpen.Set(false)
			}
		})
		opts := h.opts.Options
		opts.Title = func() string {
			if t := prop.ReadText(h.opts.DialogTitle); t != "" {
				return t
			}
			return prop.ReadText(h.opts.Title)
		}
		opts.OnCancel = func() {
			if h.allowed() && state.dialogGen == gen && state.dialogDraft == draft {
				state.CloseDialog()
				if h.opts.OnCancel != nil {
					h.opts.OnCancel()
				}
			}
		}
		opts.OnConfirm = func(ev ConfirmEvent) {
			if !h.editable() || state.dialogGen != gen || state.dialogDraft != draft {
				return
			}
			state.showHidden = draft.showHidden
			if !ev.IsDir {
				parent, ok := pathcore.Parent(ev.Path, draft.style)
				if !ok && !pathcore.IsAbsolute(ev.Path, draft.style) {
					parent = draft.currentDir
					if parent == "" {
						parent = "."
					}
				}
				state.currentDir = parent
				// A preloaded picker cannot fetch the confirmed file again.
				// Keep the matching draft snapshot when crossing directories.
				if h.opts.OnLoadDirectory == nil && parent != "" {
					state.seedDirectory(parent, draft.style, draft.snapshot())
				}
			} else {
				state.currentDir = ev.Path
				if h.opts.OnLoadDirectory == nil {
					seedDir := ""
					if parent, ok := pathcore.Parent(ev.Path, draft.style); ok {
						seedDir = parent
					} else if !pathcore.IsAbsolute(ev.Path, draft.style) {
						seedDir = "."
					}
					if seedDir != "" && draft.dir.Status == pathcore.LoadReady && pathcore.EqualPath(draft.dir.LoadedDir, seedDir, draft.style) {
						state.seedDirectory(seedDir, draft.style, draft.snapshot())
					}
				}
			}
			state.popupDismissed = true
			state.dismissedText = ev.Path
			state.CloseDialog()
			h.confirm(ev)
		}
		guard := func() bool {
			return h.alive && !state.closed && !readers.PeekBool(h.opts.ReadOnly) && state.dialogOpen && state.dialogGen == gen && state.dialogDraft == draft && h.value.Peek() == state.externalValue
		}
		mountPickerDialog(h.gate, draft, dlgOpen, guard, DialogOptions{Options: opts}, &h.escape, renderInputDialog)
	})
}
