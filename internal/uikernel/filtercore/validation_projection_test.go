package filtercore

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

type testField struct {
	ID              string
	Label           string
	Kind            Kind
	DefaultOperator string
	Operators       []Operator
	Options         []Option
}

type testFieldCatalog []testField

func (fc *testFieldCatalog) FieldCount() int { return len(*fc) }
func (fc *testFieldCatalog) FieldAt(i int) FieldMeta {
	f := &(*fc)[i]
	return FieldMeta{ID: f.ID, Label: f.Label, Kind: f.Kind, DefaultOperator: f.DefaultOperator}
}
func (fc *testFieldCatalog) OperatorCount(fi int) int       { return len((*fc)[fi].Operators) }
func (fc *testFieldCatalog) OperatorAt(fi, oi int) Operator { return (*fc)[fi].Operators[oi] }
func (fc *testFieldCatalog) OptionCount(fi int) int         { return len((*fc)[fi].Options) }
func (fc *testFieldCatalog) OptionAt(fi, oi int) Option     { return (*fc)[fi].Options[oi] }

type testCondCatalog struct {
	items []Condition
	isNil bool
}

func conds(items ...Condition) *testCondCatalog {
	return &testCondCatalog{items: items}
}

func nilConds() *testCondCatalog {
	return &testCondCatalog{isNil: true}
}

func (cc *testCondCatalog) ConditionCount() int         { return len(cc.items) }
func (cc *testCondCatalog) ConditionAt(i int) Condition { return cc.items[i] }
func (cc *testCondCatalog) IsNil() bool                 { return cc.isNil }

func sampleFields() testFieldCatalog {
	eq := []Operator{{ID: "eq", Label: "is"}, {ID: "neq", Label: "is not"}}
	return testFieldCatalog{
		{
			ID: "project", Label: "Project", Kind: KindChoice, Operators: eq,
			Options: []Option{
				{ID: "p1", Label: "Atlas", Hint: "primary"},
				{ID: "p2", Label: "Atlas"},
				{ID: "p3", Label: "Locked", Disabled: true},
			},
		},
		{
			ID: "tags", Label: "Tags", Kind: KindMultiple,
			DefaultOperator: "in",
			Operators:       []Operator{{ID: "all", Label: "all"}, {ID: "in", Label: "in"}},
			Options: []Option{
				{ID: "t1", Label: "Alpha"},
				{ID: "t2", Label: "Beta"},
				{ID: "t3", Label: "Gamma"},
				{ID: "t4", Label: "Delta"},
				{ID: "t5", Label: "Epsilon"},
				{ID: "t6", Label: "Zeta"},
				{ID: "t7", Label: "Eta"},
				{ID: "t8", Label: "Theta"},
				{ID: "t9", Label: "Iota"},
				{ID: "t10", Label: "Kappa"},
				{ID: "t-dis", Label: "Disabled", Disabled: true},
			},
		},
		{
			ID: "title", Label: "Title", Kind: KindText,
			Operators: []Operator{{ID: "contains", Label: "contains"}, {ID: "empty", Label: "is empty", Unary: true}},
		},
		{
			ID: "due", Label: "Due", Kind: KindDate,
			Operators: []Operator{{ID: "on", Label: "on"}},
		},
		{
			ID: "unary", Label: "Flag", Kind: KindChoice,
			Operators: []Operator{{ID: "set", Label: "is set", Unary: true}},
		},
		{
			ID: "broken", Label: "Broken", Kind: Kind(99),
			Operators: []Operator{{ID: "is", Label: "is"}},
		},
		{
			ID: "noop", Label: "NoOp", Kind: KindChoice,
		},
	}
}

