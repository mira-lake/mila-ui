package textarea

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledProbeReverseSampleCancelsInFlightPost(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	native := ui.NewSignal(light.Native)
	disabled := ui.NewSignal(false)
	value := ui.NewSignal("")
	var reverse, sampled bool
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		c := ui.Current()
		ui.Themed(native).Disabled(disabled).Draw(func(p *ui.Painter, _ ui.Rect) {
			if reverse && p.Disabled() {
				reverse, sampled = false, true
				// Revert the inherited state before the editor delivers its
				// queued sample from this same paint.
				c.Post(func() {
					native.Set(light.Native)
					disabled.Set(false)
				})
			}
		}).Children(func() {
			TextArea(value, Options{Label: prop.Str("Draft")})
		})
	}, 320, 160)
	defer tt.Close()

	box, ok := tt.Find("Draft")
	if !ok {
		t.Fatal("missing editor")
	}
	x, y := int(box.X+box.W-16), int(box.Y+box.H-16)
	before := tt.Image().RGBAAt(x, y)
	reverse = true
	native.Set(dark.Native)
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if !sampled || disabled.Peek() || native.Peek() != light.Native {
		t.Fatal("the disabled paint did not run the reversal")
	}
	if got := tt.Image().RGBAAt(x, y); got != before || tt.FrameRequested() {
		t.Fatalf("editor after reversal = %v, want %v, pending frame = %t", got, before, tt.FrameRequested())
	}
	if err := tt.Focus("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ready")
	if got := value.Peek(); got != "ready" {
		t.Fatalf("editor after reversal accepted %q", got)
	}
}
