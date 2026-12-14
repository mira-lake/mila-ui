package commandpalette_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func tester(t testing.TB, view func(), width, height float32, reduced ...bool) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithoutTheme(), testkit.WithSize(width, height), testkit.WithReduceMotion(len(reduced) > 0 && reduced[0])).Tester
}

// Bind a host that can edit a catalog in place and publish several changes
// together. The handlers resolve the current host action at delivery.
func bindCatalog(items *[]commandpalette.Item, o *commandpalette.Options) (func() []commandpalette.Item, commandpalette.Options, func()) {
	revision := ui.NewSignal(0)
	opts := *o
	opts.Loading = func() bool { revision.Get(); return prop.ReadBool(o.Loading) }
	opts.Error = func() string { revision.Get(); return prop.ReadText(o.Error) }
	opts.HostFiltered = func() bool { revision.Get(); return prop.ReadBool(o.HostFiltered) }
	if o.OnChoose != nil {
		opts.OnChoose = func(id string) { o.OnChoose(id) }
	}
	itemsFn := func() []commandpalette.Item { revision.Get(); return *items }
	return itemsFn, opts, func() { revision.Update(func(i int) int { return i + 1 }) }
}
