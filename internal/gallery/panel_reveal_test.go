package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPanelRevealGalleryFormIsolationAndModes(t *testing.T) {
	e, ok := LookupCatalogCode("PanelReveal-01")
	if !ok || e.Legacy || e.NavigationGroup != "视觉与动效" || e.NavigationModule != "面板滑出揭示" ||
		e.Topic != "panel-reveal" || e.sections == nil {
		t.Fatalf("incomplete registration: %+v", e)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PanelReveal-01")
	tt := newGalleryTester(t, s.View, 1280, 1000)

	if !tt.HasText(e.Code) || !tt.HasText(panelRevealCopy("zh-Hans", "Usage")) {
		t.Fatal("panel reveal form did not render")
	}
	if tt.HasText("panelReveal") {
		t.Fatalf("panel reveal rendered raw locale key: %q", tt.Texts())
	}

	form := &s.PanelReveals.Forms[0]
	preview := &s.PanelReveals.Previews[0]
	previewOpen := preview.Open.Peek()

	// Type filter draft inside inspector, close via header button, reopen and confirm retention.
	if err := tt.Click(panelRevealCopy("zh-Hans", "FilterLabel")); err != nil {
		t.Fatalf("focus filter: %v", err)
	}
	tt.Type("split")
	if form.Filter.Peek() != "split" {
		t.Fatalf("filter=%q, want split", form.Filter.Peek())
	}

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open.Peek() {
		t.Fatal("toggle did not close panel")
	}
	if preview.Open.Peek() != previewOpen {
		t.Fatal("form toggle crossed preview state")
	}
	tt.Advance(220 * time.Millisecond)

	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if !form.Open.Peek() {
		t.Fatal("toggle did not reopen panel")
	}
	tt.Advance(300 * time.Millisecond)
	if form.Filter.Peek() != "split" {
		t.Fatalf("filter draft lost across close/reopen: %q", form.Filter.Peek())
	}

	// Switch to persistent overlay mode and confirm main workspace button stays clickable while open.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ModeOverlay"))
	if form.Mode.Peek() != "overlay" {
		t.Fatalf("mode=%q, want overlay", form.Mode.Peek())
	}
	beforeCheckpoints := form.Checkpoints.Peek()
	mustClick(t, tt, panelRevealCopy("zh-Hans", "CheckpointAction"))
	if form.Checkpoints.Peek() != beforeCheckpoints+1 || !form.Open.Peek() {
		t.Fatalf("overlay blocked main workspace or dismissed panel: checkpoints=%d open=%v", form.Checkpoints.Peek(), form.Open.Peek())
	}

	// Switch edge and confirm live controls update while compiled snippet stays static.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "EdgeBottom"))
	if form.Edge.Peek() != "bottom" {
		t.Fatalf("edge=%q, want bottom", form.Edge.Peek())
	}
	detail := s.panelRevealSections()
	want := compiledExample("PanelReveal-01")
	if detail.BuildCode != nil || detail.resolveCode() != want {
		t.Fatalf("PanelReveal-01 code mismatch (dynamic=%v):\ngot:\n%s\nwant:\n%s", detail.BuildCode != nil, detail.resolveCode(), want)
	}

	// Reduced motion snaps the panel instantaneously on frame 0 with no exit glide.
	mustClick(t, tt, panelRevealCopy("zh-Hans", "ReduceMotion"))
	if !form.Reduced.Peek() {
		t.Fatal("ReduceMotion checkbox did not toggle")
	}
	tt.Advance(400 * time.Millisecond)
	mustClick(t, tt, panelRevealCopy("zh-Hans", "TogglePanel"))
	if form.Open.Peek() || tt.HasText("ui/split/workbench.go") {
		t.Fatalf("ReduceMotion close did not hide inspector immediately: open=%v hasInspectorItem=%v",
			form.Open.Peek(), tt.HasText("ui/split/workbench.go"))
	}
	// Move pointer off the icon button so tooltip delay timers are inactive, then verify direct toggle schedules zero frames.
	tt.MoveTo(ui.Point{})
	tt.Advance(600 * time.Millisecond)
	form.Open.Set(true)
	tt.Frame()
	if !tt.HasText("ui/split/workbench.go") || (tt.FrameRequested() || tt.Timers() != 0) {
		t.Fatalf("ReduceMotion open did not settle with zero pending frames: hasInspectorItem=%v pending=%v",
			tt.HasText("ui/split/workbench.go"), (tt.FrameRequested() || tt.Timers() != 0))
	}
}

func TestPanelRevealInspectorFitsFilterHint(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale+"/system", func(t *testing.T) { checkPanelRevealPush(t, locale, "") })
		t.Run(locale+"/gallery", func(t *testing.T) { checkPanelRevealPush(t, locale, galleryfont.Family) })
	}
}

