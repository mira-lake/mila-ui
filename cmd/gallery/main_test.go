package main

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

func TestApplyLaunchPageUsesCatalogLookup(t *testing.T) {
	btnEntry, ok := gallery.LookupCatalogCode("Button-01")
	if !ok {
		t.Fatal("Button-01 missing from gallery catalog")
	}
	inputEntry, ok := gallery.LookupCatalogCode("Input-01")
	if !ok {
		t.Fatal("Input-01 missing from gallery catalog")
	}

	s := gallery.New()
	s.ComponentsOnly = true
	s.Mode = "home"
	applyLaunchPage(s, false, -1, "")
	if s.Mode != "home" {
		t.Fatalf("no flags yielded mode=%q, want home", s.Mode)
	}

	s = gallery.New()
	s.Mode = "home"
	applyLaunchPage(s, true, -1, "")
	if s.Mode != "" || s.Page != btnEntry.Index {
		t.Fatalf("-buttons yielded mode=%q page=%d, want mode=\"\" page=%d", s.Mode, s.Page, btnEntry.Index)
	}

	s = gallery.New()
	s.Mode = "home"
	applyLaunchPage(s, true, btnEntry.Index, "Input-01")
	if s.Mode != "" || s.Page != inputEntry.Index {
		t.Fatalf("-code yielded mode=%q page=%d, want mode=\"\" page=%d", s.Mode, s.Page, inputEntry.Index)
	}
}
