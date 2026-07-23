# 代码解读：一次回答是怎样运行起来的

OpenKitty Light 最重要的设计是：入口、模型和工具都可以替换，但调度主链路始终只有一个 `Agent.Run`。

```text
配置 → 组装依赖 → 接收消息 → Agent 循环 → 模型决定 → 工具执行 → 模型总结 → 返回入口
```

本文按程序真正执行的顺序阅读代码。第一次看项目时，不必先读飞书、QQ 或网页样式。

## 1. 目录各自负责什么

```text
cmd/openkitty-light/
└─ main.go                 启动、组装和 CLI

internal/
├─ config/                 YAML 默认值、加载、校验
├─ agent/
│  ├─ types.go             Model / Tool / Message 等最小接口
│  ├─ agent.go             唯一的模型—工具调度循环
│  ├─ registry.go          工具注册、查找、参数入口
│  ├─ session.go           内存锁、脱敏 JSONL 恢复与消息裁剪
│  └─ secrets.go           会话写盘前的常见密钥遮盖
├─ provider/
│  ├─ demo.go              无密钥教学模型
│  └─ compatible.go        OpenAI-compatible HTTP 适配器
├─ modelsettings/          Web 模型校验、持久化与热切换
├─ skillsettings/          SkillHub / ClawHub 搜索、文本校验、持久化与热加载
├─ tools/
│  ├─ weather.go           Open-Meteo 天气查询
│  ├─ search.go            Bing RSS 轻量搜索
│  ├─ datetime.go          日期、星期与时区转换
│  └─ calculator.go        安全数学表达式求值
├─ server/                 Web 静态资源与 HTTP API
└─ channel/                飞书、QQ 文本消息适配

skills/
├─ embed.go                内置 Skill 加载与提示词组合
├─ daily-assistant/        日常文本处理与规划 Skill
└─ investment-advisor/     教学型投资画像、配置与安全边界
```

依赖方向保持单向：入口依赖 Agent，Agent 只依赖接口，Provider 和 Tool 实现这些接口。Agent 不知道消息来自浏览器还是 QQ，也不知道背后使用 MiniMax 还是 Demo 模型。

## 2. 第一步：`main` 组装所有部件

入口是 [`cmd/openkitty-light/main.go`](../cmd/openkitty-light/main.go)。`main()` 依次完成：

1. 读取 `-config`、`-mode`、`-addr` 和 `-message` 参数；
2. 加载并严格校验主 YAML 与可选的 Web 模型设置覆盖；
3. 根据 `agent.demo` 选择 Demo 模型或真实 HTTP Provider；
4. 加载配置中启用的内置 Skill，以及本机已安装的文本型 Skill；
5. 只注册配置中启用的四个安全工具；
6. 创建 Tool Registry、Session Store 和 Agent；
7. 创建 Web 模型设置与 Skill 设置 Controller，使模型和文本能力可以安全热切换；
8. 根据模式启动单次 CLI、交互 CLI 或 Web；
9. 启动配置中启用的飞书 / QQ channel；
10. 监听退出信号并做 Web 服务的优雅关闭。

这是一种显式的依赖注入：没有全局容器，已安装 Skill 的本机目录也在入口中明确组装。对教学项目而言，在一个文件里看到“模型、工具、Agent、入口怎样接起来”比抽象更多工厂更直观。

三种主要启动路径最终都使用同一个对象：

```text
-message "问题"  ─┐
-mode cli          ├─→ agent.Agent.Run(...)
-mode web          ┘
```

## 3. 第二步：配置先给默认值，再严格覆盖

配置逻辑在 [`internal/config/config.go`](../internal/config/config.go)：

```text
Default()
  → 读取主 YAML
  → 展开 ${ENV_NAME}
  → 合并 Web 模型设置覆盖
  → KnownFields(true) 严格解码
  → Validate()
```

几个值得借鉴的细节：

