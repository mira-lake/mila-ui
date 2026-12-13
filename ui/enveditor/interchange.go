package enveditor

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func headerLine(value string, read func() string, attrs ...s.Attr) {
	if read == nil {
		if value != "" {
			ui.Text(value).Style(attrs...)
		}
		return
	}
	line := ui.NewMemo(read)
	ui.Text(line).Style(attrs...).Hidden(func() bool { return line.Get() == "" })
}

func (e *editor) header() {
	ui.Row().Style(full, s.Wrap(true), s.Align(s.Center), s.Gap(12), s.Padding(12, 16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			headerLine(e.Title, e.TitleFunc, theme.TextRoleStyle(theme.TextBody), s.FontWeight(s.Semibold))
			headerLine(e.Description, e.DescriptionFunc, caption())
		})
		ui.Show(e.environment, e.copyActions)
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
		ui.Show(blocked, func() { ui.Text(hint).Style(caption()).Role(ui.RoleStatus) })
		// Replacing the slot also retires the previous receipt when an empty
		// export becomes invalid, even though both have empty clipboard text.
		ui.DynamicOn(blocked, func(keepFocus bool) {
			slot := ui.Box().Style(s.Shrink(0)).Tooltip(hint)
			if keepFocus {
				slot.KeepFocus()
			}
			orphan := ui.NewSignal(false)
			var primary bool
			slot.ObserveInput(func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					primary = ev.Button == 0 && e.available() && !blocked()
					if ev.Button == 0 && blocked() && e.available() {
						e.state.store.RevealDeferred()
						e.sync(e.values.Peek())
					}
				case ui.InputPointerUp:
					if ev.Button == 0 && (!primary || ev.Canceled || !e.available()) {
						orphan.Set(true)
						ui.Current().Post(func() {
							if slot.Valid() {
								orphan.Set(false)
							}
						})
					}
					primary = false
				}
			})
			slot.Children(func() {
				button.CopyButton(e.message("Copy"), e.content, button.CopyButtonOptions{
					RetainFocus: true,
					Style: button.Style{
						Variant: button.Neutral, Size: button.Small, ReduceMotion: true,
						DisabledFunc: func() bool { return blocked() || orphan.Get() },
					},
				}).Tooltip(hint)
			})
		})
	})
}

func (e *editor) closeImport() {
	e.state.store.CloseImport()
	e.importing.Set(false)
	e.pasteText.Set("")
	e.problem.Set("")
	if e.writable() && e.environment() {
		e.paste.Focus()
	}
}

func (e *editor) importError(msg string) {
	e.problem.Set(msg)
	if e.writable() && e.environment() {
		e.pasteInput.Focus()
	}
}

func (e *editor) importPanel() {
	ui.Column().Style(divider(), s.Gap(8), s.Padding(12, 16)).Children(func() {
		ui.Text(e.message("PasteTitle")).Style(theme.TextRoleStyle(theme.TextBody), s.FontWeight(s.Medium))
		ui.Text(e.message("PasteHelp")).Style(caption())
		invalid := func() bool { return e.problem.Get() != "" }
		area := textarea.TextArea(e.pasteText, textarea.Options{LabelFunc: e.message("PasteTitle"), Placeholder: "APP_URL=https://example.com\nREGION=eu-west", MinLines: 4, MaxLines: 7, InvalidFunc: invalid})
		ui.OnCleanup(func() { area.ReadOnly(true) })
		area.OnChange(func() { e.problem.Set("") })
		e.pasteInput = area.Element.OnKey(func(k ui.KeyEvent) bool { return k.Key == ui.KeyEscape && k.Mods != 0 })
		overlay.TrackPreedit(area, nil).OnShortcut(area.Element, 0, ui.KeyEscape, func() {
			if e.writable() && e.environment() {
				e.closeImport()
			}
		})
		ui.Show(invalid, func() { ui.Text(e.problem).Style(danger()).Role(ui.RoleAlert) })
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.End)).Children(func() {
			e.action(button.Button(e.message("Cancel"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}), e.closeImport)
			e.action(button.Button(e.message("Import"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small, DisabledFunc: func() bool { return e.pasteText.Get() == "" }, ReduceMotion: true}}), e.confirm)
		})
	})
}

func (e *editor) confirm() {
	if !e.environment() || !e.importing.Peek() {
		return
	}
	store := &e.state.store
	store.PasteText = e.pasteText.Peek()
	n, at := coreVariablesAt(e.values.Peek())
	res := store.PrepareImport(n, at)
	switch res.Status {
	case envcore.ImportParseError:
		if p := res.Problem; p != nil {
			e.importError(fmt.Sprintf("%s %d:%d · %s", e.text("Line"), p.Line, p.Column, e.text(envcore.ProblemLabelKey(p.Code))))
		}
	case envcore.ImportEmpty:
		e.importError(e.text("EmptyImport"))
	case envcore.ImportConflict:
		e.importError(fmt.Sprintf("%s %d · %s: %s", e.text("Assignment"), res.ConflictIndex, res.ConflictKey, e.text("ConflictError")))
	case envcore.ImportOK:
		e.emit(fromCoreVariables(res.Proposed))
	}
}
