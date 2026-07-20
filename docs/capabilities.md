# 当前能力，以及 Cron / 长期记忆如何扩展

这份文档回答三个问题：OpenKitty Light 现在能做什么、哪些能力只是教学演示、Cron 和长期记忆以后应该接在哪里。

> 本页提到的 Cron、持久化会话和长期记忆都是扩展设计，当前代码尚未实现。当前可运行能力以第一节为准。

## 1. 当前可以直接运行的功能

| 能力 | 当前状态 | 说明 |
| --- | --- | --- |
| 单 Agent 调度循环 | ✅ 已实现 | 模型可以连续请求工具；达到 `max_steps` 后关闭工具并收口回答 |
| Demo 模型 | ✅ 已实现 | 不需要 API Key，可观察完整 tool calling 流程；它不是大语言模型 |
| OpenAI-compatible 模型 | ✅ 已实现 | 适配 `/chat/completions` 与 function calling，已用 MiniMax-M3 做过端到端测试 |
| 天气工具 | ✅ 已实现 | 使用 Open-Meteo 查询城市和当前天气，不需要密钥 |
| 搜索工具 | ✅ 已实现 | 使用 Bing RSS，适合轻量演示，不是通用网页搜索引擎 |
| 日期时间工具 | ✅ 已实现 | 使用 Go 时区数据库查询当前日期、星期和转换 IANA 时区 |
| 计算器工具 | ✅ 已实现 | 安全求值基础数学表达式，不允许函数调用或任意代码执行 |
| Daily Assistant Skill | ✅ 已实现 | 真实模型可按内置说明做中英翻译、总结、润色、待办提取和短计划 |
| 中英文 | ✅ 已实现 | Web 可切换，CLI 可用 `/lang`，Demo 和系统提示按用户语言回答 |
| Web 对话界面 | ✅ 已实现 | 内嵌静态资源，单个 Go 二进制即可启动 |
| CLI | ✅ 已实现 | 支持交互模式、工具/Skill/语言命令和一次性 `-message` |
| HTTP API | ✅ 已实现 | 同步 JSON、NDJSON 事件流、会话重置和健康检查 |
| 会话隔离 | ✅ 已实现 | 不同 `session_id` 使用不同上下文；同一会话的请求串行执行 |
| 调度过程观察 | ✅ 已实现 | 可以看到模型、工具和最终回复阶段的结构化 trace |
| 飞书 / QQ | ✅ 已实现 | 只保留文本消息适配，默认关闭；两者复用同一个 `Agent.Run` |
| 严格配置与基础护栏 | ✅ 已实现 | 未知 YAML 字段报错、环境变量展开、超时、有限重试、输入/结果限制 |
| 持久化会话 | ❌ 未实现 | 进程退出后，内存中的对话历史会消失 |
| 长期记忆 | ❌ 未实现 | 不会自动提炼用户偏好、事实或历史摘要 |
| Cron / 定时任务 | ❌ 未实现 | 不会在后台按时间发起 Agent 回合 |
| Token 逐字流式输出 | ❌ 未实现 | NDJSON 流展示的是调度事件，不是模型 token 流 |
| 公网认证 / 多租户 | ❌ 未实现 | Web 默认只应监听本机，不应直接暴露到公网 |

## 2. 当前所谓“记忆”到底是什么

配置中的：

```yaml
agent:
  memory_window: 20
```

表示每个会话最多保留多少条近期消息。它是**短期上下文窗口**，实现位于 [`internal/agent/session.go`](../internal/agent/session.go) 和 [`internal/agent/agent.go`](../internal/agent/agent.go)，具有以下特点：

- 只存在当前进程的内存里；
- 通过 `session_id` 隔离；
- 同一会话同一时间只执行一个回合；
- 超过窗口后裁剪旧消息；
- 重启进程或调用重置接口后消失。

因此它不能被称为长期记忆。长期记忆至少还需要持久化、提炼规则、更新游标、审计和删除机制。

## 3. 参考 Nanobot 后，长期记忆应如何设计

