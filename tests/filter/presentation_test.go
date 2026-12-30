package filter_test

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionsStayBesideFirstConditionRow(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{
		{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "unread", Field: "unread", Operator: "eq", Values: []string{"true"}},
	}, nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(694)).Children(func() {
			filter.Editor(&state, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { values.Set(next) }})
		})
	}, testkit.WithSize(740, 700))
	h.SetLocale("en")
	check := func() {
		t.Helper()
		first := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running").Bounds
		add := access(t, h.Tester, ui.RoleButton, "Add filter").Bounds
		if delta := math.Abs(float64(first.Y + first.H/2 - add.Y - add.H/2)); delta > 2 {
			t.Fatalf("actions left first row: first %+v, add %+v", first, add)
		}
	}
	check()
	values.Set(append(slices.Clone(values.Peek()),
		filter.Condition{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}},
		filter.Condition{ID: "model", Field: "model", Operator: "eq", Values: []string{"model-a"}},
	))
	h.Frame()
	h.Advance(time.Second)
	first := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running").Bounds
	last := access(t, h.Tester, ui.RoleButton, "Remove Model / program: Nova").Bounds
	if last.Y < first.Y+first.H {
		t.Fatal("fixture did not wrap conditions")
	}
	check()
	values.Set(values.Peek()[:2])
	h.Frame()
	h.Advance(time.Second)
	check()
}

func TestFilterRespondsToParentLayoutWidth(t *testing.T) {
	var state filter.State
	width := ui.NewSignal[float32](480)
	scale := ui.NewSignal[float32](1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			sc := scale.Get()
			return s.Of(s.Width(width.Get()), s.Pose(s.Transform{ScaleX: sc, ScaleY: sc}))
		})).Children(func() {
			filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
				Labels: filter.Labels{Add: prop.Str("Add condition"), Empty: prop.Str("No conditions")},
			})
		})
	}, testkit.WithSize(900, 320), testkit.WithReduceMotion(true))
	check := func(stacked bool) {
		t.Helper()
		h.Frame()
		empty := access(t, h.Tester, ui.RoleText, "No conditions").Bounds
		add := access(t, h.Tester, ui.RoleButton, "Add condition").Bounds
		if got := add.Y >= empty.Y+empty.H; got != stacked {
			t.Errorf("width %v at scale %v: stacked = %t, want %t (empty %+v, add %+v)", width.Peek(), scale.Peek(), got, stacked, empty, add)
		}
		h.Advance(time.Second)
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("settled filter requested another frame at width %v and scale %v", width.Peek(), scale.Peek())
		}
	}
	check(true)
	width.Set(560)
	h.Frame()
	check(false)
	scale.Set(.75)
	h.Frame()
	check(false)
	width.Set(480)
	h.Frame()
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
			fsSig := ui.NewSignalFunc(fs, nil)
			values := ui.NewSignalFunc([]filter.Condition{{ID: "kept", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					Labels:   filter.Labels{Add: prop.Str("Add filter"), Remove: prop.Str("Remove item")},
					OnChange: func(next []filter.Condition) { values.Set(next); changes++ },
				})
			}, testkit.WithSize(680, 650))
			h.SetLocale(test.locale)
			fs[0].Options = fs[0].Options[1:]
			fsSig.Set(fs)
			h.Frame()
			access(t, h.Tester, ui.RoleButton, "Project · Atlas · "+test.unavailable)
			remove := access(t, h.Tester, ui.RoleButton, "Remove item Project: Atlas · "+test.unavailable)
			if strings.Contains(remove.Description, "p1") {
				t.Fatal("unavailable ID exposed in accessible diagnostics")
			}
			cur := values.Peek()
			if changes != 0 || cur[0].ID != "kept" || cur[0].Values[0] != "p1" || len(filter.Validate(fs, cur)) != 1 {
				t.Fatal("presentation change mutated or accepted an invalid condition")
			}
			pick(t, h.Tester, "Project", "Atlas")
			cur = values.Peek()
			if changes != 1 || cur[0].ID != "kept" || cur[0].Values[0] != "p2" || len(filter.Validate(fs, cur)) != 0 {
				t.Fatal("explicit repair did not preserve the condition's identity")
			}
		})
	}
}

