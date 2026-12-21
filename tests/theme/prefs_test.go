package theme_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAppearancePrefsValidPalette(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		p := theme.AppearancePrefs{Mode: mode, LightPreset: theme.PresetMoon, DarkPreset: theme.PresetMoon, AccentHex: "#0fa"}
		if !p.ValidPalette() {
			t.Fatal(p)
		}
	}
	for _, p := range []theme.AppearancePrefs{
		{},
		{Mode: "unknown"},
		{Mode: theme.AppearanceLight, LightPreset: "unknown"},
		{Mode: theme.AppearanceBlack, DarkPreset: "unknown"},
		{Mode: theme.AppearanceDark, AccentHex: "#ggg"},
		{Mode: theme.AppearanceLight, LightPreset: theme.PresetQuietNoir},
		{Mode: theme.AppearanceDark, DarkPreset: theme.PresetPaperSlate},
		{Mode: theme.AppearanceBlack, DarkPreset: theme.PresetPaperSlate},
		{Mode: theme.AppearanceLight, LightPreset: theme.PresetPaperSlate, DarkPreset: theme.PresetPaperSlate},
		{Mode: theme.AppearanceDark, LightPreset: theme.PresetQuietNoir, DarkPreset: theme.PresetQuietNoir},
	} {
		if p.ValidPalette() {
			t.Fatalf("accepted palette with fallback %+v", p)
		}
	}
}

func TestAppearancePrefsZeroValueMarshalsEmptyObject(t *testing.T) {
	var zero theme.AppearancePrefs
	data, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("marshal zero AppearancePrefs: %v", err)
	}
	if string(data) != "{}" {
		t.Fatalf("zero AppearancePrefs JSON = %s, want {}", data)
	}

	opts := zero.ToOptions()
	if opts.Mode != theme.AppearanceLight {
		t.Fatalf("zero ToOptions().Mode = %q, want %q", opts.Mode, theme.AppearanceLight)
	}
	if opts.Accent != (s.Color{}) || opts.Radius != theme.RadiusCompact || opts.PanelMaterial != theme.PanelSolid || opts.Tint.IsSet() {
		t.Fatalf("zero ToOptions() drifted: %+v", opts)
	}
	if got := theme.AppearancePrefsFrom(theme.AppearanceOptions{}); got != zero {
		t.Fatalf("AppearancePrefsFrom(zero) = %+v, want zero", got)
	}

	var decoded theme.AppearancePrefs
	if err := json.Unmarshal([]byte(`{}`), &decoded); err != nil {
		t.Fatalf("unmarshal {}: %v", err)
	}
	if decoded != zero {
		t.Fatalf("unmarshal {} = %+v, want zero", decoded)
	}
}

