//go:build !js

package galleryfont_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func fontPixels(family, text string, weight int) []byte {
	tt := ui.NewTester(func() {
		th := ui.LightTheme()
		th.Font = family
		ui.Current().SetTheme(th)
		ui.Text(text).Style(style.FontSize(24), style.FontWeight(style.Weight(weight)))
	}, 500, 60)
	defer tt.Close()
	tt.Frame()
	return append([]byte(nil), tt.Image().Pix...)
}

func TestNativeTypefaceRegistrationAndFallback(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	if err := galleryfont.Register(); err != nil {
		t.Fatal("repeat registration:", err)
	}
	found := map[string]bool{}
	for _, f := range ui.FontFamilies() {
		if f.Registered {
			found[f.Name] = true
		}
	}
	for _, family := range []string{"Mila UI Geist", "Mila UI Noto Sans SC"} {
		if !found[family] {
			t.Fatalf("font was not app-registered: %s", family)
		}
	}
	for _, weight := range []int{400, 500, 600, 700} {
		for _, sample := range []struct{ text, family string }{
			{"Primary Il1 O0 4.2% 0123456789", "Mila UI Geist"},
			{"主额度剩余，。！？（）", "Mila UI Noto Sans SC"},
		} {
			actual := fontPixels(galleryfont.Family, sample.text, weight)
			if !bytes.Equal(actual, fontPixels(sample.family, sample.text, weight)) {
				t.Fatalf("%s / %d fallback mismatch", sample.family, weight)
			}
		}
	}
	for _, sample := range []struct{ family, text string }{{"Mila UI Geist", "Primary 4.2%"}, {"Mila UI Noto Sans SC", "主额度剩余"}} {
		if bytes.Equal(fontPixels(sample.family, sample.text, 400), fontPixels(sample.family, sample.text, 500)) {
			t.Fatalf("%s lost medium weight", sample.family)
		}
	}
	if bytes.Equal(fontPixels(galleryfont.Family, "Primary 4.2%", 400), fontPixels("system-ui", "Primary 4.2%", 400)) {
		t.Fatal("candidate resolved to the system font")
	}
}