func TestValidateConditionsAllIssuesAndPrecedence(t *testing.T) {
	fs := sampleFields()
	cases := []struct {
		name string
		cond Condition
		want *Issue
	}{
		{"valid-choice", Condition{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}}, nil},
		{"valid-unary", Condition{ID: "c2", Field: "title", Operator: "empty"}, nil},
		{"valid-text", Condition{ID: "c3", Field: "title", Operator: "contains", Text: "hello"}, nil},
		{"valid-date", Condition{ID: "c4", Field: "due", Operator: "on", Text: "2024-02-29"}, nil},
		{"valid-multi", Condition{ID: "c5", Field: "tags", Operator: "in", Values: []string{"t1", "t2"}}, nil},
		{"unavailable-field", Condition{ID: "c6", Field: "missing", Operator: "eq"}, IssueUnavailableField},
		{"unavailable-operator", Condition{ID: "c7", Field: "project", Operator: "gone", Values: []string{"p1"}}, IssueUnavailableOperator},
		{"unary-with-text", Condition{ID: "c8", Field: "title", Operator: "empty", Text: "x"}, IssueUnaryValue},
		{"unary-with-values", Condition{ID: "c9", Field: "title", Operator: "empty", Values: []string{"x"}}, IssueUnaryValue},
		{"blank-text", Condition{ID: "c10", Field: "title", Operator: "contains", Text: "   "}, IssueMissingText},
		{"text-with-values", Condition{ID: "c11", Field: "title", Operator: "contains", Text: "ok", Values: []string{"x"}}, IssueMissingText},
		{"invalid-date", Condition{ID: "c12", Field: "due", Operator: "on", Text: "2026-02-29"}, IssueInvalidDate},
		{"date-with-values", Condition{ID: "c13", Field: "due", Operator: "on", Text: "2026-02-28", Values: []string{"x"}}, IssueInvalidDate},
		{"choice-missing", Condition{ID: "c14", Field: "project", Operator: "eq"}, IssueMissingChoice},
		{"choice-too-many", Condition{ID: "c15", Field: "project", Operator: "eq", Values: []string{"p1", "p2"}}, IssueMissingChoice},
		{"choice-with-text", Condition{ID: "c16", Field: "project", Operator: "eq", Text: "x", Values: []string{"p1"}}, IssueMissingChoice},
		{"choice-disabled", Condition{ID: "c17", Field: "project", Operator: "eq", Values: []string{"p3"}}, IssueUnavailableValue},
		{"choice-absent", Condition{ID: "c18", Field: "project", Operator: "eq", Values: []string{"nope"}}, IssueUnavailableValue},
		{"multi-dup-small", Condition{ID: "c19", Field: "tags", Operator: "in", Values: []string{"t1", "t1"}}, IssueUnavailableValue},
		{"multi-valid-large", Condition{ID: "c20", Field: "tags", Operator: "in", Values: []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9"}}, nil},
		{"multi-dup-large", Condition{ID: "c21", Field: "tags", Operator: "in", Values: []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t1"}}, IssueUnavailableValue},
		{"multi-disabled-large", Condition{ID: "c22", Field: "tags", Operator: "in", Values: []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9", "t-dis"}}, IssueUnavailableValue},
		{"unsupported-kind", Condition{ID: "c23", Field: "broken", Operator: "is"}, IssueUnsupportedKind},
		{"missing-id", Condition{ID: "", Field: "project", Operator: "eq", Values: []string{"p1"}}, IssueConditionID},
	}

	var scratch Scratch
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got *Issue
			ValidateConditions(&fs, conds(tc.cond), &scratch, func(_ int, iss *Issue) { got = iss })
			if got != tc.want {
				t.Fatalf("with scratch: got %v, want %v", got, tc.want)
			}
			var gotNil *Issue
			ValidateConditions(&fs, conds(tc.cond), nil, func(_ int, iss *Issue) { gotNil = iss })
			if gotNil != tc.want {
				t.Fatalf("without scratch: got %v, want %v", gotNil, tc.want)
			}
		})
	}

	// Duplicate field takes precedence over duplicate ID and predicate issue.
	dupConds := conds(
		Condition{ID: "shared", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "shared", Field: "project", Operator: "gone", Values: []string{"p3"}},
		Condition{ID: "shared", Field: "title", Operator: "contains", Text: "ok"},
	)
	got := map[int]*Issue{}
	ValidateConditions(&fs, dupConds, &scratch, func(i int, iss *Issue) { got[i] = iss })
	if got[0] != nil || got[1] != IssueDuplicateField || got[2] != IssueConditionID {
		t.Fatalf("precedence mismatch: %+v", got)
	}

	// Nil/empty guards.
	ValidateConditions(&fs, nil, &scratch, func(int, *Issue) { t.Fatal("unexpected report for nil") })
	ValidateConditions(&fs, conds(), &scratch, func(int, *Issue) { t.Fatal("unexpected report for empty") })
	ValidateConditions(&fs, dupConds, &scratch, nil)
	if predicateIssueForField(nil, 0, Condition{}, nil) != IssueUnavailableField {
		t.Fatal("expected IssueUnavailableField for nil fields")
	}
}

func TestValidateConditionsLargeAndOversizedScratch(t *testing.T) {
	// Exercise map-backed path (>8 conditions) and oversized release (>256 entries).
	var fields testFieldCatalog
	var items []Condition
	for i := range 270 {
		fid := "f-" + strconv.Itoa(i)
		fields = append(fields, testField{
			ID: fid, Label: fid, Kind: KindText,
			Operators: []Operator{{ID: "eq", Label: "is"}},
		})
		items = append(items, Condition{ID: "id-" + strconv.Itoa(i), Field: fid, Operator: "eq", Text: "v"})
	}
	items[10].ID = ""
	items[11].Field = items[0].Field
	items[12].ID = items[0].ID

	var scratch Scratch
	for _, sc := range []*Scratch{&scratch, nil} {
		got := map[int]*Issue{}
		ValidateConditions(&fields, &testCondCatalog{items: items}, sc, func(i int, iss *Issue) { got[i] = iss })
		if got[10] != IssueConditionID || got[11] != IssueDuplicateField || got[12] != IssueConditionID || len(got) != 3 {
			t.Fatalf("large validation mismatch (scratch=%v): %+v", sc != nil, got)
		}
	}
	if scratch.seenIDs != nil || scratch.seenFields != nil {
		t.Fatal("oversized scratch maps were not released")
	}

	// Also verify ProjectChips trims oversized scratch buffers cleanly.
	chips := ProjectChips(&fields, &testCondCatalog{items: items}, "Unavailable", &scratch)
	if len(chips) != len(items) || chips[10].Issue != IssueConditionID || chips[11].Issue != IssueDuplicateField {
		t.Fatalf("large ProjectChips mismatch: len=%d", len(chips))
	}
	// Shrink back to small set to verify buffer trimming and zero retention.
	small := ProjectChips(&fields, conds(items[0]), "Unavailable", &scratch)
	if len(small) != 1 || small[0].Key != (ConditionKey{ID: "id-0", Occurrence: 1}) {
		t.Fatalf("small ProjectChips after shrink = %+v", small)
	}
	// Empty conditions clears chips cleanly.
	if empty := ProjectChips(&fields, conds(), "Unavailable", &scratch); empty != nil {
		t.Fatalf("expected nil chips for empty conditions, got %+v", empty)
	}
	if nilRes := ProjectChips(&fields, nil, "Unavailable", &scratch); nilRes != nil {
		t.Fatalf("expected nil chips for nil catalog, got %+v", nilRes)
	}
}

func TestHintsValueSummaryAndRowProjection(t *testing.T) {
	fs := sampleFields()
	var scratch Scratch

	// ComputeFieldHint cases (assert LocaleKey, Summary, and Disabled directly).
	if h := ComputeFieldHint(nil, 0, nil, "N/A", &scratch); h.LocaleKey != "filterFiniteChoices" || h.Summary != "" || !h.Disabled {
		t.Fatalf("nil fields hint = %+v", h)
	}
	if h := ComputeFieldHint(&fs, 99, nil, "N/A", &scratch); h.LocaleKey != "filterFiniteChoices" || !h.Disabled {
		t.Fatalf("oob field hint = %+v", h)
	}
	if h := ComputeFieldHint(&fs, 0, conds(), "N/A", &scratch); h.LocaleKey != "" || h.Summary != "" || h.Disabled {
		t.Fatalf("empty condition hint = %+v", h)
	}
	// Duplicate field.
	dup := conds(
		Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "b", Field: "project", Operator: "eq", Values: []string{"p2"}},
	)
	if h := ComputeFieldHint(&fs, 0, dup, "N/A", &scratch); h.LocaleKey != "filterDuplicateField" || h.Summary != "" || !h.Disabled {
		t.Fatalf("duplicate field hint = %+v", h)
	}
	// Non-choice / unary / missing operator.
	for _, idx := range []int{1, 2, 3, 4, 6} {
		if h := ComputeFieldHint(&fs, idx, conds(), "N/A", &scratch); h.LocaleKey != "filterFiniteChoices" || !h.Disabled {
			t.Fatalf("field %d hint = %+v, want filterFiniteChoices", idx, h)
		}
	}
	// Different operator.
	diffOp := conds(Condition{ID: "a", Field: "project", Operator: "neq", Values: []string{"p1"}})
	if h := ComputeFieldHint(&fs, 0, diffOp, "N/A", &scratch); h.LocaleKey != "filterDifferentOperator" || !h.Disabled {
		t.Fatalf("different op hint = %+v", h)
	}
	// Active value summary (including unavailable fallback & non-primary operator formatting).
	active := conds(Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"missing"}})
	if h := ComputeFieldHint(&fs, 0, active, "Value unavailable", &scratch); h.LocaleKey != "" || h.Summary != "Value unavailable" || h.Disabled {
		t.Fatalf("active summary hint = %+v", h)
	}
	if got := valueSummary(&fs, 0, Condition{Field: "project", Operator: "neq", Values: []string{"p1", "missing"}}, "", &scratch); got != "is not Atlas, missing" {
		t.Fatalf("raw diagnostic valueSummary = %q", got)
	}
	if got := valueSummary(&fs, 2, Condition{Field: "title", Operator: "contains", Text: "hello"}, "", &scratch); got != "hello" {
		t.Fatalf("text valueSummary = %q", got)
	}
	if got := valueSummary(&fs, 2, Condition{Field: "title", Operator: "empty"}, "", &scratch); got != "is empty" {
		t.Fatalf("unary non-primary valueSummary = %q", got)
	}

	// ProjectFieldRows and ProjectValueRows (both with and without scratch).
	if ProjectFieldRows(nil, nil, false, "N/A", &scratch) != nil {
		t.Fatal("expected nil rows for nil fields")
	}
	if ProjectValueRows(&fs, -1, nil, false, &scratch) != nil {
		t.Fatal("expected nil value rows for invalid field index")
	}
	fRows := ProjectFieldRows(&fs, active, false, "N/A", &scratch)
	fRowsNoSc := ProjectFieldRows(&fs, active, false, "N/A", nil)
	if !slices.Equal(fRows, fRowsNoSc) || len(fRows) != len(fs) || fRows[0].Hint != "N/A" || fRows[0].Disabled {
		t.Fatalf("ProjectFieldRows mismatch: %+v", fRows)
	}
	vRows := ProjectValueRows(&fs, 0, conds(Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}}), false, &scratch)
	vRowsNoSc := ProjectValueRows(&fs, 0, conds(Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}}), false, nil)
	if !slices.Equal(vRows, vRowsNoSc) || !vRows[0].Selected || vRows[1].Selected || !vRows[2].Disabled {
		t.Fatalf("ProjectValueRows mismatch: %+v", vRows)
	}

	// ProjectChips with duplicate IDs and unknown field fallback (both with & without scratch).
	cc := conds(
		Condition{ID: "dup", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "dup", Field: "unknown", Operator: "eq", Values: []string{"x"}},
	)
	c1 := ProjectChips(&fs, cc, "Unavailable", &scratch)
	c2 := ProjectChips(&fs, cc, "Unavailable", nil)
	if !slices.Equal(c1, c2) || len(c1) != 2 {
		t.Fatalf("ProjectChips mismatch: %+v vs %+v", c1, c2)
	}
	if c1[1].Key != (ConditionKey{ID: "dup", Occurrence: 2}) || c1[1].FieldIndex != -1 || c1[1].FieldLabel != "unknown" || c1[1].RawSummary != "x" || c1[1].DisplaySummary != "Unavailable" || c1[1].Issue != IssueConditionID {
		t.Fatalf("unexpected second chip: %+v", c1[1])
	}

	// Oversized row projections (>256) never pin large slices in Scratch, and
	// ReleaseMenuRows detaches retained rows without mutating prior slices in place.
	var bigOpts []Option
	for i := range 300 {
		bigOpts = append(bigOpts, Option{ID: "o-" + strconv.Itoa(i), Label: "Opt " + strconv.Itoa(i)})
	}
	bigFields := testFieldCatalog{{ID: "big", Label: "Big", Kind: KindChoice, Operators: []Operator{{ID: "eq", Label: "is"}}, Options: bigOpts}}
	bigRows := ProjectValueRows(&bigFields, 0, conds(), false, &scratch)
	if len(bigRows) != 300 || scratch.rows != nil {
		t.Fatalf("oversized ProjectValueRows pinned scratch: len=%d scratch.rows=%v", len(bigRows), scratch.rows != nil)
	}
	// Cached-size rows are detached cleanly by ReleaseMenuRows while leaving the
	// caller's previous slice contents intact for any exiting frame.
	var st State
	held := ProjectFieldRows(&fs, conds(), false, "N/A", &st.Scratch)
	if len(held) == 0 || st.Scratch.rows == nil {
		t.Fatal("expected cached rows in Scratch")
	}
	firstLabel := held[0].Label
	st.ReleaseMenuRows()
	if st.Scratch.rows != nil {
		t.Fatal("ReleaseMenuRows did not detach Scratch.rows")
	}
	if held[0].Label != firstLabel {
		t.Fatal("ReleaseMenuRows mutated previously returned slice in place")
	}
}

