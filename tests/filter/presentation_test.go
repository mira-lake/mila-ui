package filter_test

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionsStayBesideFirstConditionRow(t *testing.T) {
	var state filter.State
	values := []filter.Condition{
		{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "unread", Field: "unread", Operator: "eq", Values: []string{"true"}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(694).Children(func() {
			filter.Editor(c, &state, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { values = next }})
		})
	}, 740, 700)
	tt.SetLocale("en")
	check := func() {
		t.Helper()
		first := access(t, tt, ui.RoleButton, "Remove Run status: Running").Bounds
		add := access(t, tt, ui.RoleButton, "Add filter").Bounds
		if delta := math.Abs(float64(first.Y + first.H/2 - add.Y - add.H/2)); delta > 2 {
			t.Fatalf("actions left first row: first %+v, add %+v", first, add)
		}
	}
	check()
	values = append(values,
		filter.Condition{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}},
		filter.Condition{ID: "model", Field: "model", Operator: "eq", Values: []string{"model-a"}},
	)
	tt.Frame()
	tt.Advance(time.Second)
	first := access(t, tt, ui.RoleButton, "Remove Run status: Running").Bounds
	last := access(t, tt, ui.RoleButton, "Remove Model / program: Nova").Bounds
	if last.Y < first.Y+first.H {
		t.Fatal("fixture did not wrap conditions")
	}
	check()
	values = values[:2]
	tt.Frame()
	tt.Advance(time.Second)
	check()
}

func TestFilterRespondsToParentLayoutWidth(t *testing.T) {
	var state filter.State
	width, scale := float32(480), float32(1)
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(width).Scale(scale, scale).Children(func() {
			filter.Editor(c, &state, nil, fields(), filter.Options{
				Labels: filter.Labels{Add: "Add condition", Empty: "No conditions"},
			})
		})
	}, 900, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	check := func(stacked bool) {
		t.Helper()
		empty := access(t, tt, ui.RoleText, "No conditions").Bounds
		add := access(t, tt, ui.RoleButton, "Add condition").Bounds
		if got := add.Y >= empty.Y+empty.H; got != stacked {
			t.Errorf("width %v at scale %v: stacked = %t, want %t (empty %+v, add %+v)", width, scale, got, stacked, empty, add)
		}
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("settled filter requested another frame at width %v and scale %v", width, scale)
		}
	}
	check(true)
	width = 560
	tt.Frame()
	check(false)
	scale = .75
	tt.Frame()
	check(false)
	width = 480
	tt.Frame()
	check(true)
}

func TestUnavailableValuePresentationPreservesHostCondition(t *testing.T) {
	for _, test := range []struct{ locale, unavailable string }{
		{"en", "Value unavailable"},
		{"zh-Hans", "值已不可用"},
	} {
		t.Run(test.locale, func(t *testing.T) {
			var state filter.State
			fs := fields()
			values := []filter.Condition{{ID: "kept", Field: "project", Operator: "eq", Values: []string{"p1"}}}
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				filter.Editor(c, &state, values, fs, filter.Options{
					Labels:   filter.Labels{Add: "Add filter", Remove: "Remove item"},
					OnChange: func(next []filter.Condition) { values = next; changes++ },
				})
			}, 680, 650)
			tt.SetLocale(test.locale)
			fs[0].Options = fs[0].Options[1:]
			tt.Frame()
			access(t, tt, ui.RoleText, "Project · "+test.unavailable)
			remove := access(t, tt, ui.RoleButton, "Remove item Project: "+test.unavailable)
			if !strings.Contains(remove.Description, "p1") {
				t.Fatal("unavailable ID lost from accessible diagnostics")
			}
			if changes != 0 || values[0].ID != "kept" || values[0].Values[0] != "p1" || len(filter.Validate(fs, values)) != 1 {
				t.Fatal("presentation change mutated or accepted an invalid condition")
			}
			pick(t, tt, "Project", "Atlas")
			if changes != 1 || values[0].ID != "kept" || values[0].Values[0] != "p2" || len(filter.Validate(fs, values)) != 0 {
				t.Fatal("explicit repair did not preserve the condition's identity")
			}
		})
	}
}

