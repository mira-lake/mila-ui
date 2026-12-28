package notificationcenter_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBellButtonStandaloneToggleAndRollingNumericCount(t *testing.T) {
	count := ui.NewSignal(0)
	active := ui.NewSignal(false)
	clicks := 0
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Row().Style(st.Padding(16)).Children(func() {
			notificationcenter.BellButton(count.Get, notificationcenter.BellButtonOptions{
				Active:  active.Get,
				Label:   prop.Str("待关注"),
				Tooltip: prop.Str("待关注会话"),
				Size:    button.Small,
				Variant: button.Quiet,
				OnClick: func() {
					clicks++
					active.Set(!active.Peek())
				},
			}).Disabled(disabled)
		})
	}, 240, 120)

	btn, ok := tt.AccessByRole(ui.RoleButton, "待关注")
	if !ok {
		t.Fatal("missing standalone BellButton trigger")
	}
	if btn.Bounds.W != theme.ControlHeightSmall || btn.Bounds.H != theme.ControlHeightSmall {
		t.Fatalf("compact BellButton bounds = %.0fx%.0f, want 28x28", btn.Bounds.W, btn.Bounds.H)
	}
	if btn.Checked {
		t.Fatal("inactive BellButton should not report active Checked state")
	}

	// Increasing count from 0 -> 3 rings the vector bell and reveals the numeric badge.
	btnRect := ui.Rect{X: float32(int(btn.Bounds.X)), Y: float32(int(btn.Bounds.Y)), W: float32(int(btn.Bounds.X+btn.Bounds.W) - int(btn.Bounds.X)), H: float32(int(btn.Bounds.Y+btn.Bounds.H) - int(btn.Bounds.Y))}
	beforePixels := testkit.CropRGBA(tt.Image(), btnRect).Pix
	count.Set(3)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	midPixels := testkit.CropRGBA(tt.Image(), btnRect).Pix
	if bytes.Equal(beforePixels, midPixels) {
		t.Fatal("increasing BellButton count did not animate bell or badge")
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("3") {
		t.Fatal("BellButton did not render numeric badge text for Count=3")
	}

	// Positive-to-positive change (3 -> 4) rolls digits through an animated mid-frame distinct from both endpoints.
	rollRect := ui.Rect{
		X: float32(int(btn.Bounds.X) - 2),
		Y: float32(int(btn.Bounds.Y) - 6),
		W: float32(int(btn.Bounds.X+btn.Bounds.W) + 8 - (int(btn.Bounds.X) - 2)),
		H: float32(int(btn.Bounds.Y+btn.Bounds.H) - (int(btn.Bounds.Y) - 6)),
	}
	settled3 := testkit.CropRGBA(tt.Image(), rollRect).Pix
	count.Set(4)
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	midRoll := testkit.CropRGBA(tt.Image(), rollRect).Pix
	tt.Advance(500 * time.Millisecond)
	settled4 := testkit.CropRGBA(tt.Image(), rollRect).Pix
	if !tt.HasText("4") {
		t.Fatal("BellButton did not render numeric badge text for Count=4")
	}
	if bytes.Equal(midRoll, settled3) || bytes.Equal(midRoll, settled4) {
		t.Fatal("positive-to-positive Count=3->4 update did not animate rolling badge mid-frame")
	}

	// Clicking invokes OnClick and sets Selected without opening any notification inbox popup.
	if err := tt.Click("待关注"); err != nil {
		t.Fatalf("click BellButton: %v", err)
	}
	if clicks != 1 || !active.Peek() {
		t.Fatalf("clicks=%d active=%v, want 1/true", clicks, active.Peek())
	}
	tt.Advance(300 * time.Millisecond)
	btn, ok = tt.AccessByRole(ui.RoleButton, "待关注")
	if !ok || !btn.Checked {
		t.Fatalf("active BellButton should report active Checked state, got %+v", btn)
	}
	if _, popup := tt.AccessByRole(ui.RolePopup, "通知"); popup {
		t.Fatal("standalone BellButton must not open a notification center popup")
	}
	// Badge stays visible while active so live count decreases remain observable.
	count.Set(1)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("1") {
		t.Fatal("BellButton did not update rolling count to 1 while active")
	}

	// Dropping count to 0 hides the badge cleanly after exit animation.
	count.Set(0)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("1") {
		t.Fatal("BellButton retained stale count text after dropping to 0")
	}

	// Disabled blocks activation cleanly.
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("待关注")
	if clicks != 1 {
		t.Fatalf("disabled BellButton fired OnClick (%d)", clicks)
	}
}

