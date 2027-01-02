package shortcutcore

import (
	"slices"
	"testing"
)

const (
	codeKeyK = codeKeyA + ('K' - 'A')
	codeKeyP = codeKeyA + ('P' - 'A')
)

func TestPlatformEffectiveAndPrimaryModifier(t *testing.T) {
	stdEnv := HostEnv{}
	macNative := HostEnv{IsMac: true, DarwinEditCommands: true}
	macWeb := HostEnv{IsMac: true, SwapCtrlSuper: true}

	if got := PlatformAuto.Effective(stdEnv); got != PlatformStandard {
		t.Fatalf("PlatformAuto(std) = %v, want PlatformStandard", got)
	}
	if got := PlatformAuto.Effective(macNative); got != PlatformMac {
		t.Fatalf("PlatformAuto(macNative) = %v, want PlatformMac", got)
	}
	if got := PlatformMac.Effective(stdEnv); got != PlatformMac {
		t.Fatalf("PlatformMac(std) = %v, want PlatformMac", got)
	}
	if got := PlatformStandard.Effective(macNative); got != PlatformStandard {
		t.Fatalf("PlatformStandard(mac) = %v, want PlatformStandard", got)
	}

	if got := PrimaryModifier(PlatformStandard, stdEnv); got != ModCtrl {
		t.Fatalf("PrimaryModifier(std, stdEnv) = %v, want ModCtrl", got)
	}
	if got := PrimaryModifier(PlatformMac, stdEnv); got != ModSuper {
		t.Fatalf("PrimaryModifier(mac, stdEnv) = %v, want ModSuper", got)
	}
	// macOS Web swaps Control and Super so physical Command arrives as ModCtrl.
	if got := PrimaryModifier(PlatformAuto, macWeb); got != ModCtrl {
		t.Fatalf("PrimaryModifier(auto, macWeb) = %v, want ModCtrl", got)
	}
	if got := PrimaryModifier(PlatformStandard, macWeb); got != ModSuper {
		t.Fatalf("PrimaryModifier(std, macWeb) = %v, want ModSuper", got)
	}
}

func TestLogicalModifiersAcrossHostEnvs(t *testing.T) {
	stdEnv := HostEnv{}
	macNative := HostEnv{IsMac: true, DarwinEditCommands: true}
	macWeb := HostEnv{IsMac: true, SwapCtrlSuper: true}

	cases := []struct {
		name string
		env  HostEnv
		in   Modifiers
		want Modifiers
	}{
		{"std-ctrl", stdEnv, ModCtrl, ModCtrl},
		{"std-super", stdEnv, ModSuper, ModSuper},
		{"std-strip-unknown", stdEnv, ModCtrl | Modifiers(0xF0), ModCtrl},
		{"mac-native-ctrl", macNative, ModCtrl, ModCtrl},
		{"mac-native-super", macNative, ModSuper, ModSuper},
		{"mac-native-combo", macNative, ModSuper | ModShift | ModAlt, ModSuper | ModShift | ModAlt},
		{"mac-web-cmd-as-ctrl", macWeb, ModCtrl, ModSuper},
		{"mac-web-ctrl-as-super", macWeb, ModSuper, ModCtrl},
		{"mac-web-both", macWeb, ModCtrl | ModSuper, ModCtrl | ModSuper},
		{"mac-web-combo-strip-unknown", macWeb, ModCtrl | ModShift | Modifiers(0xF0), ModSuper | ModShift},
	}
	for _, tc := range cases {
		if got := LogicalModifiers(tc.in, tc.env); got != tc.want {
			t.Fatalf("%s: LogicalModifiers(%v, %+v) = %v, want %v", tc.name, tc.in, tc.env, got, tc.want)
		}
	}

	// Verify AppendKeyCaps item.ModBit aligns with LogicalModifiers on macOS Web.
	var buf [5]KeyCapItem
	cmdK := AppendKeyCaps(buf[:0], NewChord(ModCtrl, keyK), 0, false, PlatformAuto, macWeb)
	if len(cmdK) != 2 || cmdK[0].Label != "⌘" || cmdK[0].ModBit != ModSuper {
		t.Fatalf("unexpected macOS Web Command+K caps: %+v", cmdK)
	}
	if LogicalModifiers(ModCtrl, macWeb)&cmdK[0].ModBit == 0 {
		t.Fatal("runtime ui.Ctrl (Command on macOS Web) failed to match ⌘ ModBit")
	}
	if LogicalModifiers(ModSuper, macWeb)&cmdK[0].ModBit != 0 {
		t.Fatal("runtime ui.Super (Control on macOS Web) unexpectedly matched ⌘ ModBit")
	}
}