func TestGeometryAndLayoutHelpers(t *testing.T) {
	if resolveMenuStyle(CascadingMenu, 800) != CascadingMenu {
		t.Fatal("800 DIP should allow CascadingMenu")
	}
	if resolveMenuStyle(CascadingMenu, 799) != ClickMenu {
		t.Fatal("799 DIP must clamp to ClickMenu")
	}
	if resolveMenuStyle(ClickMenu, 1200) != ClickMenu {
		t.Fatal("ClickMenu should remain ClickMenu")
	}
	if resolveMenuStyle(CascadingMenu, float32(math.NaN())) != ClickMenu {
		t.Fatal("NaN viewport must clamp to ClickMenu")
	}
	if !IsNarrow(true, 900) || !IsNarrow(false, 519) || IsNarrow(false, 520) || IsNarrow(false, 0) || IsNarrow(false, float32(math.Inf(1))) {
		t.Fatal("IsNarrow mismatch")
	}
	if w := ClickMenuWidth(1000); w != 248 {
		t.Fatalf("ClickMenuWidth(1000) = %v, want 248", w)
	}
	if w := ClickMenuWidth(200); w != 176 {
		t.Fatalf("ClickMenuWidth(200) = %v, want 176", w)
	}
	if w := ClickMenuWidth(10); w != 0 {
		t.Fatalf("ClickMenuWidth(10) = %v, want 0", w)
	}
	if !ClickMenuFitsEnd(200, 100, 0, 500, 248, false) || ClickMenuFitsEnd(50, 100, 0, 500, 248, false) {
		t.Fatal("ClickMenuFitsEnd LTR mismatch")
	}
	if !ClickMenuFitsEnd(100, 100, 0, 500, 248, true) || ClickMenuFitsEnd(300, 100, 0, 500, 248, true) {
		t.Fatal("ClickMenuFitsEnd RTL mismatch")
	}
	if h := MenuListHeight(0, 30, 800); h != 0 {
		t.Fatalf("MenuListHeight(0) = %v", h)
	}
	if h := MenuListHeight(5, 30, 800); h != 150 {
		t.Fatalf("MenuListHeight(5) = %v, want 150", h)
	}
	if h := MenuListHeight(50, 30, 400); h != 220 {
		t.Fatalf("MenuListHeight(50, 400) = %v, want 220", h)
	}
	if h := MenuListHeight(50, 30, 1000); h != 320 {
		t.Fatalf("MenuListHeight(50, 1000) = %v, want 320", h)
	}
}

