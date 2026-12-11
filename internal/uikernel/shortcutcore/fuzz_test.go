package shortcutcore

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

const oracleKnownModifiers = ModShift | ModCtrl | ModAlt | ModSuper

// Independent test-only literal key-token table (not derived from namedKeys or parsedKeys).
var oracleKeyTokens = func() map[string]Key {
	m := map[string]Key{
		"enter":          KeyEnter,
		"↵":              KeyEnter,
		"return":         KeyEnter,
		"escape":         KeyEscape,
		"esc":            KeyEscape,
		"⎋":              KeyEscape,
		"backspace":      KeyBackspace,
		"⌫":              KeyBackspace,
		"tab":            KeyTab,
		"⇥":              KeyTab,
		"space":          KeySpace,
		"spacebar":       KeySpace,
		"delete":         KeyDelete,
		"del":            KeyDelete,
		"⌦":              KeyDelete,
		"insert":         KeyInsert,
		"ins":            KeyInsert,
		"home":           KeyHome,
		"end":            KeyEnd,
		"pageup":         KeyPageUp,
		"pgup":           KeyPageUp,
		"pagedown":       KeyPageDown,
		"pgdn":           KeyPageDown,
		"arrowleft":      KeyLeft,
		"←":              KeyLeft,
		"left":           KeyLeft,
		"arrowright":     KeyRight,
		"→":              KeyRight,
		"right":          KeyRight,
		"arrowup":        KeyUp,
		"↑":              KeyUp,
		"up":             KeyUp,
		"arrowdown":      KeyDown,
		"↓":              KeyDown,
		"down":           KeyDown,
		"minus":          KeyMinus,
		"-":              KeyMinus,
		"_":              KeyMinus,
		"equal":          KeyEqual,
		"=":              KeyEqual,
		"+":              KeyEqual,
		"plus":           KeyEqual,
		"comma":          KeyComma,
		",":              KeyComma,
		"period":         KeyPeriod,
		".":              KeyPeriod,
		"dot":            KeyPeriod,
		"slash":          KeySlash,
		"/":              KeySlash,
		"?":              KeySlash,
		"semicolon":      KeySemicolon,
		";":              KeySemicolon,
		":":              KeySemicolon,
		"quote":          KeyQuote,
		"'":              KeyQuote,
		`"`:              KeyQuote,
		"apostrophe":     KeyQuote,
		"bracketleft":    KeyBracketLeft,
		"[":              KeyBracketLeft,
		"lbracket":       KeyBracketLeft,
		"bracketright":   KeyBracketRight,
		"]":              KeyBracketRight,
		"rbracket":       KeyBracketRight,
		"backslash":      KeyBackslash,
		`\`:              KeyBackslash,
		"backquote":      KeyBackquote,
		"`":              KeyBackquote,
		"~":              KeyBackquote,
		"grave":          KeyBackquote,
		"backtick":       KeyBackquote,
		"contextmenu":    KeyContextMenu,
		"menu":           KeyContextMenu,
		"browserback":    KeyBack,
		"back":           KeyBack,
		"browserforward": KeyForward,
		"forward":        KeyForward,
		"f1":             KeyF1,
		"f2":             KeyF2,
		"f3":             KeyF3,
		"f4":             KeyF4,
		"f5":             KeyF5,
		"f6":             KeyF6,
		"f7":             KeyF7,
		"f8":             KeyF8,
		"f9":             KeyF9,
		"f10":            KeyF10,
		"f11":            KeyF11,
		"f12":            KeyF12,
	}
	for i := range 26 {
		m[string(byte('a'+i))] = KeyA + Key(i)
	}
	for i := range 10 {
		m[string(byte('0'+i))] = Key0 + Key(i)
	}
	return m
}()

func oracleEffectivePlatform(plat Platform, env HostEnv) Platform {
	if plat == PlatformMac || plat == PlatformStandard {
		return plat
	}
	if env.IsMac {
		return PlatformMac
	}
	return PlatformStandard
}

func oracleLogicalToRuntime(logical Modifiers, env HostEnv) Modifiers {
	var out Modifiers
	if logical&ModShift != 0 {
		out |= ModShift
	}
	if logical&ModAlt != 0 {
		out |= ModAlt
	}
	if env.SwapCtrlSuper {
		if logical&ModCtrl != 0 {
			out |= ModSuper
		}
		if logical&ModSuper != 0 {
			out |= ModCtrl
		}
	} else {
		if logical&ModCtrl != 0 {
			out |= ModCtrl
		}
		if logical&ModSuper != 0 {
			out |= ModSuper
		}
	}
	return out
}

