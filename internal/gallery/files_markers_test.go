package gallery

import "testing"

func TestFilesDraftMarker(t *testing.T) {
	var m threadInfoFilesModel
	m.init()
	defer m.close()
	n := func() bool { return m.tree[1].Children[0].Modified }
	if n() {
		t.Error("version change marked as unsaved")
	}
	m.selectFile("docs/matrix.md")
	m.change(m.ActivePath, "edit")
	if !n() {
		t.Error("missing draft marker")
	}
	if !m.save(m.ActivePath, "edit") || n() {
		t.Error("saved draft still marked")
	}
}