func TestInvalidConditionIDDiagnosticsAreLocalized(t *testing.T) {
	for _, locale := range []struct{ tag, prefix, message string }{
		{"en", "Needs attention", "Condition ID is missing or duplicated"},
		{"zh-Hans", "需要处理", "条件标识缺失或重复"},
	} {
		for _, id := range []string{"shared", ""} {
			t.Run(locale.tag+"/"+id, func(t *testing.T) {
				var state filter.State
				values := ui.NewSignalFunc([]filter.Condition{
					{ID: "shared", Field: "project", Operator: "eq", Values: []string{"p1"}},
					{ID: id, Field: "status", Operator: "in", Values: []string{"running"}},
				}, nil)
				changes := 0
				h := testkit.New(t, func() {
					filter.Editor(&state, values, fields(), filter.Options{
						Labels:   filter.Labels{Remove: prop.Str("Remove")},
						OnChange: func(next []filter.Condition) { values.Set(next); changes++ },
					})
				}, testkit.WithSize(760, 600))
				h.SetLocale(locale.tag)
				remove := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
				wantPrefix := locale.prefix + " · " + locale.message + ": "
				if !strings.HasPrefix(remove.Description, wantPrefix) && !strings.Contains(remove.Description, "\n"+wantPrefix) {
					t.Fatalf("diagnostic = %q; want localized %q", remove.Description, wantPrefix)
				}
				cur := values.Peek()
				if changes != 0 || cur[1].ID != id || len(filter.Validate(fields(), cur)) != 1 {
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
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{
			Labels:   filter.Labels{Remove: prop.Str("Remove")},
			OnChange: func([]filter.Condition) { t.Fatal("rendering emitted a condition change") },
		})
	}, testkit.WithSize(760, 600))
	for _, locale := range []struct{ tag, prefix, message string }{
		{"en", "Needs attention", english},
		{"zh-Hans", "需要处理", chinese},
	} {
		h.SetLocale(locale.tag)
		h.Frame()
		name := "Remove " + label + ": " + summary
		want := label + " · " + summary
		if locale.message != "" {
			want = locale.prefix + " · " + locale.message + ": " + want
		}
		remove := access(t, h.Tester, ui.RoleButton, name)
		got := strings.TrimPrefix(remove.Description, name+"\n")
		if got != want {
			t.Fatalf("%s description = %q, want %q", locale.tag, got, want)
		}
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
			values := ui.NewSignalFunc([]filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"missing"}}}, nil)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
					filter.Editor(&state, values, fields(), filter.Options{
						Labels:   filter.Labels{Add: prop.Str("Add filter"), Remove: prop.Str("Remove item"), All: prop.Str("Conditions")},
						OnChange: func(next []filter.Condition) { values.Set(next) },
					})
				})
			}, testkit.WithSize(680, 320), testkit.WithAppearanceOptions(o))
			h.SetLocale("en")
			bar := access(t, h.Tester, ui.RoleGroup, "Conditions").Bounds
			add := access(t, h.Tester, ui.RoleButton, "Add filter").Bounds
			img := h.Image()
			pixel := func(c s.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
			if got := img.RGBAAt(int(add.X+add.W/2), int(add.Y)); got != pixel(tok.Border.Control) {
				t.Errorf("add control border = %v, want %v", got, pixel(tok.Border.Control))
			}
			// The first chip starts at the bar's padding and retains its
			// validation face away from the label, icon and remove button.
			want := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
			got := img.RGBAAt(int(bar.X+45), int(bar.Y+11))
			dr, dg, db := int(got.R)-int(want.R), int(got.G)-int(want.G), int(got.B)-int(want.B)
			if got.A != want.A || max(dr, dg, db) > 1 || min(dr, dg, db) < -1 {
				t.Errorf("invalid chip face = %v, want %v", got, pixel(want))
			}
			click(t, h.Tester, ui.RoleButton, "Remove item Project: Value unavailable")
			if len(values.Peek()) != 0 {
				t.Fatal("removing the invalid condition did not update the host")
			}
		})
	}
}

func TestDefaultFilterLabelsFollowLocale(t *testing.T) {
	var state filter.State
	h := testkit.New(t, func() {
		filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{})
	}, testkit.WithSize(640, 160))
	for _, v := range []struct{ locale, group, add string }{{"en", "Active filters", "Add filter"}, {"zh-Hans", "当前筛选", "添加筛选"}} {
		h.SetLocale(v.locale)
		access(t, h.Tester, ui.RoleGroup, v.group)
		access(t, h.Tester, ui.RoleButton, v.add)
	}
}

