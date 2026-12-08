<div align="center">
  <img src="docs/assets/icon.svg" width="84" height="84" alt="The World" />
  <h1>The World</h1>
  <p><strong>在失控的 AI 编程变更前按下时间暂停。<br/>按变更主题审查、自动还原 Agent 上下文、执行定向单测验收，重新掌握代码库控制权。</strong></p>

  <p>
    <img src="https://img.shields.io/badge/version-v0.1.0-171715?style=flat-square" alt="v0.1.0" />
    <img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24+" />
    <img src="https://img.shields.io/badge/dependencies-zero-15803D?style=flat-square" alt="零外部 Go 依赖" />
    <img src="https://img.shields.io/badge/license-MIT-52524E?style=flat-square" alt="MIT License" />
  </p>

  <p><a href="README.md">English</a> &nbsp;·&nbsp; <strong>简体中文</strong></p>
</div>

---

当 AI 编程助手在几分钟内改动几十个文件，直接逐行翻看 Git Diff 极易迷失重点。**The World** 将 Git 变更快照自动归类为**变更主题**（按工单号 / PR / 模块聚合），自动检索本机 **Codex / Claude Code / Antigravity** 会话还原原始需求与修改思路，支持一键运行**本主题定向单测**，并提供极简编辑风格本地工作台与右侧滑出的 **代码导览抽屉**——全部打包在单个零依赖的 Go 二进制文件中。

<p align="center">
  <img src="docs/assets/workbench-zh.png" alt="The World — 变更主题审查工作台" width="100%" />
  <br/>
  <sub><strong>变更主题审查工作台</strong> — 左侧固定主题队列与状态筛选，主文档区聚焦原始需求、修改思路、双引擎本地 AI 提炼（Codex / Claude Code）与高辨识度单测验收条，支持顶部一键切换中/英文界面。</sub>
</p>

<p align="center">
  <img src="docs/assets/guided-tour-zh.png" alt="The World — 关键代码导览抽屉" width="100%" />
  <br/>
  <sub><strong>右侧滑出代码导览抽屉</strong> — 点击关键代码节点即可在当前文档上下文旁展开审查要点、变更符号与源码差异。</sub>
</p>

---

## 核心特性

- **按主题组织的编辑式审查文档**：自动按 Ticket / PR（如 `ENG-1042`、`#2048`）、Conventional Commit Scope 或模块聚合提交，每个主题清晰呈现 4 个核心要素：**原始需求**、**修改思路**、**验收方式与结果**、**关键代码导览**。
- **自动还原本地 Agent 会话**：只读扫描本机 **Codex**（`~/.codex/sessions`）、**Claude Code**（`~/.claude/projects`）与 **Antigravity**（`~/.gemini/antigravity/brain`）会话记录——支持 linked / archived Git worktree 与远端仓库匹配——自动提取用户原始指令、修改结论以及会话中已跑过的验证命令。
- **双引擎本地 AI 提炼**：在任意主题内可直接选择本机已登录的 **Codex** 或 **Claude Code**（亦可选配 OpenAI 兼容 API），点击 **AI 提炼** 基于提交记录、核心 Diff 片段与本地会话生成结构化修改思路与代码导览；严禁编造虚假的“验收通过”状态。
- **本主题定向单测验收**：自动识别当前主题改动涉及的 Go / Node / Swift 测试包与具体测试函数（如 `go test -v ./pkg -run "^(TestA|TestB)$"`），一键实测，展示醒目的绿色/红色验收条并将结果持久化到 `.git/theworld/dossiers.json`。
- **单二进制、本地优先、零外部依赖**：纯 Go 标准库构建并内嵌全部 Web 资源，启用严格 CSP（`default-src 'self'`），无第三方 CDN 请求，默认完全离线运行。

---

## 安装

### 通过 npx 免安装直接运行（Node 18+）

```sh
npx @zzayne/theworld ui --since today --open
npx @zzayne/theworld freeze --since today
```

