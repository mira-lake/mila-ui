package architecture_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicSnippetTypecheckFixtures(t *testing.T) {
	idx := loadPublicUITypeIndex(t)

	validMD := "# Buttons\n\n" +
		"```go\n" +
		"import (\n" +
		"\t\"github.com/egoist/mygo/ui\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/button\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/icons\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/input\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/prop\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/settings\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/theme\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/meter\"\n" +
		"\t\"github.com/mira-lake/mila-ui/x/contextmeter\"\n" +
		")\n" +
		"```\n\n" +
		"Inline `meter.UsageColor(tok, 0)` and `contextmeter.ContextUsage(read, expanded)` are valid.\n\n" +
		"```go\n" +
		"button.Button(\"Save\", button.Options{\n" +
		"\tStyle: button.Style{Variant: button.Primary},\n" +
		"\tIcon:  icons.Plus,\n" +
		"})\n" +
		"button.Button(prop.Str(\"Save\"), button.Options{})\n" +
		"settings.Section(settings.SectionOptions{\n" +
		"\tTitle: prop.Str(\"General\"),\n" +
		"\tDescription: func() string { return \"Details\" },\n" +
		"}, func(s *settings.Scope) {\n" +
		"\ts.Row(settings.RowOptions{Title: prop.Str(\"Auto save\")}, func() {})\n" +
		"})\n" +
		"tok := theme.TokensOf().Get()\n" +
		"_ = tok.Surface.Canvas\n" +
		"_ = theme.WithAlpha8(tok.Surface.Canvas, 255)\n" +
		"_ = theme.WithAlpha8(tok.Surface.Canvas, 255/2)\n" +
		"_ = contextmeter.ContextPercentColor(tok, contextmeter.ContextSnapshot{})\n" +
		"_ = meter.UsageColor(tok, 1)\n" +
		"elapsed := 30.0\n" +
		"meter.CapacityReading(95.8, 100.0, meter.CapacityReadingOptions{\n" +
		"\tLabel: prop.Str(\"Weekly\"),\n" +
		"\tBar: meter.CapacityBarOptions{Reference: func() *float64 { return &elapsed }},\n" +
		"})\n" +
		"input.StyleInput(ui.TextInput(draft)).Label(\"Note\")\n" +
		"const height, offset = 460, 20\n" +
		"_ = meter.CapacityReading(height, offset, meter.CapacityReadingOptions{Label: prop.Str(\"Ok\")})\n" +
		"order := ui.NewSignal(ui.SortOrder{})\n" +
		"by := order.Get()\n" +
		"_ = by.Column\n" +
		"layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)\n" +
		"_ = layoutSig\n" +
		"```\n"
	if errs := checkMarkdownDocumentSnippets("docs/components/sample.md", validMD, idx); len(errs) != 0 {
		t.Fatalf("valid markdown snippet rejected: %v", errs)
	}

	// Regression: local unresolved parameter type in a func type must return untyped nil
	// rather than a typed-nil *types.Signature boxed inside types.Type.
	localFuncTypeMD := "```go\n" +
		"import \"github.com/mira-lake/mila-ui/ui/button\"\n" +
		"```\n\n" +
		"```go\n" +
		"type Host struct{}\n" +
		"var cb func(Host) = nil\n" +
		"var _ button.Options\n" +
		"_ = cb\n" +
		"```\n"
	if errs := checkMarkdownDocumentSnippets("docs/components/localfunc.md", localFuncTypeMD, idx); len(errs) != 0 {
		t.Fatalf("local func type snippet rejected: %v", errs)
	}

	invalidMD := "# Broken\n\n" +
		"```go\n" +
		"import (\n" +
		"\t\"github.com/egoist/mygo/ui\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/button\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/settings\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/theme\"\n" +
		"\t\"github.com/mira-lake/mila-ui/ui/meter\"\n" +
		"\t\"github.com/mira-lake/mila-ui/x/contextmeter\"\n" +
		")\n" +
		"```\n\n" +
		"Broken inline `UsageColor(index)` and `meter.UsageColor(ui.Current().Theme(), index)`.\n\n" +
		"```go\n" +
		"button.Button(\"Save\", button.Options{NoSuchField: true})\n" +
		"button.Button(\"Save\", button.Options{}, \"extraArg\")\n" +
		"button.Button(42, button.Options{})\n" +
		"button.Button[string, int](\"Save\", button.Options{})\n" +
		"button.NoSuchConstructor()\n" +
		"tok := theme.TokensOf().Get()\n" +
		"_ = tok.NoSuchToken\n" +
		"_ = theme.WithAlpha8(tok.Surface.Canvas, 300)\n" +
		"_ = 1 / \"x\"\n" +
		"_ = contextmeter.ContextPercentColor(*tok, contextmeter.ContextSnapshot{})\n" +
		"settings.Section(settings.SectionOptions{Title: \"General\"}, func(*settings.Scope) {})\n" +
		"```\n"
	errs := checkMarkdownDocumentSnippets("docs/components/broken.md", invalidMD, idx)
	joined := strings.Join(errs, "\n")
	for _, want := range []string{
		`no exported struct field "NoSuchField"`,
		`has 3 arg(s), want 2`,
		`does not satisfy ui.StringValue`,
		`call to button.Button has 2 type arg(s), want 1`,
		`unknown exported symbol button.NoSuchConstructor`,
		`no exported method or field "NoSuchToken"`,
		`cannot use untyped int as uint8 in argument 2 to theme.WithAlpha8`,
		`cannot use theme.Tokens as *theme.Tokens in argument 1 to contextmeter.ContextPercentColor`,
		`cannot use untyped string as prop.Text in struct field settings.SectionOptions.Title`,
		`call to meter.UsageColor has 1 arg(s), want 2`,
		`cannot use *ui.Theme as *theme.Tokens in argument 1 to meter.UsageColor`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected snippet error containing %q, got:\n%s", want, joined)
		}
	}

	// Non-library snippets (e.g. plain Go without ui/*/x/*) must be ignored cleanly.
	nonLibMD := "```go\nfmt.Println(\"hello\")\n```\n"
	if errs := checkMarkdownDocumentSnippets("docs/components/plain.md", nonLibMD, idx); len(errs) != 0 {
		t.Fatalf("non-library snippet should be skipped, got: %v", errs)
	}
}

