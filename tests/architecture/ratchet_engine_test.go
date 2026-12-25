package architecture_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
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

// tightenRatchetRule computes the next ratchet rule definition for -update-ratchet.
// It only permits downward tightening (or removing zeroed packages) and refuses
// any package count that exceeds its existing ceiling.
func tightenRatchetRule(def ratchetRuleDef, actual map[string]int, details map[string][]string) (ratchetRuleDef, []string) {
	cleaned := nonZeroCounts(actual)
	regressions, _ := evaluateCountRatchet(def, cleaned, details)
	if len(regressions) > 0 {
		return def, regressions
	}
	return ratchetRuleDef{Packages: cleaned}, nil
}

// staleRatchetPackages returns sorted package keys in def.Packages whose
// directories no longer exist under root.
func staleRatchetPackages(root string, def ratchetRuleDef) []string {
	var stale []string
	for _, pkg := range mergeSortedKeys(def.Packages, nil) {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(pkg)))
		if err != nil || !info.IsDir() {
			stale = append(stale, pkg)
		}
	}
	return stale
}

// checkCountRatchet enforces a JSON-backed count ratchet rule from
// ratchet_baseline.json. Locked-zero rules fail unconditionally on any positive
// count; non-locked rules fail on regressions (got > max), reject stale baseline
// package directories that no longer exist on disk, and log tightening hints
// when counts drop below max. Passing -update-ratchet lowers non-locked
// baselines to measured counts while refusing upward regressions.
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
		nextDef, regressions := tightenRatchetRule(def, cleaned, details)
		if len(regressions) > 0 {
			t.Errorf("ratchet %q update refused upward regressions:\n  %s", rule, strings.Join(regressions, "\n  "))
			return
		}
		baseline.Rules[rule] = nextDef
		if err := saveRatchetBaselineTo(ratchetBaselineFile, baseline); err != nil {
			t.Fatalf("write %s: %v", ratchetBaselineFile, err)
		}
		return
	}

	if stale := staleRatchetPackages("../..", def); len(stale) > 0 {
		t.Errorf("ratchet %q contains stale package paths missing on disk: %s", rule, strings.Join(stale, ", "))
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

	t.Run("update refuses upward regressions and allows tightening", func(t *testing.T) {
		def := ratchetRuleDef{Packages: map[string]int{"ui/alpha": 2, "ui/beta": 1}}
		next, reg := tightenRatchetRule(def, map[string]int{"ui/alpha": 3}, details)
		if len(reg) != 1 || next.Packages["ui/alpha"] != 2 {
			t.Fatalf("expected upward update refusal, got next=%v reg=%v", next, reg)
		}
		next, reg = tightenRatchetRule(def, map[string]int{"ui/alpha": 1}, details)
		if len(reg) != 0 || next.Packages["ui/alpha"] != 1 || len(next.Packages) != 1 {
			t.Fatalf("expected clean tightening to ui/alpha=1, got next=%v reg=%v", next, reg)
		}
	})

	t.Run("stale package detection flags missing directories", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "ui", "alpha"), 0o755); err != nil {
			t.Fatal(err)
		}
		def := ratchetRuleDef{Packages: map[string]int{"ui/alpha": 1, "ui/removed": 1}}
		stale := staleRatchetPackages(root, def)
		if !slices.Equal(stale, []string{"ui/removed"}) {
			t.Fatalf("stale packages = %v, want [ui/removed]", stale)
		}
	})
}
