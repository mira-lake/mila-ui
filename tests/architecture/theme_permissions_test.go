package architecture_test

import "testing"

// Identity permissions cover only cache bits, settings, localized labels
// and the native theme bridge. They grant no drawing permissions.
var identityReads = []readKey{
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Tokens.HighContrast", "tok.HighContrast", "8633c01bc978b328a5cf8e3b/23"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "tok.Traits.FlatRestingSurfaces", "8633c01bc978b328a5cf8e3b/53"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.StrongBorders", "tok.Traits.StrongBorders", "8633c01bc978b328a5cf8e3b/65"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "tok.Traits.StrokeElevation", "8633c01bc978b328a5cf8e3b/77"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.OpaqueFloating", "tok.Traits.OpaqueFloating", "8633c01bc978b328a5cf8e3b/89"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.SuppressShadows", "tok.Traits.SuppressShadows", "8633c01bc978b328a5cf8e3b/101"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.FocusHalo", "tok.Traits.FocusHalo", "8633c01bc978b328a5cf8e3b/113"},
	{"ui/appearance/section_theme.go", "materialLockReason", ruleComponentAppearanceBranch, "Traits.OpaqueFloating", "theme.TraitsFor(normalizeMode(t.Mode), t.HighContrast).OpaqueFloating", "4cdd8fc324208c6187d62bc0/14"},
	{"ui/appearance/section_theme.go", "materialLockReason", ruleComponentAppearanceBranch, "theme.TraitsFor", "theme.TraitsFor(normalizeMode(t.Mode), t.HighContrast)", "4cdd8fc324208c6187d62bc0/15"},
	{"ui/appearance/summary.go", "ThemeModifiedCount", ruleComponentAppearanceBranch, "mode compare", "normalizeMode(opts.Mode) != theme.AppearanceDark", "7f9e641996ba6aa9213e53f6/20"},
	{"ui/appearance/summary.go", "messages.summary", ruleComponentAppearanceBranch, "mode compare", "mode != theme.AppearanceBlack", "23e7d3c3349bc58c6e647365/43"},
	{"ui/appearance/summary.go", "normalizeMode", ruleComponentAppearanceBranch, "mode switch", "mode", "c44737b91f4d7faf46df6a21/15"},
	{"ui/appearance/summary.go", "presetField", ruleComponentAppearanceBranch, "mode compare", "mode == theme.AppearanceDark", "896d2d2ba61904adae2e05f9/23"},
	{"ui/appearance/summary.go", "resolvePresetInfo", ruleComponentAppearanceBranch, "mode compare", "mode == theme.AppearanceBlack", "79ada2b0c6748d397cd2fcc5/26"},
	{"ui/appearance/summary.go", "messages.modeLabel", ruleComponentAppearanceBranch, "mode switch", "normalizeMode(mode)", "da28664df7557f562e8d6744/17"},
	{"ui/appearance/summary.go", "messages.modeAndPresetSummary", ruleComponentAppearanceBranch, "mode compare", "mode == theme.AppearanceBlack", "0114c77d2d183785b6080bdb/28"},
	{"ui/appearance/swatch.go", "swatchKey.options", ruleComponentAppearanceBranch, "mode switch", "k.mode", "9c188aee6a5ac86c8f2ed6f8/40"},
	{"ui/appearance/theme_picker.go", "*controls.themeCards", ruleComponentAppearanceBranch, "mode compare", "next != opts.Mode", "35feeac57f7041f5f8e214bb/98"},
	{"ui/appearance/theme_picker.go", "*controls.themeCards", ruleComponentAppearanceBranch, "mode compare", "polarity == theme.AppearanceDark", "35feeac57f7041f5f8e214bb/189"},
	{"ui/appearance/theme_picker.go", "*controls.themeCards", ruleComponentAppearanceBranch, "mode compare", "polarity == theme.AppearanceBlack", "35feeac57f7041f5f8e214bb/458"},
	{"ui/appearance/types.go", "messages.presetLabel", ruleComponentAppearanceBranch, "mode compare", "info.Mode == theme.AppearanceBlack", "cdd54afeeba4834cfe11b5e8/18"},
	{"ui/appearance/types.go", "messages.presetLabel", ruleComponentAppearanceBranch, "mode compare", "info.Mode == theme.AppearanceDark", "cdd54afeeba4834cfe11b5e8/50"},
	{"ui/appearance/types.go", "messages.presetDescription", ruleComponentAppearanceBranch, "mode compare", "info.Mode == theme.AppearanceBlack", "38e3e7fcb24c81a544763a58/18"},
	{"ui/appearance/types.go", "messages.presetDescription", ruleComponentAppearanceBranch, "mode compare", "info.Mode == theme.AppearanceDark", "38e3e7fcb24c81a544763a58/50"},
	{"ui/codeblock/theme.go", "*AppearanceState.ResolveFor", ruleComponentAppearanceBranch, "Tokens.HighContrast", "tok.HighContrast", "4378f593a209ca4a4e8e9a50/129"},
	{"ui/icons/filetype.go", "scopedNativeTheme", ruleComponentAppearanceBranch, "Tokens.HighContrast", "tok.HighContrast", "ebeedaa2465f46502e41902b/42"},
}

// Shared recipes return final ink or fully resolved preview tokens.
var recipeReads = []readKey{
	{"internal/uishared/themerecipe/ink.go", "IconSheen", ruleComponentAppearanceBranch, "mode compare", "tok.Mode == theme.AppearanceLight", "b13604915848e6573c6cb72f/19"},
	{"internal/uishared/themerecipe/ink.go", "SymbolicSwatch", ruleComponentAppearanceBranch, "Tokens.HighContrast", "preview.HighContrast", "02cab35bdff79dcd1388c606/37"},
}

// Component-specific drawing permissions require verified theme inputs.
var drawingReads = []readKey{}

func TestDrawingPermissionBudget(t *testing.T) {
	functions := make(map[[2]string]bool)
	for _, key := range drawingReads {
		functions[[2]string{key.file, key.function}] = true
	}
	if len(functions) > 44 || len(drawingReads) > 89 {
		t.Fatalf("drawing permissions cover %d functions and %d reads", len(functions), len(drawingReads))
	}
}
