package filtercore

import (
	"math"
	"strconv"
	"testing"
)

func TestUnaryOperatorSummaries(t *testing.T) {
	fs := sampleFields()
	var scratch Scratch

	t.Run("primary-unary", func(t *testing.T) {
		cc := conds(Condition{ID: "u1", Field: "unary", Operator: "set"})
		chips := ProjectChips(&fs, cc, "Unavailable", &scratch)
		if len(chips) != 1 {
			t.Fatalf("len(chips) = %d, want 1", len(chips))
		}
		if chips[0].Issue != nil {
			t.Fatalf("unexpected issue: %v", chips[0].Issue)
		}
		if chips[0].RawSummary != "is set" || chips[0].DisplaySummary != "is set" {
			t.Fatalf("primary unary summaries = (%q, %q), want (%q, %q)", chips[0].RawSummary, chips[0].DisplaySummary, "is set", "is set")
		}
	})

	t.Run("non-primary-unary", func(t *testing.T) {
		cc := conds(Condition{ID: "u2", Field: "title", Operator: "empty"})
		chips := ProjectChips(&fs, cc, "Unavailable", &scratch)
		if len(chips) != 1 {
			t.Fatalf("len(chips) = %d, want 1", len(chips))
		}
		if chips[0].Issue != nil {
			t.Fatalf("unexpected issue: %v", chips[0].Issue)
		}
		if chips[0].RawSummary != "is empty" || chips[0].DisplaySummary != "is empty" {
			t.Fatalf("non-primary unary summaries = (%q, %q), want (%q, %q)", chips[0].RawSummary, chips[0].DisplaySummary, "is empty", "is empty")
		}
	})

	t.Run("unary-carrying-illegal-value", func(t *testing.T) {
		cc := conds(
			Condition{ID: "u3", Field: "unary", Operator: "set", Text: "extra"},
			Condition{ID: "u4", Field: "title", Operator: "empty", Values: []string{"v1"}},
		)
		chips := ProjectChips(&fs, cc, "Unavailable", &scratch)
		if len(chips) != 2 {
			t.Fatalf("len(chips) = %d, want 2", len(chips))
		}
		if chips[0].Issue != IssueUnaryValue || chips[0].RawSummary != "extra" {
			t.Fatalf("primary unary with text = (%+v)", chips[0])
		}
		if chips[1].Issue != IssueUnaryValue || chips[1].RawSummary != "is empty v1" {
			t.Fatalf("non-primary unary with values = (%+v)", chips[1])
		}
	})
}

type countingCondCatalog struct {
	items []Condition
	atN   int
}

func (c *countingCondCatalog) ConditionCount() int { return len(c.items) }
func (c *countingCondCatalog) ConditionAt(i int) Condition {
	c.atN++
	return c.items[i]
}
func (c *countingCondCatalog) IsNil() bool { return c.items == nil }

func TestProjectFieldRowsLinearConditionScans(t *testing.T) {
	const n = 100
	fields := make(testFieldCatalog, n)
	items := make([]Condition, 0, n+1)
	for i := range n {
		fid := "f-" + strconv.Itoa(i)
		fields[i] = testField{
			ID:        fid,
			Label:     "Field " + strconv.Itoa(i),
			Kind:      KindChoice,
			Operators: []Operator{{ID: "eq", Label: "is"}},
			Options:   []Option{{ID: "o1", Label: "Opt 1"}},
		}
		items = append(items, Condition{
			ID:       "c-" + strconv.Itoa(i),
			Field:    fid,
			Operator: "eq",
			Values:   []string{"o1"},
		})
	}
	// Duplicate condition for f-0 to verify duplicate-field disabled hint stays accurate.
	items = append(items, Condition{
		ID:       "c-dup",
		Field:    "f-0",
		Operator: "eq",
		Values:   []string{"o1"},
	})
	cc := &countingCondCatalog{items: items}
	var scratch Scratch
	rows := ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
	if len(rows) != n {
		t.Fatalf("len(rows) = %d, want %d", len(rows), n)
	}
	if !rows[0].Disabled || rows[0].HintLocaleKey != "filterDuplicateField" {
		t.Fatalf("duplicate field row[0] = %+v, want disabled filterDuplicateField", rows[0])
	}
	if rows[1].Disabled || rows[1].Hint != "Opt 1" {
		t.Fatalf("valid field row[1] = %+v, want enabled Opt 1", rows[1])
	}
	// O(F+C) allows one scan of C to index plus up to one fetch per single-condition field.
	if cc.atN > len(items)*3 {
		t.Fatalf("ProjectFieldRows called ConditionAt %d times for %d fields x %d conditions, want O(F+C)", cc.atN, n, len(items))
	}
}

