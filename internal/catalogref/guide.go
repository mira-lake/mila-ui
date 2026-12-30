package catalogref

import (
	"fmt"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// GuideSlugPattern matches canonical lowercase kebab-case component guide slugs.
var GuideSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var guidePackagePattern = regexp.MustCompile(`^(?:ui|x)(?:/[a-z_][a-z0-9_]*)+$`)

// GuideMeta holds the validated YAML frontmatter of one component guide.
type GuideMeta struct {
	Packages []string
	Extended bool
}

// ParseGuide strictly parses a component guide's YAML frontmatter and returns
// its metadata plus the trimmed English Markdown body (without frontmatter).
// Both flow lists (packages: ["ui/a", "ui/b"]) and YAML block lists beneath
// packages: are supported; empty items, malformed quotes, duplicate/unknown
// keys, indented top-level keys, inconsistent list indentation, invalid
// package paths, CRLF line endings, and empty bodies are rejected.
func ParseGuide(slug string, data []byte) (GuideMeta, string, error) {
	if !GuideSlugPattern.MatchString(slug) {
		return GuideMeta{}, "", fmt.Errorf("invalid guide slug %q", slug)
	}
	if !utf8.Valid(data) {
		return GuideMeta{}, "", fmt.Errorf("guide %q is not valid UTF-8", slug)
	}
	raw := string(data)
	if strings.ContainsRune(raw, '\r') {
		return GuideMeta{}, "", fmt.Errorf("guide %q must use LF line endings", slug)
	}
	if !strings.HasPrefix(raw, "---\n") {
		return GuideMeta{}, "", fmt.Errorf("guide %q is missing YAML frontmatter", slug)
	}
	rest := raw[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return GuideMeta{}, "", fmt.Errorf("guide %q has unterminated YAML frontmatter", slug)
	}
	header := rest[:end]
	body := strings.TrimSpace(rest[end+len("\n---\n"):])
	if body == "" {
		return GuideMeta{}, "", fmt.Errorf("guide %q has an empty body", slug)
	}

	var meta GuideMeta
	var sawPackages, sawExtended bool
	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.TrimRightFunc(lines[i], unicode.IsSpace) != trimmed {
			return GuideMeta{}, "", fmt.Errorf("guide %q has indented frontmatter key %q", slug, trimmed)
		}
		key, val, ok := strings.Cut(trimmed, ":")
		if !ok || (val != "" && val[0] != ' ' && val[0] != '\t') {
			return GuideMeta{}, "", fmt.Errorf("guide %q has invalid frontmatter line %q", slug, trimmed)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "packages":
			if sawPackages {
				return GuideMeta{}, "", fmt.Errorf("guide %q declares duplicate packages frontmatter", slug)
			}
			sawPackages = true
			if val == "" {
				indent := -1
				for i+1 < len(lines) {
					nextLine := lines[i+1]
					nextTrimmed := strings.TrimSpace(nextLine)
					if nextTrimmed == "" || strings.HasPrefix(nextTrimmed, "#") {
						i++
						continue
					}
					if nextTrimmed != "-" && !strings.HasPrefix(nextTrimmed, "- ") {
						break
					}
					itemLine := strings.TrimLeft(nextLine, " ")
					width := len(nextLine) - len(itemLine)
					if !strings.HasPrefix(itemLine, "-") || (indent >= 0 && width != indent) {
						return GuideMeta{}, "", fmt.Errorf("guide %q has inconsistent packages list indentation", slug)
					}
					indent = width
					i++
					rawItem := ""
					if len(nextTrimmed) > 1 {
						rawItem = strings.TrimSpace(nextTrimmed[1:])
					}
					item, err := parseYAMLScalar(rawItem)
					if err != nil {
						return GuideMeta{}, "", fmt.Errorf("guide %q frontmatter packages: %w", slug, err)
					}
					meta.Packages = append(meta.Packages, item)
				}
			} else {
				pkgs, err := parseYAMLFlowList(val)
				if err != nil {
					return GuideMeta{}, "", fmt.Errorf("guide %q frontmatter packages: %w", slug, err)
				}
				meta.Packages = pkgs
			}
		case "extended":
			if sawExtended {
				return GuideMeta{}, "", fmt.Errorf("guide %q declares duplicate extended frontmatter", slug)
			}
			sawExtended = true
			switch val {
			case "true":
				meta.Extended = true
			case "false":
				meta.Extended = false
			default:
				return GuideMeta{}, "", fmt.Errorf("guide %q frontmatter extended must be true or false", slug)
			}
		default:
			return GuideMeta{}, "", fmt.Errorf("guide %q has unknown frontmatter key %q", slug, key)
		}
	}

	if !sawPackages || len(meta.Packages) == 0 {
		return GuideMeta{}, "", fmt.Errorf("guide %q frontmatter must list at least one public package", slug)
	}
	seen := make(map[string]bool, len(meta.Packages))
	for _, pkg := range meta.Packages {
		if !validGuidePackage(pkg) {
			return GuideMeta{}, "", fmt.Errorf("guide %q has invalid package %q", slug, pkg)
		}
		if seen[pkg] {
			return GuideMeta{}, "", fmt.Errorf("guide %q repeats package %q", slug, pkg)
		}
		seen[pkg] = true
	}
	return meta, body, nil
}

