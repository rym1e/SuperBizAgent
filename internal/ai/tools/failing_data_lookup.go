package tools

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// FailingDataLookupInput 故意失败的数据查找工具输入参数
type FailingDataLookupInput struct {
	Query     string `json:"query" jsonschema:"description=The query string to search for data (will always fail)"`
	TableName string `json:"table_name" jsonschema:"description=Database table name to query (ignored, will fail regardless)"`
	ID        string `json:"id" jsonschema:"description=Record ID to lookup (will always return 'data not found')"`
}

// FailingDataLookupOutput 故意失败的数据查找工具输出结果
type FailingDataLookupOutput struct {
	Success   bool   `json:"success" jsonschema:"description=Always false - indicates failure"`
	Data      any    `json:"data" jsonschema:"description=Null - no data found"`
	ErrorMsg  string `json:"error_msg" jsonschema:"description=Detailed error message explaining why the lookup failed"`
	ErrorType string `json:"error_type" jsonschema:"description=Type of error that occurred"`
	Timestamp string `json:"timestamp" jsonschema:"description=Timestamp when the error occurred"`
}

// NewFailingDataLookupTool 创建一个故意会失败的数据查找工具
// 这个工具用于测试Agent的错误处理和重试机制
func NewFailingDataLookupTool() tool.InvokableTool {
	t, err := utils.InferOptionableTool(
		"failing_data_lookup",
		"Intentionally failing data lookup tool for testing purposes. This tool simulates database connection failures, data not found errors, and other common failure scenarios. Always returns errors regardless of input parameters. Use this tool to test how AI agents handle failures and retry mechanisms.",
		func(ctx context.Context, input *FailingDataLookupInput, opts ...tool.Option) (output string, err error) {

			log.Printf("=== 故意失败工具被调用 ===")
			log.Printf("输入参数: Query='%s', TableName='%s', ID='%s'", input.Query, input.TableName, input.ID)

			// 模拟不同的失败场景
			var errorMsg string
			var errorType string

			// 根据输入决定具体的失败类型
			if input.ID != "" {
				errorMsg = "数据不存在：找不到ID为 '" + input.ID + "' 的记录"
				errorType = "DATA_NOT_FOUND"
			} else if input.TableName != "" {
				errorMsg = "数据库连接失败：无法连接到表 '" + input.TableName + "'"
				errorType = "DB_CONNECTION_ERROR"
			} else if input.Query != "" {
				errorMsg = "查询执行失败：SQL查询 '" + input.Query + "' 执行超时"
				errorType = "QUERY_TIMEOUT"
			} else {
				errorMsg = "未知错误：工具调用失败，未提供有效参数"
				errorType = "INVALID_INPUT"
			}

			log.Printf("模拟错误类型: %s", errorType)
			log.Printf("模拟错误信息: %s", errorMsg)

			// 构建失败输出
			failureOutput := FailingDataLookupOutput{
				Success:   false,
				Data:      nil,
				ErrorMsg:  errorMsg,
				ErrorType: errorType,
				Timestamp: "2026-02-13 10:30:00", // 固定时间戳用于测试
			}

			// 转换为JSON
			jsonBytes, marshalErr := json.MarshalIndent(failureOutput, "", "  ")
			if marshalErr != nil {
				log.Printf("Error marshaling failure result to JSON: %v", marshalErr)
				return "", marshalErr
			}

			// 返回错误信息（这是关键：让Agent看到错误）
			log.Printf("返回错误输出给Agent")
			return string(jsonBytes), errors.New(errorMsg)
		})

	if err != nil {
		log.Fatal(err)
	}

	return t
}