npm 包装器会自动从 GitHub Releases 下载对应平台的预编译二进制，通过 `checksums.txt` 校验 SHA-256，并缓存到本地 `~/.cache/theworld`。所有下载提示均输出到 `stderr`，确保 `--format json` 和 `mcp` 的 `stdout` 保持干净。

### Go 安装（Go 1.24+）

```sh
go install github.com/zzayne/theworld/cmd/theworld@latest
theworld version
```

或从源码本地编译：

```sh
git clone https://github.com/zzayne/theworld.git
cd theworld
make build
./bin/theworld version
```

---

## 快速开始

在任意 Git 仓库根目录下执行：

```sh
# 打开本地审查工作台，查看今天的全部变更主题（默认 http://127.0.0.1:4173）
theworld ui --since today --open

# 冻结当前工作区改动（HEAD 对比工作区，包含未跟踪文件）
theworld freeze

# 按时间窗口或作者审查提交
theworld freeze --since yesterday
theworld freeze --since 7d --author me
theworld ui --since 2026-12-01 --until 2026-12-08

# 对暂存区执行风险门禁检查（适合 CI / pre-commit）
theworld check --staged --fail-on high

# 审查指定单个提交、最近 N 个提交或分支区间
theworld freeze --commit <hash>
theworld freeze --commits 5 --format json
theworld freeze --base main --head HEAD --format markdown

# 诊断当前仓库匹配到的本机 Agent 会话
theworld sessions --format json
```

日期参数按本地时区计算并包含结束当天；`--author me` 会自动匹配当前 Git 配置的邮箱（回退到用户名）。在工作台顶部工具栏中也可以随时切换时间范围、作者或点击刷新重新冻结。

### 风险评分与退出码

确定性分析引擎满分 **100**，按 `critical` / `high` / `medium` / `low` 风险依次扣 **35 / 18 / 8 / 2** 分（最低 0 分）：

- 存在任意 `critical` 风险或门禁执行失败时结论为 **`HOLD`**（门禁失败分数封顶 65）。
- 存在其他风险时结论为 **`REVIEW_REQUIRED`**；无风险为 **`CLEAR`**。
- 退出码：`0` 正常通过，`1` 执行错误或门禁失败，`2` 命中 `--fail-on` 指定风险等级。

---

## 本地 Agent 会话采集与隐私控制

The World 默认以只读方式匹配本机已有的 Agent 会话文件，用于补充每个主题的原始需求、修改思路与实测记录：

| Agent | 默认读取路径 |
| --- | --- |
| **Codex** | 已设置 `CODEX_HOME` 时使用 `$CODEX_HOME/sessions`，默认使用 `~/.codex/sessions` |
| **Claude Code** | `~/.claude/projects` |
| **Antigravity** | `~/.gemini/antigravity/brain/*/.system_generated/logs/transcript.jsonl` |

- 支持 `git worktree list` 关联目录、已归档 worktree 及标准化 `origin` 仓库地址匹配。
- 自动过滤 `<system-reminder>` 等系统注入标签，跳过无意义短回复，并对常见密钥/Token 做脱敏处理。
- 可随时通过 `--no-sessions` 或环境变量 `THEWORLD_NO_SESSIONS=1` 关闭采集。
- 运行 `theworld sessions --format json` 可核对匹配结果。包含轮次边界的 Codex 日志会同时返回 session ID 和 `turn_id`。每轮分别保留用户需求、助手公开说明、修改文件和验证记录。Codex Desktop 的命令事件按进程退出码及实际工作目录归集。

---

## 双引擎 AI 提炼

核心静态分析完全离线完成。当某个主题跨多个提交、需要快速提炼清晰的修改思路时：

1. **在工作台内一键提炼**：点击 **AI 提炼** 旁的引擎下拉框，在 **Codex** 与 **Claude Code** 之间自由切换（自动检测本机 CLI 登录态，选择结果持久化到浏览器 `localStorage`）。
   - 如 CLI 不在默认 `PATH`，可通过 `THEWORLD_CODEX_BIN` 或 `THEWORLD_CLAUDE_BIN` 指定路径。
   - 提炼结果会保存在本地主题档案中，不会覆盖你已标记的审查结论，也不会在缺少实测时伪造“验收通过”。
