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

	// The active navigated item must be materialized in the virtualized window.
	var activeLabel string
	for _, label := range labels {
		if node, found := tt.AccessByRole(ui.RoleButton, label); found && node.Checked {
			activeLabel = label
			break
		}
	}
	if activeLabel == "" {
		t.Fatal("expected navigated row in large catalog to be rendered and selected")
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
	tt.Move(second.Bounds.X+second.Bounds.W/2, second.Bounds.Y+second.Bounds.H/2)
	tt.Frame()
	tt.Frame()
	if active, found := tt.AccessByRole(ui.RoleButton, "cmd-01"); !found || !active.Checked {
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
	tt.Frame()

	if _, found := tt.AccessByRole(ui.RoleButton, "cmd-00-renamed"); !found {
		t.Fatal("expected in-place item rename to invalidate completion ranking cache")
	}
	if _, found := tt.AccessByRole(ui.RoleButton, "cmd-09-pinned"); !found {
		t.Fatal("expected appended item to invalidate completion ranking cache")
	}
}
