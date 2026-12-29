package taginput_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestUndoRestoresCommaWithoutSubmitting(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true})
	f.setDraft("beta,")
	f.Key(0, ui.KeyEnd)
	f.Type("x")
	f.check(t, "beta,x", 0, "alpha")
	f.Command("undo")
	f.check(t, "beta,", 0, "alpha")
	f.Key(0, ui.KeyBackspace)
	f.Type(",")
	f.check(t, "", 1, "alpha", "beta")
}

func TestCommaRequiresInsertionAtEnd(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true})
	f.setDraft("beta,")
	f.Key(0, ui.KeyHome)
	f.SetClipboard("x")
	f.Key(ui.Cmd, ui.KeyV)
	f.check(t, "xbeta,", 0, "alpha")
	f.Type(",")
	f.check(t, "x,beta,", 0, "alpha")
	f.Key(0, ui.KeyEnd)
	f.Type("x")
	f.Key(0, ui.KeyBackspace)
	f.check(t, "x,beta,", 0, "alpha")
	f.Type("x")
	f.Key(0, ui.KeyLeft)
	f.Key(0, ui.KeyDelete)
	f.check(t, "x,beta,", 0, "alpha")
	f.Key(ui.Cmd, ui.KeyA)
	f.SetClipboard("delta,")
	f.Key(ui.Cmd, ui.KeyV)
	f.check(t, "", 1, "alpha", "delta")
}

func TestCommaFromContextMenu(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true})
	f.SetSystemMenus(true)
	f.SetClipboard("beta,")
	f.Key(0, ui.KeyEnd)
	f.RightClickAt(f.MustAccessByRole(ui.RoleTextField, "Tags").Bounds.Center())
	if err := f.ChooseMenuItem("Paste"); err != nil {
		t.Fatal(err)
	}
	f.check(t, "", 1, "alpha", "beta")
}

func TestCommaExposedByCut(t *testing.T) {
	f := newIMEField(t, taginput.Options{Comma: true})
	f.SetSystemMenus(true)
	f.setDraft("beta,")
	f.Key(0, ui.KeyEnd)
	start, _ := f.TextCaret()
	f.Type("suffix")
	end, _ := f.TextCaret()
	f.Drag(end.Center(), start.Center())
	f.RightClickAt(start.Center())
	if err := f.ChooseMenuItem("Cut"); err != nil {
		t.Fatal(err)
	}
	f.check(t, "beta,", 0, "alpha")
}
