package filtercore

import (
	"slices"
	"strconv"
	"testing"
)

func FuzzValidateAndProjectChips(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, uint8(6))
	f.Add([]byte{255, 0, 128, 64, 32, 16, 8, 4}, uint8(15))
	f.Add([]byte{}, uint8(0))

	f.Fuzz(func(t *testing.T, data []byte, condCount uint8) {
		fs := sampleFields()
		n := int(condCount) % 24
		items := make([]Condition, n)
		for i := range n {
			b := byte(i)
			if len(data) > 0 {
				b = data[i%len(data)]
			}
			id := "id-" + strconv.Itoa(int(b%5))
			if b%7 == 0 {
				id = ""
			}
			fieldID := "missing"
			if int(b%8) < len(fs) {
				fieldID = fs[int(b%8)].ID
			}
			opID := "eq"
			switch (b / 8) % 5 {
			case 1:
				opID = "neq"
			case 2:
				opID = "in"
			case 3:
				opID = "empty"
			case 4:
				opID = "on"
			}
			var text string
			var vals []string
			switch (b / 16) % 5 {
			case 0:
				vals = []string{"p1"}
			case 1:
				vals = []string{"p3", "p1"}
			case 2:
				text = "2024-02-29"
			case 3:
				text = "  hello  "
			case 4:
				vals = []string{"t1", "t2", "t1"}
			}
			items[i] = Condition{ID: id, Field: fieldID, Operator: opID, Text: text, Values: vals}
		}

		cc := &testCondCatalog{items: items}
		var scratch Scratch
		chipsSc := ProjectChips(&fs, cc, "Unavailable", &scratch)
		chipsNo := ProjectChips(&fs, cc, "Unavailable", nil)
		if !slices.Equal(chipsSc, chipsNo) {
			t.Fatalf("ProjectChips scratch vs nil mismatch: %+v != %+v", chipsSc, chipsNo)
		}
		if len(chipsSc) != len(items) {
			t.Fatalf("len(chips)=%d != len(items)=%d", len(chipsSc), len(items))
		}

		// Cross-check validation issues against ValidateConditions oracle.
		wantIssues := make([]*Issue, len(items))
		ValidateConditions(&fs, cc, &scratch, func(idx int, iss *Issue) {
			wantIssues[idx] = iss
		})
		for i, ch := range chipsSc {
			if ch.Issue != wantIssues[i] {
				t.Fatalf("chip[%d].Issue=%v != ValidateConditions=%v", i, ch.Issue, wantIssues[i])
			}
			if gotIdx := ch.Key.indexIn(cc); gotIdx != i {
				t.Fatalf("chip[%d].Key=%+v resolved to %d", i, ch.Key, gotIdx)
			}
		}

		// Verify RemoveCondition detaches slice and yields valid neighbor.
		if len(chipsSc) > 0 {
			pick := len(chipsSc) / 2
			origCopy := copyConditions(cc)
			next, neighbor, ok := RemoveCondition(cc, chipsSc[pick].Key)
			if !ok || len(next) != len(items)-1 {
				t.Fatalf("RemoveCondition(%+v): len=%d ok=%v", chipsSc[pick].Key, len(next), ok)
			}
			if len(next) > 0 {
				nextCat := &testCondCatalog{items: next}
				if neighbor.indexIn(nextCat) < 0 {
					t.Fatalf("neighbor %+v not found in post-removal slice", neighbor)
				}
				next[0].ID = "mutated-copy"
			}
			// Original catalog must remain untouched.
			if !sameConditions(origCopy, false, cc) {
				t.Fatal("RemoveCondition aliased original catalog")
			}
		}
	})
}

func FuzzStateSyncSelectAndMenuNav(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9}, float32(820))
	f.Add([]byte{9, 0, 4, 3, 5, 2, 1, 7, 2, 5, 6, 1, 8, 4}, float32(480))

	f.Fuzz(func(t *testing.T, ops []byte, viewportW float32) {
		fs := sampleFields()
		var s State
		conditions := []Condition{
			{ID: "init", Field: "project", Operator: "eq", Values: []string{"p1"}},
		}
		scope := "s0"
		rev := uint64(0)

		for i := 0; i+1 < len(ops) && i < 200; i += 2 {
			op := ops[i]
			arg := ops[i+1]
			cc := &testCondCatalog{items: conditions, isNil: conditions == nil}
			switch op % 9 {
			case 0:
				wasOpen := s.Open
				s.Sync(scope, rev, cc)
				s.SyncMenuStyle(MenuStyle(arg%2), viewportW, wasOpen)
			case 1:
				s.Begin(arg&1 != 0)
			case 2:
				if arg&1 != 0 {
					s.Enter(fs[int(arg)%len(fs)].ID)
				} else {
					s.Back()
				}
			case 3:
				var rows []Row
				if s.Field == "" {
					rows = ProjectFieldRows(&fs, cc, arg&1 != 0, "Unavailable", &s.Scratch)
				} else if fi := FindFieldIndex(&fs, s.Field); fi >= 0 {
					rows = ProjectValueRows(&fs, fi, cc, arg&1 != 0, &s.Scratch)
				}
				s.ApplyPendingLastItem(rows)
				action := NavAction(arg % 8)
				res := s.HandleMenuNav(rows, action)
				if res == NavContinue {
					active := *s.ActiveIndexPtr()
					if active >= 0 {
						if active >= len(rows) || rows[active].Disabled {
							t.Fatalf("HandleMenuNav(%v) landed on invalid/disabled active=%d (len=%d)", action, active, len(rows))
						}
					}
				}
				_, _ = s.ConsumeScrollTarget()
			case 4:
				fi := int(arg) % len(fs)
				fid := fs[fi].ID
				optID := "p" + strconv.Itoa(int(arg%4)+1)
				hint := ComputeFieldHint(&fs, fi, cc, "Unavailable", &s.Scratch)
				if next, _, _, ok := s.SelectValueByID(cc, &fs, fid, optID); ok {
					if hint.Disabled {
						t.Fatalf("SelectValueByID(%q, %q) succeeded while field hint was disabled (%+v)", fid, optID, hint)
					}
					// Selected condition for fid must pass predicate validation.
					var found bool
					for _, c := range next {
						if c.Field == fid {
							found = true
							if iss := predicateIssueWithFields(&fs, c, nil, &s.Scratch); iss != nil {
								t.Fatalf("SelectValueByID(%q, %q) produced invalid condition %+v: %v", fid, optID, c, iss)
							}
						}
					}
					if !found {
						t.Fatalf("SelectValueByID(%q, %q) omitted target field", fid, optID)
					}
					conditions = next
				}
			case 5:
				if len(conditions) > 0 {
					idx := int(arg) % len(conditions)
					key := keyAt(conditions, idx)
					if next, _, ok := RemoveCondition(cc, key); ok {
						conditions = next
					}
				}
			case 6:
				s.TrackPointer(float32(arg), float32(op), arg&1 != 0)
			case 7:
				if arg&1 != 0 {
					scope = "s" + strconv.Itoa(int(arg%3))
				} else {
					rev++
				}
			case 8:
				s.ResetOnUnmount()
			}
		}
	})
}
