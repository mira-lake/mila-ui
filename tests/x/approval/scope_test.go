package approval_test

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func fileReview() approval.Options {
	return approval.Options{
		Name:    prop.Str("Review"),
		Files:   []approval.File{{Name: "a", Text: "first"}, {Name: "b", Text: "second"}},
		Actions: []approval.Action{{Label: "Decline", OnClick: func() {}}, {Label: "Allow once", Primary: true, OnClick: func() {}}},
	}
}

func TestActionScope(t *testing.T) {
	var st approval.State
	o := fileReview()
	warning := ui.NewSignal("")
	missing, locked := ui.NewSignal(false), ui.NewSignal(false)
	o.Warning, o.MissingDetail, o.ReadOnly = warning.Get, missing.Get, locked.Get
	h := testkit.New(t, func() { approval.Card(&st, o) }, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	const scope = "Applies to all 2 files"
	check := func(visible bool) {
		t.Helper()
		h.Frame()
		group := h.MustAccessByRole(ui.RoleGroup, "Approval actions")
		if h.HasExactText(scope) != visible || visible && group.Description != scope || !visible && group.Description != "" {
			t.Fatalf("want scope visible=%v, description=%q texts=%v", visible, group.Description, h.Texts())
		}
		if _, ok := h.AccessNamed(scope); ok {
			t.Fatal("scope also exposed as a separate accessible node")
		}
	}
	check(true)
	st.SetOpen(true)
	check(true)
	st.SelectFile(1)
	check(true)
	warning.Set("Verify request")
	check(false)
	h.MustFind("Verify request")
	warning.Set("")
	check(true)
	missing.Set(true)
	check(false)
	missing.Set(false)
	check(true)
	locked.Set(true)
	check(false)
	locked.Set(false)
	check(true)
	st.SetOpen(false)
	check(true)
	h.SetLocale("zh-Hans")
	h.Frame()
	h.MustFind("适用于全部 2 个文件")
}

func TestActionScopeRequests(t *testing.T) {
	for _, name := range []string{"one", "many", "command", "question", "no actions", "custom", "empty"} {
		t.Run(name, func(t *testing.T) {
			o := fileReview()
			want := ""
			switch name {
			case "one":
				o.Files = o.Files[:1]
			case "many":
				o.Files = append(o.Files, approval.File{Name: "c"})
				want = "Applies to all 3 files"
			case "command":
				o.Command = &approval.Command{Text: "status"}
			case "question":
				o.Questions = []approval.Question{{Text: "Why?"}}
			case "no actions":
				o.Actions = nil
			case "custom":
				want = "Entire directory"
				o.Scope = prop.Str(want)
				o.Warning = prop.Str("Check access")
			case "empty":
				o.Scope = func() string { return "" }
			}
			h := testkit.New(t, func() { approval.Card(&approval.State{}, o) })
			h.SetLocale("en")
			h.Frame()
			if h.HasText("Applies to all") != (name == "many") || want != "" && !h.HasExactText(want) {
				t.Fatalf("want %q, got %v", want, h.Texts())
			}
		})
	}
}

func TestActionScopeLayout(t *testing.T) {
	h := testkit.New(t, func() { approval.Card(&approval.State{}, fileReview()) }, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		h.SetDirection(dir)
		h.Resize(600, 400)
		h.Frame()
		scope := h.MustFind("Applies to all 2 files")
		button := h.MustFind("Allow once")
		if scope.Y >= button.Y+button.H || button.Y >= scope.Y+scope.H || (scope.X < button.X) != (dir == ui.LeftToRight) {
			t.Fatalf("wide scope=%v button=%v", scope, button)
		}
		h.Resize(245, 400)
		h.Frame()
		narrow := h.MustFind("Applies to all 2 files")
		below := h.MustFind("Allow once")
		if narrow.Y+narrow.H > below.Y || narrow.X < 0 || narrow.X+narrow.W > 245 || below.W != button.W || h.MustFind("Decline").Y != below.Y {
			t.Fatalf("narrow scope=%v button=%v, wide=%v", narrow, below, button)
		}
	}
}

func TestActionScopeOverrideChanges(t *testing.T) {
	const long = "This decision applies to all workspace files until the end of this session."
	text := ui.NewSignal("")
	o := fileReview()
	o.Scope = text.Get
	activations := 0
	o.Actions[1].OnClick = func() { activations++ }
	o.OnConfirmKey = func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl }
	h := testkit.New(t, func() { approval.Card(&approval.State{}, o) }, testkit.WithSize(245, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Allow once")
	start := h.MustFind("Allow once")
	text.Set(long)
	h.Frame()
	label, after := h.MustFind(long), h.MustFind("Allow once")
	if label.Y+label.H > after.Y || label.X+label.W > 245 || after.W != start.W || after.Y <= start.Y {
		t.Fatalf("long scope=%v button=%v initial=%v", label, after, start)
	}
	h.Key(ui.Ctrl, ui.KeyEnter)
	text.Set("")
	h.Frame()
	if h.HasExactText(long) || h.MustFind("Allow once") != start {
		t.Fatal("empty override left space in footer")
	}
	h.MustClick("Allow once")
	if activations != 2 {
		t.Fatalf("click and keyboard activations=%d", activations)
	}
}

func TestActionScopeUnavailable(t *testing.T) {
	for _, field := range []string{"warning", "missing", "read only", "custom"} {
		t.Run(field, func(t *testing.T) {
			var src *ui.AsyncSource[bool]
			var changeSource func()
			h := testkit.New(t, func() {
				o := fileReview()
				var value *ui.Async[bool]
				value, src = ui.NewAsyncSource[bool]()
				src.Resolve(false)
				current := ui.NewSignal(value)
				read := func() bool { return current.Get().Get() }
				next, future := ui.NewAsyncSource[bool]()
				changeSource = func() { src = future; current.Set(next) }
				switch field {
				case "warning":
					o.Warning = func() string { read(); return "" }
				case "missing":
					o.MissingDetail = read
				case "read only":
					o.ReadOnly = read
				case "custom":
					o.Scope = func() string { read(); return "Applies to all 2 files" }
				}
				approval.Card(&approval.State{}, o)
			}, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			check := func(want bool) {
				t.Helper()
				h.Frame()
				if h.HasExactText("Applies to all 2 files") != want {
					t.Fatalf("scope visibility mismatch, want %v, texts=%v", want, h.Texts())
				}
			}
			check(true)
			changeSource()
			check(false)
			src.Resolve(false)
			check(true)
			src.SetPending()
			check(false)
			src.Resolve(false)
			check(true)
			src.Reject(errors.New("unavailable"))
			check(false)
			src.Resolve(false)
			check(true)
		})
	}
}
