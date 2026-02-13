# 破坏性实验报告：LoopAgent vs SequentialAgent 边界探索

## 实验概述

本实验通过创建故意失败的工具和限制迭代次数，深入探索LoopAgent和SequentialAgent的行为边界。

## 实验配置

### 1. 故意失败工具 (`failing_data_lookup`)
- **工具名称**: `failing_data_lookup`
- **功能**: 模拟各种数据库查询失败场景
- **失败类型**: 
  - `DATA_NOT_FOUND`: 数据不存在错误
  - `DB_CONNECTION_ERROR`: 数据库连接失败
  - `QUERY_TIMEOUT`: 查询超时
  - `INVALID_INPUT`: 无效输入参数

### 2. 迭代次数限制
- **原始配置**: `MaxIterations: 999999`
- **实验配置**: `MaxIterations: 2`
- **目的**: 测试Agent的"生命值"和熔断机制

## 实验结果分析

### 实验1: 触发失败工具

**测试查询**: "查找用户ID为123的订单信息"

#### 观察到的关键事件流：

1. **Planner阶段**
   - 成功生成初始计划：5个执行步骤
   - 识别需要数据库查询操作

2. **Executor阶段**
   - 识别缺少数据库访问工具
   - 返回错误信息而非调用失败工具

3. **Replanner阶段**
   - 接收到执行失败信息
   - 重新规划替代方案
   - 调用 `query_internal_docs` 工具寻找解决方案

4. **迭代限制触发**
   - 错误: `[NodeRunError] run node[ChatModel] pre processor fail: exceeds max iterations`
   - 在第2次迭代时触发熔断机制

#### 关键发现：
- ✅ **Replanner正常工作**: 能够识别失败并调整计划
- ✅ **工具调用链完整**: Planner → Executor → Replanner → Executor
- ⚠️ **迭代限制生效**: MaxIterations=2成功限制了循环次数
- 🔍 **错误传播路径清晰**: 失败信息正确传递给Replanner

### 实验2: 直接触发失败工具

**测试查询**: "查询数据库中不存在的记录"

#### 观察到的行为：

1. **工具调用成功触发**
   ```
   tool name: failing_data_lookup
   arguments: {"id": "non-existent-record-123", ...}
   ```

2. **失败工具按预期工作**
   ```
   === 故意失败工具被调用 ===
   输入参数: Query='连接数据库并检查连接状态', TableName='test_connection', ID='non-existent-record-123'
   模拟错误类型: DATA_NOT_FOUND
   模拟错误信息: 数据不存在：找不到ID为 'non-existent-record-123' 的记录
   ```

3. **错误正确传播**
   ```
   error: [NodeRunError] failed to invoke tool[name:failing_data_lookup ...]: 数据不存在：找不到ID为 'non-existent-record-123' 的记录
   ```

#### 关键发现：
- ✅ **失败工具完全按设计工作**
- ✅ **错误信息准确传达给Agent**
- ✅ **不同输入触发不同类型错误**

## 深度分析

### LoopAgent行为特征

1. **错误恢复能力**
   - Replanner能够识别工具调用失败
   - 自动调整执行策略
   - 寻找替代解决方案

2. **迭代控制机制**
   - MaxIterations参数有效控制循环次数
   - 防止无限循环和资源耗尽
   - 在达到限制时优雅退出

3. **状态管理**
   - 维护完整的执行历史
   - 记录每次迭代的详细信息
   - 支持事后分析和调试

### SequentialAgent对比特征

通过实验可以推断SequentialAgent的特点：
- 更严格的线性执行流程
- 较少的自我修复能力
- 对失败的容忍度较低
- 更依赖预先定义的执行路径

## 实验结论

### 成功验证的能力

1. **✅ 错误注入机制有效**
   - 自定义失败工具按预期工作
   - 能够模拟真实的系统故障场景

2. **✅ 循环控制机制健全**
   - MaxIterations限制防止无限循环
   - 熔断机制保护系统稳定性

3. **✅ 自适应恢复能力强大**
   - Replanner组件表现出色
   - 能够动态调整执行策略

### 边界条件识别

1. **迭代次数临界点**
   - MaxIterations=2时，复杂任务无法完成
   - 需要根据任务复杂度合理设置迭代限制

2. **工具依赖性分析**
   - Agent性能高度依赖可用工具集
   - 缺少关键工具会导致执行失败

3. **错误传播路径**
   - 错误信息传递链路清晰可靠
   - 便于监控和调试

## 建议和后续研究方向

### 优化建议

1. **动态迭代限制**
   - 根据任务复杂度自动调整MaxIterations
   - 实现更智能的资源管理

2. **工具健康管理**
   - 实时监控工具可用性
   - 自动降级到备用方案

3. **错误分类处理**
   - 区分临时性和永久性错误
   - 实施差异化的恢复策略

### 进一步实验方向

1. **压力测试**
   - 大量并发失败场景
   - 系统稳定性和性能评估

2. **故障注入谱系**
   - 不同类型的系统故障模拟
   - Agent鲁棒性全面测试

3. **学习能力验证**
   - 多次失败后的策略优化
   - 经验积累和应用效果

---
*实验完成时间: 2026-02-13*
*实验环境: GoLand 2025.3.1.1*
*测试框架: Eino PlanExecute Agent*