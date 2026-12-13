package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ReportItem records one skipped, ambiguous, or merged migration site for review.
type ReportItem struct {
	File            string `json:"file"`
	Line            int    `json:"line"`
	Pass            string `json:"pass"`
	Kind            string `json:"kind"`
	Snippet         string `json:"snippet"`
	SuggestedAction string `json:"suggested_action,omitempty"`
}

// MigrationReport summarizes one codemod execution across all selected passes.
type MigrationReport struct {
	Passes        []string     `json:"passes"`
	FilesScanned  int          `json:"files_scanned"`
	FilesModified int          `json:"files_modified"`
	EditsApplied  int          `json:"edits_applied"`
	Items         []ReportItem `json:"items"`
}

func (r *MigrationReport) Add(item ReportItem) {
	r.Items = append(r.Items, item)
}

func (r *MigrationReport) SortItems() {
	sort.Slice(r.Items, func(i, j int) bool {
		a, b := r.Items[i], r.Items[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Pass != b.Pass {
			return a.Pass < b.Pass
		}
		return a.Kind < b.Kind
	})
}

func (r *MigrationReport) WriteFile(path string) error {
	r.SortItems()
	if r.Items == nil {
		r.Items = []ReportItem{}
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}

// FieldDisposition describes how a single struct field migrates across passes.
type FieldDisposition struct {
	Action    string `json:"action"` // prop.Text, prop.Bool, live_func, chain, static, delete
	MergeFrom string `json:"merge_from,omitempty"`
	DropTwin  string `json:"drop_twin,omitempty"`
	Method    string `json:"method,omitempty"`
	BaseField string `json:"base_field,omitempty"`
}

// OptionsValueDisposition identifies a constructor previously parameterized over OptionsValue.
type OptionsValueDisposition struct {
	OptionsType string `json:"options_type"`
}

// FuncCtorDisposition maps a *Func constructor to its plain replacement.
type FuncCtorDisposition struct {
	Target string `json:"target"`
}

// DispositionSchema configures data-driven rewrites for Passes 1-4.
type DispositionSchema struct {
	TargetPackages   []string                               `json:"target_packages,omitempty"`
	SliceItemTypes   []string                               `json:"slice_item_types,omitempty"`
	Structs          map[string]map[string]FieldDisposition `json:"structs,omitempty"`
	OptionsValues    map[string]OptionsValueDisposition     `json:"options_values,omitempty"`
	FuncConstructors map[string]FuncCtorDisposition         `json:"func_constructors,omitempty"`
	sliceItemSet     map[string]bool
	targetPkgSet     map[string]bool
}

func (s *DispositionSchema) initIndexes() {
	s.sliceItemSet = make(map[string]bool, len(s.SliceItemTypes))
	for _, t := range s.SliceItemTypes {
		s.sliceItemSet[t] = true
	}
	s.targetPkgSet = make(map[string]bool, len(s.TargetPackages))
	for _, p := range s.TargetPackages {
		s.targetPkgSet[p] = true
	}
}

func (s *DispositionSchema) AllowsPackage(pkgPath string) bool {
	if s == nil || len(s.targetPkgSet) == 0 {
		return true
	}
	return s.targetPkgSet[pkgPath]
}

func (s *DispositionSchema) HasTargetPackages() bool {
	return s != nil && len(s.targetPkgSet) > 0
}

func (s *DispositionSchema) IsSliceItemType(typeKey string) bool {
	if s == nil {
		return false
	}
	return s.sliceItemSet[typeKey]
}

// LoadDispositionSchema reads a JSON field disposition file. It accepts both
// the structured schema format and a flat map of "pkg.Type" -> field dispositions.
func LoadDispositionSchema(path string) (*DispositionSchema, error) {
	if path == "" {
		schema := &DispositionSchema{}
		schema.initIndexes()
		return schema, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read disposition schema %s: %w", path, err)
	}
	return ParseDispositionSchema(data)
}

func ParseDispositionSchema(data []byte) (*DispositionSchema, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse disposition schema: %w", err)
	}
	schema := &DispositionSchema{
		Structs:          make(map[string]map[string]FieldDisposition),
		OptionsValues:    make(map[string]OptionsValueDisposition),
		FuncConstructors: make(map[string]FuncCtorDisposition),
	}
	hasStructuredKey := false
	for _, key := range []string{"target_packages", "structs", "slice_item_types", "options_values", "func_constructors"} {
		if _, ok := raw[key]; ok {
			hasStructuredKey = true
			break
		}
	}
	if hasStructuredKey {
		if err := json.Unmarshal(data, schema); err != nil {
			return nil, fmt.Errorf("parse structured disposition schema: %w", err)
		}
	} else {
		if err := json.Unmarshal(data, &schema.Structs); err != nil {
			return nil, fmt.Errorf("parse flat disposition schema: %w", err)
		}
	}
	if schema.Structs == nil {
		schema.Structs = make(map[string]map[string]FieldDisposition)
	}
	if schema.OptionsValues == nil {
		schema.OptionsValues = make(map[string]OptionsValueDisposition)
	}
	if schema.FuncConstructors == nil {
		schema.FuncConstructors = make(map[string]FuncCtorDisposition)
	}
	schema.initIndexes()
	return schema, nil
}