func oraclePrimaryModifier(plat Platform, env HostEnv) Modifiers {
	if oracleEffectivePlatform(plat, env) == PlatformMac {
		return oracleLogicalToRuntime(ModSuper, env)
	}
	return oracleLogicalToRuntime(ModCtrl, env)
}

func oracleNormalizeChord(mods Modifiers, key Key) Chord {
	mods &= oracleKnownModifiers
	if key < Key(1) || key > KeyForward {
		return Chord{}
	}
	if key == KeyTab && (mods&^ModShift) == 0 {
		return Chord{}
	}
	return Chord{Modifiers: mods, Key: key}
}

func oracleRunesFoldEqual(r1, r2 rune) bool {
	if r1 == r2 {
		return true
	}
	for f := unicode.SimpleFold(r1); f != r1; f = unicode.SimpleFold(f) {
		if f == r2 {
			return true
		}
	}
	return false
}

func oracleEqualFold(a, b string) bool {
	for len(a) > 0 && len(b) > 0 {
		ra, sa := utf8.DecodeRuneInString(a)
		rb, sb := utf8.DecodeRuneInString(b)
		if !oracleRunesFoldEqual(ra, rb) {
			return false
		}
		a, b = a[sa:], b[sb:]
	}
	return len(a) == 0 && len(b) == 0
}

func oracleScopesCollide(scopeA, scopeB string) bool {
	a := strings.TrimSpace(scopeA)
	b := strings.TrimSpace(scopeB)
	isGlobal := func(s string) bool {
		return s == "" || s == "*" || oracleEqualFold(s, "always") || oracleEqualFold(s, "global")
	}
	if isGlobal(a) || isGlobal(b) {
		return true
	}
	return oracleEqualFold(a, b)
}

// referenceParseChord is a self-contained test oracle using only test-local
// literal tables, modifier conversion, and normalization rules.
func referenceParseChord(text string, platform Platform, env HostEnv) (Chord, bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Chord{}, true
	}
	var tokens []string
	s := trimmed
	for {
		if s == "+" {
			tokens = append(tokens, s)
			break
		}
		part, rest, more := strings.Cut(s, "+")
		part = strings.TrimSpace(part)
		if part == "" {
			return Chord{}, false
		}
		for part != "" {
			r, size := utf8.DecodeRuneInString(part)
			if !strings.ContainsRune("⌃⌥⇧⌘", r) {
				tokens = append(tokens, part)
				break
			}
			tokens = append(tokens, part[:size])
			part = strings.TrimSpace(part[size:])
		}
		if !more {
			break
		}
		s = strings.TrimSpace(rest)
	}
	if len(tokens) == 0 {
		return Chord{}, false
	}
	var mods Modifiers
	var key Key
	for _, raw := range tokens {
		tok := strings.ToLower(strings.TrimSpace(raw))
		if tok == "" {
			return Chord{}, false
		}
		switch tok {
		case "mod", "primary":
			m := oraclePrimaryModifier(platform, env)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		case "ctrl", "control", "⌃":
			m := oracleLogicalToRuntime(ModCtrl, env)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		case "alt", "opt", "option", "⌥":
			if mods&ModAlt != 0 {
				return Chord{}, false
			}
			mods |= ModAlt
		case "shift", "⇧":
			if mods&ModShift != 0 {
				return Chord{}, false
			}
			mods |= ModShift
		case "super", "meta", "cmd", "command", "win", "⌘":
			m := oracleLogicalToRuntime(ModSuper, env)
			if mods&m != 0 {
				return Chord{}, false
			}
			mods |= m
		default:
			if key != KeyUnknown {
				return Chord{}, false
			}
			parsed, ok := oracleKeyTokens[tok]
			if !ok {
				return Chord{}, false
			}
			key = parsed
		}
	}
	if key == KeyUnknown {
		return Chord{}, false
	}
	ch := oracleNormalizeChord(mods, key)
	if ch.Key == KeyUnknown {
		return Chord{}, false
	}
	return ch, true
}

