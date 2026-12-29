package keybindings_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	kb "github.com/mira-lake/mila-ui/ui/keybindings"
	sc "github.com/mira-lake/mila-ui/ui/shortcut"
)

func draftPanel(t *testing.T, st *kb.State, data *ui.Signal[kb.Data], opts kb.Options, width float32) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() { kb.Panel(st, data, opts) }, testkit.WithSize(width, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	return h
}

func TestTransferAfterResetBeforePublication(t *testing.T) {
	var st kb.State
	d, k := sc.NewChord(ui.Cmd, ui.KeyD), sc.NewChord(ui.Cmd, ui.KeyK)
	items := []kb.Item{
		{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Chord: sc.NewChord(ui.Cmd, ui.KeyU), Default: k},
		{ID: "b", Title: "Beta", Scope: "terminal", DefaultScope: "terminal", Chord: d, Default: d},
		{ID: "c", Title: "Gamma", Scope: "editor", DefaultScope: "editor", Chord: d, Default: d},
	}
	data := ui.NewSignalFunc(kb.Data{Items: slices.Clone(items)}, nil)
	removed := ""
	h := draftPanel(t, &st, data, kb.Options{
		ReplaceOnConflict: true,
		OnScopeChange:     func(_, scope string) { items[0].Scope = scope },
		OnChordChange: func(id string, c sc.ChangeDetail) {
			if c.Reason == sc.ChangeUseAnyway {
				for i, v := range items {
					if v.ID != id && v.Chord == c.Current && v.Scope == items[0].Scope {
						removed = v.ID
						items[i].Chord = sc.Chord{}
					}
				}
			}
			items[0].Chord = c.Current
		},
	}, 500)
	clickControl(t, h, ui.RoleButton, "Reset modified")
	if items[0].Chord != k {
		t.Fatal("reset failed")
	}
	r := st.Recorder("a")
	r.Start()
	h.SettleFrames(2)
	h.Key(ui.Cmd, ui.KeyD)
	h.SettleFrames(3)
	shown, ok := r.Conflict()
	if !ok {
		t.Fatal("no prompt")
	}
	clickControl(t, h, ui.RoleButton, "Transfer")
	data.Set(kb.Data{Items: items})
	h.Frame()
	if removed != shown.ID || items[0].Chord != d {
		t.Fatalf("scope=%s prompt=%s removed=%s", items[0].Scope, shown.ID, removed)
	}
}

func TestResetRechecksScopePublication(t *testing.T) {
	for _, mode := range []string{"reject", "rewrite", "replace owner", "replace chord"} {
		t.Run(mode, func(t *testing.T) {
			var st kb.State
			d := sc.NewChord(ui.Cmd, ui.KeyD)
			items := []kb.Item{
				{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Default: d},
				{ID: "b", Title: "Beta", Scope: "editor", DefaultScope: "editor", Chord: d, Default: d},
				{ID: "c", Title: "Gamma", Scope: "terminal", DefaultScope: "terminal", Chord: d, Default: d},
			}
			data := ui.NewSignalFunc(kb.Data{Items: slices.Clone(items)}, nil)
			calls := 0
			o := kb.Options{ReplaceOnConflict: true, OnScopeChange: func(_, scope string) {
				items[0].Scope = scope
				switch mode {
				case "reject":
					items[0].Scope = "terminal"
				case "rewrite":
					items[0].Scope = "other"
				case "replace owner":
					items[1].Scope, items[2].Scope = "terminal", "editor"
				case "replace chord":
					items[0].Chord = sc.NewChord(ui.Cmd, ui.KeyU)
				}
				data.Set(kb.Data{Items: slices.Clone(items)})
			}, OnChordChange: func(_ string, c sc.ChangeDetail) { calls++ }}
			h := draftPanel(t, &st, data, o, 1000)
			clickControl(t, h, ui.RoleButton, "Reset binding")
			clickControl(t, h, ui.RoleButton, "Transfer")
			h.SettleFrames(3)
			if calls != 0 {
				t.Fatal("stale confirmation committed")
			}
			if mode == "replace owner" {
				if c, ok := st.Recorder("a").Conflict(); !ok || c.ID != "c" {
					t.Fatalf("replacement prompt = %+v", c)
				}
				clickControl(t, h, ui.RoleButton, "Transfer")
				if calls != 1 {
					t.Fatal("fresh confirmation ignored")
				}
			}
		})
	}
}

func TestOtherRowChecksPendingEdit(t *testing.T) {
	for _, mode := range []string{"row", "add"} {
		t.Run(mode, func(t *testing.T) {
			var st kb.State
			d := sc.NewChord(ui.Cmd, ui.KeyD)
			data := ui.NewSignalFunc(kb.Data{Items: []kb.Item{
				{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Chord: d, Default: d},
				{ID: "b", Title: "Beta", Scope: "editor", DefaultScope: "editor"},
			}}, nil)
			calls := 0
			o := kb.Options{OnAdd: func(kb.AddRequest) error { return nil }, OnScopeChange: func(string, string) {}, OnChordChange: func(string, sc.ChangeDetail) { calls++ }}
			h := draftPanel(t, &st, data, o, 1000)
			clickControl(t, h, ui.RoleButton, "Reset binding")
			r := st.Recorder("b")
			if mode == "add" {
				st.OpenAddDialog("", "editor")
				h.SettleFrames(3)
				r = &st.AddRecorder
			}
			r.Start()
			h.Frame()
			h.Key(ui.Cmd, ui.KeyD)
			h.SettleFrames(3)
			if c, ok := r.Conflict(); !ok || c.ID != "a" || calls != 0 {
				t.Fatalf("prompt=%+v calls=%d", c, calls)
			}
		})
	}
}

