package enveditor

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options describes the editor and its synchronous adoption callback.
// OnChange receives a detached complete replacement list after edits, add,
// remove or successful import. Adopt it in the host to change values; otherwise
// the next build restores host values. An import closes only when the next
// build receives the exact proposed list; otherwise its paste draft is retained.
// A nil callback makes the editor read-only.
// Environment opts into .env name/duplicate validation and copy/paste actions.
// Ordinary key/value mode imposes no .env rules. Values are always plaintext.
type Options struct {
	Title, Description string
	Environment        bool
	ReadOnly, Disabled bool
	OnChange           func([]Variable)
}

// ownerGen tracks State pointer swaps so section keys stay clean strings while
// still rotating native identity when the caller mounts a different State.
type envOwnerGen struct {
	owner *State
	gen   uint64
}

func envSectionKey(gen uint64, part string) string {
	return "env-" + part + "-" + strconv.FormatUint(gen, 10)
}

func envRowKey(id string) string {
	return keyutil.SafeKey("env-row-", id)
}

// Editor builds compact paired native editors with stable row identities.
// Set a stable c.Key before calling and supply unique, nonempty Variable IDs.
// The host owns data and adoption; State owns only native bindings and the
// temporary import text. New rows focus their key after adoption. Adopted
// removal focuses the preceding key, then the next key, then Add variable.
// External updates reuse surviving editors; only actually changed text is
// synchronized, leaving unrelated selection, composition and undo intact.
// Returned layout is valid only during this build.
func Editor(c *ui.Context, s *State, values []Variable, o Options) ui.Element {
	if s == nil {
		panic("enveditor: Editor requires a non-nil *State")
	}
	tok := theme.TokensOf(c)
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(tok.Radius.Card).Background(tok.Surface.Canvas).Border(1, tok.Border.Base).Disabled(o.Disabled)
	mount.Bind(c, root, "env-owner", s, (*State).retire)
	ownerGen := ui.Local(root, "env-owner-gen", func() envOwnerGen { return envOwnerGen{owner: s, gen: 1} })
	if ownerGen.owner != s {
		ownerGen.owner = s
		ownerGen.gen++
	}
	gen := ownerGen.gen
	source := s.sync(c, values)
	lateDisabled := ui.Local(root, "env-disabled", func() bool { return false })
	watch := paintutil.BindDisabledWatch(c, root)
	writable := o.OnChange != nil && !o.ReadOnly && !root.IsDisabled() && !*lateDisabled && !c.WindowHidden()
	idsOK := source.ValidIDs
	canImport := o.Environment && writable && idsOK
	text := func(key string) string { return i18n.Text(c, "env"+key, nil) }
	switch envcore.ReconcilePendingImportFunc(&s.store, values, toCoreVariable) {
	case envcore.ImportAdopted:
		if canImport {
			s.paste.Focus(c)
		}
	case envcore.ImportRejected:
		s.store.ImportError = text("NotAdopted")
		if canImport {
			s.pasteInput.Focus(c)
		}
	}
	if !canImport {
		s.paste.CancelFocus(c)
		s.pasteInput.CancelFocus(c)
	}
	showImport := canImport && s.store.Importing
	focus := s.store.TakeFocus(writable, idsOK)
	emit := func(next []Variable) {
		if writable {
			s.store.MarkResync()
			o.OnChange(next)
		}
	}
	export := ui.Local(root, "env-export", func() envcore.ExportCache { return envcore.ExportCache{} })
	if o.Environment && idsOK {
		envcore.PrepareExportFunc(export, source, values, toCoreVariable)
	} else {
		export.Reset()
	}
	root.Children(func() {
		c.Key(envSectionKey(gen, "header"))
		header := ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(12).Padding(12, 16)
		header.Draw(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, lateDisabled) }).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				if o.Title != "" {
					ui.Text(c, o.Title).FontSize(tok.Typography.Body).FontWeight(600)
				}
				if o.Description != "" {
					ui.Text(c, o.Description).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				}
			})
			if o.Environment {
				canCopy := idsOK && len(export.Issues) == 0
				key := "copy"
				if len(values) == 0 {
					// A valid empty export and an invalid draft both have empty
					// text. Give the empty list its own receipt while edits to
					// nonempty rows retain the same button.
					key = "copy-empty"
				}
				var blockedHint string
				if !canCopy {
					switch {
					case !idsOK:
						blockedHint = text("CopyBlockedIDs")
					case len(export.Issues) == 1:
						blockedHint = text("CopyBlockedOne")
					default:
						blockedHint = i18n.Text(c, "envCopyBlockedMany", map[string]any{"count": len(export.Issues)})
					}
				}
				ui.Row(c.Key("copy-actions")).AlignItems(ui.Center).Gap(8).Wrap().Shrink(0).Children(func() {
					if blockedHint != "" {
						c.Key("copy-hint")
						ui.Text(c, blockedHint).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
					}
					copySlot := ui.Box(c.Key("copy-slot")).Shrink(0)
					if blockedHint != "" {
						copySlot.KeepFocus().Tooltip(blockedHint).ObserveInput(func(ev ui.InputEvent) {
							if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
								s.store.RevealDeferred()
							}
						})
					}
					copySlot.Children(func() {
						btn := button.CopyButton(c.Key(key), text("Copy"), export.Text, button.CopyButtonOptions{Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: !canCopy, ReduceMotion: true}})
						if blockedHint != "" {
							btn.Description(blockedHint)
						}
					})
				})
			}
		})
		c.Key(envSectionKey(gen, "rows"))
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			if !idsOK {
				ui.Text(c, text("IDs")).Padding(12, 16).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
				return
			}
			issues := export.Issues
			for i := range values {
				id := values[i].ID
				r := s.rows[id]
				draft := r.draft
				edit := func() {
					draft.Deferred = false
					if next, _, ok := envcore.ProposalMapped(&s.store, values, id, toCoreVariable, fromCoreVariable); ok {
						emit(next)
					}
				}
				if draft.Deferred {
					if r.keyHandle.Focused(c) {
						draft.SawKeyFocus = true
					} else if draft.SawKeyFocus {
						draft.Deferred = false
					}
				}
				var code string
				code, issues = envcore.RowIssueCode(i, values[i].Key, draft.Deferred, issues)
				keyInvalid, valueInvalid := code != "" && code != "text", code == "text"
				c.Key(envRowKey(id))
				ui.Column(c).FillWidth().MinWidth(0).Gap(5).Padding(8, 16).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
						label := fmt.Sprintf("%s %d", text("Key"), i+1)
						c.Key("key-slot")
						ui.Column(c).Basis(0).Grow(1).MinWidth(0).Children(func() {
							c.Key("key")
							input.Input(c, &draft.Key, input.Options{Label: label, Placeholder: "KEY", Size: button.Small, ReadOnly: !writable, Invalid: keyInvalid}).Bind(&r.keyHandle).
								OnChange(edit)
							if focus.TargetID == id {
								r.keyHandle.Focus(c)
								draft.SawKeyFocus = true
							}
						})
						c.Key("value-slot")
						ui.Column(c).Basis(0).Grow(1.8).MinWidth(0).Children(func() {
							c.Key("value")
							// Short values stay compact; long or multiline values grow to
							// three lines, then scroll without changing native identity.
							textarea.TextArea(c, &draft.Value, textarea.Options{
								Size:        theme.ControlSmall,
								MinLines:    1,
								MaxLines:    3,
								Label:       fmt.Sprintf("%s %d", text("Value"), i+1),
								Placeholder: "value",
								ReadOnly:    !writable,
								Invalid:     valueInvalid,
							}).Bind(&r.valueHandle).OnChange(edit)
						})
						c.Key("remove")
						button.IconButton(c, text("Remove")+": "+label, icons.Trash2(), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: !writable, ReduceMotion: true}).OnClick(func() {
							if next, ok := envcore.ProposeRemoveFunc(&s.store, values, id, toCoreVariable); ok {
								emit(fromCoreVariables(next))
							}
						})
					})
					if code != "" {
						c.Key("problem")
						message := ui.Text(c, text(envcore.ProblemLabelKey(code))).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
						target := r.keyHandle
						if valueInvalid {
							target = r.valueHandle
						}
						c.Resolve(target).DescribedBy(message)
					}
				})
			}
		})
		if showImport {
			c.Key(envSectionKey(gen, "import"))
			importPanel(c, s, values, tok, emit)
		}
		c.Key(envSectionKey(gen, "footer"))
		ui.Row(c).Wrap().FillWidth().MinWidth(0).Gap(8).Padding(10, 16).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
			c.Key("add")
			button.Button(c, text("Add"), button.Options{Icon: icons.Plus(), Style: button.Style{Variant: button.Neutral, Size: button.Small, Disabled: !writable || !idsOK, ReduceMotion: true}}).Bind(&s.add).OnClick(func() {
				if next, _, ok := envcore.ProposeAddFunc(&s.store, values, toCoreVariable); ok {
					emit(fromCoreVariables(next))
				}
			})
			if focus.RemovedID != "" && focus.TargetID == "" {
				s.add.Focus(c)
			}
			if o.Environment {
				c.Key("paste")
				button.Button(c, text("Paste"), button.Options{Icon: icons.ClipboardPaste(), Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: !writable || !idsOK, ReduceMotion: true}}).Bind(&s.paste).Expanded(showImport).OnClick(func() {
					if s.store.ToggleImport() {
						s.pasteInput.Focus(c)
					}
				})
			}
		})
	})
	return root
}

