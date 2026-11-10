package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestWorkbenchEveryToolAndReturn(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var updates []func()
		d := NewWorkbenchScenesDemo(nil, func(fn func()) { updates = append(updates, fn) })
		d.SetAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: func() mila.AppearanceMode {
			if dark {
				return mila.AppearanceDark
			}
			return mila.AppearanceLight
		}()}))
		tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(d.Appearance.Theme); d.View(c) }, 1280, 900)
		tt.Frame()
		core, shell := d.Sessions[0].Core, d.Shell
		for _, width := range []float32{1280, 390, 1280} {
			tt.SetSize(int(width), 900)
			for _, tool := range workbenchTools {
				d.openTool(tool.ID)
				tt.Frame()
				d.selectSession(1 - d.Current)
				tt.Frame()
				d.ToolClosed = true
				tt.Frame()
				d.ToolClosed = false
				tt.Frame()
			}
		}
		if core != d.Sessions[0].Core || shell != d.Shell || d.NavigationWidth != 250 || d.ToolWidth != 400 {
			t.Fatal("layout changed owned state")
		}
		d.Close()
		for _, fn := range updates {
			fn()
		}
		d.Close()
	}
}

func TestWorkbenchOriginalIdentitiesAndLateReplies(t *testing.T) {
	var queue []func()
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { queue = append(queue, fn) })
	defer d.Close()
	a, b := d.Sessions[0], d.Sessions[1]
	if a.Core == b.Core || a.Core == d.Shell || b.Core == d.Shell {
		t.Fatal("engines aliased")
	}
	if a.Core.surface.Session.Ref.Session != a.ID || b.Core.surface.Session.Ref.Session != b.ID || d.Shell.surface.Session.Ref.Session != "" {
		t.Fatal("terminal scope")
	}
	if a.Goals.State.Ref == b.Goals.State.Ref || a.Context.Objects[0].Document().Snapshot.Ref == b.Context.Objects[0].Document().Snapshot.Ref {
		t.Fatal("session identity aliased")
	}
	r := a.Command.Output.BeginRead()
	bad := r
	bad.Ref.Session = b.ID
	if a.Command.Output.Apply(bad, a.Command.Output.Data, "") {
		t.Fatal("wrong session accepted")
	}
	before := b.Command.Output.Data.Text
	d.publish(func() {
		a.Command.Output.Apply(r, mila.CommandOutputData{Text: "ORIGINAL-A", Coverage: mila.CommandComplete}, "")
	})
	d.selectSession(1)
	queue[0]()
	if a.Command.Output.Data.Text != "ORIGINAL-A" || b.Command.Output.Data.Text != before {
		t.Fatal("reply followed current session")
	}
	q := a.Requests.Question.State.Ref
	snap := mila.QuestionSnapshot{Ref: q, Action: 1}
	snap.Ref.Session = b.ID
	if a.Requests.Question.State.Accept(snap, mila.QuestionResult{Status: mila.QuestionResolved}) {
		t.Fatal("wrong original question accepted")
	}
	d.publish(func() { t.Error("disposed update executed") })
	d.Close()
	queue[len(queue)-1]()
}

func BenchmarkWorkbenchVisitedTools(b *testing.B) {
	for _, all := range []bool{false, true} {
		name := "few"
		if all {
			name = "all"
		}
		b.Run(name, func(b *testing.B) {
			d := NewWorkbenchScenesDemo(nil, nil)
			defer d.Close()
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(true)); d.View(c) }, 1280, 900)
			if all {
				for _, v := range workbenchTools {
					d.openTool(v.ID)
					tt.Frame()
				}
			}
			d.openTool("context")
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestWorkbenchWithdrawAndUnknownOriginal(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	a, b := d.Sessions[0], d.Sessions[1]
	a.Recap.Input = "overwrite me"
	a.Recap.Attachments = []string{"old-upload"}
	group := a.Pending.Options.Groups[0]
	a.pendingIntent(mila.PendingIntent{Ref: a.Pending.Options.Ref, Action: mila.PendingWithdraw, Group: group, Entry: group.Entries[0].ID})
	if a.Recap.Input == "overwrite me" || len(a.Recap.Attachments) != 1 || a.Recap.Attachments[0] == "old-upload" || len(a.Pending.Options.Groups[0].Entries) != 1 {
		t.Fatal("withdraw did not replace original current draft")
	}
	if b.Recap.Input != "已有正文" {
		t.Fatal("changed other session")
	}
	doc := a.Files.Workspace.Current
	q := doc.BeginRead()
	q.Ref.Session = b.ID
	if doc.ApplyRead(q, mila.FileSnapshot{Ref: q.Ref, Version: "wrong", Text: "wrong"}) {
		t.Fatal("wrong file source accepted")
	}
	shell := d.Shell
	shell.conn.mu.Lock()
	shell.conn.known = false
	shell.conn.mu.Unlock()
	d.Terminal.refresh(shell)
	if shell.surface.Session.InputReady() {
		t.Fatal("unknown input became available")
	}
	if _, err := shell.conn.Write([]byte("must refuse")); err == nil {
		t.Fatal("unknown source accepted input")
	}
	d.selectSession(1)
	d.openTool("shell")
	if shell != d.Shell {
		t.Fatal("shell recreated for tab")
	}
}
