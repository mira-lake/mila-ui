package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type componentExample struct {
	Topic            string           `json:"topic,omitempty"`
	Package          string           `json:"package,omitempty"`
	DocPath          string           `json:"doc_path"`
	SourcePath       string           `json:"source_path,omitempty"`
	GuidePaths       []string         `json:"guide_paths,omitempty"`
	Overview         string           `json:"overview"`
	Controls         []string         `json:"controls,omitempty"`
	Examples         []string         `json:"examples"`
	ExamplesFallback string           `json:"examples_fallback,omitempty"`
	Truncated        bool             `json:"truncated,omitempty"`
	Code             string           `json:"code,omitempty"`
	GalleryPath      string           `json:"gallery_path,omitempty"`
	Sources          []sourceLocation `json:"sources,omitempty"`
	AssetStatus      string           `json:"asset_status,omitempty"`
}

const (
	maxExampleOverview  = 1000
	maxExampleBytes     = 16 << 10
	maxPackageExamples  = 5
	galleryExamplesPath = "cmd/mila-ui-mcp/gallery-examples.json"
)

type galleryExamples struct {
	forms  map[string][]string
	status string
}

type exampleAsset struct {
	data   []byte
	status string
}

func exampleAssetStatus(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "missing"
	case err != nil:
		return "unreadable"
	default:
		return ""
	}
}

func (asset exampleAsset) decode() galleryExamples {
	if asset.status != "" {
		return galleryExamples{status: asset.status}
	}
	var forms map[string][]string
	if json.Unmarshal(asset.data, &forms) != nil || forms == nil {
		return galleryExamples{status: "unreadable"}
	}
	return galleryExamples{forms: forms}
}

func (catalog componentCatalog) example(target string) (componentExample, error) {
	if strings.HasSuffix(target, ".md") && fs.ValidPath(target) {
		target = strings.TrimSuffix(path.Base(target), ".md")
	}
	pkg := normalizePackage(strings.TrimSuffix(target, "/doc.go"), catalog.packages.exists)
	if info, ok := catalog.packages.byPath[pkg]; ok {
		return catalog.packageExample(pkg, info.doc), nil
	}
	for _, module := range catalog.modules {
		for _, f := range module.forms {
			if strings.EqualFold(f.Code, target) || f.Topic == target || f.SourcePath == target {
				result := f.example(catalog.packages, catalog.guides)
				if len(result.Examples) == 0 && result.AssetStatus == "" && f.Package != "" {
					pkgEx := catalog.packageExample(f.Package, "")
					result.Truncated = result.Truncated || pkgEx.Truncated
					if len(pkgEx.Examples) > 0 {
						result.Examples = pkgEx.Examples
						result.ExamplesFallback = "package"
					}
				}
				return result, nil
			}
		}
	}
	return componentExample{}, fmt.Errorf("no matching Gallery form, topic or public Go package")
}

func (f form) example(packages publicPackages, guides guideCatalog) componentExample {
	overview := f.purpose
	if overview == "" {
		overview = packages.byPath[f.Package].doc
	}
	if overview == "" {
		overview = f.EnglishName
	}
	var guidePaths []string
	if doc, ok := guides.valid(f.Guide); ok {
		guidePaths = []string{doc.Path}
	}
	result := componentExample{
		Topic: f.Topic, Package: f.Package, DocPath: f.DocPath, SourcePath: f.SourcePath, GuidePaths: guidePaths,
		Overview: boundedText(overview, maxExampleOverview), Controls: f.Controls,
		Code: f.Code, GalleryPath: "#components/" + f.Code, Sources: f.sources,
		Examples: []string{}, AssetStatus: f.assetStatus, Truncated: len(overview) > maxExampleOverview,
	}
	remaining := maxExampleBytes
	for _, example := range f.examples {
		if len(example.code) > remaining {
			result.Truncated = true
			break
		}
		result.Examples = append(result.Examples, example.code)
		remaining -= len(example.code)
	}
	return result
}