- YAML 未填写的字段保留安全默认值；
- 拼错字段会直接失败，而不是静默忽略；
- API Key 可以来自环境变量；
- 模型超时、重试次数、Agent 步数和消息窗口都有范围校验；
- 工具只接受四个内置名称、Skill 只接受 `daily-assistant` 与 `investment-advisor`，channel 只接受 `feishu`、`qq`；
- 非 Demo 模式必须提供模型地址、名称和密钥。

Web 页面不会任意重写主 YAML。它通过 [`internal/modelsettings/controller.go`](../internal/modelsettings/controller.go)先测试候选模型，再把模型字段写入 Git 忽略的 `openkitty-light-settings.local.yaml`，随后调用 `Agent.SetModel` 热切换并清空旧内存与本地 JSONL 会话。完整流程见 [Web 模型配置](web-model-settings.md)。

因此配置错误会在启动阶段暴露，而不是等到第一次对话时才出现难以理解的错误。

### Skill 怎样进入上下文

[`skills/embed.go`](../skills/embed.go)用 `go:embed` 打包 `daily-assistant/SKILL.md` 与 `investment-advisor/SKILL.md`。启动时只加载 YAML 白名单里的名称，校验 frontmatter，并把 Skill 正文追加到基础 system prompt。Skill 本身不会执行函数；它提供工作方法，Tool 才拥有受 Registry 控制的执行入口。

[`internal/skillsettings/controller.go`](../internal/skillsettings/controller.go)还会读取 `.openkitty-light/skills/`，并为 Web 提供腾讯 SkillHub / ClawHub 搜索与安装。远程包只取 `SKILL.md`，frontmatter 和路径通过校验后以不可信文本加入提示词；任何脚本、二进制、依赖声明都不会被执行。热加载会清空旧会话，避免同一段历史中途改变 system prompt。

## 4. 第三步：先看四个核心数据契约

[`internal/agent/types.go`](../internal/agent/types.go)定义了 Provider 和 Agent 之间的中立协议。核心概念只有四类：

```go
type Model interface {
    Chat(ctx context.Context, messages []Message, tools []ToolSpec) (ModelReply, error)
}

type Tool interface {
    Spec() ToolSpec
    Run(ctx context.Context, arguments map[string]any) (string, error)
}
```

- `Message`：system、user、assistant、tool 等角色消息；
- `ToolCall`：模型给出的工具名称、调用 ID 和 JSON 参数；
- `ModelReply`：一次模型请求返回的文本和零到多个工具请求；
- `TraceEvent`：供 CLI / Web 观察运行阶段，不参与模型推理。

`Agent` 不直接依赖某家模型 SDK。只要新的 Provider 能把自己的请求/响应转换成这些结构，就可以替换现有模型。

## 5. 第四步：进入唯一的 Agent 主循环

核心代码在 [`internal/agent/agent.go`](../internal/agent/agent.go)。假设用户输入：

```text
杭州今天天气怎么样？
```

一次完整回合如下：

```mermaid
sequenceDiagram
    autonumber
    participant E as Web / CLI / Channel
    participant A as Agent.Run
    participant S as Session
    participant M as Model
    participant R as Registry
    participant T as weather

    E->>A: session_id + 用户消息
    A->>S: 获取并锁定会话
    S-->>A: 近期历史
    A->>M: system + history + user + tool schemas
    M-->>A: tool_call(weather, {location: 杭州})
    A->>R: Run(name, arguments)
    R->>T: 执行只读 HTTP 查询
    T-->>A: JSON 天气结果
    A->>M: 原 tool_call + tool result
    M-->>A: 最终自然语言答案
    A->>S: 脱敏追加 JSONL，并裁剪内存历史
    A-->>E: reply + trace
```

### 5.1 获取并锁住当前会话

`Run` 先检查输入、模型和 `session_id`，再从 Session Store 取得会话；首次访问某个 ID 时会按需读取本地 JSONL。会话锁会覆盖完整的一轮执行：

- 相同 `session_id` 的两个请求不会交叉污染消息顺序；
- 不同 `session_id` 仍然可以并行运行；
- 锁的代价是同一会话中的慢工具会阻塞后续消息。

### 5.2 第一次请求模型

Agent 组合 system prompt、近期历史和本轮 user 消息，再附上工具 JSON Schema 调用 `Model.Chat`。