func TestDuplicateOptionIDConsistency(t *testing.T) {
	cases := []struct {
		name string
		opts []Option
	}{
		{
			name: "enabled-then-disabled",
			opts: []Option{
				{ID: "dup", Label: "First", Disabled: false},
				{ID: "dup", Label: "Last", Disabled: true},
				{ID: "ok", Label: "Clean", Disabled: false},
			},
		},
		{
			name: "disabled-then-enabled",
			opts: []Option{
				{ID: "dup", Label: "First", Disabled: true},
				{ID: "dup", Label: "Last", Disabled: false},
				{ID: "ok", Label: "Clean", Disabled: false},
			},
		},
	}

	for _, tc := range cases {
		t.Run("choice/"+tc.name, func(t *testing.T) {
			fs := testFieldCatalog{{
				ID:        "f",
				Label:     "Field",
				Kind:      KindChoice,
				Operators: []Operator{{ID: "eq", Label: "is"}},
				Options:   tc.opts,
			}}
			var st State
			cc := conds(Condition{ID: "c1", Field: "f", Operator: "eq", Values: []string{"dup"}})

			var gotIssue *Issue
			ValidateConditions(&fs, cc, &st.Scratch, func(_ int, iss *Issue) { gotIssue = iss })
			if gotIssue != IssueUnavailableValue {
				t.Fatalf("ValidateConditions issue = %v, want IssueUnavailableValue", gotIssue)
			}
			if _, _, _, ok := st.SelectTargetValue(ConditionKey{}, conds(), &fs, "f", "dup"); ok {
				t.Fatal("SelectTargetValue accepted ambiguous duplicate option ID")
			}
			chips := ProjectChips(&fs, cc, "Unavailable", &st.Scratch)
			if len(chips) != 1 || chips[0].RawSummary != "dup" || chips[0].DisplaySummary != "Unavailable" || chips[0].Issue != IssueUnavailableValue {
				t.Fatalf("ProjectChips for duplicate option ID = %+v", chips[0])
			}
			rows := ProjectValueRows(&fs, 0, cc, false, &st.Scratch)
			if len(rows) != 2 {
				t.Fatalf("ProjectValueRows len = %d, want 2 (deduplicated ambiguous row + clean row): %+v", len(rows), rows)
			}
			if rows[0].ID != "dup" || !rows[0].Disabled || rows[0].Selected {
				t.Fatalf("ambiguous row = %+v, want ID=dup Disabled=true Selected=false", rows[0])
			}
			if rows[1].ID != "ok" || rows[1].Disabled {
				t.Fatalf("clean row = %+v, want enabled ok", rows[1])
			}
		})

		t.Run("multiple-large/"+tc.name, func(t *testing.T) {
			opts := append([]Option{}, tc.opts...)
			for i := range 12 {
				opts = append(opts, Option{ID: "o-" + strconv.Itoa(i), Label: "Opt " + strconv.Itoa(i)})
			}
			fs := testFieldCatalog{{
				ID:        "tags",
				Label:     "Tags",
				Kind:      KindMultiple,
				Operators: []Operator{{ID: "in", Label: "in"}},
				Options:   opts,
			}}
			cc := conds(Condition{ID: "c1", Field: "tags", Operator: "in", Values: []string{"ok", "dup"}})
			var scratch Scratch
			var gotIssue *Issue
			ValidateConditions(&fs, cc, &scratch, func(_ int, iss *Issue) { gotIssue = iss })
			if gotIssue != IssueUnavailableValue {
				t.Fatalf("large Multiple ValidateConditions issue = %v, want IssueUnavailableValue", gotIssue)
			}
			chips := ProjectChips(&fs, cc, "Unavailable", &scratch)
			if len(chips) != 1 || chips[0].RawSummary != "Clean, dup" || chips[0].DisplaySummary != "Clean, Unavailable" {
				t.Fatalf("large Multiple ProjectChips = %+v", chips[0])
			}
		})
	}
}