func checkPanelRevealPush(t *testing.T, locale, family string) {
	d := newPanelRevealDemo(3)
	var c *ui.Context
	var tok *theme.Tokens
	tt := newGalleryTester(t, func() {
		c = ui.Current()
		palette := theme.Theme(false)
		palette.Font = family
		c.SetTheme(palette)
		tok = theme.TokensOf().Peek()
		renderPanelReveal(&d)
	}, 1048, 660)
	tt.SetLocale(locale)
	label := func(key string) string { return panelRevealCopy(locale, key) }
	pad, _ := inputframe.FieldPadding(theme.ControlSmall, inputframe.Outlined)
	font := style.FontSize(inputframe.FieldFontSize(tok, theme.ControlSmall))
	for _, tc := range []struct {
		width   float32
		edge    string
		reduced bool
	}{
		{1048, "right", false},
		{540, "right", false}, {540, "left", true},
		{540, "top", true}, {600, "bottom", false},
	} {
		d.Edge.Set(tc.edge)
		d.Reduced.Set(tc.reduced)
		tt.Resize(tc.width, 660)
		tt.Frame()
		field, ok := tt.AccessByRole(ui.RoleTextField, label("FilterLabel"))
		hint := c.ShapeText(field.Placeholder, font, 0)
		if !ok || field.Placeholder != label("FilterPlaceholder") || hint.Width > field.Bounds.W-2*pad || hint.Height > field.Bounds.H {
			t.Errorf("%v: filter hint needs %.1fx%.1f inside %v", tc, hint.Width, hint.Height, field.Bounds)
		}
		note, _ := tt.AccessByRole(ui.RoleText, label("RetainNote"))
		lines := c.ShapeText(note.Name, tok.Typography.Attr(theme.TextCaption), note.Bounds.W)
		action, _ := tt.AccessByRole(ui.RoleButton, label("CheckpointAction"))
		inspector, _ := tt.Find(label("InspectorTitle"))
		bottom := max(note.Bounds.Y+note.Bounds.H, action.Bounds.Y+action.Bounds.H)
		const epsilon = 0.001
		if note.Name == "" || lines.Height > note.Bounds.H+epsilon || action.Bounds.H+epsilon < theme.ControlSmall.Height() ||
			tc.edge == "bottom" && bottom > inspector.Y {
			t.Errorf("%v: note needs %.1f high, got %v, action %v, inspector %v", tc, lines.Height, note.Bounds, action.Bounds, inspector)
		}
		before := d.Checkpoints.Peek()
		tt.ClickAt(action.Bounds.Center())
		if d.Checkpoints.Peek() != before+1 {
			t.Errorf("%v: checkpoint button unreachable", tc)
		}
	}
}

func TestPanelRevealInspectorPathHasRoomBesideCount(t *testing.T) {
	d := newPanelRevealDemo(3)
	d.Reduced.Set(true)
	const path = "tests/split/workbench_reveal_test.go"
	d.Filter.Set("reveal_test")
	tt := newGalleryTester(t, func() { renderPanelReveal(&d) }, 830, 600)
	for _, edge := range []string{"right", "bottom"} {
		d.Edge.Set(edge)
		tt.Frame()
		name, found := tt.AccessByRole(ui.RoleText, path)
		count, ok := tt.Find("+184")
		r := name.Bounds
		if !found || name.Offscreen || !ok || r.W < 64 || r.X+r.W > count.X || count.Center().Y < r.Y || count.Center().Y > r.Y+r.H {
			t.Errorf("%s: file name %v and count %v must share a visible row", edge, r, count)
		}
	}
}