func TestTintJSONRoundTrip(t *testing.T) {
	var unset theme.Tint
	if !unset.IsZero() {
		t.Fatal("zero Tint must report IsZero() == true")
	}
	raw, err := json.Marshal(unset)
	if err != nil || string(raw) != "null" {
		t.Fatalf("marshal unset Tint = %q, err=%v; want null", raw, err)
	}

	mono := theme.TintPercent(0)
	if mono.IsZero() || !mono.IsSet() {
		t.Fatal("TintPercent(0) must be set and non-zero for omitzero")
	}
	raw, err = json.Marshal(mono)
	if err != nil || string(raw) != "0" {
		t.Fatalf("marshal TintPercent(0) = %q, err=%v; want 0", raw, err)
	}

	var decodedMono theme.Tint
	if err := json.Unmarshal([]byte(`0`), &decodedMono); err != nil {
		t.Fatalf("unmarshal 0: %v", err)
	}
	if !decodedMono.IsSet() || decodedMono.Amount(1) != 0 {
		t.Fatalf("decoded 0 Tint = set:%v amount:%v, want set:true amount:0", decodedMono.IsSet(), decodedMono.Amount(1))
	}

	// Verify explicit 0% monochrome survives AppearancePrefs round-trip and is NOT omitted.
	prefs := theme.AppearancePrefs{Tint: theme.TintPercent(0)}
	data, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal monochrome prefs: %v", err)
	}
	if string(data) != `{"tint":0}` {
		t.Fatalf("monochrome prefs JSON = %s, want {\"tint\":0}", data)
	}
	var prefsOut theme.AppearancePrefs
	if err := json.Unmarshal(data, &prefsOut); err != nil {
		t.Fatalf("unmarshal monochrome prefs: %v", err)
	}
	if !prefsOut.Tint.IsSet() || prefsOut.Tint.Amount(1) != 0 {
		t.Fatalf("round-tripped monochrome Tint = set:%v amount:%v", prefsOut.Tint.IsSet(), prefsOut.Tint.Amount(1))
	}

	// Null clears an existing explicit tint back to unset.
	if err := json.Unmarshal([]byte(`null`), &decodedMono); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	if decodedMono.IsSet() || !decodedMono.IsZero() {
		t.Fatalf("unmarshal null did not clear Tint: %+v", decodedMono)
	}

	for _, tc := range []struct {
		pct  float32
		want string
	}{
		{0, "0"},
		{29, "29"},
		{40, "40"},
		{57, "57"},
		{100, "100"},
		{12.5, "12.5"},
		{12.345, "12.345"},
	} {
		tint := theme.TintPercent(tc.pct)
		b, err := json.Marshal(tint)
		if err != nil || string(b) != tc.want {
			t.Fatalf("TintPercent(%g) JSON = %q (err=%v), want %q", tc.pct, b, err, tc.want)
		}
		var back theme.Tint
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("unmarshal %q: %v", b, err)
		}
		if !back.IsSet() || back.Amount(0) != tint.Amount(0) || back.Percent(0) != tint.Percent(0) {
			t.Fatalf("TintPercent(%g) round-trip mismatch: got amount=%v pct=%v want amount=%v pct=%v",
				tc.pct, back.Amount(0), back.Percent(0), tint.Amount(0), tint.Percent(0))
		}
	}

	// Verify exact lossless float32 round-trip for arbitrary in-range Tint values.
	for _, tc := range []struct {
		name string
		tint theme.Tint
	}{
		{"zero", theme.TintPercent(0)},
		{"forty", theme.TintPercent(40)},
		{"hundred", theme.TintPercent(100)},
		{"three-decimals", theme.TintPercent(12.345)},
		{"one-third", theme.TintAmount(float32(1.0 / 3))},
		{"nextafter-zero", theme.TintAmount(math.Nextafter32(0, 1))},
		{"nextafter-one", theme.TintAmount(math.Nextafter32(1, 0))},
		{"two-ulps-below-one", theme.TintAmount(math.Nextafter32(math.Nextafter32(1, 0), 0))},
		{"pigeonhole-0.64-plus-ulp", theme.TintAmount(math.Nextafter32(0.64, 1))},
	} {
		b, err := json.Marshal(tc.tint)
		if err != nil {
			t.Fatalf("%s: marshal failed: %v", tc.name, err)
		}
		var back theme.Tint
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatalf("%s: unmarshal %q failed: %v", tc.name, b, err)
		}
		if !back.IsSet() || math.Float32bits(back.Amount(0)) != math.Float32bits(tc.tint.Amount(0)) {
			t.Fatalf("%s: JSON %s drifted float32 amount: got %.9g (%#x), want %.9g (%#x)",
				tc.name, b, back.Amount(0), math.Float32bits(back.Amount(0)), tc.tint.Amount(0), math.Float32bits(tc.tint.Amount(0)))
		}
	}

	var bad theme.Tint
	if err := json.Unmarshal([]byte(`"40"`), &bad); err == nil {
		t.Fatal("expected error unmarshaling string into Tint")
	}
}

func TestRadiusStyleAndPanelMaterialJSON(t *testing.T) {
	for _, tc := range []struct {
		val  theme.RadiusStyle
		want string
	}{
		{theme.RadiusCompact, "compact"},
		{theme.RadiusSharp, "sharp"},
		{theme.RadiusSoft, "soft"},
	} {
		if tc.val.String() != tc.want {
			t.Fatalf("RadiusStyle(%d).String() = %q, want %q", tc.val, tc.val.String(), tc.want)
		}
		b, err := json.Marshal(tc.val)
		if err != nil || string(b) != `"`+tc.want+`"` {
			t.Fatalf("marshal %v = %q (err=%v)", tc.val, b, err)
		}
		var got theme.RadiusStyle
		if err := json.Unmarshal(b, &got); err != nil || got != tc.val {
			t.Fatalf("unmarshal %s = %v (err=%v), want %v", b, got, err, tc.val)
		}
	}
	var r theme.RadiusStyle = theme.RadiusSoft
	if err := json.Unmarshal([]byte(`""`), &r); err != nil || r != theme.RadiusCompact {
		t.Fatalf("empty string radius = %v (err=%v), want RadiusCompact", r, err)
	}
	if err := json.Unmarshal([]byte(`"unknown"`), &r); err == nil {
		t.Fatal("expected error for unknown RadiusStyle")
	}
	if err := json.Unmarshal([]byte(`2`), &r); err == nil {
		t.Fatal("expected error for numeric RadiusStyle")
	}

	for _, tc := range []struct {
		val  theme.PanelMaterial
		want string
	}{
		{theme.PanelSolid, "solid"},
		{theme.PanelTranslucent, "translucent"},
	} {
		if tc.val.String() != tc.want {
			t.Fatalf("PanelMaterial(%d).String() = %q, want %q", tc.val, tc.val.String(), tc.want)
		}
		b, err := json.Marshal(tc.val)
		if err != nil || string(b) != `"`+tc.want+`"` {
			t.Fatalf("marshal %v = %q (err=%v)", tc.val, b, err)
		}
		var got theme.PanelMaterial
		if err := json.Unmarshal(b, &got); err != nil || got != tc.val {
			t.Fatalf("unmarshal %s = %v (err=%v), want %v", b, got, err, tc.val)
		}
	}
	var m theme.PanelMaterial = theme.PanelTranslucent
	if err := json.Unmarshal([]byte(`""`), &m); err != nil || m != theme.PanelSolid {
		t.Fatalf("empty string panel material = %v (err=%v), want PanelSolid", m, err)
	}
	if err := json.Unmarshal([]byte(`"glass"`), &m); err == nil {
		t.Fatal("expected error for unknown PanelMaterial")
	}
	if err := json.Unmarshal([]byte(`1`), &m); err == nil {
		t.Fatal("expected error for numeric PanelMaterial")
	}
}

