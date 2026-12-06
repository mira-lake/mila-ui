package gallery

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func clickThreadInfoArtifact(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RoleButton, title)
	if !ok {
		t.Fatalf("no artifact title button: %s", title)
	}
	tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
}

func TestThreadInfoArtifactVersionsAndSourceNavigation(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	clickThreadInfoArtifact(t, tt, "Review specification")
	if !d.ArtifactDetailsOpen("specification") || d.ArtifactVersions["specification"] != "2" {
		saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "artifact-open-failed.png")
		t.Fatalf("artifact title did not open its current revision: open=%v ver=%q selected=%q", d.ArtifactDetailsOpen("specification"), d.ArtifactVersions["specification"], d.ArtifactSelected)
	}
	version, ok := tt.AccessByRole(ui.RolePopUpButton, "Version")
	if !ok {
		t.Fatal("no native revision selector")
	}
	tt.ClickAt(version.Bounds.X+version.Bounds.W/2, version.Bounds.Y+version.Bounds.H/2)
	option, ok := tt.AccessByRole(ui.RoleOption, "v1")
	if !ok {
		t.Fatal("no original v1 choice")
	}
	tt.ClickAt(option.Bounds.X+option.Bounds.W/2, option.Bounds.Y+option.Bounds.H/2)
	if d.ArtifactVersions["specification"] != "1" || !d.ArtifactDetailsOpen("specification") {
		t.Fatal("revision choice did not stay with the original artifact")
	}
	threadInfoClick(t, tt, "Copy artifact path")
	if tt.Clipboard() != "/workspace/atlas/deliverables/review-spec-v1.md" {
		t.Fatal("copy used latest content instead of the selected revision")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "artifact-revision.png")
	tt.Key(0, ui.KeyEscape)
	if d.ArtifactDetailsOpen("specification") || !*d.Open["artifacts"] {
		t.Fatal("Escape did not dismiss just the artifact details")
	}
	mustClick(t, tt, "Collaboration")
	tt.Advance(time.Second)
	clickThreadInfoArtifact(t, tt, "Regression results")
	mustClick(t, tt, "Locate artifact source")
	tt.Advance(time.Second)
	if !*d.Open["collaboration"] || !*d.CollaborationOpen["keyboard"] || d.CollaborationSelected != "regression" {
		t.Fatal("source navigation did not reveal the original nested producer")
	}
	if d.ArtifactDetailsOpen("verification") {
		t.Fatal("source navigation left the artifact popover open")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "artifact-source-reveal.png")
	if d.ArtifactVersions["specification"] != "1" {
		t.Fatal("navigating to a source discarded another artifact's revision")
	}
	tt.Key(0, ui.KeyDown)
	if d.CollaborationSelected != "architecture" {
		t.Fatal("source navigation did not transfer keyboard focus to the tree")
	}
}

func TestThreadInfoArtifactNativeKeyboardActivation(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	row, ok := tt.AccessByRole(ui.RoleListItem, "Review specification")
	if !ok {
		t.Fatal("no native artifact row")
	}
	tt.ClickAt(row.Bounds.X+4, row.Bounds.Y+row.Bounds.H/2)
	if d.ArtifactSelected != "specification" || d.ArtifactDetailsOpen("specification") {
		t.Fatal("inspection selection activated the artifact")
	}
	tt.Key(0, ui.KeyEnter)
	if !d.ArtifactDetailsOpen("specification") {
		t.Fatal("native Enter did not activate the selected artifact")
	}
	tt.Key(0, ui.KeyEscape)
	if d.ArtifactDetailsOpen("specification") || !*d.Open["artifacts"] {
		t.Fatal("keyboard dismissal crossed overlay ownership")
	}
}

func TestThreadInfoArtifactSearchAndPopupOwnership(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 300, false, "en")
	threadInfoClick(t, tt, "Search artifacts")
	query, ok := tt.AccessByRole(ui.RoleTextField, "Search artifacts")
	if !ok {
		t.Fatal("no artifact query editor")
	}
	tt.ClickAt(query.Bounds.X+15, query.Bounds.Y+query.Bounds.H/2)
	tt.Type("keyboard")
	if !tt.HasText("Keyboard navigation report") || tt.HasText("Review specification") {
		t.Fatal("artifact query failed to filter original objects")
	}
	clickThreadInfoArtifact(t, tt, "Keyboard navigation report")
	if !d.ArtifactDetailsOpen("keyboard-report") || d.ArtifactDetailsOpen("specification") {
		t.Fatal("artifact popover lost its object owner")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "artifact-narrow-light.png")
	mustClick(t, tt, "Close artifact details")
	if d.ArtifactDetailsOpen("keyboard-report") || !*d.Open["artifacts"] {
		t.Fatal("explicit close did not dismiss only the artifact details")
	}
	mustClick(t, tt, "Close artifact search")
	if d.ArtifactQuery != "" || !tt.HasText("Review specification") {
		t.Fatal("closing query did not restore the artifact index")
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "artifact-query-closed.png")
	clickThreadInfoArtifact(t, tt, "Review marker preview")
	if !tt.HasText("Current thread") {
		t.Fatal("current-thread output has no source attribution")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Artifacts")
	tt.Advance(time.Second)
	mustClick(t, tt, "Artifacts")
	tt.Advance(time.Second)
	for _, art := range threadInfoArtifacts {
		if d.ArtifactDetailsOpen(art.ID) {
			t.Fatal("section remount reopened dismissed artifact details")
		}
	}
}