func FuzzChordParseAndFormatRoundTrip(f *testing.F) {
	f.Add("Ctrl+Shift+K", uint8(0), uint8(0))
	f.Add("mod+alt+shift+p", uint8(2), uint8(3))
	f.Add("⌘⇧P", uint8(2), uint8(1))
	f.Add("Ctrl++", uint8(1), uint8(0))
	f.Add("+", uint8(0), uint8(0))
	f.Add("   ", uint8(0), uint8(0))
	f.Add("Ctrl+K+", uint8(1), uint8(0))
	f.Add("Shift+Tab", uint8(1), uint8(0))
	f.Add("Ctrl+Tab", uint8(1), uint8(2))
	f.Add("⌃⌥⇧⌘⎋", uint8(2), uint8(3))
	f.Add("Ctrl+\xff\xfe", uint8(0), uint8(0))

	f.Fuzz(func(t *testing.T, text string, platByte, envBits uint8) {
		plat := Platform(platByte % 4)
		env := HostEnv{
			IsMac:              envBits&1 != 0,
			SwapCtrlSuper:      envBits&2 != 0,
			DarwinEditCommands: envBits&4 != 0,
		}
		got, ok := ParseChordFor(text, plat, env)
		want, wantOK := referenceParseChord(text, plat, env)
		if ok != wantOK || got != want {
			t.Fatalf("ParseChordFor(%q, %v, %+v) = (%+v, %v), reference = (%+v, %v)", text, plat, env, got, ok, want, wantOK)
		}
		if !ok {
			return
		}
		// Canonical String round-trip must succeed identically on all platforms for this env.
		canon := got.String(env)
		for _, targetPlat := range []Platform{PlatformAuto, PlatformStandard, PlatformMac} {
			reparsed, rok := ParseChordFor(canon, targetPlat, env)
			if !rok || !reparsed.Equal(got) {
				t.Fatalf("round-trip failed: %q -> %q -> (%+v, %v) want %+v", text, canon, reparsed, rok, got)
			}
			refReparsed, refOK := referenceParseChord(canon, targetPlat, env)
			if !refOK || refReparsed != want {
				t.Fatalf("independent oracle round-trip failed: %q -> %q -> (%+v, %v) want %+v", text, canon, refReparsed, refOK, want)
			}
			parts := got.Parts(targetPlat, env)
			var capBuf [5]KeyCapItem
			caps := AppendKeyCaps(capBuf[:0], got, got.Modifiers, true, targetPlat, env)
			if len(parts) != len(caps) {
				t.Fatalf("Parts len %d != AppendKeyCaps len %d", len(parts), len(caps))
			}
			for i := range parts {
				if parts[i] != caps[i].Label || !caps[i].Held {
					t.Fatalf("cap[%d] mismatch: parts=%q cap=%+v", i, parts[i], caps[i])
				}
			}
			if want.Key == KeyUnknown {
				if canon != "" || got.Format(targetPlat, env) != "" || got.Spoken(targetPlat, env) != "" {
					t.Fatalf("zero chord formatted non-empty")
				}
			} else {
				if canon == "" || got.Format(targetPlat, env) == "" || got.Spoken(targetPlat, env) == "" {
					t.Fatalf("non-zero chord formatted empty: %+v", got)
				}
			}
		}
	})
}

