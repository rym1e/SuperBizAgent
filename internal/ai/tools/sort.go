package tools

import (
	"context"
	"sort"

	"github.com/cloudwego/eino/components/tool"
)

func SortToolsByName(ctx context.Context, tools []tool.BaseTool) ([]tool.BaseTool, error) {
	type namedTool struct {
		tool tool.BaseTool
		name string
		idx  int
	}
	list := make([]namedTool, 0, len(tools))
	for i, t := range tools {
		info, err := t.Info(ctx)
		if err != nil {
			return nil, err
		}
		name := ""
		if info != nil {
			name = info.Name
		}
		list = append(list, namedTool{tool: t, name: name, idx: i})
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].name == list[j].name {
			return list[i].idx < list[j].idx
		}
		return list[i].name < list[j].name
	})
	out := make([]tool.BaseTool, len(list))
	for i, item := range list {
		out[i] = item.tool
	}
	return out, nil
}
