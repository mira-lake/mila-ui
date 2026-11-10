package gallery

import (
	"errors"
	"fmt"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"io"
	"log"
	"strings"
	"sync"
)

// TerminalFactory must explicitly initialize the official runtime before New.
// A nil factory displays resource unavailability without loading/downloading.
// It must preserve the supplied non-nil Conn and ResizeByConn; no PTY is used.
type TerminalFactory func(mila.TerminalRef, terminal.Options) (*terminal.Terminal, error)

type terminalFixture struct {
	mu                                       sync.Mutex
	tail                                     chan struct{}
	ref                                      mila.TerminalRef
	r                                        *io.PipeReader
	w                                        *io.PipeWriter
	size                                     mila.TerminalSize
	ack                                      mila.TerminalSize
	connected, synced, known, exited, closed bool
	packets                                  []string
	update                                   func(func())
	changed                                  func()
	jobs                                     sync.WaitGroup
}

func newTerminalFixture(ref mila.TerminalRef, update func(func())) *terminalFixture {
	r, w := io.Pipe()
	tail := make(chan struct{})
	close(tail)
	return &terminalFixture{tail: tail, ref: ref, r: r, w: w, connected: true, synced: true, known: true, update: update}
}
func (f *terminalFixture) Read(p []byte) (int, error) { return f.r.Read(p) }
func (f *terminalFixture) ready() bool {
	return f.connected && f.synced && f.known && !f.closed && !f.exited && f.ack.Sequence != 0 && f.ack == f.size
}
func (f *terminalFixture) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.ready() {
		log.Printf("FIXTURE_INPUT_REJECT ref=%+v bytes=%q", f.ref, p)
		return 0, errors.New("synthetic input refused; never queued")
	}
	f.packets = append(f.packets, string(p))
	log.Printf("FIXTURE_INPUT ref=%+v bytes=%q", f.ref, p)
	return len(p), nil
}
func (f *terminalFixture) ResizePixels(cols, rows, cw, ch int) error {
	f.mu.Lock()
	f.size = mila.TerminalSize{Sequence: f.size.Sequence + 1, Cols: cols, Rows: rows, CellWidth: cw, CellHeight: ch}
	f.ack = mila.TerminalSize{}
	f.mu.Unlock()
	if f.update != nil {
		f.update(func() {
			if f.changed != nil {
				f.changed()
			}
		})
	}
	return nil
}

// feed serializes complete fixture output jobs without token-based loss. The
// source is controlled and local; this is not a production network adapter.
func (f *terminalFixture) feed(text string) {
	f.mu.Lock()
	if f.closed || !f.connected {
		f.mu.Unlock()
		return
	}
	f.jobs.Add(1)
	before := f.tail
	done := make(chan struct{})
	f.tail = done
	f.mu.Unlock()
	go func() {
		defer f.jobs.Done()
		<-before
		defer close(done)
		_, err := io.WriteString(f.w, text)
		log.Printf("FIXTURE_OUTPUT ref=%+v bytes=%d err=%v", f.ref, len(text), err)
		if f.update != nil {
			f.update(func() {
				if f.changed != nil {
					f.changed()
				}
			})
		}
	}()
}
func (f *terminalFixture) Close() error {
	f.mu.Lock()
	f.closed = true
	f.connected = false
	f.mu.Unlock()
	f.r.Close()
	f.w.Close()
	return nil
}

type terminalDemoPane struct {
	surface *mila.TerminalSurface
	conn    *terminalFixture
	term    *terminal.Terminal
	failure string
}

// TerminalSessionDemo owns exactly two independent synthetic terminal identities.
// New performs explicit initialization, never View. Call Close on window disposal.
type TerminalSessionDemo struct {
	panes      [2]*terminalDemoPane
	active     int
	factory    TerminalFactory
	update     func(func())
	appearance *ui.Theme
	version    int
	status     string
}

func NewTerminalSessionDemo(factory TerminalFactory, update func(func())) *TerminalSessionDemo {
	d := &TerminalSessionDemo{factory: factory, update: update, version: 1, status: "合成源 · 无真实进程"}
	d.panes[0] = d.newPane("session-core")
	d.panes[1] = d.newPane("unique-shell")
	return d
}
func (d *TerminalSessionDemo) newPane(kind string) *terminalDemoPane {
	ref := mila.TerminalRef{Server: "synthetic-node", Session: "original", Window: "demo-window", CoreOrShell: kind, Source: kind + fmt.Sprint(d.version), Version: fmt.Sprint(d.version)}
	return d.newPaneRef(ref)
}

