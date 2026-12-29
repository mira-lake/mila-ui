package composer_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCheckoutSelectionHandoff(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []string
	}{
		{"hidden add", []string{"hide", "add", "show", "replace"}},
		{"hidden replace", []string{"hide", "replace", "show", "replace"}},
		{"configured", []string{"hide", "configure", "add", "show"}},
		{"shared", []string{"other"}},
		{"single", []string{"single", "show"}},
		{"cleared", []string{"clear and label"}},
		{"rebind", []string{"hide", "configure", "show", "add"}},
		{"rebind after input", []string{"add and hide", "configure", "show", "add"}},
		{"rejected host input", []string{"add", "add", "add", "add", "add", "hide", "add", "show"}},
		{"hidden removal", []string{"add", "add", "hide", "remove", "show"}},
	} {
		t.Run(tc.name, func(t *testing.T) { walkSelection(t, tc.steps, tc.name == "single", true) })
	}
}

func TestCheckoutSelectionSequences(t *testing.T) {
	const sequences = 64
	for seed := range sequences {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			r := rand.New(rand.NewPCG(731, uint64(seed)))
			single := r.IntN(2) == 0
			choices := []string{"hide", "add", "clear", "replace", "show", "remove", "configure", "other", "add and hide", "clear and label"}
			if single {
				choices = append(choices, "single")
			}
			var steps []string
			for range 2 + r.IntN(8) {
				op := choices[r.IntN(len(choices))]
				steps = append(steps, op)
				if op == "configure" && r.IntN(2) == 0 {
					steps = append(steps, "show", "add")
				}
			}
			walkSelection(t, steps, single, r.IntN(2) == 0)
		})
	}
}

// A selection has one owner even when it is empty. Each operation updates
// the independent model before any state or queue assertions are made.
func walkSelection(t *testing.T, steps []string, single, save bool) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "home", Name: "home.txt"}})
	a, b := composer.NewState(), composer.NewState()
	t.Cleanup(files.Close)
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	a.ReplaceDraft("home")
	a.InsertAttachmentAnchor("home", "file", "home.txt", "[H]", "", -1, -1)
	active, shown := ui.NewSignal(a), ui.NewSignal(true)
	var ctx *ui.Context
	h := testkit.NewDeferred(t, func() {
		ctx = ui.Current()
		ui.DynamicOn(active.Get, func(st *composer.State) {
			composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Enabled: shown.Get, InlineAnchors: prop.True, Dropzone: dropzone.Options{SingleFile: prop.Flag(single)}}})
		})
	}, 720, 480)
	h.Frame()
	id := a.EnqueueBlock("edit", nil, nil).ID
	if !a.CheckoutBlock(id) {
		t.Fatal("checkout")
	}
	h.Frame()
	owner := "edit"
	visible := true
	var names []string
	check := func() {
		t.Helper()
		var actual []string
		for _, item := range files.Summaries() {
			actual = append(actual, item.Name)
			if item.ID != "home" {
				if data, ok := files.ItemData(item.ID); !ok || string(data) != item.Name {
					t.Fatalf("steps=%v item=%s data=%q", steps, item.Name, data)
				}
			}
		}
		if !slices.Equal(actual, names) {
			t.Fatalf("steps=%v owner=%s files=%v want=%v", steps, owner, actual, names)
		}
	}
	for i, op := range steps {
		name := fmt.Sprintf("file%d.txt", i)
		add := func(who string) {
			if single {
				names = nil
			}
			// Rejected input at the default capacity does not transfer the selection.
			if len(names) < 5 {
				names = append(names, name)
				owner = who
			}
			files.AddCandidates([]dropzone.Candidate{{Name: name, Data: []byte(name)}})
		}
		actor := "host"
		if visible && owner == "edit" {
			actor = "edit"
		}
		switch op {
		case "hide", "show":
			visible = op == "show"
			shown.Set(visible)
		case "configure":
			if !visible {
				files.Configure(dropzone.Rules{SingleFile: single})
			}
		case "other":
			visible = true
			shown.Set(true)
			active.Set(b)
			h.Frame()
			add("other")
			active.Set(a)
		case "add":
			add(actor)
		case "replace":
			owner, names = actor, []string{name}
			files.Replace([]dropzone.Item{{ID: name, Name: name, Data: []byte(name)}})
		case "remove":
			if len(names) > 0 {
				files.Remove(files.Summaries()[0].ID)
				names = names[1:]
			}
		case "clear":
			owner, names = actor, nil
			files.Clear()
		case "clear and label":
			if owner != "edit" {
				continue
			}
			visible = false
			owner, names = "host", nil
			a.AddDraftAttachment(composer.QueuedAttachment{ID: "card", Kind: "file", Name: "card.txt"})
			ctx.Post(func() {
				shown.Set(false)
				files.Clear()
				a.InsertAttachmentAnchor("card", "file", "card.txt", "[C]", "", -1, -1)
			})
		case "single", "add and hide":
			if !visible || owner != "edit" {
				continue
			}
			visible = false
			ctx.Post(func() {
				add("edit")
				if op == "single" {
					files.Remove(files.Summaries()[0].ID)
					names = nil
				}
				shown.Set(false)
			})
		}
		h.Frame()
		check()
		if visible && owner != "edit" && len(names) > 0 {
			if _, ok := h.Find("Remove " + names[0]); ok {
				t.Errorf("foreign file exposed after %v", steps[:i+1])
			}
		}
		if owner != "edit" && a.CommitCheckout() {
			t.Fatalf("accepted foreign files after %v", steps[:i+1])
		}
	}
	if owner == "edit" && save {
		if !a.CommitCheckout() {
			t.Fatalf("save rejected after %v", steps)
		}
		msg := a.OrchestrationBlocks()[0].Messages[0]
		var queued []string
		for _, att := range msg.Attachments {
			if item, ok := att.File(); ok {
				queued = append(queued, item.Name)
				if string(item.Data) != item.Name {
					t.Fatalf("steps=%v queued=%s data=%q", steps, item.Name, item.Data)
				}
			}
		}
		if !slices.Equal(queued, names) {
			t.Fatalf("steps=%v queued=%v want=%v", steps, queued, names)
		}
	} else {
		if !a.CancelCheckout() {
			t.Fatalf("cancel rejected after %v", steps)
		}
		if msg := a.OrchestrationBlocks()[0].Messages[0]; msg.Text != "edit" || len(msg.Attachments) != 0 {
			t.Fatalf("changed message %+v", msg)
		}
	}
	h.Frame()
	want := "home"
	if owner == "edit" {
		want += "[H]"
		names = []string{"home.txt"}
	}
	check()
	if a.Text != want || a.HasActiveCheckout() {
		t.Fatalf("steps=%v restored=%q want=%q", steps, a.Text, want)
	}
}