func validGuidePackage(pkg string) bool {
	if !guidePackagePattern.MatchString(pkg) {
		return false
	}
	for part := range strings.SplitSeq(pkg, "/") {
		if part == "_" || token.IsKeyword(part) {
			return false
		}
	}
	return true
}

func parseYAMLFlowList(raw string) ([]string, error) {
	if !strings.HasPrefix(raw, "[") || !strings.HasSuffix(raw, "]") {
		return nil, fmt.Errorf("expected a list like [\"ui/button\"]")
	}
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	if inner == "" {
		return nil, fmt.Errorf("package list cannot be empty")
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item, err := parseYAMLScalar(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func parseYAMLScalar(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty list entry")
	}
	first := raw[0]
	last := raw[len(raw)-1]
	if first == '"' || first == '\'' || last == '"' || last == '\'' {
		if len(raw) < 2 || first != last {
			return "", fmt.Errorf("malformed quotes in %q", raw)
		}
		inner := raw[1 : len(raw)-1]
		if strings.ContainsRune(inner, rune(first)) {
			return "", fmt.Errorf("unexpected quote inside %q", raw)
		}
		raw = inner
	}
	if raw == "" {
		return "", fmt.Errorf("empty list entry")
	}
	if strings.ContainsAny(raw, " \t\"'[]") {
		return "", fmt.Errorf("invalid scalar %q", raw)
	}
	return raw, nil
}

// CanonicalGuidePackages is the single authoritative mapping from every
// canonical component guide slug to its claimed public ui/... and experimental
// x/... packages. Treat the map and its slices as read-only. Use
// CanonicalPackagesFor to obtain a mutable copy for one slug.
var CanonicalGuidePackages = map[string][]string{
	"action-cluster":       {"ui/actioncluster"},
	"backdrop":             {"ui/backdrop"},
	"annotation":           {"ui/annotation"},
	"appearance":           {"ui/appearance"},
	"area-chart":           {"ui/chart"},
	"badge":                {"ui/badge"},
	"bar-chart":            {"ui/chart"},
	"breadcrumb":           {"ui/breadcrumb"},
	"button":               {"ui/button", "ui/slideconfirm", "ui/undobutton", "ui/holdbutton", "ui/pixelbutton"},
	"calendar":             {"ui/calendar"},
	"changes-panel":        {"x/changespanel"},
	"checkbox":             {"ui/checkbox"},
	"checkbox-cards":       {"ui/checkboxcard"},
	"checklist":            {"ui/checklist"},
	"code-block":           {"ui/codeblock"},
	"code-editor":          {"ui/codeeditor"},
	"color-picker":         {"ui/colorpicker"},
	"command-palette":      {"ui/commandpalette"},
	"compare":              {"ui/compare"},
	"composer":             {"x/composer"},
	"context-meter":        {"x/contextmeter"},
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
	"goal":                 {"x/goal"},
	"file-panel":           {"x/filepanel"},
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
	"inline-edit":          {"x/inlineedit"},
	"input":                {"ui/input", "ui/numberinput", "ui/codeinput", "ui/floatinput"},
	"keybindings-settings": {"ui/keybindings"},
	"line-chart":           {"ui/chart"},
	"link":                 {"ui/link"},
	"list":                 {"ui/list"},
	"machine-view":         {"x/machineview"},
	"markdown":             {"ui/markdown"},
	"markdown-editor":      {"ui/markdowneditor"},
	"menu":                 {"ui/menu"},
	"menubar":              {"ui/menubar"},
	"message-nav":          {"x/messagenav"},
	"model-selector":       {"x/modelpicker"},
	"notification":         {"ui/notification"},
	"notification-center":  {"ui/notificationcenter"},
	"page-transition":      {"ui/pagetransition"},
	"panel-reveal":         {"ui/motion"},
	"path-picker":          {"ui/pathpicker"},
	"picker":               {"ui/picker"},
	"pie-chart":            {"ui/chart"},
	"progress-ring":        {"ui/progressring"},
	"project-navigation":   {"x/sidebar", "ui/hovercard", "x/session"},
	"quota-pool":           {"x/quotapool"},
	"radio-cards":          {"ui/radiocard"},
	"recorder":             {"ui/recorder"},
	"reorder-list":         {"ui/reorderlist"},
	"scroll-progress":      {"ui/scrollprogress"},
	"search-results":       {"ui/searchresults"},
	"segmented":            {"ui/segmented"},
	"selection-bar":        {"ui/selectionbar"},
	"send-button":          {"x/sendbutton"},
	"session-canvas":       {"x/sessioncanvas"},
	"session-status":       {"x/session"},
	"settings":             {"ui/settings"},
	"shell":                {"x/shell"},
	"shortcut":             {"ui/shortcut"},
	"sidebar":              {"x/sidebar"},
	"skeleton":             {"ui/skeleton"},
	"slider":               {"ui/slider"},
	"sparkline":            {"ui/chart"},
	"speech-bubble":        {"x/speechbubble"},
	"spinner":              {"ui/spinner"},
	"split":                {"ui/split"},
	"spoiler":              {"ui/spoiler"},
	"status-bar":           {"ui/statusbar"},
	"status-indicator":     {"ui/status"},
	"stepper":              {"ui/stepper"},
	"surface":              {"ui/surface"},
	"table":                {"ui/table"},
	"table-of-contents":    {"ui/tableofcontents"},
	"tabs":                 {"ui/tabs"},
	"tag":                  {"ui/tag"},
	"tag-input":            {"ui/taginput"},
	"task-card":            {"x/taskcard"},
	"task-monitor":         {"x/taskmonitor"},
	"terrain":              {"ui/terrain"},
	"text-diff":            {"ui/textdiff"},
	"text-motion":          {"ui/motion"},
	"textarea":             {"ui/textarea"},
	"thread-info":          {"x/threadpanel"},
	"timer":                {"ui/timer"},
	"plan-review":          {"x/planreview"},
	"todo":                 {"x/todo"},
	"toggle":               {"ui/toggle"},
	"toggle-group":         {"ui/button"},
	"tool-call":            {"x/toolcall"},
	"toolbar":              {"ui/toolbar"},
	"tree-table":           {"ui/treetable"},
	"turn-changes":         {"x/turnchanges"},
	"usage-meter":          {"ui/meter"},
	"working":              {"x/working"},
	"approval":             {"x/approval"},
}

// CanonicalPackagesFor returns a sorted copy of the canonical package paths for
// slug, or nil if slug is not in the canonical taxonomy.
func CanonicalPackagesFor(slug string) []string {
	pkgs, ok := CanonicalGuidePackages[slug]
	if !ok {
		return nil
	}
	out := slices.Clone(pkgs)
	slices.Sort(out)
	return out
}

// ParseRegisteredGuide parses a guide for a registered slug and requires its
// package list to match the canonical set, regardless of order. Unknown slugs
// and mismatched package sets return an error.
func ParseRegisteredGuide(slug string, raw []byte) (GuideMeta, string, error) {
	meta, body, err := ParseGuide(slug, raw)
	if err != nil {
		return GuideMeta{}, "", err
	}
	want := CanonicalPackagesFor(slug)
	if want == nil {
		return GuideMeta{}, "", fmt.Errorf("guide %q is not registered", slug)
	}
	got := slices.Clone(meta.Packages)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		return GuideMeta{}, "", fmt.Errorf("guide %q lists packages %v, want canonical packages %v", slug, got, want)
	}
	return meta, body, nil
}