func (c componentCatalog) packageExample(pkg, overview string) componentExample {
	result := componentExample{
		Package: pkg, DocPath: pkg + "/doc.go", GuidePaths: c.guides.pathsForPackage(pkg),
		Overview: boundedText(overview, maxExampleOverview),
		Examples: []string{}, AssetStatus: c.assetStatus, Truncated: len(overview) > maxExampleOverview,
	}
	var fallback []sourceLocation
	remaining := maxExampleBytes
	// Prefer explicit calls in the package's own forms, then compositions.
	// Keep topic-only fragments as a last resort.
	const (
		own = iota
		composition
		ownReference
		reference
		topic
	)
	for tier := own; tier <= topic; tier++ {
		primary := tier == own || tier == topic
		for _, module := range c.modules {
			for _, f := range module.forms {
				if (f.Package == pkg) != (primary || tier == ownReference) {
					continue
				}
				if tier == own {
					if fallback == nil {
						fallback = f.sources
					}
					if f.assetStatus != "" {
						result.AssetStatus = f.assetStatus
					}
				}
				for _, example := range f.examples {
					if tier == topic && len(example.symbols) != 0 || tier != topic && len(example.symbols[pkg]) == 0 {
						continue
					}
					// A reference to a type or constant should not displace a call.
					if (tier == own || tier == composition) != example.callsPackage(pkg) {
						continue
					}
					if slices.Contains(result.Examples, example.code) {
						continue
					}
					if !addPackageExample(&result.Examples, &remaining, &result.Truncated, example.code) {
						continue
					}
					if len(f.sources) > 0 {
						registration := f.sources[0]
						if !slices.Contains(result.Sources, registration) {
							result.Sources = append(result.Sources, registration)
						}
					}
				}
			}
		}
	}
	if len(result.Examples) == 0 && result.AssetStatus == "" {
		files, truncated := readPackageExampleFiles(c.source, pkg, maxExampleBytes)
		result.Truncated = result.Truncated || truncated
		if len(files) > 0 {
			result.Examples = files
		}
	}
	if len(result.Sources) == 0 {
		result.Sources = fallback
	}
	return result
}

func addPackageExample(examples *[]string, remaining *int, truncated *bool, code string) bool {
	if len(*examples) == maxPackageExamples || len(code) > *remaining {
		*truncated = true
		return false
	}
	*examples = append(*examples, code)
	*remaining -= len(code)
	return true
}

func readPackageExampleFiles(source fs.FS, pkg string, limit int) ([]string, bool) {
	if source == nil || !isPublicPackagePath(pkg) {
		return nil, false
	}
	dir := "examples/" + trimPublicPackageRoot(pkg)
	entries, err := fs.ReadDir(source, dir)
	if err != nil {
		return nil, false
	}
	wantImport := modulePath + "/" + pkg
	var examples []string
	remaining := limit
	truncated := false
	for _, entry := range entries {
		if !isProductionGo(entry) {
			continue
		}
		name := path.Join(dir, entry.Name())
		data, err := fs.ReadFile(source, name)
		if err != nil {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), name, data, parser.ImportsOnly)
		if err != nil || !importsPackage(parsed, wantImport) {
			continue
		}
		code := strings.TrimSpace(string(data))
		if code == "" {
			continue
		}
		addPackageExample(&examples, &remaining, &truncated, code)
	}
	return examples, truncated
}

func importsPackage(file *ast.File, target string) bool {
	for _, spec := range file.Imports {
		if p, err := strconv.Unquote(spec.Path.Value); err == nil && p == target {
			return true
		}
	}
	return false
}

var publicPackageRoots = [...]string{"ui", "x"}

func stripModulePrefix(raw string) string {
	return strings.TrimPrefix(strings.TrimSpace(raw), modulePath+"/")
}

func hasPublicPackagePrefix(pkg string) bool {
	for _, root := range publicPackageRoots {
		if strings.HasPrefix(pkg, root+"/") {
			return true
		}
	}
	return false
}

func isPublicPackagePath(pkg string) bool {
	if !fs.ValidPath(pkg) || !hasPublicPackagePrefix(pkg) {
		return false
	}
	segments := strings.Split(pkg, "/")
	for i := 1; i < len(segments); i++ {
		if skipPublicPackageSubdir(segments[i], i == 1) {
			return false
		}
	}
	return true
}

func trimPublicPackageRoot(pkg string) string {
	for _, root := range publicPackageRoots {
		if trimmed, ok := strings.CutPrefix(pkg, root+"/"); ok {
			return trimmed
		}
	}
	return pkg
}

func packageCandidates(raw string) []string {
	trimmed := strings.TrimSuffix(strings.TrimSpace(raw), "/doc.go")
	if pkg, hadModule := strings.CutPrefix(trimmed, modulePath+"/"); hadModule {
		return []string{pkg}
	}
	if hasPublicPackagePrefix(trimmed) {
		return []string{trimmed}
	}
	if trimmed == "" || !fs.ValidPath(trimmed) {
		return []string{"ui/" + trimmed}
	}
	var candidates []string
	for _, root := range publicPackageRoots {
		candidates = append(candidates, root+"/"+trimmed)
	}
	return candidates
}

func normalizePackage(raw string, exists func(string) bool) string {
	candidates := packageCandidates(raw)
	if len(candidates) > 1 && exists != nil {
		for _, pkg := range candidates {
			if exists(pkg) {
				return pkg
			}
		}
	}
	return candidates[0]
}

func boundedText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	if line := strings.LastIndexByte(s[:limit], '\n'); line > limit/2 {
		limit = line
	}
	return s[:limit]
}
