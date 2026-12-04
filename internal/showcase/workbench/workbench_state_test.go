package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
)

func clickButtonContaining(t *testing.T, tt *ui.Tester, needle string) {
	t.Helper()
	r, ok := tt.Find(needle)
	if !ok {
		t.Fatalf("missing element containing %q", needle)
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

func TestWorkbenchToolOpenTracksStepIDAcrossReordersAndHandlesEdgeIDs(t *testing.T) {
	s := New()
	defer s.Close()

	sess := s.sessions["sess-stream-sse"]
	if sess == nil || len(sess.Turns) == 0 {
		t.Fatal("missing initial SSE session turn")
	}
	turn := sess.Turns[0]
	if len(turn.Tools) < 3 {
		t.Fatalf("expected at least 3 tool steps, got %d", len(turn.Tools))
	}

	// Seed an explicit fixture initial open state and a stale ID to verify preservation + pruning.
	preset := boolPtr(true)
	turn.ToolOpen = map[toolStepKey]*bool{
		{id: "tc-edit-test", ordinal: 0}: preset,
		{id: "stale-step", ordinal: 0}:   boolPtr(true),
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Expand the tool group so individual step rows mount.
	clickButtonContaining(t, tt, turn.ToolTitleZh)
	tt.Frame()

	editTestKey := toolStepKey{id: "tc-edit-test", ordinal: 0}
	if turn.ToolOpen[editTestKey] != preset || !*turn.ToolOpen[editTestKey] {
		t.Fatal("fixture initial ToolOpen value or pointer was not preserved")
	}
	if _, exists := turn.ToolOpen[toolStepKey{id: "stale-step", ordinal: 0}]; exists {
		t.Fatal("stale ToolOpen key was not pruned")
	}

	readKey := toolStepKey{id: "tc-read-parser", ordinal: 0}
	editKey := toolStepKey{id: "tc-edit-parser", ordinal: 0}
	readPtr := turn.ToolOpen[readKey]
	editPtr := turn.ToolOpen[editKey]
	if readPtr == nil || editPtr == nil {
		t.Fatal("missing ToolOpen entries for tc-read-parser / tc-edit-parser")
	}

	// Click tc-read-parser (currently index 0) to expand it.
	clickButtonContaining(t, tt, "读取文件")
	tt.Frame()
	if !*readPtr || *editPtr {
		t.Fatalf("after clicking tc-read-parser: read=%v edit=%v, want true/false", *readPtr, *editPtr)
	}

	// Reorder steps so tc-read-parser moves from index 0 to index 2, and tc-edit-parser moves to index 0.
	turn.Tools[0], turn.Tools[1], turn.Tools[2] = turn.Tools[1], turn.Tools[2], turn.Tools[0]
	tt.Frame()

	if turn.ToolOpen[readKey] != readPtr || !*turn.ToolOpen[readKey] {
		t.Fatal("reordering steps lost tc-read-parser pointer identity or expanded state")
	}
	if turn.ToolOpen[editKey] != editPtr || *turn.ToolOpen[editKey] {
		t.Fatal("reordering steps corrupted tc-edit-parser pointer identity or collapsed state")
	}

	// Click tc-edit-parser (now at index 0) and confirm it expands its own entry without toggling tc-read-parser.
	clickButtonContaining(t, tt, "编辑文件")
	tt.Frame()
	if !*editPtr || !*readPtr {
		t.Fatalf("after clicking reordered tc-edit-parser: edit=%v read=%v, want true/true", *editPtr, *readPtr)
	}

	// Appending a colliding literal "dup#2" step must not steal state from duplicate "dup" ordinal 1.
	dupTurn := &conversationTurn{
		Tools: []toolStepData{
			{ID: "dup"},
			{ID: "dup"},
		},
	}
	dupKeys := dupTurn.syncToolOpen()
	*dupTurn.ToolOpen[dupKeys[1]] = true
	dupSecondPtr := dupTurn.ToolOpen[dupKeys[1]]
	dupTurn.Tools = append(dupTurn.Tools, toolStepData{ID: "dup#2"})
	dupKeys = dupTurn.syncToolOpen()
	if len(dupKeys) != 3 || dupKeys[1] == dupKeys[2] {
		t.Fatalf("colliding dup#2 produced non-distinct keys: %+v", dupKeys)
	}
	if dupTurn.ToolOpen[dupKeys[1]] != dupSecondPtr || !*dupTurn.ToolOpen[dupKeys[1]] {
		t.Fatal("appending dup#2 disturbed duplicate dup#1 pointer or open state")
	}
	if *dupTurn.ToolOpen[dupKeys[2]] {
		t.Fatal("newly appended dup#2 inherited open state from dup")
	}

	// 24 alternating "" / "step" items must complete linearly without key collision.
	altTools := make([]toolStepData, 24)
	for i := range altTools {
		if i%2 == 1 {
			altTools[i].ID = "step"
		}
	}
	altTurn := &conversationTurn{Tools: altTools}
	altKeys := altTurn.syncToolOpen()
	if len(altKeys) != 24 || len(altTurn.ToolOpen) != 24 {
		t.Fatalf("24 alternating items gave keys=%d map=%d, want 24/24", len(altKeys), len(altTurn.ToolOpen))
	}
	seenKeys := make(map[toolStepKey]bool, len(altKeys))
	for i, k := range altKeys {
		if seenKeys[k] {
			t.Fatalf("duplicate composite tool key %+v at index %d", k, i)
		}
		seenKeys[k] = true
		if altTurn.ToolOpen[k] == nil {
			t.Fatalf("missing ToolOpen slot for composite key %+v", k)
		}
	}

	// Clearing all steps through renderTurn must prune every slot so re-adding the same ID starts closed.
	savedTools := append([]toolStepData(nil), turn.Tools...)
	turn.Tools = nil
	tt.Frame()
	if len(turn.ToolOpen) != 0 {
		t.Fatalf("clearing all steps left %d stale ToolOpen entries", len(turn.ToolOpen))
	}
	turn.Tools = savedTools
	tt.Frame()
	if *turn.ToolOpen[readKey] || *turn.ToolOpen[editKey] {
		t.Fatalf("re-added steps reused stale open state: read=%v edit=%v", *turn.ToolOpen[readKey], *turn.ToolOpen[editKey])
	}
}

func TestWorkbenchActiveSessionDeterministicFallback(t *testing.T) {
	s := New()
	defer s.Close()

	// Clear active tabs, lastSessionID, and the default pinned session.
	s.tabs = nil
	s.activeTabID = ""
	s.lastSessionID = ""
	delete(s.sessions, "sess-stream-sse")

	// Must fall back deterministically to the first existing session in s.projects order.
	wantProjectFirst := ""
	for _, p := range s.projects {
		for _, wt := range p.Worktrees {
			for _, ws := range wt.Sessions {
				if _, ok := s.sessions[ws.ID]; ok && wantProjectFirst == "" {
					wantProjectFirst = ws.ID
				}
			}
		}
		for _, ws := range p.Sessions {
			if _, ok := s.sessions[ws.ID]; ok && wantProjectFirst == "" {
				wantProjectFirst = ws.ID
			}
		}
	}
	if wantProjectFirst == "" {
		t.Fatal("expected at least one remaining project session")
	}
	for range 32 {
		if got := s.activeSession(); got == nil || got.ID != wantProjectFirst {
			t.Fatalf("activeSession() = %v, want project-order %q", got, wantProjectFirst)
		}
	}

	// With projects cleared, orphan sessions must fall back deterministically to the sorted first key.
	s.projects = nil
	s.sessions = map[string]*sessionMeta{
		"sess-zeta":  {ID: "sess-zeta"},
		"sess-alpha": {ID: "sess-alpha"},
		"sess-mid":   {ID: "sess-mid"},
	}
	for range 32 {
		if got := s.activeSession(); got == nil || got.ID != "sess-alpha" {
			t.Fatalf("orphan activeSession() = %v, want sess-alpha", got)
		}
	}
}

func TestWorkbenchSubmitMessageUsesContextClock(t *testing.T) {
	s := New()
	defer s.Close()

	var frameNow time.Time
	tt := ui.NewTesterWith(func(c *ui.Context) {
		frameNow = c.Now()
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		s.View(c, Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	// Advance tester clock by 3 hours + 17 minutes so c.Now().Format("15:04") diverges from wall clock.
	tt.Advance(3*time.Hour + 17*time.Minute)
	tt.Frame()

	field, ok := tt.AccessByRole(ui.RoleTextField, "工作台指令输入框")
	if !ok {
		t.Fatal("missing workbench composer text field")
	}
	tt.ClickAt(field.Bounds.X+24, field.Bounds.Y+field.Bounds.H/2)
	tt.Type("check deterministic timestamp")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()

	sess := s.activeSession()
	if sess == nil || len(sess.Turns) == 0 {
		t.Fatal("missing active session turns after submit")
	}
	last := sess.Turns[len(sess.Turns)-1]
	wantTime := frameNow.Format("15:04")
	if !strings.HasSuffix(last.UserMeta, wantTime) {
		t.Fatalf("submitted turn UserMeta = %q, want suffix %q (context clock)", last.UserMeta, wantTime)
	}
}