func TestSelectTargetValueCollisionPreservesHoles(t *testing.T) {
	fs := testFieldCatalog{{
		ID:        "target",
		Label:     "Target",
		Kind:      KindChoice,
		Operators: []Operator{{ID: "eq", Label: "is"}},
		Options:   []Option{{ID: "v1", Label: "V1"}},
	}}
	items := []Condition{{ID: "target", Field: "other-0", Operator: "eq", Text: "x"}}
	for i := 1; i <= 20; i++ {
		if i == 2 {
			continue // leave hole at condition-2
		}
		items = append(items, Condition{
			ID:       "condition-" + strconv.Itoa(i),
			Field:    "other-" + strconv.Itoa(i),
			Operator: "eq",
			Text:     "x",
		})
	}
	var st State
	next, _, _, ok := st.SelectTargetValue(ConditionKey{}, conds(items...), &fs, "target", "v1")
	if !ok || next[len(next)-1].ID != "condition-2" {
		t.Fatalf("first collision ID = %q (ok=%v), want condition-2", next[len(next)-1].ID, ok)
	}
	// Remove target condition again, keep condition-2 occupied, next should skip to condition-21.
	next[len(next)-1].Field = "other-2"
	next2, _, _, ok := st.SelectTargetValue(ConditionKey{}, conds(next...), &fs, "target", "v1")
	if !ok || next2[len(next2)-1].ID != "condition-21" {
		t.Fatalf("second collision ID = %q (ok=%v), want condition-21", next2[len(next2)-1].ID, ok)
	}
}

func TestScratchNearCapZeroAllocSteadyState(t *testing.T) {
	for _, n := range []int{200, maxReusableEntries} {
		t.Run("n-"+strconv.Itoa(n), func(t *testing.T) {
			fields := make(testFieldCatalog, n)
			items := make([]Condition, n)
			opts := make([]Option, n)
			for i := range n {
				opts[i] = Option{ID: "o-" + strconv.Itoa(i), Label: "Opt " + strconv.Itoa(i)}
			}
			for i := range n {
				fid := "f-" + strconv.Itoa(i)
				fields[i] = testField{
					ID:        fid,
					Label:     "Field " + strconv.Itoa(i),
					Kind:      KindChoice,
					Operators: []Operator{{ID: "eq", Label: "is"}},
					Options:   []Option{{ID: "o-0", Label: "Opt 0"}},
				}
				items[i] = Condition{
					ID:       "c-" + strconv.Itoa(i),
					Field:    fid,
					Operator: "eq",
					Values:   []string{"o-0"},
				}
			}
			fields[0].Options = opts
			cc := &testCondCatalog{items: items}

			var scratch Scratch
			// Warm up once.
			_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
			if cap(scratch.rows) < n {
				t.Fatalf("ProjectFieldRows did not retain scratch.rows cap=%d for n=%d", cap(scratch.rows), n)
			}
			allocsField := testing.AllocsPerRun(50, func() {
				_ = ProjectFieldRows(&fields, cc, false, "Unavailable", &scratch)
			})
			if allocsField > 0 {
				t.Fatalf("warm ProjectFieldRows(n=%d) allocated %.2f allocs/run, want 0", n, allocsField)
			}

			_ = ProjectValueRows(&fields, 0, cc, false, &scratch)
			allocsValue := testing.AllocsPerRun(50, func() {
				_ = ProjectValueRows(&fields, 0, cc, false, &scratch)
			})
			if allocsValue > 0 {
				t.Fatalf("warm ProjectValueRows(n=%d) allocated %.2f allocs/run, want 0", n, allocsValue)
			}

			_ = ProjectChips(&fields, cc, "Unavailable", &scratch)
			if cap(scratch.chips) < n {
				t.Fatalf("ProjectChips did not retain scratch.chips cap=%d for n=%d", cap(scratch.chips), n)
			}
			allocsChips := testing.AllocsPerRun(50, func() {
				_ = ProjectChips(&fields, cc, "Unavailable", &scratch)
			})
			if allocsChips > 0 {
				t.Fatalf("warm ProjectChips(n=%d) allocated %.2f allocs/run, want 0", n, allocsChips)
			}
		})
	}
}

