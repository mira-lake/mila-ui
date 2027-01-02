package envcore

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func refValidName(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		b := key[i]
		if b == '_' || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
			continue
		}
		if i > 0 && b >= '0' && b <= '9' {
			continue
		}
		return false
	}
	return true
}

func refInvalidTextLocation(s string) (int, int) {
	line, col := 1, 1
	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && sz == 1 {
			return line, col
		}
		if r == '\n' {
			line++
			col = 1
			i += sz
			continue
		}
		if r == '\r' || r == '\t' {
			col++
			i += sz
			continue
		}
		if unicode.IsControl(r) {
			return line, col
		}
		col++
		i += sz
	}
	return 0, 0
}

func FuzzParseFormatRoundTrip(f *testing.F) {
	f.Add("A=1\nB=\"two\\n\\r\\t\\\\\\\"\\$x\"\nC='single # not comment'\n")
	f.Add("# comment\r\nexport KEY = value # inline\r\nCOLOR=#ff0088\r\n")
	f.Add("EMPTY=\nSPACES=   \n")
	f.Add("A=1\nA=2\n")
	f.Add("BAD=\"unclosed\nline2")
	f.Add("BAD=\"\\q\"")
	f.Add("BAD='ok' trailing")
	f.Add("A=ok\x00bad")
	f.Add("A=中文\xff")
	f.Add("A=1\n# " + strings.Repeat("x", 600) + "\n")

	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			return
		}
		normalized := strings.ReplaceAll(raw, "\r\n", "\n")
		wantBadLine, wantBadCol := refInvalidTextLocation(normalized)
		gotBadLine, gotBadCol := InvalidTextLocation(normalized)
		if gotBadLine != wantBadLine || gotBadCol != wantBadCol {
			t.Fatalf("InvalidTextLocation mismatch: got=(%d,%d) want=(%d,%d)", gotBadLine, gotBadCol, wantBadLine, wantBadCol)
		}

		pairs, err := Parse(raw)
		if wantBadLine != 0 {
			var p *Problem
			if pairs != nil || !errors.As(err, &p) || p.Code != "text" || p.Line != wantBadLine || p.Column != wantBadCol {
				t.Fatalf("invalid text not reported accurately: pairs=%v err=%v want=(text %d:%d)",
					pairs, err, wantBadLine, wantBadCol)
			}
			return
		}

		if err != nil {
			var p *Problem
			if pairs != nil || !errors.As(err, &p) {
				t.Fatalf("Parse error must return nil pairs and *Problem: pairs=%v err=%v", pairs, err)
			}
			if p.Line < 1 || p.Column < 1 || p.Code == "" || p.Error() == "" {
				t.Fatalf("malformed Parse Problem: %+v", p)
			}
			return
		}

		// Successful parse must produce valid, unique pairs.
		if issues := Validate(pairs); len(issues) != 0 {
			t.Fatalf("Parse succeeded with invalid pairs: issues=%+v pairs=%+v", issues, pairs)
		}
		seen := make(map[string]bool, len(pairs))
		for _, pair := range pairs {
			if !ValidName(pair.Key) || !ValidText(pair.Value) || seen[pair.Key] {
				t.Fatalf("Parse returned invalid/duplicate pair: %+v", pair)
			}
			seen[pair.Key] = true
		}

		// Format -> Parse -> Format canonical round-trip.
		formatted, fErr := Format(pairs)
		if fErr != nil {
			t.Fatalf("Format failed on parsed pairs: %v", fErr)
		}
		formatted2, issues := FormatPairs(pairs)
		if len(issues) != 0 || formatted2 != formatted {
			t.Fatalf("FormatPairs disagreed with Format: (%q, %+v) vs %q", formatted2, issues, formatted)
		}
		reparsed, rErr := Parse(formatted)
		if rErr != nil {
			t.Fatalf("Parse(Format(pairs)) failed: %v\nformatted:\n%s", rErr, formatted)
		}
		if !slices.Equal(reparsed, pairs) {
			t.Fatalf("round-trip mismatch:\ngot =%#v\nwant=%#v\nformatted:\n%s", reparsed, pairs, formatted)
		}
		reformatted, rfErr := Format(reparsed)
		if rfErr != nil || reformatted != formatted {
			t.Fatalf("Format not idempotent: err=%v\nfirst =%q\nsecond=%q", rfErr, formatted, reformatted)
		}
	})
}

