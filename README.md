<p align="center">
  <a href="README.md">简体中文</a> · <a href="README_EN.md">English</a>
</p>

<p align="center">
  <img src="internal/server/static/brand.png" width="120" alt="OpenKitty Light logo">
</p>

<h1 align="center">OpenKitty Light</h1>

<p align="center">
  <strong>用一条清晰的 Go 主链路，看懂 AI Agent 如何启动、调用工具并完成回答。</strong>
</p>

<p align="center">
  <img alt="Go 1.23+" src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Single Agent" src="https://img.shields.io/badge/Agent-single-0F766E">
  <img alt="4 safe tools" src="https://img.shields.io/badge/tools-4%20safe-14B8A6">
  <img alt="2 built-in skills" src="https://img.shields.io/badge/skills-2%20built--in-6366F1">
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-111827"></a>
  <a href="https://github.com/niqinggood/openkitty-light/actions"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/niqinggood/openkitty-light/ci.yml?label=CI"></a>
</p>

<p align="center">
  <a href="#-60-秒启动">快速开始</a> ·
  <a href="#-agent-到底怎样运行">运行原理</a> ·
  <a href="docs/agent-loop.md">逐行学习</a> ·
  <a href="docs/advanced-roadmap.md">生产化路线</a>
</p>

---