func FuzzKeyTableCanonicalization(f *testing.F) {
	f.Add(uint16(KeyA), uint16(codeKeyA), uint8(ModCtrl), uint8(0), uint8(0), "⌘")
	f.Add(uint16(KeyTab), uint16(codeTab), uint8(ModShift), uint8(1), uint8(0), "Esc")
	f.Add(uint16(KeyF12), uint16(codeF12), uint8(0xFF), uint8(2), uint8(3), "↵")
	f.Add(uint16(0xFFFF), uint16(0xFFFF), uint8(0), uint8(3), uint8(7), "")

	f.Fuzz(func(t *testing.T, rawKey, rawCode uint16, rawMods, platByte, envBits uint8, label string) {
		k := Key(rawKey)
		code := KeyCode(rawCode)
		mods := Modifiers(rawMods)
		plat := Platform(platByte % 4)
		env := HostEnv{IsMac: envBits&1 != 0, SwapCtrlSuper: envBits&2 != 0}

		// Independent oracle for IsFunctionKey & IsRecordableKey.
		wantFunc := k >= KeyF1 && k <= KeyF12
		if IsFunctionKey(k) != wantFunc {
			t.Fatalf("IsFunctionKey(%d) = %v, want %v", k, IsFunctionKey(k), wantFunc)
		}
		wantRec := k >= Key(1) && k <= KeyForward
		if IsRecordableKey(k) != wantRec {
			t.Fatalf("IsRecordableKey(%d) = %v, want %v", k, IsRecordableKey(k), wantRec)
		}

		// Independent normalization oracle and idempotence check.
		ch := NewChord(mods, k)
		wantCh := oracleNormalizeChord(mods, k)
		if ch != wantCh || ch.Normalized() != wantCh {
			t.Fatalf("NewChord(%v, %v) = %+v, want %+v", mods, k, ch, wantCh)
		}

		// HID fallback always produces either KeyUnknown or a recordable key.
		fromCode := keyFromCode(code)
		if fromCode != KeyUnknown && (fromCode < Key(1) || fromCode > KeyForward) {
			t.Fatalf("keyFromCode(%#x) returned unrecordable key %v", code, fromCode)
		}

		// KeyCap / KeySpoken / DefaultKbdSpokenLabel never panic and return valid UTF-8.
		capLabel := KeyCap(k, plat, env)
		spoken := KeySpoken(k)
		defSpoken := DefaultKbdSpokenLabel(label)
		if !utf8.ValidString(capLabel) || !utf8.ValidString(spoken) || !utf8.ValidString(defSpoken) {
			t.Fatalf("invalid UTF-8 returned: cap=%q spoken=%q def=%q", capLabel, spoken, defSpoken)
		}

		// EventChord / MatchEvent consistency.
		ev := InputEvent{Kind: InputKeyDown, Mods: mods, Key: k, PhysicalKey: fromCode, Code: code}
		evChord, ok := EventChord(ev)
		if ok {
			if !MatchEvent(ev, evChord) {
				t.Fatalf("MatchEvent disagreed with EventChord for %+v -> %+v", ev, evChord)
			}
			ev.Repeat = true
			if MatchEvent(ev, evChord) {
				t.Fatalf("MatchEvent accepted Repeat event")
			}
		}
	})
}

func FuzzConflictDetectionAndScopes(f *testing.F) {
	f.Add("a", "editorFocus", "b", "Always", "c", "terminalFocus", uint8(ModCtrl), uint16(KeyK), uint8(0))
	f.Add("", "  * ", "x", "global", "y", "EDITORFOCUS", uint8(ModAlt|ModShift), uint16(KeyF5), uint8(1))
	f.Add("self", "custom", "self", "custom", "peer", "CUSTOM", uint8(ModSuper|0x80), uint16(KeyTab), uint8(2))

	f.Fuzz(func(t *testing.T, id1, sc1, id2, sc2, id3, sc3 string, modBits uint8, keyRaw uint16, mode uint8) {
		// Verify default scope collision independently before building bindings.
		if got, want := ScopesCollide(sc1, sc2), oracleScopesCollide(sc1, sc2); got != want {
			t.Fatalf("ScopesCollide(%q, %q) = %v, want %v", sc1, sc2, got, want)
		}

		// Construct raw (possibly unnormalized) chords directly so normalization inside
		// BindingIndex and MatchBindingConflict is independently verified too.
		c1 := Chord{Modifiers: Modifiers(modBits), Key: Key(keyRaw % uint16(keyCount+2))}
		c2 := Chord{Modifiers: Modifiers(modBits >> 1), Key: Key((keyRaw + 1) % uint16(keyCount+2))}
		if mode&1 != 0 {
			c2 = Chord{Modifiers: Modifiers(modBits | 0xF0), Key: c1.Key}
		}
		bindings := []Binding{
			{ID: id1, Label: "L1:" + id1, Scope: sc1, Chord: c1},
			{ID: id2, Label: "", Scope: sc2, Chord: c2},
			{ID: id3, Label: "L3", Scope: sc3, Chord: c1},
		}
		var overlap func(string, string) bool
		if mode&2 != 0 {
			overlap = func(a, b string) bool { return strings.TrimSpace(a) == strings.TrimSpace(b) }
		}
		idx := IndexBindingsFunc(len(bindings), func(i int) Binding { return bindings[i] }, overlap)

		// Fully independent brute-force semantic oracle (no calls to ScopesCollide or Chord.Normalized).
		effOverlap := overlap
		if effOverlap == nil {
			effOverlap = oracleScopesCollide
		}
		cand := c1
		var wantAll []Conflict
		normCand := oracleNormalizeChord(cand.Modifiers, cand.Key)
		if normCand.Key != KeyUnknown {
			for _, b := range bindings {
				if id1 != "" && b.ID == id1 {
					continue
				}
				nb := oracleNormalizeChord(b.Chord.Modifiers, b.Chord.Key)
				if nb.Key == KeyUnknown || nb != normCand {
					continue
				}
				if effOverlap(sc1, b.Scope) {
					wantAll = append(wantAll, Conflict{ID: b.ID, Label: b.Label, Scope: b.Scope})
				}
			}
		}

		gotFirst, gotOK := idx.FirstConflict(cand, id1, sc1)
		if (len(wantAll) > 0) != gotOK {
			t.Fatalf("FirstConflict ok=%v, want %v (wantAll=%+v)", gotOK, len(wantAll) > 0, wantAll)
		}
		if gotOK && gotFirst != wantAll[0] {
			t.Fatalf("FirstConflict = %+v, want %+v", gotFirst, wantAll[0])
		}
		gotAll := idx.AppendConflicts(nil, cand, id1, sc1)
		if !slices.Equal(gotAll, wantAll) {
			t.Fatalf("AppendConflicts = %+v, want %+v", gotAll, wantAll)
		}

		// MatchBindingConflict must match the exact same list.
		var matched []Conflict
		for _, b := range bindings {
			if conf, ok := MatchBindingConflict(cand, id1, sc1, b, overlap); ok {
				matched = append(matched, conf)
			}
		}
		if !slices.Equal(matched, wantAll) {
			t.Fatalf("MatchBindingConflict scan = %+v, want %+v", matched, wantAll)
		}

		// Summary labels never panic.
		_ = JoinConflictLabels(gotAll)
	})
}

