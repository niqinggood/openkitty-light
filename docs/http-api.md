# HTTP API

OpenKitty Light 的 HTTP 层只提供四个容易读懂的接口。它们全部复用同一个 `Agent.Run`，不会再实现一套独立的调度逻辑。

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
  "skills": ["daily-assistant"],
  "agent": {
    "sessions": 1,
    "tools": ["calculator", "datetime", "search", "weather"],
    "skills": ["daily-assistant"],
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

`session_id` 可以省略，服务会生成一个并在响应中返回。相同 ID 会复用当前进程内的有限历史。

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

## 限制与安全边界

- 请求体最多 64 KiB，单条消息最多 4,000 个 Unicode 字符。
- Session 只保存在当前进程内存中，重启后不会恢复。
- 同一个 session 串行执行，不同 session 可以并发。
- 响应设置 `no-store`；Web 静态页面附带基础安全响应头。
- 默认仅监听 `127.0.0.1`，接口没有登录和租户隔离，不要直接暴露到公网。
- 生产环境通常还需要认证、TLS、限流、审计、持久存储和跨实例 session 管理。