func TestKeyTableAllKeysAndHIDCodes(t *testing.T) {
	stdEnv := HostEnv{}
	macEnv := HostEnv{IsMac: true}

	// Out-of-range and unknown keys return safe fallbacks.
	for _, invalid := range []Key{KeyUnknown, keyCount, Key(0xFFFF)} {
		if IsRecordableKey(invalid) || IsFunctionKey(invalid) {
			t.Fatalf("invalid key %v reported recordable or function", invalid)
		}
		if got := KeyCap(invalid, PlatformStandard, stdEnv); got != "?" {
			t.Fatalf("KeyCap(%v) = %q, want ?", invalid, got)
		}
		if got := KeySpoken(invalid); got != "Key" {
			t.Fatalf("KeySpoken(%v) = %q, want Key", invalid, got)
		}
	}

	// Every valid key in 1..KeyForward is recordable and has non-empty cap/spoken/canonical names.
	for k := Key(1); k < keyCount; k++ {
		if !IsRecordableKey(k) {
			t.Fatalf("key %v not recordable", k)
		}
		if got := KeyCap(k, PlatformStandard, stdEnv); got == "" || got == "?" {
			t.Fatalf("KeyCap(%v, std) = %q", k, got)
		}
		if got := KeyCap(k, PlatformMac, macEnv); got == "" || got == "?" {
			t.Fatalf("KeyCap(%v, mac) = %q", k, got)
		}
		if got := KeySpoken(k); got == "" || got == "Key" {
			t.Fatalf("KeySpoken(%v) = %q", k, got)
		}
		if got := canonicalKeyName(k); got == "" {
			t.Fatalf("canonicalKeyName(%v) empty", k)
		}
	}

	// Specific macOS vs standard keycap differences.
	if got := KeyCap(KeyEscape, PlatformMac, macEnv); got != "⎋" {
		t.Fatalf("KeyCap(Escape, mac) = %q, want ⎋", got)
	}
	if got := KeyCap(KeyEscape, PlatformStandard, stdEnv); got != "Esc" {
		t.Fatalf("KeyCap(Escape, std) = %q, want Esc", got)
	}
	if got := KeyCap(KeyDelete, PlatformMac, macEnv); got != "⌦" {
		t.Fatalf("KeyCap(Delete, mac) = %q, want ⌦", got)
	}
	if got := KeyCap(KeyDelete, PlatformStandard, stdEnv); got != "Del" {
		t.Fatalf("KeyCap(Delete, std) = %q, want Del", got)
	}
	if got := KeyCap(KeyHome, PlatformStandard, stdEnv); got != "Home" {
		t.Fatalf("KeyCap(Home, std) = %q, want Home", got)
	}
	if got := KeySpoken(KeyPageUp); got != "Page Up" {
		t.Fatalf("KeySpoken(PageUp) = %q", got)
	}
	if got := KeySpoken(KeyEnter); got != "Enter" {
		t.Fatalf("KeySpoken(Enter) = %q", got)
	}

	// Exhaustive USB HID code mapping.
	for i := range 26 {
		if got := keyFromCode(codeKeyA + KeyCode(i)); got != KeyA+Key(i) {
			t.Fatalf("codeKeyA+%d -> %v", i, got)
		}
	}
	for i := range 9 {
		if got := keyFromCode(codeDigit1 + KeyCode(i)); got != Key1+Key(i) {
			t.Fatalf("codeDigit1+%d -> %v", i, got)
		}
		if got := keyFromCode(codeNumpad1 + KeyCode(i)); got != Key1+Key(i) {
			t.Fatalf("codeNumpad1+%d -> %v", i, got)
		}
	}
	for i := range 12 {
		if got := keyFromCode(codeF1 + KeyCode(i)); got != KeyF1+Key(i) {
			t.Fatalf("codeF1+%d -> %v", i, got)
		}
	}
	codePairs := []struct {
		code KeyCode
		want Key
	}{
		{codeDigit0, Key0}, {codeNumpad0, Key0},
		{codeEnter, KeyEnter}, {codeNumpadEnter, KeyEnter},
		{codeEscape, KeyEscape}, {codeBackspace, KeyBackspace},
		{codeTab, KeyTab}, {codeSpace, KeySpace},
		{codeMinus, KeyMinus}, {codeNumpadSubtract, KeyMinus},
		{codeEqual, KeyEqual}, {codeNumpadEqual, KeyEqual}, {codeNumpadAdd, KeyEqual},
		{codeBracketLeft, KeyBracketLeft}, {codeBracketRight, KeyBracketRight},
		{codeBackslash, KeyBackslash}, {codeSemicolon, KeySemicolon},
		{codeQuote, KeyQuote}, {codeBackquote, KeyBackquote},
		{codeComma, KeyComma}, {codePeriod, KeyPeriod}, {codeNumpadDecimal, KeyPeriod},
		{codeSlash, KeySlash}, {codeNumpadDivide, KeySlash},
		{codeDelete, KeyDelete}, {codeInsert, KeyInsert},
		{codeHome, KeyHome}, {codeEnd, KeyEnd},
		{codePageUp, KeyPageUp}, {codePageDown, KeyPageDown},
		{codeArrowLeft, KeyLeft}, {codeArrowRight, KeyRight},
		{codeArrowUp, KeyUp}, {codeArrowDown, KeyDown},
		{codeContextMenu, KeyContextMenu},
		{codeUnknown, KeyUnknown}, {codeControlLeft, KeyUnknown}, {KeyCode(0xFFFF), KeyUnknown},
	}
	for _, tc := range codePairs {
		if got := keyFromCode(tc.code); got != tc.want {
			t.Fatalf("keyFromCode(%#x) = %v, want %v", tc.code, got, tc.want)
		}
	}
}

