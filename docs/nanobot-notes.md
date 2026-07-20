# nanobot 设计对照

本轮改进参考了 [HKUDS/nanobot](https://github.com/HKUDS/nanobot) 的公开架构与实现。首次审阅基准是 2026-07-20 的 `main` 提交 [`e3de01c9`](https://github.com/HKUDS/nanobot/tree/e3de01c9f61d026fa7c9638810f8878f100c2927)，随后又对照了同日官方 README、[架构文档](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md) 与 v0.2.2 功能说明。上游采用 MIT License。

OpenKitty Light 没有复制 nanobot 的 Python 文件，而是从其边界设计中挑选适合教学项目的行为，用 Go 独立实现并补充自己的测试。

## 吸收了什么

| nanobot 中值得借鉴的设计 | Light 中的精简实现 | 代码位置 |
| --- | --- | --- |
| Web 默认仅本机访问 | 默认监听 `127.0.0.1:8090` | [`opnkitty-light-config.yaml`](../opnkitty-light-config.yaml) |
| Provider 对临时错误有限重试 | `max_retries` 为 0–3，只重试网络错误和少数临时 HTTP 状态 | [`internal/provider/compatible.go`](../internal/provider/compatible.go) |
| ToolRegistry 在执行前处理无效调用 | 工具名精确匹配、提供名称提示、参数必须是 JSON object | [`internal/agent/registry.go`](../internal/agent/registry.go) |
| 工具结果进入上下文前受治理 | `max_tool_result_chars` 在 Unicode 字符边界截断 | [`internal/agent/agent.go`](../internal/agent/agent.go) |
| 达到迭代预算后生成可读结果 | 最后进行一次不携带工具定义的收尾模型调用 | [`internal/agent/agent.go`](../internal/agent/agent.go) |
| CLI、WebUI、API 复用一个运行时 | 增加 `-message` 单次运行和同步/流式 JSON API，全部调用 `Agent.Run` | [`cmd/openkitty-light/main.go`](../cmd/openkitty-light/main.go)、[`internal/server/server.go`](../internal/server/server.go) |
| Progress Hook 与运行状态自省 | 使用公开 trace、CLI `/status` 和不含敏感内容的健康快照 | [`internal/agent/types.go`](../internal/agent/types.go) |
| Skills 作为上下文模块 | 一个内置 `daily-assistant`，按 YAML 启用并随二进制打包 | [`skills/embed.go`](../skills/embed.go) |

此外，两边都保持了稳定排序的工具定义、有限模型超时、会话级串行处理，以及“工具错误返回模型而不是立即终止整轮”的基本思路。

## 为什么没有照搬更多

nanobot 面向长期运行的个人 Agent，因此包含消息总线、JSONL 会话、长期记忆、上下文治理、MCP、Cron、子 Agent、动态工具发现、多模型路由和大量 Channel。这些能力是完整产品的合理组成，但会遮住 OpenKitty Light 想展示的第一条主链路。

| 暂不引入 | Light 当前替代 | 何时值得增加 |
| --- | --- | --- |
| Inbound/Outbound MessageBus | Web、CLI、Channel 直接调用 `Agent.Run` | 渠道数量增加、需要缓冲或独立扩缩容 |
| JSONL 持久 Session | 带互斥锁的内存 session | 需要重启恢复、跨实例共享或历史审计 |
| 长期记忆与上下文压缩 | 固定消息窗口 | 对话很长或需要跨会话知识 |
| 动态 Tool/Skill 插件 | 启动时显式注册四个工具和一个内置 Skill | 第三方扩展成为真实需求 |
| 并发工具执行 | 按模型返回顺序执行 | 工具独立、耗时明显且幂等性可控 |
| 多 Provider 与 fallback | 单 OpenAI-compatible 适配器 | 有 SLA、成本路由或供应商容灾要求 |
| Web 登录与多租户 | 默认仅本机绑定 | 准备提供局域网或公网服务 |
| 完整 OpenAI-compatible 服务 API | 项目自有的最小同步/流式 JSON API | 需要接入现成 SDK、流式 token 与标准 usage 统计 |

## 两种项目定位

nanobot 更适合研究“一个可长期运行的完整 Agent 产品如何组织”；OpenKitty Light 更适合第一次用 Go 跟完“配置 → 模型 → 工具 → 模型 → 回复”。两者不是功能数量上的竞争关系，而是不同学习阶段的材料。

如果你已经读懂 Light，可以带着以下问题继续阅读 nanobot：

1. 为什么 Channel-facing loop 与 model-facing runner 要分开？
2. 持久会话为什么还需要修复、裁剪和合法消息边界？
3. Provider 重试为什么必须区分临时错误和永久错误？
4. 工具结果、并发执行与安全策略为什么属于同一条上下文治理链？

这些问题也是从教学原型进入生产架构时最常见的工作量来源。

Nanobot 当前完整功能分类及逐项取舍另见[功能地图](nanobot-feature-map.md)。
