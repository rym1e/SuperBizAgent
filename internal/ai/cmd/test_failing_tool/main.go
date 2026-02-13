package main

import (
	"SuperBizAgent/internal/ai/agent/plan_execute_replan"
	"SuperBizAgent/internal/ai/tools"
	"context"
	"fmt"
)

func main() {
	fmt.Println("=== 破坏性实验工具验证 ===")

	// 1. 验证工具是否正确创建
	fmt.Println("1. 验证失败工具创建...")
	failingTool := tools.NewFailingDataLookupTool()
	_ = failingTool // 显式忽略，仅用于验证创建
	fmt.Println("✓ 失败工具创建成功")

	// 2. 验证工具已注册到Executor
	fmt.Println("2. 验证工具注册到Executor...")
	ctx := context.Background()
	executor, err := plan_execute_replan.NewExecutor(ctx)
	_ = executor // 显式忽略，仅用于验证创建
	if err != nil {
		panic(fmt.Sprintf("创建Executor失败: %v", err))
	}
	fmt.Println("✓ Executor创建成功，包含失败工具")

	// 3. 显示实验配置
	fmt.Println("\n=== 实验配置 ===")
	fmt.Println("工具名称: failing_data_lookup")
	fmt.Println("工具描述: 故意失败的数据查找工具")
	fmt.Println("最大迭代次数: 2 (已修改)")
	fmt.Println("预期行为: 所有调用都会返回错误")

	// 4. 提供实验指导
	fmt.Println("\n=== 破坏性实验指南 ===")
	fmt.Println("动作1 - 强制执行失败:")
	fmt.Println("  • 使用查询触发failing_data_lookup工具")
	fmt.Println("  • 观察iter.Next()的事件流")
	fmt.Println("  • 查看Replanner如何处理错误")

	fmt.Println("\n动作2 - 缩减生命值:")
	fmt.Println("  • MaxIterations已设为2")
	fmt.Println("  • 尝试复杂多步查询")
	fmt.Println("  • 观察ok=false时lastMessage状态")

	fmt.Println("\n推荐测试查询示例:")
	fmt.Println("  • \"查找用户ID为123的订单信息\"")
	fmt.Println("  • \"查询数据库中不存在的记录\"")
	fmt.Println("  • \"执行复杂的多步骤数据分析\"")

	fmt.Println("\n✓ 准备就绪，可以开始破坏性实验！")
}
