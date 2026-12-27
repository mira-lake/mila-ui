package architecture_test

import "testing"

// Identity permissions cover only cache bits, settings, localized labels
// and the native theme bridge. They grant no drawing permissions.
var identityReads = []readKey{
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p1.HighContrast", "931b82499736fa5458bf2777/1", "2e02e754cc732f3c4093ea7f"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p1.Traits.FlatRestingSurfaces", "6c3b540a8e9ff51b47f8f07e/1", "517eda8f6cb17980ca8679d8"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.StrongBorders", "p1.Traits.StrongBorders", "37af00022c36e62110287893/1", "f21fa3abd3a0626d59f02668"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p1.Traits.StrokeElevation", "5517f8f015c6c8a7938fcfdc/1", "f2b2d4171be0753ca50e374c"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.OpaqueFloating", "p1.Traits.OpaqueFloating", "f3a03e6cdf9f18c8594add05/1", "3bf2544bcf9536c64827e36f"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.SuppressShadows", "p1.Traits.SuppressShadows", "76eb3ae225ad5b9926e06fab/1", "bf11f805867338260b198e09"},
	{"internal/uishared/paintutil/native_theme.go", "stampAppearance", ruleComponentAppearanceBranch, "Traits.FocusHalo", "p1.Traits.FocusHalo", "9eea22c69c1e5064da5106ac/1", "f74bfc5415e1efd3c6ae3124"},
	{"ui/appearance/section_theme.go", "materialLockReason", ruleComponentAppearanceBranch, "Traits.OpaqueFloating", "theme.TraitsFor(normalizeMode(p0.Mode), p0.HighContrast).OpaqueFloating", "e3c2ceda041428b5988c8e57/1", ""},
	{"ui/appearance/section_theme.go", "materialLockReason", ruleComponentAppearanceBranch, "theme.TraitsFor", "theme.TraitsFor(normalizeMode(p0.Mode), p0.HighContrast)", "e3c2ceda041428b5988c8e57/2", ""},
	{"ui/appearance/summary.go", "ThemeModifiedCount", ruleComponentAppearanceBranch, "mode compare", "normalizeMode(v0.Mode) != theme.AppearanceDark", "36cfd728c2dd414743397daf/1", "4951792f488be8a1aaeb58cc"},
	{"ui/appearance/summary.go", "messages.summary", ruleComponentAppearanceBranch, "mode compare", "v0 != theme.AppearanceBlack", "ec5b14c0c1a26193ad65eb39/1", "435fd35fb9a1fd434cbde400"},
	{"ui/appearance/summary.go", "normalizeMode", ruleComponentAppearanceBranch, "mode switch", "p0", "36ab5b82ac2842017240753c/0", ""},
	{"ui/appearance/summary.go", "presetField", ruleComponentAppearanceBranch, "mode compare", "p1 == theme.AppearanceDark", "708161269b0a07e7ff3d26f6/1", ""},
	{"ui/appearance/summary.go", "resolvePresetInfo", ruleComponentAppearanceBranch, "mode compare", "p0 == theme.AppearanceBlack", "4626db0365b5dd9cd044362d/1", ""},
	{"ui/appearance/summary.go", "messages.modeLabel", ruleComponentAppearanceBranch, "mode switch", "normalizeMode(p0)", "e8c783b896d57a41a67c29d0/0", ""},
	{"ui/appearance/summary.go", "messages.modeAndPresetSummary", ruleComponentAppearanceBranch, "mode compare", "p0 == theme.AppearanceBlack", "07f20e86eeac9f84975d2864/1", ""},
	{"ui/appearance/swatch.go", "swatchKey.options", ruleComponentAppearanceBranch, "mode switch", "recv.mode", "75f42d9617be3eea9e458a4a/0", "b0d58b4c75f4bfad375ac6af"},
	{"ui/appearance/theme_picker.go", "*controls.themeCards/github.com/mira-lake/mila-ui/internal/uishared/mount.MirrorString[1]", ruleComponentAppearanceBranch, "mode compare", "v0 != v1.Mode", "bed3d49aa5b848cb31fa6beb/1", ""},
	{"ui/appearance/theme_picker.go", "*controls.themeCards/presetFor", ruleComponentAppearanceBranch, "mode compare", "c1_p0 == theme.AppearanceDark", "15765004a7126ee6e3800a6c/1", ""},
	{"ui/appearance/theme_picker.go", "*controls.themeCards/(github.com/egoist/mygo/ui.Element).Children[0]/github.com/egoist/mygo/ui.DynamicOn[1]", ruleComponentAppearanceBranch, "mode compare", "v0 == theme.AppearanceBlack", "6a9a7ee28fa2d8645038f211/1", ""},
	{"ui/appearance/types.go", "messages.presetLabel", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceBlack", "0e9b6d4042bef90670d2746c/1", ""},
	{"ui/appearance/types.go", "messages.presetLabel", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "945ac49bd2536ef17e471c79/1", ""},
	{"ui/appearance/types.go", "messages.presetDescription", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceBlack", "86b6143db4a32bd1e93a5fb7/1", ""},
	{"ui/appearance/types.go", "messages.presetDescription", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "94ed8fdaecfb575b98e1a600/1", ""},
	{"ui/codeblock/theme.go", "*AppearanceState.ResolveFor", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "f581140c20d003045f13ee28/2", "53e1ea11d5777acf3c5bdd0c"},
	{"ui/icons/filetype.go", "scopedNativeTheme", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "b4b690dadd4f3054b1c87f01/9", ""},
}

// Shared recipes return final ink or fully resolved preview tokens.
var recipeReads = []readKey{
	{"internal/uishared/themerecipe/ink.go", "IconSheen", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "44b2ee3e276e6574d621f5f1/1", ""},
	{"internal/uishared/themerecipe/ink.go", "SymbolicSwatch", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p1.HighContrast", "ded30d23adafe1483867f180/4", ""},
	{"internal/uishared/themerecipe/base_edges.go", "BadgeAccent", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "d0815057a91bef2251d35aa1/9", ""},
	{"internal/uishared/themerecipe/base_edges.go", "BadgeAccent", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "4cf192112c4c1b65cdd21954/28", ""},
	{"internal/uishared/themerecipe/base_edges.go", "DividerEdge", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "e244c1331fbf6cd3fcd2dcfd/1", ""},
	{"internal/uishared/themerecipe/base_edges.go", "DividerFrame", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "14ea2320d3b25b942f3ac917/1", ""},
	{"internal/uishared/themerecipe/base_edges.go", "GroupEdge", ruleComponentAppearanceBranch, "Traits.StrongBorders", "p0.Traits.StrongBorders", "8c06cf09d8522139c58cab80/1", ""},
	{"internal/uishared/themerecipe/base_edges.go", "HintTrigger", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "19d901ff72022651cf05c88b/1", ""},
	{"internal/uishared/themerecipe/base_edges.go", "HintTrigger", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "e1ab3f6fedc06f826bc4078d/1", ""},
	{"internal/uishared/themerecipe/base_menu.go", "MenuGlyphOpacity", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "36abc90f1a37c821393b8d91/19", ""},
	{"internal/uishared/themerecipe/base_menu.go", "MenuItem", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "6f30c105aefdc1d3613c5385/4", ""},
	{"internal/uishared/themerecipe/base_menu.go", "MenuFooterInk", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "6f30c105aefdc1d3613c5385/4", ""},
	{"internal/uishared/themerecipe/base_menu.go", "MenuHold", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "eb9d4ce97f075831cee6f29e/4", ""},
	{"internal/uishared/themerecipe/base_menu.go", "MenuEntry", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "3adeae5082e9587445b12624/4", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "CalendarFocus", ruleComponentAppearanceBranch, "mode compare", "p0.Mode != theme.AppearanceLight", "852a4491aa91fd0821d19e7b/1", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "RangeMiddleBorder", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "902faac236ed60e97e316ad5/1", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "RangeMiddleBorder", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "77b2ff906a5fb9cbb7384ec5/1", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "TreeSelectionFill", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "60f28aacc1a1ee78b4f7d6d0/1", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "CommandMark", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "7847ab1cb436a95809d16c90/5", ""},
	{"internal/uishared/themerecipe/base_navigation.go", "TimelineMarker", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "2ae99ee6f1f86c73a50fdea8/1", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "CheckedToggle", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "e841d6c4e8b882af45325ea3/1", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleFill", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "d2e48fd1b6ce5e5b6676fb2b/1", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleFeedback", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "b5e8f117c88432d490e04d74/1", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleLabel", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleLabel", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "e0a7a8fc84ddcbd67c42c714/2", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleLabel", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "c346652873bf66d6896a19cd/5", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleCapsule", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleHoverEdge", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "9f99d45479f7b96577da409d/2", ""},
	{"internal/uishared/themerecipe/base_toggle.go", "ToggleFocus", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "770143e080bbcdf23983eb2d/4", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "SeamInk", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "5347dd739d2c25e305f61a73/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "ActiveSeamInk", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "f9d90b30a8dc2259cb582aa3/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "QuietActionEdges", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "fb0d07bbafe83694a80223fb/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "SelectedActionEdge", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "45d8c3752e2f24ff46946286/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "FilledEdge", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "01af13ff308644b49178ff94/3", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "DangerTileEdge", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "3f8bb1482d495412afcb4936/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "ComposerFocus", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "3d52c03607cef9f79ded6461/6", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "NavRest", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "c228d5b8ec7328cfc59f3a60/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "NavOutline", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "3626c4507e60e71a9ed13575/6", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "NavOutline", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "3626c4507e60e71a9ed13575/11", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "EmptyTrack", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "3e15cbab5f0109ba2ba229c0/1", ""},
	{"internal/uishared/themerecipe/shared_chrome.go", "ReserveFill", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, .88)", "08dc3ab0f84840f44c2a59bb/1", ""},
	{"internal/uishared/themerecipe/shared_code.go", "ActiveTool", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "809927fed796d56f2ca9dbda/1", ""},
	{"internal/uishared/themerecipe/shared_code.go", "InlineDiff", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "536ceb915f53087dbed83365/1", ""},
	{"internal/uishared/themerecipe/shared_code.go", "InlineDiff", ruleComponentStaticColorMix, "Mix(static)", "p0.Surface.Canvas.Mix(p0.Status.Danger.Mark, 0.30)", "2f2ccb89e701cecc2261762b/4", ""},
	{"internal/uishared/themerecipe/shared_code.go", "DiffGutterWashes", ruleComponentStaticColorMix, "MixOklab(static)", "v0.MixOklab(v1, v2)", "ca039356b1a7363d6cf05eba/2", ""},
	{"internal/uishared/themerecipe/shared_code.go", "DiffGutterWashes", ruleComponentStaticColorMix, "MixOklab(static)", "v0.MixOklab(v1, v2)", "ca039356b1a7363d6cf05eba/2", ""},
}

// Component-specific drawing permissions require verified theme inputs.
var drawingReads = []readKey{
	// Media backing preserves non-light window tokens and uses resolved dark roles in light windows.
	{"ui/imageviewer/reactive.go", "mediaTokens", ruleComponentAppearanceBranch, "mode compare", "p0.Mode != theme.AppearanceLight", "91c193a8e97bcba235d5b8c0/1", ""},
	{"ui/imageviewer/reactive.go", "mediaTokens", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "6268e2d6ca0b7ef2be1f3b4d/1", ""},
}

func TestDrawingPermissionBudget(t *testing.T) {
	functions := make(map[[2]string]bool)
	for _, key := range drawingReads {
		functions[[2]string{key.file, key.function}] = true
	}
	if len(functions) > 44 || len(drawingReads) > 89 {
		t.Fatalf("drawing permissions cover %d functions and %d reads", len(functions), len(drawingReads))
	}
}
