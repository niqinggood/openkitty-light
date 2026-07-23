<p align="center">
  <a href="README.md">简体中文</a> · <a href="README_EN.md">English</a>
</p>

<p align="center">
  <img src="internal/server/static/brand.png" width="120" alt="OpenKitty Light logo">
</p>

<h1 align="center">OpenKitty Light</h1>

<p align="center">
  <strong>A small, readable Go path for learning how an AI agent starts, calls tools, and returns an answer.</strong>
</p>

<p align="center">
  <img alt="Go 1.23+" src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Single Agent" src="https://img.shields.io/badge/Agent-single-0F766E">
  <img alt="4 safe tools" src="https://img.shields.io/badge/tools-4%20safe-14B8A6">
  <img alt="2 built-in skills" src="https://img.shields.io/badge/skills-2%20built--in-6366F1">
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-111827"></a>
  <a href="https://github.com/niqinggood/openkitty-light/actions"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/niqinggood/openkitty-light/ci.yml?label=CI"></a>
</p>

---

OpenKitty Light is a compact Go agent example distilled from the engineering experience behind [SiCurrent OpenKitty](https://www.sicurrent.com/soft/). OpenKitty has grown into a product-scale Go system of roughly 300,000 lines, with the business and infrastructure needed for complex delivery. That scale is valuable in production, but it also raises the entry cost for developers who only want to understand the essential agent path.

`openkitty-light` reorganizes the most educational parts into a deliberately small mini edition. It is not the complete open-source edition of OpenKitty and does not try to reproduce every production feature. Its purpose is to show, with as little Go code as practical, how an agent starts, keeps a short conversation, calls a model, dispatches tools, and returns results through Web, CLI, Feishu, or QQ.

```text
user input → model decision → tool call → tool result → model reply
```

The project currently has about 4,800 lines of core Go code. The default demo mode needs no model key, so the full orchestration path is visible after one command.

## Real Web run

<p align="center">
  <img src="docs/images/openkitty-light-web-demo.png" width="100%" alt="OpenKitty Light Web UI showing a weather tool call and the complete run trace">
</p>

<p align="center"><sub>A real Demo-mode run: the model requests <code>weather</code>, the tool result is fed back, and a final answer is produced.</sub></p>

## What is included

| Capability | Light implementation |
| --- | --- |
| Single agent loop | Model/tool iterations are capped by `max_steps`, followed by a safe finalization call |
| Four safe tools | `weather`, `search`, `datetime`, and `calculator`; none can write to external systems |
| Extensible Skills | Built-in `daily-assistant` and educational `investment-advisor`, plus text-only `SKILL.md` installation from Tencent SkillHub or ClawHub |
| Chinese and English | The Web UI switches languages; Demo and real models follow the user's language |
| Observable execution | Web and CLI expose input, model, tool, and reply trace events |
| Capability teaching view | **Kitty capabilities** sits beside **Model** and explains the runtime model, Tools, and Skills |
| Multiple entry points | Web, interactive CLI, one-shot CLI, JSON APIs, Feishu, and QQ |
| Web model settings | Test and hot-switch common providers or a custom OpenAI-compatible endpoint in the browser |
| Recoverable sessions | Each `session_id` has isolated bounded context; redacted JSONL restores it after a refresh or restart |
| Basic guardrails | Local-only default bind, strict YAML, timeouts, bounded retries, validation, and result limits |
| Single binary | Web assets and the built-in skill are packaged with Go `embed` |

## Start in 60 seconds

Go 1.23 or newer is required.

```bash
git clone https://github.com/niqinggood/openkitty-light.git
cd openkitty-light
go run ./cmd/openkitty-light
```

The app tries to open your browser automatically. If `8090` is occupied, it tries `8091`, `8092`, and so on, then prints the final URL in the terminal. The browser remembers the current `session_id`, so recent messages return after a refresh or service restart. **Kitty capabilities**, beside **Model** in the header, shows the runtime model, Tools, and Skills and can install additional Skills. Once the page opens, try either language:

```text
What's the weather in Hangzhou?
What time is it in New York?
Calculate 15% of 200.
I have $20,000, a 5-year horizon, and moderate risk tolerance. Give me an educational asset-allocation example.

杭州今天天气怎么样？
纽约现在几点？
计算 15% 的 200。
我有 10 万元，计划投资 3 年，风险偏好稳健，请给我一份教学型资产配置示例。
```

The default [`openkitty-light-config.yaml`](openkitty-light-config.yaml) uses a deterministic, key-free Demo model. Demo is not an LLM: it produces standard tool calls in Chinese and English and demonstrates the investment-advisor flow from risk profile to diversified example allocation. Free-form writing or analysis of specific products requires a real model.

### One-shot CLI

```bash
go run ./cmd/openkitty-light -message "What time is it in Tokyo?"
```

### Interactive CLI

```bash
go run ./cmd/openkitty-light -mode cli
```

| Command | Purpose |
| --- | --- |
| `/new` | Clear the current conversation |
| `/status` | Show sessions, tools, skills, and runtime limits |
| `/tools` | List enabled tools |
| `/skills` | List enabled skills |
| `/lang zh`, `/lang en` | Switch the CLI interface language |
| `/help` | Show command help |
| `/exit` | Quit |

### Synchronous JSON API

```bash
curl -X POST http://127.0.0.1:8090/api/chat/sync \
  -H "Content-Type: application/json" \
  -d '{"session_id":"demo-1","message":"Calculate (12.5 + 7.5) * 3"}'
```

The response contains both `reply` and structured `trace`. See [HTTP API](docs/http-api.md) for streaming, history, reset, and health endpoints.

## Use a real model

The easiest path is the **Model** button in the Web UI. Choose DeepSeek, MiniMax, OpenAI, Qwen, Kimi, Ollama, or a custom OpenAI-compatible endpoint, enter the key, then select **Test and apply**. The switch is immediate and does not require a restart. Settings are written to the Git-ignored `openkitty-light-settings.local.yaml`; the API never sends a saved key back to the browser.

You can still configure the model manually and keep keys in environment variables:

```powershell
Copy-Item openkitty-light-config.yaml openkitty-light-config.local.yaml
$env:OPENKITTY_LIGHT_API_KEY = "your-key"
```

Example:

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

Do not put a real API key in YAML, source code, issues, or commits. `*.local.yaml` is ignored by Git.

## How one turn works

```mermaid
sequenceDiagram
    autonumber
    participant U as Web / CLI / Channel
    participant A as Agent.Run
    participant M as Model
    participant R as Tool Registry
    participant T as weather / search / datetime / calculator

    U->>A: message + session_id
    A->>M: system + skills + history + tool schemas
    alt The model needs a tool
        M-->>A: tool_call(name, arguments)
        A->>R: validate name and arguments
        R->>T: Run(ctx, arguments)
        T-->>A: JSON result
        A->>M: original tool_call + tool result
        M-->>A: final answer
    else Normal conversation
        M-->>A: final answer
    end
    A-->>U: reply + trace
```

The model only requests a tool. Go code retains the actual execution authority inside the registry.

## Skill and tools

Two plain, inspectable Markdown Skills are enabled by default and embedded into the final binary:

- [`daily-assistant`](skills/daily-assistant/SKILL.md) guides summarization, translation, polishing, meeting notes, action items, and short plans.
- [`investment-advisor`](skills/investment-advisor/SKILL.md) collects goals, horizon, liquidity, and loss capacity before explaining a diversified educational allocation, key risks, and a review checklist.

The home-page **Investment advisor (educational)** card also works in Demo mode. It never connects to a broker, executes trades, promises returns, or asks for account or identity credentials. Current prices, returns, laws, taxes, and product terms must be looked up with sources by a real model, and consequential decisions still belong with a qualified local professional who knows the full situation.

The Web **Kitty capabilities → Install Skill** flow supports [Tencent SkillHub](https://skillhub.cn/) and [ClawHub](https://clawhub.ai/). It reads, validates, and stores only `SKILL.md` under the Git-ignored `.openkitty-light/skills/` directory, then hot-loads the prompt and starts a new conversation. It never downloads or executes package scripts, binaries, or dependencies. Third-party Skills remain untrusted prompt content, and steps work only when the required capability already exists among Kitty's four Tools.

| Tool | Source | API key | Purpose |
| --- | --- | --- | --- |
| `weather` | Open-Meteo | No | Current weather for a city |
| `search` | Bing RSS | No | Lightweight public-information lookup |
| `datetime` | Go timezone database | No | Current date/time, weekday, and timezone conversion |
| `calculator` | Safe Go expression evaluator | No | `+ - * / %` and parentheses; never executes arbitrary code |

Enable them explicitly in YAML:

```yaml
agent:
  enabled_tools:
    - weather
    - search
    - datetime
    - calculator
  enabled_skills:
    - daily-assistant
    - investment-advisor
```

## Code map

| File | Read it for |
| --- | --- |
| [`cmd/openkitty-light/main.go`](cmd/openkitty-light/main.go) | Startup and dependency assembly |
| [`internal/agent/types.go`](internal/agent/types.go) | Minimal Model, Tool, Message, and trace contracts |
| [`internal/agent/agent.go`](internal/agent/agent.go) | The complete tool-calling loop |
| [`internal/agent/session.go`](internal/agent/session.go) | Session locks, redacted JSONL, crash recovery, and reset |
| [`internal/agent/registry.go`](internal/agent/registry.go) | Tool registration and execution boundary |
| [`skills/embed.go`](skills/embed.go) | Built-in Skill loading and prompt composition |
| [`skills/investment-advisor/SKILL.md`](skills/investment-advisor/SKILL.md) | Domain workflow, suitability questions, and investment-safety boundaries |
| [`internal/skillsettings/controller.go`](internal/skillsettings/controller.go) | Registry search, text-only validation, persistence, and hot loading |
| [`internal/provider/compatible.go`](internal/provider/compatible.go) | OpenAI-compatible HTTP adapter |
| [`internal/provider/demo.go`](internal/provider/demo.go) | Bilingual deterministic teaching model |
| [`internal/server/server.go`](internal/server/server.go) | Web UI and JSON APIs |
| [`internal/channel/`](internal/channel/) | Feishu and QQ text adapters |

For a complete source walkthrough, see [Code Walkthrough](docs/code-walkthrough.md). See [Web Model Settings](docs/web-model-settings.en.md) for provider switching, persistence, rollback, and security boundaries.

## What is intentionally left out

- Automatic long-term memory and shared/database-backed sessions
- Cron, goals, and multi-agent orchestration
- Shell and filesystem write tools
- Dynamic MCP servers or executable plugin marketplaces
- Public authentication and multi-tenancy
- Production-grade general web crawling

These are not safely completed by adding a few files. The Light edition keeps the boundary explicit: the core Agent path is ready to read and modify, while production features need architecture designed around a real business context.

## Validate

```bash
gofmt -w ./cmd ./internal ./skills
go test ./...
go vet ./...
go build -o ./dist/openkitty-light ./cmd/openkitty-light
```

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md), report security issues through [SECURITY.md](SECURITY.md), and never paste API keys or private chat data into a public issue.

## License

[MIT](LICENSE) © OpenKitty Light contributors
