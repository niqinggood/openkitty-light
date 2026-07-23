# 当前能力，以及 Cron / 长期记忆如何扩展

这份文档回答三个问题：OpenKitty Light 现在能做什么、哪些能力只是教学演示、Cron 和长期记忆以后应该接在哪里。

> 本地 JSONL 会话恢复已经实现；Cron、自动归档和长期记忆仍是扩展设计。当前可运行能力以第一节为准。

## 1. 当前可以直接运行的功能

| 能力 | 当前状态 | 说明 |
| --- | --- | --- |
| 单 Agent 调度循环 | ✅ 已实现 | 模型可以连续请求工具；达到 `max_steps` 后关闭工具并收口回答 |
| Demo 模型 | ✅ 已实现 | 不需要 API Key，可观察完整 tool calling，并可体验确定性的教学型投资配置示例；它不是大语言模型 |
| OpenAI-compatible 模型 | ✅ 已实现 | 适配 `/chat/completions` 与 function calling，已用 MiniMax-M3 做过端到端测试 |
| 天气工具 | ✅ 已实现 | 使用 Open-Meteo 查询城市和当前天气，不需要密钥 |
| 搜索工具 | ✅ 已实现 | 使用 Bing RSS，适合轻量演示，不是通用网页搜索引擎 |
| 日期时间工具 | ✅ 已实现 | 使用 Go 时区数据库查询当前日期、星期和转换 IANA 时区 |
| 计算器工具 | ✅ 已实现 | 安全求值基础数学表达式，不允许函数调用或任意代码执行 |
| Daily Assistant Skill | ✅ 已实现 | 真实模型可按内置说明做中英翻译、总结、润色、待办提取和短计划 |
| Investment Advisor Skill | ✅ 已实现 | Demo 可运行画像与配置示例；真实模型按期限、流动性和亏损承受能力给出教学型分散方案，不交易、不承诺收益 |
| 文本型 Skill 安装 | ✅ 已实现 | Web 可搜索腾讯 SkillHub / ClawHub，只导入 `SKILL.md` 并热加载，不执行第三方代码 |
| 中英文 | ✅ 已实现 | Web 可切换，CLI 可用 `/lang`，Demo 和系统提示按用户语言回答 |
| Web 对话界面 | ✅ 已实现 | 内嵌静态资源，单个 Go 二进制即可启动 |
| CLI | ✅ 已实现 | 支持交互模式、工具/Skill/语言命令和一次性 `-message` |
| HTTP API | ✅ 已实现 | 同步 JSON、NDJSON 事件流、可见历史、会话重置和健康检查 |
| 会话隔离 | ✅ 已实现 | 不同 `session_id` 使用不同上下文；同一会话的请求串行执行 |
| 调度过程观察 | ✅ 已实现 | 可以看到模型、工具和最终回复阶段的结构化 trace |
| 飞书 / QQ | ✅ 已实现 | 只保留文本消息适配，默认关闭；两者复用同一个 `Agent.Run` |
| 严格配置与基础护栏 | ✅ 已实现 | 未知 YAML 字段报错、环境变量展开、超时、有限重试、输入/结果限制 |
| 持久化会话 | ✅ 已实现 | 成功回合追加为脱敏 JSONL；刷新或进程重启后按需恢复最近窗口 |
| 长期记忆 | ❌ 未实现 | 不会自动提炼用户偏好、事实或历史摘要 |
| Cron / 定时任务 | ❌ 未实现 | 不会在后台按时间发起 Agent 回合 |
| Token 逐字流式输出 | ❌ 未实现 | NDJSON 流展示的是调度事件，不是模型 token 流 |
| 公网认证 / 多租户 | ❌ 未实现 | Web 默认只应监听本机，不应直接暴露到公网 |

## 2. 当前所谓“记忆”到底是什么

配置中的：

```yaml
agent:
  memory_window: 20
  session_dir: ".openkitty-light/sessions"
```

