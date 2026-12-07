package tabs_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClosableTabCloseButtonsExposedInAccessTreeAndSteadyEmptyHeight(t *testing.T) {
	for _, variant := range []tabs.Variant{tabs.TabsCard, tabs.TabsDeck} {
		t.Run(string(rune('0'+variant)), func(t *testing.T) {
			items := []tabs.TabItem{
				{ID: "a", Label: "Alpha", Closable: true},
				{ID: "b", Label: "Beta", Closable: true},
			}
			active := "a"
			var stripH ui.Handle
			var stripBounds ui.Rect

			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
				ui.Column(c).Fill().Padding(16).Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
					tabs.Tabs(c, &active, items, tabs.Options{
						Variant:      variant,
						ReduceMotion: true,
						OnClose: func(id string) {
							for i, it := range items {
								if it.ID == id {
									items = append(items[:i], items[i+1:]...)
									break
								}
							}
							if len(items) > 0 {
								active = items[0].ID
							} else {
								active = ""
							}
						},
					}).Bind(&stripH)
				})
				stripBounds = stripH.Bounds(c)
			}, 520, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			closeAlpha, ok := tt.AccessByRole(ui.RoleButton, "Close Alpha")
			if !ok || closeAlpha.Offscreen {
				t.Fatalf("close button for Alpha missing from access tree: ok=%v %+v", ok, closeAlpha)
			}
			tt.ClickAt(closeAlpha.Bounds.X+closeAlpha.Bounds.W/2, closeAlpha.Bounds.Y+closeAlpha.Bounds.H/2)
			tt.Frame()
			if len(items) != 1 || items[0].ID != "b" {
				t.Fatalf("clicking Close Alpha did not close Alpha: items=%+v", items)
			}

			closeBeta, ok := tt.AccessByRole(ui.RoleButton, "Close Beta")
			if !ok || closeBeta.Offscreen {
				t.Fatalf("close button for Beta missing from access tree: ok=%v %+v", ok, closeBeta)
			}
			tt.ClickAt(closeBeta.Bounds.X+closeBeta.Bounds.W/2, closeBeta.Bounds.Y+closeBeta.Bounds.H/2)
			tt.Frame()
			if len(items) != 0 {
				t.Fatalf("clicking Close Beta did not close Beta: items=%+v", items)
			}
			if stripBounds.H < 32 {
				t.Fatalf("closing last tab collapsed tab strip height to %.1f", stripBounds.H)
			}
		})
	}
}
