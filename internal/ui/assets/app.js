(() => {
  function detectInitialLang() {
    const q = new URLSearchParams(window.location.search).get("lang");
    if (q === "en" || q === "zh") return q;
    const saved = localStorage.getItem("theworld_lang");
    if (saved === "en" || saved === "zh") return saved;
    return (navigator.language || "").toLowerCase().startsWith("zh") ? "zh" : "en";
  }

  const state = {
    lang: detectInitialLang(),
    report: null,
    history: null,
    selectedKey: "",
    filterStatus: "all",
    search: "",
    editingSection: null,
    drawerOpen: false,
    drawerStops: [],
    drawerIndex: 0,
    mobileDetail: false,
    busy: false,
  };

  const I18N = {
    zh: {
      pageTitle: "The World — 变更主题监理台",
      langToggle: "EN",
      refresh: "刷新",
      refreshTitle: "重新读取当前范围",
      recordTheme: "记录主题",
      copyBrief: "复制汇报",
      themesTitle: "变更主题",
      searchPlaceholder: "筛选主题或编号",
      prevStop: "上一站",
      nextStop: "下一站",
      newThemeTitle: "记录新的变更主题",
      cancel: "取消",
      save: "保存",
      edit: "编辑",
      fieldKey: "编号 / 模块",
      fieldKeyPlaceholder: "如 ENG-1042",
      fieldTitle: "主题标题 *",
      fieldTitlePlaceholder: "一句话说清这次做了什么",
      fieldReqPlaceholder: "背景与验收目标",
      fieldAppPlaceholder: "核心改法与架构取舍",
      fieldVerPlaceholder: "怎么验的、结果如何、还有什么边界未验",
      saveTheme: "保存主题",
      scopeWorking: "工作区变更",
      scopeToday: "今天",
      scope7d: "近 7 天",
      scope30d: "近 30 天",
      scopeCommits: (n) => `最近 ${n} 提交`,
      scopeCustom: "自定义范围",
      allAuthors: "全部作者",
      onlyMe: "只看我的",
      filterAll: "全部",
      filterPending: "待验收",
      filterApproved: "已通过",
      filterChanges: "需修改",
      progressSummary: (done, total) => `已把关 ${done}/${total}`,
      emptyFiltered: "当前筛选下暂无主题",
      emptyScope: "当前范围暂无变更主题",
      resetFilters: "重置筛选",
      view7d: "查看近 7 天",
      missingReqBadge: "缺需求",
      commitsCount: (n) => `${n} 个提交`,
      filesCount: (n) => `${n} 个文件`,
      docEmpty: "请选择左侧一个变更主题，或切换上方时间范围。",
      backToList: "← 返回主题列表",
      approve: "通过",
      requestChanges: "需修改",
      resetDecision: "重置",
      secRequirement: "原始需求",
      secApproach: "修改思路",
      secVerification: "验收方式与结果",
      secTour: "重点代码导览",
      tourCount: (n) => `${n} 处关键点`,
      tourCta: "查看 →",
      tourEmpty: "当前主题暂无关联代码变更。",
      tourFallbackWhy: "抽查该文件核心变更。",
      tourIndexWhy: "来自底层 Git 提交索引的文件抽查。",
      sessionFooterLabel: "本机会话采集",
      gitIndexSummary: (c, f, a, d) => `Git 提交索引 · ${c} 个提交 · ${f} 个文件（+${a} / -${d}）`,
      reqPlaceholder: "记录这个主题要解决的原始问题与目标…",
      reqMissingNotice: "尚未记录原始需求输入，缺少需求锚点时较难判断是否做偏。",
      addRequirement: "补充需求",
      appPlaceholder: "一句话概括核心修改思路与取舍…",
      appBulletsPlaceholder: "关键改法要点（每行一条）",
      verMethodPlaceholder: "验收方式（单测、回归脚本、真机实测等）",
      verResultPlaceholder: "实际结果",
      verUncoveredPlaceholder: "未覆盖边界（可选）",
      verOptPassed: "验收通过",
      verOptPartial: "部分验收（仍有未覆盖边界）",
      verOptFailed: "验收失败",
      verOptUnverified: "尚未验收",
      verdictPassed: "✓ 验收通过",
      verdictFailed: "✕ 验收未通过",
      verdictPartial: "◐ 部分验收",
      verdictUnverified: "○ 尚未执行实测",
      uncoveredPrefix: "未覆盖边界 · ",
      rerun: "重新运行",
      runThemeTests: "运行本主题单测",
      runLocalGates: "运行本地门禁",
      recordVerify: "记录验收",
      moreTests: (n) => `+${n} 项`,
      synthBtn: "AI 提炼",
      resynthBtn: "重新提炼",
      synthesizing: (label) => `${label} 提炼中…`,
      running: "运行中…",
      whatToCheck: "看什么",
      diffMissing: "当前范围快照中未包含该文件 diff。",
      diffBinary: (a, d) => `二进制文件变更（+${a} / -${d}）。`,
      diffEmpty: "无文本差异内容。",
      diffTruncated: (shown, total) => `仅展示前 ${shown} 行差异（共 ${total} 行）。`,
      srcVerify: "本机实测",
      srcAiCodex: "Codex 提炼",
      srcAiClaude: "Claude Code 提炼",
      srcAiDraft: "AI 提炼（待确认）",
      srcSession: (agent, isVerify) => `${agent} ${isVerify ? "实测" : "会话"}`,
      srcHuman: "人工记录",
      srcAgent: "Agent 记录",
      srcCommit: "来自 Commit",
      srcTests: "涉及单测",
      srcGates: "门禁实测",
      srcDerived: "自动归纳",
      srcPending: "待补充",
      stApproved: "已通过",
      stChanges: "需修改",
      stFailed: "实测失败",
      stPartial: "部分验收",
      stPassed: "实测通过",
      stUnverified: "未实测",
      vPassed: "验收通过",
      toastApproved: (k) => `已通过：${k}`,
      toastChanges: (k) => `已标记需修改：${k}`,
      toastReset: "已重置",
      toastSaved: "已保存",
      toastSaveErr: (m) => `保存失败：${m}`,
      toastSaveExc: (m) => `保存异常：${m}`,
      toastNoAI: "未检测到本机 codex / claude CLI（或配置 THEWORLD_AI_KEY）",
      toastSynthErr: (m) => `提炼失败：${m}`,
      toastSynthOk: (l) => `已通过 ${l} 提炼并缓存`,
      toastSynthExc: (m) => `提炼异常：${m}`,
      toastGateErr: (m) => `门禁执行失败：${m}`,
      toastThemeVerifyOk: "主题单测执行完成",
      toastGateOk: "门禁执行完成",
      toastGateExc: (m) => `门禁异常：${m}`,
      toastRefreshErr: (m) => `刷新失败：${m}`,
      toastRefreshed: (r) => `已切换：${r || "已刷新"}`,
      toastRefreshExc: (m) => `刷新异常：${m}`,
      toastCopied: "已复制当前主题汇报 Markdown",
      toastCopyErr: "复制失败：请检查浏览器剪贴板权限",
      toastAddedTheme: "已添加新的变更主题",
      mdNone: "（暂无）",
      mdStatus: "状态：",
      mdMethod: "方式：",
      mdResult: "结果：",
      mdUncovered: "未覆盖边界：",
    },
    en: {
      pageTitle: "The World — Change Theme Workbench",
      langToggle: "中文",
      refresh: "Refresh",
      refreshTitle: "Re-freeze current scope",
      recordTheme: "New Theme",
      copyBrief: "Copy Brief",
      themesTitle: "Change Themes",
      searchPlaceholder: "Filter themes or tickets",
      prevStop: "Prev",
      nextStop: "Next",
      newThemeTitle: "Record New Change Theme",
      cancel: "Cancel",
      save: "Save",
      edit: "Edit",
      fieldKey: "Key / Module",
      fieldKeyPlaceholder: "e.g. ENG-1042",
      fieldTitle: "Theme Title *",
      fieldTitlePlaceholder: "One-line summary of what changed",
      fieldReqPlaceholder: "Context and acceptance goal",
      fieldAppPlaceholder: "Core approach and architectural trade-offs",
      fieldVerPlaceholder: "How it was verified, result, and remaining gaps",
      saveTheme: "Save Theme",
      scopeWorking: "Working Tree",
      scopeToday: "Today",
      scope7d: "Last 7 Days",
      scope30d: "Last 30 Days",
      scopeCommits: (n) => `Last ${n} Commits`,
      scopeCustom: "Custom Scope",
      allAuthors: "All Authors",
      onlyMe: "Only Me",
      filterAll: "All",
      filterPending: "Pending",
      filterApproved: "Approved",
      filterChanges: "Changes",
      progressSummary: (done, total) => `Reviewed ${done}/${total}`,
      emptyFiltered: "No themes match this filter",
      emptyScope: "No change themes in this scope",
      resetFilters: "Reset Filters",
      view7d: "View Last 7 Days",
      missingReqBadge: "No req",
      commitsCount: (n) => `${n} ${n === 1 ? "commit" : "commits"}`,
      filesCount: (n) => `${n} ${n === 1 ? "file" : "files"}`,
      docEmpty: "Select a change theme on the left, or switch the time scope above.",
      backToList: "← Back to themes",
      approve: "Approve",
      requestChanges: "Needs Changes",
      resetDecision: "Reset",
      secRequirement: "Original Requirement",
      secApproach: "Change Approach",
      secVerification: "Verification & Results",
      secTour: "Guided Code Tour",
      tourCount: (n) => `${n} key ${n === 1 ? "stop" : "stops"}`,
      tourCta: "Inspect →",
      tourEmpty: "No code changes linked to this theme.",
      tourFallbackWhy: "Inspect core changes in this file.",
      tourIndexWhy: "File inspection from the Git commit index.",
      sessionFooterLabel: "Local Sessions",
      gitIndexSummary: (c, f, a, d) => `Git Commit Index · ${c} ${c === 1 ? "commit" : "commits"} · ${f} ${f === 1 ? "file" : "files"} (+${a} / -${d})`,
      reqPlaceholder: "Describe the original requirement and acceptance criteria…",
      reqMissingNotice: "No original requirement recorded yet — harder to verify alignment.",
      addRequirement: "Add Requirement",
      appPlaceholder: "Summarize the core approach and trade-offs…",
      appBulletsPlaceholder: "Key implementation highlights (one per line)",
      verMethodPlaceholder: "Verification method (unit tests, regression script, device run)",
      verResultPlaceholder: "Actual observed result",
      verUncoveredPlaceholder: "Uncovered edge cases (optional)",
      verOptPassed: "Passed",
      verOptPartial: "Partial (uncovered cases remain)",
      verOptFailed: "Failed",
      verOptUnverified: "Unverified",
      verdictPassed: "✓ Verification Passed",
      verdictFailed: "✕ Verification Failed",
      verdictPartial: "◐ Partially Verified",
      verdictUnverified: "○ Not Verified Yet",
      uncoveredPrefix: "Uncovered · ",
      rerun: "Re-run",
      runThemeTests: "Run Theme Tests",
      runLocalGates: "Run Local Gates",
      recordVerify: "Record Result",
      moreTests: (n) => `+${n} more`,
      synthBtn: "AI Distill",
      resynthBtn: "Re-distill",
      synthesizing: (label) => `Distilling via ${label}…`,
      running: "Running…",
      whatToCheck: "What to check",
      diffMissing: "This file diff is not included in the current snapshot.",
      diffBinary: (a, d) => `Binary file change (+${a} / -${d}).`,
      diffEmpty: "No textual diff content.",
      diffTruncated: (shown, total) => `Showing first ${shown} lines of ${total}.`,
      srcVerify: "Local Run",
      srcAiCodex: "Codex Distilled",
      srcAiClaude: "Claude Code Distilled",
      srcAiDraft: "AI Distilled (Draft)",
      srcSession: (agent, isVerify) => `${agent} ${isVerify ? "Run" : "Session"}`,
      srcHuman: "Manual Note",
      srcAgent: "Agent Recorded",
      srcCommit: "From Commit",
      srcTests: "Tests Touched",
      srcGates: "Local Gates",
      srcDerived: "Auto-derived",
      srcPending: "Pending",
      stApproved: "Approved",
      stChanges: "Changes",
      stFailed: "Failed",
      stPartial: "Partial",
      stPassed: "Verified",
      stUnverified: "Unverified",
      vPassed: "Verified",
      toastApproved: (k) => `Approved: ${k}`,
      toastChanges: (k) => `Requested changes: ${k}`,
      toastReset: "Decision reset",
      toastSaved: "Saved",
      toastSaveErr: (m) => `Save failed: ${m}`,
      toastSaveExc: (m) => `Save error: ${m}`,
      toastNoAI: "No local codex / claude CLI detected (or set THEWORLD_AI_KEY)",
      toastSynthErr: (m) => `Distillation failed: ${m}`,
      toastSynthOk: (l) => `Distilled and cached via ${l}`,
      toastSynthExc: (m) => `Distillation error: ${m}`,
      toastGateErr: (m) => `Gate failed: ${m}`,
      toastThemeVerifyOk: "Theme tests completed",
      toastGateOk: "Local gates completed",
      toastGateExc: (m) => `Gate error: ${m}`,
      toastRefreshErr: (m) => `Refresh failed: ${m}`,
      toastRefreshed: (r) => `Switched: ${r || "Refreshed"}`,
      toastRefreshExc: (m) => `Refresh error: ${m}`,
      toastCopied: "Copied theme brief as Markdown",
      toastCopyErr: "Copy failed: check clipboard permissions",
      toastAddedTheme: "Recorded new change theme",
      mdNone: "(none)",
      mdStatus: "Status: ",
      mdMethod: "Method: ",
      mdResult: "Result: ",
      mdUncovered: "Uncovered: ",
    },
  };

  function tr(key, ...args) {
    const dict = I18N[state.lang] || I18N.zh;
    const val = dict[key];
    return typeof val === "function" ? val(...args) : val ?? key;
  }

  function localizeBackendText(s) {
    const raw = String(s ?? "");
    if (state.lang !== "en" || !raw) return raw;
    let out = raw;
    out = out.replace(/^当前工作区单测\s*·\s*(\d+)\s*项通过，(\d+)\s*项失败$/, "Workspace tests · $1 passed, $2 failed");
    out = out.replace(/^会话中自动执行了\s*(\d+)\s*项验证命令（详见下方验证记录）。$/, "Executed $1 verification command(s) during local agent session.");
    out = out.replace(/^全部\s*(\d+)\s*项验证命令执行通过。$/, "All $1 verification command(s) passed.");
    out = out.replace(/^(\d+)\s*项通过，(\d+)\s*项失败。$/, "$1 passed, $2 failed.");
    out = out.replace(/^核心逻辑：/, "Core Logic: ");
    out = out.replace(/^测试验证：/, "Test Coverage: ");
    out = out.replace(/^风险边界：/, "Risk Boundary: ");
    out = out.replace(/^数据结构迁移：/, "Schema Migration: ");
    out = out.replace(/^权限与安全边界：/, "Auth & Security: ");
    out = out.replace(/^接口契约：/, "API Contract: ");
    out = out.replace(/^配置与基础设施：/, "Config & Infra: ");
    out = out.replace(/^交互与视图：/, "UI & View: ");
    out = out.replace(/^重点查看\s*(.+?)\s*的逻辑变更与边界处理（(\+\d+ \/ -\d+)）。$/, "Inspect logic changes and edge cases in $1 ($2).");
    out = out.replace(/^抽查该文件的核心修改（(\+\d+ \/ -\d+)）。$/, "Review core modifications in this file ($1).");
    out = out.replace(/^检查\s*(.+?)\s*等测试断言是否覆盖关键边界（(\+\d+ \/ -\d+)）。$/, "Verify test assertions in $1 cover key edge cases ($2).");
    out = out.replace(/^检查测试覆盖与核心断言（(\+\d+ \/ -\d+)）。$/, "Verify test coverage and core assertions ($1).");
    out = out.replace(/^查看本次改动内容（(\+\d+ \/ -\d+)）。$/, "Review changes in this file ($1).");
    out = out.replace(/^确认表结构变更可安全执行并兼顾已有数据。$/, "Confirm schema changes apply safely on existing data.");
    out = out.replace(/^确认鉴权条件、访问主体与隔离边界没有放宽。$/, "Confirm authorization checks and isolation boundaries are not weakened.");
    out = out.replace(/^确认对外路由、入参校验与返回结构保持兼容。$/, "Confirm routes, input validation, and response shapes stay compatible.");
    out = out.replace(/^确认环境配置、依赖或部署参数改动符合预期。$/, "Confirm config, dependency, and deployment changes match expectations.");
    out = out.replace(/^本次修改集中在\s*(.+?)。$/, "Changes are concentrated in $1.");
    out = out.replace(/^变更涉及\s*(.+)$/, (_, list) => "Touches " + list.replace(/、/g, ", "));
    out = out.replace(/^缺少已执行的验收记录。$/, "No executed verification records yet.");
    out = out.replace(/^尚无实测覆盖。$/, "No live test run recorded yet.");
    return out;
  }

  function applyStaticI18n() {
    document.documentElement.lang = state.lang === "en" ? "en" : "zh-CN";
    document.title = tr("pageTitle");
    const langBtn = $("langToggleBtn");
    if (langBtn) langBtn.textContent = tr("langToggle");
    const refreshBtn = $("refreshBtn");
    if (refreshBtn) refreshBtn.title = tr("refreshTitle");
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      el.textContent = tr(el.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      el.placeholder = tr(el.dataset.i18nPlaceholder);
    });
    const sel = $("scopeSelect");
    if (sel) {
      const map = {
        working: tr("scopeWorking"),
        today: tr("scopeToday"),
        "7d": tr("scope7d"),
        "30d": tr("scope30d"),
        "commits:20": tr("scopeCommits", 20),
      };
      Object.entries(map).forEach(([v, text]) => {
        const opt = sel.querySelector(`option[value="${CSS.escape(v)}"]`);
        if (opt) opt.textContent = text;
      });
    }
    const authorSel = $("authorSelect");
    if (authorSel) {
      const optAll = authorSel.querySelector('option[value=""]');
      if (optAll) optAll.textContent = tr("allAuthors");
      const optMe = authorSel.querySelector('option[value="me"]');
      if (optMe) optMe.textContent = tr("onlyMe");
    }
  }

  const $ = (id) => document.getElementById(id);

  function esc(s) {
    return String(s ?? "").replace(/[&<>"']/g, (m) => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    }[m]));
  }

  function renderRichText(s) {
    // Strip markdown links [label](target) -> label, then escape HTML and render inline `code`.
    const plain = String(s ?? "").replace(/\[([^\]]+)\]\([^)]+\)/g, "$1");
    return esc(plain).replace(/`([^`\n]{1,90})`/g, '<code class="inline-code">$1</code>');
  }

  function showToast(msg) {
    const t = $("toast");
    t.textContent = msg;
    t.classList.remove("hidden");
    clearTimeout(showToast._timer);
    showToast._timer = setTimeout(() => t.classList.add("hidden"), 2400);
  }

  function formatShortTime(iso) {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso).slice(0, 10);
    const now = new Date();
    const pad = (n) => String(n).padStart(2, "0");
    if (
      d.getFullYear() === now.getFullYear() &&
      d.getMonth() === now.getMonth() &&
      d.getDate() === now.getDate()
    ) {
      return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
    }
    return `${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  }

  function agentDisplayName(agent) {
    if (agent === "codex") return "Codex";
    if (agent === "claude") return "Claude Code";
    if (agent === "antigravity") return "Antigravity";
    return agent || "Agent";
  }

  function sourceLabel(src, prov, recordedBy, isVerify) {
    if (src === "verify") return tr("srcVerify");
    if (src === "ai-codex") return tr("srcAiCodex");
    if (src === "ai-claude") return tr("srcAiClaude");
    if (prov === "ai-draft" || src === "ai" || recordedBy === "ai-draft") return tr("srcAiDraft");
    if (prov === "session" || (src && src.startsWith("session:"))) {
      const agent = (src || "").split(":")[1] || "";
      return tr("srcSession", agentDisplayName(agent), isVerify);
    }
    if (src === "dossier" || prov === "recorded") {
      if (recordedBy === "verify") return tr("srcVerify");
      return recordedBy === "human" ? tr("srcHuman") : tr("srcAgent");
    }
    if (src === "commit") return tr("srcCommit");
    if (src === "tests") return tr("srcTests");
    if (src === "gates") return tr("srcGates");
    if (src === "derived" || prov === "inferred") return tr("srcDerived");
    return tr("srcPending");
  }

  function themeDecision(t) {
    return t.Decision || "pending";
  }

  function themeStatusMeta(t) {
    const d = themeDecision(t);
    const vs = (t.Verification && t.Verification.Status) || "unverified";
    if (d === "approved") return { dot: "dot-ok", text: tr("stApproved") };
    if (d === "changes") return { dot: "dot-err", text: tr("stChanges") };
    if (vs === "failed") return { dot: "dot-err", text: tr("stFailed") };
    if (vs === "partial") return { dot: "dot-warn", text: tr("stPartial") };
    if (vs === "passed") return { dot: "dot-ok", text: tr("stPassed") };
    return { dot: "dot-warn", text: tr("stUnverified") };
  }

  function verifyStatusMeta(vs) {
    if (vs === "passed") return { dot: "dot-ok", text: tr("vPassed"), cls: "status-ok" };
    if (vs === "partial") return { dot: "dot-warn", text: tr("stPartial"), cls: "status-warn" };
    if (vs === "failed") return { dot: "dot-err", text: tr("stFailed"), cls: "status-err" };
    return { dot: "dot-warn", text: tr("stUnverified"), cls: "status-warn" };
  }

  function themes() {
    return (state.report && state.report.Themes) || [];
  }

  function filteredThemes() {
    const q = state.search.trim().toLowerCase();
    return themes().filter((t) => {
      const d = themeDecision(t);
      if (state.filterStatus !== "all" && d !== state.filterStatus) return false;
      if (!q) return true;
      const hay = [
        t.Key,
        t.Title,
        t.Requirement && t.Requirement.Text,
        t.Approach && t.Approach.Summary,
        ...(t.Files || []),
      ]
        .join(" ")
        .toLowerCase();
      return hay.includes(q);
    });
  }

  function selectedTheme() {
    return themes().find((t) => (t.Key || t.ID) === state.selectedKey) || null;
  }

  function findFile(path) {
    const files = (state.report && state.report.Files) || [];
    return files.find((f) => f.Path === path) || null;
  }

  function themeCommitsHashes(t) {
    return (t.Commits || []).map((c) => c.Hash).filter(Boolean);
  }

  function syncScopeControls() {
    const opts = (state.report && state.report.Options) || {};
    const sel = $("scopeSelect");
    let value = "working";
    if (opts.since === "today" && !opts.until) value = "today";
    else if (opts.since === "7d" && !opts.until) value = "7d";
    else if (opts.since === "30d" && !opts.until) value = "30d";
    else if (opts.Commits > 0) value = `commits:${opts.Commits}`;
    else if (opts.since || opts.until || opts.commit || opts.Base || opts.Head || opts.Staged) {
      value = "custom";
      let custom = sel.querySelector('option[value="custom"]');
      if (!custom) {
        custom = document.createElement("option");
        custom.value = "custom";
        sel.appendChild(custom);
      }
      custom.textContent = (state.report && state.report.Range) || tr("scopeCustom");
    }
    const presetOpt = sel.querySelector(`option[value="${CSS.escape(value)}"]`);
    if (presetOpt) sel.value = value;
    else if (value.startsWith("commits:")) {
      let dyn = sel.querySelector(`option[value="${CSS.escape(value)}"]`);
      if (!dyn) {
        dyn = document.createElement("option");
        dyn.value = value;
        sel.appendChild(dyn);
      }
      dyn.textContent = tr("scopeCommits", opts.Commits);
      sel.value = value;
    }

    const authorWrap = $("authorWrap");
    const authorSel = $("authorSelect");
    const authors = (state.history && state.history.Authors) || [];
    if (authors.length > 1 || opts.author) {
      authorWrap.classList.remove("hidden");
      const current = opts.author || "";
      const optionsHtml = [
        `<option value="">${esc(tr("allAuthors"))}</option>`,
        `<option value="me">${esc(tr("onlyMe"))}</option>`,
        ...authors.map((a) => `<option value="${esc(a)}">${esc(a)}</option>`),
      ].join("");
      authorSel.innerHTML = optionsHtml;
      if (current && !Array.from(authorSel.options).some((o) => o.value === current)) {
        const extra = document.createElement("option");
        extra.value = current;
        extra.textContent = current;
        authorSel.appendChild(extra);
      }
      authorSel.value = current;
    } else {
      authorWrap.classList.add("hidden");
    }
  }

  function renderHeader() {
    const repo =
      (state.history && state.history.RepoName) ||
      ((state.report && state.report.Root) || "").split(/[\\/]/).filter(Boolean).pop() ||
      "repository";
    const branch = (state.history && state.history.Branch) || "";
    $("repoMeta").innerHTML = `${esc(repo)}${branch ? `<span class="repo-branch">${esc(branch)}</span>` : ""}`;
    syncScopeControls();
  }

  function renderFilters() {
    const defs = [
      ["all", tr("filterAll")],
      ["pending", tr("filterPending")],
      ["approved", tr("filterApproved")],
      ["changes", tr("filterChanges")],
    ];
    $("statusFilters").innerHTML = defs
      .map(([k, label]) => {
        const active = state.filterStatus === k ? "active" : "";
        return `<button type="button" data-filter="${k}" class="filter-tab ${active}">${esc(label)}</button>`;
      })
      .join("");
    $("statusFilters")
      .querySelectorAll("button")
      .forEach((b) => {
        b.onclick = () => {
          state.filterStatus = b.dataset.filter;
          render();
        };
      });
  }

  function renderSidebar() {
    const all = themes();
    const list = filteredThemes();
    const done = all.filter((t) => themeDecision(t) === "approved").length;
    $("themeCountBadge").textContent = String(list.length);
    $("progressSummary").textContent = tr("progressSummary", done, all.length);

    if (!list.length) {
      $("themeList").innerHTML = `
        <div class="sidebar-empty">
          <p>${esc(all.length ? tr("emptyFiltered") : tr("emptyScope"))}</p>
          <button type="button" id="emptyScopeBtn" class="btn btn-outline">${esc(all.length ? tr("resetFilters") : tr("view7d"))}</button>
        </div>`;
      const btn = $("emptyScopeBtn");
      if (btn) {
        btn.onclick = () => {
          if (all.length) {
            state.filterStatus = "all";
            state.search = "";
            $("searchInput").value = "";
            render();
          } else {
            refreshScope({ since: "7d" });
          }
        };
      }
      return;
    }

    if (!list.some((t) => (t.Key || t.ID) === state.selectedKey)) {
      state.selectedKey = list[0].Key || list[0].ID;
      state.editingSection = null;
    }

    $("themeList").innerHTML = list
      .map((t) => {
        const key = t.Key || t.ID;
        const active = key === state.selectedKey ? "active" : "";
        const st = themeStatusMeta(t);
        const missingReq = !(t.Requirement && t.Requirement.Text && t.Requirement.Text.trim());
        const time = formatShortTime(t.UpdatedAt);
        return `
          <button type="button" data-key="${esc(key)}" class="theme-row ${active}">
            <div class="theme-row-top">
              <span class="theme-row-key">${esc(t.Key || t.Title)}</span>
              <span class="theme-row-time">${esc(time)}</span>
            </div>
            <div class="theme-row-title">${esc(t.Title || t.Key)}</div>
            <div class="theme-row-meta">
              <span class="dot ${st.dot}"></span>
              <span>${esc(st.text)}</span>
              ${missingReq ? `<span class="sep-dot">·</span><span>${esc(tr("missingReqBadge"))}</span>` : ""}
            </div>
          </button>`;
      })
      .join("");

    $("themeList")
      .querySelectorAll("button[data-key]")
      .forEach((b) => {
        b.onclick = () => {
          state.selectedKey = b.dataset.key;
          state.editingSection = null;
          state.mobileDetail = true;
          closeDrawer();
          render();
        };
      });
  }

  function themeSubtitle(t) {
    const parts = [];
    if (t.Commits && t.Commits.length) parts.push(tr("commitsCount", t.Commits.length));
    if (t.Files && t.Files.length) parts.push(tr("filesCount", t.Files.length));
    if (t.Added || t.Deleted) parts.push(`+${t.Added || 0} / -${t.Deleted || 0}`);
    return parts.join(" · ");
  }

  function buildContracts(t) {
    const items = [];
    (t.SchemaChanges || []).slice(0, 4).forEach((s) => {
      items.push({ badge: "SQL", text: `${s.Change} ${s.Declaration}` });
    });
    (t.APIChanges || []).slice(0, 4).forEach((a) => {
      items.push({ badge: "API", text: `${a.Change} ${a.Declaration}` });
    });
    return items;
  }

  function resolveTourStops(t) {
    if (t.TourStops && t.TourStops.length) return t.TourStops;
    return (t.Files || []).slice(0, 4).map((p) => ({
      title: p.split("/").pop(),
      file: p,
      symbol: "",
      why_look: tr("tourFallbackWhy"),
    }));
  }

  function renderDossier() {
    const ws = document.querySelector(".workspace");
    ws.classList.toggle("mobile-detail", state.mobileDetail);

    const t = selectedTheme();
    if (!t) {
      $("dossierRoot").innerHTML = `<div class="doc-empty">${esc(tr("docEmpty"))}</div>`;
      return;
    }

    const req = t.Requirement || {};
    const app = t.Approach || {};
    const ver = t.Verification || {};
    const decision = themeDecision(t);
    const vm = verifyStatusMeta(ver.Status || "unverified");
    const isEditing = (sec) => state.editingSection === sec;
    const contracts = app.Source === "derived" ? [] : buildContracts(t);
    const stops = resolveTourStops(t);
    const gates = (state.report && state.report.Gates) || [];

    // 1. Original Requirement body
    const reqBody = isEditing("requirement")
      ? `<form id="editForm" data-sec="requirement" class="edit-form">
          <textarea name="requirement" rows="3" placeholder="${esc(tr("reqPlaceholder"))}" class="input-flat">${esc(req.Text || "")}</textarea>
          <div class="edit-actions">
            <button type="submit" class="btn btn-solid">${esc(tr("save"))}</button>
            <button type="button" id="cancelEditBtn" class="btn btn-outline">${esc(tr("cancel"))}</button>
          </div>
        </form>`
      : req.Text && req.Text.trim()
        ? `<p class="prose">${renderRichText(localizeBackendText(req.Text))}</p>`
        : `<div class="notice-row">
            <span class="notice-text">${esc(tr("reqMissingNotice"))}</span>
            <div class="notice-actions">
              <button type="button" id="aiSynthBtn" class="btn btn-outline">${esc(tr("synthBtn"))}</button>
              <button type="button" data-edit="requirement" class="btn btn-solid">${esc(tr("addRequirement"))}</button>
            </div>
          </div>`;

    // 2. Modification Approach body
    const approachSummary = app.Summary || "";
    const bullets = app.Highlights || [];
    const approachBody = isEditing("approach")
      ? `<form id="editForm" data-sec="approach" class="edit-form">
          <textarea name="approach" rows="3" placeholder="${esc(tr("appPlaceholder"))}" class="input-flat">${esc(approachSummary)}</textarea>
          <textarea name="bullets" rows="4" placeholder="${esc(tr("appBulletsPlaceholder"))}" class="input-flat">${esc(bullets.join("\n"))}</textarea>
          <div class="edit-actions">
            <button type="submit" class="btn btn-solid">${esc(tr("save"))}</button>
            <button type="button" id="cancelEditBtn" class="btn btn-outline">${esc(tr("cancel"))}</button>
          </div>
        </form>`
      : `<div>
          <p class="prose takeaway">${renderRichText(localizeBackendText(approachSummary))}</p>
          ${bullets.length ? `
            <ul class="bullet-list">
              ${bullets.map((b) => `<li><span class="bullet-dash">—</span><span>${renderRichText(localizeBackendText(b))}</span></li>`).join("")}
            </ul>` : ""}
          ${contracts.length ? `
            <div class="contract-strip">
              ${contracts.map((c) => `
                <span class="contract-item">
                  <span class="contract-badge">${esc(c.badge)}</span>
                  <span>${esc(c.text)}</span>
                </span>`).join("")}
            </div>` : ""}
        </div>`;

    // 3. Verification Method & Results body
    const sessionChecks = ver.session_checks || [];
    const status = ver.Status || "unverified";
    const verdict = {
      passed: tr("verdictPassed"),
      failed: tr("verdictFailed"),
      partial: tr("verdictPartial"),
      unverified: tr("verdictUnverified"),
    };
    const commands = ver.test_commands || [];
    const functions = (ver.TestsTouched || []).filter(x => /^Test\w*$/.test(x));
    const checks = ver.Source === "gates" ? gates.map(g => ({command:g.Name,status:g.Status,output:g.Log})) : sessionChecks;
    const verResultText = localizeBackendText(ver.Result || "");
    const verMethodText = localizeBackendText(ver.Method || "");
    const verUncoveredText = localizeBackendText(ver.Uncovered || "");
    const verifyBody = isEditing("verification")
      ? `<form id="editForm" data-sec="verification" class="edit-form">
          <div class="select-wrap align-start">
            <select name="verification_status">
              <option value="passed" ${ver.Status === "passed" ? "selected" : ""}>${esc(tr("verOptPassed"))}</option>
              <option value="partial" ${ver.Status === "partial" ? "selected" : ""}>${esc(tr("verOptPartial"))}</option>
              <option value="failed" ${ver.Status === "failed" ? "selected" : ""}>${esc(tr("verOptFailed"))}</option>
              <option value="unverified" ${!ver.Status || ver.Status === "unverified" ? "selected" : ""}>${esc(tr("verOptUnverified"))}</option>
            </select>
            <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>
          </div>
          <textarea name="verification_method" rows="2" placeholder="${esc(tr("verMethodPlaceholder"))}" class="input-flat">${esc(ver.Method || "")}</textarea>
          <textarea name="verification_result" rows="2" placeholder="${esc(tr("verResultPlaceholder"))}" class="input-flat">${esc(ver.Result || "")}</textarea>
          <textarea name="uncovered" rows="2" placeholder="${esc(tr("verUncoveredPlaceholder"))}" class="input-flat">${esc(ver.Uncovered || "")}</textarea>
          <div class="edit-actions">
            <button type="submit" class="btn btn-solid">${esc(tr("save"))}</button>
            <button type="button" id="cancelEditBtn" class="btn btn-outline">${esc(tr("cancel"))}</button>
          </div>
        </form>`
      : `<div class="verdict verdict-${esc(status)}">
          <div><strong>${esc(verdict[status])}</strong>${verResultText ? `<p>${esc(verResultText)}</p>` : ""}
          ${verUncoveredText ? `<p>${esc(tr("uncoveredPrefix"))}${esc(verUncoveredText)}</p>` : ""}</div>
          <div class="notice-actions"><button id="runGatesBtn" class="btn btn-solid">${esc(status !== "unverified" ? tr("rerun") : commands.length ? tr("runThemeTests") : tr("runLocalGates"))}</button>
          <button data-edit="verification" class="btn btn-outline">${esc(tr("recordVerify"))}</button></div></div>
          ${verMethodText && (!checks.length || !commands.includes(ver.Method) && ver.Method !== commands.join("\n")) ? `<p class="test-plan">${esc(verMethodText)}</p>` : ""}
          ${status === "unverified" ? commands.map(c => `<pre class="command-preview">${esc(c)}</pre>`).join("") : ""}
          ${functions.length ? `<p class="tests-line">${functions.slice(0,6).map(esc).join(" · ")} ${functions.length>6 ? esc(tr("moreTests", functions.length-6)) : ""}</p>` : ""}
          ${checks.map(c => `<div class="check-entry"><div class="check-heading"><strong class="${c.status==="passed"?"gate-mark-ok":"gate-mark-err"}">${c.status==="passed"?"✓ PASS":"✕ FAIL"}</strong> <code>${esc(c.command)}</code> <span class="gate-ms">${c.duration_ms != null ? esc(c.duration_ms)+" ms" : ""}</span></div>
          ${c.output ? `<pre class="check-log">${esc(c.output.trim().split("\n").slice(-8).join("\n"))}</pre>` : ""}</div>`).join("")}`;

    const commits = t.Commits || [];
    const files = t.Files || [];
    const updatedText = formatShortTime(t.UpdatedAt);

    $("dossierRoot").innerHTML = `
      <div class="mobile-back">
        <button type="button" id="backToListBtn" class="link-btn">${esc(tr("backToList"))}</button>
      </div>

      <header class="doc-head">
        <div class="doc-head-bar">
          <div class="doc-meta">
            <span class="doc-key">${esc(t.Key || t.Title)}</span>
            <span class="sep">/</span>
            <span class="status-inline ${vm.cls}">
              <span class="dot ${vm.dot}"></span>
              <span>${esc(vm.text)}</span>
            </span>
            ${updatedText ? `<span class="sep-dot">·</span><span class="tabular">${esc(updatedText)}</span>` : ""}
          </div>

          <div class="doc-decisions">
            ${$("synthControlsTemplate").innerHTML}
            <button type="button" data-decide="approved" class="btn ${decision === "approved" ? "btn-solid" : "btn-outline"}">
              <span class="dot ${decision === "approved" ? "dot-ok-light" : "dot-ok"}"></span>
              <span>${esc(tr("approve"))}</span>
            </button>
            <button type="button" data-decide="changes" class="btn ${decision === "changes" ? "btn-solid" : "btn-outline"}">
              <span class="dot ${decision === "changes" ? "dot-err-light" : "dot-err"}"></span>
              <span>${esc(tr("requestChanges"))}</span>
            </button>
            ${decision !== "pending" ? `<button type="button" data-decide="pending" class="btn btn-ghost">${esc(tr("resetDecision"))}</button>` : ""}
          </div>
        </div>

        <h1 class="doc-title">${esc(t.Title || t.Key)}</h1>
        ${themeSubtitle(t) ? `<p class="doc-tldr">${esc(themeSubtitle(t))}</p>` : ""}
      </header>

      <section class="doc-section">
        <div class="sec-head">
          <div class="sec-head-left">
            <h2>${esc(tr("secRequirement"))}</h2>
            <span class="sec-source">${esc(sourceLabel(req.Source, req.Provenance, t.RecordedBy))}</span>
          </div>
          <div class="sec-head-actions">
            ${!isEditing("requirement") ? `<button type="button" data-edit="requirement" class="link-btn">${esc(tr("edit"))}</button>` : ""}
          </div>
        </div>
        ${reqBody}
      </section>

      <section class="doc-section">
        <div class="sec-head">
          <div class="sec-head-left">
            <h2>${esc(tr("secApproach"))}</h2>
            <span class="sec-source">${esc(sourceLabel(app.Source, app.Provenance, t.RecordedBy))}</span>
          </div>
          <div class="sec-head-actions">
            ${!isEditing("approach") ? `<button type="button" data-edit="approach" class="link-btn">${esc(tr("edit"))}</button>` : ""}
          </div>
        </div>
        ${approachBody}
      </section>

      <section class="doc-section">
        <div class="sec-head">
          <div class="sec-head-left">
            <h2>${esc(tr("secVerification"))}</h2>
            <span class="sec-source">${esc(sourceLabel(ver.Source, ver.Provenance, t.RecordedBy, true))}</span>
          </div>
          <div class="sec-head-actions">
          </div>
        </div>
        ${verifyBody}
      </section>

      <section class="doc-section">
        <div class="sec-head">
          <div class="sec-head-left">
            <h2>${esc(tr("secTour"))}</h2>
            <span class="sec-source">${esc(tr("tourCount", stops.length))}</span>
          </div>
        </div>
        ${stops.length ? `
          <div class="tour-list">
            ${stops.map((s, idx) => `
              <button type="button" data-tour="${idx}" class="tour-row">
                <span class="tour-idx">${idx + 1}.</span>
                <div class="tour-content">
                  <div class="tour-title">${esc(localizeBackendText(s.title || s.file))}</div>
                  ${s.why_look ? `<p class="tour-why">${esc(localizeBackendText(s.why_look))}</p>` : ""}
                  <div class="tour-file">${esc(s.file)}${s.symbol ? ` · ${esc(s.symbol)}` : ""}</div>
                </div>
                <span class="tour-cta">${esc(tr("tourCta"))}</span>
              </button>`).join("")}
          </div>` : `<p class="muted-note">${esc(tr("tourEmpty"))}</p>`}
      </section>

      ${(t.sessions && t.sessions.length) ? `
        <div class="session-footer">
          <span class="session-footer-label">${esc(tr("sessionFooterLabel"))}</span>
          <span class="sep-dot">·</span>
          <span>${t.sessions.map((s) => {
            const ids = [s.session_id, s.turn_id].filter(Boolean);
            const ref = [s.session_id?.slice(0, 8), s.turn_id?.slice(-8)].filter(Boolean).join(" / ");
            return `${esc(agentDisplayName(s.agent))}${s.timestamp ? ` (${esc(formatShortTime(s.timestamp))})` : ""} <span class="mono" title="${esc(ids.join(" / "))}">${esc(ref)}</span>`;
          }).join(" · ")}</span>
        </div>` : ""}

      <details class="git-footer">
        <summary>
          <svg class="summary-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>
          <span>${esc(tr("gitIndexSummary", commits.length, files.length, t.Added || 0, t.Deleted || 0))}</span>
        </summary>
        ${commits.length ? `
          <div class="git-index-block">
            ${commits.map((c) => `
              <div class="git-commit-row">
                <span class="git-hash">${esc((c.Hash || "").slice(0, 8))}</span>
                <span class="git-subj">${esc(c.Subject)}</span>
                <span class="git-who">${esc(c.Author)} · ${esc(String(c.Date || "").slice(0, 10))}</span>
              </div>`).join("")}
          </div>` : ""}
        ${files.length ? `
          <div class="git-files-list">
            ${files.map((p) => `<button type="button" data-open-file="${esc(p)}" class="file-chip">${esc(p)}</button>`).join("")}
          </div>` : ""}
      </details>
    `;

    bindDossierEvents(t, stops);
  }

  function bindDossierEvents(t, stops) {
    const back = $("backToListBtn");
    if (back) {
      back.onclick = () => {
        state.mobileDetail = false;
        renderDossier();
      };
    }

    $("dossierRoot")
      .querySelectorAll("[data-decide]")
      .forEach((b) => {
        b.onclick = () => saveDossierPatch(t, { decision: b.dataset.decide }, b.dataset.decide === "approved" ? tr("toastApproved", t.Key) : b.dataset.decide === "changes" ? tr("toastChanges", t.Key) : tr("toastReset"));
      });

    $("dossierRoot")
      .querySelectorAll("[data-edit]")
      .forEach((b) => {
        b.onclick = () => {
          state.editingSection = b.dataset.edit;
          renderDossier();
        };
      });

    const selector = $("synthEngineSelect");
    const engines = ((state.report && state.report.SynthEngines) || []).filter((e) => e.available);
    $("synthThemeBtn").textContent = (t.RecordedBy || "").startsWith("ai-") ? tr("resynthBtn") : tr("synthBtn");
    if (selector) {
      if (engines.length) {
        selector.replaceChildren(...engines.map((e) => new Option(e.label, e.id)));
        const saved = localStorage.getItem("theworld_synth_engine");
        if (engines.some((e) => e.id === saved)) selector.value = saved;
        selector.onchange = () => localStorage.setItem("theworld_synth_engine", selector.value);
      } else {
        (selector.parentElement || selector).remove();
      }
    }
    for (const id of ["synthThemeBtn", "aiSynthBtn"]) {
      if ($(id)) $(id).onclick = () => synthesizeTheme(t, $("synthThemeBtn"));
    }

    const gateBtn = $("runGatesBtn");
    if (gateBtn) {
      gateBtn.onclick = () => runGates(gateBtn, t.Verification?.test_commands?.length ? t.Key : "");
    }

    const form = $("editForm");
    if (form) {
      $("cancelEditBtn").onclick = () => {
        state.editingSection = null;
        renderDossier();
      };
      form.onsubmit = async (e) => {
        e.preventDefault();
        const sec = form.dataset.sec;
        const fd = new FormData(form);
        const patch = {};
        const clear = [];
        if (sec === "requirement") {
          const val = String(fd.get("requirement") || "").trim();
          patch.requirement = val;
          if (!val) clear.push("requirement");
        } else if (sec === "approach") {
          const summary = String(fd.get("approach") || "").trim();
          const bullets = String(fd.get("bullets") || "")
            .split("\n")
            .map((s) => s.trim())
            .filter(Boolean);
          patch.approach = summary;
          patch.approach_bullets = bullets;
          if (!summary) clear.push("approach");
          if (!bullets.length) clear.push("approach_bullets");
        } else if (sec === "verification") {
          const status = String(fd.get("verification_status") || "unverified");
          const method = String(fd.get("verification_method") || "").trim();
          const result = String(fd.get("verification_result") || "").trim();
          const uncovered = String(fd.get("uncovered") || "").trim();
          patch.verification_status = status;
          patch.verification_method = method;
          patch.verification_result = result;
          patch.uncovered = uncovered;
          if (!method) clear.push("verification_method");
          if (!result) clear.push("verification_result");
          if (!uncovered) clear.push("uncovered");
        }
        if (clear.length) patch.clear_fields = clear;
        const ok = await saveDossierPatch(t, patch, tr("toastSaved"));
        if (ok) {
          state.editingSection = null;
          render();
        }
      };
    }

    $("dossierRoot")
      .querySelectorAll("[data-tour]")
      .forEach((b) => {
        b.onclick = () => openDrawer(stops, Number(b.dataset.tour));
      });

    $("dossierRoot")
      .querySelectorAll("[data-open-file]")
      .forEach((b) => {
        b.onclick = () => {
          const p = b.dataset.openFile;
          const idx = stops.findIndex((s) => s.file === p);
          if (idx >= 0) {
            openDrawer(stops, idx);
            return;
          }
          const single = [{ title: p.split("/").pop(), file: p, symbol: "", why_look: tr("tourIndexWhy") }];
          openDrawer(single, 0);
        };
      });
  }

  function parseUnifiedDiff(raw) {
    if (!raw || !raw.trim()) return [];
    const lines = raw.split("\n");
    const out = [];
    let oldN = 0;
    let newN = 0;
    const hunkRe = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;
    for (const line of lines) {
      if (
        line.startsWith("diff --git ") ||
        line.startsWith("index ") ||
        line.startsWith("--- ") ||
        line.startsWith("+++ ") ||
        line.startsWith("new file mode") ||
        line.startsWith("deleted file mode")
      ) {
        continue;
      }
      const hm = hunkRe.exec(line);
      if (hm) {
        oldN = Number(hm[1]);
        newN = Number(hm[2]);
        out.push({ kind: "hunk", text: line });
        continue;
      }
      if (line.startsWith("+")) {
        out.push({ kind: "add", old: "", nw: newN++, mark: "+", text: line.slice(1) });
      } else if (line.startsWith("-")) {
        out.push({ kind: "del", old: oldN++, nw: "", mark: "-", text: line.slice(1) });
      } else if (line.startsWith(" ")) {
        out.push({ kind: "ctx", old: oldN++, nw: newN++, mark: " ", text: line.slice(1) });
      } else if (line.startsWith("\\")) {
        out.push({ kind: "ctx", old: "", nw: "", mark: " ", text: line });
      }
    }
    return out;
  }

  function openDrawer(stops, idx) {
    if (!stops || !stops.length) return;
    state.drawerStops = stops;
    state.drawerIndex = Math.max(0, Math.min(stops.length - 1, idx));
    state.drawerOpen = true;
    renderDrawer();
    $("drawerBackdrop").classList.remove("hidden");
    $("tourDrawer").classList.remove("hidden");
  }

  function closeDrawer() {
    state.drawerOpen = false;
    $("drawerBackdrop").classList.add("hidden");
    $("tourDrawer").classList.add("hidden");
  }

  function renderDrawer() {
    const t = selectedTheme();
    const stop = state.drawerStops[state.drawerIndex];
    if (!stop) return;
    $("drawerStopPill").textContent = `${state.drawerIndex + 1} / ${state.drawerStops.length}`;
    $("drawerThemeRef").textContent = t ? `${t.Key} · ${t.Title}` : "";
    $("drawerTitle").textContent = localizeBackendText(stop.title || stop.file);
    $("prevStopBtn").disabled = state.drawerIndex === 0;
    $("nextStopBtn").disabled = state.drawerIndex === state.drawerStops.length - 1;

    const file = findFile(stop.file);
    const findings = ((t && t.Findings) || []).filter((f) => f.File === stop.file && !(stop.why_look && stop.why_look.includes(f.Evidence)));
    const parsed = file ? parseUnifiedDiff(file.Diff) : [];
    const maxLines = 420;
    const truncated = parsed.length > maxLines;
    const shown = truncated ? parsed.slice(0, maxLines) : parsed;

    const diffContent = !file
      ? `<div class="diff-empty">${esc(tr("diffMissing"))}</div>`
      : file.Binary
        ? `<div class="diff-empty">${esc(tr("diffBinary", file.Added || 0, file.Deleted || 0))}</div>`
        : !shown.length
          ? `<div class="diff-empty">${esc(tr("diffEmpty"))}</div>`
          : shown
              .map((l) => {
                if (l.kind === "hunk") return `<div class="diff-hunk">${esc(l.text)}</div>`;
                return `<div class="diff-line ${l.kind}">
                  <span class="diff-ln">${l.old}</span>
                  <span class="diff-ln new">${l.nw}</span>
                  <span class="diff-mark">${l.mark}</span>
                  <span class="diff-code">${esc(l.text)}</span>
                </div>`;
              })
              .join("") +
            (truncated ? `<div class="diff-empty">${esc(tr("diffTruncated", maxLines, parsed.length))}</div>` : "");

    $("drawerBody").innerHTML = `
      ${stop.why_look ? `
        <div class="drawer-note">
          <div class="drawer-note-title">${esc(tr("whatToCheck"))}</div>
          <p>${esc(localizeBackendText(stop.why_look))}</p>
        </div>` : ""}

      ${findings.map((f) => `
        <div class="drawer-note">
          <div class="drawer-note-title">${esc(f.Severity.toUpperCase())} · ${esc(f.Evidence)}</div>
          <p>${esc(f.Question)}</p>
        </div>`).join("")}

      <div class="diff-box">
        <div class="diff-head">
          <span class="diff-file">${esc(stop.file)}</span>
          <span class="diff-sym">${esc(stop.symbol || (file ? `+${file.Added} / -${file.Deleted}` : ""))}</span>
        </div>
        <div class="diff-body">${diffContent}</div>
      </div>
    `;
  }

  async function saveDossierPatch(t, patch, okToast) {
    if (state.busy) return false;
    state.busy = true;
    try {
      const payload = {
        Key: t.RecordKey || t.Key,
        Theme: t.Title || t.Key,
        Files: t.Files || [],
        Commits: themeCommitsHashes(t),
        ...patch,
      };
      const res = await fetch("/api/dossiers", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Theworld-Action": "save",
        },
        body: JSON.stringify(payload),
      });
      if (!res.ok) {
        showToast(tr("toastSaveErr", (await res.text()).trim() || res.status));
        return false;
      }
      state.report = await res.json();
      if (okToast) showToast(okToast);
      render();
      return true;
    } catch (err) {
      showToast(tr("toastSaveExc", err.message));
      return false;
    } finally {
      state.busy = false;
    }
  }

  async function synthesizeTheme(t, btn) {
    if (!state.report || !state.report.AIConfigured) {
      showToast(tr("toastNoAI"));
      return;
    }
    if (state.busy) return;
    state.busy = true;
    const prev = btn.textContent;
    const selector = $("synthEngineSelect");
    const engine = selector ? selector.value : "auto";
    const label =
      selector && selector.selectedOptions && selector.selectedOptions[0]
        ? selector.selectedOptions[0].textContent
        : "AI";
    btn.textContent = tr("synthesizing", label);
    btn.disabled = true;
    try {
      const res = await fetch("/api/themes/synthesize", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Theworld-Action": "synthesize",
        },
        body: JSON.stringify({ id: t.ID, key: t.Key, engine }),
      });
      if (!res.ok) {
        showToast(tr("toastSynthErr", (await res.text()).trim() || res.status));
        return;
      }
      state.report = await res.json();
      showToast(tr("toastSynthOk", label));
      render();
    } catch (err) {
      showToast(tr("toastSynthExc", err.message));
    } finally {
      state.busy = false;
      btn.textContent = prev;
      btn.disabled = false;
    }
  }

  async function runGates(btn, key) {
    if (state.busy) return;
    state.busy = true;
    const prev = btn.textContent;
    btn.textContent = tr("running");
    btn.disabled = true;
    try {
      const res = await fetch(key ? "/api/themes/verify" : "/api/run-gates", {
        method: "POST",
        headers: { "X-Theworld-Action": key ? "verify" : "run", "Content-Type":"application/json" },
        body: key ? JSON.stringify({key}) : undefined,
      });
      if (!res.ok) {
        showToast(tr("toastGateErr", (await res.text()).trim() || res.status));
        return;
      }
      const rep = key ? res : await fetch("/api/report");
      if (rep.ok) state.report = await rep.json();
      showToast(key ? tr("toastThemeVerifyOk") : tr("toastGateOk"));
      render();
    } catch (err) {
      showToast(tr("toastGateExc", err.message));
    } finally {
      state.busy = false;
      btn.textContent = prev;
      btn.disabled = false;
    }
  }

  async function refreshScope(opts) {
    if (state.busy) return;
    state.busy = true;
    const btn = $("refreshBtn");
    btn.disabled = true;
    try {
      const res = await fetch("/api/refresh", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Theworld-Action": "refresh",
        },
        body: opts ? JSON.stringify(opts) : "",
      });
      if (!res.ok) {
        showToast(tr("toastRefreshErr", (await res.text()).trim() || res.status));
        return;
      }
      state.report = await res.json();
      state.editingSection = null;
      closeDrawer();
      render();
      showToast(tr("toastRefreshed", state.report.Range));
    } catch (err) {
      showToast(tr("toastRefreshExc", err.message));
    } finally {
      state.busy = false;
      btn.disabled = false;
    }
  }

  function currentScopePayload() {
    const val = $("scopeSelect").value;
    const author = $("authorSelect").value;
    const payload = {};
    if (val === "today") payload.since = "today";
    else if (val === "7d") payload.since = "7d";
    else if (val === "30d") payload.since = "30d";
    else if (val.startsWith("commits:")) payload.Commits = Number(val.split(":")[1]) || 20;
    if (author) payload.author = author;
    return payload;
  }

  function render() {
    applyStaticI18n();
    renderHeader();
    renderFilters();
    renderSidebar();
    renderDossier();
    if (state.drawerOpen) renderDrawer();
  }

  async function init() {
    applyStaticI18n();
    const [repRes, histRes] = await Promise.all([
      fetch("/api/report"),
      fetch("/api/history").catch(() => null),
    ]);
    if (repRes && repRes.ok) state.report = await repRes.json();
    if (histRes && histRes.ok) state.history = await histRes.json();
    render();
  }

  const langBtn = $("langToggleBtn");
  if (langBtn) {
    langBtn.onclick = () => {
      state.lang = state.lang === "en" ? "zh" : "en";
      localStorage.setItem("theworld_lang", state.lang);
      render();
    };
  }

  $("searchInput").oninput = (e) => {
    state.search = e.target.value;
    renderSidebar();
  };

  $("scopeSelect").onchange = () => refreshScope(currentScopePayload());
  $("authorSelect").onchange = () => refreshScope(currentScopePayload());
  $("refreshBtn").onclick = () => refreshScope(null);

  $("drawerBackdrop").onclick = closeDrawer;
  $("closeDrawerBtn").onclick = closeDrawer;
  $("prevStopBtn").onclick = () => openDrawer(state.drawerStops, state.drawerIndex - 1);
  $("nextStopBtn").onclick = () => openDrawer(state.drawerStops, state.drawerIndex + 1);

  window.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      if (!$("newModal").classList.contains("hidden")) {
        $("newModal").classList.add("hidden");
        return;
      }
      if (state.drawerOpen) closeDrawer();
    } else if (state.drawerOpen && e.target.tagName !== "INPUT" && e.target.tagName !== "TEXTAREA") {
      if (e.key === "ArrowLeft" || e.key === "[") openDrawer(state.drawerStops, state.drawerIndex - 1);
      if (e.key === "ArrowRight" || e.key === "]") openDrawer(state.drawerStops, state.drawerIndex + 1);
    }
  });

  $("copyBriefBtn").onclick = async () => {
    const t = selectedTheme();
    if (!t) return;
    const req = localizeBackendText((t.Requirement && t.Requirement.Text) || "") || tr("mdNone");
    const app = localizeBackendText((t.Approach && t.Approach.Summary) || "") || tr("mdNone");
    const ver = t.Verification || {};
    const md = [
      `# ${t.Key} · ${t.Title}`,
      "",
      `## ${tr("secRequirement")}`,
      req,
      "",
      `## ${tr("secApproach")}`,
      app,
      ...(t.Approach && t.Approach.Highlights ? t.Approach.Highlights.map((h) => `- ${localizeBackendText(h)}`) : []),
      "",
      `## ${tr("secVerification")}`,
      `- ${tr("mdStatus")}${ver.Status || "unverified"}`,
      ver.Method ? `- ${tr("mdMethod")}${localizeBackendText(ver.Method)}` : "",
      ver.Result ? `- ${tr("mdResult")}${localizeBackendText(ver.Result)}` : "",
      ver.Uncovered ? `- ${tr("mdUncovered")}${localizeBackendText(ver.Uncovered)}` : "",
    ]
      .filter((x) => x !== "")
      .join("\n");
    try {
      await navigator.clipboard.writeText(md);
      showToast(tr("toastCopied"));
    } catch {
      showToast(tr("toastCopyErr"));
    }
  };

  $("newThemeBtn").onclick = () => $("newModal").classList.remove("hidden");
  $("closeModalBtn").onclick = () => $("newModal").classList.add("hidden");
  $("newModal").onclick = (e) => {
    if (e.target === $("newModal")) $("newModal").classList.add("hidden");
  };

  $("newThemeForm").onsubmit = async (e) => {
    e.preventDefault();
    if (state.busy) return;
    state.busy = true;
    const fd = new FormData(e.target);
    const key = String(fd.get("key") || "").trim();
    const title = String(fd.get("title") || "").trim();
    const requirement = String(fd.get("requirement") || "").trim();
    const approach = String(fd.get("approach") || "").trim();
    const verification = String(fd.get("verification") || "").trim();
    try {
      const res = await fetch("/api/dossiers", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Theworld-Action": "save",
        },
        body: JSON.stringify({
          Key: key || title,
          Theme: title,
          Requirement: requirement,
          Approach: approach,
          verification_method: verification,
          verification_result: verification,
          verification_status: verification ? "passed" : "unverified",
        }),
      });
      if (!res.ok) {
        showToast(tr("toastSaveErr", (await res.text()).trim() || res.status));
        return;
      }
      state.report = await res.json();
      state.selectedKey = key || title;
      $("newModal").classList.add("hidden");
      e.target.reset();
      showToast(tr("toastAddedTheme"));
      render();
    } catch (err) {
      showToast(tr("toastSaveExc", err.message));
    } finally {
      state.busy = false;
    }
  };

  init();
})();