func TestMenuListHeightNonPositiveRowHeight(t *testing.T) {
	if h := MenuListHeight(3, -5, 600); h != 0 {
		t.Fatalf("MenuListHeight(3, -5, 600) = %v, want 0", h)
	}
	if h := MenuListHeight(1_000_000, -math.MaxFloat32, 600); h != 0 {
		t.Fatalf("MenuListHeight(extreme negative) = %v, want 0", h)
	}
	if h := MenuListHeight(3, 0, 600); h != 0 {
		t.Fatalf("MenuListHeight(3, 0, 600) = %v, want 0", h)
	}
}

func TestHandleMenuPageNavSkipsDisabled(t *testing.T) {
	rows := make([]Row, 50)
	for i := range rows {
		rows[i] = Row{ID: "o-" + strconv.Itoa(i), Label: "Opt " + strconv.Itoa(i), Disabled: i != 0 && i != 49}
	}
	var st State
	st.Begin(false)
	st.FieldIndex = 0
	st.HandleMenuPageNav(rows, 1, 10)
	if st.FieldIndex != 49 {
		t.Fatalf("PageDown from 0 landed on %d, want 49", st.FieldIndex)
	}
	// Another PageDown at the end stays on 49 without wrapping.
	st.HandleMenuPageNav(rows, 1, 10)
	if st.FieldIndex != 49 {
		t.Fatalf("PageDown at end landed on %d, want 49", st.FieldIndex)
	}
	// PageUp from 49 skips disabled items back to 0.
	st.HandleMenuPageNav(rows, -1, 10)
	if st.FieldIndex != 0 {
		t.Fatalf("PageUp from 49 landed on %d, want 0", st.FieldIndex)
	}
	// All disabled yields -1.
	allDis := []Row{{ID: "a", Disabled: true}, {ID: "b", Disabled: true}}
	st.FieldIndex = 0
	st.HandleMenuPageNav(allDis, 1, 5)
	if st.FieldIndex != -1 {
		t.Fatalf("PageDown on all-disabled landed on %d, want -1", st.FieldIndex)
	}
}

func TestApplyPendingReturnFieldResolvesByID(t *testing.T) {
	var st State
	st.Begin(false)
	st.FieldIndex = 0
	st.Enter("project")
	st.Back()
	reordered := []Row{
		{ID: "status", Label: "Run status"},
		{ID: "project", Label: "Project"},
	}
	st.ApplyPendingReturnField(reordered)
	if st.FieldIndex != 1 {
		t.Fatalf("ReturnField after reorder = %d, want 1", st.FieldIndex)
	}
	// When the returning field is removed or disabled, fall back to nearest enabled.
	st.Enter("project")
	st.Back()
	missing := []Row{
		{ID: "status", Label: "Run status", Disabled: true},
		{ID: "unread", Label: "Unread"},
	}
	st.ApplyPendingReturnField(missing)
	if st.FieldIndex != 1 {
		t.Fatalf("ReturnField fallback = %d, want 1", st.FieldIndex)
	}
}
