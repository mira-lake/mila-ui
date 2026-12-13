package architecture_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

var updateRatchet = flag.Bool("update-ratchet", false, "update non-locked entries in ratchet_baseline.json with measured counts")

const ratchetBaselineFile = "ratchet_baseline.json"

type ratchetFile struct {
	SchemaVersion int                       `json:"schema_version"`
	Rules         map[string]ratchetRuleDef `json:"rules"`
}

type ratchetRuleDef struct {
	LockedZero bool           `json:"locked_zero,omitempty"`
	Packages   map[string]int `json:"packages,omitempty"`
}

var ratchetMu sync.Mutex

func loadRatchetBaselineFrom(path string) (ratchetFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ratchetFile{SchemaVersion: 1, Rules: map[string]ratchetRuleDef{}}, nil
		}
		return ratchetFile{}, err
	}
	var rf ratchetFile
	if err := json.Unmarshal(data, &rf); err != nil {
		return ratchetFile{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if rf.SchemaVersion == 0 {
		rf.SchemaVersion = 1
	}
	if rf.Rules == nil {
		rf.Rules = map[string]ratchetRuleDef{}
	}
	return rf, nil
}

func saveRatchetBaselineTo(path string, rf ratchetFile) error {
	if rf.SchemaVersion == 0 {
		rf.SchemaVersion = 1
	}
	out, err := json.MarshalIndent(rf, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o644)
}

func nonZeroCounts(in map[string]int) map[string]int {
	out := make(map[string]int, len(in))
	for pkg, n := range in {
		if n > 0 {
			out[pkg] = n
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func mergeSortedKeys(a, b map[string]int) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		seen[k] = struct{}{}
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := seen[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func firstNSamples(items []string, limit int) []string {
	if len(items) == 0 {
		return nil
	}
	sorted := slices.Clone(items)
	slices.Sort(sorted)
	if len(sorted) > limit {
		sorted = sorted[:limit]
	}
	return sorted
}

// evaluateCountRatchet compares measured counts against def. When def.LockedZero
// is true, any positive count is reported as a regression regardless of Packages.
func evaluateCountRatchet(def ratchetRuleDef, actual map[string]int, details map[string][]string) (regressions, improvements []string) {
	cleaned := nonZeroCounts(actual)
	if def.LockedZero {
		for _, pkg := range mergeSortedKeys(cleaned, nil) {
			got := cleaned[pkg]
			if got > 0 {
				samples := firstNSamples(details[pkg], 5)
				regressions = append(regressions, fmt.Sprintf("%s: locked at 0, got %d (%s)", pkg, got, strings.Join(samples, ", ")))
			}
		}
		return regressions, nil
	}
	for _, pkg := range mergeSortedKeys(cleaned, def.Packages) {
		got, want := cleaned[pkg], def.Packages[pkg]
		if got > want {
			samples := firstNSamples(details[pkg], 5)
			regressions = append(regressions, fmt.Sprintf("%s: regressed %d -> %d (%s)", pkg, want, got, strings.Join(samples, ", ")))
		} else if got < want {
			improvements = append(improvements, fmt.Sprintf("%s: improved %d -> %d", pkg, want, got))
		}
	}
	return regressions, improvements
}

// checkCountRatchet enforces a JSON-backed count ratchet rule from
// ratchet_baseline.json. Locked-zero rules fail unconditionally on any positive
// count; non-locked rules fail on regressions (got > max) and log tightening
// hints when counts drop below max. Passing -update-ratchet updates non-locked
// baselines with the measured counts.
func checkCountRatchet(t testing.TB, rule string, actual map[string]int, details map[string][]string) {
	t.Helper()
	ratchetMu.Lock()
	defer ratchetMu.Unlock()

	baseline, err := loadRatchetBaselineFrom(ratchetBaselineFile)
	if err != nil {
		t.Fatalf("load %s: %v", ratchetBaselineFile, err)
	}
	def := baseline.Rules[rule]
	cleaned := nonZeroCounts(actual)

	if def.LockedZero {
		regressions, _ := evaluateCountRatchet(def, cleaned, details)
		if len(regressions) > 0 {
			t.Errorf("ratchet %q (locked_zero) violations:\n  %s", rule, strings.Join(regressions, "\n  "))
		}
		return
	}

	if *updateRatchet {
		nextDef := ratchetRuleDef{Packages: cleaned}
		baseline.Rules[rule] = nextDef
		if err := saveRatchetBaselineTo(ratchetBaselineFile, baseline); err != nil {
			t.Fatalf("write %s: %v", ratchetBaselineFile, err)
		}
		return
	}

	regressions, improvements := evaluateCountRatchet(def, cleaned, details)
	if len(regressions) > 0 {
		t.Errorf("ratchet %q regressions:\n  %s", rule, strings.Join(regressions, "\n  "))
	}
	if len(improvements) > 0 {
		t.Logf("ratchet %q tightening hint (run with -update-ratchet to lock lower ceiling):\n  %s",
			rule, strings.Join(improvements, "\n  "))
	}
}

func TestRatchetEngineBehavior(t *testing.T) {
	details := map[string][]string{
		"ui/alpha": {"ui/alpha/a.go:10"},
		"ui/beta":  {"ui/beta/b.go:20"},
	}

	t.Run("exact match passes cleanly", func(t *testing.T) {
		def := ratchetRuleDef{Packages: map[string]int{"ui/alpha": 2}}
		reg, imp := evaluateCountRatchet(def, map[string]int{"ui/alpha": 2}, details)
		if len(reg) != 0 || len(imp) != 0 {
			t.Fatalf("got regressions=%v improvements=%v, want both empty", reg, imp)
		}
	})

	t.Run("regression fails on existing or new package", func(t *testing.T) {
		def := ratchetRuleDef{Packages: map[string]int{"ui/alpha": 1}}
		reg, imp := evaluateCountRatchet(def, map[string]int{"ui/alpha": 2, "ui/beta": 1}, details)
		if len(reg) != 2 || len(imp) != 0 {
			t.Fatalf("got regressions=%v improvements=%v, want 2 regressions", reg, imp)
		}
	})

	t.Run("improvement yields tightening hint without regression", func(t *testing.T) {
		def := ratchetRuleDef{Packages: map[string]int{"ui/alpha": 3, "ui/beta": 1}}
		reg, imp := evaluateCountRatchet(def, map[string]int{"ui/alpha": 1}, details)
		if len(reg) != 0 || len(imp) != 2 {
			t.Fatalf("got regressions=%v improvements=%v, want 0 regressions and 2 hints", reg, imp)
		}
	})

	t.Run("locked_zero rejects any positive count unconditionally", func(t *testing.T) {
		def := ratchetRuleDef{LockedZero: true, Packages: map[string]int{"ui/alpha": 99}}
		reg, _ := evaluateCountRatchet(def, map[string]int{"ui/alpha": 1}, details)
		if len(reg) != 1 || !strings.Contains(reg[0], "locked at 0") {
			t.Fatalf("locked_zero failed to reject count=1: %v", reg)
		}
		regZero, impZero := evaluateCountRatchet(def, nil, nil)
		if len(regZero) != 0 || len(impZero) != 0 {
			t.Fatalf("locked_zero with 0 count produced reg=%v imp=%v", regZero, impZero)
		}
	})
}
