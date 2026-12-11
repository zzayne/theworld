# AGENTS.md

The World lowers **cognitive debt**: it turns a Git change into one offline HTML walkthrough a teammate can follow without having been in the session. It is not a code review, and it is not an approval gate.

后续维护这个仓库的 Agent 与贡献者遵守同一套边界和同一套表达机制。

## 仓库在做什么

读者打开页面后要能回答三件事：

1. **为什么变更** — 真实输入、触发条件、用户痛点或工单背景。
2. **AI 的思路与核心思想** — 核心设计、为什么选这条路，以及顺着这个想法读代码。
3. **输出有没有、输出是否可靠** — 具体产物，加上真实跑过的验证和未覆盖边界。

叙述由 Agent 写成 `guide.json`。`theworld` CLI 只采集 Git 事实并渲染 HTML。

## 边界与约束

- **Skill + CLI。** Skill 规定怎么写导览；CLI 负责 `collect` / `render`。不要把统一 diff 贴进 guide。CLI 不内置 Web 服务、模型或工单客户端。
- **纯 Go 标准库。** 运行时不引入第三方 Go 依赖。
- **单文件、零外链。** 渲染结果是一份离线 HTML，样式和脚本内嵌。不要加 CDN、Mermaid 或任何外部脚本。
- **工作区不落脏文件。** 未指定 `--out` 时，HTML 写到系统临时目录。不要为了渲染把导览产物留在用户仓库里。
- **缺证据就保持空缺。** 没跑过的检查不能写成通过。旧 `guide.json` 缺新字段时照常渲染，不报错，也不画出空卡片。

## 导览表达与解释机制

导览是 Diátaxis 里的 **Explanation**（讲懂为什么），不是 Reference（列函数、分支、文件）。禁止 Caveman 电报体：只堆事实碎片、不交代为什么 A 会导致 B。

- **死扣主线，不偏题。** 顶部 `summary` 限 1–2 句，直接回答标题或核心问题（根因 + 解法）；不塞 commit hash、测试样本数或次要副产物（如顺带延迟降低/体积变小），这类事实统一归入 `03 · 输出与可靠性`。
- **一句话讲懂（`plain_idea`）。** 用 1 句 10 秒同事口语点透「根因 + 解法」：保留通用工程词（如超时、幂等、缓存、16 位 PNG），去掉内部类型/函数名，**禁止**为了避开术语写成空洞的儿童比喻。
- **克制的自然因果（`core_idea`）。** `plain_idea` 已经承担了结论先行，`core_idea` 不再倒装或复述，控制在 **1–2 短段（中文 80–140 字 / 英文 60–100 词）**：
  - 第一段讲**工程机制**（不写教科书底层原理科普、不写反问句开场）；若涉及黑盒外部系统，用半句括号交代观测边界，不单起长段免责说明。
  - 第二段按「**收口位置 + 分类处理规则 + 覆盖范围**」一句话写清方案。
- **地道自然语言。** 写中文时用顺耳的短句和工程师日常口语，禁止英译中翻译腔与 Caveman 电报体。
- **原生 Before → After 因果流图（`causal_flow`）。** 排障、重构或非直观机制用 `before` / `after` 展示步骤链路，步骤含 `label`、可选 `detail`、可选 `kind`（`normal` | `issue` | `fix`）。两条链都空时丢掉整个结构，不渲染空壳。箭头是内联 SVG，窄屏改为向下，不产生横向滚动条。
- **Proof of Work。** `reliability` 只记录实际跑过或会话里真实出现的命令，绝不编造通过；缺证据就保持空缺。

写作细则与 `guide.json` 字段以 [`skills/theworld/SKILL.md`](skills/theworld/SKILL.md) 为准。

## 验证

```sh
node --check internal/render/assets/viewer.js
make check
(cd npm && npm test)
```

`make check` 会执行 `go test -race -count=1 ./...`、`go vet ./...`，以及 `go build -trimpath -o bin/theworld ./cmd/theworld`。
