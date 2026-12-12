<div align="center">
  <img src="docs/assets/icon.svg" width="84" height="84" alt="" />
  <h1>The World</h1>
  <p><strong>ザ・ワールド！</strong> 时间，停止吧！</p>

[English](README.md) · [安装](#安装) · [采集](#采集collect) · [渲染](#渲染render)

</div>

**The World** 把一次 Git 变更做成一份离线 HTML 导览，减少 AI 编程留下的**认知债**。没参与会话的同事打开一个文件，就能看懂为什么要改、代码怎么改、哪些结果已经验证过。

## 体验交互式导览

在源码目录用 Go 1.24 或更高版本运行下面的命令。[安装 CLI](#安装) 后，在任意目录执行 `theworld demo --lang zh --open` 即可。示例随 CLI 提供，不读取当前仓库或本机会话。去掉 `--open` 可只打印离线 HTML 路径。

```sh
go run ./cmd/theworld demo --lang zh --open
```

**为什么两张卡片显示了同一张照片？** 在虚构的 `card-gallery` 图库里，上传一张海洋照后，森林卡片的预览图也变成了海洋。跟着同一个请求看修复前后的处理过程，再看为什么找不到卡片时要返回 404。

![The World 导览中的因果图，展示森林卡片从取最近上传的图片改为按卡片 ID 查找自己的预览图](docs/assets/workbench-zh.png)

<details>
<summary><strong>展开查看修复代码</strong></summary>

在「改动前」点 **看代码**，可以看到被删除的 `Latest()`。再从「改动后」打开同一站，新增的 `ByID(id)` 查询和 404 分支会高亮显示。点 **看测试** 可直接跳到回归用例。

![右侧 Git diff 抽屉展示按卡片 ID 查图的代码，以及找不到图片时返回 404 的分支](docs/assets/guided-tour-zh.png)

</details>

<details>
<summary><strong>展开查看测试结果和未覆盖的情况</strong></summary>

逐行对比同一个输入。森林卡片恢复了自己的图片，海洋卡片保持不变，无效 ID 返回 404。点 **看测试** 可以核对断言。修复前两个用例失败，修复后三个用例全部通过，尚未验证浏览器能否加载实际图片。

![输出与可靠性章节列出改动文件、通过的 go test 和 go vet 命令，以及 HTTP 测试的覆盖范围](docs/assets/verification-zh.png)

</details>

## 三步上手

1. 为你的 Coding Agent [安装 CLI 和 Skill](#安装)。
2. 改完代码后，告诉 Agent **「用 theworld 给这次改动生成一份导览」**。
3. 在浏览器里打开 HTML。完整导览可能包含所有文件差异、会话原文和命令输出，发给同事前可以[预览分享范围](#分享导览)。

**Skill** 指导 Agent 结合会话、工单和项目文档写出精简的 `guide.json`。**CLI** 只用 Go 标准库采集 Git 变更和本机会话记录，再渲染成离线网页，无需额外部署服务、模型或工单客户端。代码审查和审批仍由团队负责。

## 从方案取舍看到测试

用 `decisions` 说明哪些约束影响了选择、这样做有什么代价。用 `examples` 对比同一个输入在改动前后的结果。给同一主题下的代码站点指定唯一的 `id`，再用 `stop_id` 把解释连到实现或测试。下面节选自[中文示例导览](internal/demo/zh.json)。

```json
{
  "causal_flow": {
    "before": [{"label": "取最近上传的图片", "kind": "issue", "stop_id": "lookup"}],
    "after": [{"label": "按卡片 ID 查图", "kind": "fix", "stop_id": "lookup"}]
  },
  "decisions": [
    {"choice": "找不到卡片时返回 404", "reason": "用最新照片兜底会让失效的链接看起来仍然可用。", "tradeoff": "调用方需要处理预览不可用的情况。", "stop_id": "lookup"}
  ],
  "examples": [
    {"input": "GET /previews/missing", "before": "302 → /images/ocean.webp", "after": "404，无跳转", "stop_id": "test"}
  ],
  "tour_stops": [
    {"id": "lookup", "title": "查找卡片预览图", "file": "api/preview.go", "symbol": "Preview"},
    {"id": "test", "title": "核对无效 ID", "role": "test", "file": "api/preview_test.go", "symbol": "TestCardPreviews"}
  ]
}
```

渲染器会用 `symbol` 在补丁里定位改动，无法唯一匹配时保留完整差异并提示。引用缺失、重复或没有可读补丁时，保留文字，命令行会提示原因。流程图、方案取舍、输入输出示例和代码链接均可选。测试链接用于阅读断言，实际运行结果单独列在「验证结果」中。

## 阅读导览

- **导航**　单主题按目录跳转。多主题按 `/` 搜索主题、工单、文件或符号。窄屏默认收起侧栏，可通过左上角的按钮展开。
- **核对代码**　用方向键或 `[` 和 `]` 在站点间切换。点击面板左侧的页面、按 `Esc` 或点「关闭」即可回到原来的阅读位置。底部完整文件索引还包括未归类的改动。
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

- 省略 `--out` 时，在系统临时目录创建独立的 HTML 文件并打印绝对路径。在支持 Unix 权限的系统上，默认仅创建者可读写。
- `--out <路径>`：写到指定路径并打印绝对路径。
- `--out -`：将 HTML 输出到 stdout（不能与 `--open` 同时使用）。
- `--open`：生成后自动用系统默认浏览器打开。
- `--lang zh` / `--lang en`：覆盖页面界面语言（未指定时优先采用 `guide.json` 的 `language`，否则默认英文）。

`--check` 需要带 `snapshot_id` 的导览。它核对快照、文件和提交引用、主题匹配及流程图链接。有警告时返回非零退出码。此模式不生成 HTML，不能与 `--out` 或 `--open` 同用。

`--check` 还会提示导览中哪些主题缺少原始需求、设计依据、实际产出或验证结果。这些提示不影响退出码，有依据再补充即可。页面会标明自动补入的解释来自 Git 还是会话。

只要导览带有 `snapshot_id`，每次渲染都会在写入 HTML 前校验快照。若不匹配，先核对范围参数，再重新采集、复核讲解并更新 ID。空工作区会保持为空。未提供 ID 和范围参数时，工作区干净则依次尝试 `today` 和最近 `20` 个提交，并向标准错误输出实际使用的范围。

代码站点展示当前主题的差异，底部完整文件索引展示整个范围的差异。多个主题共用一个文件时，可以在导览中用 `key` 或 `commits` 指定主题。如果匹配得分相同，页面使用整个范围的差异。普通渲染会在标准错误中提示引用问题。

验证记录会标明来源。自动采集只计入能识别的独立检查命令，缺少明确结果的检查显示为「结果未知」。分享前请核对导览中的会话内容、命令输出和代码。

## 分享导览

把采集得到的 `snapshot_id` 写进导览，在每个主题的 `tour_stops` 中列出需要分享的文件。先预览导出清单，检查讲解和补丁，再用相同的范围参数生成页面。

```sh
theworld render --since today --in /tmp/guide.json --share --check
theworld render --since today --in /tmp/guide.json --share
```

预览会列出选中的文件并标注未跟踪文件。分享版保留导览中的讲解、示例、验证摘要、未覆盖情况，以及**选中文件在该主题下的完整补丁**。符号只控制高亮位置。请检查上下文代码和讲解中是否有敏感内容。

分享版跳过本地会话扫描，省略命令原文和输出、工单记录、提交历史、分支名、仓库名和完整文件索引。只写入 `files` 的文件不会被导出。引用失效或主题有歧义时会停止导出。同一文件涉及多个主题时，可以用 `key` 或 `commits` 选定主题。

## 开发与验证

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` 会运行 `go test -race -count=1 ./...`、`go vet ./...` 与 `go build -trimpath -o bin/theworld ./cmd/theworld`。

[MIT 许可证](LICENSE)