type oraclePress struct {
	chord       Chord
	composing   bool
	raw         bool
	waitedFrame bool
}

func oracleDeliverPresses(queue *[]oraclePress, named Chord, repeat bool) []Chord {
	q := *queue
	if len(q) == 0 {
		return nil
	}
	match := -1
	if named.Key != KeyUnknown {
		for i, p := range q {
			if !p.raw && p.chord == named {
				match = i
				break
			}
		}
	}
	var out []Chord
	consumed := 0
	for i := 0; i < len(q); i++ {
		p := q[i]
		if !p.raw && i > match {
			break
		}
		consumed++
		allowed := !p.composing || p.chord == (Chord{Key: KeyEscape})
		if (p.raw || (i == match && !repeat)) && allowed {
			out = append(out, p.chord)
		}
	}
	*queue = q[consumed:]
	return out
}

func oracleDarwinEditChord(cmd string, env HostEnv) (Chord, bool) {
	switch cmd {
	case "copy":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper, env), Key: KeyC}, true
	case "cut":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper, env), Key: KeyX}, true
	case "paste":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper, env), Key: KeyV}, true
	case "selectAll":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper, env), Key: KeyA}, true
	case "undo":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper, env), Key: KeyZ}, true
	case "redo":
		return Chord{Modifiers: oracleLogicalToRuntime(ModSuper|ModShift, env), Key: KeyZ}, true
	default:
		return Chord{}, false
	}
}

