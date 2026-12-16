package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

type componentExample struct {
	Topic       string           `json:"topic,omitempty"`
	Package     string           `json:"package,omitempty"`
	DocPath     string           `json:"doc_path"`
	SourcePath  string           `json:"source_path,omitempty"`
	GuidePaths  []string         `json:"guide_paths,omitempty"`
	Overview    string           `json:"overview"`
	Controls    []string         `json:"controls,omitempty"`
	Examples    []string         `json:"examples"`
	Truncated   bool             `json:"truncated,omitempty"`
	Code        string           `json:"code,omitempty"`
	GalleryPath string           `json:"gallery_path,omitempty"`
	Sources     []sourceLocation `json:"sources,omitempty"`
	AssetStatus string           `json:"asset_status,omitempty"`
}

const (
	maxExampleOverview  = 1000
	maxExampleBytes     = 16 << 10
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

func readExampleAsset(source fs.FS) exampleAsset {
	data, err := fs.ReadFile(source, galleryExamplesPath)
	if status := exampleAssetStatus(err); status != "" {
		return exampleAsset{status: status}
	}
	return exampleAsset{data: data}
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
				return f.example(catalog.packages, catalog.guides), nil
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
	// Prefer the package's own forms, then include its use in compositions.
	for _, primary := range []bool{true, false} {
		for _, module := range c.modules {
			for _, f := range module.forms {
				if (f.Package == pkg) != primary {
					continue
				}
				if primary {
					if fallback == nil {
						fallback = f.sources
					}
					if f.assetStatus != "" {
						result.AssetStatus = f.assetStatus
					}
				}
				for _, example := range f.examples {
					if !slices.Contains(example.packages, pkg) && (!primary || len(example.packages) > 0) {
						continue
					}
					if slices.Contains(result.Examples, example.code) {
						continue
					}
					if len(result.Examples) == 5 || len(example.code) > remaining {
						result.Truncated = true
						continue
					}
					result.Examples = append(result.Examples, example.code)
					registration := f.sources[0]
					if !slices.Contains(result.Sources, registration) {
						result.Sources = append(result.Sources, registration)
					}
					remaining -= len(example.code)
				}
			}
		}
	}
	if len(result.Sources) == 0 {
		result.Sources = fallback
	}
	return result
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
	return fs.ValidPath(pkg) && hasPublicPackagePrefix(pkg)
}

func trimPublicPackageRoot(pkg string) string {
	for _, root := range publicPackageRoots {
		if trimmed, ok := strings.CutPrefix(pkg, root+"/"); ok {
			return trimmed
		}
	}
	return pkg
}

func normalizePackage(raw string, exists func(string) bool) string {
	trimmed := strings.TrimSpace(raw)
	if pkg, hadModule := strings.CutPrefix(trimmed, modulePath+"/"); hadModule {
		return pkg
	}
	if hasPublicPackagePrefix(trimmed) {
		return trimmed
	}
	if trimmed == "" || !fs.ValidPath(trimmed) {
		return "ui/" + trimmed
	}
	if exists != nil {
		for _, root := range publicPackageRoots {
			candidate := root + "/" + trimmed
			if exists(candidate) {
				return candidate
			}
		}
	}
	return "ui/" + trimmed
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
