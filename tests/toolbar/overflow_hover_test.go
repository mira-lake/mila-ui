package toolbar_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarOverflowHoverNavigation(t *testing.T) {
	st := toolbar.NewState()
	var calls []string
	checked := ui.NewSignal(false)
	items := []toolbar.Item{
		{ID: "format", Label: "Format", OnClick: func() { calls = append(calls, "format") }},
		{ID: "sync", Label: "Sync", Checked: checked, KeepOpen: true},
		{ID: "target", Label: "Target", Children: []menu.MenuGroup{{Items: []menu.Entry{
			{ID: "staging", Label: "Staging"},
			{ID: "prod", Label: "Production"},
		}}}},
		{ID: "later", Label: "Later"},
		{ID: "locked", Label: "Locked", Disabled: true},
	}
	h := testkit.New(t, func() {
		toolbar.Toolbar(st, []toolbar.Group{{Items: items}}, toolbar.Options{
			Width: 36, MoreLabel: prop.Str("More"),
			OnAction: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(600, 360), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	row := func(name string) ui.Rect {
		t.Helper()
		return mustAccess(t, tt, ui.RoleMenuItem, name).Bounds
	}
	format := row("Format").Center()
	format.X = row("Format").X + 5
	rest := tt.Image().RGBAAt(int(format.X), int(format.Y))
	tt.MoveTo(format)
	if !tt.Focused("Format") || tt.Image().RGBAAt(int(format.X), int(format.Y)) == rest {
		t.Fatal("hovering a leaf did not focus and highlight it")
	}
	sync := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Sync").Bounds.Center()
	tt.MoveTo(sync)
	if !tt.Focused("Sync") || tt.Image().RGBAAt(int(format.X), int(format.Y)) != rest {
		t.Fatal("highlight did not follow the pointer to the check item")
	}
	target := row("Target")
	tt.MoveTo(target.Center())
	if !tt.Focused("Target") || !mustAccess(t, tt, ui.RoleMenuItem, "Target").Expanded {
		t.Fatal("hovering Target did not open its submenu")
	}
	prod := row("Production").Center()
	// Cross the next row inside the triangle leading to the submenu.
	crossing := ui.Point{X: target.X + target.W - 5, Y: target.Y + target.H + 4}
	tt.MoveTo(crossing)
	if !tt.Focused("Target") || !tt.HasText("Production") {
		t.Fatal("diagonal movement closed the submenu before the pointer could reach it")
	}
	tt.MoveTo(prod)
	tt.Advance(time.Second)
	if !tt.Focused("Production") || checked.Peek() || len(calls) != 0 {
		t.Fatalf("submenu hover: focused=%v checked=%v calls=%v", tt.Focused("Production"), checked.Peek(), calls)
	}
	tt.Key(0, ui.KeyEscape)
	if !st.IsMoreOpen() || tt.HasText("Production") || !tt.Focused("Target") {
		t.Fatal("Escape did not return to the parent row")
	}
	tt.MoveTo(row("Locked").Center())
	if tt.Focused("Locked") {
		t.Fatal("hover focused a disabled command")
	}
	tt.Key(0, ui.KeyEscape)
	if st.IsMoreOpen() || !tt.Focused("More") {
		t.Fatal("Escape did not return to More")
	}
	mustClick(t, tt, "More")
	tt.MoveTo(target.Center())
	tt.MoveTo(row("Staging").Center())
	tt.ClickAt(prod)
	if st.IsMoreOpen() || !slices.Equal(calls, []string{"prod"}) {
		t.Fatalf("submenu click: open=%v calls=%v", st.IsMoreOpen(), calls)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if st.IsMoreOpen() || !slices.Equal(calls, []string{"prod", "prod"}) {
		t.Fatalf("keyboard selection: open=%v calls=%v", st.IsMoreOpen(), calls)
	}
}

func TestToolbarOverflowDragOffAndCancel(t *testing.T) {
	st := toolbar.NewState()
	checked := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "sync", Label: "Sync", Checked: checked, KeepOpen: true},
			{ID: "later", Label: "Later"},
		}}}, toolbar.Options{
			Width: 36, MoreLabel: prop.Str("More"),
			OnAction: func(string) { calls++ },
		})
	}, testkit.WithSize(460, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	r := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Sync").Bounds
	pt := r.Center()
	away := mustAccess(t, tt, ui.RoleMenuItem, "Later").Bounds.Center()
	x, y := int(r.X+5), int(pt.Y)
	rest := tt.Image().RGBAAt(x, y)
	tt.MoveTo(pt)
	hover := tt.Image().RGBAAt(x, y)
	for _, cancel := range []bool{false, true} {
		tt.Press(pt, 0)
		if got := tt.Image().RGBAAt(x, y); got == hover {
			t.Fatal("press did not change the row face")
		}
		tt.MoveTo(away)
		if cancel {
			tt.CancelPress()
		} else {
			tt.Release(away)
		}
		if got := tt.Image().RGBAAt(x, y); got != rest {
			t.Fatalf("cancel=%v left pressed row %v, want %v", cancel, got, rest)
		}
		tt.MoveTo(pt)
		if got := tt.Image().RGBAAt(x, y); got != hover || !tt.Focused("Sync") {
			t.Fatalf("cancel=%v reentry face %v, want %v", cancel, got, hover)
		}
		if checked.Peek() || calls != 0 || !st.IsMoreOpen() {
			t.Fatalf("cancel=%v chose an action or closed the menu", cancel)
		}
	}
	tt.ClickAt(pt)
	if !checked.Peek() || calls != 1 || !st.IsMoreOpen() {
		t.Fatalf("fresh press: checked=%v calls=%d open=%v", checked.Peek(), calls, st.IsMoreOpen())
	}
}