func TestDefaultKbdSpokenLabel(t *testing.T) {
	cases := map[string]string{
		"⌘": "Command", "⌥": "Option", "⌃": "Control", "Ctrl": "Control",
		"⇧": "Shift", "⏎": "Enter", "↵": "Enter", "⌤": "Enter",
		"⎋": "Escape", "Esc": "Escape", "⌫": "Backspace",
		"⌦": "Delete", "Del": "Delete", "⇥": "Tab",
		"←": "Left Arrow", "→": "Right Arrow", "↑": "Up Arrow", "↓": "Down Arrow",
		"Ins": "Insert", "PgUp": "Page Up", "PgDn": "Page Down",
		"K": "", "Space": "", "": "",
	}
	for in, want := range cases {
		if got := DefaultKbdSpokenLabel(in); got != want {
			t.Fatalf("DefaultKbdSpokenLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestChordNormalizationFormattingParsingAndReserved(t *testing.T) {
	stdEnv := HostEnv{}
	macWeb := HostEnv{IsMac: true, SwapCtrlSuper: true}

	// Zero and invalid chords.
	var zero Chord
	if !zero.IsZero() || zero.HasModifier() || zero.String(stdEnv) != "" || zero.Format(PlatformStandard, stdEnv) != "" ||
		zero.Spoken(PlatformStandard, stdEnv) != "" || zero.Parts(PlatformStandard, stdEnv) != nil || zero.Reserved(PlatformStandard, stdEnv) != ReservedNone {
		t.Fatalf("zero chord invariants failed")
	}
	if got := NewChord(ModCtrl|Modifiers(0xF0), keyK); got != (Chord{Modifiers: ModCtrl, Key: keyK}) {
		t.Fatalf("unknown modifier bits not stripped: %+v", got)
	}
	// Tab and Shift+Tab remain focus navigation; Ctrl+Tab is valid.
	if !NewChord(0, KeyTab).IsZero() || !NewChord(ModShift, KeyTab).IsZero() {
		t.Fatal("bare Tab or Shift+Tab must normalize to zero")
	}
	if NewChord(ModCtrl, KeyTab).IsZero() {
		t.Fatal("Ctrl+Tab should remain valid")
	}

	// Unmodified single key formatting fast paths.
	f5 := NewChord(0, KeyF5)
	if f5.String(stdEnv) != "F5" || f5.Format(PlatformMac, stdEnv) != "F5" || f5.Spoken(PlatformStandard, stdEnv) != "F5" {
		t.Fatalf("single key F5 formatting failed: str=%q fmt=%q spoken=%q", f5.String(stdEnv), f5.Format(PlatformMac, stdEnv), f5.Spoken(PlatformStandard, stdEnv))
	}

	// Canonical ordering and macOS Web Ctrl/Super swap round-trip across all 16 modifier masks.
	for _, env := range []HostEnv{stdEnv, {IsMac: true}, macWeb} {
		for mask := Modifiers(0); mask <= knownModifiers; mask++ {
			ch := NewChord(mask, keyK)
			text := ch.String(env)
			for _, plat := range []Platform{PlatformAuto, PlatformStandard, PlatformMac} {
				reparsed, ok := ParseChordFor(text, plat, env)
				if !ok || !reparsed.Equal(ch) {
					t.Fatalf("round-trip failed (env=%+v plat=%v mask=%v): %q -> %+v ok=%v", env, plat, mask, text, reparsed, ok)
				}
			}
		}
	}

	// Parse edge cases: whitespace, plus key, glyphs, unicode/non-ASCII tokens, rejections.
	if ch, ok := ParseChordFor("  \t ", PlatformStandard, stdEnv); !ok || !ch.IsZero() {
		t.Fatalf("whitespace should parse as zero chord: %+v ok=%v", ch, ok)
	}
	for _, input := range []string{"+", "Ctrl++", "Ctrl+ +", "Ctrl+Plus", "⌘⇧P", "⌘+⇧P", "⌘ ⇧ P", "⌃⌥⇧⌘K", "Ctrl+↵", "Ctrl+⎋", "Ctrl+\u212A"} {
		if ch, ok := ParseChordFor(input, PlatformMac, stdEnv); !ok || ch.IsZero() {
			t.Fatalf("ParseChordFor(%q) failed: %+v ok=%v", input, ch, ok)
		}
	}
	for _, bad := range []string{
		"Ctrl+", "K+", "Ctrl+K+", "⌘K+", "Ctrl+ +K", "Ctrl+Ctrl+K", "mod+ctrl+k",
		"Ctrl+K+P", "Ctrl", "⌘", "Tab", "Shift+Tab", "UnknownKey",
		"Ctrl+Alt+Shift+Super+K+X", "Ctrl+VeryLongUnknownKeyNameExceedingThirtyTwoBytes",
		"Ctrl+中", "⌘+⌘+K", "Alt+Option+K", "Shift+⇧+K", "Super+Cmd+K",
	} {
		if ch, ok := ParseChordFor(bad, PlatformStandard, stdEnv); ok {
			t.Fatalf("ParseChordFor(%q) unexpectedly succeeded: %+v", bad, ch)
		}
	}

	// ModifierSpoken and AppendKeyCaps.
	if got := ModifierSpoken(0, PlatformStandard, stdEnv); got != "" {
		t.Fatalf("ModifierSpoken(0) = %q", got)
	}
	if got := ModifierSpoken(ModSuper, PlatformMac, stdEnv); got != "Command" {
		t.Fatalf("ModifierSpoken(Super, mac) = %q", got)
	}
	if got := ModifierSpoken(ModCtrl|ModAlt|ModShift|ModSuper, PlatformMac, stdEnv); got != "Control + Option + Shift + Command" {
		t.Fatalf("ModifierSpoken(all, mac) = %q", got)
	}
	var capBuf [5]KeyCapItem
	caps := AppendKeyCaps(capBuf[:0], NewChord(ModCtrl|ModShift, keyK), ModCtrl, true, PlatformMac, macWeb)
	if len(caps) != 3 || caps[0] != (KeyCapItem{ModBit: ModShift, Label: "⇧", Held: false}) ||
		caps[1] != (KeyCapItem{ModBit: ModSuper, Label: "⌘", Held: true}) ||
		caps[2] != (KeyCapItem{Label: "K", Held: true}) {
		t.Fatalf("AppendKeyCaps(macWeb) = %+v", caps)
	}
	if got := AppendKeyCaps(capBuf[:0], Chord{}, ModCtrl, true, PlatformStandard, stdEnv); len(got) != 0 {
		t.Fatalf("AppendKeyCaps(zero) = %+v", got)
	}

	// Reserved classification on macOS and Standard.
	reservedCases := []struct {
		chord Chord
		plat  Platform
		env   HostEnv
		want  ReservedKind
	}{
		{NewChord(ModSuper, KeyQ), PlatformMac, HostEnv{IsMac: true}, ReservedSystem},
		{NewChord(ModSuper, KeyTab), PlatformMac, HostEnv{IsMac: true}, ReservedSystem},
		{NewChord(ModSuper, KeySpace), PlatformMac, HostEnv{IsMac: true}, ReservedSystem},
		{NewChord(ModSuper, KeyH), PlatformMac, HostEnv{IsMac: true}, ReservedSystem},
		{NewChord(ModCtrl|ModSuper, KeyQ), PlatformMac, HostEnv{IsMac: true}, ReservedSystem},
		{NewChord(ModCtrl, KeyQ), PlatformAuto, macWeb, ReservedSystem},
		{NewChord(ModSuper, KeyW), PlatformMac, HostEnv{IsMac: true}, ReservedBrowser},
		{NewChord(ModSuper|ModShift, KeyT), PlatformMac, HostEnv{IsMac: true}, ReservedBrowser},
		{NewChord(ModAlt, KeyTab), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModAlt, KeyF4), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModCtrl|ModAlt, KeyDelete), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModSuper, KeyL), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModSuper, KeyD), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModSuper, KeyTab), PlatformStandard, stdEnv, ReservedSystem},
		{NewChord(ModCtrl, KeyW), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(ModCtrl, KeyT), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(ModCtrl, KeyN), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(ModCtrl|ModShift, KeyN), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(0, KeyF11), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(0, KeyF12), PlatformStandard, stdEnv, ReservedBrowser},
		{NewChord(ModCtrl, keyK), PlatformStandard, stdEnv, ReservedNone},
	}
	for _, tc := range reservedCases {
		if got := tc.chord.Reserved(tc.plat, tc.env); got != tc.want {
			t.Fatalf("Reserved(%+v, %v, %+v) = %v, want %v", tc.chord, tc.plat, tc.env, got, tc.want)
		}
	}
}

