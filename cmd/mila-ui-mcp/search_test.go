package main

import (
	"slices"
	"testing"

	"github.com/mira-lake/mila-ui/internal/catalogref"
)

func TestSearchLaterColumns(t *testing.T) {
	late := make([]string, 14)
	late[13] = "prefix violetstone"
	last := make([]string, 20)
	last[19] = "saffron accent"
	catalog := componentCatalog{
		modules: []catalogModule{{forms: []form{
			{Code: "Late-1", searchCols: late},
			{Code: "Alias", searchCols: late},
			{Code: "Late-2", searchCols: late},
			{Code: "Partial", searchCols: []string{"prefix"}},
			{Code: "Last", searchCols: last},
		}}},
		aliases: map[string][]string{"Alias": {"violet prefix"}},
	}
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"violet", []string{"Late-1", "Alias", "Late-2"}},
		{"violet prefix", []string{"Alias", "Late-1", "Late-2"}},
		// Both terms are substrings in column 14, but the full phrase is absent.
		{"stone pre", []string{"Late-1", "Alias", "Late-2"}},
		{"saffron", []string{"Last"}},
		{"violet missing", nil},
	} {
		var codes []string
		for _, hit := range catalog.search(searchArguments{Query: tc.query, Limit: 10}) {
			codes = append(codes, hit.Code)
		}
		if !slices.Equal(codes, tc.want) {
			t.Errorf("search %q = %v, want %v", tc.query, codes, tc.want)
		}
	}
}

func TestCatalogUsesManifestModuleOrder(t *testing.T) {
	source := sampleCatalog()
	source["internal/gallery/catalog.go"].Data = []byte(`package gallery
import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Sample-01", EnglishName: "Sample", Name: "Sample", Topic: "sample", Guide: "sample",
		key: "sample", sourceFile: "catalog.go"},
	{Code: "Sample-02", EnglishName: "Sample", Name: "Sample", Topic: "sample", Guide: "sample",
		key: "sample-two", sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls", "More"}
var navigationEnglishNames = map[string]string{"Controls": "Controls", "More": "More", "Examples": "Examples"}
var catalogModules = []catalogModule{
	{"Controls", "Samples", "samples", strings.Fields("Sample-01")},
	{"More", "More Samples", "more-samples", strings.Fields("Sample-02")},
}
var catalogPartitions = []catalogPartition{
	{id: "partition-first", name: "Examples", groups: []string{"More", "Controls"}},
}
`)
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	hits := catalog.search(searchArguments{Query: "Examples", Limit: 2})
	if len(hits) != 2 || hits[0].Code != "Sample-01" || hits[1].Code != "Sample-02" {
		t.Fatalf("manifest search order = %v, want Sample-01 then Sample-02", hits)
	}
}

func TestSearchPartitions(t *testing.T) {
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ label, code string }{
		{"Core UI", "Button-01"}, {"基础界面", "Button-01"},
		{"Data & Engineering", "ActivityHeatmap-01"}, {"专业与工程", "ActivityHeatmap-01"},
		{"AI Workbench", "Composer-04"}, {"AI 工作台", "Composer-04"},
		{"AI 组件", "Composer-04"}, {"AI组件", "Composer-04"},
	} {
		if hits := catalog.search(searchArguments{Query: tc.code, Group: tc.label, Limit: 1}); len(hits) != 1 || hits[0].Code != tc.code {
			t.Errorf("group %q: expected %s, got %v", tc.label, tc.code, hits)
		}
		hits := catalog.search(searchArguments{Query: tc.label, Limit: 50})
		if len(hits) == 0 || !slices.Contains(hits[0].partitionNames, tc.label) {
			t.Errorf("search %q failed to rank its partition first", tc.label)
		}
	}
}