func TestInvalidConditionIDDiagnosticsAreLocalized(t *testing.T) {
	for _, locale := range []struct{ tag, message string }{
		{"en", "Condition ID is missing or duplicated"},
		{"zh-Hans", "条件标识缺失或重复"},
	} {
		for _, id := range []string{"shared", ""} {
			t.Run(locale.tag+"/"+id, func(t *testing.T) {
				var state filter.State
				values := []filter.Condition{
					{ID: "shared", Field: "project", Operator: "eq", Values: []string{"p1"}},
					{ID: id, Field: "status", Operator: "in", Values: []string{"running"}},
				}
				changes := 0
				tt := ui.NewTester(func(c *ui.Context) {
					filter.Editor(c, &state, values, fields(), filter.Options{
						Labels:   filter.Labels{Remove: "Remove"},
						OnChange: func(next []filter.Condition) { values = next; changes++ },
					})
				}, 760, 600)
				tt.SetLocale(locale.tag)
				remove := access(t, tt, ui.RoleButton, "Remove Run status: Running")
				if !strings.HasPrefix(remove.Description, locale.message+": ") && !strings.Contains(remove.Description, "\n"+locale.message+": ") {
					t.Fatalf("diagnostic = %q; want localized %q", remove.Description, locale.message)
				}
				if changes != 0 || values[1].ID != id || len(filter.Validate(fields(), values)) != 1 {
					t.Fatal("rendering diagnostics changed or accepted invalid caller data")
				}
			})
		}
	}
}

func TestDateDiagnosticsAreLocalized(t *testing.T) {
	const validationMessage = "Use YYYY-MM-DD"
	fs := []filter.Field{{
		ID: "due", Label: "Due date", Kind: filter.Date,
		Operators: []filter.Operator{{ID: "is"}},
	}}
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{name: "civil-date", text: "2024-02-29", valid: true},
		{name: "malformed", text: "bad-date"},
		{name: "impossible", text: "2026-02-29"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := []filter.Condition{{ID: "c1", Field: "due", Operator: "is", Text: tc.text}}
			var want []filter.Problem
			english, chinese := "", ""
			if !tc.valid {
				want = []filter.Problem{{Index: 0, Message: validationMessage}}
				english, chinese = "Use YYYY-MM-DD", "请输入 YYYY-MM-DD 日期"
			}
			got := filter.Validate(fs, values)
			if !slices.Equal(got, want) {
				t.Fatalf("Validate = %+v, want %+v", got, want)
			}
			t.Logf("Validate = %+v", got)
			checkDiagnostic(t, fs, values, "Due date", tc.text, english, chinese)
		})
	}
}

func TestDuplicateFieldDiagnosticTakesPrecedence(t *testing.T) {
	fs := fields()
	values := []filter.Condition{
		{ID: "shared", Field: "project", Operator: "eq", Values: []string{"p1"}},
		{ID: "shared", Field: "project", Operator: "gone", Values: []string{"p3"}},
	}
	const english = "Multiple conditions for one field"
	want := []filter.Problem{{Index: 1, Message: english}}
	if got := filter.Validate(fs, values); !slices.Equal(got, want) {
		t.Fatalf("Validate = %+v, want %+v", got, want)
	}
	checkDiagnostic(t, fs, values, "Project", "中文项目", english, "同一字段存在多个条件")
}

func checkDiagnostic(t *testing.T, fs []filter.Field, values []filter.Condition, label, summary, english, chinese string) {
	t.Helper()
	var state filter.State
	tt := ui.NewTester(func(c *ui.Context) {
		filter.Editor(c, &state, values, fs, filter.Options{
			Labels:   filter.Labels{Remove: "Remove"},
			OnChange: func([]filter.Condition) { t.Fatal("rendering emitted a condition change") },
		})
	}, 760, 600)
	for _, locale := range []struct{ tag, message string }{{"en", english}, {"zh-Hans", chinese}} {
		tt.SetLocale(locale.tag)
		tt.Frame()
		name := "Remove " + label + ": " + summary
		want := label + " · " + summary
		if locale.message != "" {
			want = locale.message + ": " + want
		}
		remove := access(t, tt, ui.RoleButton, name)
		got := strings.TrimPrefix(remove.Description, name+"\n")
		if got != want {
			t.Fatalf("%s description = %q, want %q", locale.tag, got, want)
		}
		t.Logf("%s description = %q", locale.tag, got)
	}
}

