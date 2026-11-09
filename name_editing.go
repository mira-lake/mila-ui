package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
)

// EditAction is a caller-owned intent. Nil Run hides an unsupported action.
// Busy actions can express wait, replace or cancel without defining a transaction.
type EditAction struct {
	Label string
	Run   func()
}

// ValueEditOptions keeps confirmed copy separate from the editable value.
// ConfirmedText can describe unknown, unset, removed or a read-back value.
// Only the caller may update it after an authoritative receipt. Save is never
// bound to Enter or blur. Unknown receipts expose Check instead of resubmission.
type ValueEditOptions struct {
	Label, Help, ConfirmedText, Detail string
	State                              SaveState
	Save, Cancel, Check                EditAction
	BusyActions                        []EditAction
	ReadOnly                           bool
	Focus                              *ui.Handle
	// Edited observes native edits and explicit draft replacements; it is not a save.
	Edited func()
}

// ValueEditor composes a native ordinary text field and save receipt. Keep the
// draft per target/window and key its parent before calling. It imposes no
// length limit, normalization or persistence; emoji sequences remain whole.
func ValueEditor(c *ui.Context, draft *string, o ValueEditOptions, extras func()) ui.Element {
	return ui.Column(c).Gap(SpaceControl).Children(func() {
		if o.ConfirmedText != "" {
			ui.Text(c, o.ConfirmedText).Selectable().FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		var composing bool
		c.Key("value-row")
		SettingRow(c, FieldOptions{Label: o.Label, Help: o.Help, Stacked: true}, func() ui.Element {
			c.Key("value")
			in := StyleInput(c, ui.TextInput(c, draft)).ReadOnly(o.ReadOnly)
			if o.Focus != nil {
				in.Bind(o.Focus)
			}
			if o.Edited != nil {
				in.OnChange(o.Edited)
			}
			composing = in.Composing()
			return in
		})
		if extras != nil {
			ui.Column(c).Disabled(composing).Gap(SpaceControl).Children(extras)
		}
		SaveFeedback(c, o.State, o.Detail)
		ActionGroup(c).Children(func() {
			draw := func(key any, a EditAction, primary bool) {
				if a.Run == nil {
					return
				}
				v := Neutral
				if primary {
					v = Primary
				}
				c.Key(key)
				StyleButton(c, ui.Button(c, a.Label), ButtonStyle{Variant: v, Disabled: composing || o.ReadOnly && primary}).OnClick(a.Run)
			}
			if o.State == SaveUnknown {
				draw("check", o.Check, true)
			} else if o.State != Saving {
				draw("save", o.Save, true)
			}
			if o.State == Saving {
				for i, a := range o.BusyActions {
					draw(i, a, false)
				}
			}
			draw("cancel", o.Cancel, false)
		})
	})
}

// NameEditOptions adds caller-supplied generation and prefix affordances.
// Proposal is only offered for explicit adoption. The caller must reject replies
// from obsolete windows/targets before providing Proposal; no service runs here.
type NameEditOptions struct {
	ValueEditOptions
	Prefix, InsertLabel, Proposal, AdoptLabel, GenerationDetail string
	Generate                                                    EditAction
}

// NameEditor edits only the current name draft. Prefix insertion is literal and
// idempotent for a leading matching prefix, with no invented separator. Generated
// proposals replace the draft only on adoption; neither operation saves it.
func NameEditor(c *ui.Context, draft *string, o NameEditOptions) ui.Element {
	return ValueEditor(c, draft, o.ValueEditOptions, func() {
		ActionGroup(c).Children(func() {
			if o.Prefix != "" && !o.ReadOnly {
				c.Key("insert-prefix")
				StyleButton(c, ui.Button(c, o.InsertLabel), ButtonStyle{}).OnClick(func() {
					if !strings.HasPrefix(*draft, o.Prefix) {
						*draft = o.Prefix + *draft
						if o.Edited != nil {
							o.Edited()
						}
					}
				})
			}
			if o.Generate.Run != nil && !o.ReadOnly {
				c.Key("generate")
				StyleButton(c, ui.Button(c, o.Generate.Label), ButtonStyle{}).OnClick(o.Generate.Run)
			}
		})
		if o.GenerationDetail != "" {
			ui.Text(c, o.GenerationDetail).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if o.Proposal != "" {
			ui.Text(c, o.Proposal).Selectable()
			c.Key("adopt")
			StyleButton(c, ui.Button(c, o.AdoptLabel), ButtonStyle{Disabled: o.ReadOnly}).OnClick(func() {
				*draft = o.Proposal
				if o.Edited != nil {
					o.Edited()
				}
			})
		}
	})
}

// EmojiEditOptions provides complete caller-owned candidates and random intent.
// Empty draft means explicit removal on Save; unknown/unset belongs in
// ConfirmedText. No byte/rune truncation or emoji database is used.
type EmojiEditOptions struct {
	ValueEditOptions
	Candidates  []string
	Random      EditAction
	RemoveLabel string
}

// EmojiEditor accepts selection, native paste or an entire random result.
// System fonts own glyph rendering; the original UTF-8 draft is saved unchanged.
func EmojiEditor(c *ui.Context, draft *string, o EmojiEditOptions) ui.Element {
	return ValueEditor(c, draft, o.ValueEditOptions, func() {
		ActionGroup(c).Children(func() {
			for i, value := range o.Candidates {
				c.Key(i)
				StyleButton(c, ui.Button(c, value), ButtonStyle{Disabled: o.ReadOnly}).OnClick(func() {
					*draft = value
					if o.Edited != nil {
						o.Edited()
					}
				})
			}
			if o.Random.Run != nil {
				c.Key("random")
				StyleButton(c, ui.Button(c, o.Random.Label), ButtonStyle{Disabled: o.ReadOnly}).OnClick(o.Random.Run)
			}
			c.Key("remove")
			StyleButton(c, ui.Button(c, o.RemoveLabel), ButtonStyle{Disabled: o.ReadOnly}).OnClick(func() {
				*draft = ""
				if o.Edited != nil {
					o.Edited()
				}
			})
		})
	})
}