func TestSearchCompoundAndCapabilityRanking(t *testing.T) {
	catalog := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ query, code string }{
		{"展开明细", "Table-04"}, {"金额对比", "CapacityBar-03"}, {"时间刻线", "CapacityBar-02"},
		{"已用和剩余", "ReadingRow-06"}, {"表格排序展开", "Table-04"}, {"复制按钮划勾", "Button-10"},
		{"明细与展开", "Table-04"}, {"表格可展开明细", "Table-04"}, {"剩余和已用", "ReadingRow-06"},
		{"FitContent", "Table-04"}, {"Compact duration", "Timer-04"}, {"TextIncludesValue", "ReadingRow-06"},
		{"Comparison ui/meter", "CapacityBar-03"}, {"category inspection", "UsageMeter-01"},
		{"ContextWindow x/contextmeter", "ContextMeter-03"},
	} {
		hits := catalog.search(searchArguments{Query: tc.query, Limit: 1})
		if len(hits) == 0 || hits[0].Code != tc.code {
			var first string
			if len(hits) > 0 {
				first = hits[0].Code
			}
			t.Errorf("search %q first = %q, want %s", tc.query, first, tc.code)
		}
	}
	hits := catalog.search(searchArguments{Query: "Comparison", Limit: 10})
	if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == "CapacityBar-03" }) {
		t.Error("comparison option missing from first ten results")
	}
	for _, q := range []string{"表格展开星云", "明细与展开 impossible-word"} {
		if hits := catalog.search(searchArguments{Query: q, Limit: 1}); len(hits) != 0 {
			t.Errorf("%q unexpectedly matched %s", q, hits[0].Code)
		}
	}
}

func TestSearchCapabilitiesRefresh(t *testing.T) {
	source := sampleCatalog()
	var cache catalogCache
	check := func(query string, want bool) {
		t.Helper()
		c, err := cache.read(source)
		if err != nil {
			t.Fatal(err)
		}
		hits := c.search(searchArguments{Query: query, Limit: 1})
		if (len(hits) > 0) != want {
			t.Errorf("search %q matched = %v, want %v", query, len(hits) > 0, want)
		}
	}
	check("SkipEntrance", false)
	source["ui/sample/doc.go"].Data = append(source["ui/sample/doc.go"].Data, []byte(`
type ViewOptions struct { SkipEntrance bool; privateDetail bool }
type privateOptions struct { HiddenOption bool }
const SampleMode = 1
func NewSample() {}
`)...)
	check("SkipEntrance", true)
	check("privateDetail", false)
	check("HiddenOption", false)
	check("SampleMode", true)
	check("NewSample", true)
	check("initial guide body", true)
	source[componentGuidesDir+"/sample.md"].Data = []byte("---\npackages: [\"ui/sample\"]\n---\n\n# Sample (`ui/sample`)\n\nRevised summary.\n\n## Use / Do Not Use\n\n- Use for repeatable highlights.\n- Do not use for offscreen work.\n")
	check("initial guide body", false)
	check("revised summary", true)
	check("repeatable highlights", true)
	check("offscreen", false)
	check("SkipEntrance highlights", true)
}

func TestSearchWholePhraseOutranksCompound(t *testing.T) {
	catalog := componentCatalog{modules: []catalogModule{{forms: []form{
		{Code: "Split", searchCols: []string{"展开", "明细"}},
		{Code: "Whole", searchCols: []string{"查看展开明细"}},
	}}}}
	hits := catalog.search(searchArguments{Query: "展开明细", Limit: 2})
	if len(hits) != 2 || hits[0].Code != "Whole" || hits[1].Code != "Split" {
		t.Errorf("unexpected phrase ranking %v", hits)
	}
}

func TestSearchExampleIdentifiers(t *testing.T) {
	families := catalogref.NewFamilyPackageIndex()
	families.AddPackage("ui/sample", "sample")
	packages := publicPackages{
		byName:   map[string]string{"sample": "ui/sample"},
		byPath:   map[string]publicPackage{"ui/sample": {name: "sample", doc: "Sample", symbols: map[string]string{"layout": "Layout"}}},
		families: families,
	}
	var forms []form
	for i, code := range []string{`other.TextLayout() // Layout`, `print("Layout")`, `sample.Options{Layout: true}`} {
		f := form{Code: []string{"Sample-01", "Sample-02", "Sample-03"}[i], Topic: "sample"}
		f.readUsage(nil, nil, packages, galleryExamples{forms: map[string][]string{f.Code: {code}}})
		forms = append(forms, f)
	}
	c := componentCatalog{modules: []catalogModule{{forms: forms}}, packages: packages}
	hits := c.search(searchArguments{Query: "layout", Limit: 3})
	if len(hits) != 3 || hits[0].Code != "Sample-03" {
		t.Errorf("wrong symbol ranking: %v", hits)
	}
}