2. **可选 API 架构摘要（`theworld freeze --ai`）**：仅发送分层统计和规则发现摘要（不含路径、Diff 和日志）至 OpenAI 兼容接口，支持 `THEWORLD_AI_URL`、`THEWORLD_AI_MODEL` 与 `THEWORLD_AI_KEY`（默认回退 `OPENAI_API_KEY`）。

---

## 定向验收与仓库策略配置

- **本主题定向单测**：在主题文档的验收区点击 **运行本主题单测**（`POST /api/themes/verify`），仅运行该主题改动关联的测试函数（支持 Go、Node、Swift），并把真实输出保存到 `.git/theworld/dossiers.json`。
- **仓库级门禁配置**：运行 `theworld freeze --run-gates`，或使用 `theworld init` 生成 `.theworld.json`：

```json
{
  "gates": [
    { "name": "Go vet", "command": ["go", "vet", "./..."] },
    { "name": "Go test", "command": ["go", "test", "-race", "./..."] }
  ],
  "ignore_paths": ["vendor/", "dist/"],
  "max_files": 15,
  "max_lines": 600
}
```

所有命令均直接通过参数数组执行（不经由 Shell 拼接），单条命令限时 2 分钟，并保留最后 8 KiB 的合并日志输出。

---

## Agent 集成（MCP + Skill）

两条命令即可将 The World 注册为 Claude Code、Codex、Cursor 或 Antigravity 的 MCP 工具与 Review Skill：

```sh
theworld mcp install
theworld skill install
```

支持 `--dry-run` 预览变更、`--client claude|codex|cursor|antigravity` 指定客户端，以及 `theworld skill print` 查看内置 Skill 规范。

Stdio MCP 入口为 `theworld mcp`（别名 `theworld mcp serve`），提供以下 5 个工具：

| MCP 工具 | 用途 |
| --- | --- |
| `theworld_freeze` | 冻结工作区、暂存区、时间窗口（`since`/`until`/`author`）或提交区间，输出 Markdown 或 JSON 报告。 |
| `theworld_record_dossier` | 将某个主题的原始需求、修改思路、验收方式与实测结果写入 `.git/theworld/dossiers.json`。 |
| `theworld_file_diff` | 获取单个文件的 Unified Diff、架构分层、变更符号以及针对性审查问题。 |
| `theworld_run_gates` | 在目标仓库执行验证门禁并返回结构化 JSON 结果。 |
| `theworld_init` | 为仓库生成包含自动探测门禁的初始 `.theworld.json` 策略文件。 |

---

## 架构与本地开发

| 包路径 | 职责 |
| --- | --- |
| `cmd/theworld` | CLI 子命令、参数解析、终端报告输出与退出码 |
| `internal/gitdiff` | Git 快照采集、NUL 分隔文件统计、Unified Hunk 及符号/路由/Schema 变更解析 |
| `internal/analyzer` | 架构分层矩阵、阅读顺序、主题归类、风险规则与评分模型 |
| `internal/sessions` | Codex / Claude Code / Antigravity 本地只读会话采集与脱敏 |
| `internal/dossier` | 持久化主题档案存储（位于 Git 公共目录 `theworld/dossiers.json`） |
| `internal/gates` | 主题定向测试目标探测、仓库门禁识别与限时执行 |
| `internal/ai` | 本地 CLI（`codex` / `claude`）主题提炼与可选元数据 API 摘要 |
| `internal/ui` | 内嵌编辑风格本地工作台与 Loopback HTTP API |
| `internal/mcp` | Stdio MCP 协议服务与工具实现 |
| `internal/integrate` | 多客户端 MCP 与 Skill 自动安装器 |
| `internal/policy` | `.theworld.json` 策略解析、忽略路径与阈值配置 |

运行完整测试与静态检查：

```sh
make check
(cd npm && npm test)
```

---

<p align="center">
  <a href="LICENSE">MIT License</a> &nbsp;·&nbsp; Built by <a href="https://github.com/zzayne">Zayne Zhang</a>
</p>
