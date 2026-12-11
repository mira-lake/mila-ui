package shortcut

import (
	"slices"
	"strconv"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapSize controls the visual height and typography of rendered keycaps.
type CapSize uint8

const (
	// CapMedium renders standard 24 DIP keycaps for settings rows and recorders.
	CapMedium CapSize = iota
	// CapSmall renders flat 18 DIP keycaps for menus, palettes, and inline hints.
	CapSmall
)

func (sz CapSize) height() float32 {
	if sz == CapSmall {
		return 18
	}
	return 24
}

func (sz CapSize) minWidth() float32 {
	if sz == CapSmall {
		return 18
	}
	return 28
}

func (sz CapSize) padX() float32 {
	if sz == CapSmall {
		return 4
	}
	return 7
}

func (sz CapSize) fontSize(tok theme.Tokens) float32 {
	if sz == CapSmall {
		return max(float32(9.5), tok.Typography.Micro-1)
	}
	return tok.Typography.Caption
}

// KbdOptions configures a single rendered keycap. Whenever a *Func field is
// non-nil, it overrides its corresponding static field reactively.
type KbdOptions struct {
	Size     CapSize
	SizeFunc func() CapSize
	// Pressed highlights the cap as actively held or triggered.
	Pressed     bool
	PressedFunc func() bool
	// Muted lowers visual contrast for disabled or placeholder hints.
	Muted     bool
	MutedFunc func() bool
	// SpokenLabel overrides the accessible label when text is a symbol such as "⇧" or "⌘".
	SpokenLabel     string
	SpokenLabelFunc func() string
}

var kbdRowBase = s.Of(
	s.Align(s.Center),
	s.Justify(s.Center),
	s.NoShrink(true),
)

// Kbd renders a single tactile keyboard keycap. It registers no shortcut handlers.
func Kbd[S ui.StringValue](text S, o KbdOptions) ui.Element {
	readText, textDyn, _ := stringSource(text)
	return renderKbd(readText, textDyn, o, false, nil)
}

func renderKbd(
	readText func() string,
	textDyn bool,
	o KbdOptions,
	decorative bool,
	parentTokens ui.Reader[*theme.Tokens],
) ui.Element {
	readSize := func() CapSize {
		if o.SizeFunc != nil {
			return o.SizeFunc()
		}
		return o.Size
	}
	readPressed := func() bool {
		if o.PressedFunc != nil {
			return o.PressedFunc()
		}
		return o.Pressed
	}
	readMuted := func() bool {
		if o.MutedFunc != nil {
			return o.MutedFunc()
		}
		return o.Muted
	}
	readSpokenOpt := func() string {
		if o.SpokenLabelFunc != nil {
			return o.SpokenLabelFunc()
		}
		return o.SpokenLabel
	}

	capBox := ui.Row().Style(kbdRowBase)
	tokReader := parentTokens
	if tokReader == nil {
		probe := attachDisabledProbe(capBox, false, nil, nil)
		tokReader = probe.Tokens()
	}

	capBox.Style(s.Dynamic(func() s.Attr {
		tok := tokReader.Get()
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		sz := readSize()
		pressed := readPressed()
		muted := readMuted()
		t := readText()

		bg, border := tok.Surface.Inset, tok.Border.Control
		bottomBorder := float32(2)
		if sz == CapSmall {
			bottomBorder = 1
		}
		topPad := float32(0)
		if pressed {
			bg, border = tok.Selection.SurfacePressed, tok.Selection.Border
			bottomBorder = 1
			topPad = 1
		}
		minW := sz.minWidth()
		padX := sz.padX()
		widthAttr := s.Width(s.Auto)
		if utf8.RuneCountInString(t) == 1 {
			widthAttr = s.Width(minW)
			padX = 0
		}
		opacity := float32(1)
		if muted {
			opacity = 0.65
		}
		return s.Of(
			s.Height(sz.height()),
			s.MinWidth(minW),
			widthAttr,
			s.Padding(topPad, padX, 0, padX),
			s.Radius(tok.Radius.Small),
			s.Background(bg),
			s.BorderColor(border),
			s.BorderWidth(1, 1, bottomBorder, 1),
			s.Opacity(opacity),
		)
	}))

	resolveSpoken := func() string {
		if decorative {
			return ""
		}
		if sp := readSpokenOpt(); sp != "" {
			return sp
		}
		return shortcutcore.DefaultKbdSpokenLabel(readText())
	}

	spokenDyn := !decorative && (textDyn || o.SpokenLabelFunc != nil)
	if decorative {
		capBox.AccessHidden(true)
	} else if spokenDyn {
		capBox.Role(ui.RoleGroup).Label(resolveSpoken)
	} else if sp := resolveSpoken(); sp != "" {
		capBox.Role(ui.RoleGroup).Label(sp)
	}

	capBox.Children(func() {
		lblStyle := s.Of(
			s.FontFeatures("tnum"),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokReader.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				sz := readSize()
				fg := tok.Text.Primary
				if readMuted() {
					fg = tok.Text.Muted
				}
				weight := s.Semibold
				if sz == CapSmall {
					weight = s.Medium
				}
				return s.Of(
					s.FontSize(sz.fontSize(*tok)),
					s.FontWeight(weight),
					s.TextColor(fg),
				)
			}),
		)
		var lbl ui.Element
		if textDyn {
			lbl = ui.Text(readText).Style(lblStyle)
		} else {
			lbl = ui.Text(readText()).Style(lblStyle)
		}
		if decorative {
			lbl.AccessHidden(true)
		} else if spokenDyn {
			lbl.AccessHidden(func() bool { return resolveSpoken() != "" })
		} else if resolveSpoken() != "" {
			lbl.AccessHidden(true)
		}
	})
	return capBox
}