func FuzzCaptureEventFiltering(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 3, 2, 8, 0, 1, 0, 3, 16, 2, 33, 8, 1, 8, 0}, uint8(0))
	f.Add([]byte{4, 1, 6, 0, 3, 16, 8, 0, 2, 2, 9, 1, 9, 2}, uint8(5))
	f.Add([]byte{10, 0, 3, 16, 10, 2, 3, 16, 8, 0, 0, 1, 3, 16, 3, 1, 8, 0}, uint8(3))
	f.Add([]byte{2, 16, 2, 16, 3, 24, 8, 1, 8, 1, 8, 0}, uint8(0))

	f.Fuzz(func(t *testing.T, ops []byte, envBits uint8) {
		env := HostEnv{
			IsMac:              envBits&1 != 0,
			SwapCtrlSuper:      envBits&2 != 0,
			DarwinEditCommands: envBits&4 != 0,
		}
		var r Recorder
		r.StartImmediate()
		recording := true
		justStarted := false
		composing := false
		var queue []oraclePress

		modCodes := [...]KeyCode{
			codeControlLeft, codeControlRight, codeAltLeft, codeAltRight,
			codeShiftLeft, codeShiftRight, codeSuperLeft, codeSuperRight,
		}
		editCmds := [...]string{"copy", "cut", "paste", "selectAll", "undo", "redo", "unknown"}

		for i := 0; i+1 < len(ops); i += 2 {
			op := ops[i] % 11
			arg := ops[i+1]
			canCapture := recording && !justStarted

			switch op {
			case 0: // Compose start/end
				text := ""
				if arg&1 != 0 {
					text = "ni"
				}
				r.ObserveInput(InputEvent{Kind: InputCompose, Text: text}, env)
				if canCapture {
					composing = text != ""
				}
			case 1: // Commit text
				r.ObserveInput(InputEvent{Kind: InputText, Text: "x"}, env)
				if canCapture {
					composing = false
				}
			case 2: // Named keydown
				k := Key(arg%uint8(keyCount-1)) + 1
				if arg&0x04 != 0 {
					k = KeyEscape
				}
				m := Modifiers(arg>>4) & oracleKnownModifiers
				unknownMods := arg&0x80 != 0
				r.ObserveInput(InputEvent{Kind: InputKeyDown, Mods: m, Key: k, UnknownMods: unknownMods}, env)
				if canCapture && !unknownMods {
					if ch := oracleNormalizeChord(m, k); ch.Key != KeyUnknown && ch.Modifiers == m {
						queue = append(queue, oraclePress{chord: ch, composing: composing})
					}
				}
			case 3: // Raw key: compute expected key, repeat, and IME acceptance directly from arg bytes.
				mods := Modifiers(arg>>4) & oracleKnownModifiers
				repeat := arg&2 != 0
				var code KeyCode
				var expectedKey Key
				switch {
				case arg&1 != 0:
					code, expectedKey = codeEscape, KeyEscape
				case arg&4 != 0:
					code, expectedKey = codeTab, KeyTab
				default:
					letterIdx := (arg >> 3) % 26
					code = codeKeyA + KeyCode(letterIdx)
					expectedKey = KeyA + Key(letterIdx)
				}
				ev := InputEvent{Kind: InputKeyDown, Mods: mods, Code: code, Repeat: repeat}
				accepted := r.HandleRawKey(ev)

				wantCh := oracleNormalizeChord(mods, expectedKey)
				wantAccepted := canCapture && !repeat && wantCh.Key != KeyUnknown && (!composing || wantCh == (Chord{Key: KeyEscape}))
				if accepted != wantAccepted {
					t.Fatalf("step %d: HandleRawKey(%+v) rec=%v justStarted=%v composing=%v = %v, want %v",
						i, ev, recording, justStarted, composing, accepted, wantAccepted)
				}
				if wantAccepted {
					queue = append(queue, oraclePress{chord: wantCh, raw: true})
				}
			case 4: // Modifier keydown
				r.ObserveInput(InputEvent{Kind: InputKeyDown, Mods: Modifiers(arg>>4) & oracleKnownModifiers, Code: modCodes[arg%uint8(len(modCodes))]}, env)
			case 5: // Modifier keyup
				r.ObserveInput(InputEvent{Kind: InputKeyUp, Mods: Modifiers(arg>>4) & oracleKnownModifiers, Code: modCodes[arg%uint8(len(modCodes))]}, env)
			case 6: // Edit command
				cmd := editCmds[arg%uint8(len(editCmds))]
				r.ObserveInput(InputEvent{Kind: InputCommand, Text: cmd}, env)
				if canCapture && env.DarwinEditCommands {
					if ch, ok := oracleDarwinEditChord(cmd, env); ok {
						queue = append(queue, oraclePress{chord: ch, composing: composing})
					}
				}
			case 7: // Sync held modifiers
				held := r.SyncHeldModifiers(Modifiers(arg), env)
				if held&^oracleKnownModifiers != 0 {
					t.Fatalf("SyncHeldModifiers leaked unknown bits: %v", held)
				}
			case 8: // Deliver presses and assert exact delivered chord sequence
				repeat := arg&1 != 0
				var named Chord
				switch (arg >> 1) % 3 {
				case 0:
					// Flush raw keys only.
				case 1:
					// Deliver a real queued named entry so ordering, skips, and repeats are exercised.
					var namedEntries []Chord
					for _, p := range queue {
						if !p.raw {
							namedEntries = append(namedEntries, p.chord)
						}
					}
					if len(namedEntries) > 0 {
						named = namedEntries[int(arg>>3)%len(namedEntries)]
					}
				default:
					named = oracleNormalizeChord(Modifiers(arg>>4), Key(arg%uint8(keyCount)))
				}
				var gotDelivered []Chord
				r.DeliverPresses(named, repeat, func(ch Chord) {
					gotDelivered = append(gotDelivered, ch)
				})
				wantDelivered := oracleDeliverPresses(&queue, named, repeat)
				if !slices.Equal(gotDelivered, wantDelivered) {
					t.Fatalf("step %d: DeliverPresses(named=%+v, repeat=%v) = %+v, want %+v",
						i, named, repeat, gotDelivered, wantDelivered)
				}
			case 9: // Escape deferral cycle with exact retirement assertions
				wantCheck := len(queue) > 0 && queue[0].waitedFrame
				if wantCheck {
					queue[0].waitedFrame = false
				}
				gotCheck := r.BeginEscapeCheck()
				if gotCheck != wantCheck {
					t.Fatalf("step %d: BeginEscapeCheck = %v, want %v", i, gotCheck, wantCheck)
				}
				wantPendingEsc := recording && len(queue) > 0 && queue[0].chord == (Chord{Key: KeyEscape})
				if got := r.HasPendingEscape(); got != wantPendingEsc {
					t.Fatalf("step %d: HasPendingEscape = %v, want %v", i, got, wantPendingEsc)
				}
				if arg&1 != 0 {
					wantMarked := wantPendingEsc && !queue[0].waitedFrame
					if wantMarked {
						queue[0].waitedFrame = true
					}
					if gotMarked := r.MarkPendingEscapeWaited(); gotMarked != wantMarked {
						t.Fatalf("step %d: MarkPendingEscapeWaited = %v, want %v", i, gotMarked, wantMarked)
					}
				}
				if arg&2 != 0 {
					var gotRetire []Chord
					r.RetireUndeliveredEscape(gotCheck, func(ch Chord) {
						gotRetire = append(gotRetire, ch)
					})
					var wantRetire []Chord
					if wantCheck && len(queue) > 0 && queue[0].chord == (Chord{Key: KeyEscape}) {
						queue = queue[1:]
						wantRetire = oracleDeliverPresses(&queue, Chord{}, false)
					}
					if !slices.Equal(gotRetire, wantRetire) {
						t.Fatalf("step %d: RetireUndeliveredEscape = %+v, want %+v", i, gotRetire, wantRetire)
					}
				}
			case 10: // Recording arm / focus sync / cancel transitions
				switch arg % 4 {
				case 0:
					r.Start()
					recording, justStarted, composing, queue = true, true, false, nil
				case 1:
					r.StartImmediate()
					recording, justStarted, composing, queue = true, false, false, nil
				case 2:
					focused := arg&4 != 0
					focusLeft := arg&8 != 0
					disabled := arg&16 != 0
					r.SyncRecordingFocus(focused, focusLeft, disabled)
					if recording {
						if justStarted {
							justStarted = false
						} else if !focused || focusLeft {
							recording, justStarted, composing, queue = false, false, false, nil
						}
					}
				case 3:
					r.Cancel()
					recording, justStarted, composing, queue = false, false, false, nil
				}
			}
		}

		// After Cancel, scratch capacity must be bounded and press queue empty.
		r.Cancel()
		if len(r.presses) != 0 || r.pressHead != 0 || cap(r.presses) > maxRetainedPressCap {
			t.Fatalf("Cancel left dirty/oversized press scratch: len=%d cap=%d head=%d", len(r.presses), cap(r.presses), r.pressHead)
		}
	})
}

