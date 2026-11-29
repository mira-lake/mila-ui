package messagenav_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"testing"
)

func TestNilStateOmitsView(t *testing.T) {
	ui.NewTester(func(c *ui.Context) {
		if messagenav.Directory(c, nil, nil, messagenav.DirectoryOptions{}).Valid() {
			t.Fatal("Directory rendered without state")
		}
		if messagenav.Rail(c, nil, nil, messagenav.Options{}).Valid() {
			t.Fatal("Rail rendered without state")
		}
		if messagenav.Navigator(c, nil, nil, messagenav.NavigatorOptions{}).Valid() {
			t.Fatal("Navigator rendered without state")
		}
	}, 320, 240).Frame()
}
