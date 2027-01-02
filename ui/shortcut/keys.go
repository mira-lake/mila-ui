package shortcut

import (
	"strconv"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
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

// KbdOptions configures a single rendered keycap. Override the accessible
// label directly via Element.Label on the returned element.
type KbdOptions struct {
	// Size selects the keycap height and typography.
	Size CapSize
	// Pressed highlights the cap as actively held or triggered.
	Pressed prop.Bool
	// Muted lowers visual contrast for disabled or placeholder hints.
	Muted prop.Bool
}

var kbdRowBase = s.Of(
	s.Align(s.Center),
	s.Justify(s.Center),
	s.NoShrink(true),
)

// Kbd renders a single tactile keyboard keycap. It registers no shortcut handlers.
func Kbd[S ui.StringValue](text S, o KbdOptions) ui.Element {
	return mountKbd(capLabel(readers.String(text)), o, false, nil)
}

type capText struct {
	static string
	live   func() string
}

func capLabel(read func() string, dynamic bool, initial string) capText {
	if dynamic {
		return capText{live: read}
	}
	return capText{static: initial}
}

func mountKbd(
	text capText,
	o KbdOptions,
	decorative bool,
	parentTokens ui.Reader[*theme.Tokens],
) ui.Element {
	capBox := ui.Row().Style(kbdRowBase)
	tokReader := parentTokens
	if tokReader == nil {
		tokReader = paintutil.ObserveTheme(capBox)
	}

	sz := o.Size
	minW := sz.minWidth()
	basePadX := sz.padX()
	baseBottomBorder := float32(2)
	if sz == CapSmall {
		baseBottomBorder = 1
	}

	capBox.Style(
		s.Height(sz.height()),
		s.MinWidth(minW),
		s.Dynamic(func() s.Attr {
			tok := tokReader.Get()
			pressed := prop.ReadBool(o.Pressed)
			muted := prop.ReadBool(o.Muted)
			t := readers.Resolve(text.static, text.live)

			bg, border := tok.Surface.Inset, tok.Border.Control
			bottomBorder := baseBottomBorder
			topPad := float32(0)
			if pressed {
				bg, border = tok.Selection.SurfacePressed, tok.Selection.Border
				bottomBorder = 1
				topPad = 1
			}
			padX := basePadX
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
				widthAttr,
				s.Padding(topPad, padX, 0, padX),
				s.Radius(tok.Radius.Small),
				s.Background(bg),
				s.BorderColor(border),
				s.BorderWidth(1, 1, bottomBorder, 1),
				s.Opacity(opacity),
			)
		}),
	)

	resolveSpoken := func() string {
		if decorative {
			return ""
		}
		return shortcutcore.DefaultKbdSpokenLabel(readers.Resolve(text.static, text.live))
	}

	spokenDyn := !decorative && text.live != nil
	if decorative {
		capBox.AccessHidden(true)
	} else if spokenDyn {
		capBox.Role(ui.RoleGroup).Label(resolveSpoken)
	} else if sp := resolveSpoken(); sp != "" {
		capBox.Role(ui.RoleGroup).Label(sp)
	}

	weight := s.Semibold
	if sz == CapSmall {
		weight = s.Medium
	}

	capBox.Children(func() {
		lblStyle := s.Of(
			s.FontFeatures("tnum"),
			s.SingleLine(true),
			s.FontWeight(weight),
			s.FontSize(func() float32 { return sz.fontSize(*tokReader.Get()) }),
			s.TextColor(func() s.Color {
				tok := tokReader.Get()
				if prop.ReadBool(o.Muted) {
					return tok.Text.Muted
				}
				return tok.Text.Primary
			}),
		)
		var lbl ui.Element
		if text.live != nil {
			lbl = ui.Text(text.live)
		} else {
			lbl = ui.Text(text.static)
		}
		lbl.Style(lblStyle)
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

// KeysOptions configures a keycap sequence for a normalized Chord.
type KeysOptions struct {
	// Platform selects modifier glyphs, keycap order, and spoken key names.
	Platform Platform
	// Size selects the keycap height and typography.
	Size CapSize
	// Pressed renders all caps in the chord in their active depressed state.
	Pressed prop.Bool
	// LivePressed highlights held modifiers and named keys reported by the window.
	// For code-only events, supply Pressed from the host input handler.
	LivePressed bool
	// Muted lowers contrast for disabled bindings.
	Muted prop.Bool
	// EmptyText supplies optional fallback text when the chord is unassigned.
	// When empty, unassigned chords render localized "Unassigned" text only if ShowEmpty is true.
	EmptyText prop.Text
	// ShowEmpty renders localized "Unassigned" text when the chord is unassigned and EmptyText is empty.
	ShowEmpty bool
}

type keyCapEntry struct {
	label  string
	modBit shortcutcore.Modifiers
	key    ui.Key
}

// Keys renders the ordered platform keycaps of chord as a single accessible group.
func Keys[V ChordSource](chord V, o KeysOptions) ui.Element {
	return mountKeys(chord, o)
}

func mountKeys(chord any, o KeysOptions) ui.Element {
	readChord, _, _ := readers.LiveSource[Chord](chord)
	return mountKeyCaps(readChord, o, false, nil)
}

func mountKeyCaps(
	readChord func() Chord,
	o KeysOptions,
	decorative bool,
	parentTokens ui.Reader[*theme.Tokens],
) ui.Element {
	return mountKeyCapsForEnv(readChord, o, decorative, parentTokens, hostEnv())
}

func mountKeyCapsForEnv(
	readChord func() Chord,
	o KeysOptions,
	decorative bool,
	parentTokens ui.Reader[*theme.Tokens],
	env shortcutcore.HostEnv,
) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	normMemo := ui.NewMemoFunc(func() *Chord {
		return new(readChord().Normalized())
	}, func(a, b *Chord) bool { return *a == *b })

	resolveEmptyLabel := func() string {
		if empty := prop.ReadText(o.EmptyText); empty != "" {
			return empty
		}
		if o.ShowEmpty {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "shortcutUnassigned", nil)
		}
		return ""
	}

	capGap := float32(5)
	if o.Size == CapSmall {
		capGap = 4
	}
	group := ui.Row().Style(
		s.Align(s.Center),
		s.NoShrink(true),
		s.Gap(func() float32 {
			if normMemo.Get().IsZero() {
				return 0
			}
			return capGap
		}),
	)

	tokReader := parentTokens
	if tokReader == nil {
		tokReader = paintutil.ObserveTheme(group)
	}
	var effDisabled ui.Reader[bool]
	if o.LivePressed && parentTokens == nil {
		effDisabled = observeDisabled(group)
	}

	if decorative {
		group.AccessHidden(true)
	} else {
		group.Role(ui.RoleGroup).
			AccessHidden(func() bool {
				return normMemo.Get().IsZero() && resolveEmptyLabel() == ""
			}).
			Label(func() string {
				n := *normMemo.Get()
				if n.IsZero() {
					return resolveEmptyLabel()
				}
				return toCoreChord(n).Spoken(toCorePlatform(o.Platform), env)
			})
	}

	type caps struct {
		keys    []string
		entries map[string]keyCapEntry
	}
	capsMemo := ui.NewMemoFunc(func() *caps {
		n := *normMemo.Get()
		if n.IsZero() {
			return &caps{}
		}
		var buf [5]shortcutcore.KeyCapItem
		items := shortcutcore.AppendKeyCaps(buf[:0], toCoreChord(n), 0, false, toCorePlatform(o.Platform), env)
		out := &caps{keys: make([]string, len(items)), entries: make(map[string]keyCapEntry, len(items))}
		for i, item := range items {
			id := "key:" + item.Label
			if item.ModBit != 0 {
				id = "mod:" + strconv.Itoa(int(fromCoreMods(item.ModBit))) + ":" + item.Label
			}
			out.keys[i] = id
			out.entries[id] = keyCapEntry{
				label:  item.Label,
				modBit: item.ModBit,
				key:    n.Key,
			}
		}
		return out
	}, nil)

	group.Children(func() {
		ui.Show(func() bool {
			return normMemo.Get().IsZero() && resolveEmptyLabel() != ""
		}, func() {
			ui.Text(resolveEmptyLabel).Style(
				s.SingleLine(true),
				paintutil.Caption(tokReader),
			).AccessHidden(true)
		})

		mount.ForStrings(func() []string { return capsMemo.Get().keys }, func(id string) {
			item := capsMemo.Peek().entries[id]
			pressed := o.Pressed
			if o.LivePressed {
				pressed = func() bool {
					if prop.ReadBool(o.Pressed) {
						return true
					}
					if winHidden.Get() || !winActive.Get() || (effDisabled != nil && effDisabled.Get()) {
						return false
					}
					if item.modBit != 0 {
						return shortcutcore.LogicalModifiers(toCoreMods(c.Modifiers()), env)&item.modBit != 0
					}
					return c.KeyDown(capsMemo.Get().entries[id].key)
				}
			}
			mountKbd(capText{static: item.label}, KbdOptions{
				Size:    o.Size,
				Muted:   o.Muted,
				Pressed: pressed,
			}, true, tokReader)
		})
	})

	return group
}