OpenKitty Light 是从 [SiCurrent OpenKitty](https://www.sicurrent.com/soft/) 的实际工程中提炼出来的轻量级 Go Agent 示例。OpenKitty 目前已经发展为约 30 万行 Go 代码的大型项目，承载了完整产品所需的大量业务能力与工程体系；这样的体量适合复杂场景交付，但对于希望快速读懂 Agent 工作方式的开发者而言，直接学习和复用的门槛较高，完整工程中的业务上下文也容易稀释核心链路的教学价值。

因此，我们将最适合公开学习和二次开发的部分重新整理为 `openkitty-light`。它不是 OpenKitty 的完整开源版本，也不追求复刻全部生产能力，而是一个刻意保持克制的 mini 版本：用尽可能少的 Go 代码，展示 Agent 如何启动、维护会话、调用模型、调度工具，并通过 Web、CLI、飞书或 QQ 返回结果。

它没有多 Agent、RAG、数据库、MCP、Cron 或复杂插件系统，只保留第一次学习时最值得读懂的闭环：

```text
用户输入 → 模型判断 → 工具调用 → 结果回填 → 模型回答
```

当前约 4,800 行核心 Go 代码，默认不需要模型密钥，一个命令即可看到完整调度过程。读完后，你应该能自己实现一个基础 Agent，而不只是“会运行一个框架”。

## 🖥️ 真实运行效果

<p align="center">
  <img src="docs/images/openkitty-light-web-demo.png" width="100%" alt="OpenKitty Light Web 界面：天气问题、weather 工具调用与完整运行 Trace">
</p>

<p align="center"><sub>Demo 模式真实运行：模型发起 <code>weather</code> 调用，工具结果回填后生成最终回答。</sub></p>

## ✨ 它包含什么

| 能力 | Light 版实现 |
| --- | --- |
| 🧠 单 Agent 循环 | 模型与工具最多循环 `max_steps` 次，达到上限后安全收尾 |
| 🧰 四个安全工具 | `weather`、`search`、`datetime`、`calculator`，均无外部写入能力 |
| 🧩 可扩展 Skill | 内置 `daily-assistant` 与教学型 `investment-advisor`；Web 还可从腾讯 SkillHub 或 ClawHub 安装文本型 `SKILL.md` |
| 🌐 中英文 | Web 可一键切换，Demo 与真实模型按用户输入语言回答 |
| 👀 可观察调度 | Web 和 CLI 展示输入、模型判断、工具执行、最终回复 |
| 🧭 能力教学页 | 顶部“Kitty 能力”与“模型”并排，直接讲解当前模型、Tools 与 Skills |
| 💬 多种使用入口 | Web、交互式 CLI、单次 CLI、同步 JSON API、飞书/QQ |
| 🔌 Web 模型配置 | 在浏览器中测试并热切换常用供应商或自定义 OpenAI-compatible 接口 |
| 🧵 可恢复会话 | 每个 `session_id` 独立保存有限上下文；默认以脱敏 JSONL 落盘，刷新或重启后恢复 |
| 🛡️ 基础护栏 | 本机监听、严格 YAML、超时、有限重试、参数校验、结果截断 |
| 📦 单二进制 | Web 静态资源通过 `embed` 打包，不需要 Node.js 或前端构建 |

## 🚀 60 秒启动

需要 Go 1.23 或更高版本。

```bash
git clone https://github.com/niqinggood/openkitty-light.git
cd openkitty-light
go run ./cmd/openkitty-light
```

程序会尝试自动打开浏览器。如果 `8090` 已被占用，会依次尝试 `8091`、`8092`……并在终端打印最终网址。浏览器会记住当前 `session_id`，刷新页面或重启服务后仍能恢复最近对话。右上角“Kitty 能力”与“模型”并排，可查看本实例实际启用的模型、Tools 与 Skills，也可搜索安装其他 Skill。打开页面后试试：

```text
杭州今天天气怎么样？
搜索一下 Go context 的用途
我有 10 万元，计划投资 3 年，风险偏好稳健，请给我一份教学型资产配置示例。
```

默认读取根目录的 [`openkitty-light-config.yaml`](openkitty-light-config.yaml)，使用免密钥 `demo` 模型。Demo 不是大语言模型，而是一个支持中英文的确定性教学模型：它能演示四个工具的标准 tool call，以及“先补齐风险画像、再给出分散配置示例”的投资顾问流程，因此可以完整观察调度且不会产生模型费用。自由翻译、总结、润色或针对具体产品的分析需要配置真实模型。

### 单次运行

适合脚本、CI 或先确认配置是否正确：

```bash
go run ./cmd/openkitty-light -message "杭州今天天气怎么样？"
```

`-message` 会执行一次完整 Agent 循环，打印最终答案后退出。它也避免了 Windows 下通过管道传递中文可能遇到的编码问题。

### 交互式 CLI

```bash
go run ./cmd/openkitty-light -mode cli
```

| 命令 | 作用 |
| --- | --- |
| `/new` | 清空当前会话 |
| `/status` | 查看 session 数量、工具和运行限制 |
| `/tools` | 查看当前启用的工具 |
| `/skills` | 查看当前启用的 Skill |
| `/lang zh`、`/lang en` | 切换 CLI 界面语言 |
| `/help` | 再次显示命令提示 |
| `/exit` | 退出 |

### 同步 JSON API

Web 服务启动后，其他程序可以调用一个最小同步接口：

```bash
curl -X POST http://127.0.0.1:8090/api/chat/sync \
  -H "Content-Type: application/json" \
  -d '{"session_id":"demo-1","message":"杭州天气怎么样？"}'
```

响应同时返回 `reply` 和结构化 `trace`，很适合学习或接入自己的前端：

```json
{
  "session_id": "demo-1",
  "reply": "杭州当前 28°C，多云。",
  "trace": [
    {"stage": "input", "status": "done"},
    {"stage": "model", "status": "done", "detail": "请求调用 1 个工具"},
    {"stage": "tool", "status": "done", "tool": "weather"},
    {"stage": "reply", "status": "done"}
  ]
}
```

流式 NDJSON 接口、重置接口和健康检查见 [HTTP API 说明](docs/http-api.md)。

## 🔑 使用真实模型

最省事的方式是启动 Web 后，点击右上角“模型”，选择 DeepSeek、MiniMax、OpenAI、Qwen、Kimi、Ollama 或自定义 OpenAI 兼容接口，填入 API Key，再点“测试并应用”。设置立即生效，不需要修改 YAML 或重启；切换模型时会清空旧会话，避免把不同供应商的上下文混在一起。

Web 设置保存在 Git 已忽略的 `openkitty-light-settings.local.yaml` 中。API 只向浏览器返回“是否已保存密钥”，不会把密钥原文回传。

也可以继续手动使用本地配置和环境变量：

```powershell
# Windows PowerShell
Copy-Item openkitty-light-config.yaml openkitty-light-config.local.yaml
$env:OPENKITTY_LIGHT_API_KEY = "your-key"
```

例如：

```yaml
agent:
  demo: false

model:
  type: openai_compatible
  provider: deepseek
  base_url: "https://api.deepseek.com"
  model_name: "deepseek-v4-flash"
  api_key: "${OPENKITTY_LIGHT_API_KEY}"
  temperature: 0.2
  timeout_seconds: 90
  max_retries: 1
```

```bash
go run ./cmd/openkitty-light -config openkitty-light-config.local.yaml
```

其他实现 `/chat/completions` 与 function calling 的云模型或本地服务也可以接入。完整字段见 [配置说明](docs/configuration.md)。

> [!CAUTION]
> 不要把真实 API Key 写进 YAML、源码、Issue 或提交记录。`*.local.yaml` 已被 `.gitignore` 忽略。

## 🧭 Agent 到底怎样运行

```mermaid
sequenceDiagram
    autonumber
    participant U as Web / CLI / Channel
    participant A as Agent.Run
    participant M as Model
    participant R as Tool Registry
    participant T as weather / search / datetime / calculator

    U->>A: message + session_id
    A->>M: system + history + tool schemas
    alt 模型需要实时信息
        M-->>A: tool_call(name, arguments)
        A->>R: 校验名称与参数
        R->>T: Run(ctx, arguments)
        T-->>A: JSON result
        A->>M: assistant tool_call + tool result
        M-->>A: final answer
    else 普通对话
        M-->>A: final answer
    end
    A-->>U: reply + trace
```

核心循环在 [`internal/agent/agent.go`](internal/agent/agent.go)，它只做几件事：

1. 根据 `session_id` 取得有限对话历史。
2. 将 system prompt、历史和工具 JSON Schema 交给模型。
3. 校验模型返回的工具名与参数。
4. 执行工具，并把结果作为 `tool` 消息交还模型。
5. 得到普通文本后保存有限历史并返回。
6. 达到步骤上限时关闭工具，再请求一次最终答复。

这里刻意把“模型如何请求工具”和“Go 如何执行工具”分开：模型只输出意图，真正执行权在 Tool Registry。

## 🗺️ 推荐阅读顺序

| 顺序 | 文件 | 你会看懂什么 |
| ---: | --- | --- |
| 1 | [`openkitty-light-config.yaml`](openkitty-light-config.yaml) | 一个 Agent 启动需要哪些配置 |
| 2 | [`cmd/openkitty-light/main.go`](cmd/openkitty-light/main.go) | 模型、工具、Channel 和入口如何组装 |
| 3 | [`internal/agent/types.go`](internal/agent/types.go) | Model、Tool、Message 的最小接口边界 |
| 4 | [`internal/agent/agent.go`](internal/agent/agent.go) | tool calling 主循环与步骤上限 |
| 5 | [`internal/agent/session.go`](internal/agent/session.go) | 会话锁、脱敏 JSONL、崩溃恢复与重置 |
| 6 | [`internal/agent/registry.go`](internal/agent/registry.go) | 工具注册、参数转换与错误处理 |
| 7 | [`internal/provider/compatible.go`](internal/provider/compatible.go) | HTTP 模型适配、重试与思考块过滤 |
| 8 | [`internal/server/server.go`](internal/server/server.go) | 同一个 Agent 如何服务 Web 与 JSON API |
| 9 | [`internal/skillsettings/controller.go`](internal/skillsettings/controller.go) | 第三方 Skill 如何搜索、校验、只保存文本并热加载 |
| 10 | [`internal/channel/`](internal/channel/) | 飞书/QQ 如何复用相同入口 |
| 11 | [`skills/daily-assistant/SKILL.md`](skills/daily-assistant/SKILL.md) | 日常工作流如何作为可读提示词模块注入上下文 |
| 12 | [`skills/investment-advisor/SKILL.md`](skills/investment-advisor/SKILL.md) | 领域 Skill 如何定义画像收集、回答结构与高风险边界 |

进一步阅读：

- [逐步读懂 Agent 主循环](docs/agent-loop.md)
- [代码解读：从启动到一次完整回答](docs/code-walkthrough.md)
- [当前能力，以及 Cron / 长期记忆如何扩展](docs/capabilities.md)
- [配置字段与安全建议](docs/configuration.md)
- [Web 模型配置、热切换与密钥边界](docs/web-model-settings.md)
- [HTTP API 说明](docs/http-api.md)
- [从 Light 到生产系统](docs/advanced-roadmap.md)

## 🧩 四个日常工具与文本型 Skills

```go
type Tool interface {
    Spec() ToolSpec
    Run(ctx context.Context, arguments map[string]any) (string, error)
}
```

| 工具 | 数据源 | 密钥 | 说明 |
| --- | --- | --- | --- |
| `weather` | Open-Meteo | 不需要 | 城市地理编码 + 当前天气 |
| `search` | Bing RSS | 不需要 | 教学用途的轻量公开资料查询 |
| `datetime` | Go 标准库时区数据 | 不需要 | 当前时间、日期、星期与时区转换 |
| `calculator` | Go 安全表达式求值 | 不需要 | `+ - * / %` 与括号，不执行任意代码 |

默认内置两个可直接审阅的文本型 Skill，并通过 `embed` 随单二进制打包：

- [`daily-assistant`](skills/daily-assistant/SKILL.md) 指导真实模型完成中英文翻译、总结、润色、会议记录整理、待办提取和短计划；
- [`investment-advisor`](skills/investment-advisor/SKILL.md) 提供教学型投资规划：先收集目标、期限、流动性与亏损承受能力，再使用宽泛资产类别给出分散配置示例、主要风险和复查清单。

首页的“投资顾问（教学版）”可在 Demo 模式直接体验。它不接券商、不执行交易、不承诺收益，也不会索取账户或证件；实时价格、收益、法律、税务与具体产品信息不得凭记忆生成，真实模型需要通过 `search` 获取当前来源，重大决策仍应咨询了解完整情况的当地持牌专业人士。

Web 的“Kitty 能力 → 安装 Skill”支持 [腾讯 SkillHub](https://skillhub.cn/) 与 [ClawHub](https://clawhub.ai/)。安装器只读取、校验并保存 `SKILL.md` 到 Git 忽略的 `.openkitty-light/skills/`，随后热加载提示词并开始新对话；来源 slug 与 `SKILL.md` 的实际名称可以不同，旧式无 frontmatter 的标题型 Markdown 也会安全补齐本地元数据。它不会下载或执行包内脚本、二进制和依赖。第三方 Skill 仍属于不可信提示词，且只有依赖当前四个 Tools 的步骤才可能真正执行。这个边界让项目可以演示 Skill 发现与加载，而不引入通用远程代码执行。

工具错误不会直接让整轮崩溃，而会转换成结构化结果交给模型解释。搜索数据源可能受所在网络影响；Light 不内置网页爬虫、代理池或付费搜索服务。

## 💬 Web、飞书与 QQ

Web、CLI、JSON API、飞书和 QQ 最终都调用同一个 `Agent.Run`，因此入口层不会侵入调度核心。飞书与 QQ 默认关闭，只保留文本消息适配。

```yaml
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

当前 Web 默认只监听 `127.0.0.1` 且没有登录功能，不要直接暴露到公网。

## 🚧 有意不做什么

| Light 不包含 | 真正上线通常需要 |
| --- | --- |
| 自动长期记忆和共享数据库 | Redis/PostgreSQL、摘要提炼、迁移、过期、隐私治理 |
| 多 Agent、Goal、Cron | 任务状态机、取消、恢复、幂等、告警 |
| shell、文件写入和浏览器工具 | 沙箱、审批、权限、审计、Prompt Injection 防护 |
| 多模型 fallback | 成本路由、熔断、配额、质量评估 |
| 可执行 Skill/MCP 插件 | 权限审批、沙箱、签名、供应链安全、依赖隔离和兼容性 |
| 公网认证与多租户 | 登录、TLS、限流、租户隔离和高可用 |

这些能力不是“再加几个文件”就能可靠完成的。Light 把分界线画清楚：基础 Agent 链路可以直接学习和修改，生产化部分需要结合真实业务做架构设计。

## 🤝 参与与进阶

如果这个项目帮你更快看懂了 Go Agent：

- 点一个 Star，让更多初学者找到它；
- 分享你的学习笔记或最小 Tool；
- 通过 Issue 提交可复现的问题或文档改进；
- 企业飞书/QQ 助手、私有知识库、审批流、多 Agent 或私有化部署，可使用“定制咨询”Issue 模板描述场景。

### 微信交流

欢迎添加 Patrick 或硅基涌动的微信，一起交流 OpenKitty Light、Go Agent、模型接入与实际落地。添加时请备注 **OpenKitty Light**。

<p align="center">
  <img src="patrick.jpg" height="360" alt="Patrick 微信二维码">
  &nbsp;&nbsp;
  <img src="sicurrent.jpg" height="360" alt="硅基涌动微信二维码">
</p>

请勿在公开 Issue 中粘贴 API Key、聊天记录或内部数据。

## 🛠️ 开发验证

```bash
gofmt -w ./cmd ./internal ./skills
go test ./...
go vet ./...
go build -o ./dist/openkitty-light ./cmd/openkitty-light
```

CI 会执行测试、静态检查和构建。贡献前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)，安全问题见 [SECURITY.md](SECURITY.md)。

## License

[MIT](LICENSE) © OpenKitty Light contributors
