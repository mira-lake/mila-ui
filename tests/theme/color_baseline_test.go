package theme_test

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Each digest covers the RGBA channels of every token color, including chart
// series, shadows and the original accent, in declaration order.
func tokenColorDigest(sets ...theme.Tokens) string {
	return tokenColorDigestFiltered(nil, sets...)
}

func tokenColorDigestFiltered(skip map[string]bool, sets ...theme.Tokens) string {
	h := sha256.New()
	var visit func(reflect.Value, string)
	visit = func(v reflect.Value, prefix string) {
		switch {
		case v.Type() == reflect.TypeFor[s.Color]():
			c := v.Interface().(s.Color)
			h.Write([]byte{c.R, c.G, c.B, c.A})
		case v.Kind() == reflect.Array:
			for i := range v.Len() {
				visit(v.Index(i), prefix)
			}
		case v.Kind() == reflect.Struct:
			for i := range v.NumField() {
				f := v.Type().Field(i)
				if !f.IsExported() {
					continue
				}
				next := f.Name
				if prefix != "" {
					next = prefix + "." + f.Name
				}
				if skip[next] {
					continue
				}
				visit(v.Field(i), next)
			}
		}
	}
	for _, tok := range sets {
		visit(reflect.ValueOf(tok.AccentSeed()), "")
		visit(reflect.ValueOf(tok), "")
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestTokenColorBaseline(t *testing.T) {
	type palette struct {
		mode theme.AppearanceMode
		id   theme.PresetID
	}
	// Standard and high-contrast digests for each authored palette (all 243
	// cataloged color roles plus elevation shadow specs and accent seed).
	want := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"e310ef2c7b11c1852c619807fe525c51a98f1b048b968295d23ca58f28dd9884",
			"355c74582bb9c743e73655a6e37c6cf6ae77dce8ab8dda9415752d31af9d7d6e",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"fde872038114ac760dc81e5c8834672a5a8456893fdcf95accb64203da5fe0c9",
			"fcf537a4045570da2ac91fd1ce246efedb219431fc743565d2a2fece9c19a2c7",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"01a038dfa190cbbb2f4ae099c6694f0746dfc207f5fe8987c9b5c7959e4b1e10",
			"f0c76052c46e5d2380b73ac2d5375298ef2d69130618881cadc0ebadb25f5683",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"d93d439048981c6c5440968eba0f273ce8f14185af1749db32bdc9dab06f404a",
			"238245374df6e57fbd72f8262ce75e939da1ada07eb1a4519574a0f00556857b",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"aae6f944385cd31ae3e30efced129b1625c63eb8a8880305293c78f604c13d73",
			"239cbdf945b39195a4a8ba0ae7ba7ed0392b9999d4799c4edf14e3fa8ac2320f",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"af5b3e00f285b3ea3b4817b2881bf9c9a10f426c7773bf6a6f99261fb245287d",
			"ead32e6ee7b47bd3777bc2a6997f40cd745c8fc55fb9600c4f858df0bc4c1354",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"73da339d07e568c2c34a5d4fa01fe4b4d845aaaa6a6144348da074bdb8de2147",
			"abf49e1a0db1225c60522d2af8db4badddc66820a83e12d0bc51ea71d9c4fab9",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"292c67392aedb8e869b12147a886bb1002c67cda8dc5b8b71f41cc7e38fdc499",
			"f0f3453721475a95af746170cec5bb598e16c748fab60e197ec8c8a47d36b8a5",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"36f640613e9fddd57f47d57e8f2008e2c7c4e45054be598d46795b8f1107cce0",
			"a9a727e228cabf04faf8609063e51c7ede0d4ddc93567e57733b1348774650af",
		},
	}
	// Pre-extension digests covering only the original 227 color roles + 5 shadow
	// specs, guaranteeing zero value drift across every pre-existing role.
	wantCore := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"e76cdfe5679ff363e7be43653cd4cdc3c6a1d78d812bd3a41d9215c40f614120",
			"1689dbfcda1cc894697ca7d8a682227384826667d480989c69c0ea63156084bf",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"b6c550abd304600bfcb41fb1bed2fc02c811dbb767a1ec6f3de7a20421b45c7e",
			"8d7c81d99afdf08ac1cde193ef28845920d277fdc3e225d952d6444cc990dc72",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"48d5ee322d46d7ddc11e2a28adf2ed8f8360a63c224bc2284e42af0107ebc376",
			"6b50ab73e7c691f31fb61785e05b87c0a3e85404a563be9ee64ef786c8921632",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"8fc192e09cfb4fcdcb399c418ef933929d4f0efe9868f4631e7b2147028bcb39",
			"014ef25121c56ce542419436d8bf7b2de19532e56b715572fed8afe9868ebb7c",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"4d41deb90ec310a403808700701b344462ecff7a0308ee0b121151c6ed379d6c",
			"f2c8832b1de1d8db24ee43216c65db92b43f3164aeabdf18fc2ed1de0d54bb67",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"aaf717d29862edc95d9d0bffdb5669f0acb6a144ba39da4af7077e0186a5984d",
			"c7ad6e7dbfa2c4dc655e5903b4027ab0c002f3614df23f42d2b39eca45020253",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"a30fef50ad14aa83ff861e220219a4d5caeffb6a5373010e3c4fb67521a159a0",
			"82efba597d61b42621cbf690f1ce9e9905faeac87964addca15a97e15d5bc007",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"e4313f4449f6ac0aa67efb39197654b8a05a12bfd295cd0e9d1933e886362544",
			"2e12210dc3db274e493ea714937aeb7f10c27b5784ca68f97e127e3d47fbe146",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"eb741971b74d2870d588183b8aeea523f6bf060e1b410ea51fb06e0d74b3f030",
			"6b0ba2ebe1694ed7ce0d58904a36ab60cb8068763bb822e56040e02dfeddf670",
		},
	}
	extendedFields := map[string]bool{
		"Surface.Well":           true,
		"Surface.WellHighlight":  true,
		"Surface.Card":           true,
		"Surface.ActivePill":     true,
		"Surface.OverlayOpaque":  true,
		"Border.Frame":           true,
		"Border.FrameHover":      true,
		"Border.FrameFocus":      true,
		"Border.Separator":       true,
		"Border.Quiet":           true,
		"Border.ControlInset":    true,
		"Border.TopHighlight":    true,
		"Selection.Outline":      true,
		"Selection.MatchSurface": true,
		"Selection.ControlFill":  true,
		"Selection.ControlInk":   true,
		"Shadow.LightSubtle":     true,
	}
	for preset := range want {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for i, hc := range []bool{false, true} {
				// A preset from the other polarity falls back to the
				// mode's default. Black always uses its single palette.
				o := theme.AppearanceOptions{Mode: mode, HighContrast: hc, LightPreset: preset.id, DarkPreset: preset.id}
				p := palette{mode: mode}
				if mode == preset.mode {
					p.id = preset.id
				}
				app := theme.NewAppearance(o)
				o.PanelMaterial, o.HighContrastDiff = theme.PanelTranslucent, true
				glass := theme.NewAppearance(o)
				sets := []theme.Tokens{theme.TokensFor(app.Theme), app.Tokens(), theme.TokensFor(glass.Theme), glass.Tokens()}
				if got := tokenColorDigest(sets...); got != want[p][i] {
					t.Errorf("palette %v in %s, high contrast %t: got %s, want %s", preset, mode, hc, got, want[p][i])
				}
				if gotCore := tokenColorDigestFiltered(extendedFields, sets...); gotCore != wantCore[p][i] {
					t.Errorf("core palette %v in %s, high contrast %t drifted: got %s, want %s", preset, mode, hc, gotCore, wantCore[p][i])
				}
			}
		}
	}
}
