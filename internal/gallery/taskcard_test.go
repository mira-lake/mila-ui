package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"strings"
	"testing"
	"time"
)

func TestDispatchHostReceiptOrderingAndRetry(t *testing.T) {
	h := newDispatchHost("en", taskcard.Sent)
	original := h.Records[0].Envelope
	fact := taskcard.Observation{Phase: taskcard.Running, Attention: "Confirm layout"}
	if !h.apply(original.TaskID, original.ID, 3, fact) {
		t.Fatal("fresh observation rejected")
	}
	if h.apply(original.TaskID, original.ID, 2, taskcard.Observation{Phase: taskcard.Returned}) || h.apply("wrong", original.ID, 4, fact) || h.apply(original.TaskID, "missing", 4, fact) {
		t.Fatal("stale/foreign receipt adopted")
	}
	h.adopt(taskcard.Intent{TaskID: original.TaskID, AttemptID: original.ID, Kind: taskcard.OpenSession})
	if h.Side != taskcard.Received || h.Location != original.ID {
		t.Fatal("endpoint not located")
	}
	h.adopt(taskcard.Intent{TaskID: original.TaskID, AttemptID: original.ID, Kind: taskcard.OpenOrigin})
	if h.Side != taskcard.Sent || h.Location != original.ID {
		t.Fatal("origin message not located")
	}
	h.Records[0].Fact = taskcard.Observation{Phase: taskcard.Returned, Result: "Old work returned", Unread: true}
	if h.apply(original.TaskID, original.ID, 100, taskcard.Observation{Phase: taskcard.Running}) {
		t.Fatal("terminal attempt restarted")
	}
	h.adopt(taskcard.Intent{TaskID: original.TaskID, AttemptID: original.ID, Kind: taskcard.Retry})
	fresh := &h.Records[2]
	if fresh.Envelope.ID == original.ID || fresh.Envelope.PreviousID != original.ID || fresh.Envelope.Instruction != original.Instruction {
		t.Fatal("retry overwrote original envelope")
	}
	h.apply(original.TaskID, fresh.Envelope.ID, 2, taskcard.Observation{Phase: taskcard.Running})
	if h.Records[0].Fact.Phase != taskcard.Returned || h.Records[0].Fact.Result != "Old work returned" {
		t.Fatal("new attempt relit old card")
	}
}

func TestDispatchHostRealNavigationAndAttentionAdoption(t *testing.T) {
	h := newDispatchHost("en", taskcard.Sent)
	tt := ui.NewTester(func(c *ui.Context) { ui.Scroll(c).Fill().Children(func() { renderDispatchHost(c, &h); h.controls(c) }) }, 760, 1600)
	tt.SetLocale("en")
	if err := tt.Click("Start execution"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Request confirmation"); err != nil {
		t.Fatal(err)
	}
	if h.Records[0].Fact.Phase != taskcard.Running || h.Records[0].Fact.Attention == "" {
		t.Fatal("attention replaced execution")
	}
	if err := tt.Click("Respond"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(h.Records[0].Envelope.Instruction) || h.Detail != "navigation-1" {
		t.Fatal("details did not expose original")
	}
	if err := tt.Click("Confirm arrow-key behavior"); err != nil {
		t.Fatal(err)
	}
	if h.Records[0].Fact.Attention != "" || h.Records[0].Fact.Phase != taskcard.Running {
		t.Fatal("confirmation did not resume")
	}
	if err := tt.Click("Close details"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Return work"); err != nil {
		t.Fatal(err)
	}
	if !h.Records[0].Fact.Unread || h.Records[0].Fact.Result == "" {
		t.Fatal("return missing receipt")
	}
	if err := tt.Click("Open target ↗"); err != nil {
		t.Fatal(err)
	}
	if h.Side != taskcard.Received || h.Location != "navigation-1" || !h.Records[0].Fact.Unread {
		t.Fatal("navigation marked receipt read")
	}
}

func TestTaskcardRoutesAndHiddenIdle(t *testing.T) {
	for _, code := range []string{"TaskCard-01", "TaskCard-02"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + code)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
		tt.SetLocale("en")
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText(taskCopy("zh-Hans", "Task")) && !tt.HasText(taskCopy("en", "Task")) {
			t.Fatalf("%s did not mount the shared card: %q", code, tt.Texts())
		}
		n := builds
		tt.Advance(time.Second)
		if builds != n {
			t.Fatal("inactive task detail rebuilt")
		}
		s.RestoreBrowserLocation("#components/DesignFoundation-01")
		tt.Frame()
		tt.Advance(time.Second)
		n = builds
		tt.Advance(time.Second)
		if builds != n {
			t.Fatal("hidden host rebuilt")
		}
		s.Close()
	}
}

func TestReceivingConversationDoesNotRepeatSourceReply(t *testing.T) {
	h := newDispatchHost("en", taskcard.Received)
	tt := ui.NewTester(func(c *ui.Context) { renderDispatchHost(c, &h) }, 760, 1000)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText(taskCopy("en", "Reply")) || tt.HasText(taskCopy("en", "Message")) {
		t.Fatal("receiver repeated the source conversation")
	}
	if !tt.HasText(taskCopy("en", "ReceivedReply")) {
		t.Fatal("receiver lacks its own acknowledgement")
	}
}

func TestTaskcardFormSwitchDoesNotReuseOtherEndpointHost(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TaskCard-01")
	tt := ui.NewTester(func(c *ui.Context) { s.View(c) }, 1280, 1000)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(taskCopy("en", "Reply")) {
		t.Fatal("sent form did not start at source")
	}
	if err := tt.Click("Received Task Card"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(taskCopy("en", "ReceivedReply")) || tt.HasText(taskCopy("en", "Reply")) {
		t.Fatal("received form reused the source endpoint host")
	}
	if err := tt.Click("Sent Task Card"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(taskCopy("en", "Reply")) || tt.HasText(taskCopy("en", "ReceivedReply")) {
		t.Fatal("sent form reused the receiving endpoint host")
	}
}

func TestDispatchAlignmentUsesTheWholeConversationColumn(t *testing.T) {
	for _, compact := range []bool{false, true} {
		h := newDispatchHost("en", taskcard.Sent)
		h.Narrow = compact
		tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Padding(20).Children(func() { renderDispatchHost(c, &h) }) }, 1000, 1200)
		tt.SetLocale("en")
		tt.Frame()
		sent, ok := tt.Find("View details")
		if !ok {
			t.Fatal("missing sent details action")
		}
		h.Side = taskcard.Received
		tt.Frame()
		received, ok := tt.Find("View details")
		if !ok {
			t.Fatal("missing received details action")
		}
		if received.X+received.W < 964 || received.X+received.W > 980 {
			t.Fatalf("compact=%v: received card did not reach the actual column right edge: %+v", compact, received)
		}
		if received.X-sent.X < 300 {
			t.Fatalf("compact=%v: both roles remained in a left-side subcolumn: sent=%+v received=%+v", compact, sent, received)
		}
		if strings.Contains(taskcardSource(compact), "MaxWidth: 320") != compact {
			t.Fatal("compact setting differs from public usage")
		}
	}
}
