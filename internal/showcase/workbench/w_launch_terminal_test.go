package workbench

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLaunchTerminalCommandsKeepEditorAndHistory(t *testing.T) {
	var st cliSessionState
	var disabled *ui.Signal[bool]
	tt := newWorkbenchTester(t, func() {
		disabled = ui.NewSignal(false)
		st = newCLISessionState("en", "shell", "Shell", "zsh", nil, "", "node", "~/project", "main", "pwd")
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			renderCLISessionViewport(&st, "en", true)
		})
	}, 800, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	if !tt.HasText("$ pwd") {
		t.Fatal("missing initial command")
	}
	if err := tt.Click("Terminal command"); err != nil {
		t.Fatal(err)
	}
	tt.Type("git ")
	tt.Compose("s", 1)
	tt.Key(0, ui.KeyEnter)
	if len(st.lines.Peek()) != 5 {
		t.Fatal("submitted text while composing")
	}
	tt.Type("status")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("$ git status") || !tt.HasText("On branch main") || st.cmdInput.Peek() != "" {
		t.Fatalf("command result %v, draft %q", tt.Texts(), st.cmdInput.Peek())
	}
	tt.Type("clear")
	st.appendCommand("en", "pwd")
	tt.Frame()
	if !tt.Command("undo") || st.cmdInput.Peek() != "" || !tt.Command("redo") || st.cmdInput.Peek() != "clear" {
		t.Fatalf("output disrupted focus or undo history, draft %q", st.cmdInput.Peek())
	}
	disabled.Set(true)
	tt.Key(0, ui.KeyEnter)
	if len(st.lines.Peek()) != 11 || st.cmdInput.Peek() != "clear" {
		t.Fatal("disabled command consumed")
	}
	disabled.Set(false)
	tt.Frame()
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if len(st.lines.Peek()) != 1 || tt.HasText("$ pwd") || !tt.HasText("node:~/project $") || st.cmdInput.Peek() != "" {
		t.Fatalf("clear did not leave only the ready prompt, got %v", tt.Texts())
	}
}

func TestLaunchTerminalRetainsOnlyItsOwnInput(t *testing.T) {
	var first, second cliSessionState
	var active *ui.Signal[*cliSessionState]
	var appearance *ui.Signal[theme.AppearanceMode]
	tt := newWorkbenchTester(t, func() {
		appearance = ui.NewSignal(theme.AppearanceLight)
		theme.Adopt(appearance)
		first = newCLISessionState("en", "shell", "Shell", "zsh", nil, "", "one", "~", "", "")
		second = newCLISessionState("en", "shell", "Shell", "zsh", nil, "", "two", "~", "", "")
		active = ui.NewSignal(&first)
		ui.DynamicOn(active.Get, func(st *cliSessionState) { renderCLISessionViewport(st, "en", true) })
	}, 680, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	light := bytes.Clone(tt.Image().Pix)
	appearance.Set(theme.AppearanceDark)
	tt.Frame()
	dark := bytes.Clone(tt.Image().Pix)
	appearance.Set(theme.AppearanceBlack)
	tt.Frame()
	if bytes.Equal(light, dark) || bytes.Equal(dark, tt.Image().Pix) {
		t.Fatal("terminal palette did not track appearance")
	}
	if err := tt.Click("Terminal command"); err != nil {
		t.Fatal(err)
	}
	tt.Type("pwd")
	for _, other := range []int{1, 2} {
		field, ok := tt.AccessByRole(ui.RoleTextField, "Terminal command")
		run, hasRun := tt.AccessByRole(ui.RoleButton, "Run")
		if !ok || !hasRun {
			t.Fatal("missing terminal controls")
		}
		a := ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2}
		b := ui.Point{X: run.Bounds.X + run.Bounds.W/2, Y: run.Bounds.Y + run.Bounds.H/2}
		tt.Press(a, 0)
		tt.PressButton(b, other, 1)
		tt.Release(b)
		tt.ReleaseButton(b, other)
		if first.cmdInput.Peek() != "pwd" || tt.HasText("$ pwd") {
			t.Fatalf("button %d submitted another control's press", other)
		}
	}
	active.Set(&second)
	tt.Frame()
	if second.cmdInput.Peek() != "" || tt.HasText("one:~ $") || !tt.HasText("two:~ $") {
		t.Fatalf("wrong terminal after switch, got %v", tt.Texts())
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("$ pwd") {
		t.Fatal("submitted the other terminal's draft")
	}
	active.Set(&first)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, "Terminal command")
	if !ok || field.Value != "pwd" {
		t.Fatalf("returning draft %q", field.Value)
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("$ pwd") || first.cmdInput.Peek() != "" {
		t.Fatal("run no longer works after switching terminals")
	}
	tt.SetFocused(false)
	tt.Frame()
	tt.Frame()
	if workbenchPending(tt) {
		t.Fatalf("inactive terminal kept work pending, timers %d", tt.Timers())
	}
}

func TestLaunchTerminalRejectsDisabledReleaseAndAcceptsKeyboard(t *testing.T) {
	var st cliSessionState
	var disabled *ui.Signal[bool]
	tt := newWorkbenchTester(t, func() {
		disabled = ui.NewSignal(false)
		st = newCLISessionState("en", "shell", "Shell", "zsh", nil, "", "", "", "", "")
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			renderCLISessionViewport(&st, "en", true)
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if err := tt.Click("Terminal command"); err != nil {
		t.Fatal(err)
	}
	tt.Type("pwd")
	run, ok := tt.AccessByRole(ui.RoleButton, "Run")
	if !ok {
		t.Fatal("missing run button")
	}
	at := ui.Point{X: run.Bounds.X + run.Bounds.W/2, Y: run.Bounds.Y + run.Bounds.H/2}
	tt.Press(at, 0)
	disabled.Set(true)
	tt.Release(at)
	if st.cmdInput.Peek() != "pwd" || tt.HasText("$ pwd") {
		t.Fatal("ancestor disabled before release still submitted")
	}
	disabled.Set(false)
	tt.Frame()
	if err := tt.Focus("Run"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("$ pwd") || st.cmdInput.Peek() != "" {
		t.Fatal("keyboard activation did not recover")
	}
}
