package overlay

import (
	"weak"

	"github.com/egoist/mygo/ui"
)

func winTableCount() int {
	winMu.Lock()
	n := len(winTables)
	winMu.Unlock()
	return n
}

func scopeKeyEntryCount(c *ui.Context, scope ui.Element) int {
	if c == nil || !scope.Valid() {
		return 0
	}
	wp := weak.Make(c)
	id := scope.ID()
	winMu.Lock()
	var n int
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		if kh, ok := tbl.keyHubs[id]; ok {
			if hub := kh.Value(); hub != nil {
				n = len(hub.entries)
			}
		}
	}
	winMu.Unlock()
	return n
}

func probeWindowCount() int {
	winMu.Lock()
	n := 0
	for _, wt := range winTables {
		if tbl := wt.Value(); tbl != nil && len(tbl.probes) > 0 {
			n++
		}
	}
	winMu.Unlock()
	return n
}

func probeCountFor(c *ui.Context) int {
	if c == nil {
		return 0
	}
	wp := weak.Make(c)
	winMu.Lock()
	var n int
	if tbl := lookupWinTableLocked(wp); tbl != nil {
		n = len(tbl.probes)
	}
	winMu.Unlock()
	return n
}

func submenuWindowCount() int {
	winMu.Lock()
	n := 0
	for _, wt := range winTables {
		if tbl := wt.Value(); tbl != nil && len(tbl.submenus) > 0 {
			n++
		}
	}
	winMu.Unlock()
	return n
}

// ScopeKeyEntryCount lets integration tests inspect registrations without an import cycle.
var ScopeKeyEntryCount = scopeKeyEntryCount
