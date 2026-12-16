package readers

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPropReadersAndPeek(t *testing.T) {
	ui.TakeTurn(t)
	txtSig := ui.NewSignal("initial")
	flagSig := ui.NewSignal(false)
	tick := ui.NewSignal(0)

	if got := textReader(nil).Get(); got != "" {
		t.Fatalf("textReader(nil).Get() = %q, want empty", got)
	}
	if got := textReader(prop.Str("hello")).Get(); got != "hello" {
		t.Fatalf("textReader(prop.Str).Get() = %q, want \"hello\"", got)
	}
	if !FlagOf(prop.True).Get() {
		t.Fatal("FlagOf(prop.True) must report true")
	}
	if got := textReader(nil).Peek(); got != "" {
		t.Fatalf("textReader(nil).Peek() = %q, want empty", got)
	}
	if FlagOf(nil).Get() || FlagOf(nil).Peek() {
		t.Fatal("FlagOf(nil) must report false")
	}
	if got := PeekText(nil); got != "" {
		t.Fatalf("PeekText(nil) = %q, want empty", got)
	}
	if PeekBool(nil) {
		t.Fatal("PeekBool(nil) = true, want false")
	}

	txtReader := textReader(txtSig.Get)
	flagReader := FlagOf(flagSig.Get)

	runs := 0
	var seenPeekText string
	var seenPeekBool bool
	tt := ui.NewTester(func() {
		ui.Text(txtReader.Get)
		ui.Watch(func() int {
			runs++
			seenPeekText = PeekText(txtSig.Get)
			seenPeekBool = PeekBool(flagSig.Get)
			_ = txtReader.Peek()
			_ = flagReader.Peek()
			return tick.Get()
		}, func(int, int) {})
	}, 60, 40)
	t.Cleanup(tt.Close)
	tt.Frame()

	initialRuns := runs
	if seenPeekText != "initial" || seenPeekBool {
		t.Fatalf("initial peek got (%q, %v), want (\"initial\", false)", seenPeekText, seenPeekBool)
	}
	if !tt.HasText("initial") {
		t.Fatal("expected Text reader binding to render initial text")
	}

	txtSig.Set("updated")
	flagSig.Set(true)
	tt.Frame()

	// PeekText/PeekBool/Reader.Peek must NOT have subscribed the watch.
	if runs != initialRuns {
		t.Fatalf("Peek subscribed watch: runs went %d -> %d", initialRuns, runs)
	}
	if !tt.HasText("updated") {
		t.Fatal("expected Text reader binding to track updates")
	}
	if !flagReader.Peek() || txtReader.Peek() != "updated" {
		t.Fatalf("reader Peek got (%q, %v), want (\"updated\", true)", txtReader.Peek(), flagReader.Peek())
	}

	tick.Set(1)
	tt.Frame()
	if runs != initialRuns+1 || seenPeekText != "updated" || !seenPeekBool {
		t.Fatalf("after tick got runs=%d peek=(%q, %v)", runs, seenPeekText, seenPeekBool)
	}
}
