package steering

import "testing"

// TestForceFinalPromptFrozen 文案逐字钉住——原 runtime 兼容基线，改这行
// 即改所有未自定义宿主的模型收尾指令。
func TestForceFinalPromptFrozen(t *testing.T) {
	const want = "预算已用尽：请基于已有信息立即给出最终回答，不要再调用工具。"
	if ForceFinalPrompt != want {
		t.Fatalf("文案漂移:\n got: %q\nwant: %q", ForceFinalPrompt, want)
	}
	if ForceFinalPrompt == "" {
		t.Fatal("缺省文案不得为空")
	}
}
