# The World

**The World** 把一段 Git 变更做成一份单文件、完全离线的 HTML 导览，用来偿还 AI 编程带来的**认知债（Cognitive Debt）**。

它不是代码审查工具，也不是审批 Gate。没参与那次 AI 会话的同事（或几天后的你自己），打开这份页面只需看清三件事：

1. **为什么变更** — 真实触发输入、用户痛点、工单或文档背景。
2. **AI 的思路与核心思想** — 一句话直觉、问题如何发生与改动如何截断、设计取舍，以及顺着思路编排的代码导览。
3. **输出有没有、输出是否可靠** — 具体产出了什么，哪些检查是真正跑过的，还有哪些未覆盖边界。没跑过的验证绝不写成通过。

**Skill + CLI 协作架构：**
- **Coding Agent + Skill**：调用 CLI 采集变更事实后，主动从**当前会话、工单 MCP、知识库/记忆 MCP 与本地文档**拉取真实上下文（绝不只对着代码 diff 看图说话），把来龙去脉写成一份精简的 `guide.json`。
- **`theworld` CLI**：纯 Go 标准库，零外部依赖；只负责 `collect`（采集 Git 与本地会话事实）和 `render`（将 `guide.json` 与真实 Unified Diff 打包成单个离线 HTML）。不内置 Web 服务、模型或工单客户端，也不在用户仓库里留脏文件。

[English](README.md)

## 三步上手

1. 安装 `theworld` CLI 和对应的 Agent Skill（支持 Claude Code、Codex、Cursor、Antigravity、Grok 等）。
2. 在仓库里完成修改后，对你的 Coding Agent 说：**「用 theworld 给这次改动生成一份导览」**。
3. Agent 自动执行 `collect` → 拉取会话/工单/知识库上下文 → 写出 `guide.json` → `render --open`，在浏览器里直接打开离线 HTML 导览。

## 表达规范与解释机制

导览的目标是 Diátaxis 里的 **Explanation**（让人看懂 *为什么*），不是罗列函数和分支的 Reference。内置 Skill 约束 Agent 遵循一套直接、克制的工程师表达规范：

- **死扣主线，拒绝偏题。** 顶部 `summary` 限 1–2 句，直接回答标题或核心问题（根因 + 解法）；不把 commit hash、测试样本数或次要副产物塞进总览抢戏。
- **一句话讲懂（`plain_idea`）。** 用 10 秒同事口语点透「根因 + 解法」：保留通用工程词（如超时、幂等、缓存），去掉内部符号名，**拒绝**空洞的儿童比喻。
- **克制的自然因果（`core_idea`）。** 1–2 短段（中文 80–140 字 / 英文 60–100 词）：先讲清触发问题的工程机制，再按「收口位置 + 处理规则 + 覆盖范围」写清方案；不写教科书底层原理科普、不用反问句开场、拒绝电报体碎片与翻译腔，外部黑盒边界顺手放进括号。
- **原生 Before → After 因果流图（`causal_flow`）。** 排障、重构或非直观机制用纯 HTML + 内联 SVG 画出改动前后的因果链路，零 CDN，窄屏自动纵向排布。
- **Proof of Work（诚实证据）。** `reliability` 只记录真实执行过或日志里存在的检查命令；次要观测和边界如实记录在「输出与可靠性」里，缺证据就保持空缺。

`plain_idea` 和 `causal_flow` 都是可选字段，旧版 `guide.json` 照常渲染。

## 离线页面特性

