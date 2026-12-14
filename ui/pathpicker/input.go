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
// ValueFunc and StateFunc take precedence, including when they return nil.
// A missing source leaves the picker unmounted.
// A nil state without StateFunc returns an empty element.
func PathInput(value *ui.Signal[string], state *State, o InputOptions) ui.Element {
	if state == nil && o.StateFunc == nil || value == nil && o.ValueFunc == nil {
		return ui.Element{}
	}
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0))
	g := mountGate(root)
	key, current := trackOwner(func() owner {
		return owner{state: readers.Resolve(state, o.StateFunc), value: readers.Resolve(value, o.ValueFunc)}
	})
	root.Children(func() {
		mount.Keyed(key, func(id owner) {
			if id.value == nil || id.state == nil {
				return
			}
			h := bind(g, id, current, o)
			h.field()
		})
	})
	return root
}

func (h *binding) field() {
	c, state, value := h.c, h.state, h.value
	frame := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(func() float32 { return h.view.Get().size().Height() }), s.Align(s.Center)).Disabled(func() bool { return h.view.Get().Disabled }).DimDisabled(false)
	h.control(frame)
	frame.Children(func() {
		ui.DynamicOn(h.view.Get, func(v *view) {
			o, sess, tok := v.InputOptions, &v.sess, *v.tok
			// Leading semantic icon.
			leadIcon := icons.FolderOpen()
			leadColor := tok.Text.Muted
			if o.Disabled {
				leadColor = tok.Disabled.Icon
			} else if sess.target.WillCreate && value.Peek() != "" {
				leadIcon = icons.FolderPlus()
				leadColor = tok.Status.Info.Mark
			} else if sess.target.NotFound && value.Peek() != "" {
				leadIcon = icons.FolderX()
				leadColor = tok.Status.Warning.Mark
			} else if o.Mode == ModeFile {
				leadIcon = icons.File()
			}
			ui.Box().Style(s.PaddingStart(10), s.PaddingEnd(6), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
				ui.Icon(leadIcon).Style(s.Width(15), s.Height(15), s.TextColor(leadColor))
			})
		})
		h.mountEditor(false)
		ui.DynamicOn(h.view.Get, func(v *view) {
			o, sess, tok := v.InputOptions, &v.sess, *v.tok
			controlH, highContrast := v.size().Height(), v.high
			// Compact inline status indicator inside the field when creating or missing.
			if !o.Disabled && value.Peek() != "" {
				if sess.target.WillCreate {
					plusIcon := icons.Plus()
					infoMark := tok.Status.Info.Mark
					tag.Tag(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateConfirm", nil), tag.Options{
						Size:  tag.TagMicro,
						Icon:  func() *ui.SVG { return plusIcon },
						Color: func() s.Color { return infoMark },
					}).Style(s.Height(20), s.Padding(0, 6), s.MarginEnd(4), s.Gap(3), s.Background(neutralFace(tok, tok.Status.Info.Surface)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Status.Info.Border)).
						Tooltip(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerWillCreateHint", nil))
				} else if sess.target.NotFound {
					ui.Box().Style(s.Width(20), s.Height(20), s.MarginEnd(4), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).
						Tooltip(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNotFound", nil)).Children(func() {
						ui.Icon(icons.TriangleAlert()).Style(s.Width(13), s.Height(13), s.TextColor(tok.Status.Warning.Mark)).AccessHidden(true)
					})
				}
			}

			// Joined trailing browse button launching PathPickerDialog.
			if !o.HideBrowseButton {
				divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: controlH - 12, Decorative: true}).Style(s.Background(dividerColor(tok, highContrast)))

				browseLabel := i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerBrowse", nil)
				btn := button.Button(browseLabel, button.Options{Icon: icons.FolderOpen, Style: button.Style{
					Size: button.Compact, Variant: button.Quiet, IconOnly: o.Compact,
				}}).Disabled(o.Disabled).Tooltip(browseLabel).Style(s.Height(controlH - 2))
				o.host.click(btn, state.OpenDialog)
			}
		})
	})
	ui.Watch(func() bool {
		v := h.view.Get()
		return h.editor.Focused() && !v.Disabled && !v.ReadOnly && !h.browse.Get() && !(state.popupDismissed && state.dismissedText == state.inputText)
	}, func(open, _ bool) {
		state.popupOpen = open
		h.popup.Set(open)
		if !open {
			state.helpOpen = false
			h.help.Set(false)
		}
	})
	renderPathCompletionPopover(h, frame)
	h.attached()
}

func (h *binding) attached() {
	state := h.state
	ui.Show(h.browse, func() {
		v := h.view.Peek()
		draft := state.ensureDialogDraft(h.value.Peek(), v.sess.style)
		opts := h.opts.Options
		opts.TitleFunc = func() string {
			v := h.view.Get()
			if v.DialogTitle != "" {
				return v.DialogTitle
			}
			return v.Title
		}
		opts.OnCancel = func() {
			if h.allowed() {
				state.CloseDialog()
				if h.opts.OnCancel != nil {
					h.opts.OnCancel()
				}
			}
		}
		opts.OnConfirm = func(ev ConfirmEvent) {
			if !h.allowed() {
				return
			}
			state.showHidden = draft.showHidden
			state.currentDir = ev.Path
			if !ev.IsDir {
				if parent, ok := pathcore.Parent(ev.Path, draft.style); ok {
					state.currentDir = parent
				}
			}
			state.popupDismissed = true
			state.dismissedText = ev.Path
			state.CloseDialog()
			h.confirm(ev)
		}
		id := owner{state: draft, open: h.browse}
		current := func() owner {
			if h.current() != h.owner || !state.dialogOpen || h.value.Peek() != state.externalValue {
				return owner{}
			}
			return id
		}
		mountDialog(h.gate, id, current, DialogOptions{Options: opts})
	})
}
