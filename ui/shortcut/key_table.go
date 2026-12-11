package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

var uiKeyToCore, coreKeyToUI = func() ([ui.KeyForward + 1]shortcutcore.Key, [shortcutcore.KeyForward + 1]ui.Key) {
	var toCore [ui.KeyForward + 1]shortcutcore.Key
	var toUI [shortcutcore.KeyForward + 1]ui.Key
	bind := func(uk ui.Key, ck shortcutcore.Key) {
		toCore[uk] = ck
		toUI[ck] = uk
	}
	for i := range 26 {
		bind(ui.KeyA+ui.Key(i), shortcutcore.KeyA+shortcutcore.Key(i))
	}
	for i := range 10 {
		bind(ui.Key0+ui.Key(i), shortcutcore.Key0+shortcutcore.Key(i))
	}
	for i := range 12 {
		bind(ui.KeyF1+ui.Key(i), shortcutcore.KeyF1+shortcutcore.Key(i))
	}
	for _, pair := range [...]struct {
		u ui.Key
		c shortcutcore.Key
	}{
		{ui.KeyEnter, shortcutcore.KeyEnter},
		{ui.KeyEscape, shortcutcore.KeyEscape},
		{ui.KeyBackspace, shortcutcore.KeyBackspace},
		{ui.KeyTab, shortcutcore.KeyTab},
		{ui.KeySpace, shortcutcore.KeySpace},
		{ui.KeyDelete, shortcutcore.KeyDelete},
		{ui.KeyInsert, shortcutcore.KeyInsert},
		{ui.KeyHome, shortcutcore.KeyHome},
		{ui.KeyEnd, shortcutcore.KeyEnd},
		{ui.KeyPageUp, shortcutcore.KeyPageUp},
		{ui.KeyPageDown, shortcutcore.KeyPageDown},
		{ui.KeyLeft, shortcutcore.KeyLeft},
		{ui.KeyRight, shortcutcore.KeyRight},
		{ui.KeyUp, shortcutcore.KeyUp},
		{ui.KeyDown, shortcutcore.KeyDown},
		{ui.KeyMinus, shortcutcore.KeyMinus},
		{ui.KeyEqual, shortcutcore.KeyEqual},
		{ui.KeyComma, shortcutcore.KeyComma},
		{ui.KeyPeriod, shortcutcore.KeyPeriod},
		{ui.KeySlash, shortcutcore.KeySlash},
		{ui.KeySemicolon, shortcutcore.KeySemicolon},
		{ui.KeyQuote, shortcutcore.KeyQuote},
		{ui.KeyBracketLeft, shortcutcore.KeyBracketLeft},
		{ui.KeyBracketRight, shortcutcore.KeyBracketRight},
		{ui.KeyBackslash, shortcutcore.KeyBackslash},
		{ui.KeyBackquote, shortcutcore.KeyBackquote},
		{ui.KeyContextMenu, shortcutcore.KeyContextMenu},
		{ui.KeyBack, shortcutcore.KeyBack},
		{ui.KeyForward, shortcutcore.KeyForward},
	} {
		bind(pair.u, pair.c)
	}
	return toCore, toUI
}()

func toCoreKey(key ui.Key) shortcutcore.Key {
	if int(key) < len(uiKeyToCore) {
		return uiKeyToCore[key]
	}
	return shortcutcore.KeyUnknown
}

func fromCoreKey(key shortcutcore.Key) ui.Key {
	if int(key) < len(coreKeyToUI) {
		return coreKeyToUI[key]
	}
	return ui.KeyUnknown
}

func toCoreMods(mods ui.Modifiers) shortcutcore.Modifiers {
	var out shortcutcore.Modifiers
	if mods&ui.Shift != 0 {
		out |= shortcutcore.ModShift
	}
	if mods&ui.Ctrl != 0 {
		out |= shortcutcore.ModCtrl
	}
	if mods&ui.Alt != 0 {
		out |= shortcutcore.ModAlt
	}
	if mods&ui.Super != 0 {
		out |= shortcutcore.ModSuper
	}
	return out
}

func fromCoreMods(mods shortcutcore.Modifiers) ui.Modifiers {
	var out ui.Modifiers
	if mods&shortcutcore.ModShift != 0 {
		out |= ui.Shift
	}
	if mods&shortcutcore.ModCtrl != 0 {
		out |= ui.Ctrl
	}
	if mods&shortcutcore.ModAlt != 0 {
		out |= ui.Alt
	}
	if mods&shortcutcore.ModSuper != 0 {
		out |= ui.Super
	}
	return out
}

func toCorePlatform(p Platform) shortcutcore.Platform {
	switch p {
	case PlatformStandard:
		return shortcutcore.PlatformStandard
	case PlatformMac:
		return shortcutcore.PlatformMac
	default:
		return shortcutcore.PlatformAuto
	}
}

func fromCorePlatform(p shortcutcore.Platform) Platform {
	switch p {
	case shortcutcore.PlatformMac:
		return PlatformMac
	case shortcutcore.PlatformStandard:
		return PlatformStandard
	default:
		return PlatformAuto
	}
}

func toCoreChord(c Chord) shortcutcore.Chord {
	return shortcutcore.Chord{Modifiers: toCoreMods(c.Modifiers), Key: toCoreKey(c.Key)}
}

func fromCoreChord(c shortcutcore.Chord) Chord {
	return Chord{Modifiers: fromCoreMods(c.Modifiers), Key: fromCoreKey(c.Key)}
}

func toCoreInputKind(kind ui.InputKind) shortcutcore.InputKind {
	switch kind {
	case ui.InputKeyDown:
		return shortcutcore.InputKeyDown
	case ui.InputKeyUp:
		return shortcutcore.InputKeyUp
	case ui.InputCompose:
		return shortcutcore.InputCompose
	case ui.InputText:
		return shortcutcore.InputText
	case ui.InputCommand:
		return shortcutcore.InputCommand
	default:
		return shortcutcore.InputOther
	}
}

func toCoreInputEvent(ev ui.InputEvent) shortcutcore.InputEvent {
	return shortcutcore.InputEvent{
		Kind:        toCoreInputKind(ev.Kind),
		Mods:        toCoreMods(ev.Mods),
		UnknownMods: ev.Mods&^knownModifiers != 0,
		Key:         toCoreKey(ev.Key),
		PhysicalKey: toCoreKey(ev.PhysicalKey),
		Code:        shortcutcore.KeyCode(ev.Code),
		Repeat:      ev.Repeat,
		Text:        ev.Text,
	}
}

// KeyCap returns the compact visual cap label for key on platform.
func KeyCap(key ui.Key, platform Platform) string {
	return shortcutcore.KeyCap(toCoreKey(key), toCorePlatform(platform), hostEnv())
}

// KeySpoken returns a screen-reader friendly English key name for key.
func KeySpoken(key ui.Key) string {
	return shortcutcore.KeySpoken(toCoreKey(key))
}
