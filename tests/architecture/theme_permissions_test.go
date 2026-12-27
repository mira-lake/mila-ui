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
	{"internal/uishared/themerecipe/data_annotation.go", "ReaderScopeFrame", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "f3cd9f895202c8c528095622/6", ""},
	{"internal/uishared/themerecipe/data_annotation.go", "ReviewCardStyle", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "c291457bcbc9c5fb42439d9a/1", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartEmphasisSurface", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "ad17d48843a01115cf267d1d/1", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartAreaFill", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "864182de3df6c0b0a33f6fbe/7", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartLineDimColor", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "5ea146ce9535d80e354811bd/14", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartSparklineBarFill", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "5302d7bc2dd4cc5e3b5cbbcb/1", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartBarFill", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(p0.Surface.Canvas, .78)", "0cc71593f665c85e12aaa928/2", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartBarFill", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(p0.Surface.Canvas, .24)", "4c572b82709c7a041ece58f1/2", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartAreaFill", ruleComponentStaticColorMix, "Mix(static)", "p1.Border.Mix(p1.SurfacePressed, .35)", "a4e9af6327a3310156d23f5d/2", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartAreaFill", ruleComponentStaticColorMix, "Mix(static)", "p1.SurfacePressed.Mix(p1.Border, .25)", "9ddb54ffea82a900261d2618/2", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartPieSectorFill", ruleComponentStaticColorMix, "Mix(static)", "p1.Mix(p0.Surface.Canvas, .15)", "9013eb5c1c2a860774b6d830/1", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartPieSectorFill", ruleComponentStaticColorMix, "Mix(static)", "p1.Mix(p0.Surface.Canvas, .52)", "cd483e30bf41725bf943e254/1", ""},
	{"internal/uishared/themerecipe/data_chart.go", "ChartSparklineBarFill", ruleComponentStaticColorMix, "Mix(static)", "p1.Mix(p0.Surface.Canvas, v0)", "1d102bbb08e20290cb98d40d/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeHighlight", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "885ee0e6797a30d42ba39691/10", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeHighlight", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "21c2e6db1382a66d54b08c1c/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeHighlight", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "0e4f1e0ead06fcbefbb35e02/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeHighlight", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "366ea144cd17178cbfb83714/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "DiffWordOverlay", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "f8fce4bafaef5a0dee6cf1bf/5", ""},
	{"internal/uishared/themerecipe/data_code.go", "DiffStatsPendingInks", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "3a775cc39584b99bfc68e374/2", ""},
	{"internal/uishared/themerecipe/data_code.go", "DiffStatsPendingInks", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "3a775cc39584b99bfc68e374/8", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeSyntaxChromeAlpha", ruleComponentStaticColorMix, "WithAlpha8(static)", "theme.WithAlpha8(p0, codeblockcore.SelectionAlpha)", "6ae7a9148b2d4be4f870512c/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeSyntaxChromeAlpha", ruleComponentStaticColorMix, "WithAlpha8(static)", "theme.WithAlpha8(p1, codeblockcore.ScrollbarAlpha)", "670b3ff63ae4ed8916aa002f/9", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeChromeAccentStates", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, .1)", "e7230fd331cc836b761f7d89/1", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeChromeAccentStates", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, .2)", "e7230fd331cc836b761f7d89/7", ""},
	{"internal/uishared/themerecipe/data_code.go", "CodeReadableInk", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p2, .08)", "417c7f640f0163c96ac4ef09/2", ""},
	{"internal/uishared/themerecipe/data_code.go", "DiffWordOverlay", ruleComponentStaticColorMix, "WithAlpha8(static)", "theme.WithAlpha8(p1.Mark, 64)", "fb7e3dd7e859d3b3395eca83/1", ""},
	{"internal/uishared/themerecipe/data_compare.go", "CompareDivider", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "20b40a09fbfe1b957b826adc/2", ""},
	{"internal/uishared/themerecipe/data_compare.go", "CompareDivider", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceDark", "b348bf0bd8497e6e48458577/1", ""},
	{"internal/uishared/themerecipe/data_compare.go", "CompareDivider", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "49d45e7ae0dfe4fc06255441/1", ""},
	{"internal/uishared/themerecipe/data_compare.go", "CompareDivider", ruleComponentAppearanceBranch, "Traits.StrongBorders", "p0.Traits.StrongBorders", "66cd7b47d5c8bd24073fa4e8/1", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "RecorderPulseColor", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "c1d87597f6e9196ff78a8317/16", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "RecorderRecordingEdge", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "93306fa0ddfa2bf3ef685d1d/3", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "RecorderSoftEdge", ruleComponentAppearanceBranch, "Traits.StrokeElevation", "p0.Traits.StrokeElevation", "6fef74483d84623918ffc082/6", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "RecorderWaveformInks", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "b2c826ce6fe4aebb3820f90d/1", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "InverseActionSurface", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .18)", "c755bd3330a45f354e9bcd7a/1", ""},
	{"internal/uishared/themerecipe/data_recorder.go", "InverseActionSurface", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .08)", "b741a8d3f9109f48dfe46085/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "TableRowBaseSurface", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "01afe56c79c05814f21ac32c/5", ""},
	{"internal/uishared/themerecipe/data_scale.go", "TableValueBarFill", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "b90a951864be31bb3e63fe41/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "TableValueBarFill", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "e2879365f1b853d558f86263/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "HeatmapDimmedFill", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, 0.2)", "2dfcc708a539f75895548a61/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "HeatmapInteractiveFill", ruleComponentStaticColorMix, "Mix(static)", "p2.Mix(v0, 0.4)", "6a1d6d205547caa3c718b12f/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "HeatmapInteractiveFill", ruleComponentStaticColorMix, "Mix(static)", "p2.Mix(v0, 0.2)", "46f4a5cd996ff1981ab76533/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "HeatmapDimmedZeroOutline", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, 0.35)", "0d28e73d26d234cbaae33c29/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "CapacityGlossFill", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(p0.Text.Primary, .12)", "5822d7eb05a5faed105bcbd0/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "ProgressRingColors", ruleComponentStaticColorMix, "Mix(static)", "v0.Track.Mix(v0.Complete, progressCustomActivePeak)", "622d2d4ed709598fbf9e163e/4", ""},
	{"internal/uishared/themerecipe/data_scale.go", "ProgressRingColors", ruleComponentStaticColorMix, "Mix(static)", "v0.Track.Mix(v0.Complete, progressCustomActiveTrough)", "2546ad9ae08877043b9a1c9d/4", ""},
	{"internal/uishared/themerecipe/data_scale.go", "StatusSegmentDisabledMix", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .48)", "1fd0ca0234cf85c949ad1d48/1", ""},
	{"internal/uishared/themerecipe/data_scale.go", "TerrainFacetEmphasis", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, .28)", "d2f917d27416728f051986c9/2", ""},
	{"internal/uishared/themerecipe/data_scale.go", "TerrainFacetEmphasis", ruleComponentStaticColorMix, "Mix(static)", "p0.Mix(p1, .25)", "254fdbfb9a05e6bd058ce787/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "SlideConfirmGrip", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "64c61ab7429c059134f5ee02/5", ""},
	{"internal/uishared/themerecipe/data_slider.go", "PrecisionTrack", ruleComponentAppearanceBranch, "mode compare", "p0.Mode == theme.AppearanceLight", "e9abdd957d236dd789ac8be5/1", ""},
	{"internal/uishared/themerecipe/data_slider.go", "PrecisionTrack", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "82bfab1082f5c0890a710967/1", ""},
	{"internal/uishared/themerecipe/data_slider.go", "PrecisionThumbGeometry", ruleComponentAppearanceBranch, "Tokens.HighContrast", "p0.HighContrast", "a20a3e2eff62ca2903cb2605/23", ""},
	{"internal/uishared/themerecipe/data_slider.go", "SlideConfirmGrip", ruleComponentStaticColorMix, "Mix(static)", "p1.OnFill.Mix(p1.Fill, .12)", "87de9b358ee47de8d524553a/11", ""},
	{"internal/uishared/themerecipe/data_slider.go", "PrecisionTrack", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .28)", "713730b4669cb72cc005a8e6/4", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .30)", "1785ae1e491061ad0547d284/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .82)", "2041e85f98110312366647cb/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .86)", "73cc1f1cb7d15d48ac8c6c89/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .38)", "e3369b5a19a59b9934525574/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .28)", "faebc126c01994dbc6076c15/2", ""},
	{"internal/uishared/themerecipe/data_slider.go", "ElasticSliderPalette", ruleComponentStaticColorMix, "Mix(static)", "v0.Mix(v1, .72)", "d1e849779137735debf224b8/2", ""},
}

