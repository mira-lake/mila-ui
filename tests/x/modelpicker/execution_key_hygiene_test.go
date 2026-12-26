package modelpicker_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

// Adversarial host IDs must stay distinct sibling keys: the Tester panics on
// any duplicate key under one parent.
func TestModelPickerAdversarialModelIDsKeepDistinctKeys(t *testing.T) {
	long := strings.Repeat("model-identifier-", 8)
	ids := []string{"editor", "", "bad\x00id", "~3-abc", "a|b", long + "1", long + "2", "模型"}
	var models []modelpicker.Model
	for i, id := range ids {
		models = append(models, modelpicker.Model{ID: id, Label: "Model " + string(rune('A'+i)), Provider: "P"})
	}
	state := &modelpicker.State{}
	modelID := ids[0]
	tt := testkit.NewToolbar(t, 820, 640, false, func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {

			modelpicker.Picker(state, modelpicker.Options{
				Models:        testkit.Fixed(models),
				ModelID:       func() string { return modelID },
				OnModelChange: func(id string) { modelID = id },
			})
		})
	})
	state.Open = true
	state.Refresh()
	tt.Frame()
	tt.Frame()
	for i := range ids {
		if _, ok := tt.AccessNamed("Model " + string(rune('A'+i))); !ok {
			t.Fatalf("model row %d missing from open picker", i)
		}
	}
}