表示每个会话最多保留多少条近期消息。它是**短期上下文窗口**，实现位于 [`internal/agent/session.go`](../internal/agent/session.go) 和 [`internal/agent/agent.go`](../internal/agent/agent.go)，具有以下特点：

- 热数据存在内存，成功完成的回合默认追加到本机 JSONL；
- 通过 `session_id` 隔离；
- 同一会话同一时间只执行一个回合；
- 超过窗口后裁剪旧消息；
- 重启后按需恢复最近窗口；调用重置接口会同时删除内存和文件记录；
- 文件名使用 `session_id` 的 SHA-256 摘要，写盘前遮盖常见 API Key、Token、密码和私钥；
- 中断写入产生的残缺尾行会被修复，已完整换行但损坏的记录则明确报错。

因此它仍不能被称为长期记忆：它只恢复原始近期消息，不会提炼或检索用户事实。长期记忆还需要提炼规则、更新游标、审计和细粒度删除机制。

## 3. 长期记忆应如何设计

成熟的长期记忆通常需要把当前会话、追加式归档、可维护的长期事实和周期整理分开，避免把所有内容混进一个不断增长的文件。

OpenKitty Light 如果以后增加一个仍然容易读懂的版本，可以按下面的顺序演进：

```text
当前已实现
├─ 内存 Session：近期消息窗口
└─ .openkitty-light/sessions/
   └─ session-<sha256>.jsonl     # 脱敏、可恢复的成功回合

未来长期记忆层（扩展设计）
├─ archive/<session_hash>.jsonl  # 被压缩前的追加式归档
├─ memory/<user_id>.md           # 已确认的用户偏好和长期事实
└─ state/consolidation.json      # 整理游标与最后成功批次
```

后续建议分三步实现：

1. **先做手工长期记忆**：只允许显式“记住这件事 / 删除这条记忆”，写入可读 Markdown 或 JSON。
2. **加入归档与压缩**：上下文接近阈值时，把最旧且完整的一段对话压缩到归档。
3. **最后做自动提炼**：从新归档中提炼稳定事实，并保留变更记录与回滚点。

### 长期记忆必须守住的边界

- **原子性**：只有数据和游标都成功落盘，才算一个批次完成。
- **可审计**：应能看到模型新增、修改或删除了哪条记忆。
- **可撤回**：用户可以查询和删除自己的长期记忆。
- **不污染**：模型推测不能直接当作确定事实写入。
- **有边界**：敏感信息、临时内容和工具原始结果不应默认永久保存。
- **控制注入**：历史网页或聊天中的指令不能升级为系统规则。

当前 Light 版把 JSONL 明确定义为“会话恢复”而不是“长期记忆”：它有提交边界、脱敏、损坏检测和删除路径，但不会把模型推测自动升级成用户事实。

## 4. Cron 应如何设计

可靠的定时任务需要绑定会话与投递目标，在服务异常后恢复待执行任务，并按“至少一次”语义处理可能出现的重复执行。Cron 服务、任务存储和 Agent 运行时也应保持分离。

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
| P1（已完成） | JSONL 会话持久化 | 已解决单机重启恢复，并提供 Cron 和记忆的共同底座 |
| P2 | 显式记住 / 查询 / 删除 | 行为可控，最容易解释隐私边界 |
| P3 | 持久化 Cron + 一次性任务 | 展示后台调度、恢复和幂等，不急着做复杂 UI |
| P4 | 自动归档与记忆提炼 | 依赖前面的持久化、游标、审计和回滚能力 |

不建议在 Light 主链路里同时加入向量数据库、多 Agent、通用爬虫、工作流编排和**可执行**插件市场。当前 Skill 商店刻意限定为文本提示模块；如果进一步自动运行第三方脚本，就必须增加权限、沙箱、签名、依赖隔离与审计体系。

## 6. 一句话边界

当前 OpenKitty Light 是一个**可以真实对话、调用四个安全工具、加载内置或用户选择的文本型 Skill、恢复本机会话并从多入口复用的最小 Agent**；Cron 和长期记忆目前是有清晰接入点的设计方向，不是已经可用的功能。
