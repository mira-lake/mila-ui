package enveditor

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type importProblemKind uint8

const (
	importProblemNone importProblemKind = iota
	importProblemParse
	importProblemEmpty
	importProblemConflict
	importProblemNotAdopted
)

type importProblem struct {
	kind   importProblemKind
	line   int
	column int
	index  int
	code   string
	key    string
}

func (e *editor) setImportProblem(p importProblem) {
	if e.importDiag == p {
		return
	}
	e.importDiag = p
	e.importDiagRev.Set(e.importDiagRev.Peek() + 1)
}

func (e *editor) clearImportProblem() {
	e.setImportProblem(importProblem{})
}

func (e *editor) importProblemActive() bool {
	_ = e.importDiagRev.Get()
	return e.importDiag.kind != importProblemNone
}

func (e *editor) importProblemText() string {
	_ = e.importDiagRev.Get()
	d := e.importDiag
	switch d.kind {
	case importProblemParse:
		return e.text("Line") + " " + strconv.Itoa(d.line) + ":" + strconv.Itoa(d.column) + " · " + e.text(envcore.ProblemLabelKey(d.code))
	case importProblemEmpty:
		return e.text("EmptyImport")
	case importProblemConflict:
		return e.text("Assignment") + " " + strconv.Itoa(d.index) + " · " + d.key + ": " + e.text("ConflictError")
	case importProblemNotAdopted:
		return e.text("NotAdopted")
	default:
		return ""
	}
}

func (e *editor) formatExport() string {
	if !e.Environment || !e.valid.Peek() {
		return ""
	}
	values := e.peekValues()
	n, at := coreVariablesAt(values)
	source := e.export.Source
	if source == nil {
		source = e.sync(values)
		if !source.ValidIDs {
			return ""
		}
	}
	text, _ := e.export.Format(source, n, at)
	return text
}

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
	c := ui.Current()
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
	copyDisabled := ui.NewMemo(func() bool {
		return blocked() || (!readers.IsNil(e.effDis) && e.effDis.Get())
	})
	minW := ui.NewMemo(func() float32 {
		tok := e.tokens.Get()
		loc := e.locale()
		fs := buttonface.Style{Variant: buttonface.Neutral, Size: button.Small}
		fontSize := buttonface.FontSize(tok, fs)
		padding, gap := buttonface.SizeSpacing(button.Small, tok)
		w := max(
			buttonface.MeasureLabelWidth(c, tok, e.text("Copy"), fontSize),
			buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "copyCopied", nil), fontSize),
			buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "copyFailed", nil), fontSize),
		)
		return w + button.Small.IconSize() + gap + 2*padding + 2
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true), s.Shrink(0)).Children(func() {
		ui.Show(blocked, func() { ui.Text(hint).Style(paintutil.MutedCaption(e.tokens)).Role(ui.RoleStatus) })
		// Replacing the slot toggles KeepFocus cleanly between enabled and
		// blocked states and retires any prior receipt across empty-to-invalid transitions.
		ui.DynamicOn(blocked, func(keepFocus bool) {
			slot := ui.Box().Style(s.Shrink(0)).Tooltip(hint)
			if keepFocus {
				slot.KeepFocus()
			}
			mount.ObserveInput(slot, func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 && hint.Peek() != "" && e.available() {
					e.state.store.RevealDeferred()
					e.sync(e.peekValues())
				}
			})
			slot.Children(func() {
				status := ui.NewSignal(clipboard.Idle).OwnedWrite()
				iconSize := button.Small.IconSize()
				b := button.Button(e.message("Copy"), button.Options{
					Style: button.Style{
						Variant: button.Neutral,
						Size:    button.Small,
					},
					Content: func() {
						ui.Icon(func() *ui.SVG {
							switch status.Get() {
							case clipboard.Succeeded:
								return icons.Check()
							case clipboard.Failed:
								return icons.TriangleAlert()
							default:
								return icons.Copy()
							}
						}).Style(s.Size(iconSize), s.NoShrink(true)).AccessHidden(true)
						ui.Text(func() string {
							switch status.Get() {
							case clipboard.Succeeded:
								return i18n.TextFor(e.locale(), "copyCopied", nil)
							case clipboard.Failed:
								return i18n.TextFor(e.locale(), "copyFailed", nil)
							default:
								return e.text("Copy")
							}
						}).Style(s.SingleLine(true)).AccessHidden(true)
					},
				}).Style(s.MinWidth(minW.Get)).Disabled(blocked).Tooltip(hint)
				receipt := clipboard.Bind(b, func() string { return e.formatExport() }, clipboard.Options[uint64]{
					Source:   e.exportRev,
					Duration: 3 * time.Second,
					Disabled: copyDisabled,
				})
				readers.WatchInt(func() int { return int(receipt.Get()) }, func(next, _ int) {
					status.Set(clipboard.Status(next))
				})
			})
		})
	})
}

func (e *editor) closeImport() {
	e.state.store.CloseImport()
	e.importing.Set(false)
	e.pasteText.Set("")
	e.clearImportProblem()
	if e.writable() && e.Environment && e.paste.Valid() {
		e.paste.Focus()
	}
}

func (e *editor) importError(p importProblem) {
	e.setImportProblem(p)
	if e.writable() && e.Environment && e.pasteInput.Valid() {
		e.pasteInput.Focus()
	}
}

func (e *editor) importPanel() {
	ui.Column().Style(e.dividerAttr(), s.Gap(8), s.Padding(12, 16)).Children(func() {
		ui.Text(e.message("PasteTitle")).Style(theme.TextRoleStyle(theme.TextBody), s.FontWeight(s.Medium))
		ui.Text(e.message("PasteHelp")).Style(paintutil.MutedCaption(e.tokens))
		invalid := func() bool { return e.importProblemActive() }
		area := textarea.TextArea(e.pasteText, textarea.Options{
			Label:       e.message("PasteTitle"),
			Placeholder: prop.Str("APP_URL=https://example.com\nREGION=eu-west"),
			MinLines:    4,
			MaxLines:    7,
			Invalid:     invalid,
		})
		ui.OnCleanup(func() {
			if e.pasteInput == area.Element {
				e.pasteInput = ui.Element{}
			}
		})
		area.OnChange(func() { e.clearImportProblem() })
		e.pasteInput = area.Element.OnKey(func(k ui.KeyEvent) bool { return k.Key == ui.KeyEscape && k.Mods != 0 })
		overlay.TrackPreedit(area, nil).OnShortcut(area.Element, 0, ui.KeyEscape, func() {
			if e.writable() && e.Environment {
				e.closeImport()
			}
		})
		ui.Show(invalid, func() {
			ui.Text(func() string { return e.importProblemText() }).Style(paintutil.DangerCaption(e.tokens)).Role(ui.RoleAlert)
		})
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
	n, at := coreVariablesAt(e.peekValues())
	res := store.PrepareImport(e.pasteText.Peek(), n, at)
	switch res.Status {
	case envcore.ImportParseError:
		if p := res.Problem; p != nil {
			e.importError(importProblem{kind: importProblemParse, line: p.Line, column: p.Column, code: p.Code})
		}
	case envcore.ImportEmpty:
		e.importError(importProblem{kind: importProblemEmpty})
	case envcore.ImportConflict:
		e.importError(importProblem{kind: importProblemConflict, index: res.ConflictIndex, key: res.ConflictKey})
	case envcore.ImportOK:
		e.emit(fromCoreVariables(res.Proposed))
	}
}