func TestSteadyStateZeroAllocations(t *testing.T) {
	fs := sampleFields()
	cc := conds(
		Condition{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "c2", Field: "title", Operator: "contains", Text: "alpha"},
		Condition{ID: "c3", Field: "due", Operator: "on", Text: "2026-01-15"},
	)
	var st State
	// Warm up scratch buffers.
	ProjectChips(&fs, cc, "Unavailable", &st.Scratch)
	ProjectFieldRows(&fs, cc, false, "Unavailable", &st.Scratch)
	ProjectValueRows(&fs, 0, cc, false, &st.Scratch)
	ValidateConditions(&fs, cc, &st.Scratch, func(int, *Issue) {})

	allocs := testing.AllocsPerRun(200, func() {
		ValidateConditions(&fs, cc, &st.Scratch, func(int, *Issue) {})
		_ = ProjectChips(&fs, cc, "Unavailable", &st.Scratch)
		_ = ProjectFieldRows(&fs, cc, false, "Unavailable", &st.Scratch)
		_ = ProjectValueRows(&fs, 0, cc, false, &st.Scratch)
	})
	if allocs > 0 {
		t.Fatalf("steady-state filtercore projection allocated %.2f allocs/run, want 0", allocs)
	}
}

type countingFieldCatalog struct {
	base      testFieldCatalog
	fieldAtN  int
	optionAtN int
}

