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
	applyLaunchPage(s, false, "")
	if s.Mode != "home" {
		t.Fatalf("no flags yielded mode=%q, want home", s.Mode)
	}

	s = gallery.New()
	s.Mode = "home"
	applyLaunchPage(s, true, "")
	if s.Mode != "" || s.Code != btnEntry.Code {
		t.Fatalf("-buttons yielded mode=%q code=%q, want mode=\"\" code=%q", s.Mode, s.Code, btnEntry.Code)
	}

	s = gallery.New()
	s.Mode = "home"
	applyLaunchPage(s, true, "Input-01")
	if s.Mode != "" || s.Code != inputEntry.Code {
		t.Fatalf("-code yielded mode=%q code=%q, want mode=\"\" code=%q", s.Mode, s.Code, inputEntry.Code)
	}

	// Retired numeric pages and entry slugs are not resolved by -code.
	s = gallery.New()
	s.Mode = "home"
	applyLaunchPage(s, false, "86")
	if s.Code != "DesignFoundation-01" {
		t.Fatalf("numeric -code changed form to %q", s.Code)
	}
	applyLaunchPage(s, false, "button")
	if s.Code != "DesignFoundation-01" {
		t.Fatalf("entry slug -code changed form to %q", s.Code)
	}
}
