package taginput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mountChips(kb *tagKeyboard, edits *tagEdits, tokens ui.Reader[*theme.Tokens], disabled, readOnly, editable, reduced ui.Reader[bool]) {
	c := ui.Current()
	ui.For(tagKeys(edits.values), func(k keyutil.Indexed) tagKey { return tagKey(k) }, func(k keyutil.Indexed) {
		key := tagKey(k)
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
			Disabled(func() bool { return disabled.Get() || readOnly.Get() }).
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
						attrs = append(attrs, ui.Animate(&ui.Transition{
							Animation: ui.Animation{Duration: theme.DurationFast},
							Colors:    true,
						}))
					}
					return s.Of(attrs...)
				}),
			)

		kb.bindChip(key, chip, edits, hovered, pressed)
		chip.Children(func() {
			ui.Text(key.ID).
				Style(
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.Font(tok.Typography.UIFont),
							s.FontSize(tok.Typography.Caption),
							s.FontWeight(500),
						)
					}),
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

// A native click without a pointer press is valid. Once a press starts,
// require its observed release without intervening focus loss.
type chipPress uint8

const (
	chipIdle chipPress = iota
	chipDown
	chipReleased
	chipCanceled
)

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

	var press chipPress
	var generation uint64
	chip.OnHover(func(in bool) {
		hovered.Set(in)
		if !in {
			pressed.Set(false)
		}
	})
	chip.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && edits.canEdit() {
				press = chipDown
				pressed.Set(true)
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				if press == chipDown && !ev.Canceled {
					press = chipReleased
				}
				pressed.Set(false)
			}
		case ui.InputCommand:
			if !ime.chipComposing(id) {
				ime.chipCandidate = noCandidate
			}
		}
	})
	chip.OnFocus(func(focused bool) {
		if !focused {
			if press != chipIdle {
				press = chipCanceled
			}
			ime.endChip(id)
		}
	})
	chip.OnPointer(func(ev ui.PointerEvent) {
		if !chip.Valid() || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			generation++
			press = chipDown
		case ui.PointerRelease:
			pressed.Set(false)
			// Keep the release available until OnClick runs.
			released := generation
			c.Post(func() {
				if released == generation {
					press = chipIdle
				}
			})
		case ui.PointerCancel:
			press = chipIdle
			pressed.Set(false)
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
		before := press
		press = chipIdle
		if before == chipIdle || before == chipReleased {
			remove()
		}
	})
	client := kb.textClient(chip, edits)
	chip.OnKey(func(k ui.KeyEvent) bool {
		return kb.chipKey(k, edits, key, id, client, remove)
	})
	chip.TextClient(client)
}