func TestRebindAfterHiddenConfiguration(t *testing.T) {
	for _, checkout := range []bool{false, true} {
		t.Run(fmt.Sprint(checkout), func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			shown := ui.NewSignal(true)
			calls := 0
			f.opts.Attachments.Enabled = shown.Get
			f.opts.Attachments.OnAttachmentsChange = func() { calls++ }
			f.remount()
			if checkout && !f.state.CheckoutBlock(f.state.EnqueueBlock("edit", nil, nil).ID) {
				t.Fatal("checkout")
			}
			f.Frame()
			f.batch(func() {
				if checkout {
					files.AddCandidates([]dropzone.Candidate{{Name: "first.txt", Size: 1}})
				}
				shown.Set(false)
				files.Configure(dropzone.Rules{})
			})
			shown.Set(true)
			f.Frame()
			calls = 0
			dropHistoryFile(t, f, files, "drop.txt")
			if files.Len() != 2 || files.Summaries()[1].Name != "drop.txt" || calls == 0 {
				t.Fatalf("drop=%v calls=%d", files.Summaries(), calls)
			}
			if checkout && !f.state.CommitCheckout() {
				t.Fatal("save")
			}
		})
	}
}

func TestCheckoutWithParkedDrop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pending.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"save", "cancel", "load files", "single", "host"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				probe := blockLocalComposerCancelPreparation(t)
				files := dropzone.NewState()
				a, b := composer.NewState(), composer.NewState()
				defer files.Close()
				defer a.Close()
				defer b.Close()
				defer probe.releaseWorker()
				active, shown := ui.NewSignal(a), ui.NewSignal(true)
				h := testkit.NewToolbar(t, 800, 480, false, func() {
					ui.DynamicOn(active.Get, func(st *composer.State) {
						composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Enabled: shown.Get, Dropzone: dropzone.Options{SingleFile: prop.Flag(mode == "single")}}})
					})
				})
				if mode == "host" {
					files.Replace([]dropzone.Item{{ID: "home", Name: "home.txt"}})
					if !a.CheckoutBlock(a.EnqueueBlock("edit", nil, nil).ID) {
						t.Fatal("checkout")
					}
					shown.Set(false)
					h.Frame()
					if !files.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{}) {
						t.Fatal("enqueue")
					}
				} else if !h.DropFiles(h.MustFind("Message composer").Center(), path) {
					t.Fatal("drop")
				}
				<-probe.started
				if mode == "host" {
					if a.CommitCheckout() || !a.CancelCheckout() {
						t.Fatal("host handoff")
					}
				} else {
					active.Set(b)
					h.Frame()
					msg := composer.SubmitEvent{Text: "edit"}
					if mode == "load files" {
						msg.Attachments = []dropzone.ItemSummary{{ID: "edit", Name: "edit.txt"}}
					}
					if !b.CheckoutBlock(b.EnqueueSubmission(msg).ID) {
						t.Fatal("checkout")
					}
					if mode == "single" {
						files.AddCandidates([]dropzone.Candidate{{Name: "edit.txt", Size: 1}})
						if files.Len() != 1 {
							t.Fatal("missing file")
						}
					}
					if mode == "save" && !b.CommitCheckout() || mode != "save" && !b.CancelCheckout() {
						t.Fatal("parked batch blocked exit")
					}
					active.Set(a)
					h.Frame()
				}
				probe.releaseWorker()
				files.FlushAsync()
				h.Frame()
				if files.Len() != 1 || files.Summaries()[0].Name != "pending.png" {
					t.Fatalf("lost pending drop: %v", files.Summaries())
				}
			})
		})
	}
}

