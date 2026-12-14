package taginput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var chipColorTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationFast},
	Colors:    true,
}

func mountChips(kb *tagKeyboard, edits *tagEdits, tokens ui.Reader[*theme.Tokens], readOnly, editable, reduced ui.Reader[bool]) {
	c := ui.Current()
	chips := tagKeys(edits.values)
	ui.For[string, string](func() []string { return chips.Get().keys }, func(k string) string { return k }, func(k string) {
		key := chips.Peek().byKey[k]
		hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
		chipName := func() string {
			if readOnly.Get() {
				return key.ID
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagClose", map[string]any{"label": key.ID})
		}

		chip := ui.ButtonBase()
		chip.
			Label(chipName).
			Disabled(func() bool { return readOnly.Get() }).
			DimDisabled(false).
			TooltipTruncated().
			Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Height(24),
				s.Padding(0, 7),
				s.Gap(5),
				s.Radius(func() float32 { return tokens.Get().Radius.Small }),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					foc := chip.Valid() && chip.Focused()
					dup := edits.duplicate.Get() == key.ID
					ed := editable.Get()
					hov := ed && hovered.Get()
					prs := ed && pressed.Get()

					bg := tok.Surface.Base
					edge := tok.Border.Control
					if dup || hov || prs {
						bg = tok.Action.GhostHover
						edge = tok.Text.Muted
					}
					if prs {
						bg = tok.Action.GhostPressed
					}
					if foc {
						edge = tok.Focus.Ring
					}
					attrs := []s.Attr{
						s.Background(bg),
						s.BorderColor(edge),
					}
					if ed {
						attrs = append(attrs, s.Cursor(s.CursorPointer))
					}
					if !reduced.Get() {
						attrs = append(attrs, ui.Animate(chipColorTransition))
					}
					return s.Of(attrs...)
				}),
			)

		kb.bindChip(key, chip, edits, hovered, pressed)
		chip.Children(func() {
			ui.Text(key.ID).
				Style(
					s.Font(func() string { return tokens.Get().Typography.UIFont }),
					paintutil.CaptionSize(tokens),
					s.FontWeight(500),
					s.MaxLines(1),
					s.MinWidth(0),
					s.Shrink(1),
				).
				AccessHidden(true)

			ui.Show(func() bool { return !readOnly.Get() }, func() {
				ui.Icon(icons.X()).
					Style(
						s.Width(12),
						s.Height(12),
						s.Shrink(0),
						s.TextColor(func() s.Color {
							tok := tokens.Get()
							if editable.Get() && (hovered.Get() || pressed.Get()) {
								return tok.Text.Primary
							}
							return tok.Text.Muted
						}),
					).
					AccessHidden(true)
			})
		})
	})
}

func (kb *tagKeyboard) bindChip(key tagKey, chip ui.Element, edits *tagEdits, hovered, pressed *ui.Signal[bool]) {
	c := ui.Current()
	id := chip.ID()
	ime := kb.ime
	kb.chips[key] = chip
	ui.OnCleanup(func() {
		if kb.chips[key] == chip {
			delete(kb.chips, key)
		}
		ime.endChip(id)
	})

	var (
		pressActive   bool
		pressFocused  bool
		suppressClick bool
		suppressSeq   uint64
	)
	ui.Watch(chip.Focused, func(in, was bool) {
		if was && !in && pressActive {
			pressActive = false
			suppressClick = true
		}
	})
	chip.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 && edits.canEdit() {
				pressActive = true
				pressFocused = ui.Untrack(chip.Focused)
				suppressClick = false
			} else {
				pressActive = false
				suppressClick = true
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				pressActive = false
				suppressClick = true
				return
			}
			ok := pressActive && !suppressClick && edits.canEdit() && (!pressFocused || ui.Untrack(chip.Focused))
			pressActive = false
			if !ok {
				suppressClick = true
				suppressSeq++
				seq := suppressSeq
				c.Post(func() {
					if suppressSeq == seq {
						suppressClick = false
					}
				})
			}
		case ui.PointerCancel:
			pressActive = false
			suppressClick = false
		}
	})
	chip.OnHover(hovered.Set).OnPress(pressed.Set)
	chip.OnFocus(func(focused bool) {
		if !focused {
			ime.endChip(id)
		}
	})

	remove := func() {
		if !edits.canEdit() || !acceptsText(c, chip) {
			return
		}
		kb.focusEditor()
		edits.remove(key)
	}
	chip.OnClick(func() {
		blocked := suppressClick
		suppressClick = false
		if !blocked && chip.Valid() && edits.canEdit() {
			remove()
		}
	})
	client := kb.textClient(chip, edits)
	chip.OnKey(func(k ui.KeyEvent) bool {
		return kb.chipKey(k, edits, key, id, client, remove)
	})
	chip.TextClient(client)
}