func TestFilterControlAndValidationColors(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := a.Tokens()
			var state filter.State
			values := []filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"missing"}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					filter.Editor(c, &state, values, fields(), filter.Options{
						Labels:   filter.Labels{Add: "Add filter", Remove: "Remove item", All: "Conditions"},
						OnChange: func(next []filter.Condition) { values = next },
					})
				})
			}, 680, 320)
			tt.SetLocale("en")
			bar := access(t, tt, ui.RoleGroup, "Conditions").Bounds
			add := access(t, tt, ui.RoleButton, "Add filter").Bounds
			img := tt.Image()
			pixel := func(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
			if got := img.RGBAAt(int(add.X+add.W/2), int(add.Y)); got != pixel(tok.Border.Control) {
				t.Errorf("add control border = %v, want %v", got, pixel(tok.Border.Control))
			}
			// The first chip starts at the bar's padding and retains its
			// validation face away from the label, icon and remove button.
			want := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
			got := img.RGBAAt(int(bar.X+45), int(bar.Y+11))
			// The software rasterizer can round source-over blending by one byte.
			dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
			if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
				t.Errorf("invalid chip face = %v, want %v", got, pixel(want))
			}
			click(t, tt, ui.RoleButton, "Remove item Project: Value unavailable")
			if len(values) != 0 {
				t.Fatal("removing the invalid condition did not update the host")
			}
		})
	}
}

func TestDefaultFilterLabelsFollowLocale(t *testing.T) {
	var state filter.State
	tt := ui.NewTester(func(c *ui.Context) { filter.Editor(c, &state, nil, fields(), filter.Options{}) }, 640, 160)
	for _, v := range []struct{ locale, group, add string }{{"en", "Active filters", "Add filter"}, {"zh-Hans", "当前筛选", "添加筛选"}} {
		tt.SetLocale(v.locale)
		access(t, tt, ui.RoleGroup, v.group)
		access(t, tt, ui.RoleButton, v.add)
	}
}

func TestCascadingSubmenuAlignment(t *testing.T) {
	var state filter.State
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Row(c).Fill().Padding(24).Children(func() {
			ui.Column(c).Width(320).Children(func() {
				filter.Editor(c, &state, nil, fields(), filter.Options{
					MenuStyle:    filter.CascadingMenu,
					ReduceMotion: true,
				})
			})
		})
	}, 900, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	click(t, tt, ui.RoleMenuButton, "Add filter")
	parentMenu := access(t, tt, ui.RoleMenu, "Add filter").Bounds
	projectItem := access(t, tt, ui.RoleMenuItem, "Project").Bounds
	tt.Move(projectItem.X+projectItem.W/2, projectItem.Y+projectItem.H/2)
	tt.Advance(time.Second)
	subMenu := access(t, tt, ui.RoleMenu, "Project").Bounds
	firstChoice := access(t, tt, ui.RoleMenuItemRadio, "Atlas").Bounds

	// The submenu shifts up by (filterPopoverPad + BorderWidthBase) so its first
	// option row aligns flush with the parent field row.
	if delta := math.Abs(float64(firstChoice.Y - projectItem.Y)); delta > 1 {
		t.Fatalf("first submenu option Y=%v does not align with parent item Y=%v (delta=%v)", firstChoice.Y, projectItem.Y, delta)
	}
	// The horizontal separation between the parent menu card and child menu card
	// equals theme.SpaceMicro (4 DIP).
	gap := subMenu.X - (parentMenu.X + parentMenu.W)
	if math.Abs(float64(gap-theme.SpaceMicro)) > 1 {
		t.Fatalf("submenu horizontal gap=%v, want %v (parent=%+v, child=%+v)", gap, theme.SpaceMicro, parentMenu, subMenu)
	}
}
