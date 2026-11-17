package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSendButtonCatalogRegistration(t *testing.T) {
	entry, ok := LookupCatalogPage(735)
	if !ok || entry.Code != "Button-19" || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "发送按钮" || entry.Doc != "docs/components/send-button.md" {
		t.Fatalf("unexpected send button registration: %+v found=%v", entry, ok)
	}
	if got := browserModuleSlug("AI 组件/发送按钮"); got != "send-button" {
		t.Fatalf("send button module slug = %q", got)
	}
}

func TestSendButtonComposerRunsSendAndStopCycle(t *testing.T) {
	d := sendButtonDemo{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		renderSendButtonComposer(c, &d)
	}, 520, 280)

	ready, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || ready.Disabled {
		t.Fatalf("ready send button = %+v found=%v", ready, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendSubmitting {
		t.Fatalf("send status = %v", d.Status)
	}
	submitting, ok := tt.AccessByRole(ui.RoleButton, "正在发送")
	if !ok || !submitting.Disabled || !submitting.Focusable || !submitting.Busy {
		t.Fatalf("submitting send button = %+v found=%v", submitting, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if d.Status != button.SendStreaming {
		t.Fatalf("streaming status = %v", d.Status)
	}
	if err := tt.Click("停止"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendIdle || !d.Stopped {
		t.Fatalf("stop result status=%v stopped=%v", d.Status, d.Stopped)
	}
}

func TestSendButtonComposerEmptyStateKeepsFocus(t *testing.T) {
	d := sendButtonDemo{Draft: "review", lastDraft: "review", initialized: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		renderSendButtonComposer(c, &d)
	}, 520, 280)
	d.Draft = ""
	tt.Frame()
	empty, ok := tt.AccessByRole(ui.RoleButton, "发送")
	if !ok || !empty.Disabled || !empty.Focusable {
		t.Fatalf("empty send button = %+v found=%v", empty, ok)
	}
	if err := tt.Click("发送"); err != nil {
		t.Fatal(err)
	}
	if d.Status != button.SendIdle {
		t.Fatal("empty send button started a request")
	}
}
