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