func TestPanelRevealCodeDirectionByAxis(t *testing.T) {
	src := compiledExample("PanelReveal-01")
	for _, want := range []string{
		"ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(0), style.Align(style.Stretch)).Direction(ui.LeftToRight).Children(",
		"motion.PanelRevealPush",
		"motion.PanelEdgeRight",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("PanelReveal-01 compiled snippet missing %q:\n%s", want, src)
		}
	}
}

func TestPanelRevealCopiedUsage(t *testing.T) {
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedPanelRevealUsage(t *testing.T) {
	mainWorkspace := func() { ui.Text("Main") }
	inspectorPanel := func() { ui.Text("Inspector") }
	model := struct{ Open *ui.Signal[bool] }{Open: ui.NewSignal(true)}
	tt := ui.NewTester(func() {
` + compiledExample("PanelReveal-01") + `
	}, 640, 360)
	defer tt.Close()
	tt.Frame()
}
`
	testCopiedUsage(t, source, "TestCopiedPanelRevealUsage")
}

func TestMotionPanelFilterKeepsFocusAndDraft(t *testing.T) {
	d := newPanelRevealDemo(3)
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderPanelReveal(&d) }, 830, 600)
	tt.SetLocale("en")
	mustClick(t, tt, panelRevealCopy("en", "FilterLabel"))
	tt.Type("split")
	tt.Type("/w")
	if d.Filter.Peek() != "split/w" || !tt.HasText("ui/split/workbench.go") || tt.HasText("x/shell/shell.go") {
		t.Fatalf("filter lost focus or returned stale results: %v", tt.Texts())
	}
	d.Open.Set(false)
	tt.Frame()
	if tt.HasText("ui/split/workbench.go") {
		t.Error("closed panel is still visible")
	}
	d.Open.Set(true)
	tt.Frame()
	if !tt.HasText("ui/split/workbench.go") || tt.HasText("x/shell/shell.go") {
		t.Fatal("reopening reset the draft")
	}
}

func TestPanelInspectorCloseReturnsFocus(t *testing.T) {
	d := newPanelRevealDemo(3)
	tt := newGalleryTester(t, func() { renderPanelReveal(&d) }, 900, 650)
	if err := tt.Focus(panelRevealCopy("zh-Hans", "ClosePanel")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if d.Open.Peek() || !tt.Focused(panelRevealCopy("zh-Hans", "TogglePanel")) {
		t.Fatal("closing inspector lost keyboard position")
	}
}

func TestPanelOverlayCoveredActionSkipsKeyboardActivation(t *testing.T) {
	d := newPanelRevealDemo(3)
	d.Mode.Set("overlay")
	d.Edge.Set("left")
	d.Reduced.Set(true)
	tt := newGalleryTester(t, func() { renderPanelReveal(&d) }, 1100, 650)
	tt.SetLocale("en")
	action := panelRevealCopy("en", "CheckpointAction")
	check := func(covered bool) {
		t.Helper()
		tt.Advance(time.Second)
		toggle := panelRevealCopy("en", "TogglePanel")
		if !tt.Focused(toggle) {
			if err := tt.Focus(toggle); err != nil {
				t.Fatal(err)
			}
		}
		before := d.Checkpoints.Peek()
		tt.Key(0, ui.KeyTab)
		if tt.Focused(action) == covered {
			t.Errorf("unexpected checkpoint focus while covered=%v", covered)
		}
		tt.Key(0, ui.KeyEnter)
		if covered {
			if d.Checkpoints.Peek() != before {
				t.Error("Enter triggered the covered checkpoint")
			}
		} else {
			mustClick(t, tt, action)
			if d.Checkpoints.Peek() != before+2 {
				t.Error("visible checkpoint lost keyboard or pointer input")
			}
		}
	}
	check(true)
	d.Open.Set(false)
	check(false)
	d.Edge.Set("right")
	d.Open.Set(true)
	check(false)
	tt.Resize(300, 650)
	check(true)
	tt.Resize(740, 650)
	d.Open.Set(true)
	check(false)
}