func FuzzFormatValidatePairs(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4}, "val\\with\"$pecial\n\r\t|中文🙂|plain")
	f.Add([]byte{1, 1, 2}, "dup1|dup2|ok")
	f.Add([]byte{7, 0, 3}, "secret_sentinel_value|\x00bad|good")

	f.Fuzz(func(t *testing.T, meta []byte, valuesRaw string) {
		if len(valuesRaw) > 2048 {
			return
		}
		if len(meta) > 32 {
			meta = meta[:32]
		}
		vals := strings.Split(valuesRaw, "|")
		pairs := make([]Pair, len(meta))
		for i, b := range meta {
			var key string
			switch b % 8 {
			case 0:
				key = "KEY_" + strconv.Itoa(i)
			case 1:
				key = "DUP_KEY"
			case 2:
				key = "_valid_0" + strconv.Itoa(int(b%4))
			case 3:
				key = ""
			case 4:
				key = "9BAD"
			case 5:
				key = "A-B"
			case 6:
				key = "aZ_" + strconv.Itoa(int(b))
			case 7:
				key = "中文"
			}
			val := ""
			if len(vals) > 0 {
				val = vals[i%len(vals)]
			}
			pairs[i] = Pair{Key: key, Value: val}
			if ValidName(key) != refValidName(key) {
				t.Fatalf("ValidName(%q) != oracle", key)
			}
		}

		// Independent Validate oracle.
		counts := make(map[string]int, len(pairs))
		for _, p := range pairs {
			counts[p.Key]++
		}
		var wantIssues []Problem
		for i, p := range pairs {
			code := ""
			switch {
			case !refValidName(p.Key):
				code = "name"
			case counts[p.Key] > 1:
				code = "duplicate"
			default:
				if line, _ := refInvalidTextLocation(p.Value); line != 0 {
					code = "text"
				}
			}
			if code != "" {
				wantIssues = append(wantIssues, Problem{Row: i + 1, Code: code, Key: p.Key})
			}
		}

		gotIssues := Validate(pairs)
		if !slices.Equal(gotIssues, wantIssues) {
			t.Fatalf("Validate mismatch:\ngot =%+v\nwant=%+v", gotIssues, wantIssues)
		}

		formatted, fmtIssues := FormatPairs(pairs)
		formatted1, fmtErr := Format(pairs)
		if len(wantIssues) > 0 {
			if formatted != "" || !slices.Equal(fmtIssues, wantIssues) {
				t.Fatalf("FormatPairs on invalid pairs = (%q, %+v), want issues %+v", formatted, fmtIssues, wantIssues)
			}
			var p *Problem
			if formatted1 != "" || !errors.As(fmtErr, &p) || *p != wantIssues[0] {
				t.Fatalf("Format on invalid pairs = (%q, %v), want %+v", formatted1, fmtErr, wantIssues[0])
			}
			// Problem.Error() must never leak secret sentinel value text.
			const sentinel = "secret_sentinel_value"
			if strings.Contains(p.Error(), sentinel) {
				t.Fatalf("Problem.Error() disclosed value: %q", p.Error())
			}
			return
		}
		if fmtErr != nil || len(fmtIssues) != 0 || formatted != formatted1 {
			t.Fatalf("Format/FormatPairs failed on valid pairs: err=%v issues=%+v", fmtErr, fmtIssues)
		}
		reparsed, err := Parse(formatted)
		if err != nil || !slices.Equal(reparsed, pairs) {
			t.Fatalf("Parse(Format(pairs)) = (%#v, %v), want %#v", reparsed, err, pairs)
		}
	})
}

