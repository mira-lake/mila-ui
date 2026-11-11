package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestTabsGalleryFormsLocalesAndSettings(t *testing.T) {
	for index, id := range tabsIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Code != fmt.Sprintf("Tabs-%02d", index+1) || entry.Index != 168+index || entry.Legacy {
			t.Fatal("tab registration")
		}
		for _, width := range []int{390, 1440} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt := ui.NewTester(s.View, width, 844)
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("original draft")
			mustClick(t, tt, tabsCopy("zh-Hans", "Plan"))
			mustClick(t, tt, tabsCopy("zh-Hans", "Draft"))
			tt.Type("plan draft")
			tt.SetLocale("en")
			if !tt.HasText("Usage and interaction") || !tt.HasText("Interaction contract") || !tt.HasText("Plan") || tt.HasText("用法与交互") || !tt.Focused("Page notes") {
				t.Fatal("tab example did not switch full locale or lost editor")
			}
			if s.Tabs.Forms[index].Selected != "plan" || s.Tabs.Forms[index].Pages[1].Draft != "plan draft" {
				t.Fatal("locale replaced tab state")
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if s.Tabs.Forms[index].Pages[1].Draft != "" {
				t.Fatal("locale discarded undo")
			}
			mustClick(t, tt, "Overview")
			mustClick(t, tt, "Page notes")
			if s.Tabs.Forms[index].Pages[0].Draft != "original draft" {
				t.Fatal("tab switch lost original draft")
			}
			if index == 5 {
				mustClick(t, tt, "Mark plan updated")
				if s.Tabs.Forms[index].Selected != "overview" || !s.Tabs.Forms[index].Notice {
					t.Fatal("attention switched page")
				}
				a, ok := tt.AccessByRole(ui.RoleTab, "Plan")
				if !ok || !strings.Contains(a.Description, "Plan updated") {
					t.Fatal("attention missing native metadata")
				}
				mustClick(t, tt, "Reveal plan")
				if s.Tabs.Forms[index].Selected != "plan" || s.Tabs.Forms[index].Notice {
					t.Fatal("host reveal did not select plan")
				}
			}
			mustClick(t, tt, "Disable tabs")
			if !s.Tabs.Forms[index].Disabled || s.Tabs.Previews[index].Disabled || s.Tabs.Forms[(index+1)%6].Disabled {
				t.Fatal("settings crossed example owner")
			}
			selected := s.Tabs.Forms[index].Selected
			mustClick(t, tt, "Notes")
			if s.Tabs.Forms[index].Selected != selected {
				t.Fatal("disabled gallery switched tabs")
			}
			s.Close()
		}
	}
}
func TestTabsGalleryCloseAddAndSourceCache(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Tabs-04")
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "关闭计划")
	d := &s.Tabs.Forms[3]
	if len(d.Pages) != 2 || d.Selected != "overview" || len(s.Tabs.Previews[3].Pages) != 3 {
		t.Fatal("close changed wrong page or preview owner")
	}
	mustClick(t, tt, "新增标签页")
	if len(d.Pages) != 3 || d.Selected != "extra-1" {
		t.Fatal("add did not select fresh ID")
	}
	tt.SetLocale("en")
	if !tt.HasText("Tab 1") {
		t.Fatal("dynamic host-owned demo label did not translate")
	}
	for index := range tabsIDs {
		d := newTabsDemo(index)
		for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
			for _, change := range []func(){func() { d.Disabled = !d.Disabled }, func() { d.DisableLast = !d.DisableLast }, func() { d.Notice = !d.Notice }} {
				change()
				code := tabsCode(index, &d, language)
				if !strings.Contains(code, "Disabled: "+strconv.FormatBool(d.Disabled)) || strings.Contains(code, "Disabled: i == len(model.Pages)-1") != d.DisableLast {
					t.Fatal("source does not match settings")
				}
				if index == 3 && (!strings.Contains(code, "options.OnClose = model.RequestClose") || !strings.Contains(code, "options.OnAdd = model.AddPage")) {
					t.Fatal("source omitted dynamic host wiring")
				}
				if index == 5 && strings.Contains(code, "items[i].Attention =") != d.Notice {
					t.Fatal("source has stale notice")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc view(c *ui.Context){\n"+code+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if allocs := testing.AllocsPerRun(100, func() { tabsCode(index, &d, language) }); allocs != 0 {
					t.Fatal("unchanged source rebuilt")
				}
			}
		}
	}
}
func TestTabsMessagesHaveBothLanguages(t *testing.T) {
	for _, key := range []string{"navTabs", "tabsOverview", "tabsPlan", "tabsNotes", "tabsFiles", "tabsActivity", "tabsSettings", "tabsHistory", "tabsSearch", "tabsResources", "tabsModels", "tabsMembers", "tabsPermissions", "tabsIntegrations", "tabsReports", "tabsNotifications", "tabsAudit", "tabsVersions", "tabsBranches", "tabsChanges", "tabsConsole", "tabsNewPage", "tabsNavigation", "tabsBody", "tabsPreviewBody", "tabsDraft", "tabsDraftHint", "tabsPlanNotice", "tabsEmpty", "tabsUsage", "tabsDisabled", "tabsDisableLast", "tabsMarkPlan", "tabsOpenPlan", "tabsClearNotice", "tabsContractTitle", "tabsContract"} {
		for _, lang := range []string{"zh-Hans", "en"} {
			if _, actual, ok := galleryCatalog.Message(lang, key); !ok || actual != lang {
				t.Fatalf("%s missing %s", lang, key)
			}
		}
	}
	for _, id := range tabsIDs {
		for _, field := range []string{"name", "purpose"} {
			key := "catalog_" + strings.ReplaceAll(id, "-", "_") + "_" + field
			for _, lang := range []string{"zh-Hans", "en"} {
				if _, actual, ok := galleryCatalog.Message(lang, key); !ok || actual != lang {
					t.Fatalf("%s missing %s", lang, key)
				}
			}
		}
	}
}