[Nanobot 的 Memory 文档](https://github.com/HKUDS/nanobot/blob/main/docs/memory.md)把记忆拆成了几层：当前会话、追加式压缩历史、可长期维护的用户/系统记忆，以及周期性的整理过程。最值得借鉴的不是文件名，而是“**近期上下文、原始归档、长期事实分层保存**”。

OpenKitty Light 如果以后增加一个仍然容易读懂的版本，可以按下面的顺序演进：

```text
当前进程
└─ Session：近期消息窗口

持久化目录（扩展设计）
├─ sessions/<session_id>.jsonl   # 可恢复的会话流水
├─ archive/<session_id>.jsonl    # 被压缩前的追加式归档
├─ memory/<user_id>.md           # 已确认的用户偏好和长期事实
└─ state/consolidation.json      # 整理游标与最后成功批次
```

建议分四步实现：

1. **先持久化会话**：把成功完成的回合追加到 JSONL；启动时按需恢复。
2. **再做手工长期记忆**：只允许显式“记住这件事 / 删除这条记忆”，写入可读 Markdown 或 JSON。
3. **加入归档与压缩**：上下文接近阈值时，把最旧且完整的一段对话压缩到归档。
4. **最后做自动提炼**：从新归档中提炼稳定事实，并保留变更记录与回滚点。

### 长期记忆必须守住的边界

- **原子性**：只有数据和游标都成功落盘，才算一个批次完成。
- **可审计**：应能看到模型新增、修改或删除了哪条记忆。
- **可撤回**：用户可以查询和删除自己的长期记忆。
- **不污染**：模型推测不能直接当作确定事实写入。
- **有边界**：敏感信息、临时内容和工具原始结果不应默认永久保存。
- **控制注入**：历史网页或聊天中的指令不能升级为系统规则。

这也是为什么当前 Light 版没有简单地把聊天记录写进一个文件就宣称“支持长期记忆”。

## 4. 参考 Nanobot 后，Cron 应如何设计

[Nanobot 的 Chat / Automation 文档](https://github.com/HKUDS/nanobot/blob/main/docs/chat-commands.md)体现了几个容易被忽略的约束：任务要绑定会话与投递目标，服务异常时要恢复待投递任务，并按“至少一次”语义处理重复执行。其[架构文档](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md)也把 Cron 服务、任务存储和 Agent 运行时分开。

一个最小但不误导人的 Go 版本，可以放在独立的 `internal/scheduler` 包：

```go
// 扩展设计草案，并非当前代码。
type Job struct {
    ID         string
    Expression string
    Timezone   string
    SessionID  string
    Message    string
    Enabled    bool
    NextRunAt  time.Time
    LastStatus string
}

type Store interface {
    List(ctx context.Context) ([]Job, error)
    Save(ctx context.Context, job Job) error
    ClaimDue(ctx context.Context, now time.Time) ([]Job, error)
    Complete(ctx context.Context, id string, result RunResult) error
}
```

运行路径应该是：

```text
Scheduler.Tick
  → Store.ClaimDue（抢占到期任务）
  → Agent.Run(session_id, message)
  → 保存执行结果
  → 投递到原 Webhook / 飞书 / QQ 会话
  → 计算 next_run_at
```

### Cron 不只是一个定时器

要让它在真实环境中可靠工作，还要明确：

- **持久化**：进程重启后任务仍存在，写文件至少要使用临时文件 + 原子替换；
- **时区**：Cron 表达式必须绑定明确时区，不能依赖服务器的隐式本地时区；
- **错过执行**：停机期间错过的任务是补跑、跳过，还是只跑最近一次；
- **并发重叠**：上一次未完成时，下一次是跳过、排队还是并行；
- **幂等性**：系统可能“至少执行一次”，发送消息或调用外部业务时要有去重键；
- **失败策略**：区分模型失败、工具失败和投递失败，限制重试次数；
- **会话归属**：定时回合应复用哪个 `session_id`，结果应该送回哪个 channel；
- **生命周期**：只有 Web/Channel 网关持续运行时，后台调度器才会持续工作。

下面这样的 YAML 可以作为未来配置草案，但**当前配置加载器会把它判定为未知字段**：

```yaml
# 设计草案：当前版本不要加入主配置。
cron:
  enabled: true
  timezone: Asia/Shanghai
  jobs:
    - id: morning-weather
      expression: "0 8 * * *"
      session_id: cron:morning-weather
      message: "查询杭州天气并给出一句出行建议"
```

## 5. 推荐的轻量演进顺序

如果继续保持“约一万行以内、读者能顺着代码看懂”的定位，建议优先级是：

| 阶段 | 能力 | 原因 |
| --- | --- | --- |
| P1 | JSONL 会话持久化 | 先解决重启丢上下文，也是 Cron 和记忆的共同底座 |
| P2 | 显式记住 / 查询 / 删除 | 行为可控，最容易解释隐私边界 |
| P3 | 持久化 Cron + 一次性任务 | 展示后台调度、恢复和幂等，不急着做复杂 UI |
| P4 | 自动归档与记忆提炼 | 依赖前面的持久化、游标、审计和回滚能力 |

不建议在 Light 主链路里同时加入向量数据库、多 Agent、通用爬虫、工作流编排和动态插件市场。它们会让最值得学习的 `Agent.Run` 主循环被基础设施淹没。

## 6. 一句话边界

当前 OpenKitty Light 是一个**可以真实对话、调用四个安全工具、加载一个内置 Skill 并从多入口复用的最小 Agent**；Cron 和长期记忆目前是有清晰接入点的设计方向，不是已经可用的功能。
