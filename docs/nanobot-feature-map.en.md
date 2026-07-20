# Nanobot Feature Map and OpenKitty Light Scope

English | [简体中文](nanobot-feature-map.md)

This document organizes the public capabilities in the current `main` branch of HKUDS/Nanobot and maps them to the deliberately smaller scope of OpenKitty Light.

> Nanobot's repository documentation follows its development branch and may describe work not yet included in a stable release. Use the official [README](https://github.com/HKUDS/nanobot) and [releases](https://github.com/HKUDS/nanobot/releases) for version-specific facts.

## 1. Nanobot capability landscape

| Area | Current Nanobot capabilities | Why it matters |
| --- | --- | --- |
| Agent core | Message bus, AgentLoop, AgentRunner, context construction, tool loop, progress events | Separates channel-facing turns from model-facing execution |
| Models | OpenAI-compatible, Anthropic, Azure OpenAI, Bedrock, Ollama/vLLM, presets and fallbacks | Switches or degrades across hosted and local models |
| Entry points | One-shot/interactive CLI, Gateway, WebUI/WebSocket, OpenAI-compatible API, Python SDK | Reuses one runtime for people, scripts, and applications |
| WebUI | Multiple sessions, search/fork, tool activity, file diffs, workspaces, Apps, Skills, Automations, settings | Operates a long-running personal agent from a browser |
| Channels | Telegram, Discord, Slack, Feishu, WeChat, QQ, Email, Mattermost, Matrix, WhatsApp, Teams, and more | Brings the same agent into many chat platforms |
| Tools | Files, patches, shell, web search/fetch, MCP, cron, image generation, messaging, self-inspection, subagents | Moves from answers to real task execution |
| Skills and Apps | Built-in/workspace Skills, CLI Apps, MCP presets, custom MCP servers | Adds focused workflows and external tool integrations |
| Sessions/workspaces | JSONL history, workspace scope, access modes, multiple instances, session forks/recovery | Keeps project and user context isolated |
| Long-term memory | Recent session replay, append-only archive, `MEMORY.md`, Dream consolidation, version/restore | Preserves curated facts beyond a short context window |
| Automation | One-time/interval/cron jobs, local triggers, heartbeat, durable delivery, audit records | Starts agent turns from time or external events |
| Long-running work | Goals, subagents, long-task state, continuation, cancellation | Supports work larger than one chat turn |
| Multimodal | Image input/generation, transcription, attachments, document readers | Handles non-text input and artifacts |
| Security | Workspace boundaries, shell sandbox, SSRF controls, allowlists/pairing, Web tokens | Constrains high-risk tools and remote entry points |
| Operations | Docker, systemd, LaunchAgent, background Gateway, health, logs, observability | Runs the personal agent as a durable service |

Nanobot's [concepts](https://github.com/HKUDS/nanobot/blob/main/docs/concepts.md) connect these pieces into one turn: a channel receives a message, the Agent builds context from session/workspace/skills/memory, the Provider drives tool calls, and the final reply returns through the original channel. Its [architecture guide](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md) further separates the channel-facing AgentLoop from the model-facing AgentRunner.

## 2. Automation is more than cron

Nanobot's [automation guide](https://github.com/HKUDS/nanobot/blob/main/docs/automations.md) distinguishes three jobs:

| Type | Trigger | Best for |
| --- | --- | --- |
| Scheduled automation | Time, interval, or cron expression | Reminders, reports, scheduled checks |
| Local trigger | A local script or external service command | CI, webhooks, generated reports |
| Heartbeat | A protected system schedule | Quiet checks that report only useful changes |

They require a running Gateway and a linked session/reply target. Reliable operation also needs durable queues, busy-session waiting, crash requeue, audit records, and at-least-once delivery. OpenKitty Light therefore documents the design instead of presenting a simple timer as a complete automation system.

## 3. Long-term memory is not the whole chat in a prompt

Nanobot's [memory guide](https://github.com/HKUDS/nanobot/blob/main/docs/memory.md) uses layers:

```text
recent session messages
        ↓ consolidate
append-only history archive
        ↓ Dream / curate
durable user and agent memory files
```

This requires compaction boundaries, cursors, atomic writes, auditability, restoration, and user deletion. OpenKitty Light's `memory_window` is only an in-process recent-message limit, not long-term memory.

## 4. What OpenKitty Light adopts

| Nanobot idea | OpenKitty Light implementation |
| --- | --- |
| A readable model/tool loop | One `Agent.Run`, with a step budget and finalization |
| Tool Registry as an authority boundary | Four safe tools with exact names and JSON object arguments |
| Many entry points reuse one runtime | Web, CLI, sync/event API, Feishu, and QQ call the same Agent |
| Skills are context, not a heavy orchestration layer | One built-in `daily-assistant/SKILL.md`, YAML-enabled and embedded in the binary |
| Session keys isolate conversations | In-memory sessions, per-session locking, bounded history |
| Runtime activity is inspectable | Trace, `/status`, `/tools`, `/skills`, and `/api/health` |
| Different user languages | Chinese/English READMEs, Web switch, bilingual Demo, same-language prompt |
| Safe defaults are features | Local bind, read-only/pure-compute tools, strict config, timeouts, bounded retries |

The `daily-assistant` skill only guides summarization, translation, polishing, action-item extraction, meeting-note organization, and short planning. It cannot send messages, edit files, or create calendar events. `datetime` and `calculator` demonstrate deterministic tools that require no external key.

## 5. What stays out of the Light runtime

| Capability | Current decision | Reason |
| --- | --- | --- |
| JSONL sessions | Possible next step | Shared foundation for cron and memory, but recovery/corruption still matter |
| Explicit user memory | Possible next step | Start with remember/list/delete before automatic extraction |
| Cron/triggers/heartbeat | Design documentation | Needs durable jobs, delivery, idempotency, timezones, and lifecycle management |
| Model presets/fallbacks | Keep one Provider | Routing adds significant configuration and failure modes |
| Shell/file writes | Excluded | Requires sandboxing, approval, path policy, and audit |
| MCP/Apps marketplace | Excluded | Requires discovery, versions, authorization, and supply-chain controls |
| Multi-agent/goals | Excluded | Turns the minimal loop into an orchestration platform |
| More channels | Excluded | Feishu and QQ already demonstrate the adapter boundary |
| Image/voice | Excluded | Adds media storage, providers, and UI lifecycle |
| Public WebUI | Excluded | No authentication, tenancy, TLS, or remote permission governance |

## 6. Recommended evolution order

1. Durable JSONL sessions and recovery.
2. Explicit remember/list/delete user memory.
3. One-time scheduled jobs, then interval/cron expressions.
4. Automatic archive consolidation, audit, and rollback.
5. Model fallback or privileged tools only after a real business requirement appears.

This keeps Nanobot's reliability lessons while preserving a codebase whose core can still be read in one or two evenings.

## 7. Official references

- [Nanobot README](https://github.com/HKUDS/nanobot)
- [Concepts](https://github.com/HKUDS/nanobot/blob/main/docs/concepts.md)
- [Architecture](https://github.com/HKUDS/nanobot/blob/main/docs/architecture.md)
- [WebUI](https://github.com/HKUDS/nanobot/blob/main/docs/webui.md)
- [Automations](https://github.com/HKUDS/nanobot/blob/main/docs/automations.md)
- [Memory](https://github.com/HKUDS/nanobot/blob/main/docs/memory.md)
- [Chat Apps](https://github.com/HKUDS/nanobot/blob/main/docs/chat-apps.md)
- [Providers and Models](https://github.com/HKUDS/nanobot/blob/main/docs/providers.md)
