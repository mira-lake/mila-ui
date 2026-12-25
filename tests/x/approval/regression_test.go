package approval_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestMultiSelectWithoutOtherShowsUnmatchedRecordedAnswer(t *testing.T) {
	var st approval.State
	st.SetAnswer(0, `["Alpha","CustomUnknown"]`)
	st.SetOpen(true)

	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{{
				Header:      "Targets",
				MultiSelect: true,
				Other:       false,
				Options: []approval.Option{
					{Label: "Alpha"},
					{Label: "Beta"},
				},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	alpha := h.MustAccessByRole(ui.RoleCheckBox, "Alpha")
	if !alpha.Checked {
		t.Fatal("expected Alpha to be checked")
	}
	if !h.HasText(`["Alpha","CustomUnknown"]`) {
		t.Fatalf("unmatched recorded answer was hidden from UI; texts=%v", h.Texts())
	}

	// Clearing the unmatched label removes the recorded-answer row.
	st.SetAnswer(0, `["Alpha"]`)
	h.Frame()
	if h.HasText(`["Alpha"]`) {
		t.Fatalf("matched-only answer should not show recorded-answer row; texts=%v", h.Texts())
	}

	// Restoring an unmatched label brings the recorded-answer row back.
	st.SetAnswer(0, `["Beta","ExtraLabel"]`)
	h.Frame()
	if !h.HasText(`["Beta","ExtraLabel"]`) {
		t.Fatalf("updated unmatched answer did not show recorded-answer row; texts=%v", h.Texts())
	}
}
