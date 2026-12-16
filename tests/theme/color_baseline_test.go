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
			"05a95fd1ab50cd779e2b92a2bb575b1a0c02c9590c9654db02fbfbf8322ce6d3",
			"7f7acb80ecc4da9db57c08a7c4d190a3e2751bb02126d473be0c28249e4a33d9",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"eff8b708b46eb2d0d5aea8e08e9d716206427be191d24dc145043d31962f42fd",
			"a963fa7f0149d9c2c6d21be32cabeff891e0be373536d912d7632ca7389669f5",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"01a038dfa190cbbb2f4ae099c6694f0746dfc207f5fe8987c9b5c7959e4b1e10",
			"f0c76052c46e5d2380b73ac2d5375298ef2d69130618881cadc0ebadb25f5683",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"584d356b39effd80fc0f654ad2db2ebe42328831943dd4fdfbe75e3d27fbe99b",
			"d8ce312b3e79e9b683d781dcbbf8837616e401448b94619ca5fad71ffb542a12",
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
			"88470d784ab1e15f3b7834fb7e5a851aa4663b546620098619a1ea34ae4da487",
			"4799b3ef8e2fff4c78b0bc333d9b099fb3961f82a81c26576724ee4dba4b3cb8",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"148cb1441ace4c783ca3f7effb13f024c6295484337a7212e15985ebc715f3e7",
			"e8eeb6db5ca554f5439cad1aa0d5ee0a5403278ea532257bc63130aeafa4c688",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"48d5ee322d46d7ddc11e2a28adf2ed8f8360a63c224bc2284e42af0107ebc376",
			"6b50ab73e7c691f31fb61785e05b87c0a3e85404a563be9ee64ef786c8921632",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"aa5a4ad3c1648f14157d8e7d0f5a01dd18e4fdfd66484985449610507b32cac4",
			"ea13b6462aecd79bc332e6b82b7b72b24ee88bdd9d6d211da116cbe85af26ef0",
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
