package plan_execute_replan

import (
	"context"
	"fmt"
	"strings"

	"SuperBizAgent/internal/ai/agent"

	"github.com/cloudwego/eino-examples/adk/common/prints"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/planexecute"
	"github.com/cloudwego/eino/schema"
)

func BuildPlanAgent(ctx context.Context, query string) (string, []string, error) {
	planAgent, err := NewPlanner(ctx)
	if err != nil {
		return "", []string{}, err
	}
	executeAgent, err := NewExecutor(ctx)
	if err != nil {
		return "", []string{}, err
	}
	replanAgent, err := NewRePlanAgent(ctx)
	if err != nil {
		return "", []string{}, err
	}
	planExecuteAgent, err := planexecute.New(ctx, &planexecute.Config{
		Planner:       planAgent,
		Executor:      executeAgent,
		Replanner:     replanAgent,
		MaxIterations: 20,
	})
	if err != nil {
		return "", []string{}, fmt.Errorf("build PlanExecuteAgent Error: %v", err)
	}
	r := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent: planExecuteAgent,
	})
	messages := []*schema.Message{schema.UserMessage(query)}
	iter := r.Run(ctx, messages)
	var lastMessage adk.Message
	var detail []string
	step := 0
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		fmt.Println("------------- Event -------------")
		prints.Event(event)
		if event.Output != nil {
			lastMessage, _, err = adk.GetMessage(event)
			detail = append(detail, lastMessage.String())
			step++
			todo := fmt.Sprintf("- 当前进度：已完成第 %d 步\n- 剩余：继续执行\n- 最新计划已更新在 todo.md", step)
			messages = append(messages, lastMessage)
			messages = agent.UpdateTodo(messages, todo)
			
			// Simple State Machine to deduce status and apply constraints
			status := "SEARCHING"
			contentStr := ""
			if lastMessage != nil {
				contentStr = lastMessage.String()
			}
			if strings.Contains(contentStr, "分析") || strings.Contains(contentStr, "log") {
				status = "ANALYZING"
			} else if strings.Contains(contentStr, "修复") || strings.Contains(contentStr, "重启") || strings.Contains(contentStr, "action") {
				status = "FIXING"
			}
			messages = agent.ApplyToolGating(messages, status)
		}
	}
	if lastMessage == nil {
		return "", []string{}, fmt.Errorf("get lastMessage Error")
	}
	return lastMessage.Content, detail, nil
}
