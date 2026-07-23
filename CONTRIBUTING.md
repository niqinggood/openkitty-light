# Contributing

感谢你帮助 OpenKitty Light 保持清晰、可运行和可学习。

## 项目边界

- 新代码应服务于“理解最小 Agent 启动与工具调度链路”。
- 主仓库保持单 Agent、单模型运行时，以及 `weather`、`search`、`datetime`、`calculator` 四个安全工具。
- 第三方 Skill 只作为不可信 `SKILL.md` 文本加载；不要自动执行来源包中的脚本、二进制或依赖安装器。
- Channel 只保留飞书与 QQ 的文本适配器。
- 优先扩展示例接口和学习文档，不一次引入完整平台或重型基础设施。
- 总体代码长期控制在 1 万行以内；新增依赖需要说明必要性。

超出边界的想法仍然欢迎在 Issue 中讨论，也可以先作为独立示例或设计文档，而不是直接扩大核心。

## 配置变更

- 默认的 `openkitty-light-config.yaml` 必须保持免密钥可启动。
- 新配置字段需要同步更新 `docs/configuration.md` 并增加加载或校验测试。
- 示例密钥只能写成 `${ENV_VAR}`，不要提交 API Key、机器人凭据、聊天记录或内部地址。
- 配置采用严格 YAML 解析，字段命名变化应考虑兼容性和清晰的报错。
- Web 模型设置只能写入 Git 忽略的本地覆盖文件，读取接口不得返回 API Key 原文。

## 提交前

```bash
gofmt -w ./cmd ./internal ./skills
go test ./...
go vet ./...
go build ./cmd/openkitty-light
```

涉及 Web UI 时，请同时检查桌面和手机宽度，并实际完成一次发送消息的交互。修复问题时最好先补一个能复现问题的测试。

Pull Request 请简要说明：要解决的问题、为什么符合项目边界、如何验证，以及是否改变默认配置或用户界面。
