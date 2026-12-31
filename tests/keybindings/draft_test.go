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

func TestResetKeepsConfirmedOwnerAcrossScopePublication(t *testing.T) {
	for _, mode := range []string{
		"reject", "rewrite", "replace owner", "replace chord", "remove", "replace default", "replace default scope",
		"conflict gone", "scope only conflict gone", "scope only new conflict", "unnamed conflict",
	} {
		t.Run(mode, func(t *testing.T) {
			var st kb.State
			d := sc.NewChord(ui.Cmd, ui.KeyD)
			items := []kb.Item{
				{ID: "a", Title: "Alpha", Scope: "terminal", DefaultScope: "editor", Default: d},
				{ID: "b", Title: "Beta", Scope: "editor", DefaultScope: "editor", Chord: d, Default: d},
				{ID: "c", Title: "Gamma", Scope: "terminal", DefaultScope: "terminal", Chord: d, Default: d},
			}
			switch mode {
			case "scope only new conflict":
				items[0].Chord = d
				items[1].Chord = sc.Chord{}
				items[2].Scope = "other"
			case "scope only conflict gone":
				items[0].Chord = d
			case "unnamed conflict":
				items[1] = kb.Item{Chord: d, Default: d}
			}
			data := ui.NewSignalFunc(kb.Data{Items: slices.Clone(items)}, nil)
			var edits []sc.ChangeDetail
			o := kb.Options{
				ReplaceOnConflict: true,
				OnScopeChange: func(_, scope string) {
					items[0].Scope = scope
					switch mode {
					case "reject":
						items[0].Scope = "terminal"
					case "rewrite":
						items[0].Scope = "other"
					case "replace owner":
						items[1].Scope, items[2].Scope = "terminal", "editor"
					case "remove":
						items = items[1:]
					case "replace default":
						items[0].Default = sc.NewChord(ui.Cmd, ui.KeyU)
					case "replace default scope":
						items[0].DefaultScope = "other"
					case "replace chord":
						items[0].Chord = sc.NewChord(ui.Cmd, ui.KeyU)
					case "conflict gone", "scope only conflict gone":
						items[1].Chord = sc.Chord{}
					case "scope only new conflict":
						items[2].Scope = "editor"
					}
					data.Set(kb.Data{Items: slices.Clone(items)})
				},
				OnChordChange: func(_ string, c sc.ChangeDetail) { edits = append(edits, c) },
			}
			h := draftPanel(t, &st, data, o, 1000)
			r := st.Recorder("a")
			clickControl(t, h, ui.RoleButton, "Reset binding")
			if mode != "scope only new conflict" {
				clickControl(t, h, ui.RoleButton, "Transfer")
			}
			h.SettleFrames(3)
			if r.HasConflict() {
				t.Fatal("scope callback reopened confirmation")
			}
			switch mode {
			case "reject", "rewrite", "remove", "replace default", "replace default scope", "scope only new conflict":
				if len(edits) != 0 {
					t.Fatalf("unexpected chord edits: %+v", edits)
				}
			default:
				want := sc.Conflict{ID: "b", Scope: "editor", Label: "Beta"}
				if mode == "unnamed conflict" {
					want = sc.Conflict{}
				}
				if len(edits) != 1 || edits[0].Reason != sc.ChangeUseAnyway || edits[0].Current != d || edits[0].Conflict == nil || *edits[0].Conflict != want {
					t.Fatalf("expected one transfer from %+v, got %+v", want, edits)
				}
			}
			if mode == "replace owner" || mode == "scope only new conflict" {
				if _, ok := h.AccessByRole(ui.RoleButton, "Gamma: "+d.Spoken(sc.PlatformAuto)); !ok {
					t.Fatal("unconfirmed binding was cleared")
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
	host := rand.New(rand.NewPCG(13, 31))
	var rejected bool
	reject := func() bool {
		if host.IntN(4) != 0 {
			return false
		}
		rejected = true
		data.Set(snapshot())
		return true
	}
	o := kb.Options{
		ReplaceOnConflict: true,
		OnScopeChange: func(_, scope string) {
			if !reject() {
				row.Scope = scope
			}
		},
		OnChordChange: func(_ string, c sc.ChangeDetail) {
			if rejected {
				t.Fatal("changed chord after rejected scope")
			}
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
			if !reject() {
				row.Chord = c.Current
			}
		},
	}
	h := draftPanel(t, &st, data, o, 500)
	r := st.Recorder("a")
	keyboard := false
	for range 72 {
		rejected = false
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
			if !cancel {
				keyboard = !keyboard
				tab = keyboard
			}
			if tab {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				h.Frame()
				if !r.HasConflict() || !h.Focused("Transfer") {
					t.Fatal("Tab left the conflict prompt")
				}
			}
			if cancel {
				r.Cancel()
				h.Frame()
				if row.Chord != before.Chord || row.Scope != before.Scope {
					t.Fatal("cancel changed a binding")
				}
			} else {
				confirmed = c.ID
				if tab {
					h.Key(0, ui.KeyEnter)
					h.SettleFrames(2)
				} else {
					clickControl(t, h, ui.RoleButton, "Transfer")
				}
				confirmed = ""
				if rejected {
					if row.Chord != before.Chord || row.Scope != before.Scope {
						t.Fatal("rejected transfer changed the binding")
					}
				} else {
					if row.Chord != d {
						t.Fatal("confirmation failed")
					}
					row = initial
					data.Set(snapshot())
				}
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
			before := row.Scope
			scope := "terminal"
			if before == "terminal" {
				scope = "editor"
			}
			clickControl(t, h, ui.RolePopUpButton, "Alpha When")
			clickControl(t, h, ui.RoleListItem, scope)
			if rejected {
				scope = before
			}
			if row.Scope != scope {
				t.Fatalf("scope %q, want %q", row.Scope, scope)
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

func TestFilteredResetFocus(t *testing.T) {
	var st kb.State
	k, u := sc.NewChord(ui.Cmd, ui.KeyK), sc.NewChord(ui.Cmd, ui.KeyU)
	st.SetQuery(k.String())
	src := ui.NewSignalFunc(kb.Data{Items: []kb.Item{
		{ID: "a", Title: "Alpha", Chord: k, Default: u},
	}}, nil)
	var panel ui.Element
	var edits []sc.ChangeDetail
	h := testkit.New(t, func() {
		panel = kb.Panel(&st, src, kb.Options{
			OnChordChange: func(_ string, d sc.ChangeDetail) {
				edits = append(edits, d)
			},
		})
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.MustFocus("Alpha: " + k.Spoken(sc.PlatformAuto))
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Reset shortcut") || !panel.FocusWithin() {
		t.Fatal("reset not focused")
	}
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if len(edits) != 1 || edits[0].Current != u {
		t.Fatalf("edits=%+v", edits)
	}
	if !h.Focused("Search keybindings") {
		t.Fatal("search did not receive focus after reset")
	}
}

func TestResetDoesNotLeaveOverlap(t *testing.T) {
	for _, mode := range []string{"busy", "rename", "rename without overlap", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			k, u := sc.NewChord(ui.Cmd, ui.KeyK), sc.NewChord(ui.Cmd, ui.KeyU)
			rows := []kb.Item{
				{
					ID: "a", Title: "A",
					Scope: "terminal", DefaultScope: "editor",
					Chord: k, Default: u,
				},
				{
					ID: "b", Title: "B",
					Scope: "editor", DefaultScope: "editor",
					Chord: k, Default: k,
				},
			}
			if mode != "busy" {
				rows = append(rows, kb.Item{
					ID: "c", Title: "C",
					Scope: "editor", DefaultScope: "editor",
					Chord: u, Default: u,
				})
			}
			if mode == "rename without overlap" {
				rows[1].Chord = sc.Chord{}
			}
			snapshot := func() kb.Data {
				return kb.Data{Items: slices.Clone(rows)}
			}
			src := ui.NewSignalFunc(snapshot(), nil)
			var st kb.State
			var panel ui.Element
			var calls string
			h := testkit.New(t, func() {
				panel = kb.Panel(&st, src, kb.Options{
					ReplaceOnConflict: true,
					OnScopeChange: func(id, scope string) {
						if id != "a" {
							t.Fatal(id)
						}
						calls += "S"
						rows[0].Scope = scope
						if mode != "busy" {
							rows[2].Title = "Renamed C"
						}
						src.Set(snapshot())
						if mode == "busy" {
							panel.Disabled(true)
						}
					},
					OnChordChange: func(id string, d sc.ChangeDetail) {
						if id != "a" {
							t.Fatal(id)
						}
						calls += "C"
						rows[0].Chord = d.Current
						if d.Conflict != nil && d.Conflict.ID == "c" {
							rows[2].Chord = sc.Chord{}
						}
						src.Set(snapshot())
					},
				})
			}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)
			key := func(k ui.Key) {
				h.Key(0, k)
				h.SettleFrames(3)
			}
			h.MustFocus("Reset binding")
			key(ui.KeyEnter)
			switch mode {
			case "cancel":
				key(ui.KeyEscape)
				if calls != "" || st.Recorder("a").HasConflict() || rows[0].Scope != "terminal" || rows[0].Chord != k {
					t.Fatalf("cancel changed binding: calls=%s item=%+v", calls, rows[0])
				}
				return
			case "busy":
				panel.Disabled(false)
				h.SettleFrames(3)
			default:
				h.MustFocus("Transfer")
				key(ui.KeyEnter)
			}
			if calls != "SC" || st.Recorder("a").HasConflict() || rows[0].Scope != "editor" || rows[0].Chord != u {
				t.Fatalf("incomplete reset, calls=%s item=%+v", calls, rows[0])
			}
			if mode != "busy" && !rows[2].Chord.IsZero() {
				t.Fatal("confirmed binding still overlaps")
			}
		})
	}
}