func TestBellButtonSizesAndAppearances(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, active := range []bool{false, true} {
			tt := tester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				ui.Row().Style(st.Padding(20)).Style(st.Gap(16)).Children(func() {
					notificationcenter.BellButton(5, notificationcenter.BellButtonOptions{
						Active: prop.Flag(active),
						Label:  prop.Str("Default bell"),
					})
					notificationcenter.BellButton(12, notificationcenter.BellButtonOptions{
						Active:  prop.Flag(active),
						Label:   prop.Str("Compact bell"),
						Size:    button.Small,
						Variant: button.Quiet,
					})
				})
			}, 320, 120, true)

			def, ok := tt.AccessByRole(ui.RoleButton, "Default bell")
			if !ok || def.Bounds.W != 40 || def.Bounds.H != 40 {
				t.Fatalf("mode=%v default BellButton bounds=%+v, want 40x40", mode, def.Bounds)
			}
			cmp, ok := tt.AccessByRole(ui.RoleButton, "Compact bell")
			if !ok || cmp.Bounds.W != theme.ControlHeightSmall || cmp.Bounds.H != theme.ControlHeightSmall {
				t.Fatalf("mode=%v compact BellButton bounds=%+v, want 28x28", mode, cmp.Bounds)
			}
		}
	}
}

func TestBellButtonPrimaryAndDangerVariantsPreserveSemanticInkAndBorder(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		var tok theme.Tokens
		tt := tester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			tok = (*theme.TokensOf().Peek())
			ui.Row().Style(st.Padding(20)).Style(st.Gap(16)).Style(st.Background(tok.Surface.Canvas)).Children(func() {
				notificationcenter.BellButton(0, notificationcenter.BellButtonOptions{
					Label:   prop.Str("Primary bell"),
					Variant: button.Primary,
					Size:    button.Small,
				})
				notificationcenter.BellButton(0, notificationcenter.BellButtonOptions{
					Label:   prop.Str("Danger bell"),
					Variant: button.Danger,
					Size:    button.Small,
				})
			})
		}, 240, 120, true)

		img := tt.Image()
		// Primary BellButton retains its Primary fill and paints bright OnPrimary icon ink rather than OnSecondary.
		primaryNode, ok := tt.AccessByRole(ui.RoleButton, "Primary bell")
		if !ok {
			t.Fatalf("mode=%v missing Primary bell", mode)
		}
		pb := primaryNode.Bounds
		// Check top-center border pixel stays Primary (not overwritten by tok.Border.Control).
		borderPix := img.RGBAAt(int(pb.X+pb.W/2), int(pb.Y))
		if borderPix.R == tok.Border.Control.R && borderPix.G == tok.Border.Control.G && borderPix.B == tok.Border.Control.B &&
			(tok.Action.Primary.R != tok.Border.Control.R || tok.Action.Primary.G != tok.Border.Control.G || tok.Action.Primary.B != tok.Border.Control.B) {
			t.Fatalf("mode=%v Primary bell border was overwritten with tok.Border.Control: got=%+v", mode, borderPix)
		}
		// Verify icon strokes inside Primary bell contain pixels close to tok.Action.OnPrimary.
		foundOnPrimary := false
		for y := int(pb.Y + 4); y < int(pb.Y+pb.H-4); y++ {
			for x := int(pb.X + 4); x < int(pb.X+pb.W-4); x++ {
				p := img.RGBAAt(x, y)
				dr := int(p.R) - int(tok.Action.OnPrimary.R)
				dg := int(p.G) - int(tok.Action.OnPrimary.G)
				db := int(p.B) - int(tok.Action.OnPrimary.B)
				if dr*dr+dg*dg+db*db < 900 {
					foundOnPrimary = true
					break
				}
			}
			if foundOnPrimary {
				break
			}
		}
		if !foundOnPrimary {
			t.Fatalf("mode=%v Primary bell icon did not render with OnPrimary ink (%+v)", mode, tok.Action.OnPrimary)
		}

		// Danger IconOnly BellButton stays borderless at rest (never overwritten by tok.Border.Control)
		// and renders DangerText icon ink.
		dangerNode, ok := tt.AccessByRole(ui.RoleButton, "Danger bell")
		if !ok {
			t.Fatalf("mode=%v missing Danger bell", mode)
		}
		db := dangerNode.Bounds
		dangerEdge := img.RGBAAt(int(db.X+db.W/2), int(db.Y))
		if dangerEdge.R != tok.Surface.Canvas.R || dangerEdge.G != tok.Surface.Canvas.G || dangerEdge.B != tok.Surface.Canvas.B {
			t.Fatalf("mode=%v resting Danger bell drew unexpected border pixel %+v (canvas %+v)", mode, dangerEdge, tok.Surface.Canvas)
		}
		foundDangerInk := false
		for y := int(db.Y + 4); y < int(db.Y+db.H-4); y++ {
			for x := int(db.X + 4); x < int(db.X+db.W-4); x++ {
				p := img.RGBAAt(x, y)
				dr := int(p.R) - int(tok.Action.DangerText.R)
				dg := int(p.G) - int(tok.Action.DangerText.G)
				dbDiff := int(p.B) - int(tok.Action.DangerText.B)
				if dr*dr+dg*dg+dbDiff*dbDiff < 1600 {
					foundDangerInk = true
					break
				}
			}
			if foundDangerInk {
				break
			}
		}
		if !foundDangerInk {
			t.Fatalf("mode=%v Danger bell icon did not render with DangerText ink (%+v)", mode, tok.Action.DangerText)
		}
	}
}

