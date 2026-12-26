package colorpicker

import (
	"unicode/utf16"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// maxColorDraftUTF16 caps accepted CSS color draft length in UTF-16 code units.
// The native editor allows two extra UTF-16 units (enough for one supplementary
// rune) so any overlength paste, typing, or IME commit crosses the limit before
// truncation and is rejected as invalid instead of committing a truncated prefix.
const maxColorDraftUTF16 = 64

func utf16Len(str string) int {
	n := 0
	for _, r := range str {
		if utf16.RuneLen(r) == 2 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func formatAndInputSection(
	c *ui.Context,
	st *State,
	colorSig *ui.Signal[s.Color],
	freeze *panelFreeze,
	tokens ui.Reader[*theme.Tokens],
	readDisabled func() bool,
	readReadOnly func() bool,
	onChange func(s.Color),
	onFormatChange func(Format),
	canAct func() bool,
	canEdit func() bool,
	onEscapeCancel func(),
	onEscapeClose func(),
) *overlay.PreeditTracker {
	editableFn := func() bool { return !readDisabled() && !readReadOnly() }
	var preedit *overlay.PreeditTracker

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
		var ed *ui.TextInputElement

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			fmtNameFn := func() string {
				return freeze.readFormat(st).String()
			}
			fmtBtn := button.Button(fmtNameFn, button.Options{
				Style: button.Style{
					Size:    button.Compact,
					Variant: button.Neutral,
				},
				EndIcon: icons.Repeat,
			}).Disabled(readDisabled).Style(s.MinWidth(68), s.Justify(s.SpaceBetween)).
				Label(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerFormatLabel", nil)
				}).
				Description(fmtNameFn)

			mount.BindGuardedClick(fmtBtn, func() bool {
				return !ui.Untrack(readDisabled) && canAct()
			}, func() {
				next := st.format.normalized().Next()
				st.format = next
				st.lastFormat = next
				st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
				st.bump()
				if onFormatChange != nil {
					onFormatChange(next)
				}
			})

			hub := overlay.NewInputHub()
			hub.Wrap(func() {
				ed = input.Input(freeze.viewDraft, input.Options{
					Size: theme.ControlSmall,
					Label: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerInputLabel", nil)
					},
					ReadOnly:  readReadOnly,
					Invalid:   func() bool { return freeze.readInvalid(st) },
					MaxLength: maxColorDraftUTF16 + 2,
				})
				ed.Disabled(readDisabled)
				ed.Element.Style(
					s.FontFeatures("tnum"),
					s.Padding(0, 7),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						fs := tok.Typography.Caption
						if freeze.readFormat(st) == FormatOKLCH {
							fs = 11.5
						}
						return s.FontSize(fs)
					}),
				)
			}).Style(s.Grow(1), s.MinWidth(0))

			preedit = bindDraftKeys(ed, hub, st, colorSig, tokens, canAct, onEscapeCancel, onEscapeClose)

			// Normalize valid manual draft on blur without clearing gamutClamped.
			ui.Watch(ed.Element.Focused, func(focused, prev bool) {
				if prev && !focused && ui.Untrack(editableFn) && canEdit() && !st.invalid && st.manualDraft {
					st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
					st.bump()
				}
			})

			ed.OnChange(func() {
				if !ui.Untrack(editableFn) || !canEdit() {
					return
				}
				raw := freeze.viewDraft.Peek()
				if st.draftSig.Peek() != raw {
					st.draftSig.Set(raw)
				}
				st.draft = raw
				st.manualDraft = true
				if utf16Len(raw) > maxColorDraftUTF16 {
					st.invalid = true
					st.gamutClamped = false
					st.bump()
					return
				}
				parsed, err := colorcore.Parse(raw)
				if err != nil {
					st.invalid = true
					st.gamutClamped = false
					st.bump()
					return
				}
				st.invalid = false
				st.gamutClamped = parsed.Clamped

				native := nativeTheme(tokens.Peek())
				prevRGBA := toCoreRGBAResolved(native, colorSig.Peek())
				prevAchromatic := prevRGBA.R == prevRGBA.G && prevRGBA.G == prevRGBA.B
				nextAchromatic := parsed.RGBA.R == parsed.RGBA.G && parsed.RGBA.G == parsed.RGBA.B
				if parsed.HasHue && !(prevAchromatic && nextAchromatic && parsed.ExplicitHue == 0) {
					nextHSV := clampWorkingHSV(parsed.HSV)
					if parsed.RGBA.R == 0 && parsed.RGBA.G == 0 && parsed.RGBA.B == 0 &&
						prevRGBA.R == 0 && prevRGBA.G == 0 && prevRGBA.B == 0 && nextHSV.S == 0 {
						nextHSV.S = st.hsv.S
					}
					st.hsv = nextHSV
				} else {
					st.hsv = hsvFromRGBAWithWorkingFallback(parsed.RGBA, st.hsv.H, st.hsv.S)
				}
				st.adoptColorResolved(colorSig, fromCoreRGBA(parsed.RGBA), native, onChange)
			})

			ed.OnSubmit(func() {
				if !ui.Untrack(editableFn) || !canEdit() {
					return
				}
				if !st.invalid {
					st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
					st.bump()
					n := utf8.RuneCountInString(st.draft)
					ui.Flush()
					ed.SetTextSelection(n, n)
				}
			})
		})

		invalidMemo := ui.NewMemo(func() bool { return freeze.readInvalid(st) })
		clampedMemo := ui.NewMemo(func() bool { return !freeze.readInvalid(st) && freeze.readClamped(st) })

		errNode := ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerInvalid", nil)
		}).Hidden(func() bool { return !invalidMemo.Get() }).Style(
			s.LineHeight(1.35),
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption - 0.5 }),
			paintutil.DangerText(tokens),
		)
		if ed != nil && ed.Valid() {
			ed.Element.ErrorMessage(errNode)
		}

		noteNode := ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerGamutClamped", nil)
		}).Hidden(func() bool { return !clampedMemo.Get() }).Style(
			s.LineHeight(1.35),
			paintutil.Caption(tokens),
		)
		if ed != nil && ed.Valid() {
			ed.Element.DescribedBy(noteNode)
		}
	})
	return preedit
}

