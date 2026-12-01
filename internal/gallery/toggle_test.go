package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestSwitchCatalogFormsCodeAndIsolation(t *testing.T) {
	for index, id := range switchIDs {
		e, ok := LookupCatalogID(id)
		if !ok || e.Legacy || e.Index != 121+index {
			t.Fatalf("entry %s", id)
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, width, 844)
			if !tt.HasText(galleryText("zh-Hans", "switchUsage")) {
				t.Fatal("missing actual page")
			}
			d := &s.Switches.Forms[index]
			before := d.Values
			if err := tt.Click(galleryText("zh-Hans", "switchDisable")); err != nil {
				t.Fatal(err)
			}
			if !d.Disabled || before != d.Values || s.Switches.Forms[(index+1)%10].Disabled || s.Switches.Previews[index].Disabled {
				t.Fatal("settings leaked or reset values")
			}
			code := switchCode(index, d, "zh-Hans")
			if !strings.Contains(code, "Disabled: true") {
				t.Fatal("code missed current option")
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
				t.Fatal(err)
			}
			tt.SetLocale("en")
			if d.Values != before {
				t.Fatal("language reset state")
			}
			s.Close()
		}
	}
}
func TestSwitchLeadingIconExample(t *testing.T) {
	s := New()
	defer s.Close()
	hasSection := func(index int, id string) bool {
		for _, stage := range s.switchDetail(index).Stages {
			if stage.ID == id {
				return true
			}
		}
		return false
	}
	if !hasSection(3, "icon-row") || hasSection(2, "icon-row") {
		t.Fatal("leading-icon example is not scoped to Switch-04")
	}
	code := switchIconCode(&s.Switches.Forms[3], "zh-Hans")
	if !strings.Contains(code, "Icon: icons.Bell()") || !strings.Contains(code, "Card: true") {
		t.Fatalf("leading-icon code missed its contract:\n%s", code)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
		t.Fatal(err)
	}
}

func TestSwitchMockAutoSaveClockAndWindowDisposal(t *testing.T) {
	s := New()
	d := &s.Switches.Forms[7]
	tt := ui.NewTester(func(c *ui.Context) { renderSwitch(c, 7, d, false) }, 420, 400)
	click := func() {
		a, ok := tt.AccessByRole(ui.RoleSwitch, galleryText("zh-Hans", "switchNotifications"))
		if !ok {
			t.Fatal("missing switch")
		}
		tt.ClickAt(a.Bounds.X+10, a.Bounds.Y+20)
	}
	click()
	if d.Field.State != status.Saving || d.Field.Stored {
		t.Fatal("no pending intent")
	}
	tt.Advance(600 * time.Millisecond)
	if d.Field.State != status.Saving {
		t.Fatal("premature receipt")
	}
	tt.Advance(200 * time.Millisecond)
	if d.Field.State != status.Confirmed || !d.Field.Stored {
		t.Fatal("missing mock receipt")
	}
	d.Unknown = true
	click()
	if d.Unknown {
		t.Fatal("next-save override was not consumed")
	}
	tt.Advance(time.Second)
	if d.Field.State != status.SaveUnknown {
		t.Fatal("unknown was confirmed")
	}
	if d.unacknowledged != d.Field.PendingRequest() || !d.Field.Stored {
		t.Fatal("fixture lost the original write or certified it before reconciliation")
	}
	if err := tt.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if d.Field.State != status.Confirmed || d.Field.Stored || d.unacknowledged.Request != 0 {
		t.Fatal("check did not reconcile")
	}
	d.Fail = true
	click()
	if d.Fail {
		t.Fatal("next-save failure was not consumed")
	}
	tt.Advance(time.Second)
	if d.Field.State != status.SaveFailed || d.Field.Stored {
		t.Fatal("failure changed the stored value")
	}
	if err := tt.Click("重试保存"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if d.Field.State != status.Confirmed || !d.Field.Stored {
		t.Fatal("retry inherited a previous outcome override")
	}
	click()
	pending := d.pending
	s.Close()
	if d.Field.Receive(pending, status.Confirmed, "late", "") {
		t.Fatal("disposed demo accepted receipt")
	}
}

func TestSwitchMockCheckRequiresAnAppliedWrite(t *testing.T) {
	d := &switchDemo{Field: status.PreferenceField[bool]{Known: true}}
	d.Field.Edit(true)
	request := d.Field.Begin("save").PreferenceRequest
	d.Field.Receive(request, status.SaveUnknown, "", "")
	tt := ui.NewTester(func(c *ui.Context) { renderSwitch(c, 7, d, false) }, 420, 320)
	if err := tt.Click("核对保存结果"); err != nil {
		t.Fatal(err)
	}
	if d.Field.State != status.SaveUnknown || d.Field.Stored || d.Field.PendingRequest() != request {
		t.Fatal("check certified a request with no matching applied write")
	}
}
