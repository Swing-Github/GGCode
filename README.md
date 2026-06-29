# GGCode

GGCode 是一个运行在终端中的 AI 编程助手，支持 **Anthropic Claude** 和 **OpenAI** 等多款模型。采用 Go 语言编写，提供流畅的终端交互体验。

## 特性

- **多模型支持** — Anthropic Claude、OpenAI GPT、OpenAI-compatible API
- **流式交互** — 实时流式输出思考过程和代码生成
- **工具调用** — 文件读写、代码搜索、Bash 命令执行、Agent 委派等
- **团队协作** — 多 Agent 团队模式，Lead + Teammate 协同工作
- **Skills 技能系统** — 可扩展的技能，支持 Inline / Fork 双模式
- **自动记忆** — 跨会话持久化记忆，自动提取和召回
- **会话管理** — 会话持久化、恢复、自动压缩
- **权限控制** — 路径沙箱、规则引擎、Plan Mode
- **MCP 协议** — 支持 MCP 服务器扩展工具集
- **钩子系统** — 事件驱动的 Shell 钩子
- **远程模式** — 通过浏览器 Web UI 访问
- **沙箱执行** — OS 级命令执行沙箱

## 快速开始

### 1. 配置 Provider

编辑 `.mewcode/config.yaml` 文件：

```yaml
providers:
  - name: claude
    protocol: anthropic
    base_url: https://api.anthropic.com
    api_key: "your-api-key"
    model: claude-sonnet-4-20250514
    thinking: true

permission_mode: default
```

API Key 也支持通过环境变量设置：

```bash
export ANTHROPIC_API_KEY="your-api-key"
```

### 2. 运行

```bash
go run ./cmd/mewcode
```

多 Provider 时可选择需要的模型启动。单个 Provider 会自动进入聊天界面。

### 3. 常用命令

| 命令 | 说明 |
|------|------|
| 直接输入 | 发送消息 / 提出编程任务 |
| `/help` | 查看所有命令 |
| `/plan` | 进入 Plan Mode（只读规划） |
| `/clear` | 清空对话 |
| `/compact` | 手动压缩上下文 |
| `/resume` | 恢复之前的会话 |
| `/rewind` | 回退到历史检查点 |
| `/skills` | 查看已安装的技能 |
| `/status` | 查看当前状态 |
| `/sandbox` | 配置沙箱模式 |

### 4. 远程模式

启动 Web UI 服务：

```bash
go run ./cmd/mewcode --remote
```

默认监听 `:18888`，通过浏览器访问。

## 配置优先级

配置文件加载顺序（后加载覆盖前者）：

1. `~/.mewcode/config.yaml`
2. `.mewcode/config.yaml`
3. `.mewcode/config.local.yaml`
