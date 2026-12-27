package sysprompt

import (
	"strings"
	"testing"
)

// TestParseStatusLinesSkipsBranchMetaLine 回归（deep-w6）：parseStatusLines 的
// doc 写明「首行 ## branch... 是分支元信息，状态行才是工作区状态（仅 ## 行 =
// clean，返回 nil）」，但实现只按「非空行 <=1 即 clean」截断，未剥掉首行
// ## 元信息——有改动时 GitInfo.StatusLines 与 GitSection 的 Status 区都混入
// ## 分支元信息行。
func TestParseStatusLinesSkipsBranchMetaLine(t *testing.T) {
	out := "## main...origin/main [ahead 1]\n M a.go\n?? b.go\n"
	got := parseStatusLines(out)
	if len(got) != 2 || got[0] != " M a.go" || got[1] != "?? b.go" {
		t.Fatalf("StatusLines = %q，want [\" M a.go\" \"?? b.go\"]（首行 ## 是分支元信息，不应入选）", got)
	}
	got = parseStatusLines("## main\n M only.go\n")
	if len(got) != 1 || got[0] != " M only.go" {
		t.Fatalf("单条改动 StatusLines = %q，want [\" M only.go\"]", got)
	}
	if got := parseStatusLines("## main...origin/main\n"); len(got) != 0 {
		t.Fatalf("仅 ## 行应 clean，实得 %q", got)
	}
	s := GitSection(GitInfo{Branch: "main", StatusLines: parseStatusLines(out)})
	if strings.Contains(s.Content, "## main") {
		t.Fatalf("GitSection Status 区不应含 ## 分支元信息行:\n%s", s.Content)
	}
}
