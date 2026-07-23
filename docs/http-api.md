# HTTP API

OpenKitty Light 的 HTTP 层提供对话、状态、会话重置和本机模型设置接口。对话入口全部复用同一个 `Agent.Run`，不会再实现一套独立的调度逻辑。

默认地址是 `http://127.0.0.1:8090`。以下接口是项目自己的最小协议，不宣称兼容完整 OpenAI API。

## 健康与运行状态

```http
GET /api/health
```

```json
{
  "ok": true,
  "mode": "demo",
  "model": "demo",
  "tools": ["calculator", "datetime", "search", "weather"],
  "skills": ["daily-assistant", "investment-advisor"],
  "agent": {
    "sessions": 1,
    "persistent_sessions": true,
    "tools": ["calculator", "datetime", "search", "weather"],
    "skills": ["daily-assistant", "investment-advisor"],
    "max_steps": 4,
    "memory_window": 24,
    "max_tool_result_chars": 12000
  }
}
```

状态只包含数量、工具/Skill 名称和公开运行限制，不包含 prompt、Skill 正文、聊天内容或密钥。

## 同步对话

```http
POST /api/chat/sync
Content-Type: application/json
```

```json
{
  "session_id": "client-a",
  "message": "杭州天气怎么样？"
}
```

`session_id` 可以省略，服务会生成一个并在响应中返回。相同 ID 会复用有限历史；默认配置下，成功完成的回合会保存到本机 JSONL，并在进程重启后按需恢复。

```json
{
  "session_id": "client-a",
  "reply": "杭州当前 28°C，多云。",
  "trace": [
    {"stage": "input", "status": "done", "detail": "杭州天气怎么样？"},
    {"stage": "model", "status": "done", "detail": "请求调用 1 个工具"},
    {"stage": "tool", "status": "done", "tool": "weather", "detail": "查询完成"},
    {"stage": "reply", "status": "done", "detail": "杭州当前 28°C，多云。"}
  ]
}
```

模型调用失败时返回 `502`，响应仍包含 `session_id` 和已经产生的 trace，方便定位失败阶段。

## 流式运行事件

```http
POST /api/chat
Content-Type: application/json
```

请求体与同步接口相同。响应类型是：

```http
Content-Type: application/x-ndjson; charset=utf-8
```

每行是一个完整 JSON 对象，按运行进度依次出现：

```jsonl
{"type":"session","session_id":"client-a"}
{"type":"trace","trace":{"stage":"input","status":"done","detail":"杭州天气怎么样？"}}
{"type":"trace","trace":{"stage":"model","status":"running","detail":"模型正在判断"}}
{"type":"trace","trace":{"stage":"tool","status":"done","tool":"weather","detail":"查询完成"}}
{"type":"reply","reply":"杭州当前 28°C，多云。"}
```

若运行失败，最后一行是 `{"type":"error","error":"..."}`。Web UI 使用的就是这个接口。

## 读取可见会话历史

```http
GET /api/session?session_id=client-a
```

```json
{
  "session_id": "client-a",
  "messages": [
    {"role": "user", "content": "杭州天气怎么样？"},
    {"role": "assistant", "content": "杭州当前 28°C，多云。"}
  ]
}
```

这个接口只返回经过再次脱敏的 `user` / `assistant` 可见文本，不返回 system prompt、工具参数或原始 tool result。Web 页面用它在刷新后还原消息列表。

## 清空会话

```http
POST /api/reset
Content-Type: application/json
```

```json
{"session_id":"client-a"}
```

成功返回：

```json
{"ok":true}
```

重置会同时清除内存上下文和该 ID 的本机会话文件。

## Skill 目录、搜索与安装

```http
GET /api/skills
```

返回当前内置/已安装 Skill、可用来源和安装策略。`text_only: true` 与 `executes_scripts: false` 表示运行时只导入 Markdown 提示模块。

```http
GET /api/skills/search?source=tencent&q=写作
GET /api/skills/search?source=clawhub&q=github
```

`source` 支持 `tencent`（腾讯 SkillHub，国内默认）和 `clawhub`。搜索结果包含来源、slug、作者、版本、摘要、下载量、审阅页链接和本机是否已安装；服务端会限制查询长度、上游响应大小和请求时间。

```http
POST /api/skills/install
Content-Type: application/json

{
  "source": "tencent",
  "slug": "example-skill",
  "version": "1.0.0"
}
```

ClawHub 允许不同作者使用相同 slug，因此从该来源安装时还要传搜索结果中的 `owner`。来源 slug 只用于定位目录条目，本地目录与运行时名称以 `SKILL.md` 的 `name` 为准，两者允许不同。安装流程只请求来源详情、安全状态和 `SKILL.md`，校验 UTF-8、大小、frontmatter、名称与路径后写入 `.openkitty-light/skills/<name>/`；对于仍采用“Markdown 标题直接开头”的旧格式条目，会用已校验的来源 slug 与目录摘要补齐本地 frontmatter。它不会获取 ZIP、运行安装脚本或自动补依赖。成功返回 `201`，立即热加载 Skill，并清空已有会话以避免中途改变 system prompt。

安装接口拒绝跨 Origin 浏览器请求。无效输入返回 `400`，重复名称返回 `409`，来源标记为可疑时返回 `422`，上游不可用返回 `502`。

## 模型设置

```http
GET /api/model-settings
```

返回当前公开设置与供应商预设。响应只有 `has_api_key`，不会包含 API Key 原文。

```json
{
  "current": {
    "provider": "demo",
    "demo": true,
    "base_url": "https://api.deepseek.com",
    "model_name": "deepseek-v4-flash",
    "temperature": 0.2,
    "timeout_seconds": 90,
    "max_retries": 1,
    "has_api_key": false,
    "settings_file": "openkitty-light-settings.local.yaml"
  },
  "presets": []
}
```

```http
POST /api/model-settings/test
PUT /api/model-settings
Content-Type: application/json
```

请求字段包括 `provider`、`base_url`、`model_name`、`api_key`、`temperature`、`timeout_seconds` 和 `max_retries`。测试接口只检查连接；PUT 会先测试，成功后保存到 `openkitty-light-settings.local.yaml`、热切换模型并清空已有会话。留空密钥会保留同一供应商已保存的密钥，`clear_api_key: true` 可明确清除。

切换到免密钥 Demo 的最小请求：

```bash
curl -X PUT http://127.0.0.1:8090/api/model-settings \
  -H "Content-Type: application/json" \
  -d '{"provider":"demo","demo":true}'
```

写接口拒绝跨 Origin 的浏览器请求。由于服务仍未提供登录能力，它们只适合默认的本机监听方式。

完整字段说明、保存位置和回退方法见 [Web 模型配置](web-model-settings.md)。

## 限制与安全边界

- 请求体最多 64 KiB，单条消息最多 4,000 个 Unicode 字符。
- 默认使用单机 JSONL 恢复有限 Session；`agent.session_dir: ""` 可关闭落盘。
- 同一个 session 串行执行，不同 session 可以并发。
- JSONL 会遮盖常见密钥并忽略中断写入的残缺尾行，但它不是加密存储，也不提供跨机器共享。
- 响应设置 `no-store`；Web 静态页面附带基础安全响应头。
- 默认仅监听 `127.0.0.1`，接口没有登录和租户隔离，不要直接暴露到公网。
- 生产环境通常还需要认证、TLS、限流、审计、加密/数据库存储和跨实例 session 管理。
