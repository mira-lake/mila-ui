package gallery

import (
	"embed"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

//go:embed agent_guides_gen/*.md
var embeddedAgentGuidesFS embed.FS

// agentGuideFallbackPackages aliases the single canonical slug -> packages
// mapping shared across Gallery, MCP, and architecture gates.
var agentGuideFallbackPackages = catalogref.CanonicalGuidePackages

type agentGuide struct {
	Slug     string
	Packages []string
	Extended bool
	Body     string
}

var agentGuideIndex = sync.OnceValue(func() map[string]agentGuide {
	entries, err := fs.ReadDir(embeddedAgentGuidesFS, "agent_guides_gen")
	if err != nil {
		return nil
	}
	guides := make(map[string]agentGuide, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".md" {
			continue
		}
		raw, err := fs.ReadFile(embeddedAgentGuidesFS, "agent_guides_gen/"+entry.Name())
		if err != nil {
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		meta, body, err := catalogref.ParseRegisteredGuide(slug, raw)
		if err != nil {
			continue
		}
		guides[slug] = agentGuide{
			Slug:     slug,
			Packages: meta.Packages,
			Extended: meta.Extended,
			Body:     body,
		}
	}
	return guides
})

func lookupAgentGuide(slug string) (agentGuide, bool) {
	if slug == "" {
		return agentGuide{}, false
	}
	g, ok := agentGuideIndex()[slug]
	return g, ok
}

func formatAgentGuidePackages(packages []string) string {
	if len(packages) == 1 {
		return "**Package:** `" + packages[0] + "`"
	}
	var b strings.Builder
	b.WriteString("**Packages:** ")
	for i, pkg := range packages {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('`')
		b.WriteString(pkg)
		b.WriteByte('`')
	}
	return b.String()
}

// formatAgentGuidePayload builds the exact English Markdown payload shared by
// both the expanded Agent Guide reader and the Copy button.
func formatAgentGuidePayload(entry CatalogEntry) string {
	route := "#components/" + entry.Code
	if g, ok := lookupAgentGuide(entry.Guide); ok {
		var header strings.Builder
		header.WriteString("**Form:** `")
		header.WriteString(entry.Code)
		header.WriteString("`")
		if len(g.Packages) > 0 {
			header.WriteString(" · ")
			header.WriteString(formatAgentGuidePackages(g.Packages))
		}
		header.WriteString(" · **Route:** `")
		header.WriteString(route)
		header.WriteString("`")
		if g.Body == "" {
			return header.String()
		}
		return header.String() + "\n\n" + g.Body
	}
	pkgs := agentGuideFallbackPackages[entry.Guide]
	var b strings.Builder
	b.WriteString("**Form:** `")
	b.WriteString(entry.Code)
	b.WriteString("`")
	if len(pkgs) > 0 {
		b.WriteString(" · ")
		b.WriteString(formatAgentGuidePackages(pkgs))
	}
	b.WriteString(" · **Route:** `")
	b.WriteString(route)
	b.WriteString("`\n\n")
	if len(pkgs) > 0 {
		b.WriteString("Guide not yet generated for `")
		b.WriteString(entry.Guide)
		b.WriteString("`; use `go doc ./")
		b.WriteString(pkgs[0])
		b.WriteString("` or `mila-ui-mcp` for API details.")
	} else {
		b.WriteString("Guide not yet generated; use `mila-ui-mcp` for API details.")
	}
	return b.String()
}
