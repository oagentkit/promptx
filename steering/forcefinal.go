package steering

// forcefinal.go —— 强制收尾转向缺省文案（promptx 承接件，原
// goagent-runtime agentloop.defaultForceFinalPrompt 逐字迁入）。
//
// 语义：预算/额度耗尽时，宿主需要模型**立即收尾**——这是一条运行中转向
// 指令（guide 投递语义：下一个模型请求边界注入，不打断当前工具执行），
// 不是系统提示词分段（sysprompt 面），故落本包。
//
// 宿主注入面不因此收窄：宿主自定义文案（runtime 的 ForceFinalPrompt 注入
// 缝）优先，未注入时回落本缺省——本包提供的是**框架缺省**，不是唯一出口。
//
// 生命周期: Experimental（随本仓定级；初值如实记为不承诺兼容）。

// ForceFinalPrompt 预算/额度耗尽时的强制收尾缺省文案。
//
// 文案逐字冻结（原 runtime defaultForceFinalPrompt 兼容基线）：改这行 =
// 改所有未自定义宿主的模型看到的收尾指令。
const ForceFinalPrompt = "预算已用尽：请基于已有信息立即给出最终回答，不要再调用工具。"
