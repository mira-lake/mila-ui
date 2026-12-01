package gallery

import (
	"embed"
	"io/fs"
	"path"
	"strings"
	"sync"
)

//go:embed agent_guides_gen/*.md
var embeddedAgentGuidesFS embed.FS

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
		pkgs, extended, body := parseAgentGuideFrontmatter(string(raw))
		guides[slug] = agentGuide{
			Slug:     slug,
			Packages: pkgs,
			Extended: extended,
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

func parseAgentGuideFrontmatter(raw string) (packages []string, extended bool, body string) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	if !strings.HasPrefix(raw, "---\n") {
		return nil, false, strings.TrimSpace(raw)
	}
	rest := raw[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(rest, "\n---") {
			end = len(rest) - len("\n---")
			body = ""
		} else {
			return nil, false, strings.TrimSpace(raw)
		}
	} else {
		body = strings.TrimSpace(rest[end+len("\n---\n"):])
	}
	header := rest[:end]
	for line := range strings.SplitSeq(header, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "extended":
			extended = val == "true"
		case "packages":
			packages = parseFrontmatterStringList(val)
		}
	}
	return packages, extended, body
}

func parseFrontmatterStringList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	if inner == "" {
		return nil
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		item = strings.Trim(item, `"'`)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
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

// agentGuideFallbackPackages supplies package hints for slugs whose guide
// markdown has not been authored yet.
var agentGuideFallbackPackages = map[string][]string{
	"action-cluster":       {"ui/actioncluster"},
	"annotation":           {"ui/annotation"},
	"area-chart":           {"ui/chart"},
	"badge":                {"ui/badge"},
	"bar-chart":            {"ui/chart"},
	"breadcrumb":           {"ui/breadcrumb"},
	"button":               {"ui/button"},
	"calendar":             {"ui/calendar"},
	"checkbox":             {"ui/checkbox"},
	"checkbox-cards":       {"ui/checkboxcard"},
	"checklist":            {"ui/checklist"},
	"code-block":           {"ui/codeblock"},
	"code-editor":          {"ui/codeeditor"},
	"color-picker":         {"ui/colorpicker"},
	"command-palette":      {"ui/commandpalette"},
	"compare":              {"ui/compare"},
	"composer":             {"ui/composer"},
	"context-meter":        {"ui/meter"},
	"date-reel":            {"ui/calendar"},
	"descriptions":         {"ui/descriptions"},
	"design-foundation":    {"ui/theme"},
	"dialog":               {"ui/surface"},
	"diff-stats":           {"ui/diffviewer"},
	"diff-viewer":          {"ui/diffviewer"},
	"divider":              {"ui/divider"},
	"drawer":               {"ui/surface"},
	"dropzone":             {"ui/dropzone"},
	"editable-text":        {"ui/editabletext"},
	"env-editor":           {"ui/enveditor"},
	"expandable-card":      {"ui/card"},
	"expandable-text":      {"ui/expandabletext"},
	"file-tree":            {"ui/filetree"},
	"filter":               {"ui/filter"},
	"floating-panel":       {"ui/floatingpanel"},
	"gauge":                {"ui/gauge"},
	"heatmap":              {"ui/heatmap"},
	"helptip":              {"ui/helptip"},
	"hover-card":           {"ui/hovercard"},
	"icon-picker":          {"ui/iconpicker"},
	"icons":                {"ui/icons", "ui/icons/brands"},
	"image-viewer":         {"ui/imageviewer"},
	"inline-edit":          {"ui/inlineedit"},
	"input":                {"ui/input"},
	"keybindings-settings": {"ui/shortcut", "ui/settings"},
	"line-chart":           {"ui/chart"},
	"link":                 {"ui/link"},
	"list":                 {"ui/list"},
	"machine-view":         {"ui/machineview"},
	"markdown":             {"ui/markdown"},
	"menu":                 {"ui/menu"},
	"menubar":              {"ui/menubar"},
	"message-nav":          {"ui/messagenav"},
	"model-selector":       {"ui/composer", "ui/slider"},
	"notification":         {"ui/notification"},
	"notification-center":  {"ui/notificationcenter"},
	"page-transition":      {"ui/pagetransition"},
	"panel-reveal":         {"ui/motion"},
	"path-picker":          {"ui/pathpicker"},
	"picker":               {"ui/picker"},
	"pie-chart":            {"ui/chart"},
	"progress-ring":        {"ui/progressring"},
	"project-navigation":   {"ui/sidebar", "ui/hovercard", "ui/status"},
	"quota-pool":           {"ui/quotapool"},
	"radio-cards":          {"ui/radiocard"},
	"recorder":             {"ui/recorder"},
	"reorder-list":         {"ui/reorderlist"},
	"scroll-progress":      {"ui/scrollprogress"},
	"search-results":       {"ui/searchresults"},
	"segmented":            {"ui/segmented"},
	"selection-bar":        {"ui/selectionbar"},
	"send-button":          {"ui/button"},
	"session-status":       {"ui/status"},
	"settings":             {"ui/settings"},
	"shortcut":             {"ui/shortcut"},
	"sidebar":              {"ui/sidebar"},
	"skeleton":             {"ui/skeleton"},
	"slider":               {"ui/slider"},
	"sparkline":            {"ui/chart"},
	"speech-bubble":        {"ui/speechbubble"},
	"spinner":              {"ui/spinner"},
	"split":                {"ui/split"},
	"spoiler":              {"ui/spoiler"},
	"status-bar":           {"ui/status"},
	"status-indicator":     {"ui/status"},
	"stepper":              {"ui/stepper"},
	"surface":              {"ui/surface"},
	"table":                {"ui/table"},
	"table-of-contents":    {"ui/tableofcontents"},
	"tabs":                 {"ui/tabs"},
	"tag":                  {"ui/tag"},
	"tag-input":            {"ui/taginput"},
	"task-card":            {"ui/taskcard"},
	"task-monitor":         {"ui/taskmonitor"},
	"terrain":              {"ui/terrain"},
	"text-diff":            {"ui/textdiff"},
	"text-motion":          {"ui/motion"},
	"textarea":             {"ui/textarea"},
	"thread-info":          {"ui/card", "ui/list"},
	"timer":                {"ui/timer"},
	"toggle":               {"ui/toggle"},
	"toggle-group":         {"ui/button"},
	"tool-call":            {"ui/card"},
	"toolbar":              {"ui/toolbar"},
	"tree-table":           {"ui/treetable"},
	"turn-changes":         {"ui/diffviewer"},
	"usage-meter":          {"ui/meter"},
	"working":              {"ui/working"},
}