func TestRecordableChordsAndEventMatching(t *testing.T) {
	chords := RecordableChords()
	// 77 recordable keys * 16 modifier masks - 2 (bare Tab and Shift+Tab) = 1230.
	if len(chords) != 77*16-2 {
		t.Fatalf("len(RecordableChords()) = %d, want %d", len(chords), 77*16-2)
	}
	// Cancel and clear keys appear first for mask 0.
	if !slices.Equal(chords[:3], []Chord{{Key: KeyEscape}, {Key: KeyBackspace}, {Key: KeyDelete}}) {
		t.Fatalf("leading recordable chords = %+v", chords[:3])
	}
	for _, ch := range chords {
		if ch.IsZero() {
			t.Fatalf("RecordableChords emitted zero chord: %+v", ch)
		}
	}

	// Event resolution and matching.
	if got := ResolveEventKey(InputEvent{Kind: InputText, Key: KeyA}); got != KeyUnknown {
		t.Fatalf("InputText resolved key %v", got)
	}
	if got := ResolveEventKey(InputEvent{Kind: InputKeyUp, PhysicalKey: keyS}); got != keyS {
		t.Fatalf("InputKeyUp physical fallback = %v, want keyS", got)
	}
	if got := ResolveEventKey(InputEvent{Kind: InputKeyDown, Code: codeNumpadAdd}); got != KeyEqual {
		t.Fatalf("HID code fallback = %v, want KeyEqual", got)
	}
	if !MatchEvent(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Code: codeKeyP}, NewChord(ModCtrl, keyP)) {
		t.Fatal("MatchEvent failed on HID fallback")
	}
	if MatchEvent(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Key: keyP, Repeat: true}, NewChord(ModCtrl, keyP)) {
		t.Fatal("MatchEvent matched repeat event")
	}
	if MatchEvent(InputEvent{Kind: InputKeyDown, Mods: ModCtrl, Key: keyP}, Chord{}) {
		t.Fatal("MatchEvent matched zero target")
	}
	if _, ok := EventChord(InputEvent{Kind: InputKeyDown, Mods: ModShift, Key: KeyTab}); ok {
		t.Fatal("EventChord accepted Shift+Tab")
	}
}

