package agent

import (
	"strings"

	"github.com/cloudwego/eino/schema"
)

func UpdateTodo(messages []*schema.Message, todo string) []*schema.Message {
	if strings.TrimSpace(todo) == "" {
		return messages
	}

	content := "【内部状态复述 (Internal Monologue)】\n当前最新计划与待办事项如下：\n" + todo + "\n请严格按照上述计划执行下一步操作。"
	todoMsg := schema.SystemMessage(content)
	
	// Ensure the todo is always appended as a separate message
	return append(messages, todoMsg)
}

func ApplyToolGating(messages []*schema.Message, sessionStatus string) []*schema.Message {
	if sessionStatus == "" {
		return messages
	}

	instruction := ""
	switch sessionStatus {
	case "SEARCHING":
		instruction = "当前状态下，你应优先考虑使用 [检索类、文档查询类] 工具，禁止使用 [修改、重启、高危操作类] 工具。"
	case "ANALYZING":
		instruction = "当前状态下，你应优先考虑使用 [日志分析、指标查询类] 工具，禁止使用 [重启、部署等操作类] 工具。"
	case "FIXING", "ACTION":
		instruction = "当前状态下，你可基于之前的分析结果，优先考虑使用 [操作、修复类] 工具。"
	default:
		return messages
	}

	gatingContent := "【系统软约束 (Tool Gating)】\n状态机识别当前会话状态为: " + sessionStatus + "\n" + instruction + "\n请严格遵守动作空间约束。"
	gatingMsg := schema.SystemMessage(gatingContent)
	return append(messages, gatingMsg)
}

func EnsureStableSystemPrefix(messages []*schema.Message) []*schema.Message {
	if len(messages) == 0 {
		return messages
	}
	systemRole := schema.SystemMessage("").Role
	var systemMsg *schema.Message
	rest := make([]*schema.Message, 0, len(messages))
	for _, msg := range messages {
		if systemMsg == nil && msg.Role == systemRole {
			systemMsg = msg
			continue
		}
		rest = append(rest, msg)
	}
	if systemMsg == nil {
		return messages
	}
	out := make([]*schema.Message, 0, len(messages))
	out = append(out, systemMsg)
	out = append(out, rest...)
	return out
}
