package threadpanel_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestPanelNavAndBubblePackagesAvoidBadElementKeys(t *testing.T) {
	type target struct {
		dir    string
		prefix string
	}
	targets := []target{
		{dir: filepath.Join("..", "..", "..", "x", "threadpanel")},
		{dir: filepath.Join("..", "..", "..", "x", "filepanel")},
		{dir: filepath.Join("..", "..", "..", "x", "changespanel")},
		{dir: filepath.Join("..", "..", "..", "x", "sessioncanvas")},
		{dir: filepath.Join("..", "..", "..", "x", "speechbubble")},
		{dir: filepath.Join("..", "..", "..", "x", "taskmonitor")},
		{dir: filepath.Join("..", "..", "..", "x", "sidebar"), prefix: "workspace_"},
	}

	fset := token.NewFileSet()
	for _, tgt := range targets {
		entries, err := os.ReadDir(tgt.dir)
		if err != nil {
			t.Fatalf("read %s: %v", tgt.dir, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			if tgt.prefix != "" && !strings.HasPrefix(name, tgt.prefix) {
				continue
			}
			path := filepath.Join(tgt.dir, name)
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				var keyArg ast.Expr
				switch sel.Sel.Name {
				case "Key":
					if len(call.Args) == 1 {
						keyArg = call.Args[0]
					}
				case "Owner":
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "overlay" && len(call.Args) == 2 {
						keyArg = call.Args[1]
					}
				}
				if keyArg == nil {
					return true
				}
				pos := fset.Position(keyArg.Pos())
				switch expr := keyArg.(type) {
				case *ast.BasicLit:
					if expr.Kind == token.STRING && expr.Value == `"editor"` {
						t.Errorf("%s:%d: bare \"editor\" key collides with search box", path, pos.Line)
					}
				case *ast.UnaryExpr:
					if expr.Op == token.AND {
						t.Errorf("%s:%d: pointer address passed as element key", path, pos.Line)
					}
				case *ast.CompositeLit:
					t.Errorf("%s:%d: struct/composite literal passed as element key", path, pos.Line)
				}
				return true
			})
		}
	}
}

