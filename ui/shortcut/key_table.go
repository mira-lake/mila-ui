package shortcut

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

func keyFromCode(code ui.KeyCode) ui.Key {
	if code >= ui.CodeKeyA && code <= ui.CodeKeyZ {
		return ui.KeyA + ui.Key(code-ui.CodeKeyA)
	}
	if code >= ui.CodeDigit1 && code <= ui.CodeDigit9 {
		return ui.Key1 + ui.Key(code-ui.CodeDigit1)
	}
	if code >= ui.CodeNumpad1 && code <= ui.CodeNumpad9 {
		return ui.Key1 + ui.Key(code-ui.CodeNumpad1)
	}
	if code == ui.CodeDigit0 || code == ui.CodeNumpad0 {
		return ui.Key0
	}
	if code >= ui.CodeF1 && code <= ui.CodeF12 {
		return ui.KeyF1 + ui.Key(code-ui.CodeF1)
	}
	switch code {
	case ui.CodeEnter, ui.CodeNumpadEnter:
		return ui.KeyEnter
	case ui.CodeEscape:
		return ui.KeyEscape
	case ui.CodeBackspace:
		return ui.KeyBackspace
	case ui.CodeTab:
		return ui.KeyTab
	case ui.CodeSpace:
		return ui.KeySpace
	case ui.CodeMinus, ui.CodeNumpadSubtract:
		return ui.KeyMinus
	case ui.CodeEqual, ui.CodeNumpadEqual, ui.CodeNumpadAdd:
		return ui.KeyEqual
	case ui.CodeBracketLeft:
		return ui.KeyBracketLeft
	case ui.CodeBracketRight:
		return ui.KeyBracketRight
	case ui.CodeBackslash:
		return ui.KeyBackslash
	case ui.CodeSemicolon:
		return ui.KeySemicolon
	case ui.CodeQuote:
		return ui.KeyQuote
	case ui.CodeBackquote:
		return ui.KeyBackquote
	case ui.CodeComma:
		return ui.KeyComma
	case ui.CodePeriod, ui.CodeNumpadDecimal:
		return ui.KeyPeriod
	case ui.CodeSlash, ui.CodeNumpadDivide:
		return ui.KeySlash
	case ui.CodeDelete:
		return ui.KeyDelete
	case ui.CodeInsert:
		return ui.KeyInsert
	case ui.CodeHome:
		return ui.KeyHome
	case ui.CodeEnd:
		return ui.KeyEnd
	case ui.CodePageUp:
		return ui.KeyPageUp
	case ui.CodePageDown:
		return ui.KeyPageDown
	case ui.CodeArrowLeft:
		return ui.KeyLeft
	case ui.CodeArrowRight:
		return ui.KeyRight
	case ui.CodeArrowUp:
		return ui.KeyUp
	case ui.CodeArrowDown:
		return ui.KeyDown
	case ui.CodeContextMenu:
		return ui.KeyContextMenu
	}
	return ui.KeyUnknown
}

// A named key's storage token and cap are accepted by the
// parser. Keep additional aliases here with their display and storage forms.
var namedKeys = [ui.KeyForward + 1]struct {
	token, cap, macCap, spoken, aliases string
}{
	ui.KeyEnter:        {"Enter", "↵", "", "", "return"},
	ui.KeyEscape:       {"Escape", "Esc", "⎋", "", ""},
	ui.KeyBackspace:    {"Backspace", "⌫", "", "", ""},
	ui.KeyTab:          {"Tab", "⇥", "", "", ""},
	ui.KeySpace:        {"Space", "", "", "", "spacebar"},
	ui.KeyDelete:       {"Delete", "Del", "⌦", "", ""},
	ui.KeyInsert:       {"Insert", "Ins", "", "", ""},
	ui.KeyHome:         {"Home", "", "", "", ""},
	ui.KeyEnd:          {"End", "", "", "", ""},
	ui.KeyPageUp:       {"PageUp", "PgUp", "", "Page Up", ""},
	ui.KeyPageDown:     {"PageDown", "PgDn", "", "Page Down", ""},
	ui.KeyLeft:         {"ArrowLeft", "←", "", "Left Arrow", "left"},
	ui.KeyRight:        {"ArrowRight", "→", "", "Right Arrow", "right"},
	ui.KeyUp:           {"ArrowUp", "↑", "", "Up Arrow", "up"},
	ui.KeyDown:         {"ArrowDown", "↓", "", "Down Arrow", "down"},
	ui.KeyMinus:        {"Minus", "-", "", "", "_"},
	ui.KeyEqual:        {"Equal", "=", "", "Equals", "+ plus"},
	ui.KeyComma:        {"Comma", ",", "", "", ""},
	ui.KeyPeriod:       {"Period", ".", "", "", "dot"},
	ui.KeySlash:        {"Slash", "/", "", "", "?"},
	ui.KeySemicolon:    {"Semicolon", ";", "", "", ":"},
	ui.KeyQuote:        {"Quote", "'", "", "", `" apostrophe`},
	ui.KeyBracketLeft:  {"BracketLeft", "[", "", "Left Bracket", "lbracket"},
	ui.KeyBracketRight: {"BracketRight", "]", "", "Right Bracket", "rbracket"},
	ui.KeyBackslash:    {"Backslash", `\`, "", "", ""},
	ui.KeyBackquote:    {"Backquote", "`", "", "", "~ grave backtick"},
	ui.KeyContextMenu:  {"ContextMenu", "Menu", "", "Context Menu", ""},
	ui.KeyBack:         {"BrowserBack", "Back", "", "Back", ""},
	ui.KeyForward:      {"BrowserForward", "Forward", "", "Forward", ""},
}

func basicKeyName(key ui.Key) string {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0' + key - ui.Key0))
	case IsFunctionKey(key):
		return "F" + strconv.Itoa(int(key-ui.KeyF1)+1)
	}
	return ""
}

// KeyCap returns the compact visual cap label for key on platform.
func KeyCap(key ui.Key, platform Platform) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= ui.Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "?"
	}
	names := namedKeys[key]
	if names.macCap != "" && platform.Effective() == PlatformMac {
		return names.macCap
	}
	if names.cap != "" {
		return names.cap
	}
	return names.token
}

// KeySpoken returns a screen-reader friendly English key name for key.
func KeySpoken(key ui.Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	if key >= ui.Key(len(namedKeys)) || namedKeys[key].token == "" {
		return "Key"
	}
	if spoken := namedKeys[key].spoken; spoken != "" {
		return spoken
	}
	return namedKeys[key].token
}

func canonicalKeyName(key ui.Key) string {
	if name := basicKeyName(key); name != "" {
		return name
	}
	return namedKeys[key].token // The chord is already normalized.
}

var parsedKeys = func() map[string]ui.Key {
	keys := make(map[string]ui.Key)
	for k := ui.Key(1); k < ui.Key(len(namedKeys)); k++ {
		names := namedKeys[k]
		for _, name := range []string{basicKeyName(k), names.token, names.cap, names.macCap} {
			if name != "" {
				keys[strings.ToLower(name)] = k
			}
		}
		for _, alias := range strings.Fields(names.aliases) {
			keys[alias] = k
		}
	}
	return keys
}()

func parseKeyToken(tok string) (ui.Key, bool) {
	key, ok := parsedKeys[tok]
	return key, ok
}