func importPanel(c *ui.Context, s *State, values []Variable, tok theme.Tokens, emit func([]Variable)) {
	text := func(key string) string { return i18n.Text(c, "env"+key, nil) }
	close := func() {
		s.store.CloseImport()
		s.paste.Focus(c)
	}
	panel := ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(12, 16).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base)
	panel.Children(func() {
		ui.Text(c, text("PasteTitle")).FontSize(tok.Typography.Body).FontWeight(500)
		ui.Text(c, text("PasteHelp")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
		c.Key("paste-text")
		editor := textarea.TextArea(c, &s.store.PasteText, textarea.Options{Label: text("PasteTitle"), Placeholder: "APP_URL=https://example.com\nREGION=eu-west", MinLines: 4, MaxLines: 7, Invalid: s.store.ImportError != ""}).Bind(&s.pasteInput).
			OnChange(func() { s.store.ImportError = "" })
		keys := overlay.TrackPreedit(editor)
		if keys.Shortcut(editor, 0, ui.KeyEscape) {
			panel.SetChanged().OnChange(close)
		}
		if s.store.ImportError != "" {
			c.Key("import-error")
			ui.Text(c, s.store.ImportError).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).Role(ui.RoleAlert)
		}
		c.Key("import-actions")
		ui.Row(c).Wrap().Gap(8).Justify(ui.End).Children(func() {
			c.Key("cancel")
			button.Button(c, text("Cancel"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}).OnClick(close)
			c.Key("confirm")
			button.Button(c, text("Import"), button.Options{Style: button.Style{Variant: button.Primary, Size: button.Small, Disabled: s.store.PasteText == "", ReduceMotion: true}}).OnClick(func() {
				res := envcore.PrepareImportFunc(&s.store, values, toCoreVariable)
				switch res.Status {
				case envcore.ImportParseError:
					if res.Problem != nil {
						s.store.ImportError = fmt.Sprintf("%s %d:%d · %s", text("Line"), res.Problem.Line, res.Problem.Column, text(envcore.ProblemLabelKey(res.Problem.Code)))
					}
					s.pasteInput.Focus(c)
				case envcore.ImportEmpty:
					s.store.ImportError = text("EmptyImport")
					s.pasteInput.Focus(c)
				case envcore.ImportInvalidIDs:
					return
				case envcore.ImportConflict:
					s.store.ImportError = fmt.Sprintf("%s %d · %s: %s", text("Assignment"), res.ConflictIndex, res.ConflictKey, text("ConflictError"))
					s.pasteInput.Focus(c)
				case envcore.ImportOK:
					emit(fromCoreVariables(res.Proposed))
				}
			})
		})
	})
}
