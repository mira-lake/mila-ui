package composer_test

import (
	"bytes"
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

func TestHiddenReplacementRetiresPendingDrop(t *testing.T) {
	checkPendingDrop(t, false, []string{"hide", "replace"})
}

func TestHiddenSingleFileReplacement(t *testing.T) {
	for _, op := range []string{"add", "enqueue", "png", "path", "close"} {
		t.Run(op, func(t *testing.T) { checkPendingDrop(t, false, []string{"hide", op, "show"}) })
	}
}

func TestPendingDropSequences(t *testing.T) {
	const count = 48
	for seed := range count {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			standalone := seed%2 == 0
			r := rand.New(rand.NewPCG(532, uint64(seed)))
			choices := []string{"hide", "show", "hide", "show", "replace", "clear", "add", "enqueue", "png", "path", "close", "draft"}
			if standalone {
				choices = choices[:len(choices)-1]
			}
			var steps []string
			for range 1 + r.IntN(8) {
				steps = append(steps, choices[r.IntN(len(choices))])
			}
			checkPendingDrop(t, standalone, steps)
		})
	}
}

func checkPendingDrop(t *testing.T, standalone bool, steps []string) {
	path := filepath.Join(t.TempDir(), "old.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		probe := blockLocalComposerCancelPreparation(t)
		files := dropzone.NewState()
		st := composer.NewState()
		defer files.Close()
		defer st.Close()
		defer probe.releaseWorker()
		enabled := ui.NewSignal(true)
		var got, want []string
		record := func(rows []dropzone.ItemSummary) {
			name := ""
			if len(rows) > 0 {
				name = rows[0].Name
			}
			got = append(got, "files "+name)
		}
		text := "hello"
		st.ReplaceDraft(text)
		var h *testkit.Harness
		show := func(v bool) {
			enabled.Set(v)
			if standalone {
				rules := dropzone.Rules{SingleFile: true}
				if v {
					rules.OnChange = record
				}
				files.Configure(rules)
			} else {
				st.Refresh()
				h.Frame()
			}
		}
		if standalone {
			show(true)
			if !files.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{}) {
				t.Fatal("enqueue")
			}
		} else {
			h = testkit.NewToolbar(t, 800, 560, false, func() {
				composer.Composer(st, composer.Options{
					Attachments: composer.AttachmentOptions{Enabled: enabled.Get, Files: files, InlineAnchors: prop.True,
						Dropzone: dropzone.Options{SingleFile: prop.True, OnChange: record}},
					OnTextChange: func(v string) { got = append(got, "text "+v) },
				})
			})
			if !h.DropFiles(h.MustFind("Message composer").Center(), path) {
				t.Fatal("drop")
			}
		}
		<-probe.started
		pending := true
		name := ""
		for i, op := range steps {
			if files.Closed() {
				break
			}
			switch op {
			case "hide", "show":
				show(op == "show")
			case "draft":
				pending = false
				text = fmt.Sprintf("draft%d", i)
				st.ReplaceDraft(text)
				h.Frame()
			case "close":
				pending = false
				files.Close()
				name = ""
			case "add", "png", "path", "enqueue":
				if op == "enqueue" {
					// A hidden draft cannot drain, so the newer host selection lands first.
					if !standalone {
						show(false)
					}
					probe.releaseWorker()
					files.FlushAsync()
					if standalone && pending && enabled.Peek() {
						want = append(want, "files old.png")
					}
					for _, prefix := range []string{"first", "second"} {
						name = fmt.Sprintf("%s%d.png", prefix, i)
						if !files.EnqueuePNGBytes(nil, name, tinyTestPNG(t), dropzone.BatchOptions{}) {
							t.Fatal("enqueue")
						}
						if enabled.Peek() {
							want = append(want, "files "+name)
						}
					}
					files.FlushAsync()
				} else {
					name = fmt.Sprintf("new%d.txt", i)
					switch op {
					case "png":
						name = fmt.Sprintf("new%d.png", i)
						files.AddPNGBytes(name, tinyTestPNG(t))
					case "add":
						files.AddCandidates([]dropzone.Candidate{{Name: name, Data: []byte(name)}})
					case "path":
						next := filepath.Join(filepath.Dir(path), name)
						if err := os.WriteFile(next, []byte(name), 0600); err != nil {
							t.Fatal(err)
						}
						files.AddPaths([]string{next})
					}
					if enabled.Peek() {
						want = append(want, "files "+name)
					}
				}
				pending = false
			case "replace", "clear":
				pending = false
				name = ""
				if op == "clear" {
					files.Clear()
				} else {
					name = fmt.Sprintf("new%d.txt", i)
					files.Replace([]dropzone.Item{{ID: "new", Name: name, Data: []byte(name)}})
				}
				if enabled.Peek() {
					want = append(want, "files "+name)
				}
			}
		}
		probe.releaseWorker()
		files.FlushAsync()
		if pending {
			name = "old.png"
			if !standalone || enabled.Peek() {
				want = append(want, "files "+name)
			}
			if !standalone {
				text += "[Image 1]"
				want = append(want, "text "+text)
			}
		}
		show(true)
		if !standalone {
			h.Frame()
			h.Frame()
		}
		rows := files.Summaries()
		valid := len(rows) == 0 && name == "" || len(rows) == 1 && rows[0].Name == name
		if valid && !pending && name != "" {
			wantData := []byte(name)
			if filepath.Ext(name) == ".png" {
				wantData = tinyTestPNG(t)
			}
			b, ok := files.ItemData(rows[0].ID)
			if !ok && rows[0].Path != "" {
				var err error
				b, err = os.ReadFile(rows[0].Path)
				if err != nil {
					t.Fatal(err)
				}
			}
			valid = bytes.Equal(b, wantData)
		}
		if !valid || files.PendingAsync() || st.Text != text || !slices.Equal(got, want) {
			t.Fatalf("standalone=%t steps=%v text=%q rows=%v events=%q, want %q %q %q", standalone, steps, st.Text, rows, got, text, name, want)
		}
	})
}
