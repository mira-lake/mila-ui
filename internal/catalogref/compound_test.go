package catalogref

import (
	"strings"
	"testing"
)

func TestMatchCompound(t *testing.T) {
	contains := func(word string) bool {
		return strings.Contains("展开 明细 已用 剩余 表格 排序 节点 点选 api", word)
	}
	for _, tc := range []struct {
		query string
		want  bool
	}{
		{"展开明细", true}, {"表格排序展开", true}, {"已用和剩余", true}, {"可展开", true},
		{"节点选", true}, {"api表格展开", true}, {"表格展开api", true},
		{"展开api明细", false}, {"展开明细api", true},
		{"展开", false}, {"展开明", false}, {"展开明细图标", false}, {"展开与未知", false},
		{"表格展开xyz", false}, {"xyz展开明细", false}, {"api", false}, {"的与和", false},
	} {
		if got := MatchCompound(tc.query, contains); got != tc.want {
			t.Errorf("MatchCompound(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}
