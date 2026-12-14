package enveditor

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (e *editor) header() {
	ui.Row().Style(full, s.Wrap(true), s.Align(s.Center), s.Gap(12), s.Padding(12, 16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			mount.OptionalText(e.Title, theme.TextRoleStyle(theme.TextBody), s.FontWeight(s.Semibold))
			mount.OptionalText(e.Description, paintutil.MutedCaption(e.tokens))
		})
		if e.Environment {
			e.copyActions()
		}
	})
}

func (e *editor) copyActions() {
	hint := ui.NewMemo(func() string {
		if !e.valid.Get() {
			return e.text("CopyBlockedIDs")
		}
		n := e.issues.Get()
		switch n {
		case 0:
			return ""
		case 1:
			return e.text("CopyBlockedOne")
		}
		return i18n.TextFor(e.locale(), "envCopyBlockedMany", map[string]any{"count": n})
	})
	blocked := func() bool { return hint.Get() != "" }
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
		ui.Show(blocked, func() { ui.Text(hint).Style(paintutil.MutedCaption(e.tokens)).Role(ui.RoleStatus) })
		// Replacing the slot also retires the previous receipt when an empty
		// export becomes invalid, even though both have empty clipboard text.
		ui.DynamicOn(blocked, func(keepFocus bool) {
			slot := ui.Box().Style(s.Shrink(0)).Tooltip(hint)
			if keepFocus {
				slot.KeepFocus()
			}
			slot.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 && hint.Peek() != "" && e.available() {
					e.state.store.RevealDeferred()
					e.sync(e.peekValues())
				}
			})
			slot.Children(func() {
				button.CopyButton(e.message("Copy"), e.content, button.CopyButtonOptions{
					RetainFocus: true,
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Small,
					},
				}).Disabled(blocked).Tooltip(hint)
			})
		})
	})
}

func (e *editor) closeImport() {
	e.state.store.CloseImport()
	e.importing.Set(false)
	e.pasteText.Set("")
	e.problem.Set("")
	if e.writable() && e.Environment && e.paste.Valid() {
		e.paste.Focus()
	}
}

func (e *editor) importError(msg string) {
	e.problem.Set(msg)
	if e.writable() && e.Environment && e.pasteInput.Valid() {
		e.pasteInput.Focus()
	}
}

func (e *editor) importPanel() {
	ui.Column().Style(e.dividerAttr(), s.Gap(8), s.Padding(12, 16)).Children(func() {
		ui.Text(e.message("PasteTitle")).Style(theme.TextRoleStyle(theme.TextBody), s.FontWeight(s.Medium))
		ui.Text(e.message("PasteHelp")).Style(paintutil.MutedCaption(e.tokens))
		invalid := func() bool { return e.problem.Get() != "" }
		area := textarea.TextArea(e.pasteText, textarea.Options{
			Label:       e.message("PasteTitle"),
			Placeholder: prop.Str("APP_URL=https://example.com\nREGION=eu-west"),
			MinLines:    4,
			MaxLines:    7,
			Invalid:     invalid,
		})
		ui.OnCleanup(func() {
			area.ReadOnly(true)
			if e.pasteInput == area.Element {
				e.pasteInput = ui.Element{}
			}
		})
		area.OnChange(func() { e.problem.Set("") })
		e.pasteInput = area.Element.OnKey(func(k ui.KeyEvent) bool { return k.Key == ui.KeyEscape && k.Mods != 0 })
		overlay.TrackPreedit(area, nil).OnShortcut(area.Element, 0, ui.KeyEscape, func() {
			if e.writable() && e.Environment {
				e.closeImport()
			}
		})
		ui.Show(invalid, func() { ui.Text(e.problem).Style(paintutil.DangerCaption(e.tokens)).Role(ui.RoleAlert) })
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.End)).Children(func() {
			e.bindAction(
				button.Button(e.message("Cancel"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}),
				func() { e.closeImport() },
			)
			e.bindAction(
				button.Button(e.message("Import"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small}}).
					Disabled(func() bool { return e.pasteText.Get() == "" }),
				func() { e.confirm() },
			)
		})
	})
}

func (e *editor) confirm() {
	if !e.Environment || !e.importing.Peek() {
		return
	}
	store := &e.state.store
	store.PasteText = e.pasteText.Peek()
	n, at := coreVariablesAt(e.peekValues())
	res := store.PrepareImport(n, at)
	switch res.Status {
	case envcore.ImportParseError:
		if p := res.Problem; p != nil {
			e.importError(e.text("Line") + " " + strconv.Itoa(p.Line) + ":" + strconv.Itoa(p.Column) + " · " + e.text(envcore.ProblemLabelKey(p.Code)))
		}
	case envcore.ImportEmpty:
		e.importError(e.text("EmptyImport"))
	case envcore.ImportConflict:
		e.importError(e.text("Assignment") + " " + strconv.Itoa(res.ConflictIndex) + " · " + res.ConflictKey + ": " + e.text("ConflictError"))
	case envcore.ImportOK:
		e.emit(fromCoreVariables(res.Proposed))
	}
}