func TestCheckoutVisibleReplacementWhileReadOnly(t *testing.T) {
	f, files := draftWithSelectedFile(t)
	locked := ui.NewSignal(false)
	f.opts.ReadOnly = locked.Get
	f.remount()
	st := &f.state
	if !st.CheckoutBlock(st.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}
	locked.Set(true)
	f.Frame()
	files.Replace([]dropzone.Item{{ID: "edit", Name: "edit.txt"}})
	locked.Set(false)
	f.Frame()
	if !st.CommitCheckout() || !files.HasItem("x") || len(st.OrchestrationBlocks()[0].Messages[0].Attachments) != 1 {
		t.Fatalf("lost edit %v", files.Summaries())
	}
}

func TestHiddenSlotStashesInitialFiles(t *testing.T) {
	for _, op := range []string{"initial", "replace"} {
		t.Run(op, func(t *testing.T) {
			f, files, shown := initialSelection(t)
			if op == "replace" {
				files.Replace(files.Items())
			}
			changes := 0
			var sent composer.SubmitEvent
			f.opts.Attachments.OnAttachmentsChange = func() { changes++ }
			f.onSubmit = func(e composer.SubmitEvent) { sent = e }
			f.remount()
			shown.Set(false)
			f.Frame()
			if !f.state.SelectDraftSlot(1) {
				t.Fatal("switch")
			}
			shown.Set(true)
			f.Frame()
			f.MustFocus("Message composer")
			f.Type("B")
			f.Key(ui.Cmd, ui.KeyEnter)
			if changes != 1 || sent.Text != "B" || len(sent.Attachments) != 0 {
				t.Fatalf("changes=%d sent=%+v", changes, sent)
			}
			if !f.state.SelectDraftSlot(0) || !files.HasItem("a") {
				t.Fatal("missing original attachment")
			}
		})
	}
}

func TestCheckoutLosesLateFileSource(t *testing.T) {
	for _, op := range []string{"clear", "replace", "reused", "cleared"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			shown := ui.NewSignal(false)
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			if op == "reused" {
				a := newCompletionInputTest(t)
				a.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: prop.True}
				a.remount()
				a.opts.Attachments = composer.AttachmentOptions{}
				a.remount()
			}
			if op == "cleared" {
				files.Clear()
			}
			f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: shown.Get}
			f.remount()
			if !f.state.CheckoutBlock(f.state.EnqueueBlock("original", nil, nil).ID) {
				t.Fatal("checkout")
			}
			f.Frame()
			shown.Set(true)
			f.Frame()
			f.state.ReplaceDraft("edited")
			f.Frame()
			shown.Set(false)
			f.Frame()
			if op == "clear" {
				files.Clear()
			} else {
				files.Replace([]dropzone.Item{{ID: "x", Name: "x.txt"}})
			}
			f.Frame()
			if f.state.CommitCheckout() {
				t.Fatal("committed after host takeover")
			}
		})
	}
}

func TestEmptyStashKeepsCheckoutOwner(t *testing.T) {
	f, files, shown := initialSelection(t)
	f.remount()
	if !f.state.CheckoutBlock(f.state.EnqueueBlock("edit", nil, nil).ID) {
		t.Fatal("checkout")
	}
	f.Frame()
	shown.Set(false)
	f.Frame()
	if id := files.StashSelection(); id != 0 {
		t.Fatalf("stash=%d", id)
	}
	shown.Set(true)
	f.Frame()
	if !f.state.CancelCheckout() || f.state.Text != "A" || !files.HasItem("a") {
		t.Fatalf("draft=%q files=%v", f.state.Text, files.Summaries())
	}
}

func initialSelection(t *testing.T) (*completionInputTest, *dropzone.State, *ui.Signal[bool]) {
	t.Helper()
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a.txt", Data: []byte("private")}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	f.state.ReplaceDraft("A")
	shown := ui.NewSignal(true)
	f.opts.Attachments = composer.AttachmentOptions{Files: files, Enabled: shown.Get}
	return f, files, shown
}