- **单文件零外链**：导览叙述、真实 Unified Diff、样式与脚本全部内嵌在一个 HTML 中，无需后端服务，不加载任何 CDN，发给同事离线双击即可打开。
- **自适应左侧导航**：单主题导览展示「导览目录」（直达三大章节、代码站点与底部参考索引）；多主题导览展示主题列表与实时搜索。
- **Worktree 友好顶部栏**：自动识别真实仓库名（兼容 `git worktree`），去重展示分支与范围，时间按本地时区展示；右上角支持一键复制导览与中/英文界面切换。
- **不干扰主线的分层阅读**：三大主章节居中呈现；多轮会话记录收在「思路」末尾折叠块，Git 提交和完整文件索引（含未归类文件）收在页面底部折叠块。
- **右侧 Diff 抽屉**：点击任一代码站点展开真实 Unified Diff 与变更符号，支持方向键 / `[` `]` 翻站、`Esc` 关闭。

## 安装

使用 Go 1.24 或更高版本从源码构建：

```sh
make build
./bin/theworld version
```

也可以通过 Go 或 npm 安装 / 直接运行：

```sh
go install github.com/zzayne/theworld/cmd/theworld@latest
npx @zzayne/theworld version
```

npm 启动器（Node 18+）会自动下载对应平台的预编译二进制，核对 SHA-256 后缓存到本地。

安装 Agent Skill：

```sh
theworld skill install                  # 自动探测已安装的所有客户端
theworld skill install --client codex
theworld skill install --client grok
theworld skill print                    # 查看内置 SKILL.md 原文
```

`--client` 支持 `claude`、`codex`、`cursor`、`antigravity`、`grok`、`agents` 或默认的 `all`。加上 `--dry-run` 只打印目标路径不写入。`all` 会按配置目录自动探测已安装客户端（例如 Grok 通过 `~/.grok` 识别并写到 `~/.grok/skills/theworld/SKILL.md`）。

## 采集（`collect`）

`collect` 默认输出紧凑 JSON，省略大段 diff 文本，避免撑爆 Agent 上下文。

```sh
theworld collect
theworld collect --staged
theworld collect --since today --author me
theworld collect --since 7d
theworld collect --since 2026-12-01 --until 2026-12-08
theworld collect --base main --head HEAD
theworld collect --commit HEAD
theworld collect --commits 5
theworld collect --file api/webhook.go
theworld collect --with-diff
theworld collect --format markdown
theworld sessions
```

输出包含仓库信息、变更范围、文件清单（分层、变更符号、增删行）、提交记录、API 与 SQL 变更、识别出的工单号、匹配到的本机会话轮次（Codex、Claude Code、Antigravity）、测试文件、执行日志，以及离线主题骨架。`--file` 只返回单个文件并附上它的 diff；`--no-sessions` 可跳过本机会话扫描。

## 渲染（`render`）

`render` 按同一段 Git 范围重新校验事实，并写出单个自包含 HTML 文件。用 `--in` 传入 Agent 生成的 `guide.json`；不传 `--in` 时，页面使用离线分析骨架直接渲染。

```sh
theworld render --since today --in /tmp/guide.json --open
theworld render --commits 5 --out tour.html
theworld render --since today --out -
```

- 不传 `--out`：在系统临时目录写入 `theworld-<仓库名>-<时间戳>.html`，并把绝对路径输出到 stdout（不污染项目工作区）。
- `--out <路径>`：写到指定路径并打印绝对路径。
- `--out -`：将 HTML 输出到 stdout（不能与 `--open` 同时使用）。
- `--open`：生成后自动用系统默认浏览器打开。
- `--lang zh` / `--lang en`：覆盖页面界面语言（未指定时优先采用 `guide.json` 的 `language`，否则默认英文）。

工作区干净且未传范围参数时，`render` 会依次回退到 `today` 和最近 `20` 个提交，避免打开空白页。Guide 未归类的改动文件仍保留在底部完整文件索引中；未提供产出或可靠性字段时，页面自动用观测到的改动文件、测试路径与记录命令兜底，并在缺失时明确说明。

## 开发与验证

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` 会运行 `go test -race -count=1 ./...`、`go vet ./...` 与 `go build -trimpath -o bin/theworld ./cmd/theworld`。

[MIT 许可证](LICENSE)
