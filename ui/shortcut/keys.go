package shortcut

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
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

func (s CapSize) height() float32 {
	if s == CapSmall {
		return 18
	}
	return 24
}

func (s CapSize) minWidth() float32 {
	if s == CapSmall {
		return 18
	}
	return 28
}

func (s CapSize) padX() float32 {
	if s == CapSmall {
		return 4
	}
	return 7
}

func (s CapSize) radius() float32 {
	if s == CapSmall {
		return 3
	}
	return 6
}

func (s CapSize) fontSize() float32 {
	if s == CapSmall {
		return 10
	}
	return theme.FontCaption
}

// KbdOptions configures a single rendered keycap.
type KbdOptions struct {
	Size CapSize
	// Pressed highlights the cap as actively held or triggered.
	Pressed bool
	// Muted lowers visual contrast for disabled or placeholder hints.
	Muted bool
	// SpokenLabel overrides the accessible label when text is a symbol such as "⇧" or "⌘".
	SpokenLabel string
}

// Kbd renders a single tactile keyboard keycap. It registers no shortcut handlers.
func Kbd(c *ui.Context, text string, o KbdOptions) ui.Element {
	return renderKbd(c, text, o, false)
}

func renderKbd(c *ui.Context, text string, o KbdOptions, decorative bool) ui.Element {
	t := c.Theme()
	bg := ui.Hex("#fffdf9")
	border := ui.Hex("#c8c3b6")
	if t.Dark {
		bg = t.SurfacePressed
		border = ui.Hex("#4d4c45")
	}
	fg := t.Text
	bottomBorder := float32(2)
	weight := 600
	if o.Size == CapSmall {
		bg = t.SurfaceHover.Alpha(0.45)
		border = t.Border
		bottomBorder = 1
		weight = 500
	}
	topPad := float32(0)
	if o.Pressed {
		accent := theme.EmphasisColor(c, ui.Color{})
		bg = accent.Alpha(0.20)
		border = accent
		bottomBorder = 1
		topPad = 1
	}
	if o.Muted {
		fg = t.TextMuted
	}

	padX := o.Size.padX()
	capBox := ui.Row(c).
		Height(o.Size.height()).
		MinWidth(o.Size.minWidth()).
		Padding(topPad, padX, 0, padX).
		Radius(o.Size.radius()).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Shrink(0).
		Background(bg).
		Border(1, border).
		BorderWidth(1, 1, bottomBorder, 1)
	// A single glyph has a stable slot, independent of the font's advance width.
	// Named keys keep their horizontal padding and expand to fit their text.
	if utf8.RuneCountInString(text) == 1 {
		capBox.Width(o.Size.minWidth()).Padding(topPad, 0, 0, 0)
	}

	spoken := o.SpokenLabel
	if spoken == "" && !decorative {
		spoken = defaultKbdSpokenLabel(text)
	}
	if o.Muted {
		capBox.Opacity(0.65)
	}
	if decorative {
		capBox.AccessHidden(true)
	} else if spoken != "" {
		capBox.Role(ui.RoleGroup).Label(spoken)
	}

	capBox.Children(func() {
		lbl := ui.Text(c, text).
			FontSize(o.Size.fontSize()).
			FontWeight(weight).
			FontFeatures("tnum").
			TextColor(fg).
			SingleLine()
		if decorative || spoken != "" {
			lbl.AccessHidden(true)
		}
	})
	return capBox
}

func defaultKbdSpokenLabel(text string) string {
	switch text {
	case "⌘":
		return "Command"
	case "⌥":
		return "Option"
	case "⌃", "Ctrl":
		return "Control"
	case "⇧":
		return "Shift"
	case "⏎", "↵", "⌤":
		return "Enter"
	case "⎋", "Esc":
		return "Escape"
	case "⌫":
		return "Backspace"
	case "⌦", "Del":
		return "Delete"
	case "⇥":
		return "Tab"
	case "←":
		return "Left Arrow"
	case "→":
		return "Right Arrow"
	case "↑":
		return "Up Arrow"
	case "↓":
		return "Down Arrow"
	case "Ins":
		return "Insert"
	case "PgUp":
		return "Page Up"
	case "PgDn":
		return "Page Down"
	}
	return ""
}

// KeysOptions configures a keycap sequence for a normalized Chord.
type KeysOptions struct {
	Platform Platform
	Size     CapSize
	// Pressed renders all caps in the chord in their active depressed state.
	Pressed bool
	// LivePressed highlights individual modifier and key caps while physically held on the keyboard.
	LivePressed bool
	// Muted lowers contrast for disabled bindings.
	Muted bool
	// EmptyText supplies optional fallback text when the chord is unassigned.
	// When empty, unassigned chords render localized "Unassigned" text only if ShowEmpty is true.
	EmptyText string
	ShowEmpty bool
}

// Keys renders the ordered platform keycaps of chord as a single accessible group.
func Keys(c *ui.Context, chord Chord, o KeysOptions) ui.Element {
	n := chord.Normalized()
	if n.IsZero() {
		empty := o.EmptyText
		if empty == "" && o.ShowEmpty {
			empty = i18n.Text(c, "shortcutUnassigned", nil)
		}
		row := ui.Row(c).AlignItems(ui.Center).Shrink(0)
		if empty != "" {
			row.Role(ui.RoleGroup).Label(empty).Children(func() {
				ui.Text(c, empty).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine().AccessHidden(true)
			})
		}
		return row
	}

	eff := o.Platform.Effective()
	mods := logicalModifiers(n.Modifiers)

	var heldMods ui.Modifiers
	keyHeld := false
	if o.LivePressed && !c.WindowHidden() {
		heldMods = logicalModifiers(c.Modifiers())
		keyHeld = c.KeyDown(n.Key)
	}

	spoken := n.Spoken(o.Platform)
	capGap := float32(5)
	if o.Size == CapSmall {
		capGap = 4
	}
	group := ui.Row(c).Gap(capGap).AlignItems(ui.Center).Shrink(0).Role(ui.RoleGroup).Label(spoken)
	group.Children(func() {
		for _, m := range modifierNames {
			if mods&m.bit != 0 {
				c.Key(m.bit)
				renderKbd(c, m.cap(eff), KbdOptions{
					Size: o.Size, Pressed: o.Pressed || heldMods&m.bit != 0, Muted: o.Muted,
				}, true)
			}
		}
		c.Key("key")
		renderKbd(c, KeyCap(n.Key, eff), KbdOptions{
			Size: o.Size, Pressed: o.Pressed || keyHeld, Muted: o.Muted,
		}, true)
	})
	return group
}