func (c *countingFieldCatalog) FieldCount() int { return c.base.FieldCount() }
func (c *countingFieldCatalog) FieldAt(i int) FieldMeta {
	c.fieldAtN++
	return c.base.FieldAt(i)
}
func (c *countingFieldCatalog) OperatorCount(i int) int      { return c.base.OperatorCount(i) }
func (c *countingFieldCatalog) OperatorAt(i, j int) Operator { return c.base.OperatorAt(i, j) }
func (c *countingFieldCatalog) OptionCount(i int) int        { return c.base.OptionCount(i) }
func (c *countingFieldCatalog) OptionAt(i, j int) Option {
	c.optionAtN++
	return c.base.OptionAt(i, j)
}

func TestProjectChipsAvoidsRedundantLookupsAndSummaryWork(t *testing.T) {
	fields := make(testFieldCatalog, 20)
	opts := make([]Option, 20)
	for i := range opts {
		opts[i] = Option{ID: "opt-" + strconv.Itoa(i), Label: "Option " + strconv.Itoa(i)}
	}
	for i := range fields {
		fields[i] = FieldMetaWithOpsAndOpts(i, opts)
	}
	conditions := make([]Condition, 12)
	for i := range conditions {
		conditions[i] = Condition{
			ID:       "c-" + strconv.Itoa(i),
			Field:    "f-" + strconv.Itoa(19-i),
			Operator: "in",
			Values:   []string{"opt-0", "opt-19"},
		}
	}
	cc := conds(conditions...)
	counted := &countingFieldCatalog{base: fields}
	var scratch Scratch
	chips := ProjectChips(counted, cc, "Unavailable", &scratch)
	if len(chips) != len(conditions) {
		t.Fatalf("len(chips) = %d, want %d", len(chips), len(conditions))
	}
	for i, chip := range chips {
		if chip.RawSummary != "Option 0, Option 19" || chip.DisplaySummary != chip.RawSummary || chip.Issue != nil {
			t.Fatalf("chip[%d] = %+v", i, chip)
		}
	}
	// With indexed field lookup + single-pass raw/display summary, FieldAt should stay
	// linear in fieldCount+condCount rather than scanning all fields twice per condition,
	// and OptionAt should not rescan options twice for identical RawSummary/DisplaySummary.
	if counted.fieldAtN > len(fields)+len(conditions)*3 {
		t.Fatalf("ProjectChips scanned FieldAt %d times for %d fields x %d conditions", counted.fieldAtN, len(fields), len(conditions))
	}
	// Each condition has 2 values over 20 options: validation + single summary pass <= 12 * (20 + 20) + margin.
	if counted.optionAtN > len(conditions)*len(opts)*2+len(conditions)*4 {
		t.Fatalf("ProjectChips scanned OptionAt %d times (expected single summary pass without redundant rescan)", counted.optionAtN)
	}
}

func FieldMetaWithOpsAndOpts(i int, opts []Option) testField {
	return testField{
		ID:        "f-" + strconv.Itoa(i),
		Label:     "Field " + strconv.Itoa(i),
		Kind:      KindMultiple,
		Operators: []Operator{{ID: "in", Label: "is any of"}},
		Options:   opts,
	}
}

func TestValueSelectionRequiresSingleCompatibleCondition(t *testing.T) {
	fc := testFieldCatalog{{ID: "f", Kind: KindChoice, Operators: []Operator{{ID: "eq"}, {ID: "neq"}}, Options: []Option{{ID: "a"}}}}
	good := Condition{Field: "f", Operator: "eq", Values: []string{"a"}}
	other, mixed := good, good
	other.Operator = "neq"
	mixed.Text = "x"
	for name, cc := range map[string]*testCondCatalog{"other": conds(other), "duplicate": conds(good, good), "mixed": conds(mixed), "valid": conds(good)} {
		if got := ProjectValueRows(&fc, 0, cc, true, nil)[0].Selected; got != (name == "valid") {
			t.Errorf("%s selection = %v", name, got)
		}
	}
}
