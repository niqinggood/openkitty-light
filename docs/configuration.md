# 配置说明

OpenKitty Light 默认读取项目根目录的 `openkitty-light-config.yaml`。配置保持易读的 YAML 结构，只保留单 Agent、单模型、四个安全工具、一个内置 Skill 和两个 Channel。

Web 安装的第三方文本型 Skill 不改写主 YAML，而是保存在主配置旁边、Git 忽略的 `.openkitty-light/skills/` 中。`agent.enabled_skills` 仍只管理随源码内置的白名单，便于把可信内置内容与用户选择的第三方提示词分开。

## 加载顺序

启动时按以下顺序得到最终配置：

1. 代码内置安全默认值。
2. YAML 覆盖默认值。
3. `${ENV_VAR}` 从当前进程环境展开。
4. Web 保存的 `openkitty-light-settings.local.yaml` 覆盖模型与 `agent.demo`。
5. `-mode` 和 `-addr` 临时覆盖 YAML 中的运行模式和监听地址。

## Web 配置模型

启动 Web 后点击右上角“模型”，即可选择 DeepSeek、MiniMax、OpenAI、Qwen、Kimi、Ollama，或填写自定义 OpenAI 兼容接口。页面会先实际请求一次模型；测试成功后才保存并热切换，失败不会覆盖现有配置。

密钥写入主配置同目录下的 `openkitty-light-settings.local.yaml`。该文件已被 Git 忽略，程序在支持的系统上请求仅当前用户可读写的权限；设置 API 不回传密钥原文。切换模型会等待已在进行中的请求完成，再清空内存与本地 JSONL 会话并应用新模型。

完整操作、配置优先级、回退方法和安全边界见 [Web 模型配置](web-model-settings.md)。

默认启动：

```bash
go run ./cmd/openkitty-light
```

指定另一个配置文件：

```bash
go run ./cmd/openkitty-light -config openkitty-light-config.local.yaml
# 等价短参数
go run ./cmd/openkitty-light -c openkitty-light-config.local.yaml
```

也可以把配置路径作为第一个位置参数，但公开脚本中建议使用显式的 `-config`，更容易读懂。

只运行一条消息并退出：

```bash
go run ./cmd/openkitty-light -config openkitty-light-config.local.yaml -message "杭州天气怎么样？"
```

`-message` 优先于 Web/CLI 模式，不启动 Channel，只复用同一套模型、工具和 Agent 配置。最终答案写到标准输出，适合脚本调用。

配置采用严格解析：字段拼错或出现未知字段时程序会直接退出，而不是带着意外默认值继续运行。

## 完整结构

```yaml
gateway:
  enabled: true
  listen_addr: "127.0.0.1:8090"

agent:
  demo: true
  system_prompt: |
    You are OpenKitty Light, a concise and reliable assistant.
    Reply in the same language as the user unless translation is requested.
    Use tools for current information or exact calculations, and never invent tool results.
  max_steps: 4
  memory_window: 24
  max_tool_result_chars: 12000
  session_dir: ".openkitty-light/sessions"
  enabled_tools:
    - weather
    - search
    - datetime
    - calculator
  enabled_skills:
    - daily-assistant
    - investment-advisor

model:
  type: openai_compatible
  provider: deepseek
  base_url: "https://api.deepseek.com"
  model_name: "deepseek-v4-flash"
  api_key: "${OPENKITTY_LIGHT_API_KEY}"
  temperature: 0.2
  timeout_seconds: 90
  max_retries: 1

channels:
  - name: feishu
    type: feishu
    enabled: false
    config:
      app_id: "${FEISHU_APP_ID}"
      app_secret: "${FEISHU_APP_SECRET}"

  - name: qq
    type: qq
    enabled: false
    config:
      app_id: "${QQ_APP_ID}"
      app_secret: "${QQ_APP_SECRET}"
```

## 字段表