func TestAppearancePrefsFullRoundTripAndOptionsConversion(t *testing.T) {
	origOpts := theme.AppearanceOptions{
		Mode:          theme.AppearanceDark,
		LightPreset:   theme.PresetPaperSlate,
		DarkPreset:    theme.PresetMidnightSlate,
		Accent:        s.Hex("#3A4FD1"),
		Radius:        theme.RadiusSoft,
		Tint:          theme.TintPercent(65),
		PanelMaterial: theme.PanelTranslucent,
		Typography: theme.TypographyOptions{
			UIFont:      "Inter",
			MonoFont:    "JetBrains Mono",
			ReadingFont: "Newsreader",
			BaseSize:    15,
			ReadingSize: 18,
		},
		HighContrast:     true,
		HighContrastDiff: true,
	}

	prefs := theme.AppearancePrefsFrom(origOpts)
	if prefs.AccentHex != "#3a4fd1" {
		t.Fatalf("AccentHex = %q, want #3a4fd1", prefs.AccentHex)
	}

	raw, err := json.Marshal(prefs)
	if err != nil {
		t.Fatalf("marshal prefs: %v", err)
	}
	text := string(raw)
	for _, want := range []string{
		`"mode":"dark"`,
		`"light_preset":"paper-slate"`,
		`"dark_preset":"midnight-slate"`,
		`"accent_hex":"#3a4fd1"`,
		`"radius":"soft"`,
		`"tint":65`,
		`"panel_material":"translucent"`,
		`"ui_font":"Inter"`,
		`"mono_font":"JetBrains Mono"`,
		`"reading_font":"Newsreader"`,
		`"base_size":15`,
		`"reading_size":18`,
		`"high_contrast":true`,
		`"high_contrast_diff":true`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("JSON %s missing %s", text, want)
		}
	}

	var decoded theme.AppearancePrefs
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal prefs: %v", err)
	}
	if decoded != prefs {
		t.Fatalf("decoded prefs = %+v, want %+v", decoded, prefs)
	}
	if back := decoded.ToOptions(); back != origOpts {
		t.Fatalf("round-tripped options = %+v, want %+v", back, origOpts)
	}
}

func TestAppearancePrefsAccentHexEdgeCases(t *testing.T) {
	if got := (theme.AppearancePrefs{AccentHex: "#0f8"}).ToOptions().Accent; got != s.RGB(0x00, 0xff, 0x88) {
		t.Fatalf("#0f8 Accent = %+v, want RGB(0,255,136)", got)
	}
	if got := (theme.AppearancePrefs{AccentHex: " #AABBCC "}).ToOptions().Accent; got != s.RGB(0xaa, 0xbb, 0xcc) {
		t.Fatalf("#AABBCC Accent = %+v, want RGB(170,187,204)", got)
	}
	for _, bad := range []string{"", "#", "#12", "#1234", "#12345", "#1234567", "#12345678", "#gggggg", "blue"} {
		if got := (theme.AppearancePrefs{AccentHex: bad}).ToOptions().Accent; got != (s.Color{}) {
			t.Errorf("invalid AccentHex %q produced %+v, want zero color", bad, got)
		}
	}
	// Partial legacy JSON restores cleanly with defaults for omitted fields.
	var partial theme.AppearancePrefs
	if err := json.Unmarshal([]byte(`{"mode":"black","high_contrast":true}`), &partial); err != nil {
		t.Fatalf("unmarshal partial: %v", err)
	}
	opts := partial.ToOptions()
	if opts.Mode != theme.AppearanceBlack || !opts.HighContrast || opts.Radius != theme.RadiusCompact || opts.PanelMaterial != theme.PanelSolid || opts.Tint.IsSet() {
		t.Fatalf("partial options = %+v", opts)
	}
}
