package sessionref_test

import (
	"strings"
	"testing"

	"github.com/oagentkit/promptx/sessionref"
)

// TestCutTrailingNewlineIsNotExtraLine 按行裁剪的行数判定以行终止符为准
// （issue #180）：带尾随换行的 N 行文本就是 N 行，不能因 strings.Split
// 多出的空尾段被当成 N+1 行——否则 MaxLines 恰等于行数时误报 Truncated=true
// 并吞掉尾换行，注入面出现假的 truncated=true 声明、Digest 也随边界漂移。
func TestCutTrailingNewlineIsNotExtraLine(t *testing.T) {
	cases := []struct {
		name          string
		body          string
		maxLines      int
		wantBody      string
		wantTruncated bool
	}{
		{"尾随换行 1 行不截断", "a\n", 1, "a\n", false},
		{"尾随换行 2 行不截断", "a\nb\n", 2, "a\nb\n", false},
		{"无尾随换行 2 行不截断", "a\nb", 2, "a\nb", false},
		{"单个换行是 1 行", "\n", 1, "\n", false},
		{"空串不截断", "", 1, "", false},
		{"a加空行带尾换行是 2 行", "a\n\n", 2, "a\n\n", false},
		{"3 行无尾换行截到 2 行", "a\nb\nc", 2, "a\nb", true},
		{"3 行带尾换行截到 2 行", "a\nb\nc\n", 2, "a\nb", true},
		{"恰好 3 行带尾换行不截断", "a\nb\nc\n", 3, "a\nb\nc\n", false},
		{"无限行上限不改动", "a\nb\n", 0, "a\nb\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := mustCapture(t, c.body, sessionref.Bounds{MaxLines: c.maxLines})
			if r.Body != c.wantBody {
				t.Fatalf("Body = %q，期望 %q（truncated=%v）", r.Body, c.wantBody, r.Truncated)
			}
			if r.Truncated != c.wantTruncated {
				t.Fatalf("Truncated = %v，期望 %v（body=%q maxLines=%d）",
					r.Truncated, c.wantTruncated, c.body, c.maxLines)
			}
		})
	}
}

// TestRenderNoFakeTruncatedForTrailingNewline 尾随换行恰好达上限时不应在
// 注入面渲染出假的 truncated=true 声明（issue #180）。
func TestRenderNoFakeTruncatedForTrailingNewline(t *testing.T) {
	r := mustCapture(t, "a\n", sessionref.Bounds{MaxLines: 1})
	out := r.Render(t0, 7)
	if strings.Contains(out, "truncated=true") {
		t.Fatalf("未截断却渲染出 truncated=true:\n%s", out)
	}
	if !strings.HasSuffix(out, "a\n\n</system-reminder>") && !strings.Contains(out, "a\n") {
		t.Fatalf("尾换行应保留在正文里:\n%s", out)
	}
}