func TestToolbarOverflowPressReplacement(t *testing.T) {
	for _, tc := range []struct {
		name         string
		first        string
		other        string
		button       int
		primaryFirst bool
	}{
		{"same secondary", "Auto", "Auto", 1, false},
		{"same middle", "Auto", "Auto", 2, true},
		{"other secondary", "Auto", "Later", 1, true},
		{"other middle", "Auto", "Later", 2, false},
		{"branch", "Auto", "Branch", 2, true},
		{"command to switch", "Later", "Auto", 1, true},
		{"submenu to command", "Branch", "Later", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := toolbar.NewState()
			checked := ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{
					{ID: "auto", Label: "Auto", Checked: checked, Switch: true, KeepOpen: true},
					{ID: "later", Label: "Later"},
					{ID: "branch", Label: "Branch", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "child", Label: "Child"}}}}},
				}}}, toolbar.Options{
					Width: 36, MoreLabel: prop.Str("More"),
					OnAction: func(string) { calls++ },
				})
			}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
			tt := h.Tester
			mustClick(t, tt, "More")
			row := func(name string) ui.Rect {
				t.Helper()
				if name == "Auto" {
					return mustAccess(t, tt, ui.RoleMenuItemCheckBox, name).Bounds
				}
				return mustAccess(t, tt, ui.RoleMenuItem, name).Bounds
			}
			r := row(tc.first)
			face := func() []byte {
				img := tt.Image()
				var pixels []byte
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					pixels = append(pixels, img.Pix[img.PixOffset(int(r.X), y):img.PixOffset(int(r.X+r.W), y)]...)
				}
				return pixels
			}
			p := r.Center()
			q := row(tc.other).Center()
			tt.MoveTo(p)
			normal := face()
			tt.Press(p, 0)
			if slices.Equal(face(), normal) {
				t.Fatal("press did not update the row")
			}
			tt.PressButton(q, tc.button, 1)
			away := ui.Point{X: 475, Y: 290}
			tt.MoveTo(away)
			if tc.primaryFirst {
				tt.Release(away)
				tt.ReleaseButton(away, tc.button)
			} else {
				tt.ReleaseButton(away, tc.button)
				tt.Release(away)
			}
			tt.MoveTo(p)
			tt.Advance(time.Second)
			if !tt.Focused(tc.first) || !slices.Equal(face(), normal) {
				t.Error("a second press left the original row pressed")
			}
			if !st.IsMoreOpen() || checked.Peek() || calls != 0 {
				t.Fatal("an interrupted press activated an item")
			}
			tt.ClickAt(row("Auto").Center())
			if !st.IsMoreOpen() || !checked.Peek() || calls != 1 {
				t.Fatal("a subsequent click did not toggle exactly once")
			}
		})
	}
}

func TestOverflowRowHintContrast(t *testing.T) {
	for _, tc := range testkit.DarkMenuAppearances() {
		t.Run(tc.Name, func(t *testing.T) {
			st := toolbar.NewState()
			item := toolbar.Item{ID: "format", Label: "Format", Variant: toolbar.VariantFilter, Badge: &badge.Item{Text: "8888"}, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+M"}}
			h := testkit.New(t, func() {
				toolbar.Toolbar(st, []toolbar.Group{{Items: []toolbar.Item{item}}}, toolbar.Options{
					Width: 36, MoreLabel: prop.Str("More"), OnAction: func(string) {},
				})
			}, testkit.WithSize(600, 360), testkit.WithAppearanceOptions(tc.Opts), testkit.WithReduceMotion(true))
			mustClick(t, h.Tester, "More")
			row := mustAccess(t, h.Tester, ui.RoleMenuItem, "Format 8888").Bounds
			h.MoveTo(row.Center())
			for _, pressed := range []bool{false, true} {
				if pressed {
					h.Press(row.Center(), 0)
				}
				bg := h.Image().RGBAAt(int(row.X+6), int(row.Center().Y))
				if want := h.Tokens().Peek().MenuRowSurface(false, true, pressed); !testkit.ColorNear(bg, want) {
					t.Errorf("pressed=%v: got %v, want %v", pressed, bg, want)
				}
				h.AssertTextContrast("8888", bg, theme.ContrastNormalText)
				h.AssertTextContrast("Ctrl+M", bg, theme.ContrastNormalText)
			}
			h.CancelPress()
		})
	}
}