// Component-specific drawing permissions require verified theme inputs.
var drawingReads = []readKey{
	{"ui/chart/axis.go", "chartDataTone", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "p0.Traits.FlatRestingSurfaces", "928b4ced19cda6fd7380a995/1", ""},
	{"ui/codeblock/syntax_resolve.go", "codeThemeFromFace", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "theme.TraitsFor(theme.ModeOf(p0), false).FlatRestingSurfaces", "fb506bf3ef6ef4e912b6874b/2", ""},
	{"ui/codeblock/syntax_resolve.go", "codeThemeFromFace", ruleComponentAppearanceBranch, "theme.TraitsFor", "theme.TraitsFor(theme.ModeOf(p0), false)", "fb506bf3ef6ef4e912b6874b/3", ""},
	{"ui/codeblock/theme.go", "ApplyFace", ruleComponentAppearanceBranch, "Tokens.HighContrast", "theme.TokensFor(p0).HighContrast", "b46b6d7b29a5acc64347f2b8/2", ""},
	{"ui/codeblock/theme.go", "*AppearanceState.resolveWith", ruleComponentAppearanceBranch, "mode compare", "theme.ModeOf(v0) != theme.AppearanceBlack", "9292e7beea5b21a0a51f4476/1", ""},
	{"ui/codeblock/theme.go", "*AppearanceState.resolveWith", ruleComponentAppearanceBranch, "Traits.FlatRestingSurfaces", "theme.TraitsFor(theme.ModeOf(p0), false).FlatRestingSurfaces", "ab73e8ce703db23fa61ea290/6", ""},
	{"ui/codeblock/theme.go", "*AppearanceState.resolveWith", ruleComponentAppearanceBranch, "theme.TraitsFor", "theme.TraitsFor(theme.ModeOf(p0), false)", "ab73e8ce703db23fa61ea290/7", ""},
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
