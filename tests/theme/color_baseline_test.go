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
			"6cf6f7af447d36712ab5206cb5f6ef513ba275f2d5a88bb46b41e2667da341b7",
			"355c74582bb9c743e73655a6e37c6cf6ae77dce8ab8dda9415752d31af9d7d6e",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"7f39787048536a4492496f1a573ad4f8f28cb71ddd300bc16a45bf3359494fb0",
			"6ade16de62748dda74812546914663abfc5fd5a1847b273bde8a88668025968d",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"8aa35328d45a5fff8ffb678ffdec2a245d44ec480dfe83159d090a729c942bdf",
			"8721a342806dfe90c0eb13e69e3cf0440bec44d1b5c4d9e44a6ab57342061392",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"76ff89011c153f919315799ec9b079d9149f01a28e9bf84436d14fa0d50a2b73",
			"74134246bb17749209cb8eb892f94ee1dc2ad038fce7056f9c824d96a6b79172",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"cec6d1a9b9a77add3afb470bb5d3e1e2beb9a8b4a7fc2d1af9c2c29a5dfb50aa",
			"890cae31ca0a663a7e11f20388c648ac02b5f61b5894876e0403a9a99f3bb88d",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"32c992c624a0298ea0dfe10fb411170d61a5aa3e39873affbd7caecf16519880",
			"7ecce593eeb22dcdad6e5390af8c01dd91246f1eeddbb129eb1434ea67365761",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"a483e5a77059a4605c9ed08b937c1e81697d2ff094eb47ebfbd8692964aa1296",
			"2d4e9d96e3cd332d997f30b92cc4f88efd62c65bb78288b6b0df63536abed127",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"a6b5f00c83c9b7250e5b3830d42ea89c91cb6921da07d6de306f4c1e3be53b5a",
			"9050543e0c586c6a9d93db81135b181a940d45d34d5f30a3b029a95efbc9b5f2",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"25302f5b9094087fb57d5349b92f4f4b2cbc8b796912306e00ec1b23c4a462fc",
			"790c8a0e160f6018065d3cd35e5d44efbef8bcd57cbba19044b1bc5436af25cc",
		},
	}
	// Pre-extension digests covering only the original 227 color roles + 5 shadow
	// specs, guaranteeing zero value drift across every pre-existing role.
	wantCore := map[palette][2]string{
		{theme.AppearanceLight, theme.PresetMoon}: {
			"37d5a7c4dc188cb83ed87ceaa5d17eff7f1f4ebd76de896c21601b9c942e77fd",
			"1689dbfcda1cc894697ca7d8a682227384826667d480989c69c0ea63156084bf",
		},
		{theme.AppearanceLight, theme.PresetPaperSlate}: {
			"50fec8a33782829da7d0a5509c138c2cf90ecccd23aed6dcb2ee36bad52002e0",
			"f7e47089f489ae8ff655237f4605abb4efab42bb69fd0bfb7fa1957693a212b3",
		},
		{theme.AppearanceLight, theme.PresetMistSlate}: {
			"91e73c2f78a27c888191427c38abb6f176ac1e4099b924da110aa89b46d97221",
			"85d1b6614ec9dfd3562b5555ed55d9a13232b167638c427432ebbba9ba018316",
		},
		{theme.AppearanceLight, theme.PresetPaperInk}: {
			"587fc303bc7dcc08e89cba529084b05b20629b02c5a93f8720f5b85b96bfb531",
			"3091a1a4849fef680cc899bbd294f27d66a576335da791093fcdffa4c4f76e59",
		},
		{theme.AppearanceDark, theme.PresetMoon}: {
			"b10ee1705607b89aec1bc9502b50841fcbd330db0a4fb1473213cad073b8d294",
			"0ca0a036629775e67288fd2b9bdcbc0cb6d0546b3f013bbd052a475988c0c9c6",
		},
		{theme.AppearanceDark, theme.PresetQuietNoir}: {
			"62e4658160351caf2ba36aef762ebf7670b6f8279092ae3cc2f3f39a433cec09",
			"4bd25f993415a60f0e51c19fee8eb5e5253a190f65e1df0bba3f442ae0dac244",
		},
		{theme.AppearanceDark, theme.PresetGraphiteEmber}: {
			"0105b344dc2068bb784be628a5fed5c1ba2693a21c1aa60e24021e42f5055f82",
			"5c82f475607853f33fd1821e1950b4230cda036a6c0cb2858c424cfcde865818",
		},
		{theme.AppearanceDark, theme.PresetMidnightSlate}: {
			"fa8e5ea76b27cbadffbdf475053ccf32aefdd6ba1f03be66b1ed079364d39219",
			"0288332293370973c8a885369cf176f3b771f822b2779b1e1d9a74c64738a745",
		},
		{theme.AppearanceBlack, theme.PresetMoon}: {
			"aef39c6f0876d162a59e4614e5ca7072f55d0b54f47ebe10ab2335e73be1c8d3",
			"fb37c8a315e1d649bcd7ed5c00e3e3a22c534d0c11db35569e55cbab2d61d902",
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