func TestPendingRowEdits(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 19))
	var st kb.State
	d, k := sc.NewChord(ui.Cmd, ui.KeyD), sc.NewChord(ui.Cmd, ui.KeyK)
	initial := kb.Item{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Chord: sc.NewChord(ui.Cmd, ui.KeyU), Default: k}
	row := initial
	snapshot := func() kb.Data {
		return kb.Data{Scopes: []kb.ScopeOption{{ID: "editor"}, {ID: "terminal"}}, Items: []kb.Item{
			row,
			{ID: "b", Title: "Beta", Scope: "terminal", DefaultScope: "terminal", Chord: d, Default: d},
			{ID: "c", Title: "Gamma", Scope: "editor", DefaultScope: "editor", Chord: d, Default: d},
		}}
	}
	data := ui.NewSignalFunc(snapshot(), nil)
	var confirmed string
	o := kb.Options{ReplaceOnConflict: true, OnScopeChange: func(_, scope string) { row.Scope = scope },
		OnChordChange: func(_ string, c sc.ChangeDetail) {
			if c.Current == d {
				owner := "b"
				if row.Scope == "editor" {
					owner = "c"
				}
				if confirmed != owner || c.Conflict == nil || c.Conflict.ID != owner {
					t.Fatalf("confirmed %q, affected %q, detail %+v", confirmed, owner, c)
				}
			}
			if c.Scope != row.Scope || c.Previous != row.Chord {
				t.Fatalf("edit %+v on %+v", c, row)
			}
			row.Chord = c.Current
		}}
	h := draftPanel(t, &st, data, o, 500)
	r := st.Recorder("a")
	for range 72 {
		switch rng.IntN(7) {
		case 0, 1:
			before := row
			r.Start()
			h.Frame()
			h.Key(ui.Cmd, ui.KeyD)
			h.SettleFrames(3)
			c, ok := r.Conflict()
			if !ok || row.Chord != before.Chord || row.Scope != before.Scope {
				t.Fatal("recording changed a binding before confirmation")
			}
			tab := rng.IntN(2) == 0
			cancel := rng.IntN(3) == 0
			if tab && cancel {
				h.Key(0, ui.KeyTab)
				h.Frame()
			}
			if cancel {
				r.Cancel()
				h.Frame()
				if row.Chord != before.Chord || row.Scope != before.Scope {
					t.Fatal("cancel changed a binding")
				}
			} else {
				confirmed = c.ID
				clickControl(t, h, ui.RoleButton, "Transfer")
				if row.Chord != d {
					t.Fatal("confirmation failed")
				}
				confirmed = ""
				row = initial
				data.Set(snapshot())
			}
		case 2:
			if row.IsModified() {
				clickControl(t, h, ui.RoleButton, "Reset modified")
			}
		case 3:
			if !row.Chord.IsZero() {
				clickControl(t, h, ui.RoleButton, "Clear shortcut")
			}
		case 4:
			scope := "terminal"
			if row.Scope == "terminal" {
				scope = "editor"
			}
			clickControl(t, h, ui.RolePopUpButton, "Alpha When")
			clickControl(t, h, ui.RoleListItem, scope)
			if row.Scope != scope {
				t.Fatal("scope edit ignored")
			}
		case 5:
			row = initial
			data.Set(snapshot())
		case 6:
			data.Set(snapshot())
		}
		h.SettleFrames(2)
	}
}

func TestResetFollowUp(t *testing.T) {
	for _, action := range []string{"clear", "scope", "reset"} {
		t.Run(action, func(t *testing.T) {
			var st kb.State
			d := sc.NewChord(ui.Cmd, ui.KeyD)
			data := ui.NewSignalFunc(kb.Data{Scopes: []kb.ScopeOption{{ID: "terminal"}, {ID: "editor"}}, Items: []kb.Item{
				{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Default: d},
			}}, nil)
			var scopes []string
			var edits []sc.ChangeDetail
			o := kb.Options{
				OnScopeChange: func(_, scope string) { scopes = append(scopes, scope) },
				OnChordChange: func(_ string, c sc.ChangeDetail) { edits = append(edits, c) },
			}
			h := draftPanel(t, &st, data, o, 500)
			clickControl(t, h, ui.RoleButton, "Reset modified")
			h.SettleFrames(2)
			if !slices.Equal(scopes, []string{"editor"}) || len(edits) != 1 || edits[0].Current != d {
				t.Fatal("initial reset failed")
			}
			switch action {
			case "clear":
				clickControl(t, h, ui.RoleButton, "Clear shortcut")
				if len(edits) != 2 || edits[1].Scope != "editor" || !edits[1].Current.IsZero() {
					t.Fatalf("edits %+v", edits)
				}
			case "scope":
				clickControl(t, h, ui.RolePopUpButton, "Alpha When")
				clickControl(t, h, ui.RoleListItem, "terminal")
				if !slices.Equal(scopes, []string{"editor", "terminal"}) {
					t.Fatalf("scopes %v", scopes)
				}
			case "reset":
				if _, ok := h.AccessByRole(ui.RoleButton, "Reset modified"); ok {
					t.Fatal("offered a second reset on a default binding")
				}
			}
		})
	}
}
