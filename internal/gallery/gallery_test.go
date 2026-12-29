package gallery

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func galleryPixel(v float32) int { return int(math.Round(float64(v))) }

func requireNameTooltip(t *testing.T, tt *ui.Tester, a ui.AccessInfo) {
	t.Helper()
	if a.Name == "" || a.Description != "" {
		t.Fatalf("expected a single accessible name without a repeated description: %+v", a)
	}
	tt.MoveTo(ui.Point{})
	tt.MoveTo(a.Bounds.Center())
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, a.Name); !ok || tip.Offscreen || tip.Bounds.Empty() {
		t.Fatalf("missing visible tooltip %q on hover: %+v", a.Name, tip)
	}
	tt.MoveTo(ui.Point{})
}

func shot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_EVIDENCE")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogStableAndUsable(t *testing.T) {
	entries := Catalog()
	if len(entries) != expectedCatalogForms {
		t.Fatalf("unexpected active catalog count: %d", len(entries))
	}
	for i, e := range entries {
		if e.Legacy {
			t.Fatalf("retired legacy entry remained in active catalog: %s", e.Code)
		}
		if e.slot != i {
			t.Errorf("slot mismatch at position %d: code=%s slot=%d", i, e.Code, e.slot)
		}
		if filepath.Base(e.sourceFile) != e.sourceFile || filepath.Ext(e.sourceFile) != ".go" {
			t.Errorf("%s has invalid source file %q", e.Code, e.sourceFile)
		}
		if info, err := os.Stat(e.sourceFile); err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s source %q: %v", e.Code, e.sourceFile, err)
		}
		if len(SearchCatalog(e.Name, "")) == 0 {
			t.Errorf("missing name %q", e.Name)
		}
	}
	if defaultCatalogCode != entries[0].Code {
		t.Fatalf("defaultCatalogCode = %q, want %q", defaultCatalogCode, entries[0].Code)
	}
	entries[0].Name = "changed"
	if Catalog()[0].Name == "changed" {
		t.Fatal("metadata escaped")
	}
}

func TestHostCloseRejectsQueuedCallbacks(t *testing.T) {
	s := New()
	var queue []func()
	s.ConfigureHost(func(fn func()) { queue = append(queue, fn) })
	ran := false
	s.publish(func() { ran = true })
	s.Close()
	s.Close()
	for _, fn := range queue {
		fn()
	}
	if ran {
		t.Fatal("late window callback ran after Close")
	}
}

func mustClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
