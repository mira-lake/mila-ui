package composer_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestCompletionLargeCatalogVirtualizationAndNavigation(t *testing.T) {
	const total = 240
	labels := make([]string, 0, total)
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = make([]composer.CompletionItem, 0, total)
		for i := range total {
			cat := "file"
			label := fmt.Sprintf("src/file-%03d.go", i)
			if i < 20 {
				cat = "folder"
				label = fmt.Sprintf("src/dir-%03d/", i)
			}
			labels = append(labels, label)
			f.items = append(f.items, composer.CompletionItem{
				ID:         fmt.Sprintf("item-%03d", i),
				Trigger:    composer.TriggerMention,
				Category:   cat,
				Label:      label,
				ShortToken: label,
			})
		}
	})
	t.Cleanup(f.state.Close)

	click(t, tt, "Message composer")
	tt.Type("@")
	tt.Frame()

	// Virtualization must cap rendered row buttons far below the full 240-item catalog.
	renderedRows := 0
	for _, label := range labels {
		if _, found := tt.AccessByRole(ui.RoleButton, label); found {
			renderedRows++
		}
	}
	if renderedRows == 0 || renderedRows >= 80 {
		t.Fatalf("expected virtualized subset of 240 items, got %d rendered row buttons", renderedRows)
	}

	// Step down past the initial viewport to a deep item and commit with Enter.
	const steps = 65
	for range steps {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()

	// The active navigated item must be materialized in the virtualized window
	// with visible bounds inside the completion popup.
	popup, foundPopup := tt.AccessNamed("Completion suggestions")
	if !foundPopup {
		t.Fatal("expected completion popup in accessibility tree")
	}
	var activeLabel string
	var activeBounds ui.Rect
	for _, label := range labels {
		if node, found := tt.AccessByRole(ui.RoleButton, label); found && node.Selected {
			activeLabel = label
			activeBounds = node.Bounds
			break
		}
	}
	if activeLabel == "" {
		t.Fatal("expected navigated row in large catalog to be rendered and selected")
	}
	if activeBounds.H <= 0 || activeBounds.Y < popup.Bounds.Y-1 || activeBounds.Y+activeBounds.H > popup.Bounds.Y+popup.Bounds.H+1 {
		t.Fatalf("deep-scrolled active row %q bounds %+v lie outside popup bounds %+v", activeLabel, activeBounds, popup.Bounds)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	refs := f.state.References()
	if len(refs) != 1 || refs[0].Label != activeLabel {
		t.Fatalf("expected Enter to commit navigated row %q, got refs=%+v text=%q", activeLabel, refs, f.state.Text)
	}
}

func TestCompletionRankingCacheStabilityAndMutationInvalidation(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = make([]composer.CompletionItem, 0, 80)
		for i := range 80 {
			f.items = append(f.items, composer.CompletionItem{
				ID:         fmt.Sprintf("cmd-%02d", i),
				Trigger:    composer.TriggerCommand,
				Label:      fmt.Sprintf("cmd-%02d", i),
				ShortToken: fmt.Sprintf("cmd-%02d", i),
			})
		}
	})
	t.Cleanup(f.state.Close)

	click(t, tt, "Message composer")
	tt.Type("/cmd-0")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "cmd-00"); !ok {
		t.Fatal("expected cmd-00 in popup")
	}
	second, ok := tt.AccessByRole(ui.RoleButton, "cmd-01")
	if !ok {
		t.Fatal("expected cmd-01 in popup")
	}

	// Repeated frames and pointer hover must keep ranking stable without dropping rows.
	tt.MoveTo(ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if active, found := tt.AccessByRole(ui.RoleButton, "cmd-01"); !found || !active.Selected {
		t.Fatalf("expected hovered cmd-01 to stay active across repeated frames, got %+v (found=%v)", active, found)
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "cmd-00"); !found {
		t.Fatal("expected cmd-00 to remain present across repeated frames")
	}

	// In-place mutation of an item and slice append must invalidate the cache immediately.
	f.items[0].Label = "cmd-00-renamed"
	f.items[0].ShortToken = "cmd-00-renamed"
	f.items = append(f.items, composer.CompletionItem{
		ID:         "cmd-09-pinned",
		Trigger:    composer.TriggerCommand,
		Label:      "cmd-09-pinned",
		ShortToken: "cmd-09-pinned",
		Pinned:     true,
	})
	f.update()
	tt.Frame()

	if _, found := tt.AccessByRole(ui.RoleButton, "cmd-00-renamed"); !found {
		t.Fatal("expected in-place item rename to invalidate completion ranking cache")
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "cmd-09-pinned"); !found {
		t.Fatal("expected appended item to invalidate completion ranking cache")
	}
}

