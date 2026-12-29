package approval_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestHostNormalizesAnswer(t *testing.T) {
	for _, tc := range []struct {
		name, initial, typed, want string
		normalize                  func(string) string
	}{
		{"trim", "abc", " ", "abc", strings.TrimSpace},
		{"limit", "12345", "6", "12345", func(s string) string { return s[:min(len(s), 5)] }},
		{"clear", "", "!", "", func(s string) string { return strings.ReplaceAll(s, "!", "") }},
		{"multi", `["abc"]`, "d", "abc", func(s string) string { return strings.ReplaceAll(s, "abcd", "abc") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			st.SetAnswer(0, tc.initial)
			q := approval.Question{Header: "Notes"}
			label := q.Header
			if tc.name == "multi" {
				q.Other, q.MultiSelect = true, true
				q.Options = []approval.Option{{Label: "Preset"}}
				label = "Custom answer"
			}
			h := testkit.New(t, func() {
				approval.Card(&st, approval.Options{Name: prop.Str("Review"), Questions: []approval.Question{q}})
				ui.Watch(func() string { return st.Answer(0) }, func(v, _ string) {
					if next := tc.normalize(v); next != v {
						st.SetAnswer(0, next)
					}
				})
			}, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, label)))
			h.Key(ui.Ctrl, ui.KeyEnd)
			h.Type(tc.typed)
			check := func(answer, field string) {
				t.Helper()
				if got, visible := st.Answer(0), h.MustAccessByRole(ui.RoleTextField, label).Value; got != answer || visible != field {
					t.Errorf("answer=%q editor=%q, want %q and %q", got, visible, answer, field)
				}
			}
			check(tc.initial, tc.want)
			if tc.name == "trim" {
				h.Type("d")
				check("abcd", "abcd")
			}
		})
	}
}

func TestEditBeforeReenabledCardPaints(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	locked := ui.NewSignal(false)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		approval.Card(&st, approval.Options{Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Notes"}}}).Disabled(locked.Get)
	}, testkit.WithReduceMotion(true))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Notes")))
	h.Type("base")
	client := h.TextInputState().Client
	locked.Set(true)
	h.Frame()
	locked.Set(false)
	// ClickAt drains posted work before its first paint.
	c.Post(func() { client.ReplaceText(nil, "X") })
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Notes")))
	if got, visible := st.Answer(0), h.MustAccessByRole(ui.RoleTextField, "Notes").Value; got != "baseX" || visible != got {
		t.Fatalf("answer=%q editor=%q, want baseX", got, visible)
	}
}

func TestConfirmAtKeyDown(t *testing.T) {
	for _, change := range []string{"blur", "close", "post", "disable"} {
		t.Run(change, func(t *testing.T) {
			var st [2]approval.State
			id, disabled := ui.NewSignal(0), ui.NewSignal(false)
			hits, atRelease := 0, 0
			h := testkit.New(t, func() {
				c := ui.Current()
				ui.Column().ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyUp {
						atRelease = hits
						switch change {
						case "blur":
							c.Blur()
						case "close":
							id.Set(-1)
						}
					}
				}).Children(func() {
					ui.DynamicOn(id.Get, func(i int) {
						if i < 0 {
							return
						}
						approval.Card(&st[i], approval.Options{
							Name: prop.Str("Review"), Command: &approval.Command{Text: "pwd"},
							OnConfirmKey: func(e ui.KeyEvent) bool {
								switch change {
								case "post":
									c.Post(func() { id.Set(1) })
								case "disable":
									disabled.Set(true)
								}
								return e.Mods == ui.Ctrl
							},
							Actions: []approval.Action{{Label: "Approve", Disabled: disabled.Get, OnClick: func() {
								if i != 0 {
									t.Error("confirmed replacement request")
								}
								hits++
							}}},
						})
					})
				})
			}, testkit.WithReduceMotion(true))
			h.MustFocus("Approve")
			h.Key(ui.Ctrl, ui.KeyEnter)
			want := 1
			if change == "disable" {
				want = 0
			}
			if atRelease != want || hits != want {
				t.Fatalf("at release=%d final=%d, want %d", atRelease, hits, want)
			}
		})
	}
}

func TestImmediateSubmitIncludesLastCharacter(t *testing.T) {
	for _, kind := range []string{"free", "single", "multi"} {
		for _, submit := range []string{"click", "shortcut", "focused"} {
			t.Run(kind+"/"+submit, func(t *testing.T) {
				var st approval.State
				st.SetOpen(true)
				q := approval.Question{Header: "Notes"}
				label, want := q.Header, "abc"
				if kind != "free" {
					q.Other, q.MultiSelect = true, kind == "multi"
					q.Options = []approval.Option{{Label: "Preset"}}
					label = "Custom answer"
					if q.MultiSelect {
						want = `["abc"]`
					}
				}
				var got string
				save := func() { got = st.Answer(0) }
				confirm := func(e ui.KeyEvent) bool { return e.Key == ui.KeyEnter && e.Mods == ui.Ctrl }
				h := testkit.New(t, func() {
					approval.Card(&st, approval.Options{
						Name: prop.Str("Review"), Questions: []approval.Question{q},
						Actions:      []approval.Action{{Label: "Submit", OnClick: save}},
						OnConfirmKey: confirm,
					}).OnKey(func(e ui.KeyEvent) bool {
						if submit != "shortcut" || !confirm(e) {
							return false
						}
						save()
						return true
					})
				}, testkit.WithReduceMotion(true), testkit.WithSize(540, 600))
				h.SetLocale("en")
				if q.Other {
					h.MustClick("Other")
				}
				h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, label)))
				client := h.TextInputState().Client
				for _, r := range "abc" {
					client.ReplaceText(nil, string(r))
				}
				if answer := st.Answer(0); answer != want {
					t.Fatalf("before next frame: answer=%q, want %q", answer, want)
				}
				if submit == "click" {
					h.MustClick("Submit")
				} else {
					if submit == "focused" {
						h.MustFocus("Submit")
					}
					h.Key(ui.Ctrl, ui.KeyEnter)
				}
				if visible := h.MustAccessByRole(ui.RoleTextField, label).Value; got != want || visible != "abc" || st.Answer(0) != want {
					t.Fatalf("submitted=%q answer=%q editor=%q, want %q and abc", got, st.Answer(0), visible, want)
				}
			})
		}
	}
}
