package gallery

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTerminalFixtureOrderedStream(t *testing.T) {
	f := newTerminalFixture(mila.TerminalRef{Source: "one"}, nil)
	defer f.Close()
	for _, s := range []string{"\x1b[", "31m", "中文", "\rprogress", "\x1b[K"} {
		f.feed(s)
	}
	got := make([]byte, len("\x1b[31m中文\rprogress\x1b[K"))
	if _, err := io.ReadFull(f, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != "\x1b[31m中文\rprogress\x1b[K" {
		t.Fatalf("lost/reordered bytes %q", got)
	}
	f.jobs.Wait()
	if n, err := f.Write([]byte("before ack")); n != 0 || err == nil {
		t.Fatal("input not rejected")
	}
	f.ResizePixels(80, 24, 8, 16)
	f.mu.Lock()
	f.ack = f.size
	f.mu.Unlock()
	if _, err := f.Write([]byte("accepted")); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.connected = false
	f.mu.Unlock()
	f.Write([]byte("disconnect"))
	f.mu.Lock()
	f.connected = true
	f.mu.Unlock()
	if len(f.packets) != 1 {
		t.Fatal("replay")
	}
}
func waitTerminal(t *testing.T, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !fn() {
		if time.Now().After(deadline) {
			t.Fatal("terminal timeout")
		}
		time.Sleep(time.Millisecond)
	}
}
func TestTerminalOfficialVT(t *testing.T) {
	if os.Getenv("MYGO_GHOSTTY_VT") == "" {
		t.Skip("explicit verified runtime required; no lookup/download")
	}
	d := NewTerminalSessionDemo(func(_ mila.TerminalRef, o terminal.Options) (*terminal.Terminal, error) { return terminal.New(o) }, nil)
	defer d.Close()
	p := d.panes[0]
	if p.term == nil {
		t.Fatal(p.failure)
	}
	tt := ui.NewTester(func(c *ui.Context) { d.View(c) }, 640, 600)
	tt.Frame()
	d.ack(p)
	p.conn.feed(terminalDemoANSI)
	waitTerminal(t, func() bool { return strings.Contains(p.term.Text(), "progress 100%") })
	if strings.Contains(p.term.Text(), "progress 10%") {
		t.Fatal("CR/erase not applied")
	}
	waitTerminal(t, func() bool { return p.term.Dir() == "/sample/continuous" })
	p.conn.feed("\x1b[?1049h\x1b[HALTERNATE")
	waitTerminal(t, func() bool { return strings.Contains(p.term.Text(), "ALTERNATE") })
	p.conn.feed("\x1b[?1049l")
	waitTerminal(t, func() bool { return strings.Contains(p.term.Text(), "progress 100%") })
	p.conn.jobs.Wait()
	d.refresh(p)
	d.ack(p)
	p.term.Paste("合成\n")
	waitTerminal(t, func() bool { p.conn.mu.Lock(); defer p.conn.mu.Unlock(); return len(p.conn.packets) > 0 })
	p.conn.mu.Lock()
	got := p.conn.packets[len(p.conn.packets)-1]
	p.conn.mu.Unlock()
	if got != "\x1b[200~合成\n\x1b[201~" {
		t.Fatalf("paste %q", got)
	}
	old := p.surface.Session.BeginUpdate()
	d.closePane(p)
	if p.surface.Session.Apply(old, mila.TerminalFacts{}) {
		t.Fatal("close resurrected")
	}
	select {
	case <-p.term.Done():
	case <-time.After(time.Second):
		t.Fatal("reader alive")
	}
}