func TestPublicPackageTriadParityFixtures(t *testing.T) {
	tmp := t.TempDir()
	writeFile := func(rel, content string) {
		t.Helper()
		full := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFile("ui/alpha/doc.go", "package alpha\n")
	writeFile("ui/beta/view.go", "package beta\n") // no doc.go — must still be discovered
	writeFile("ui/gamma/view.go", "package gamma\n")
	writeFile("ui/prop/doc.go", "package prop\n")
	writeFile("ui/beta/testdata/sample.go", "package testdata\n")
	writeFile("docs/components/alpha.md", "# Alpha\n")
	writeFile(skillDirectory+"/references/components/alpha.md", "---\npackages: [\"ui/alpha\"]\n---\n# Alpha\n")
	writeFile("examples/alpha/alpha.go", "package alphaex\nimport _ \""+modulePath+"/ui/alpha\"\n")
	writeFile("examples/beta/beta.go", "package betaex\nimport _ \"fmt\"\n")

	pkgs, err := discoverPublicPackages(tmp)
	if err != nil {
		t.Fatal(err)
	}
	wantPkgs := []string{"ui/alpha", "ui/beta", "ui/gamma", "ui/prop"}
	if strings.Join(pkgs, ",") != strings.Join(wantPkgs, ",") {
		t.Fatalf("discoverPublicPackages = %v, want %v", pkgs, wantPkgs)
	}
	triadMap := map[string]packageTriadEntry{
		"ui/alpha": {docsSlug: "alpha", skillSlug: "alpha", examplesDir: "alpha"},
		"ui/beta":  {docsSlug: "missing-doc", skillSlug: "alpha", examplesDir: "beta"},
		"ui/stale": {docsSlug: "alpha", skillSlug: "alpha", examplesDir: "alpha"},
	}
	exempt := map[string]string{
		"ui/prop": "shared prop aliases",
	}
	guides := map[string][]string{
		"alpha": {"ui/alpha"},
	}

	counts, details, hardErrors := evaluatePackageTriadParity(tmp, pkgs, triadMap, exempt, guides)
	if counts["ui/alpha"] != 0 {
		t.Errorf("complete triad ui/alpha got count %d (%v), want 0", counts["ui/alpha"], details["ui/alpha"])
	}
	if counts["ui/prop"] != 0 {
		t.Errorf("exempt ui/prop got count %d, want 0", counts["ui/prop"])
	}
	// ui/beta misses doc file, skill claim, and example import => 3 ratcheted gaps.
	if counts["ui/beta"] != 3 {
		t.Errorf("incomplete ui/beta got count %d (%v), want 3", counts["ui/beta"], details["ui/beta"])
	}
	// ui/gamma is completely unmapped => hard error (never swallowed by ratchet counts).
	if counts["ui/gamma"] != 0 {
		t.Errorf("unmapped ui/gamma should be hard error, not ratchet count %d", counts["ui/gamma"])
	}
	joinedHard := strings.Join(hardErrors, "\n")
	for _, want := range []string{
		"missing publicPackageTriadMap entry: ui/gamma",
		"stale publicPackageTriadMap entry: ui/stale",
	} {
		if !strings.Contains(joinedHard, want) {
			t.Errorf("hardErrors missing %q, got:\n%s", want, joinedHard)
		}
	}
}