func TestThreadPanelAdversarialKeysDoNotCollide(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	dirtyID := "bad\x00id\n{1}"
	h := fnv.New64a()
	_, _ = h.Write([]byte(dirtyID))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())
	longID := strings.Repeat("segment/", 10) + "target.go"

	t.Run("ArtifactsPanel", func(t *testing.T) {
		state := &threadpanel.ArtifactsState{SelectedID: dirtyID}
		data := threadpanel.ArtifactsData{
			Now: now,
			Items: []threadpanel.Artifact{
				{
					ID:          dirtyID,
					Title:       "Dirty artifact",
					Kind:        threadpanel.ArtifactKindData,
					SourceAgent: "Runner",
					SiblingIDs:  []string{"editor", hashLookalike, longID},
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/tmp/" + longID, UpdatedAt: now.Add(-10 * time.Minute), Language: "json", Content: `{"ok":true}`},
						{ID: "2", Path: "/tmp/v2/" + longID, UpdatedAt: now.Add(-2 * time.Minute), Language: "json", Content: `{"ok":true,"v":2}`},
					},
				},
				{
					ID:    "editor",
					Title: "Editor collision candidate",
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "editor.md", UpdatedAt: now.Add(-4 * time.Minute), Content: "# Editor"},
					},
				},
				{
					ID:    hashLookalike,
					Title: "Hash lookalike",
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "lookalike.md", UpdatedAt: now.Add(-6 * time.Minute), Content: "# Lookalike"},
					},
				},
			},
		}
		opts := threadpanel.ArtifactsOptions{Width: 760}
		tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceLight, 760, 640, "en")
		if !tt.HasText("Dirty artifact") || !tt.HasText("Editor collision candidate") || !tt.HasText("Hash lookalike") {
			t.Fatalf("missing adversarial artifacts, texts=%v", tt.Texts())
		}
	})

	t.Run("OverviewAndCollaborationAndChangesAndHeader", func(t *testing.T) {
		var ovState threadpanel.OverviewState
		ovData := threadpanel.OverviewData{
			Now: now,
			Collaborators: []threadpanel.OverviewCollaborator{
				{ID: "editor", Title: "Editor collaborator", Tone: session.Running},
				{ID: dirtyID, Title: "Dirty collaborator", Tone: session.Idle},
				{ID: hashLookalike, Title: "Lookalike collaborator", Tone: session.Waiting},
			},
			Artifacts: []threadpanel.Artifact{
				{
					ID:    dirtyID,
					Title: "Overview artifact",
					Kind:  threadpanel.ArtifactKindDoc,
					Revisions: []threadpanel.ArtifactRevision{
						{ID: "1", Path: "/workspace/" + longID, UpdatedAt: now.Add(-5 * time.Minute)},
					},
				},
			},
		}
		ovState.EnsureInitialized(ovData)
		ovState.OpenArtifactDetails(dirtyID)

		var collabState threadpanel.CollaborationState
		collabData := threadpanel.CollaborationData{
			Now: now,
			Members: []threadpanel.CollabMember{
				{ID: "editor", Title: "Editor member", Relation: session.CollabRelationCurrent, Tone: session.Running},
				{ID: dirtyID, ParentID: "editor", Title: "Dirty child", Relation: session.CollabRelationChildSession, Tone: session.Waiting},
				{ID: hashLookalike, ParentID: "editor", Title: "Lookalike child", Relation: session.CollabRelationSubagent, Tone: session.Idle},
			},
		}

		var changesState changespanel.State
		changesState.SetExpanded(longID, true)
		changesData := changespanel.Data{
			Scope:        changespanel.ScopeUncommitted,
			AllowStaging: true,
			Files: []changespanel.File{
				{Path: longID, Staged: true, Revision: "r1", OldText: "a\n", NewText: "b\n"},
				{Path: longID, Staged: false, Revision: "r2", OldText: "b\n", NewText: "c\n"},
				{Path: "editor", Staged: false, Revision: "r3", OldText: "x\n", NewText: "y\n"},
			},
			Notes: []changespanel.ReviewNote{
				{ID: dirtyID, Path: longID, Line: 1, Body: "Check staged diff"},
				{ID: "editor", Path: "editor", Line: 1, Body: "Check editor path"},
			},
		}
		changesState.NotesOpen = true

		tabs := []threadpanel.PanelTab{
			{ID: "editor", Label: "Editor Tab"},
			{ID: dirtyID, Label: "Dirty Tab"},
			{ID: hashLookalike, Label: "Hash Tab"},
		}

		tt := panelTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				threadpanel.PanelHeader("editor", tabs, threadpanel.PanelHeaderOptions{
					CollapseKey: "editor",
					OnCollapse:  func() {},
				}).Key("hdr")
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Key("ov").Style(s.Width(320), s.Height(s.Fill)).Children(func() {
						threadpanel.Overview(&ovState, ui.NewSignal(&ovData), threadpanel.OverviewOptions{})
					})
					ui.Column().Key("col").Style(s.Width(320), s.Height(s.Fill)).Children(func() {
						threadpanel.CollaborationPanel(&collabState, ui.NewSignal(&collabData), threadpanel.CollaborationOptions{})
					})
					ui.Column().Key("chg").Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
						changespanel.Panel(&changesState, ui.NewSignal(&changesData), changespanel.Options{Width: 420})
					})
				})
			})
		}, 1100, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Editor collaborator") || !tt.HasText("Dirty child") || !tt.HasText("Check staged diff") {
			t.Fatalf("expected adversarial overview/collaboration/changes content, texts=%v", tt.Texts())
		}
	})
}

func TestArtifactsPanelWideSplitPreservesRichListMetadata(t *testing.T) {
	data := sampleArtifactsData()
	state := &threadpanel.ArtifactsState{SelectedID: "doc-1"}
	opts := threadpanel.ArtifactsOptions{Width: 780}
	tt := newArtifactsTester(t, state, &data, &opts, theme.AppearanceLight, 780, 680, "en")

	// Wide list column must retain source agent context and relative timestamps
	// alongside the version badge (not strip metadata when switching to wide split).
	if !tt.HasText("Review agent") || !tt.HasText("Bench runner") {
		t.Fatalf("wide split list dropped source agent context, texts=%v", tt.Texts())
	}
	if !tt.HasText("v2") {
		t.Fatalf("wide split list missing version badge v2, texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Updated: Verification report"); !ok {
		t.Fatalf("wide split list dropped RelativeTime on multi-version artifact, access=%v", tt.AccessAll())
	}
}
