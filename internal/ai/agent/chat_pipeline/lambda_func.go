package chat_pipeline

import (
	"context"
	"fmt"
	"time"
)

// newInputToRagLambda component initialization function of node 'InputToQuery' in graph 'EinoAgent'
func newInputToRagLambda(ctx context.Context, input *UserMessage, opts ...any) (output string, err error) {
	return input.Query, nil
}

// newInputToChatLambda component initialization function of node 'InputToHistory' in graph 'EinoAgent'
func newInputToChatLambda(ctx context.Context, input *UserMessage, opts ...any) (output map[string]any, err error) {
	content := fmt.Sprintf("%s\n\n当前时间：%s", input.Query, time.Now().Format("2006-01-02 15:04:05"))
	return map[string]any{
		"content": content,
		"history": input.History,
	}, nil
}
