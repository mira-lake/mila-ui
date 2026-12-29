package codeeditor

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSharedBufferPeerSyncScansMountedOncePerEdit(t *testing.T) {
	ui.TakeTurn(t)
	shared := editor.NewBuffer("alpha")
	otherBuf := editor.NewBuffer("beta")

	const (
		sharedCount = 6
		extraCount  = 4
		totalCount  = sharedCount + extraCount
	)
	states := make([]editor.State, totalCount)
	for i := range sharedCount {
		states[i] = editor.State{Buffer: shared}
	}
	for i := sharedCount; i < totalCount; i++ {
		states[i] = editor.State{Buffer: editor.NewBuffer("solo")}
	}
	rev := ui.NewSignal(uint64(0))
	var firstInput ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			for i := range states {
				el := CodeEditor(&states[i], Options{
					Title:    prop.Str("doc.go"),
					Height:   60,
					Controls: i < 2,
					Revision: rev.Get,
				})
				if i == 0 {
					firstInput = el
				}
			}
		})
	}, 640, 900)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	var scans, visited int
	onSyncSharedPeersScan = func(n int) {
		scans++
		visited += n
	}
	defer func() { onSyncSharedPeersScan = nil }()

	firstInput.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	scans, visited = 0, 0

	// Typing in one shared editor must scan mounted only once (O(N)), not once per peer (O(M*N)).
	tt.Type("!")
	tt.Frame()
	if scans != 1 || visited != totalCount {
		t.Fatalf("typing edit scanned mounted %d times (%d visits), want 1 scan (%d visits)", scans, visited, totalCount)
	}

	// Toolbar undo from a peer view must also scan mounted once and sync all peers.
	var undos []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Undo edit" {
			undos = append(undos, node)
		}
	}
	if len(undos) != 2 {
		t.Fatalf("expected 2 Undo buttons, got %d", len(undos))
	}
	scans, visited = 0, 0
	tt.ClickAt(undos[1].Bounds.Center())
	tt.Frame()
	if shared.String() != "alpha" {
		t.Fatalf("peer undo failed: %q", shared.String())
	}
	if scans != 1 || visited != totalCount {
		t.Fatalf("toolbar undo scanned mounted %d times (%d visits), want 1 scan (%d visits)", scans, visited, totalCount)
	}

	// The first edit after replacement reaches the old version number.
	// Retaining a peer's old sync stamp would suppress its refresh.
	for otherBuf.Version()+1 < shared.Version() {
		otherBuf.Reset("beta")
	}
	states[0].Buffer = otherBuf
	states[1].Buffer = otherBuf
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	peer := mounted[&states[1]]
	checkPeer := func(modified bool) {
		t.Helper()
		src := ui.Untrack(peer.source)
		if src.buffer != otherBuf || src.version != otherBuf.Version() || peer.modified.Peek() != modified || peer.syncedVer != src.version {
			t.Fatalf("peer version=%d sync=%d modified=%v, want version=%d modified=%v", src.version, peer.syncedVer, peer.modified.Peek(), otherBuf.Version(), modified)
		}
	}
	checkPeer(false)
	scans, visited = 0, 0
	firstInput.Focus()
	tt.Key(0, ui.KeyEnd)
	tt.Type("?")
	tt.Frame()
	if otherBuf.Version() != shared.Version() || otherBuf.String() != "beta?" {
		t.Fatalf("replacement edit version=%d want %d, text=%q", otherBuf.Version(), shared.Version(), otherBuf.String())
	}
	checkPeer(true)
	if scans != 1 || visited != totalCount {
		t.Fatalf("post-swap edit scanned mounted %d times (%d visits), want 1 scan (%d visits)", scans, visited, totalCount)
	}
}

func TestRejectedMarkSnapshot(t *testing.T) {
	ui.TakeTurn(t)
	st := editor.State{Buffer: editor.NewBuffer("abc")}
	var input ui.Element
	rejected := false
	tt := ui.NewTester(func() {
		input = CodeEditor(&st, Options{})
		input.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputCompose {
				rejected = true
				st.ReadOnly = true
				st.Refresh()
			}
		})
	}, 640, 480)
	defer tt.Close()
	tt.Frame()
	input.Focus()
	tt.Compose("pending", 7)
	tt.Frame()
	if !rejected || st.Composing() {
		t.Fatal("mark was not rejected")
	}
	if mounted[&st].beforeBuffer != nil {
		t.Fatal("retained a rejected snapshot")
	}
}