模型只拥有“提出工具请求”的权力。它不能直接执行 Go 函数、HTTP 请求或系统命令。

### 5.3 分辨回答还是工具请求

模型返回后有两条分支：

- 没有 `tool_calls`：文本就是最终答案，裁剪并保存历史后返回；
- 存在 `tool_calls`：先把 assistant 消息放入工作历史，再逐个交给 Registry。

### 5.4 执行工具并回填结果

Registry 校验工具名和参数入口后调用真实 `Tool.Run`。工具结果会作为 `role=tool` 的消息回填，并带回原始 `tool_call_id`。

这一步很关键：工具不会直接面向用户生成最终答案。模型需要看到结构化结果，再把它解释成人类可读的回答。

如果工具执行失败，Agent 会把错误转换成结构化 tool result 交回模型，而不是让整个进程崩溃。模型因此可以解释失败，或在剩余步数内换一种办法。

### 5.5 循环与强制收口

只要模型继续请求工具，循环就会继续，但最多执行 `max_steps` 轮。达到上限后，Agent 会：

1. 停止再向模型暴露工具；
2. 增加一条要求基于现有信息作答的 system 消息；
3. 再请求一次模型生成最终答案。

这样可以避免错误模型或错误提示词造成无限工具循环。

## 6. Session：短期上下文，不是长期记忆

[`internal/agent/session.go`](../internal/agent/session.go)保存一个内存 map，每个 `session_id` 对应一段消息和一把锁。默认还会把成功完成的整轮对话追加到 `.openkitty-light/sessions`；文件名是 ID 的 SHA-256 摘要，原始 ID 不进入路径。

保存答案前，`trimHistory` 会限制消息数量，并避免裁剪后以孤立的 `tool` 结果开头。因为没有对应的 assistant tool call，这种历史在部分模型 API 中是不合法的。

当前 Session 有意保持简单：

- 写盘前遮盖常见密钥，失败回合不提交；
- 重启后按需恢复最近 `memory_window` 条消息，残缺尾行会被修复；
- `/api/reset` 或 CLI `/new` 会删除内存与文件中的当前会话；
- 它是单机文件实现，不支持跨实例并发共享；
- `memory_window` 只表示近期消息数量，不会提炼用户偏好。

数据库会话与长期记忆的扩展位置见[当前能力，以及 Cron / 长期记忆如何扩展](capabilities.md)。

## 7. Registry：模型意图与真实执行之间的门

[`internal/agent/registry.go`](../internal/agent/registry.go)负责：

- 注册唯一工具名；
- 以稳定排序向模型提供工具 Schema；
- 按精确名称查找工具；
- 拒绝非 JSON object 参数；
- 对大小写或标点近似的名称给出建议，但不会擅自执行错误工具。

这一层是权限边界。以后增加写文件、发消息或操作业务系统等高风险工具时，权限、审批、审计和幂等检查都应放在模型与执行器之间，而不能只靠 system prompt 约束。

## 8. Provider：把中立协议翻译成模型 HTTP 请求

真实模型适配在 [`internal/provider/compatible.go`](../internal/provider/compatible.go)，主要工作是：

1. 把 `Message` 与 `ToolSpec` 转成 `/chat/completions` 请求；
2. 使用 Bearer Token 调用模型服务；
3. 把响应里的文本和 tool calls 转回 `ModelReply`；
4. 对网络错误、408、429 和部分 5xx 做有限重试；
5. 限制响应体大小，并遵守请求上下文和超时；
6. 过滤模型回答开头完整的 `<think>...</think>` 思考块。

Provider 不执行工具。即使模型返回了 `weather`，它也只是将调用请求交回 Agent。

[`internal/provider/demo.go`](../internal/provider/demo.go)实现同一个 `Model` 接口。它通过关键词确定性地产生 tool call，方便在没有密钥时学习协议和测试主循环；不要用它评价真实模型的理解能力。

## 9. 四个 Tool：统一接口，不同实现方式

