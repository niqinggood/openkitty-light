# Nanobot 功能地图与 OpenKitty Light 取舍

[English](nanobot-feature-map.en.md) | 简体中文

本文根据 HKUDS/Nanobot 当前 `main` 分支公开文档整理，用于回答两个问题：Nanobot 已经覆盖哪些能力，以及哪些能力适合放进仍然可读的 OpenKitty Light。

> Nanobot 的仓库文档跟随开发分支，可能包含尚未进入稳定发行版的功能。版本事实应以其[官方 README](https://github.com/HKUDS/nanobot)和[发布记录](https://github.com/HKUDS/nanobot/releases)为准。

## 1. Nanobot 功能全景

| 领域 | Nanobot 当前能力 | 主要价值 |
| --- | --- | --- |
| Agent 核心 | Message Bus、AgentLoop、AgentRunner、上下文构造、工具循环、进度事件 | 把 Channel 回合与模型/工具循环分层 |
| 模型系统 | OpenAI-compatible、Anthropic、Azure OpenAI、Bedrock、Ollama/vLLM 等，模型预设与 fallback | 在多种云模型、本地模型之间切换与降级 |
| 使用入口 | 单次/交互 CLI、Gateway、WebUI/WebSocket、OpenAI-compatible API、Python SDK | 人、脚本和其他应用复用同一运行时 |
| WebUI | 多会话、搜索/分叉、工具活动、文件 Diff、Workspace、Apps、Skills、Automations、Settings | 把长时间运行 Agent 的状态集中到浏览器管理 |
| Channel | Telegram、Discord、Slack、飞书、微信、QQ、Email、Mattermost、Matrix、WhatsApp、Teams 等 | 让同一 Agent 进入不同聊天平台 |
| 工具 | 文件读写、Patch、Shell、Web search/fetch、MCP、Cron、图片生成、消息、运行时自检、子 Agent | 从文字回答扩展到真实任务执行 |
| Skills / Apps | 内置与 Workspace Skills、CLI App 适配、MCP presets、自定义 MCP | 用说明文件或外部工具扩展专门工作流 |
| 会话与 Workspace | JSONL 会话、工作目录、访问模式、多实例、会话分叉和恢复 | 保持项目和用户上下文隔离 |
| 长期记忆 | 近期 Session、追加式历史、`MEMORY.md`、Dream 周期整理、版本与恢复 | 让稳定事实跨越短期上下文窗口 |
| 自动化 | 一次性/周期/Cron 任务、本地 Trigger、Heartbeat、持久投递与审计 | 无人输入时仍能按时间或事件发起 Agent 回合 |
| 长任务 | Goals、子 Agent、长任务状态、继续执行与取消 | 支持超出单轮对话的工作 |
| 多模态 | 图片输入/生成、语音转写、附件和文档读取 | 处理文本之外的输入与产物 |
| 安全 | Workspace 边界、Shell sandbox、SSRF 防护、Channel allowlist/pairing、Web token | 限制高风险工具和远程入口的权限 |
| 运维 | Docker、systemd、LaunchAgent、后台 Gateway、健康检查、日志与可观测性 | 将个人 Agent 作为长期服务运行 |

Nanobot 的[概念文档](https://github.com/HKUDS/nanobot/blob/main/docs/concepts.md)把这些模块统一到一条回合路径：Channel 收到消息，Agent 构造 Session/Workspace/Skills/Memory 上下文，Provider 决定工具调用，最终回复再回到原 Channel。其[架构文档](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md)进一步把 Channel-facing 的 AgentLoop 与 Model-facing 的 AgentRunner 分开。

## 2. 自动化不是只有 Cron

Nanobot 的[自动化文档](https://github.com/HKUDS/nanobot/blob/main/docs/automations.md)包含三种不同用途：

| 类型 | 触发来源 | 适合场景 |
| --- | --- | --- |
| Scheduled automation | 时间、间隔或 Cron 表达式 | 提醒、日报、定时检查 |
| Local trigger | 本地脚本或外部服务调用命令 | CI、Webhook、生成报告 |
| Heartbeat | 系统维护的周期任务 | 只在有重要变化时主动报告 |

它们都需要 Gateway 持续运行，并且绑定明确的 Session 和回复目标。可靠实现还包含持久队列、忙会话等待、崩溃后重新入队、审计记录和至少一次投递语义。因此 OpenKitty Light 当前只保留设计说明，没有用一个简单定时器冒充完整自动化。

## 3. 长期记忆不是把全部聊天塞进 Prompt

Nanobot 的[记忆文档](https://github.com/HKUDS/nanobot/blob/main/docs/memory.md)展示的是分层方案：

```text
Session recent messages
        ↓ consolidate
append-only history archive
        ↓ Dream / curate
durable user and agent memory files
```

它需要压缩边界、处理游标、原子写入、审计、恢复和用户删除能力。OpenKitty Light 当前的 `memory_window` 仅表示进程内的近期消息数量，不是长期记忆。

## 4. OpenKitty Light 已经吸收什么

| Nanobot 思路 | OpenKitty Light 当前实现 |
| --- | --- |
| 一个可读的模型—工具主循环 | 单个 `Agent.Run`，带步骤上限和最终收口 |
| Tool Registry 是执行权限边界 | 四个安全工具，严格名称和 JSON object 参数入口 |
| 多入口复用运行时 | Web、CLI、同步/事件流 API、飞书和 QQ 都调用同一个 Agent |
| Skills 作为上下文而不是重型编排层 | 一个内置 `daily-assistant/SKILL.md`，按 YAML 加载并随二进制打包 |
| Session key 隔离对话 | 内存 Session + 每会话锁 + 有限历史窗口 |
| 可观察运行状态 | Trace、`/status`、`/tools`、`/skills` 和 `/api/health` |
| 面向不同用户语言 | 中文/英文 README、Web 切换、双语 Demo 与同语言回答提示 |
| 安全默认值属于功能 | 本机监听、只读/纯计算工具、严格配置、超时和有限重试 |

本轮新增的 `daily-assistant` 只提供总结、翻译、润色、待办提取、会议记录整理和短计划的方法。它不会发送消息、写文件或创建日历事件。`datetime` 和 `calculator` 则展示了不依赖外部密钥的确定性工具。

## 5. 哪些只整理，不搬进 Light

| 能力 | 当前决定 | 原因 |
| --- | --- | --- |
| JSONL Session | 下一阶段候选 | 是 Cron 和长期记忆的共同底座，仍需恢复/损坏处理 |
| 手工长期记忆 | 下一阶段候选 | 可先做显式记住、查询、删除，再考虑自动提炼 |
| Cron / Trigger / Heartbeat | 文档设计 | 需要持久任务、投递、幂等、时区和生命周期管理 |
| 模型 preset / fallback | 保持一个 Provider | 多模型路由会显著增加配置和故障面 |
| Shell / 文件写入 | 不加入 | 需要沙箱、审批、路径策略和审计 |
| MCP / Apps 市场 | 不加入 | 需要发现、版本、授权和供应链安全 |
| 多 Agent / Goals | 不加入 | 会把最小 Agent 循环变成任务编排系统 |
| 更多 Channel | 不加入 | 飞书和 QQ 足以展示 Channel 适配边界 |
| 图片/语音 | 不加入 | 会引入媒体存储、Provider 和 UI 生命周期 |
| 公网 WebUI | 不加入 | 当前没有登录、多租户、TLS 和远程权限治理 |

## 6. 如果继续演进，推荐顺序

1. JSONL Session 持久化与恢复。
2. 显式的“记住 / 查询 / 删除”用户记忆。
3. 一次性定时任务，再扩展周期/Cron 表达式。
4. 自动归档、记忆提炼、审计与回滚。
5. 只有出现真实业务需求时，再增加模型 fallback 或高权限工具。

这个顺序保留了 Nanobot 的可靠性经验，同时让 OpenKitty Light 始终能够在一两个晚上内读完核心代码。

## 7. 官方参考

- [Nanobot README](https://github.com/HKUDS/nanobot)
- [Concepts](https://github.com/HKUDS/nanobot/blob/main/docs/concepts.md)
- [Architecture](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md)
- [WebUI](https://github.com/HKUDS/nanobot/blob/main/docs/webui.md)
- [Automations](https://github.com/HKUDS/nanobot/blob/main/docs/automations.md)
- [Memory](https://github.com/HKUDS/nanobot/blob/main/docs/memory.md)
- [Chat Apps](https://github.com/HKUDS/nanobot/blob/main/docs/chat-apps.md)
- [Providers and Models](https://github.com/HKUDS/nanobot/blob/main/docs/providers.md)