func TestCascadingSubmenuAlignment(t *testing.T) {
	var state filter.State
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
			ui.Column().Style(s.Width(320)).Children(func() {
				filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
					MenuStyle: filter.CascadingMenu,
				})
			})
		})
	}, testkit.WithSize(900, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	parentMenu := access(t, h.Tester, ui.RoleMenu, "Add filter").Bounds
	projectItem := access(t, h.Tester, ui.RoleMenuItem, "Project").Bounds
	h.MoveTo(ui.Point{X: projectItem.X + projectItem.W/2, Y: projectItem.Y + projectItem.H/2})
	h.Advance(time.Second)
	subMenu := access(t, h.Tester, ui.RoleMenu, "Project").Bounds
	firstChoice := access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas").Bounds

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

func TestFilterDynamicThemedSignal(t *testing.T) {
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	scoped := ui.NewSignal(lightApp.Theme)
	var state filter.State
	h := testkit.New(t, func() {
		ui.Themed(scoped).Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
				Labels: filter.Labels{All: prop.Str("Scoped filters")},
			})
		})
	}, testkit.WithSize(640, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	bar := access(t, h.Tester, ui.RoleGroup, "Scoped filters").Bounds
	before := h.Image().RGBAAt(int(bar.X+4), int(bar.Y+4))
	scoped.Set(blackApp.Theme)
	h.Frame()
	h.Frame()
	after := h.Image().RGBAAt(int(bar.X+4), int(bar.Y+4))
	if before == after {
		t.Fatalf("filter bar ignored dynamic ui.Themed(signal) switch: before=%v after=%v", before, after)
	}
}

func TestFilterZeroFrameAncestorDisableReleaseGuard(t *testing.T) {
	for _, btnName := range []string{"Add filter", "Clear all", "Remove Project: Atlas"} {
		t.Run(btnName, func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition{{ID: "p", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
			ancestorDis := ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Disabled(ancestorDis).Children(func() {
					filter.Editor(&state, values, fields(), filter.Options{
						OnChange: func(next []filter.Condition) {
							values.Set(next)
							changes++
						},
					})
				})
			}, testkit.WithSize(760, 240), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			b := access(t, h.Tester, ui.RoleButton, btnName).Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			// Disable ancestor with zero intermediate frames before releasing.
			ancestorDis.Set(true)
			h.Release(pt)
			if changes != 0 || len(values.Peek()) != 1 {
				t.Fatalf("%q fired despite zero-frame ancestor disable: changes=%d values=%+v", btnName, changes, values.Peek())
			}
			absent(t, h.Tester, ui.RoleMenuItem, "Project")
		})
	}
}

func TestFilterReactiveSourcesAndRTL(t *testing.T) {
	var state filter.State
	condsSig := ui.NewSignalFunc([]filter.Condition(nil), nil)
	fieldsSig := ui.NewSignalFunc(fields(), nil)
	fieldsMemo := ui.NewMemoFunc(func() []filter.Field { return fieldsSig.Get() }, nil)
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			filter.Editor(&state, func() []filter.Condition { return condsSig.Get() }, fieldsMemo, filter.Options{
				OnChange: func(next []filter.Condition) { condsSig.Set(next) },
			})
		})
	}, testkit.WithSize(680, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	// In RTL, KeyLeft enters the field's value list and KeyRight backs out.
	h.Key(0, ui.KeyLeft)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItem, "Project")
	h.Key(0, ui.KeyLeft)
	h.Key(0, ui.KeyEnter)
	if cur := condsSig.Peek(); len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "p1" {
		t.Fatalf("RTL func/memo filter selection = %+v", cur)
	}
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("ReduceMotion filter left pending idle work: animating=%t frameRequested=%t", h.Animating(), h.FrameRequested())
	}
}

func TestAddPositionAndCurrentChoice(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { values.Set(next) }})
	}, testkit.WithSize(800, 640))
	h.SetLocale("en")
	before := access(t, h.Tester, ui.RoleButton, "Add filter").Bounds
	pick(t, h.Tester, "Last activity", "Past 7 days")
	if after := access(t, h.Tester, ui.RoleButton, "Add filter").Bounds; after != before {
		t.Errorf("add moved from %v to %v", before, after)
	}
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Last activity")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if values.Peek()[0].Values[0] != "7d" {
		t.Fatal("Enter replaced current value")
	}
}

