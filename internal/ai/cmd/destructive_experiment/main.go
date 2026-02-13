package main

import (
	"SuperBizAgent/internal/ai/agent/plan_execute_replan"
	"context"
	"fmt"
	"strings"
)

func main() {
	fmt.Println("=== 破坏性实验演示 ===")

	ctx := context.Background()

	// 测试用例1：触发失败工具的简单查询
	fmt.Println("\n--- 实验1: 触发失败工具 ---")
	testQueries := []string{
		"查找用户ID为123的订单信息",
		"查询数据库中不存在的记录",
		"获取ID为nonexistent的数据",
		"查找表users中的记录xyz",
	}

	for i, query := range testQueries {
		fmt.Printf("\n[%d] 测试查询: %s\n", i+1, query)
		fmt.Println(strings.Repeat("-", 50))

		resp, detail, err := plan_execute_replan.BuildPlanAgent(ctx, query)

		if err != nil {
			fmt.Printf("❌ 执行错误: %v\n", err)
		} else {
			fmt.Printf("✅ 执行成功\n")
			fmt.Printf("最终响应长度: %d 字符\n", len(resp))
			fmt.Printf("执行步骤数: %d\n", len(detail))

			// 显示详细的执行过程
			fmt.Println("\n执行详情:")
			for j, step := range detail {
				fmt.Printf("  步骤%d: %s\n", j+1, truncateString(step, 100))
			}
		}

		fmt.Println(strings.Repeat("-", 50))
	}

	// 测试用例2：复杂多步骤查询（测试迭代限制）
	fmt.Println("\n--- 实验2: 复杂多步骤查询（测试迭代限制）---")
	complexQuery := `
	"1. 首先获取当前时间
	 2. 然后查找用户ID为999的订单信息
	 3. 接着查询相关的支付记录
	 4. 最后分析用户的购买行为模式"
	`

	fmt.Printf("复杂查询: %s\n", truncateString(complexQuery, 80))
	fmt.Println(strings.Repeat("-", 50))

	resp, detail, err := plan_execute_replan.BuildPlanAgent(ctx, complexQuery)

	if err != nil {
		fmt.Printf("❌ 执行错误: %v\n", err)
	} else {
		fmt.Printf("✅ 执行成功\n")
		fmt.Printf("最终响应长度: %d 字符\n", len(resp))
		fmt.Printf("执行步骤数: %d\n", len(detail))

		fmt.Println("\n执行详情:")
		for j, step := range detail {
			fmt.Printf("  步骤%d: %s\n", j+1, truncateString(step, 100))
		}
	}

	fmt.Println("\n=== 实验总结 ===")
	fmt.Println("✓ 故意失败工具已成功集成")
	fmt.Println("✓ MaxIterations已设置为2")
	fmt.Println("✓ 可以观察Agent的错误处理和重试行为")
	fmt.Println("✓ 适合研究LoopAgent和SequentialAgent的边界")
}

// 截断字符串用于显示
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
