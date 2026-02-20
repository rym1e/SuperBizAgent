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
