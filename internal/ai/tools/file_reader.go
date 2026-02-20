package tools

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type ReadFileSegmentInput struct {
	Path      string `json:"path" jsonschema:"description=Absolute or relative file path"`
	LineStart int    `json:"line_start" jsonschema:"description=Start line number, 1-based"`
	LineEnd   int    `json:"line_end" jsonschema:"description=End line number, inclusive"`
}

type ReadFileSegmentOutput struct {
	Success bool   `json:"success"`
	Content string `json:"content,omitempty"`
	Message string `json:"message,omitempty"`
}

func NewReadFileSegmentTool() tool.InvokableTool {
	t, err := utils.InferOptionableTool(
		"read_file_segment",
		"Read a range of lines from a file. Provide path, line_start, and line_end.",
		func(ctx context.Context, input *ReadFileSegmentInput, opts ...tool.Option) (output string, err error) {
			if input == nil || strings.TrimSpace(input.Path) == "" {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: "path is required"})
			}
			if input.LineStart <= 0 || input.LineEnd < input.LineStart {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: "invalid line range"})
			}
			path := filepath.Clean(input.Path)
			info, err := os.Stat(path)
			if err != nil {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: err.Error()})
			}
			if info.IsDir() {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: "path is a directory"})
			}
			file, err := os.Open(path)
			if err != nil {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: err.Error()})
			}
			defer file.Close()
			scanner := bufio.NewScanner(file)
			line := 0
			var lines []string
			for scanner.Scan() {
				line++
				if line < input.LineStart {
					continue
				}
				if line > input.LineEnd {
					break
				}
				lines = append(lines, fmt.Sprintf("%d: %s", line, scanner.Text()))
			}
			if err := scanner.Err(); err != nil {
				return marshalFileSegment(ReadFileSegmentOutput{Success: false, Message: err.Error()})
			}
			return marshalFileSegment(ReadFileSegmentOutput{Success: true, Content: strings.Join(lines, "\n")})
		})
	if err != nil {
		return nil
	}
	return t
}

func marshalFileSegment(out ReadFileSegmentOutput) (string, error) {
	bytes, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
