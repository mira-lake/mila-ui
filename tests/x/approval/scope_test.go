package approval_test

import (
	"errors"
	"image/color"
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
	const zhScope = "适用于全部 2 个文件"
	h.MustFind(zhScope)
	if got := h.MustAccessByRole(ui.RoleGroup, "审批操作").Description; got != zhScope {
		t.Fatalf("localized group description = %q", got)
	}
	if _, ok := h.AccessNamed(zhScope); ok {
		t.Fatal("localized scope exposed as a separate accessible node")
	}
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
	mode := ui.NewSignal("automatic")
	h := testkit.New(t, func() {
		ui.DynamicOn(mode.Get, func(kind string) {
			o := fileReview()
			switch kind {
			case "single":
				o.Files = o.Files[:1]
			case "empty":
				o.Scope = func() string { return "" }
			}
			approval.Card(&approval.State{}, o)
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		mode.Set("automatic")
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
		decline := h.MustFind("Decline")
		if dir == ui.RightToLeft && (below.X != narrow.X || decline.X <= below.X) {
			t.Fatalf("RTL actions not aligned to the left in reverse order: scope=%v decline=%v allow=%v", narrow, decline, below)
		}
		if narrow.Y+narrow.H > below.Y || narrow.X < 0 || narrow.X+narrow.W > 245 || below.W != button.W || decline.Y != below.Y {
			t.Fatalf("narrow scope=%v button=%v, wide=%v", narrow, below, button)
		}
		mode.Set("single")
		h.Frame()
		allow, reject := h.MustFind("Allow once"), h.MustFind("Decline")
		mode.Set("empty")
		h.Frame()
		if allow != h.MustFind("Allow once") || reject != h.MustFind("Decline") {
			t.Fatal("an empty scope changed the button positions")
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
			failure := errors.New("unavailable")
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
				ui.Errored(func(err error, _ func()) {
					if !errors.Is(err, failure) {
						panic(err)
					}
					ui.Text("Review unavailable")
				}, func() {
					approval.Card(&approval.State{}, o)
				})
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
			src.Reject(failure)
			check(false)
			src.Resolve(false)
			check(true)
		})
	}
}

func TestActionScopePreservesAsyncDetails(t *testing.T) {
	const warning = "Check the deployment target"
	const missing = "Details are unavailable. Verify full scope before deciding."
	const scope = "Applies to all 2 files"
	for _, field := range []string{"warning", "missing"} {
		for _, variant := range []string{"single", "custom", "automatic"} {
			t.Run(field+"/"+variant, func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				var src *ui.AsyncSource[bool]
				var switchSource func()
				failure := errors.New("review failed")
				h := testkit.New(t, func() {
					value, source := ui.NewAsyncSource[bool]()
					src = source
					current := ui.NewSignal(value)
					next, replacement := ui.NewAsyncSource[bool]()
					switchSource = func() {
						src = replacement
						current.Set(next)
					}
					o := fileReview()
					switch variant {
					case "single":
						o.Files = o.Files[:1]
					case "custom":
						o.Scope = prop.Str("Entire workspace")
					}
					if field == "warning" {
						o.Warning = func() string {
							if current.Get().Get() {
								return warning
							}
							return ""
						}
					} else {
						o.MissingDetail = func() bool { return current.Get().Get() }
					}
					ui.Errored(func(err error, _ func()) {
						if !errors.Is(err, failure) {
							panic(err)
						}
						ui.Text("Review unavailable")
					}, func() { approval.Card(&st, o) })
				}, testkit.WithReduceMotion(true))
				h.SetLocale("en")
				check := func(stage string, alert, showScope bool) {
					t.Helper()
					h.Frame()
					if h.HasExactText(warning) != (alert && field == "warning") || h.HasExactText(missing) != (alert && field == "missing") {
						t.Errorf("%s: unexpected alert, texts=%v", stage, h.Texts())
					}
					if h.HasExactText(scope) != (variant == "automatic" && showScope) || h.HasExactText("Entire workspace") != (variant == "custom") {
						t.Errorf("%s: unexpected scope, texts=%v", stage, h.Texts())
					}
					if b, ok := h.AccessByRole(ui.RoleButton, "Allow once"); !ok || b.Disabled {
						t.Errorf("%s: action unavailable", stage)
					}
				}
				check("initial", false, false)
				alert := field == "warning"
				src.Resolve(alert)
				check("ready", alert, !alert)
				hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
				headerColor := func() color.RGBA { return h.Image().RGBAAt(int(hdr.X+hdr.W/2), int(hdr.Y+hdr.H/2)) }
				original := headerColor()
				src.SetPending()
				check("pending", alert, false)
				if headerColor() != original {
					t.Error("pending source changed the header tint")
				}
				src.Resolve(alert)
				check("refreshed", alert, !alert)
				switchSource()
				check("switched", alert, false)
				if headerColor() != original {
					t.Error("switching sources changed the header tint")
				}
				src.Resolve(alert)
				check("replacement", alert, !alert)
				src.Reject(failure)
				h.Frame()
				if !h.HasExactText("Review unavailable") || h.HasExactText(scope) || h.HasExactText("Allow once") {
					t.Errorf("host error boundary did not replace card: %v", h.Texts())
				}
				src.Resolve(false)
				check("recovered", false, true)
			})
		}
	}
}