func TestSearchRepeatedTermWeight(t *testing.T) {
	c := componentCatalog{modules: []catalogModule{{forms: []form{
		{Code: "First", searchCols: []string{"blue", "green"}},
		{Code: "Second", searchCols: []string{"green", "blue"}},
	}}}}
	hits := c.search(searchArguments{Query: "green blue green", Limit: 1})
	if len(hits) != 1 || hits[0].Code != "Second" {
		t.Errorf("wrong weighted order: %v", hits)
	}
}

func TestPackageUsageBeforeMentions(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ pkg, used, mentioned string }{
		{"ui/menu", "MenuBar-01", "Toolbar-01"},
		{"x/session", "Sidebar-11", "ThreadPanel-01"},
		{"ui/hovercard", "Sidebar-11", "WorkspaceTree-01"},
		{"ui/settings", "FileTree-01", "Switch-01"},
		{"ui/segmented", "ToolCall-05", "Tabs-01"},
		{"ui/diffviewer", "TurnChanges-01", "ChangesPanel-01"},
	} {
		hits := c.search(searchArguments{Query: tc.pkg, Limit: 50})
		rank := func(code string) int { return slices.IndexFunc(hits, func(f form) bool { return f.Code == code }) }
		i, j := rank(tc.used), rank(tc.mentioned)
		if i < 0 || j >= 0 && i >= j {
			t.Errorf("%s: %s at %d, %s at %d", tc.pkg, tc.used, i, tc.mentioned, j)
		}
	}
}

func TestCombinationSearchPackageOrder(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ a, b, symbol, code string }{
		{"x/composer", "x/modelpicker", "OnToggleFavorite", "Composer-04"},
		{"x/sidebar", "ui/hovercard", "SlowOpenDelay", "Sidebar-11"},
		{"ui/keybindings", "ui/shortcut", "PlatformAuto", "Keybindings-01"},
	} {
		for _, prefix := range []string{tc.a + " " + tc.b, tc.b + " " + tc.a} {
			query := prefix + " " + tc.symbol
			hits := c.search(searchArguments{Query: query, Limit: 1})
			if len(hits) == 0 || hits[0].Code != tc.code {
				t.Errorf("%s did not select %s", query, tc.code)
			}
		}
	}
}

func TestSearchPrimaryCapability(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, query := range []string{"recorder Quiet", "录音 Quiet"} {
		hits := c.search(searchArguments{Query: query, Limit: 1})
		if len(hits) == 0 || hits[0].Code != "Recorder-03" {
			t.Errorf("%s did not select Recorder-03", query)
		}
	}
}

func TestQualifiedSearchRanking(t *testing.T) {
	c := sharedCheckoutCatalog(t)
	for _, tc := range []struct{ query, first string }{
		{"ui/button Options", "Button-01"},
		{"ui/markdown Streaming", "MarkdownReader-15"},
		{"ui/annotation Embedded", "Annotation-02"},
		{"ui/filetree Multiple", "FileTree-03"},
		{"ui/chart Area", "AreaChart-01"},
		{"ui/chart Donut", "PieChart-02"},
		{"ui/card Summary", "ExpandableCard-03"},
		{"ui/chart Gradient", "AreaChart-02"},
		{"ui/chart Horizontal", "BarChart-02"},
		{"ui/input Placeholder", "Input-05"},
		{"ui/input Label", "Input-06"},
		{"ui/badge Count", "Badge-01"},
		{"ui/badge Presence", "Badge-05"},
		{"ui/meter Bar", "CapacityBar-01"},
		{"ui/theme Color", "DesignFoundation-02"},
		{"ui/picker Clearable", "Select-05"},
		{"ui/timer Controls", "Timer-07"},
	} {
		hits := c.search(searchArguments{Query: tc.query, Limit: 1})
		var first string
		if len(hits) > 0 {
			first = hits[0].Code
		}
		if first != tc.first {
			t.Errorf("%q: got %s, want %s", tc.query, first, tc.first)
		}
	}
	hits := c.search(searchArguments{Query: "ui/button Icon", Limit: 5})
	if !slices.ContainsFunc(hits, func(f form) bool { return f.Code == "Button-03" }) {
		t.Error("icon button missing from first five results")
	}
}
