package pathpicker

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTruncateLabel(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"short", "hello", "hello"},
		{"limit", strings.Repeat("x", 22), strings.Repeat("x", 22)},
		{"ASCII", strings.Repeat("x", 23), strings.Repeat("x", 21) + "…"},
		{"CJK", strings.Repeat("目录", 12), strings.Repeat("目录", 10) + "目…"},
		{"combining", strings.Repeat("a\u0301", 12), strings.Repeat("a\u0301", 10) + "a…"},
		{"short invalid", "a\xffb", "a\xffb"},
		{"invalid prefix", "a\xfe\xff" + strings.Repeat("x", 30), "a\ufffd\ufffd" + strings.Repeat("x", 18) + "…"},
		{"long", strings.Repeat("行", 1<<20), strings.Repeat("行", 21) + "…"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncateLabel(tc.input, 22); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func benchmarkLabel(b *testing.B, name string) {
	b.ReportAllocs()
	for b.Loop() {
		truncateLabel(name, 22)
	}
}

func BenchmarkTruncateLabel(b *testing.B) {
	for _, n := range []int{32, 1 << 20} {
		label := "short"
		if n > 32 {
			label = "long"
		}
		b.Run(label, func(b *testing.B) { benchmarkLabel(b, strings.Repeat("界", n)) })
	}
}

func TestTruncateLabelAllocationBound(t *testing.T) {
	measure := func(n int) int64 {
		name := strings.Repeat("界", n)
		result := testing.Benchmark(func(b *testing.B) { benchmarkLabel(b, name) })
		return result.AllocedBytesPerOp()
	}
	short, long := measure(32), measure(1<<20)
	if long > short+16 || long > 128 {
		t.Fatalf("bytes per label grew from %d to %d", short, long)
	}
}

func TestFooterSameTargetRefreshAllocFree(t *testing.T) {
	ui.TakeTurn(t)
	state := NewState("/work")
	defer state.Close()
	var h *binding
	tt := ui.NewTester(func() {
		root := ui.Column()
		h = bind(mountGate(root), state, nil, nil, nil, InputOptions{Options: Options{ConfirmLabel: func() string { return "Select" }}})
		root.Children(func() { bindFooter(h, nil, browserList) })
	}, 780, 160)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	before := tt.Stats().Made
	if n := testing.AllocsPerRun(32, func() {
		h.view.Notify()
		tt.Frame()
	}); n != 0 {
		t.Fatalf("same-target refresh allocated %v times", n)
	}
	if tt.Stats().Made != before {
		t.Fatal("footer rebuilt for the same target")
	}
}