func bindDraftKeys(
	ed *ui.TextInputElement,
	hub *overlay.InputHub,
	st *State,
	colorSig *ui.Signal[s.Color],
	tokens ui.Reader[*theme.Tokens],
	canAct func() bool,
	onEscapeCancel func(),
	onEscapeClose func(),
) *overlay.PreeditTracker {
	preedit := overlay.TrackPreedit(ed, hub)
	escapeRepeat := false
	if hub != nil {
		hub.Observe(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown:
				if ev.Key == ui.KeyEscape {
					escapeRepeat = ev.Repeat
				} else {
					escapeRepeat = false
				}
			case ui.InputKeyUp:
				if ev.Key == ui.KeyEscape {
					escapeRepeat = false
				}
			}
		})
	}
	ed.OnTextKey(func(k ui.TextKey) bool {
		if (k.Key == ui.KeyEscape || k.Key == ui.KeyEnter) && preedit.Composing(k) {
			return true
		}
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			if escapeRepeat {
				return true
			}
			if !canAct() {
				return true
			}
			if onEscapeCancel != nil {
				onEscapeCancel()
			}
			cur := s.Color{}
			if colorSig != nil {
				cur = colorSig.Peek()
			}
			if escapeDraftResolved(st, cur, nativeTheme(tokens.Peek())) && onEscapeClose != nil {
				onEscapeClose()
			}
			return true
		}
		return false
	})
	return preedit
}

// escapeDraftResolved handles two-step Escape: first resets an invalid or
// non-canonical draft while keeping the picker open; on a clean canonical
// draft returns true so the caller closes the popover and restores trigger
// focus.
func escapeDraftResolved(st *State, color s.Color, native *ui.Theme) (shouldClose bool) {
	if st == nil {
		return true
	}
	if st.invalid || st.draft != formatResolvedColor(native, color, st.format.normalized()) {
		st.ensureSignals()
		st.syncResolved(color, native, true)
		st.normalizeDraftResolved(color, native)
		st.bump()
		return false
	}
	return true
}