// KeysOptions configures a keycap sequence for a normalized Chord. Whenever a
// *Func field is non-nil, it overrides its corresponding static field reactively.
type KeysOptions struct {
	Platform     Platform
	PlatformFunc func() Platform
	Size         CapSize
	SizeFunc     func() CapSize
	// Pressed renders all caps in the chord in their active depressed state.
	Pressed     bool
	PressedFunc func() bool
	// LivePressed highlights individual modifier and key caps while physically held on the keyboard.
	LivePressed     bool
	LivePressedFunc func() bool
	// Muted lowers contrast for disabled bindings.
	Muted     bool
	MutedFunc func() bool
	// EmptyText supplies optional fallback text when the chord is unassigned.
	// When empty, unassigned chords render localized "Unassigned" text only if ShowEmpty is true.
	EmptyText     string
	EmptyTextFunc func() string
	ShowEmpty     bool
	ShowEmptyFunc func() bool
}

type keyCapEntry struct {
	id     string
	label  string
	modBit shortcutcore.Modifiers
	key    ui.Key
}

// Keys renders the ordered platform keycaps of chord as a single accessible group.
func Keys[V ChordSource](chord V, o KeysOptions) ui.Element {
	readChord, _, _ := chordSource(chord)
	return renderKeys(readChord, o, false, nil)
}

func renderKeys(
	readChord func() Chord,
	o KeysOptions,
	decorative bool,
	parentTokens ui.Reader[*theme.Tokens],
) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	readPlatform := func() Platform {
		if o.PlatformFunc != nil {
			return o.PlatformFunc()
		}
		return o.Platform
	}
	readSize := func() CapSize {
		if o.SizeFunc != nil {
			return o.SizeFunc()
		}
		return o.Size
	}
	readPressed := func() bool {
		if o.PressedFunc != nil {
			return o.PressedFunc()
		}
		return o.Pressed
	}
	readLivePressed := func() bool {
		if o.LivePressedFunc != nil {
			return o.LivePressedFunc()
		}
		return o.LivePressed
	}
	readMuted := func() bool {
		if o.MutedFunc != nil {
			return o.MutedFunc()
		}
		return o.Muted
	}
	readEmptyText := func() string {
		if o.EmptyTextFunc != nil {
			return o.EmptyTextFunc()
		}
		return o.EmptyText
	}
	readShowEmpty := func() bool {
		if o.ShowEmptyFunc != nil {
			return o.ShowEmptyFunc()
		}
		return o.ShowEmpty
	}

	normMemo := ui.NewMemo(func() Chord {
		return readChord().Normalized()
	})

	resolveEmptyLabel := func() string {
		if empty := readEmptyText(); empty != "" {
			return empty
		}
		if readShowEmpty() {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutUnassigned", nil)
		}
		return ""
	}

	group := ui.Row().Style(
		s.Align(s.Center),
		s.NoShrink(true),
		s.Gap(func() float32 {
			if normMemo.Get().IsZero() {
				return 0
			}
			if readSize() == CapSmall {
				return 4
			}
			return 5
		}),
	)

	var probe *disabledProbe
	tokReader := parentTokens
	if tokReader == nil {
		probe = attachDisabledProbe(group, true, nil, nil)
		tokReader = probe.Tokens()
	}

	if decorative {
		group.AccessHidden(true)
	} else {
		group.Role(ui.RoleGroup).
			AccessHidden(func() bool {
				return normMemo.Get().IsZero() && resolveEmptyLabel() == ""
			}).
			Label(func() string {
				n := normMemo.Get()
				if n.IsZero() {
					return resolveEmptyLabel()
				}
				return toCoreChord(n).Spoken(toCorePlatform(readPlatform()), hostEnv())
			})
	}

	capsMemo := ui.NewMemoFunc(func() []keyCapEntry {
		n := normMemo.Get()
		if n.IsZero() {
			return nil
		}
		var buf [5]shortcutcore.KeyCapItem
		items := shortcutcore.AppendKeyCaps(buf[:0], toCoreChord(n), 0, false, toCorePlatform(readPlatform()), hostEnv())
		out := make([]keyCapEntry, len(items))
		for i, item := range items {
			id := "key:" + item.Label
			if item.ModBit != 0 {
				id = "mod:" + strconv.Itoa(int(fromCoreMods(item.ModBit))) + ":" + item.Label
			}
			out[i] = keyCapEntry{
				id:     id,
				label:  item.Label,
				modBit: item.ModBit,
				key:    n.Key,
			}
		}
		return out
	}, slices.Equal)

	group.Children(func() {
		ui.Show(func() bool {
			return normMemo.Get().IsZero() && resolveEmptyLabel() != ""
		}, func() {
			ui.Text(resolveEmptyLabel).Style(
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokReader.Get()
					if tok == nil {
						tok = theme.TokensPtrFor(nil)
					}
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Text.Muted),
					)
				}),
			).AccessHidden(true)
		})

		ui.For(capsMemo, func(item keyCapEntry) string { return item.id }, func(item keyCapEntry) {
			renderKbd(func() string { return item.label }, false, KbdOptions{
				SizeFunc: readSize,
				MutedFunc: func() bool {
					return readMuted()
				},
				PressedFunc: func() bool {
					if readPressed() {
						return true
					}
					if !readLivePressed() || winHidden.Get() || !winActive.Get() || (probe != nil && probe.Get()) {
						return false
					}
					if item.modBit != 0 {
						return toCoreMods(c.Modifiers())&item.modBit != 0
					}
					return c.KeyDown(item.key)
				},
			}, true, tokReader)
		})
	})

	return group
}