func FuzzRecorderAndConfirmationStateMachine(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, "bind.a", "editor")
	f.Add([]byte{1, 10, 11, 12, 11, 13, 14, 0, 5, 6}, "bind.b", "Always")
	f.Add([]byte{10, 11, 10, 12, 13, 2, 14, 15, 7, 8}, "", "")

	f.Fuzz(func(t *testing.T, ops []byte, bindID, scope string) {
		var r Recorder
		env := HostEnv{}
		bound := oracleNormalizeChord(ModCtrl, KeyK)
		var maxGen uint64
		var activeGen uint64

		checkInvariants := func(step int) {
			t.Helper()
			if r.Recording() && r.HasConflict() {
				t.Fatalf("step %d: simultaneously Recording and HasConflict", step)
			}
			if !r.HasConflict() {
				if r.pending != (PendingConflict{}) {
					t.Fatalf("step %d: non-zero pending strings retained while idle: %+v", step, r.pending)
				}
				activeGen = 0
			} else {
				p, ok := r.Pending()
				if !ok || p.Gen == 0 || p.Gen < maxGen {
					t.Fatalf("step %d: invalid pending gen %d (max=%d)", step, p.Gen, maxGen)
				}
				maxGen = p.Gen
				activeGen = p.Gen
			}
		}

		for i := 0; i < len(ops); i++ {
			op := ops[i] % 16
			arg := uint8(0)
			if i+1 < len(ops) {
				arg = ops[i+1]
			}
			cand := oracleNormalizeChord(Modifiers(arg>>4), Key(arg%uint8(keyCount-1))+1)
			conf := Conflict{ID: "peer-" + string('a'+rune(arg%4)), Label: "Peer", Scope: scope}

			switch op {
			case 0:
				r.Start()
			case 1:
				r.StartImmediate()
			case 2:
				r.Cancel()
			case 3:
				r.CancelRestoreFocus()
			case 4:
				r.CancelWithEscape(arg&1 != 0)
			case 5:
				_, _ = r.SyncRecordingFocus(arg&1 != 0, arg&2 != 0, arg&4 != 0)
			case 6:
				_ = r.TakeFocusTrigger(arg&1 != 0)
			case 7:
				_ = r.UpdateEscapeHeld(arg&1 != 0)
			case 8:
				_ = r.ClassifyCapture(cand, arg&1 != 0, arg&2 != 0)
			case 9:
				prevMax := maxGen
				g := r.EnterPendingConflict(bindID, scope, bound, cand, conf)
				if g <= prevMax {
					t.Fatalf("step %d: EnterPendingConflict gen %d did not increase past %d", i, g, prevMax)
				}
				maxGen = g
				activeGen = g
			case 10:
				// Refresh with either live gen or intentionally stale gen.
				g := activeGen
				if arg&1 != 0 && g > 0 {
					g--
				}
				res, next := r.RefreshPending(g, bound, conf, arg&2 != 0)
				if g != activeGen && res != PendingNoChange {
					t.Fatalf("step %d: stale gen %d (active %d) mutated RefreshPending -> %v", i, g, activeGen, res)
				}
				if res == PendingReplaced && next.Gen <= g {
					t.Fatalf("step %d: RefreshPending replacement did not bump gen", i)
				}
			case 11:
				// Confirm with either live gen or intentionally stale gen.
				g := activeGen
				if arg&1 != 0 && g > 0 {
					g--
				}
				liveVal := bound
				if arg&4 != 0 {
					liveVal = oracleNormalizeChord(ModAlt, KeyZ)
				}
				res, next := r.ConfirmPending(g, liveVal, conf, arg&2 != 0)
				if g != activeGen && res != PendingNoChange {
					t.Fatalf("step %d: stale gen %d (active %d) mutated ConfirmPending -> %v", i, g, activeGen, res)
				}
				if res == PendingReplaced && next.Gen <= g {
					t.Fatalf("step %d: ConfirmPending replacement did not bump gen", i)
				}
			case 12:
				g := activeGen
				if arg&1 != 0 {
					g++
				}
				discarded := r.DiscardPending(g)
				if discarded != (activeGen != 0 && g == activeGen) {
					t.Fatalf("step %d: DiscardPending(%d) = %v, activeGen=%d", i, g, discarded, activeGen)
				}
			case 13:
				reason := ChangeReason(arg % 4)
				res := r.Commit(bound, cand, reason, Platform(arg%3), env, arg&8 != 0, arg&16 != 0)
				bound = res.Current
				if r.Recording() || r.HasConflict() {
					t.Fatalf("step %d: Commit left recording=%v hasConflict=%v", i, r.Recording(), r.HasConflict())
				}
			case 14:
				r.SyncReservedNotice(bound, Platform(arg%3), env, arg&1 != 0)
			case 15:
				r.DismissNotice()
				if r.Notice() != NoticeNone {
					t.Fatalf("step %d: DismissNotice left %v", i, r.Notice())
				}
			}
			checkInvariants(i)
		}
	})
}