| 路径 | 默认值 | 说明 |
| --- | --- | --- |
| `gateway.enabled` | `true` | `true` 启动 Web，`false` 启动 CLI |
| `gateway.listen_addr` | `127.0.0.1:8090` | Web 起始监听地址；端口占用时自动递增，默认仅本机可访问 |
| `agent.demo` | `true` | 使用确定性教学模型，不消耗模型 API |
| `agent.system_prompt` | 三行最小双语提示词 | 每次模型调用前加入的 system 消息，并要求跟随用户语言 |
| `agent.max_steps` | `4` | 单轮带工具循环的最多步数，范围 1–16 |
| `agent.memory_window` | `24` | 每个 session 保留的消息数，范围 1–200 |
| `agent.max_tool_result_chars` | `12000` | 单个 tool result 的字符上限，范围 256–100000 |
| `agent.session_dir` | `.openkitty-light/sessions` | 脱敏 JSONL 会话目录；相对主配置文件解析，设为 `""` 可关闭落盘 |
| `agent.enabled_tools` | 四个内置工具 | 工具白名单，只接受 `weather`、`search`、`datetime`、`calculator` |
| `agent.enabled_skills` | `daily-assistant`、`investment-advisor` | 启动时加载并追加到 system context 的内置 Skill 白名单 |
| `model.type` | `openai_compatible` | 当前唯一模型协议适配器 |
| `model.provider` | `deepseek` | Web 预设标识；自定义兼容接口使用 `custom` |
| `model.base_url` | `https://api.deepseek.com` | compatible API 根地址，不含 `/chat/completions` |
| `model.model_name` | `deepseek-v4-flash` | 请求中的模型名 |
| `model.api_key` | 空 | `demo: false` 时必填 |
| `model.temperature` | `0.2` | 生成温度，范围 0–2 |
| `model.timeout_seconds` | `90` | 单次模型 HTTP 请求超时，范围 1–600 |
| `model.max_retries` | `1` | 临时失败后的最大重试次数，范围 0–3 |
| `channels[].name` | 无 | 实例名称，同一配置内不可重复 |
| `channels[].type` | 无 | 只能是 `feishu` 或 `qq` |
| `channels[].enabled` | `false` | 是否随主程序启动 |
| `channels[].config` | 无 | 当前包含 `app_id` 与 `app_secret` |

`memory_window` 统计的是消息，不是对话轮数。一次工具调用通常会产生 assistant tool-call 和 tool result 两条额外消息。

会话只在一轮成功完成后追加到 `session_dir`，文件名使用 `session_id` 的 SHA-256 摘要，不直接暴露原始 ID。写盘前会遮盖常见 API Key、Bearer Token、JWT、密码和私钥；服务启动后按需加载最近 `memory_window` 条消息。Web 会把当前会话 ID 保存在浏览器本地，刷新或重启服务后恢复可见的用户/助手消息。残缺的最后一条 JSONL 会被视为中断写入并修复，`/api/reset`、CLI `/new` 或切换模型会同步删除相应记录。目录已由 `.gitignore` 排除，但它仍可能包含聊天内容，不应公开上传。

当带工具循环耗尽 `max_steps` 时，Agent 会再发起一次不提供工具定义的收尾请求。这个请求不再执行工具，只让模型根据已有结果生成最终答复。

`max_retries` 仅应用于网络错误、HTTP `408`、`429`、`500`、`502`、`503`、`504`。普通 `4xx` 配置或参数错误不会重试；等待时间最多 2 秒，避免一个 session 长时间占锁。

## 常见切换方式

只使用 CLI：

```yaml
gateway:
  enabled: false
```

临时换端口，不修改文件：

```bash
go run ./cmd/openkitty-light -addr 127.0.0.1:18090
```

如果把地址改为 `0.0.0.0:8090` 或 `:8090`，同一网络中的其他设备可能访问服务。当前 Web 没有登录功能，不应直接暴露到公网；至少应在前置网关补充认证、TLS 和限流。

只开放天气和时间工具，并关闭 Skill：

```yaml
agent:
  enabled_tools:
    - weather
    - datetime
  enabled_skills: []
```

连接本地 compatible 服务：

```yaml
agent:
  demo: false
model:
  type: openai_compatible
  base_url: "http://127.0.0.1:8000/v1"
  model_name: "your-local-model"
  api_key: "local-placeholder"
```

## 密钥安全

- 可以提交包含 `${ENV_VAR}` 占位符的主配置，不要提交真实密钥。
- 本地副本建议命名为 `openkitty-light-config.local.yaml`，该文件已被 `.gitignore` 忽略。
- Web 模型设置保存在 `openkitty-light-settings.local.yaml`，同样不要提交或分享。
- 项目不会自动读取 `.env`；请使用操作系统环境变量、容器 Secret 或正式密钥管理服务。
- 环境变量未设置时占位符会展开为空字符串。真实模型或已启用 Channel 的必需凭据为空时，启动校验会明确报错。
- 不要把完整请求头、聊天内容或渠道凭据打印到日志。
