package tools

import (
	"context"
	"time"

	"SuperBizAgent/internal/repository"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type auditedTool struct {
	tool.InvokableTool
	name string
}

func (a *auditedTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return a.InvokableTool.Info(ctx)
}

func (a *auditedTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	started := time.Now()
	output, err := a.InvokableTool.InvokableRun(ctx, argumentsInJSON, opts...)
	sessionID, _ := ctx.Value("session_id").(string)
	requestID, _ := ctx.Value("request_id").(string)
	isErr := err != nil
	result := output
	if isErr {
		result = err.Error()
	}
	repository.RecordToolAudit(ctx, sessionID, requestID, a.name, argumentsInJSON, result, isErr, time.Since(started))
	return output, err
}

func WrapToolsWithAudit(ctx context.Context, tools []tool.BaseTool) ([]tool.BaseTool, error) {
	out := make([]tool.BaseTool, 0, len(tools))
	for _, t := range tools {
		if invokable, ok := t.(tool.InvokableTool); ok {
			info, err := invokable.Info(ctx)
			if err != nil {
				return nil, err
			}
			name := ""
			if info != nil {
				name = info.Name
			}
			out = append(out, &auditedTool{InvokableTool: invokable, name: name})
			continue
		}
		out = append(out, t)
	}
	return out, nil
}
