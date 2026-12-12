# The World

[English](README.md) · [安装](#安装) · [采集](#采集collect) · [渲染](#渲染render)

**The World** 把一次 Git 变更做成一份离线 HTML 导览，减少 AI 编程留下的**认知债**。没参与会话的同事打开一个文件，就能看懂为什么要改、代码怎么改、哪些结果已经验证过。

## 用三张图看一次修复

**为什么两张卡片显示了同一张照片？** 在示例项目 `card-gallery` 里，上传一张海洋照后，森林卡片的预览图也变成了海洋。下图对比了同一个请求在修复前后的处理过程。

![The World 导览中的因果图，展示森林卡片从取最近上传的图片改为按卡片 ID 查找自己的预览图](docs/assets/workbench-zh.png)

<details>
<summary><strong>展开查看修复代码</strong></summary>

在「改动前」点 **看代码**，可以看到被删除的 `Latest()`。再从「改动后」打开同一站，新增的 `ByID(id)` 查询和 404 分支会高亮显示。点 **看测试** 可直接跳到回归用例。

![右侧 Git diff 抽屉展示按卡片 ID 查图的代码，以及找不到图片时返回 404 的分支](docs/assets/guided-tour-zh.png)

</details>

<details>
<summary><strong>展开查看测试结果和未覆盖的情况</strong></summary>

修复前有两个用例失败，修复后三个用例全部通过。测试核对了两张卡片的跳转地址和无效 ID 的 404 响应，尚未验证浏览器能否加载实际图片。

![输出与可靠性章节列出改动文件、通过的 go test 和 go vet 命令，以及 HTTP 测试的覆盖范围](docs/assets/verification-zh.png)

</details>

## 三步上手

1. 为你的 Coding Agent [安装 CLI 和 Skill](#安装)。
2. 改完代码后，告诉 Agent **「用 theworld 给这次改动生成一份导览」**。
3. 用浏览器打开生成的 HTML，或直接把文件发给同事。讲解、代码差异和验证记录都在里面。

**Skill** 指导 Agent 结合会话、工单和项目文档写出精简的 `guide.json`。**CLI** 只用 Go 标准库采集 Git 变更和本机会话记录，再渲染成离线网页，无需额外部署服务、模型或工单客户端。代码审查和审批仍由团队负责。

## 从因果图跳到代码

给同一主题下的代码站点指定唯一的 `id`，再用流程节点的 `stop_id` 引用它。下面是示例中 `guide.json` 的一个主题片段。

```json
{
  "causal_flow": {
    "before": [{"label": "取最近上传的图片", "kind": "issue", "stop_id": "lookup"}],
    "after": [{"label": "按卡片 ID 查图", "kind": "fix", "stop_id": "lookup"}]
  },
  "tour_stops": [
    {"id": "lookup", "title": "查找卡片预览图", "file": "api/preview.go", "symbol": "Preview"}
  ]
}
```

站点顺序可以调整。渲染器会用 `symbol` 在补丁里定位改动，无法唯一匹配时保留完整差异并提示。引用缺失、重复或没有可读补丁时，节点保留为文字，命令行会提示原因。两个字段均可选，旧导览仍可使用。

## 阅读导览

- **导航**　单主题按目录跳转。多主题按 `/` 搜索主题、工单、文件或符号。窄屏默认收起侧栏，可通过左上角的按钮展开。
- **核对代码**　用方向键或 `[` 和 `]` 在站点间切换，按 `Esc` 关闭差异。底部完整文件索引还包括未归类的改动。
- **检查结果**　「输出与可靠性」列出改动文件、实际执行的检查和未覆盖的情况。会话记录与 Git 提交按需展开。

编写导览时，`summary` 概括根因和解法，`plain_idea` 用一句话讲清思路，`core_idea` 解释机制和影响范围。把实际验证和已知限制写进 `reliability`。完整的 `guide.json` 示例见 [theworld Skill](skills/theworld/SKILL.md)。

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

输出包含变更范围、文件和符号、增删行、提交、API 与 SQL 变更、工单号、测试文件和主题草稿。

- 用 `--file` 查看某个文件时，保留原来的范围参数，例如 `theworld collect --commits 5 --file README.md`。补丁和分层统计都只覆盖该文件。
- `--author me` 精确匹配 Git 配置的邮箱，未配置邮箱时匹配姓名。如果筛选出的提交无法用一对端点表示，范围会标为 `per-commit changes`，增删行按提交累计。
- 默认会匹配 Codex、Claude Code 和 Antigravity 的本地记录。仅靠文件重合匹配时，会话与提交的时间差须在 24 小时内，工作区变更则以当前时间为准。要跳过本地扫描，给 `collect` 和 `render` 都加上 `--no-sessions`。

## 渲染（`render`）

`render` 重新读取同一段 Git 范围，生成一份独立的离线 HTML。用 `--in` 传入 Agent 编写的 `guide.json`。省略 `--in` 时，CLI 直接用离线分析结果生成页面。

要确保讲解和代码对应，把完整 `collect` JSON 顶层的 `snapshot_id` 原样复制到 `guide.json` 顶层。两份文件都放在工作区外，避免被当成新增文件。用 `--file` 单独查看文件时不会返回这个字段。快照覆盖所选的 Git 范围和补丁，工作区模式还包括未跟踪文件。会话记录和 `--with-diff` 不影响快照。

```sh
theworld collect --since today > /tmp/changes.json
# 根据采集结果编写 /tmp/guide.json，保留顶层 snapshot_id
theworld render --since today --in /tmp/guide.json --check
theworld render --since today --in /tmp/guide.json --open
theworld render --commits 5 --out tour.html
theworld render --since today --out -
```

- 不传 `--out`：在系统临时目录写入 `theworld-<仓库名>-<时间戳>.html`，并把绝对路径输出到 stdout（不污染项目工作区）。
- `--out <路径>`：写到指定路径并打印绝对路径。
- `--out -`：将 HTML 输出到 stdout（不能与 `--open` 同时使用）。
- `--open`：生成后自动用系统默认浏览器打开。
- `--lang zh` / `--lang en`：覆盖页面界面语言（未指定时优先采用 `guide.json` 的 `language`，否则默认英文）。

`--check` 需要带 `snapshot_id` 的导览。它核对快照、文件和提交引用、主题匹配及流程图链接。有警告时返回非零退出码。此模式不生成 HTML，不能与 `--out` 或 `--open` 同用。

只要导览带有 `snapshot_id`，每次渲染都会在写入 HTML 前校验快照。若不匹配，先核对范围参数，再重新采集、复核讲解并更新 ID。空工作区会保持为空。未提供 ID 和范围参数时，工作区干净则依次尝试 `today` 和最近 `20` 个提交，并向标准错误输出实际使用的范围。

代码站点展示当前主题的差异，底部完整文件索引展示整个范围的差异。多个主题共用一个文件时，可以在导览中用 `key` 或 `commits` 指定主题。如果匹配得分相同，页面使用整个范围的差异。普通渲染会在标准错误中提示引用问题。

验证记录会标明来源。自动采集只计入能识别的独立检查命令，缺少明确结果的检查显示为「结果未知」。分享前请核对导览中的会话内容、命令输出和代码。

## 开发与验证

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` 会运行 `go test -race -count=1 ./...`、`go vet ./...` 与 `go build -trimpath -o bin/theworld ./cmd/theworld`。

[MIT 许可证](LICENSE)