func TestHotPathZeroAllocations(t *testing.T) {
	stdEnv := HostEnv{}
	macWeb := HostEnv{IsMac: true, SwapCtrlSuper: true}
	target := NewChord(ModCtrl|ModShift, keyK)
	ev := InputEvent{Kind: InputKeyDown, Mods: ModCtrl | ModShift, Code: codeKeyK}
	var modBuf [4]string
	var capBuf [5]KeyCapItem

	assertZeroAllocs := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(100, fn); allocs != 0 {
			t.Errorf("%s allocated %.2f times/op, want 0", name, allocs)
		}
	}

	assertZeroAllocs("KeyCap(F12)", func() { _ = KeyCap(KeyF12, PlatformStandard, stdEnv) })
	assertZeroAllocs("KeyCap(Escape,Mac)", func() { _ = KeyCap(KeyEscape, PlatformMac, macWeb) })
	assertZeroAllocs("KeySpoken(F10)", func() { _ = KeySpoken(KeyF10) })
	assertZeroAllocs("DefaultKbdSpokenLabel", func() { _ = DefaultKbdSpokenLabel("⌘") })
	assertZeroAllocs("Chord.Normalized+Equal", func() { _ = target.Normalized().Equal(target) })
	assertZeroAllocs("Chord.Reserved", func() { _ = target.Reserved(PlatformMac, macWeb) })
	assertZeroAllocs("Chord.String(single)", func() { _ = NewChord(0, KeyF5).String(stdEnv) })
	assertZeroAllocs("MatchEvent", func() { _ = MatchEvent(ev, target) })
	assertZeroAllocs("ParseChordFor(ASCII)", func() { _, _ = ParseChordFor("Ctrl+Shift+F12", PlatformStandard, stdEnv) })
	assertZeroAllocs("ParseChordFor(MacGlyphs)", func() { _, _ = ParseChordFor("⌘⇧K", PlatformMac, macWeb) })
	assertZeroAllocs("AppendModifierParts", func() { _ = AppendModifierParts(modBuf[:0], ModCtrl|ModShift, PlatformMac, macWeb) })
	assertZeroAllocs("AppendKeyCaps", func() { _ = AppendKeyCaps(capBuf[:0], target, ModCtrl, true, PlatformMac, macWeb) })
	assertZeroAllocs("ScopesCollide", func() { _ = ScopesCollide("editorFocus", "EDITORFOCUS") })
}