func FuzzStoreAndExportCacheStateMachine(f *testing.F) {
	f.Add([]byte{0, 1, 1, 0, 2, 0, 3, 1, 4, 0, 5, 1, 6, 0, 7, 1, 8, 0, 9, 1, 10, 0, 11, 1, 12, 0}, "NEW_A=1\nNEW_B=\"two\"\n")
	f.Add([]byte{0, 0, 1, 1, 2, 0, 1, 2, 2, 2, 0, 0}, "CONFLICT=x\n")
	f.Add([]byte{4, 0, 0, 1, 3, 0, 7, 0, 8, 1, 5, 0, 11, 0, 12, 1}, "CONFLICT=x\n")
	f.Add([]byte{0, 0, 6, 0, 6, 1, 2, 2, 9, 0, 10, 1}, "# empty\n")

	f.Fuzz(func(t *testing.T, ops []byte, importText string) {
		if len(importText) > 1024 {
			return
		}
		var store Store
		var cache ExportCache
		host := []Variable{
			{ID: "v1", Key: "APP_ENV", Value: "dev"},
			{ID: "v2", Key: "PORT", Value: "8080"},
		}
		atHost := func(i int) Variable { return host[i] }

		// Independent shadow model of synced snapshot, tracked IDs, and draft edits.
		var syncedHost []Variable
		synced := false
		syncedValidIDs := false
		resyncPending := false
		trackedIDs := map[string]bool{}
		draftModel := map[string]Pair{}

		checkExportOracle := func() {
			if !synced {
				return
			}
			pairs := make([]Pair, len(syncedHost))
			for i, v := range syncedHost {
				pairs[i] = Pair{Key: v.Key, Value: v.Value}
			}
			wantIssues := Validate(pairs)
			wantText, wantFmtIssues := FormatPairs(pairs)

			cache.Validate(store.revision, len(syncedHost), func(i int) Variable { return syncedHost[i] })
			if !slices.Equal(cache.Issues, wantIssues) {
				t.Fatalf("ExportCache.Issues mismatch:\ngot =%+v\nwant=%+v\nsyncedHost=%+v", cache.Issues, wantIssues, syncedHost)
			}
			gotText, ok := store.FormatExport(&cache)
			if !syncedValidIDs {
				if ok || gotText != "" {
					t.Fatalf("FormatExport succeeded with invalid IDs: (%q, %v)", gotText, ok)
				}
				return
			}
			wantOK := len(wantFmtIssues) == 0
			if ok != wantOK || (wantOK && gotText != wantText) {
				t.Fatalf("FormatExport = (%q, %v), want (%q, %v)", gotText, ok, wantText, wantOK)
			}

			// Verify RowIssueCode row-by-row against independent expected issue map.
			issueByRow := make(map[int]string, len(wantIssues))
			for _, iss := range wantIssues {
				issueByRow[iss.Row] = iss.Code
			}
			rem := cache.Issues
			for i, v := range syncedHost {
				var deferred bool
				if r := store.rows[v.ID]; r != nil {
					deferred = r.Deferred
				}
				code, nextRem := RowIssueCode(i, v.Key, deferred, rem)
				rem = nextRem
				wantCode := issueByRow[i+1]
				if deferred && wantCode == "name" && v.Key == "" {
					wantCode = ""
				}
				if code != wantCode {
					t.Fatalf("RowIssueCode(row=%d key=%q deferred=%v) = %q, want %q", i, v.Key, deferred, code, wantCode)
				}
			}
			if len(rem) != 0 {
				t.Fatalf("RowIssueCode left %d unconsumed issues: %+v", len(rem), rem)
			}
		}

		// Execute up to 75 state-machine operations (2 bytes per step).
		const maxSteps = 75
		for step := 0; step < maxSteps && step*2+1 < len(ops); step++ {
			op := ops[step*2]
			arg := ops[step*2+1]
			switch op % 13 {
			case 0: // Sync + callback diff verification + source equality
				prevIDs := make(map[string]bool, len(trackedIDs))
				for id := range trackedIDs {
					prevIDs[id] = true
				}
				willSync := !synced || resyncPending || !slices.Equal(syncedHost, host)

				var removed, added []string
				beforeAddCalled := false
				rev := store.Sync(len(host), atHost,
					func(id string) { removed = append(removed, id) },
					func() { beforeAddCalled = true },
					func(id string, d *RowDraft) {
						if !beforeAddCalled {
							t.Fatal("onAdd invoked before beforeAdd")
						}
						added = append(added, id)
					},
				)
				if rev == nil {
					t.Fatal("Sync returned nil revision")
				}
				_, wantValid := RowPositions(len(host), atHost)
				if rev.ValidIDs != wantValid {
					t.Fatalf("rev.ValidIDs=%v want=%v", rev.ValidIDs, wantValid)
				}
				if !slices.Equal(store.source, host) {
					t.Fatalf("Sync left store.source=%+v != host=%+v", store.source, host)
				}
				if willSync {
					curIDs := make(map[string]bool, len(host))
					for _, v := range host {
						curIDs[v.ID] = true
					}
					var wantRemoved, wantAdded []string
					for id := range prevIDs {
						if !curIDs[id] {
							wantRemoved = append(wantRemoved, id)
						}
					}
					for id := range curIDs {
						if !prevIDs[id] {
							wantAdded = append(wantAdded, id)
						}
					}
					slices.Sort(removed)
					slices.Sort(wantRemoved)
					slices.Sort(added)
					slices.Sort(wantAdded)
					if !slices.Equal(removed, wantRemoved) {
						t.Fatalf("Sync removed callbacks = %v, want %v", removed, wantRemoved)
					}
					if !slices.Equal(added, wantAdded) {
						t.Fatalf("Sync added callbacks = %v, want %v", added, wantAdded)
					}
					clear(trackedIDs)
					clear(draftModel)
					for _, v := range host {
						trackedIDs[v.ID] = true
						draftModel[v.ID] = Pair{Key: v.Key, Value: v.Value}
					}
					syncedHost = slices.Clone(host)
					synced = true
					syncedValidIDs = wantValid
					resyncPending = false
				} else if len(removed) != 0 || len(added) != 0 || beforeAddCalled {
					t.Fatalf("no-op Sync fired callbacks: removed=%v added=%v beforeAdd=%v", removed, added, beforeAddCalled)
				}
				for _, v := range host {
					if !store.HasRow(v.ID) {
						t.Fatalf("HasRow(%q) false after Sync", v.ID)
					}
				}
				checkExportOracle()

			case 1: // Mutate one draft buffer locally and record in independent model
				if len(host) > 0 {
					id := host[int(arg)%len(host)].ID
					if r := store.rows[id]; r != nil {
						d := draftModel[id]
						if arg&1 != 0 {
							r.Key = "EDITED_" + strconv.Itoa(int(arg%5))
							d.Key = r.Key
						} else {
							r.Value = "val_" + strconv.Itoa(int(arg))
							d.Value = r.Value
						}
						draftModel[id] = d
					}
				}

			case 2: // Proposal & ApplyProposal verified against independent edit overlay model
				target := ""
				if len(host) > 0 && arg&1 != 0 {
					target = host[int(arg)%len(host)].ID
				}
				snap := slices.Clone(host)
				positions, validHost := RowPositions(len(host), atHost)
				wantIdx, hasTarget := positions[target]
				wantOK := validHost && (target == "" || hasTarget)
				if !wantOK {
					wantIdx = -1
				}
				wantProp := slices.Clone(host)
				if wantOK && synced && syncedValidIDs {
					for _, base := range syncedHost {
						idx, present := positions[base.ID]
						if !present || !trackedIDs[base.ID] {
							continue
						}
						d := draftModel[base.ID]
						if d.Key != base.Key {
							wantProp[idx].Key = d.Key
						}
						if d.Value != base.Value {
							wantProp[idx].Value = d.Value
						}
					}
				}

				prop, idx, ok := store.Proposal(len(host), atHost, target)
				applied := slices.Clone(host)
				idx2, ok2 := store.ApplyProposal(len(host), atHost, target, func(k int, sk bool, key string, sv bool, val string) {
					if sk {
						applied[k].Key = key
					}
					if sv {
						applied[k].Value = val
					}
				})
				if ok != wantOK || idx != wantIdx || ok2 != wantOK || idx2 != wantIdx {
					t.Fatalf("Proposal/ApplyProposal status mismatch: prop=(%d,%v) apply=(%d,%v) want=(%d,%v)",
						idx, ok, idx2, ok2, wantIdx, wantOK)
				}
				if wantOK {
					if !slices.Equal(prop, wantProp) {
						t.Fatalf("Proposal data mismatch:\ngot =%+v\nwant=%+v", prop, wantProp)
					}
					if !slices.Equal(applied, wantProp) {
						t.Fatalf("ApplyProposal data mismatch:\ngot =%+v\nwant=%+v", applied, wantProp)
					}
					if len(prop) > 0 {
						prop[0].Key = "mutated"
					}
					if !slices.Equal(host, snap) {
						t.Fatal("Proposal aliased host slice")
					}
					if arg&2 != 0 {
						host = applied
					}
				}

			case 3: // ProposeAdd
				if len(host) < 24 {
					next, addedID, ok := store.ProposeAdd(len(host), atHost)
					_, valid := RowPositions(len(host), atHost)
					if ok != valid {
						t.Fatalf("ProposeAdd ok=%v want=%v", ok, valid)
					}
					if ok {
						if len(next) != len(host)+1 || next[len(next)-1].ID != addedID || addedID == "" {
							t.Fatalf("ProposeAdd returned invalid tail: len=%d addedID=%q", len(next), addedID)
						}
						if _, nextValid := RowPositions(len(next), func(k int) Variable { return next[k] }); !nextValid {
							t.Fatalf("ProposeAdd broke unique IDs: %+v", next)
						}
						if arg&1 != 0 {
							host = next
						}
					}
				}

			case 4: // ProposeRemove
				if len(host) > 0 {
					id := host[int(arg)%len(host)].ID
					next, ok := store.ProposeRemove(len(host), atHost, id)
					_, valid := RowPositions(len(host), atHost)
					wantOK := valid && id != ""
					if ok != wantOK {
						t.Fatalf("ProposeRemove(%q) ok=%v want=%v", id, ok, wantOK)
					}
					if ok {
						if len(next) != len(host)-1 {
							t.Fatalf("ProposeRemove len=%d want %d", len(next), len(host)-1)
						}
						for _, v := range next {
							if v.ID == id {
								t.Fatalf("ProposeRemove retained removed id %q", id)
							}
						}
						if arg&1 != 0 {
							host = next
						}
					}
				}

			case 5: // TakeFocus
				writable := arg&1 != 0
				validIDs := arg&2 != 0
				fp := store.TakeFocus(writable, validIDs)
				if (!writable || !validIDs) && fp != (FocusPlan{}) {
					t.Fatalf("TakeFocus returned plan when unwritable/invalid: %+v", fp)
				}
				if fp.RemovedID != "" && store.HasRow(fp.RemovedID) {
					t.Fatalf("TakeFocus returned removed row still present in store: %+v", fp)
				}
				if fp2 := store.TakeFocus(true, true); fp2 != (FocusPlan{}) {
					t.Fatalf("TakeFocus did not consume focus plan: %+v", fp2)
				}

			case 6: // PrepareImport + slice isolation + ReconcilePendingImport
				store.Importing = true
				res := store.PrepareImport(importText, len(host), atHost)
				if res.Status == ImportOK {
					if len(res.Proposed) <= len(host) {
						t.Fatalf("PrepareImport OK did not append rows: %d <= %d", len(res.Proposed), len(host))
					}
					if _, valid := RowPositions(len(res.Proposed), func(k int) Variable { return res.Proposed[k] }); !valid {
						t.Fatalf("PrepareImport produced duplicate/empty IDs: %+v", res.Proposed)
					}
					// Mutating returned Proposed must not mutate PendingImport.
					propSnap := slices.Clone(res.Proposed)
					res.Proposed[0].Key = "tampered-proposed"
					if !slices.Equal(store.PendingImport, propSnap) {
						t.Fatal("PrepareImport aliased Proposed and PendingImport")
					}
					if arg&1 != 0 {
						host = propSnap
						if out := store.ReconcilePendingImport(len(host), atHost); out != ImportAdopted {
							t.Fatalf("ReconcilePendingImport adopted = %v, want ImportAdopted", out)
						}
						if store.Importing || store.PendingImport != nil {
							t.Fatal("adopted import did not close panel and clear pending")
						}
					} else {
						if out := store.ReconcilePendingImport(len(host), atHost); out != ImportRejected {
							t.Fatalf("ReconcilePendingImport rejected = %v, want ImportRejected", out)
						}
						if !store.Importing || store.PendingImport != nil {
							t.Fatal("rejected import should keep Importing open and clear PendingImport")
						}
					}
				}

			case 7: // ToggleImport / CloseImport
				if arg&1 != 0 {
					open := store.ToggleImport()
					if !open && store.PendingImport != nil {
						t.Fatal("ToggleImport close left PendingImport non-nil")
					}
				} else {
					store.CloseImport()
					if store.Importing || store.PendingImport != nil {
						t.Fatal("CloseImport did not clear state")
					}
				}

			case 8: // MarkResync / RevealDeferred
				if arg&1 != 0 {
					store.MarkResync()
					resyncPending = true
				} else {
					store.RevealDeferred()
					for id, r := range store.rows {
						if r.Deferred {
							t.Fatalf("RevealDeferred left row %q deferred", id)
						}
					}
				}

			case 9: // AppendPairs unique ID guarantee
				if len(host) < 20 {
					snap := slices.Clone(host)
					next := store.AppendPairs(snap, []Pair{{Key: "A", Value: "1"}, {Key: "B", Value: "2"}})
					if len(next) != len(host)+2 {
						t.Fatalf("AppendPairs len=%d want %d", len(next), len(host)+2)
					}
					if next[len(next)-1].ID == next[len(next)-2].ID {
						t.Fatalf("AppendPairs generated duplicate ID %q", next[len(next)-1].ID)
					}
					if arg&1 != 0 {
						host = next
					}
				}

			case 10: // Introduce hostile host rows (empty/duplicate ID or bad value)
				switch arg % 4 {
				case 0:
					if len(host) < 20 {
						host = append(host, Variable{ID: "", Key: "NO_ID", Value: "x"})
					}
				case 1:
					if len(host) > 0 && len(host) < 20 {
						host = append(host, Variable{ID: host[0].ID, Key: "DUP_ID", Value: "y"})
					}
				case 2:
					if len(host) > 0 {
						host[int(arg)%len(host)].Value = "bad\x00val"
					}
				case 3:
					if len(host) > 1 {
						host = host[1:]
					}
				}

			case 11: // ExportCache Reset
				cache.Reset()
				checkExportOracle()

			case 12: // Retire preserves monotonic ID counter
				prevNext := store.next
				store.Retire()
				if store.next != prevNext {
					t.Fatalf("Retire reset ID counter: %d != %d", store.next, prevNext)
				}
				if store.revision != nil || len(store.rows) != 0 || store.Importing || store.PendingImport != nil {
					t.Fatal("Retire left stale state")
				}
				syncedHost = nil
				synced = false
				syncedValidIDs = false
				resyncPending = false
				clear(trackedIDs)
				clear(draftModel)
			}
		}
	})
}
