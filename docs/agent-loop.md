# 读懂 Agent 主循环

这份说明对应 [`internal/agent/agent.go`](../internal/agent/agent.go)。目标不是讲所有 Agent 理论，而是让你能跟着一条真实请求读完代码。

## 先看启动组装

入口 [`cmd/openkitty-light/main.go`](../cmd/openkitty-light/main.go) 的顺序是：

1. 读取并校验 YAML。
2. 根据 `agent.demo` 创建教学模型或 compatible 模型客户端。
3. 根据 `agent.enabled_skills` 加载内置 Skill，再合并 `.openkitty-light/skills/` 中用户明确安装的文本型 Skill，并追加到 system context。
4. 根据 `agent.enabled_tools` 注册 `weather`、`search`、`datetime`、`calculator`。
5. 创建一个 `Agent`，注入模型、Skill 名称、工具注册表和运行限制。
6. 启动可选的飞书/QQ Channel。
7. 启动 Web 或 CLI，把消息统一交给 `Agent.Run`。

这就是项目的“依赖组装层”。核心 Agent 不读取配置文件，也不知道自己由 Web、CLI 还是机器人调用。

## 三个最小接口

[`internal/agent/types.go`](../internal/agent/types.go) 定义了三个关键边界：

- `Model.Chat`：接收消息和工具说明，返回文本或 tool call。
- `Tool.Spec`：告诉模型工具名称、用途和参数结构。
- `Tool.Run`：用结构化参数执行工具并返回字符串结果。

因此替换模型不需要改工具，新增入口也不需要改模型适配器。这是比具体 SDK 更值得借鉴的部分。

## 一条天气请求发生了什么

假设 session 为 `web-a1`，用户输入“杭州今天天气怎么样？”：

1. `Run` 校验输入，按需从 JSONL 恢复 `web-a1` 对应的 session，并锁住该 session。
2. 历史消息复制到本轮工作区，随后追加一条 `user` 消息。
3. Agent 在最前面加入 system prompt，把全部消息和工具说明交给 `Model.Chat`。
4. 模型返回 `weather({"city":"杭州"})` 的 tool call。
5. Agent 先保存这条 assistant tool-call，再让 Registry 严格校验工具名与 JSON object 参数。
6. Weather 工具请求公开天气接口，把受长度上限保护的结果作为 `tool` 消息追加。
7. Agent 再次调用模型。模型读到工具结果，生成面向用户的普通文本。
8. Agent 先把成功完成的本轮脱敏追加到 JSONL，再保存裁剪后的内存历史并返回答案。

对应的简化伪代码只有这些：

```text
working = history + user_input

repeat at most max_steps:
    reply = model.chat(system_prompt + working, tool_specs)
    working += assistant_reply

    if reply has no tool calls:
        save(trim(working))
        return reply.text

    for each tool call:
        result = registry.run(call)
        result = limit(result, max_tool_result_chars)
        working += tool_result

final = model.chat(system_prompt + working, tools = none)
save(trim(working + final))
return final.text
```

## 为什么需要上限与锁

模型可能不断请求工具，因此 `max_steps` 是最简单的停止条件。默认值 4 足以完成“模型 → 工具 → 模型”的演示，又不会无限消耗请求。用完后只额外允许一次不带工具定义的收尾调用；模型若仍请求工具或返回空内容，本轮才会报错。

不同 session 可以并发执行，同一个 session 会串行处理。这样能避免同一段历史被两个同时到达的消息交叉写入。这里仍没有分布式锁：JSONL 只面向单个本地进程，不支持多实例同时共享目录。

## 工具失败如何处理

工具名不存在、参数不是 JSON object、查不到结果或外部网络失败时，Agent 不会立刻终止整轮，而是把错误包装成 JSON tool result 再交给模型。真实模型因此有机会修正参数、解释失败、请用户换关键词或稍后重试。错误参数不会进入真正的工具实现。

单个结果超过 `max_tool_result_chars` 时会在 Unicode 字符边界安全截断，并在 Trace 中标记。这个限制避免搜索结果或错误页面一次占满上下文。

模型客户端只会对网络错误和少数临时 HTTP 状态做 `max_retries` 次重试。认证失败、参数错误等普通 `4xx` 不重试；最终仍失败时结束本轮。

## 历史怎样保存

`memory_window` 限制每个 session 保留的消息条数。裁剪时会跳过开头孤立的 tool result，避免下一轮给模型一段不完整的工具调用上下文。

这是“短期上下文窗口”，不是长期记忆：

- 默认把成功回合追加为脱敏 JSONL，进程重启后按需恢复最近窗口；设空 `session_dir` 可退回纯内存。
- 没有摘要、向量检索或用户画像。
- 没有跨机器共享。

这些能力为什么会显著增加工程量，可继续阅读 [从 Light 到生产系统](advanced-roadmap.md)。

## Trace 不是思维链

`TraceEvent` 只暴露可验证的编排阶段：

| stage | 含义 |
| --- | --- |
| `input` | 输入已接收 |
| `model` | 模型请求开始、结束或失败 |
| `tool` | 某个工具开始、结束或失败 |
| `reply` | 最终回复完成或整轮失败 |

Web 将这些事件以 NDJSON 逐行返回，左侧面板据此更新。它们是运行日志，不是模型隐藏推理内容。

## 四个小实验

1. 用 `-mode cli` 运行，确认 CLI 与 Web 复用同一条 Agent 链路。
2. 从 `enabled_tools` 删除 `search`，或从 `enabled_skills` 删除 `daily-assistant`，访问 `/api/health` 观察公开列表变化。
3. 把 `max_steps` 改成 `1` 后查询天气，观察第二次模型请求为什么不再携带工具定义。
4. 临时调小 `max_tool_result_chars`，观察 Trace 的截断提示，再改回默认值。

完成这些实验，你已经理解了这个仓库最重要的启动和调度模式。

这些护栏让最小实现保持可读，同时避免把教学示例误当成完整生产系统。