func (d *TerminalSessionDemo) newPaneRef(ref mila.TerminalRef) *terminalDemoPane {
	p := &terminalDemoPane{failure: "未提供官方 VT 运行资源"}
	p.conn = newTerminalFixture(ref, d.update)
	if d.factory != nil {
		var err error
		p.term, err = d.factory(ref, terminal.Options{Conn: p.conn, ResizeByConn: true, NoBlink: true, NoClipboardWrite: true, CopyOnSelect: terminal.CopyOnSelectClipboard, OpenLink: func(string) bool { return true }, OnCopy: func(text string, by terminal.CopySource) { log.Printf("FIXTURE_COPY by=%v text=%q", by, text) }})
		if err != nil {
			p.failure = err.Error()
		}
	}
	p.surface = mila.NewTerminalSurface(ref, p.term)
	p.conn.changed = func() { d.refresh(p) }
	d.refresh(p)
	return p
}
func (d *TerminalSessionDemo) refresh(p *terminalDemoPane) {
	f := p.conn
	f.mu.Lock()
	facts := mila.TerminalFacts{Connection: "合成源已连接", Screen: "有序字节流", Connected: f.connected, ScreenSynced: f.synced, InputKnown: f.known, Requested: f.size, Confirmed: f.ack, ProcessExited: f.exited, ExitKnown: f.exited, Cwd: "/sample/original"}
	f.mu.Unlock()
	if !facts.Connected {
		facts.Connection = "断线；进程状态未知"
	}
	if p.term != nil && p.term.Dir() != "" {
		facts.Cwd = p.term.Dir()
	}
	q := p.surface.Session.BeginUpdate()
	p.surface.Session.Apply(q, facts)
}
func (d *TerminalSessionDemo) ack(p *terminalDemoPane) {
	d.status = "合成源尺寸确认"
	f := p.conn
	f.mu.Lock()
	if f.connected && !f.closed && !f.exited {
		f.ack = f.size
	}
	q := f.ack
	f.mu.Unlock()
	if p.term != nil && q.Sequence != 0 {
		p.term.Resize(q.Cols, q.Rows)
	}
	d.refresh(p)
}
func (d *TerminalSessionDemo) SetTheme(dark bool) {
	d.SetAppearance(mila.Theme(dark))
}

// SetAppearance adopts the actual window roles without replacing VT identities.
// The independent shell deliberately retains Mila dark roles in a light window.
func (d *TerminalSessionDemo) SetAppearance(theme *ui.Theme) {
	if theme == nil {
		return
	}
	d.appearance = theme
	for i, p := range d.panes {
		appearance := theme
		if i == 1 && !theme.Dark {
			appearance = mila.Theme(true)
		}
		p.surface.SetTheme(appearance)
	}
}
func (d *TerminalSessionDemo) closePane(p *terminalDemoPane) {
	p.surface.Close()
	p.conn.Close()
	p.conn.jobs.Wait()
	if p.term != nil {
		<-p.term.Done()
	}
	log.Printf("FIXTURE_CLOSED %+v", p.surface.Session.Ref)
}
func (d *TerminalSessionDemo) Close() {
	for _, p := range d.panes {
		d.closePane(p)
	}
}

const terminalDemoANSI = "\x1b[2J\x1b[H\x1b[1;32mOFFICIAL GHOSTTY VT\x1b[0m\r\n中文宽字符 · emoji 👩‍💻 🌊\r\n\x1b[33mANSI colors / cursor / erase\x1b[0m\r\nprogress 10%\rprogress 100%\x1b[K\r\nwill erase\r\n\x1b[1A\r\x1b[2Kmoved + erased\r\n\x1b]7;file://synthetic-node/sample/continuous\x07\x1b[?2004h$ "

func (d *TerminalSessionDemo) View(c *ui.Context) {
	p := d.panes[d.active]
	ui.Column(c).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Children(func() {
		mila.QueryBar(c, func() {
			for i, label := range []string{"同会话 CLI", "独立 Shell"} {
				c.Key(label)
				mila.StyleButton(c, ui.Button(c, label), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).OnClick(func() { d.active = i })
			}
			c.Key("hide")
			mila.StyleButton(c, ui.Button(c, "收起／显示"), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).OnClick(func() { p.surface.Session.Hidden = !p.surface.Session.Hidden })
		})
		mila.QueryBar(c, func() {
			actions := []struct {
				key, label string
				fn         func()
			}{
				{"ansi", "ANSI", func() { p.conn.feed(terminalDemoANSI) }},
				{"ack", "确认尺寸", func() { d.ack(p) }},
				{"paste", "粘贴", func() {
					if p.surface.Session.InputReady() && p.term != nil {
						p.term.Paste("合成粘贴\n")
					} else {
						d.status = "未发送：终端输入尚未就绪"
					}
				}},
				{"alt", "全屏", func() { p.conn.feed("\x1b[?1049h\x1b[HALTERNATE SCREEN 中文") }},
				{"back", "返回", func() { p.conn.feed("\x1b[?1049l") }},
				{"history", "滚屏", func() { p.conn.feed(strings.Repeat("\r\n原始滚屏 retained stream", 100)) }},
				{"mouse", "鼠标模式", func() { p.conn.feed("\x1b[?1000h\x1b[?1006h") }},
				{"unknown", "输入未知", func() { p.conn.mu.Lock(); p.conn.known = false; p.conn.mu.Unlock(); d.refresh(p) }},
				{"disconnect", "断线", func() {
					p.conn.mu.Lock()
					p.conn.connected = false
					p.conn.synced = false
					p.conn.mu.Unlock()
					d.refresh(p)
				}},
				{"exit", "源确认退出", func() { p.conn.mu.Lock(); p.conn.exited = true; p.conn.mu.Unlock(); d.refresh(p) }},
			}
			for _, a := range actions {
				c.Key(a.key)
				mila.StyleButton(c, ui.Button(c, a.label), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).OnClick(a.fn)
			}
		})
		ui.Text(c, d.status).FontSize(mila.FontCaption).Role(ui.RoleStatus)
		p.surface.View(c, mila.TerminalSurfaceOptions{Ref: p.surface.Session.Ref, Title: "终端 · 合成原身份", Unavailable: p.failure, Fit: func(mila.TerminalRef) { d.ack(p) }, Reconnect: func(mila.TerminalRef) {
			d.closePane(p)
			d.version++
			d.panes[d.active] = d.newPane(p.surface.Session.Ref.CoreOrShell)
			d.SetAppearance(d.appearance)
		}, Release: func(mila.TerminalRef) { d.closePane(p) }})
	})
}
