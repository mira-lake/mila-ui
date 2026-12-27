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
	{"internal/uishared/themerecipe/nav_selection.go", "SelectableRowAttr", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "1f3a2a3c08c5769bee7912be/1", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "PathRowSelectionMark", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "4d7f9a86aac249fc24f6889e/8", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "ConfirmActionStyle", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "17ab862604df357f14820007/2", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "StrokeSelectionOutline", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "fcbb8658b63d0abd0df6ddb5/6", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "StrokeControlRadius", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "0b44c447ed0a5500d78b970d/5", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "FlatSelectedRowOverlay", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "5277372e9013af6d673c8732/6", ""},
	{"internal/uishared/themerecipe/nav_selection.go", "GripRestingFill", ruleComponentAppearanceBranch, "mode compare", "p0.Mode != theme.AppearanceLight", "3c940f5b78aab00640b8e539/2", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "DisclosureHoverMark", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "4d7f9a86aac249fc24f6889e/8", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "StackedValuePillAttr", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "18c04480e1645c7cf371c456/1", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "ResetActionAttr", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "266c9dc473aaa97a035eb780/1", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "SubNavPill", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "SubNavCountBadge", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "979df89d887699971301052a/5", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "SubNavTabPerimeter", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "2072488aee6f4b9938dba00e/9", ""},
	{"internal/uishared/themerecipe/nav_settings.go", "SubNavTabPerimeter", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "da673b860fd8aeccbe491c2a/3", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "StackPanelSurface", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "4c31e09e942e6f9498cbe68c/1", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "StackPanelSurface", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "8cfd2d383116a9669a7a5c4f/1", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "FloatingPanelBorderOverride", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "1e524e432bfafbb61f869e5b/3", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "FloatingPanelBorderOverride", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "1e524e432bfafbb61f869e5b/8", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "ListInsetSurface", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "50df95aa565fc8ce54e3120c/1", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "ChromeSurface", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "d2dae14fe2c5ad5e71ebc0ec/1", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "StrokeBorderWidth", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "1e07c2de51aaf4ab499a1559/5", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "ActivePillColors", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "3bd4d1ea19c354acaddd66db/5", ""},
	{"internal/uishared/themerecipe/nav_surface.go", "NeutralAccentPair", ruleComponentAppearanceBranch, "mode compare", "p0.Mode != theme.AppearanceLight", "83e7e47abd610b01b06cd1d4/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "PluckedTabSeam", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "c75763da7f1fd828e415459c/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "PluckedTabSeam", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "0f2f580f163c9bccbd888996/3", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "PluckedTabWidths", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "8a4e0bd3c4d0ea419a68685f/5", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "SelectedTabBackground", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "17ab862604df357f14820007/2", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "DeckTabIdleBorder", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "a00b2ccf64e74d0b83b650b6/2", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "DeckTabIdleBorder", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "c095051446db24e092f20b56/3", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "TabStripSeam", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "5347dd739d2c25e305f61a73/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "AnimatedPillSelectedMarkInk", ruleComponentStaticColorMix, "Mix(static)", "p1.Mix(v0, .24)", "85412cfcd12ae51c7e605dee/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "SolidTagFace", ruleComponentAppearanceBranch, "mode compare", "p0.Mode != theme.AppearanceLight", "2028de09e8569810fbc1dcb1/10", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "UndoPendingIconAttr", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "7988cfa5cee587e883f035dc/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "UndoActiveBorder", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "9ec0ce073b6375eea59808e5/1", ""},
	{"internal/uishared/themerecipe/nav_tabs_tag.go", "UndoRetractColors", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarInlineFace", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "fd1e43efb363299542663f7e/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarInlineFace", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "17637ca105a1591296811c49/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarSwitchFace", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "cdac05e80eee3c7b732998ca/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarOverflowRow", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "60a3fcb287005ca682ab0880/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarOverflowRow", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "0d2161bc8ce54473850cd907/1", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarFilterAttr", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarFilterCutout", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "f898bfd218674ffcfefb0cdc/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarFilterWash", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "f898bfd218674ffcfefb0cdc/4", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarFilterOverlay", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "732bc562886a29ad3a1bb1a3/2", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ToolbarOverflowTriggerAttr", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "3a274de84c6b51e8fe52478a/1", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "ControlFocusRing", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "83f92d66ba0d5dcfedc1ccae/16", ""},
	{"internal/uishared/themerecipe/nav_toolbar.go", "StrokeFocusRingOverlay", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "ba8f5b67befdfc1f7cfc13cb/6", ""},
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
