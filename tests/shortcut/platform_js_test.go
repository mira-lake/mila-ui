//go:build js

package shortcut_test

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func withNavigatorPlatform(t *testing.T, platform string, fn func()) {
	t.Helper()
	prev := js.Global().Get("navigator")
	js.Global().Get("Object").Call("defineProperty", js.Global(), "navigator", js.ValueOf(map[string]any{
		"value":        js.ValueOf(map[string]any{"platform": platform}),
		"configurable": true,
	}))
	defer func() {
		js.Global().Get("Object").Call("defineProperty", js.Global(), "navigator", js.ValueOf(map[string]any{
			"value":        prev,
			"configurable": true,
		}))
	}()
	fn()
}

func TestWebMacModifierRoundTripAndPlatformConsistency(t *testing.T) {
	withNavigatorPlatform(t, "MacIntel", func() {
		if shortcut.PlatformAuto.Effective() != shortcut.PlatformMac {
			t.Fatal("expected MacIntel navigator.platform to resolve PlatformAuto as PlatformMac")
		}

		// On macOS browsers, MyGo maps physical Command (metaKey) to ui.Ctrl and Control (ctrlKey) to ui.Super.
		modK, ok := shortcut.ParseChordFor("mod+k", shortcut.PlatformAuto)
		if !ok || modK.Modifiers != ui.Ctrl || modK.Key != ui.KeyK {
			t.Fatalf("expected mod+k on macOS Web to use runtime ui.Ctrl, got %+v ok=%v", modK, ok)
		}
		if got := modK.String(); got != "Super+K" {
			t.Fatalf("expected canonical String() Super+K for Command+K on macOS Web, got %q", got)
		}

		// Canonical storage round-trip must preserve runtime modifiers across all Platform targets.
		for _, plat := range []shortcut.Platform{shortcut.PlatformAuto, shortcut.PlatformMac, shortcut.PlatformStandard} {
			reparsed, ok := shortcut.ParseChordFor(modK.String(), plat)
			if !ok || !reparsed.Equal(modK) {
				t.Fatalf("round-trip failed for platform %v: %q -> %+v (want %+v)", plat, modK.String(), reparsed, modK)
			}
		}

		// Exhaustive 4-modifier mask round-trip on macOS Web.
		const allMods = ui.Ctrl | ui.Shift | ui.Alt | ui.Super
		for mask := ui.Modifiers(1); mask <= allMods; mask++ {
			ch := shortcut.NewChord(mask, ui.KeyP)
			text := ch.String()
			got, ok := shortcut.ParseChord(text)
			if !ok || !got.Equal(ch) {
				t.Fatalf("mask %v round-trip failed: String()=%q -> %+v (want %+v)", mask, text, got, ch)
			}
		}

		// PlatformAuto and explicit PlatformMac must agree identically on Format, Parts, Spoken, and Reserved.
		if auto, explicit := modK.Format(shortcut.PlatformAuto), modK.Format(shortcut.PlatformMac); auto != "⌘K" || explicit != "⌘K" {
			t.Fatalf("Format mismatch on macOS Web: auto=%q explicit=%q", auto, explicit)
		}
		if !slices.Equal(modK.Parts(shortcut.PlatformAuto), []string{"⌘", "K"}) || !slices.Equal(modK.Parts(shortcut.PlatformMac), []string{"⌘", "K"}) {
			t.Fatalf("Parts mismatch on macOS Web: auto=%v explicit=%v", modK.Parts(shortcut.PlatformAuto), modK.Parts(shortcut.PlatformMac))
		}
		if auto, explicit := modK.Spoken(shortcut.PlatformAuto), modK.Spoken(shortcut.PlatformMac); auto != "Command + K" || explicit != "Command + K" {
			t.Fatalf("Spoken mismatch on macOS Web: auto=%q explicit=%q", auto, explicit)
		}

		// Physical Control+K on macOS Web uses runtime ui.Super and displays ⌃K.
		ctrlK := shortcut.MustParseChord("Ctrl+K")
		if ctrlK.Modifiers != ui.Super || ctrlK.String() != "Ctrl+K" {
			t.Fatalf("unexpected physical Ctrl+K on macOS Web: %+v (%q)", ctrlK, ctrlK.String())
		}
		if auto, explicit := ctrlK.Format(shortcut.PlatformAuto), ctrlK.Format(shortcut.PlatformMac); auto != "⌃K" || explicit != "⌃K" {
			t.Fatalf("expected ⌃K for physical Control+K on macOS Web, got auto=%q explicit=%q", auto, explicit)
		}

		cmdQ := shortcut.MustParseChord("mod+q")
		if cmdQ.Reserved(shortcut.PlatformAuto) != shortcut.ReservedSystem || cmdQ.Reserved(shortcut.PlatformMac) != shortcut.ReservedSystem {
			t.Fatalf("expected Cmd+Q to report ReservedSystem on macOS Web: auto=%v mac=%v", cmdQ.Reserved(shortcut.PlatformAuto), cmdQ.Reserved(shortcut.PlatformMac))
		}
	})

	for _, nonMacPlatform := range []string{"Linux x86_64", "Win32", "iPhone"} {
		withNavigatorPlatform(t, nonMacPlatform, func() {
			if shortcut.PlatformAuto.Effective() == shortcut.PlatformMac {
				t.Fatalf("did not expect navigator.platform=%q to resolve PlatformAuto as PlatformMac", nonMacPlatform)
			}
			modK, ok := shortcut.ParseChordFor("mod+k", shortcut.PlatformAuto)
			if !ok || modK.Modifiers != ui.Ctrl || modK.String() != "Ctrl+K" || modK.Format(shortcut.PlatformAuto) != "Ctrl+K" {
				t.Fatalf("unexpected non-Mac (%s) web mod+k: %+v str=%q fmt=%q", nonMacPlatform, modK, modK.String(), modK.Format(shortcut.PlatformAuto))
			}
			macPreview, ok := shortcut.ParseChordFor("mod+k", shortcut.PlatformMac)
			if !ok || macPreview.Modifiers != ui.Super || macPreview.Format(shortcut.PlatformMac) != "⌘K" {
				t.Fatalf("unexpected non-Mac (%s) web PlatformMac preview: %+v fmt=%q", nonMacPlatform, macPreview, macPreview.Format(shortcut.PlatformMac))
			}
		})
	}
}

func TestWebModifierMappingMatchesMyGoPlatformPrefix(t *testing.T) {
	withNavigatorPlatform(t, "macIntel", func() {
		chord := shortcut.MustParseChord("Ctrl+K")
		if shortcut.PlatformAuto.Effective() != shortcut.PlatformStandard || chord.Modifiers != ui.Ctrl {
			t.Fatalf("unrecognized platform prefix swapped physical Control: platform=%v, runtime modifiers=%v",
				shortcut.PlatformAuto.Effective(), chord.Modifiers)
		}
	})
}
