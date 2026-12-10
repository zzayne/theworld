# The World

**AI 变更导览**帮助开发者按理解顺序读懂一批 AI 改动。选中一个工单、PR、模块或工作区主题，就能从用户的原始输入出发，了解 AI 记录的设计思路，再逐站打开接口、符号和文件的源码 Diff。

[English](README.md)

## 打开工作台

在本仓库使用 Go 1.24 或更高版本构建，即可打开内置的本地工作台。

```sh
make build
./bin/theworld ui --open
```

使用发布版本时，可运行 `go install github.com/zzayne/theworld/cmd/theworld@latest`，或使用 Node 18+ 执行 `npx @zzayne/theworld ui --open`。npm 启动器会下载对应平台的二进制，核对 SHA-256 后缓存到本地。

在要阅读的 Git 仓库中运行以下命令。

```sh
theworld tour                                   # 工作区，包含未跟踪文件
theworld tour --staged --format markdown         # 暂存区
theworld ui --since today --open                 # 今天的主题
theworld tour --since 7d --author me              # 自己近一周的提交
theworld tour --since 2026-12-01 --until 2026-12-08
theworld tour --commit HEAD --format json
theworld tour --commits 5
theworld tour --base main --head HEAD
theworld sessions --format json
```

`freeze` 是 `tour` 的别名。默认地址为 `http://127.0.0.1:4173`，可用 `--port` 指定端口。在干净工作区直接启动 UI 会显示近期提交。

## 阅读一个主题

![示例主题：让每张卡片加载自己的预览图](docs/assets/workbench-zh.png)

- **输入与背景**展示找到的原始指令。来源标签说明这段文字来自会话、提交、保存的笔记或 Git 推断。
- **思路与取舍**展示 AI 公开记录的解说与要点。API 和 SQL 标签可直接打开对应文件。输入、思路和要点都支持行内编辑。
- **产出导览**为离线导览选择最多六站。从接口或数据结构开始，接着读实现与视图，再看配置、测试和文档。点击站点可查看其角色、变更符号和 Unified Diff。用方向键或 `[`、`]` 翻站，按 Esc 关闭抽屉。
- **AI 轮次轨迹**按时间正序展示最多六个匹配轮次，保留各轮的输入、思路、改动文件与已有命令输出。文件芯片优先展示轮次关联提交的 Diff，如 Git 中缺少该提交，则展示当前范围的 Diff。底部可展开完整 Git 提交与文件索引，以及会话执行记录。

![预览卡片主题第一站的源码 Diff](docs/assets/guided-tour-zh.png)

## 本地上下文与 AI 解说

Git 分析与会话匹配均可离线使用。Codex 日志来自 `$CODEX_HOME/sessions`（默认 `~/.codex/sessions`），Claude Code 来自 `~/.claude/projects`，Antigravity 来自 `~/.gemini/antigravity/brain`。工具依据仓库与工作树身份、提交哈希、工单、改动文件和时间关联轮次。只读 Git 数据时可传 `--no-sessions`，或设置 `THEWORLD_NO_SESSIONS=1`。

在主题右侧的 **AI 导览解说** 中选择 **Codex**、**Claude Code** 或 **API**，点击 **生成解说**。所选引擎会收到主题、匹配轮次及最多六个核心文件的 Diff 片段，生成标题、输入背景、思路要点和导览站点。笔记保存在 Git 公共目录的 `theworld/dossiers.json`（通常是 `.git/theworld/dossiers.json`），同一仓库的多个工作树可共享。

本机 CLI 使用已有登录状态，可通过 `THEWORLD_CODEX_BIN` 或 `THEWORLD_CLAUDE_BIN` 指定路径。OpenAI 兼容 API 可配置 `THEWORLD_AI_URL`、`THEWORLD_AI_MODEL`，需要密钥时设置 `THEWORLD_AI_KEY` 或 `OPENAI_API_KEY`。单独使用 `theworld tour --ai` 会基于分层与变更数量生成简短架构摘要。

## 外部工单 MCP 接入

在工作台打开 **外部 MCP**，新增连接器，点击 **探测工具** 并选择工单查询工具，再用一个已知工单号 **试查工单**，确认后保存。打开含有匹配工单号的主题时，工作台会在后台补拉缺失的工单。Markdown 导出和 AI 导览解说都会使用已关联的工单上下文。

也可直接编辑 `~/.config/theworld/connectors.json`。将示例中的服务地址和工具名替换为实际值，并在启动 The World 的环境中设置 `TRACKER_TOKEN`。

```json
{
  "connectors": [{
    "id": "tracker",
    "name": "Issue tracker",
    "enabled": true,
    "transport": "http",
    "url": "https://tracker.example.com/mcp",
    "headers": { "Authorization": "Bearer ${TRACKER_TOKEN}" },
    "tool": "get_issue",
    "arguments": { "key": "{{ticket}}" }
  }]
}
```

`{{ticket}}` 会替换为识别到的工单号，例如 `ENG-42`。其他编号格式可用 `ticket_pattern` 指定正则。在 `<git-common-dir>/theworld/connectors.json` 中配置同一 ID，可覆盖全局连接器。

```sh
theworld connectors list
theworld connectors discover tracker
theworld connectors test tracker ENG-42
theworld tour --fetch-tickets --format json
```

`tour`、`freeze` 和 `ui` 均支持 `--fetch-tickets`，用于补拉所选 Git 范围内尚未缓存的工单。后续导览会复用 `<git-common-dir>/theworld/tickets.json`。要更新缓存，可在对应主题中点击 **刷新工单**。

## Agent 接入

```sh
theworld mcp install --client codex
theworld skill install --client codex
theworld skill print
```

使用 `--dry-run` 可预览安装，省略 `--client` 可为检测到的客户端安装。`theworld mcp` 启动标准输入输出服务。

| MCP 工具 | 返回内容 |
| --- | --- |
| `theworld_tour` | 指定工作区、暂存区、提交或范围的 Markdown / JSON 导览 |
| `theworld_record_guide` | 保存或润色主题的背景、思路、要点、站点、文件与提交 |
| `theworld_file_diff` | 单个文件的 Unified Diff、分层、符号、API 和 Schema 变更 |

通过 `dir` 指定仓库路径，读取文件时沿用主题的 Git 范围。内置 Skill 提供编写变更导览的协作规范。

## 开发验证

```sh
make check
(cd npm && npm test)
```

[MIT 许可证](LICENSE)