func TestBellButtonDefaultAccessibilityReportsLiveCount(t *testing.T) {
	count := ui.NewSignal(0)
	reads := 0
	tt := tester(t, func() {
		ui.Row().Style(st.Padding(16)).Children(func() {
			notificationcenter.BellButton(func() int {
				reads++
				return count.Get()
			}, notificationcenter.BellButtonOptions{
				OnClick: func() {},
			})
		})
	}, 240, 120, true)
	tt.SetLocale("en")

	btn, ok := tt.AccessByRole(ui.RoleButton, "Notifications")
	if !ok {
		t.Fatal("missing default BellButton")
	}
	if btn.Description != "" {
		t.Fatalf("zero-count BellButton description = %q, want empty", btn.Description)
	}

	reads = 0
	count.Set(3)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	btn, ok = tt.AccessByRole(ui.RoleButton, "Notifications")
	if !ok || !strings.Contains(btn.Description, "3") {
		t.Fatalf("count=3 BellButton description = %q, want count 3", btn.Description)
	}
	if reads > 2 {
		t.Fatalf("host count reader sampled %d times for a single update, want <= 2", reads)
	}

	count.Set(4)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	btn, ok = tt.AccessByRole(ui.RoleButton, "Notifications")
	if !ok || !strings.Contains(btn.Description, "4") {
		t.Fatalf("count=4 BellButton description = %q, want count 4", btn.Description)
	}

	count.Set(0)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	btn, ok = tt.AccessByRole(ui.RoleButton, "Notifications")
	if !ok || btn.Description != "" {
		t.Fatalf("count=0 BellButton description = %q, want empty", btn.Description)
	}

	// Host explicit label/tooltip and Center must not get duplicate default count description.
	var stCenter notificationcenter.State
	if err := stCenter.SetItems([]notificationcenter.Item{{ID: "1", Title: "One"}}); err != nil {
		t.Fatal(err)
	}
	tt2 := tester(t, func() {
		ui.Row().Style(st.Padding(16)).Children(func() {
			notificationcenter.BellButton(5, notificationcenter.BellButtonOptions{
				Label: prop.Str("Custom bell"),
			})
			notificationcenter.Center(&stCenter, notificationcenter.Options{})
		})
	}, 320, 120, true)
	tt2.SetLocale("en")
	customBtn, ok := tt2.AccessByRole(ui.RoleButton, "Custom bell")
	if !ok || customBtn.Description != "" {
		t.Fatalf("custom-labeled BellButton description = %q, want empty", customBtn.Description)
	}
	centerBtn, ok := tt2.AccessByRole(ui.RoleButton, "Notifications, 1 Unread")
	if !ok || centerBtn.Description != "" {
		t.Fatalf("Center trigger description = %q, want empty (count already in Name)", centerBtn.Description)
	}
}
