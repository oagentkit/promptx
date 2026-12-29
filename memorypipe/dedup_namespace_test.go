package memorypipe

import (
	"testing"
	"time"
)

// TestDedupKeyNamespacesArePartitioned 去重键按「有 ID / 无 ID」分区（issue #179）：
// 旧实现里有 ID 直接用 e.ID、无 ID 用 "text:"+e.Text，共用同一平面——真 ID 为
// "text:<另一条正文>" 的条目与无 ID 条目撞键，被静默合并（不 pieces 也不 dropped）。
// 分区后 ID 与 Text 永不互相撞键，同 ID / 无 ID 同正文各自仍去重留最新。
func TestDedupKeyNamespacesArePartitioned(t *testing.T) {
	at := base.Add(time.Hour)
	cases := []struct {
		name         string
		entries      []Entry
		wantPieces   int
		wantDropped  int
		wantPieceIDs map[string]bool
		wantText     string
	}{
		{
			name: "真 ID 形如 text:<正文> 不得与无 ID 条目撞键",
			entries: []Entry{
				entry("text:hello", "A 条", "project", "s", base),
				entry("", "hello", "project", "s", at),
			},
			wantPieces:   2,
			wantDropped:  0,
			wantPieceIDs: map[string]bool{"text:hello": true, "": true},
		},
		{
			name: "同 ID 仍然去重留最新",
			entries: []Entry{
				entry("m1", "旧结论", "project", "s", base),
				entry("m1", "新结论", "project", "s", at),
			},
			wantPieces:   1,
			wantDropped:  0,
			wantPieceIDs: map[string]bool{"m1": true},
			wantText:     "新结论",
		},
		{
			name: "无 ID 同正文仍然去重留最新",
			entries: []Entry{
				entry("", "hello", "project", "s", base),
				entry("", "hello", "project", "s", at),
			},
			wantPieces:   1,
			wantDropped:  0,
			wantPieceIDs: map[string]bool{"": true},
			wantText:     "hello",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := Build(c.entries, Query{Scope: "project"})
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Pieces) != c.wantPieces || len(res.Dropped) != c.wantDropped {
				t.Fatalf("pieces=%d dropped=%d，期望 pieces=%d dropped=%d: %+v",
					len(res.Pieces), len(res.Dropped), c.wantPieces, c.wantDropped, res)
			}
			for _, p := range res.Pieces {
				if !c.wantPieceIDs[p.Entry.ID] {
					t.Fatalf("意外保留条目 ID=%q: %+v", p.Entry.ID, res.Pieces)
				}
				if c.wantText != "" && p.Text != c.wantText {
					t.Fatalf("应保留最新正文 %q，实得 %q", c.wantText, p.Text)
				}
			}
		})
	}
}
