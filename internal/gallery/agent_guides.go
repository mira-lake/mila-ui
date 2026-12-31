package gallery

import (
	"embed"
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

type agentGuideSlot struct {
	once  sync.Once
	guide agentGuide
	ok    bool
}

// agentGuideSlots is bounded to the canonical registered slug table so lookup
// caches parsed embedded guides lazily per slug without caching arbitrary keys.
var agentGuideSlots = sync.OnceValue(func() map[string]*agentGuideSlot {
	slots := make(map[string]*agentGuideSlot, len(agentGuideFallbackPackages))
	for slug := range agentGuideFallbackPackages {
		slots[slug] = &agentGuideSlot{}
	}
	return slots
})

func lookupAgentGuide(slug string) (agentGuide, bool) {
	slot := agentGuideSlots()[slug]
	if slot == nil {
		return agentGuide{}, false
	}
	slot.once.Do(func() {
		raw, err := embeddedAgentGuidesFS.ReadFile("agent_guides_gen/" + slug + ".md")
		if err != nil {
			return
		}
		meta, body, err := catalogref.ParseRegisteredGuide(slug, raw)
		if err != nil {
			return
		}
		pkgs := meta.Packages[:len(meta.Packages):len(meta.Packages)]
		slot.guide = agentGuide{Slug: slug, Packages: pkgs, Extended: meta.Extended, Body: body}
		slot.ok = true
	})
	return slot.guide, slot.ok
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
		header.WriteString("\n\n" + g.Body)
		for _, slug := range entry.relatedGuides {
			if related, ok := lookupAgentGuide(slug); ok {
				header.WriteString("\n\n" + related.Body)
			}
		}
		return header.String()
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