func TestUnknownModsRejectedByEventChordMatchAndRawKey(t *testing.T) {
	ev := InputEvent{
		Kind:        InputKeyDown,
		Mods:        ModCtrl,
		Key:         keyK,
		UnknownMods: true,
	}
	if ch, ok := EventChord(ev); ok {
		t.Fatalf("EventChord accepted UnknownMods event: %+v", ch)
	}
	if MatchEvent(ev, NewChord(ModCtrl, keyK)) {
		t.Fatal("MatchEvent accepted UnknownMods event")
	}
	var r Recorder
	r.recording = true
	rawEv := InputEvent{
		Kind:        InputKeyDown,
		Mods:        ModCtrl,
		Code:        codeKeyK,
		UnknownMods: true,
	}
	if r.HandleRawKey(rawEv) {
		t.Fatal("HandleRawKey accepted UnknownMods event")
	}
}

// RecordableChords returns all valid chords in deterministic capture order,
// registering cancel and clear keys first so they end capture promptly while
// excluding bare Tab and Shift+Tab focus navigation.
func RecordableChords() []Chord {
	keys := make([]Key, 0, keyCount)
	keys = append(keys, KeyEscape, KeyBackspace, KeyDelete)
	// Register cancel and clear keys first, since they end capture.
	for k := Key(1); k < keyCount; k++ {
		if IsRecordableKey(k) && k != KeyEscape && k != KeyBackspace && k != KeyDelete {
			keys = append(keys, k)
		}
	}
	chords := make([]Chord, 0, len(keys)*16)
	for mask := Modifiers(0); mask <= knownModifiers; mask++ {
		for _, k := range keys {
			if k != KeyTab || mask&^ModShift != 0 {
				chords = append(chords, Chord{Modifiers: mask, Key: k})
			}
		}
	}
	return chords
}
