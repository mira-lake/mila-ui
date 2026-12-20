package messagenav_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
)

func TestNilStateOmitsView(t *testing.T) {
	testkit.New(t, func() {
		if messagenav.Directory(nil, []messagenav.Entry(nil), messagenav.DirectoryOptions{}).Valid() {
			t.Fatal("Directory rendered without state")
		}
		if messagenav.Rail(nil, []messagenav.Entry(nil), messagenav.Options{}).Valid() {
			t.Fatal("Rail rendered without state")
		}
		if messagenav.Navigator(nil, []messagenav.Entry(nil), messagenav.NavigatorOptions{}).Valid() {
			t.Fatal("Navigator rendered without state")
		}
		if messagenav.IndexedNavigator(nil, func(messagenav.IndexQuery) messagenav.EntryIndex {
			t.Fatal("indexed source read without state")
			return messagenav.EntryIndex{}
		}, messagenav.NavigatorOptions{}).Valid() {
			t.Fatal("IndexedNavigator rendered without state")
		}
		if messagenav.IndexedNavigator(&messagenav.NavigatorState{}, nil, messagenav.NavigatorOptions{}).Valid() {
			t.Fatal("IndexedNavigator rendered without source")
		}
	}, testkit.WithSize(320, 240)).Frame()
}

func TestStateAndNavigatorStateZeroAndNilOutsideWindow(t *testing.T) {
	var nilState *messagenav.State
	if nilState.Query() != "" || nilState.QuerySignal() != nil {
		t.Fatal("nil State returned non-zero query or signal")
	}
	nilState.SetQuery("ignored")

	var zeroState messagenav.State
	zeroState.SetQuery("hello")
	if zeroState.Query() != "hello" || zeroState.QuerySignal().Peek() != "hello" {
		t.Fatalf("zero State lost pre-mount write: %q", zeroState.Query())
	}

	var nilNav *messagenav.NavigatorState
	if nilNav.Open() || nilNav.OpenSignal() != nil {
		t.Fatal("nil NavigatorState returned open or non-nil signal")
	}
	nilNav.SetOpen(true)

	var zeroNav messagenav.NavigatorState
	zeroNav.SetOpen(true)
	if !zeroNav.Open() || !zeroNav.OpenSignal().Peek() {
		t.Fatal("zero NavigatorState lost pre-mount open write")
	}
}