[`internal/tools/weather.go`](../internal/tools/weather.go)先做城市地理编码，再请求当前天气；[`internal/tools/search.go`](../internal/tools/search.go)请求 Bing RSS；`datetime` 使用 Go 时区数据库；`calculator` 只解释允许的数学 AST 节点。

每个工具都只需要提供：

- `Spec()`：名称、用途和参数 JSON Schema，供模型决定如何调用；
- `Run()`：验证业务参数、访问外部服务并返回字符串结果。

四个工具都没有外部写入能力。两个 HTTP 工具设置独立超时，两个本地工具不执行 Shell 或任意 Go 代码。`search` 是教学用轻量资料查询，不包含网页抓取、浏览器执行或付费搜索路由。

## 10. 五种入口为什么不会复制调度逻辑

所有入口都只负责“协议适配”，不重新实现 Agent 循环。

| 入口 | 适配职责 | 会话 ID 示例 |
| --- | --- | --- |
| Web | 静态页面、发送消息、展示 trace | 浏览器生成的随机 ID |
| 同步 API | JSON 请求与 `reply + trace` 响应 | 调用方传入或服务端生成 |
| NDJSON API | 把 trace / reply 编码成事件行 | 调用方传入或服务端生成 |
| CLI | 读取终端、打印 trace、处理本地命令 | `cli` / `cli-once` |
| 飞书 / QQ | 验签或连接、去重、文本收发 | `feishu:<chat>` / `qq:<type>:<chat>` |

Web 与 API 在 [`internal/server/server.go`](../internal/server/server.go)，飞书和 QQ 在 [`internal/channel/`](../internal/channel/)。Channel 统一接收一个 `Handler(ctx, sessionID, text)`，`main` 将它连接到 `Agent.Run`。

因此新增一个入口通常只需解决四件事：收到文本、确定稳定会话 ID、调用 Handler、把答案发回去。

## 11. 错误是怎样逐层处理的

```text
启动配置错误        → main 直接退出，避免带病运行
模型暂时性 HTTP 错误 → Provider 有限重试
模型永久错误        → Agent 返回错误，入口转成终端或 HTTP 错误
未知工具 / 坏参数    → Registry 拒绝，结果回填给模型解释
工具外部请求失败     → 结构化 tool result，不中止进程
超过调度步数        → 禁用工具，强制模型收口
客户端取消请求       → context 向模型和工具继续传递取消信号
```

这里没有吞掉所有错误，也没有无限重试。错误归属越清楚，读者越容易决定应该在哪一层补偿。

## 12. Cron 和长期记忆以后接在哪里

它们不应该写进 `Agent.Run` 的循环内部：

```text
Cron Scheduler（未来） ───────┐
Web / CLI / Feishu / QQ ──────┼─→ Agent.Run ─→ Local JSONL Session Store
                              │                       │
                              └───────────────────────┴─→ Archive / Long-term Memory（未来）
```

- Cron 是一个新的**消息发起入口**：到时间后使用固定 `session_id` 调用 Agent，再投递结果；
- 本地持久化 Session 已是 Agent 的提交与恢复底座，未来可抽象为数据库实现；
- 长期记忆整理器读取归档、维护长期事实，再在每轮模型请求前注入有限且相关的记忆；
- 三者都依赖明确的持久化、崩溃恢复、幂等和隐私规则。

详细设计与推荐实现顺序见[当前能力，以及 Cron / 长期记忆如何扩展](capabilities.md)。

## 13. 推荐动手练习

按难度从低到高，可以用这些小改动验证是否真正读懂代码：

1. 修改 system prompt，观察普通对话和工具总结的变化；
2. 给天气工具增加 `temperature_unit` 参数；
3. 新增一个无外部副作用的 `time` 工具，并在 Registry 注册；
4. 写一个实现 `Model` 接口的本地模型适配器；
5. 把当前 JSONL Session Store 抽成接口，再增加 SQLite 或 Redis 实现；
6. 最后尝试一次性定时任务，并为重复投递设计幂等键。

如果能解释清楚“模型为什么不能直接执行工具”“tool result 为什么必须回填”“同一会话为什么要串行”，就已经掌握了这个最小 Agent 的主要运行逻辑。
