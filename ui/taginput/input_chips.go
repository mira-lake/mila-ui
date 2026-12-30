package taginput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var chipColorTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.DurationFast},
	Colors:    true,
}

func mountChips(kb *tagKeyboard, edits *tagEdits, tokens ui.Reader[*theme.Tokens], readOnly, disabled, editable, reduced ui.Reader[bool]) {
	c := ui.Current()
	var removals mount.RowClicks[tagKey]
	chips := tagKeys(edits.values)
	duplicate := ui.NewSelector(edits.duplicate)
	// Transfer focus before the chip is disabled or detached.
	ui.Watch(readOnly.Get, func(locked, _ bool) {
		if locked && kb.focusedChip != "" {
			kb.focusEditor()
		}
	})
	ui.Watch(chips.Get, func(next, _ *chipSnapshot) {
		if kb.focusedChip != "" {
			if _, ok := next.byKey[kb.focusedChip]; !ok {
				kb.focusEditor()
			}
		}
	})
	mount.ForStrings(func() []string { return chips.Get().keys }, func(k string) {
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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					foc := chip.Valid() && chip.Focused()
					dup := key.ID != "" && duplicate.Is(key.ID)
					ed := editable.Get()
					hov := ed && hovered.Get()
					prs := ed && pressed.Get()

					attrs := []s.Attr{themerecipe.Chip(tok), s.TextColor(tok.Text.Primary)}
					// Read-only chips suppress removal but keep their resting face.
					if !readOnly.Get() || disabled.Get() {
						attrs = append(attrs, themerecipe.DisabledChip(tok))
					}
					switch {
					case prs:
						attrs = append(attrs, s.Background(tok.Action.GhostPressed), s.BorderColor(tok.Text.Muted))
					case dup:
						attrs = append(attrs, s.Background(tok.Action.GhostHover), s.BorderColor(tok.Text.Muted))
					case hov:
						attrs = append(attrs, s.BorderColor(themerecipe.ChipHoverBorder(tok.Border)))
					}
					if foc {
						attrs = append(attrs, s.BorderColor(tok.Focus.Ring))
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

		kb.bindChip(key, chip, edits, hovered, pressed, &removals)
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
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							ink := themerecipe.ChipCloseInk(tok, false)
							if editable.Get() && (hovered.Get() || pressed.Get()) {
								ink = tok.Text.Primary
							}
							return s.Of(s.TextColor(ink), s.Disabled(s.TextColor(themerecipe.ChipCloseInk(tok, true))))
						}),
					).
					AccessHidden(true)
			})
		})
	})
}

func (kb *tagKeyboard) bindChip(key tagKey, chip ui.Element, edits *tagEdits, hovered, pressed *ui.Signal[bool], removals *mount.RowClicks[tagKey]) {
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

	composing := func() bool { return ime.chipMarked || kb.composing() }
	var blurGen uint64
	blocked := mount.GuardTargetRelease(chip, func() func() bool {
		if !edits.canEdit() || composing() {
			return func() bool { return false }
		}
		startBlur := blurGen
		startCompose := ime.chipComposeGen
		return func() bool {
			return edits.canEdit() && !composing() && blurGen == startBlur && ime.chipComposeGen == startCompose
		}
	})
	// Native blur commits the preedit before release. Leave focus with the
	// composing client and transfer it only for ordinary presses.
	chip.KeepFocus().OnHover(hovered.Set).OnPress(func(down bool) {
		if down && composing() {
			return
		}
		pressed.Set(down)
		if down && !chip.Focused() {
			chip.Focus(ui.FocusOptions{NoRing: true})
		}
	})
	chip.OnFocus(func(focused bool) {
		if focused {
			kb.focusedChip = key.String()
		} else {
			kb.focusedChip = ""
			blurGen++
			ime.endChip(id)
		}
	})

	remove := func() bool {
		if !edits.canEdit() || !acceptsText(c, chip) || composing() {
			return false
		}
		kb.focusEditor()
		return edits.remove(key)
	}
	clickRemove := removals.Guard(chip, key, remove)
	chip.OnClick(func() {
		if !blocked() && chip.Valid() && edits.canEdit() {
			clickRemove()
		}
	})
	client := kb.textClient(chip, edits)
	chip.OnKey(func(k ui.KeyEvent) bool {
		return kb.chipKey(k, edits, key, id, client, func() { remove() })
	})
	chip.TextClient(client)
}