func TestCompletionRankCacheDoesNotAliasRetiredCatalog(t *testing.T) {
	initial := []composer.CompletionItem{
		{
			ID:             "model-alpha",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "Alpha Model",
			ShortToken:     "alpha",
			Variants:       []string{"fast", "deep"},
			DefaultVariant: "fast",
			Meta:           map[string]string{"tier": "active"},
		},
		{
			ID:         "model-beta",
			Trigger:    composer.TriggerEntity,
			Category:   "model",
			Label:      "Beta Model",
			ShortToken: "beta",
		},
	}
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = initial
	})
	t.Cleanup(f.state.Close)

	click(t, tt, "Message composer")
	tt.Type("#alpha")
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleButton, "fast"); !ok {
		t.Fatal("expected initial variant 'fast' in popup")
	}

	// Replace f.items with an equal deep copy, then mutate the retired original's
	// Variants slice and Meta map. The cache hit must still read owned snapshot data.
	replacement := []composer.CompletionItem{
		{
			ID:             "model-alpha",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "Alpha Model",
			ShortToken:     "alpha",
			Variants:       []string{"fast", "deep"},
			DefaultVariant: "fast",
			Meta:           map[string]string{"tier": "active"},
		},
		{
			ID:         "model-beta",
			Trigger:    composer.TriggerEntity,
			Category:   "model",
			Label:      "Beta Model",
			ShortToken: "beta",
		},
	}
	f.items = replacement
	f.update()
	initial[0].Variants[0] = "corrupted"
	initial[0].Meta["tier"] = "retired"

	tt.Frame()
	if _, found := tt.AccessByRole(ui.RoleButton, "corrupted"); found {
		t.Fatal("cached matches aliased retired catalog's mutated Variants slice")
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "fast"); !found {
		t.Fatal("expected active variant 'fast' to remain rendered")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	refs := f.state.References()
	if len(refs) != 1 || refs[0].Variant != "fast" || refs[0].Meta["tier"] != "active" {
		t.Fatalf("expected committed reference from owned snapshot, got refs=%+v", refs)
	}
}

func TestCompletionLargeCatalogStackedVariantsExactGeometry(t *testing.T) {
	const total = 55
	variants := []string{"standard-preview", "high-reasoning", "extended-thinking", "ultra-deep-context", "custom-fallback"}
	labels := make([]string, 0, total)
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = make([]composer.CompletionItem, 0, total)
		for i := range total {
			label := fmt.Sprintf("Model Variant %02d", i)
			labels = append(labels, label)
			f.items = append(f.items, composer.CompletionItem{
				ID:             fmt.Sprintf("model-%02d", i),
				Trigger:        composer.TriggerEntity,
				Category:       "model",
				Label:          label,
				ShortToken:     fmt.Sprintf("model-%02d", i),
				Variants:       append([]string(nil), variants...),
				DefaultVariant: variants[0],
			})
		}
	})
	t.Cleanup(f.state.Close)

	click(t, tt, "Message composer")
	tt.Type("#")
	tt.Frame()

	const steps = 46
	for range steps {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()
	tt.Frame()

	popup, foundPopup := tt.AccessNamed("Completion suggestions")
	if !foundPopup {
		t.Fatal("expected completion popup")
	}
	active, foundActive := tt.AccessByRole(ui.RoleButton, labels[steps])
	if !foundActive || !active.Selected {
		t.Fatalf("expected %q to be active after %d steps, got %+v (found=%v)", labels[steps], steps, active, foundActive)
	}
	if active.Bounds.H <= 0 || active.Bounds.Y < popup.Bounds.Y-1 || active.Bounds.Y+active.Bounds.H > popup.Bounds.Y+popup.Bounds.H+1 {
		t.Fatalf("stacked-variant active row bounds %+v lie outside popup bounds %+v", active.Bounds, popup.Bounds)
	}
	prev, foundPrev := tt.AccessByRole(ui.RoleButton, labels[steps-1])
	if !foundPrev {
		t.Fatalf("expected preceding stacked-variant row %q to be present", labels[steps-1])
	}
	if prev.Bounds.Y+prev.Bounds.H > active.Bounds.Y+0.5 {
		t.Fatalf("adjacent stacked-variant rows overlapped: prev=%+v active=%+v", prev.Bounds, active.Bounds)
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	refs := f.state.References()
	if len(refs) != 1 || refs[0].Label != labels[steps] {
		t.Fatalf("expected Enter to commit %q, got refs=%+v", labels[steps], refs)
	}
}