func TestUnavailableChoiceDoesNotBorrowAnotherLabel(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{{ID: "kept", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
	h := testkit.New(t, func() { filter.Editor(&state, values, fields(), filter.Options{OnChange: values.Set}) }, testkit.WithSize(720, 360))
	h.SetLocale("en")
	access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
	values.Set([]filter.Condition{{ID: "kept", Field: "project", Operator: "eq", Values: []string{"retired"}}})
	h.Frame()
	remove := access(t, h.Tester, ui.RoleButton, "Remove Project: Value unavailable")
	if strings.Contains(remove.Description, "retired") || strings.Contains(remove.Description, "Atlas") {
		t.Fatal(remove.Description)
	}
}

func TestUnavailableChoiceSummary(t *testing.T) {
	for _, tc := range []struct {
		name string
		ids  []string
		want string
	}{
		{"mixed", []string{"p1", "retired"}, "Atlas, Value unavailable"},
		{"operator", []string{"retired"}, "Value unavailable"},
		{"disabled", []string{"p3", "p1"}, "中文项目 · Value unavailable, Atlas"},
		{"literal", []string{"Value unavailable"}, "Value unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filter.State
			fs := fields()
			fs[0].Kind = filter.Multiple
			fs[0].Options[2].Disabled = true
			values := []filter.Condition{{ID: "kept", Field: "project", Operator: "neq", Values: tc.ids}}
			h := testkit.New(t, func() { filter.Editor(&state, values, fs, filter.Options{OnChange: func([]filter.Condition) {}}) }, testkit.WithSize(1000, 400))
			h.SetLocale("en")
			access(t, h.Tester, ui.RoleButton, "Remove Project: is not "+tc.want)
		})
	}
}

func TestUnavailableChoiceKeepsOnlyMissingName(t *testing.T) {
	var state filter.State
	fs := fields()
	fs[0].Kind = filter.Multiple
	fieldsSig := ui.NewSignalFunc(fs, nil)
	values := []filter.Condition{{ID: "kept", Field: "project", Operator: "neq", Values: []string{"p1", "p3"}}}
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fieldsSig, filter.Options{OnChange: func([]filter.Condition) {}})
	}, testkit.WithSize(1000, 400))
	h.SetLocale("en")
	access(t, h.Tester, ui.RoleButton, "Remove Project: is not Atlas, 中文项目")
	fs[0].Options = fs[0].Options[1:]
	fs[0].Options[1].Label = "New title"
	fieldsSig.Set(fs)
	h.Frame()
	access(t, h.Tester, ui.RoleButton, "Remove Project: is not Atlas · Value unavailable, New title")
}

func TestUnavailableChoiceSourceChange(t *testing.T) {
	for _, dismiss := range []bool{true, false} {
		var state filter.State
		fs := fields()
		fieldsSig := ui.NewSignalFunc(fs, nil)
		values := []filter.Condition{{ID: "kept", Field: "project", Operator: "eq", Values: []string{"p1"}}}
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fieldsSig, filter.Options{OnChange: func([]filter.Condition) {}})
		}, testkit.WithSize(900, 400))
		h.SetLocale("en")
		access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
		if dismiss {
			state.Dismiss()
			h.SettleFrames(2)
		} else {
			fs[0].Label = "Workspace"
		}
		fs[0].Options = fs[0].Options[1:]
		fieldsSig.Set(fs)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Remove "+fs[0].Label+": Value unavailable"); !ok {
			t.Errorf("source retained previous label: %v", h.Texts())
		}
	}
}

func TestCascadeFocusCurrentChoice(t *testing.T) {
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition{{ID: "kept", Field: "activity", Operator: "period", Values: []string{"7d"}}}, nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fields(), filter.Options{MenuStyle: filter.CascadingMenu, OnChange: values.Set})
	}, testkit.WithSize(1000, 800))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyRight)
	if !access(t, h.Tester, ui.RoleMenuItemRadio, "Past 7 days").Focused {
		t.Error("selected option did not receive focus")
	}
	h.Key(0, ui.KeyEnter)
	if values.Peek()[0].Values[0] != "7d" {
		t.Fatal("Enter replaced selection")
	}
}

func TestEmptyClearSkipped(t *testing.T) {
	var state filter.State
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{OnChange: func([]filter.Condition) {}})
			ui.Button("After")
		})
	}, testkit.WithSize(900, 400))
	h.SetLocale("en")
	absent(t, h.Tester, ui.RoleButton, "Clear all")
	h.MustFocus("Add filter")
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab did not skip empty clear")
	}
}
