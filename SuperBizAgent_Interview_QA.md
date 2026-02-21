# SuperBizAgent Interview Q&A

### Q: 大模型在执行长周期复杂任务时（如 Plan-Execute-Replan 面临 50 种工具），首字延迟（TTFT）剧烈上升，以及模型“选择困难/幻觉”如何解决？（关于工具爆炸与 Logit 遮蔽 / Soft Constraints）

**高级架构师级回答：**

这也是许多开源 Agent 经常踩坑的点。在设计 SuperBizAgent 时，我们专门借鉴了前沿模型架构（如 Manus）处理长上下文的“状态机动作空间约束（State Machine Constraints）”以及 KV-Cache 守恒原则。

**1. KV Cache 致命陷阱（为什么不能物理删除工具？）**
最初直觉上，如果大模型进入“分析代码”阶段，我们想帮它减负，可能会在 API 层的 Tools 列表里直接剔除“部署服务器”、“发邮件”等无关工具。然而大模型的执行是连续拼接的。它依赖前面的 Prompt 和 Observation 计算出来的 KV-Cache。**如果在某一步骤改变了模型最顶端序列化的 Tools 列表（增删工具或调换顺序），之前的 KV-Cache 将瞬间全部失效（Cache Miss）。** 导致单次调用的 TTFT（首字延迟）暴增 10 倍以上，且由于前文引用的工具定义突然消失，模型极易产生幻觉动作。

**2. 我们的解法：状态机软约束 (Soft Constraints / Tool Gating)**
我们选择**保留全量工具，使用统一稳定的前缀（并用 `sort.Slice` 保证哈希稳定），但通过在每次 Replan 发送给 LLM 前，依据上下文观测注入状态约束指令（Tool Gating）**。
在 `plan_execute_replan` 循环中，我们会通过对最新事件 (Event/Observation) 的分析，简单推理出当前机器的 SessionStatus（例如 `SEARCHING`、`ANALYZING` 或 `FIXING`）。

然后，我们通过代码动态向上下文数组最末端追加一条高权重的系统提示（Internal Monologue）：
> “【系统软约束 (Tool Gating)】当前状态下，你应优先考虑使用 [日志分析、指标查询类] 工具，禁止使用 [修改、重启、高危操作类] 工具。”

**3. 效果收益**
以此种 *“系统指导意图 (Logit Masking at prompt level)”* 替代物理强删，既**以 100% 的命中率保住了 KV-Cache 的极快推理速度并大幅降低 Token 计费**，又像戴着“护目镜”一样剥夺了模型乱用工具的视野，让大模型只专注当前局部的最佳子集工具动作选择，整体长循环存活率提升数倍。
