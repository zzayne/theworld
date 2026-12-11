(function () {
  const data = JSON.parse(document.getElementById("theworld-data").textContent);
  const roles = {
    en: {
      contract: "API contract",
      schema: "Data shape",
      core: "Core logic",
      ui: "Interface",
      config: "Configuration",
      test: "Tests",
      docs: "Docs",
    },
    zh: {
      contract: "接口契约",
      schema: "数据结构",
      core: "核心逻辑",
      ui: "视图交互",
      config: "配置工程",
      test: "测试覆盖",
      docs: "文档",
    },
  };
  const layerRole = {
    test: "test",
    docs: "docs",
    "db-migration": "schema",
    "api-route": "contract",
    "config-infra": "config",
    "frontend-ui": "ui",
    "backend-logic": "core",
    "auth-security": "core",
  };
  const copy = {
    en: {
      copy: "Copy tour",
      copied: "Copied",
      lang: "中文",
      search: "Search themes",
      themes: "Themes",
      onpage: "On this page",
      refs: "Reference",
      why: "01 · Why this changed",
      idea: "02 · AI's core thinking",
      outputs: "03 · Outputs & reliability",
      produced: "What was produced",
      reliable: "Whether it holds",
      tour: "Read the code along the idea",
      turns: "AI turn timeline",
      commits: "Git commits",
      index: "Full file index",
      other: "Unassigned",
      tickets: "Ticket context",
      verified: "Verified",
      caveats: "Caveats",
      checks: "Command records",
      tests: "Test files",
      changed: "Changed files",
      empty: "No changes in this range.",
      noMatch: "No matching themes.",
      noDiff: "No unified diff in this range.",
      emptyWhy: "No recorded reason for this change.",
      emptyIdea: "No design rationale was recorded.",
      plainIdea: "In plain terms",
      beforeFlow: "Before · how the issue happens",
      afterFlow: "After · how the change works",
      emptyEvidence: "This tour has no test changes or recorded command results.",
      symbols: "Changed symbols",
      close: "Close ×",
      prev: "Previous",
      next: "Next",
      station: "Stop",
      files: "files",
      details: "Details",
      overview: "Overview",
      passed: "Passed",
      failed: "Failed",
      running: "Running",
      added: "Added",
      modified: "Modified",
      removed: "Removed",
    },
    zh: {
      copy: "复制导览",
      copied: "已复制",
      lang: "EN",
      search: "搜索主题",
      themes: "变更主题",
      onpage: "导览目录",
      refs: "参考索引",
      why: "01 · 为什么变更",
      idea: "02 · AI 的思路与核心思想",
      outputs: "03 · 输出与可靠性",
      produced: "输出有没有",
      reliable: "输出是否可靠",
      tour: "顺着思路读代码",
      turns: "AI 轮次轨迹",
      commits: "Git 提交",
      index: "完整文件索引",
      other: "未归类",
      tickets: "工单上下文",
      verified: "已验证",
      caveats: "未覆盖与注意",
      checks: "命令执行记录",
      tests: "测试文件",
      changed: "改动文件",
      empty: "这个范围里没有变更。",
      noMatch: "没有匹配的主题。",
      noDiff: "这个范围里没有该文件的 Unified Diff。",
      emptyWhy: "当前范围没有记录变更动因。",
      emptyIdea: "当前范围没有记录设计思路。",
      plainIdea: "一句话讲懂",
      beforeFlow: "改动前 · 问题怎么发生",
      afterFlow: "改动后 · 方案如何生效",
      emptyEvidence: "当前导览未附带测试或命令运行记录。",
      symbols: "变更符号",
      close: "关闭 ×",
      prev: "上一站",
      next: "下一站",
      station: "站点",
      files: "个文件",
      details: "详情",
      overview: "总览",
      passed: "通过",
      failed: "失败",
      running: "进行中",
      added: "新增",
      modified: "修改",
      removed: "移除",
    },
  };
  let lang = data.language === "zh" ? "zh" : "en";
  let themeIndex = 0;
  let query = "";
  let sequence = [];
  let seqAt = 0;

  const tr = (key) => (copy[lang] && copy[lang][key]) || copy.en[key] || key;
  const esc = (value) =>
    String(value ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  const byPath = (files) => {
    const map = new Map();
    (files || []).forEach((file) => map.set(file.path, file));
    return map;
  };
  const globalFiles = byPath(data.files);
  const themes = () => data.themes || [];
  const single = () => themes().length <= 1;
  const visible = () => {
    const q = query.trim().toLowerCase();
    return themes()
      .map((theme, index) => ({ theme, index }))
      .filter(({ theme }) => {
        if (!q) return true;
        const tickets = (theme.tickets || []).map((t) => `${t.id} ${t.title}`).join(" ");
        const files = (theme.files || []).map((f) => f.path).join(" ");
        return `${theme.title} ${theme.key} ${theme.why || ""} ${theme.plain_idea || ""} ${theme.core_idea || ""} ${tickets} ${files}`
          .toLowerCase()
          .includes(q);
      });
  };
  const current = () => themes()[themeIndex] || null;
  const safeURL = (value) => {
    try {
      const url = new URL(value);
      if (url.protocol === "http:" || url.protocol === "https:") return url.href;
    } catch (_) {}
    return "";
  };
  const short = (hash) => (hash || "").slice(0, 12);
  const delta = (file) =>
    `<span class="add">+${file.added || 0}</span> <span class="del">-${file.deleted || 0}</span>`;
  const fileOf = (theme, path) => {
    const local = byPath(theme && theme.files).get(path);
    return local || globalFiles.get(path) || { path };
  };
  const stopText = (stop) => (stop && (stop.summary || stop.why_look)) || "";
  const outputLines = (theme) => {
    if (lang === "zh" && theme.outputs_zh && theme.outputs_zh.length) return theme.outputs_zh;
    return theme.outputs || [];
  };
  const reliability = (theme) => theme.reliability || {};
  const reliabilityText = (theme) => {
    const info = reliability(theme);
    if (lang === "zh" && theme.reliability_summary_zh) return theme.reliability_summary_zh;
    return info.summary || "";
  };
  const statusLabel = (status) => tr(status) || status || "";
  const roleName = (role) => {
    const key = layerRole[role] || role;
    const table = roles[lang] || roles.en;
    return (key && (table[key] || roles.en[key])) || key || "";
  };
  const changeView = (change) => {
    switch (String(change || "").toLowerCase()) {
      case "added":
        return { cls: "add", glyph: "+", label: tr("added") };
      case "removed":
      case "deleted":
        return { cls: "del", glyph: "-", label: tr("removed") };
      case "modified":
        return { cls: "mod", glyph: "~", label: tr("modified") };
      default:
        return { cls: "", glyph: "", label: change || "" };
    }
  };
  const changeText = (change) => {
    const view = changeView(change);
    if (!view.label) return "";
    return view.glyph ? `${view.glyph} ${view.label}` : view.label;
  };

  function compactBranch(repo, branch) {
    const name = String(branch || "").trim();
    const base = String(repo || "").trim();
    if (!name || name === base) return "";
    if (!base) return name;
    const parts = name.split("/");
    if (!parts.some((part) => part === base)) return name;
    return parts.filter((part) => part && part !== base).join("/");
  }

  function formatWhen(iso) {
    if (!iso) return { label: "", title: "" };
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return { label: String(iso), title: String(iso) };
    const locale = lang === "zh" ? "zh-CN" : "en";
    const parts = new Intl.DateTimeFormat(locale, {
      month: lang === "zh" ? "2-digit" : "short",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      hourCycle: "h23",
    }).formatToParts(date);
    const pick = (type) => {
      const part = parts.find((item) => item.type === type);
      return part ? part.value : "";
    };
    const hour = pick("hour").padStart(2, "0");
    const minute = pick("minute").padStart(2, "0");
    let label;
    if (lang === "zh") {
      const month = pick("month").replace(/\D/g, "") || pick("month");
      const day = pick("day").replace(/\D/g, "") || pick("day");
      label = `${month}-${day} ${hour}:${minute}`;
    } else {
      label = `${pick("month")} ${pick("day")}, ${hour}:${minute}`;
    }
    const full = new Intl.DateTimeFormat(locale, { dateStyle: "full", timeStyle: "long" }).format(date);
    return { label, title: `${full} · ${iso}` };
  }

  function plainIdeaBlock(theme) {
    const text = (theme.plain_idea || "").trim();
    if (!text) return "";
    return `<aside class="plain-idea"><p class="plain-kicker">${esc(tr("plainIdea"))}</p><p class="plain-text">${esc(text)}</p></aside>`;
  }

  function flowArrow() {
    return `<span class="flow-arrow" aria-hidden="true"><svg viewBox="0 0 20 20" width="18" height="18" focusable="false"><path d="M4 10h10M11 5l5 5-5 5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg></span>`;
  }

  function flowChain(steps) {
    return (steps || [])
      .map((step, index) => {
        const kind = step.kind === "issue" || step.kind === "fix" ? ` ${step.kind}` : "";
        const arrow = index === steps.length - 1 ? "" : flowArrow();
        const detail = (step.detail || "").trim();
        return `<div class="flow-unit"><div class="flow-step${kind}"><strong class="flow-name">${esc(step.label || "")}</strong>${detail ? `<p class="flow-detail">${esc(detail)}</p>` : ""}</div>${arrow}</div>`;
      })
      .join("");
  }

  function flowSide(title, steps, side) {
    if (!steps || !steps.length) return "";
    return `<div class="flow-side ${side}"><p class="flow-kicker">${esc(title)}</p><div class="flow-chain">${flowChain(steps)}</div></div>`;
  }

  function causalFlowBlock(theme) {
    const flow = theme.causal_flow;
    if (!flow) return "";
    const before = flow.before || [];
    const after = flow.after || [];
    if (!before.length && !after.length) return "";
    return `<div class="causal-flow">${flowSide(flow.before_title || tr("beforeFlow"), before, "before")}${flowSide(flow.after_title || tr("afterFlow"), after, "after")}</div>`;
  }

  function flowLabels(steps) {
    return (steps || [])
      .map((step) => (step.label || step.detail || "").trim())
      .filter(Boolean)
      .join(" → ");
  }

  function causalFlowMarkdown(theme) {
    const flow = theme.causal_flow;
    if (!flow) return [];
    const colon = lang === "zh" ? "：" : ": ";
    const lines = [];
    const before = flowLabels(flow.before);
    const after = flowLabels(flow.after);
    if (before) lines.push(`${flow.before_title || tr("beforeFlow")}${colon}${before}`);
    if (after) lines.push(`${flow.after_title || tr("afterFlow")}${colon}${after}`);
    return lines;
  }

  function markdown(theme) {
    if (!theme) return "";
    const lines = [`# ${theme.title || ""}`, "", `## ${tr("why")}`, "", theme.why || tr("emptyWhy")];
    if (theme.tickets && theme.tickets.length) {
      lines.push("", `### ${tr("tickets")}`);
      theme.tickets.forEach((ticket) => {
        let row = `- ${ticket.id || ""}`;
        if (ticket.title) row += ` · ${ticket.title}`;
        if (ticket.status) row += ` (${ticket.status})`;
        lines.push(row);
        if (ticket.summary) lines.push(`  ${ticket.summary}`);
      });
    }
    lines.push("", `## ${tr("idea")}`, "");
    if ((theme.plain_idea || "").trim()) lines.push(`**${tr("plainIdea")}.** ${theme.plain_idea.trim()}`, "");
    lines.push(theme.core_idea || tr("emptyIdea"));
    const flowLines = causalFlowMarkdown(theme);
    if (flowLines.length) lines.push("", ...flowLines);
    (theme.approach_bullets || []).forEach((item) => lines.push(`- ${item}`));
    if (theme.tour_stops && theme.tour_stops.length) {
      lines.push("", `### ${tr("tour")}`, "");
      theme.tour_stops.forEach((stop, i) => {
        lines.push(`${i + 1}. **${stop.title || stop.file}** · ${roleName(stop.role) || ""} · \`${stop.file || ""}\``);
        const note = stopText(stop);
        if (note) lines.push(`   ${note}`);
      });
    }
    lines.push("", `## ${tr("outputs")}`, "", `### ${tr("produced")}`, "");
    const produced = outputLines(theme);
    if (produced.length) produced.forEach((item) => lines.push(`- ${item}`));
    else lines.push(`- ${tr("empty")}`);
    (theme.test_files || []).forEach((path) => lines.push(`- \`${path}\``));
    lines.push("", `### ${tr("reliable")}`, "");
    const info = reliability(theme);
    const summary = reliabilityText(theme);
    const checks = info.checks || [];
    if (summary) lines.push(summary, "");
    (info.verified || []).forEach((item) => lines.push(`- ${item}`));
    (info.caveats || []).forEach((item) => lines.push(`- ${item}`));
    checks.forEach((check) => {
      let row = `- \`${check.command || ""}\` · ${check.status || ""}`;
      if (check.duration_ms) row += ` · ${check.duration_ms} ms`;
      if (check.output) row += ` — ${check.output}`;
      lines.push(row);
    });
    if (!summary && !(info.verified || []).length && !(info.caveats || []).length && !checks.length) {
      lines.push(tr("emptyEvidence"));
    }
    return lines.join("\n").trim() + "\n";
  }

  async function copyTour() {
    const text = markdown(current());
    const button = document.getElementById("copy");
    try {
      await navigator.clipboard.writeText(text);
    } catch (_) {
      const area = document.createElement("textarea");
      area.value = text;
      document.body.append(area);
      area.select();
      document.execCommand("copy");
      area.remove();
    }
    button.textContent = tr("copied");
    setTimeout(() => {
      button.textContent = tr("copy");
    }, 1200);
  }

  function isDiffNoise(line) {
    return (
      line.startsWith("diff --git ") ||
      line.startsWith("index ") ||
      line.startsWith("--- ") ||
      line.startsWith("+++ ") ||
      line.startsWith("new file mode ") ||
      line.startsWith("deleted file mode ") ||
      line.startsWith("old mode ") ||
      line.startsWith("new mode ") ||
      line.startsWith("similarity index ") ||
      line.startsWith("rename from ") ||
      line.startsWith("rename to ") ||
      line.startsWith("Binary files ")
    );
  }

  function highlight(diff) {
    if (!diff) return `<span class="line filemeta">${esc(tr("noDiff"))}</span>`;
    const lines = diff.split("\n");
    if (lines.length && lines[lines.length - 1] === "") lines.pop();
    const kept = lines.filter((line) => !isDiffNoise(line));
    if (!kept.length) return `<span class="line filemeta">${esc(tr("noDiff"))}</span>`;
    return kept
      .map((line) => {
        let cls = "";
        if (line.startsWith("+") && !line.startsWith("+++")) cls = "add";
        else if (line.startsWith("-") && !line.startsWith("---")) cls = "del";
        else if (line.startsWith("@@")) cls = "hunk";
        else if (/^(diff |index |---|\+\+\+)/.test(line)) cls = "filemeta";
        return `<span class="line ${cls}">${esc(line) || " "}</span>`;
      })
      .join("");
  }

  function openAt(list, index) {
    sequence = list;
    seqAt = index;
    const item = sequence[seqAt];
    if (!item) return;
    const theme = themes()[item.theme];
    const file = fileOf(theme, item.path);
    const stop = item.stop;
    const box = document.getElementById("drawer");
    document.getElementById("drawer-title").textContent = (stop && stop.title) || file.path || "";
    document.getElementById("drawer-summary").textContent = stopText(stop);
    const role = roleName((stop && stop.role) || file.layer || "");
    const progress = document.getElementById("drawer-progress");
    progress.innerHTML = `<span class="where">${esc(tr("station"))} ${seqAt + 1} / ${sequence.length}</span>${role ? `<span class="badge">${esc(role)}</span>` : ""}`;
    const symbols = document.getElementById("drawer-symbols");
    const names = file.symbols || [];
    symbols.innerHTML = names.length
      ? `<div class="symbol-block"><p class="meta">${esc(tr("symbols"))}</p><div class="chips symbols">${names
          .map((s) => {
            const view = changeView(s.change);
            const dot = view.cls ? `<span class="dot" aria-hidden="true"></span>` : "";
            return `<span class="chip sym ${view.cls}" title="${esc(view.glyph || s.change || "")}">${dot}${view.label ? esc(view.label) + " " : ""}${esc(s.name)}</span>`;
          })
          .join("")}</div></div>`
      : "";
    const head = document.getElementById("diff-head");
    head.innerHTML = `<code>${esc(file.path || "")}</code><span class="diff-stat"><span class="add">+${file.added || 0}</span><span class="del">-${file.deleted || 0}</span></span>`;
    document.getElementById("drawer-diff").innerHTML = highlight(file.diff);
    document.getElementById("prev").disabled = seqAt <= 0;
    document.getElementById("next").disabled = seqAt >= sequence.length - 1;
    if (!box.open) {
      box.showModal();
      // Dialogs focus the first button, which paints a ring before anyone tabs.
      box.focus();
    }
  }

  function sequenceFor(themeIndexValue, path) {
    const theme = themes()[themeIndexValue];
    const stops = (theme && theme.tour_stops) || [];
    const source = stops.length
      ? stops.map((stop) => ({ theme: themeIndexValue, path: stop.file, stop }))
      : ((theme && theme.files) || []).map((file) => ({ theme: themeIndexValue, path: file.path }));
    let index = source.findIndex((item) => item.path === path);
    if (index < 0) {
      source.push({ theme: themeIndexValue, path });
      index = source.length - 1;
    }
    return { source, index };
  }

  function openPath(themeIndexValue, path) {
    const { source, index } = sequenceFor(themeIndexValue, path);
    openAt(source, index);
  }

  function applyChrome() {
    document.documentElement.lang = lang === "zh" ? "zh" : "en";
    document.title = data.title || `${data.repo} · The World`;
    document.querySelectorAll("[data-label]").forEach((el) => {
      const key = el.dataset.label;
      if (copy.en[key]) el.textContent = tr(key);
    });
    const search = document.getElementById("q");
    if (search && document.activeElement !== search) search.placeholder = tr("search");
    else if (search && !search.placeholder) search.placeholder = tr("search");
    const repo = document.getElementById("repo");
    if (!repo) return;
    const branch = compactBranch(data.repo, data.branch);
    const when = formatWhen(data.generated_at);
    const bits = [];
    if (data.repo) bits.push(`<span class="repo-name">${esc(data.repo)}</span>`);
    if (branch) bits.push(`<span class="pill" title="${esc(data.branch || "")}">${esc(branch)}</span>`);
    if (data.range) bits.push(`<span class="repo-range">${esc(data.range)}</span>`);
    if (when.label) bits.push(`<time datetime="${esc(data.generated_at || "")}" title="${esc(when.title)}">${esc(when.label)}</time>`);
    repo.innerHTML = bits.join("");
    repo.title = [data.repo, data.branch, data.range, when.title || data.generated_at].filter(Boolean).join(" · ");
  }

  function tocLink(anchor, label) {
    return `<button type="button" class="toc-link" data-anchor="${esc(anchor)}">${esc(label)}</button>`;
  }

  function renderTOC() {
    const theme = themes()[0];
    if (!theme) {
      return `<p class="empty">${esc(tr("empty"))}</p>${tocLink("sec-refs", tr("refs"))}`;
    }
    const stops = (theme.tour_stops || [])
      .map((stop, i) => {
        return `<button type="button" class="toc-stop" data-path="${esc(stop.file || "")}" data-theme="0"><span class="ord">${i + 1}</span><span>${esc(stop.title || stop.file || "")}</span></button>`;
      })
      .join("");
    return [
      tocLink("sec-why", tr("why")),
      tocLink("sec-idea", tr("idea")),
      stops ? `<p class="toc-note meta">${esc(tr("tour"))}</p><div class="toc-stops">${stops}</div>` : "",
      tocLink("sec-outputs", tr("outputs")),
      tocLink("sec-refs", tr("refs")),
    ].join("");
  }

  function renderSidebar() {
    const host = document.getElementById("themes");
    const label = document.getElementById("side-label");
    const count = document.getElementById("side-count");
    const search = document.getElementById("search");
    if (single()) {
      if (label) label.textContent = tr("onpage");
      if (count) count.hidden = true;
      if (search) search.hidden = true;
      host.innerHTML = renderTOC();
      markTOC();
      return;
    }
    if (label) label.textContent = tr("themes");
    if (search) search.hidden = false;
    const list = visible();
    if (count) {
      count.hidden = false;
      count.textContent = String(list.length);
    }
    if (!list.length) {
      host.innerHTML = `<p class="empty">${esc(themes().length ? tr("noMatch") : tr("empty"))}</p>`;
      return;
    }
    if (!list.some((item) => item.index === themeIndex)) themeIndex = list[0].index;
    host.innerHTML = list
      .map(({ theme, index }) => {
        const n = (theme.files || []).length;
        const mark = theme.turns && theme.turns.length ? `<i class="turn-mark"></i>` : "";
        const active = index === themeIndex;
        return `<button type="button" class="theme-btn${active ? " active" : ""}" data-theme="${index}"${active ? ` aria-current="page"` : ""}>
          <span class="title"><span class="num">${index + 1}</span> ${esc(theme.title || "")}</span>
          <span class="row">${mark}<span>${n} ${esc(tr("files"))}</span><span class="add">+${theme.added || 0}</span><span class="del">-${theme.deleted || 0}</span></span>
        </button>`;
      })
      .join("");
  }

  function markTOC() {
    const links = [...document.querySelectorAll(".toc-link")];
    if (!links.length) return;
    let current = links[0];
    links.forEach((link) => {
      const el = document.getElementById(link.dataset.anchor);
      if (el && el.getBoundingClientRect().top <= 90) current = link;
    });
    links.forEach((link) => link.classList.toggle("active", link === current));
  }

  function chips(items, kind) {
    return (items || [])
      .map((item) => {
        const change = changeText(item.change);
        return `<button type="button" class="chip ${kind}" data-path="${esc(item.file)}" data-theme="${themeIndex}">${esc(kind === "sql" ? "SQL" : "API")}${change ? " " + esc(change) : ""} ${esc(item.declaration || "")}</button>`;
      })
      .join("");
  }

  function fileIndex() {
    const rows = (data.files || [])
      .map((file) => {
        const other = (data.unassigned || []).includes(file.path);
        const layer = roleName(file.layer);
        const meta = [layer, other ? tr("other") : ""].filter(Boolean).join(" · ");
        return `<button type="button" class="index-row" data-path="${esc(file.path)}" data-theme="${themeIndex}"><code>${esc(file.path)}</code> ${meta ? `<span class="meta">${esc(meta)}</span>` : ""} ${delta(file)}</button>`;
      })
      .join("");
    return `<details class="fold ref"><summary>${esc(tr("index"))}</summary><div class="index">${rows || `<p class="empty">${esc(tr("empty"))}</p>`}</div></details>`;
  }

  function statLine(range, files, added, deleted) {
    const bits = [];
    if (range) bits.push(esc(range));
    bits.push(`${files} ${esc(tr("files"))}`);
    return `${bits.join(" · ")} <span class="add">+${added || 0}</span> <span class="del">-${deleted || 0}</span>`;
  }

  function overviewCard() {
    if (!(data.title || data.summary)) return "";
    return `<section class="overview card"><p class="meta">${esc(tr("overview"))}</p>${data.title ? `<h2>${esc(data.title)}</h2>` : ""}${data.summary ? `<p class="prose">${esc(data.summary)}</p>` : ""}<p class="stats">${statLine(data.range, (data.files || []).length, data.added, data.deleted)}</p></section>`;
  }

  function references(commitsHTML) {
    return `<div id="sec-refs">${commitsHTML || ""}${fileIndex()}</div>`;
  }

  function renderMain() {
    const theme = current();
    const main = document.getElementById("main");
    const many = themes().length > 1;
    const hasOverview = !!(data.title || data.summary);
    if (!theme) {
      main.innerHTML = `<div class="doc">${overviewCard()}<p class="empty">${esc(tr("empty"))}</p>${references("")}</div>`;
      return;
    }
    const stops = (theme.tour_stops || [])
      .map((stop, i) => {
        const file = fileOf(theme, stop.file);
        const role = roleName(stop.role);
        return `<button type="button" class="stop" data-path="${esc(stop.file)}" data-theme="${themeIndex}">
          <span class="ord">${i + 1}</span>
          <span>
            ${role ? `<span class="badge">${esc(role)}</span>` : ""}<strong>${esc(stop.title || stop.file || "")}</strong>
            <div class="meta">${esc(stop.file || "")}${stop.symbol ? " · " + esc(stop.symbol) : ""} · ${delta(file)}</div>
            <div class="why">${esc(stopText(stop))}</div>
          </span>
        </button>`;
      })
      .join("");
    const tickets = (theme.tickets || [])
      .map((ticket) => {
        const href = safeURL(ticket.url);
        const link = href ? `<a href="${esc(href)}" target="_blank" rel="noreferrer">${esc(href)}</a>` : "";
        const meta = [ticket.status, ticket.priority, ticket.assignee].filter(Boolean).join(" · ");
        const body = ticket.body
          ? `<details><summary>${esc(tr("details"))}</summary><p class="prose">${esc(ticket.body)}</p></details>`
          : "";
        return `<article class="ticket"><header><strong>${esc(ticket.id || "")}</strong> ${esc(ticket.title || "")} <span class="meta">${esc(meta)}</span></header>${link ? `<div class="meta">${link}</div>` : ""}${ticket.summary ? `<p class="why">${esc(ticket.summary)}</p>` : ""}${body}</article>`;
      })
      .join("");
    const turns = (theme.turns || [])
      .map((turn) => {
        const files = (turn.files || [])
          .map(
            (path) =>
              `<button type="button" class="chip" data-path="${esc(path)}" data-theme="${themeIndex}">${esc(path)}</button>`
          )
          .join("");
        const checks = (turn.checks || [])
          .map((check) => `<li><code>${esc(check.command || "")}</code> ${esc(statusLabel(check.status))}</li>`)
          .join("");
        return `<article class="turn"><header><strong>${esc(turn.agent || "")}</strong> <span class="meta">${esc(turn.turn_id || "")} · ${esc(turn.timestamp || "")}</span></header>${turn.prompt ? `<p class="why">${esc(turn.prompt)}</p>` : ""}${turn.summary ? `<p class="why">${esc(turn.summary)}</p>` : ""}${files ? `<div class="chips">${files}</div>` : ""}${checks ? `<ul class="bullets">${checks}</ul>` : ""}</article>`;
      })
      .join("");
    const commits = (theme.commits || [])
      .map(
        (commit) =>
          `<div class="commit"><code>${esc(short(commit.hash))}</code> ${esc(commit.subject || "")} <span class="meta">${esc(commit.author || "")}</span></div>`
      )
      .join("");
    const bullets = (theme.approach_bullets || []).map((item) => `<li>${esc(item)}</li>`).join("");
    const produced = outputLines(theme).map((item) => `<li>${esc(item)}</li>`).join("");
    const testTags = (theme.test_files || [])
      .map((path) => `<span class="chip test">${esc(path)}</span>`)
      .join("");
    const fileChips = (theme.files || [])
      .map(
        (file) =>
          `<button type="button" class="chip" data-path="${esc(file.path)}" data-theme="${themeIndex}">${esc(file.path)} ${delta(file)}</button>`
      )
      .join("");
    const info = reliability(theme);
    const checks = (info.checks || [])
      .map((check) => {
        const status = check.status || "";
        const duration = check.duration_ms ? `<span class="meta">${esc(String(check.duration_ms))} ms</span>` : "";
        return `<article class="check"><header><code>${esc(check.command || "")}</code> <span class="badge ${esc(status)}">${esc(statusLabel(status))}</span> ${duration}</header>${check.output ? `<p class="why">${esc(check.output)}</p>` : ""}</article>`;
      })
      .join("");
    const verified = (info.verified || []).map((item) => `<li>${esc(item)}</li>`).join("");
    const caveats = (info.caveats || []).map((item) => `<li>${esc(item)}</li>`).join("");
    const summary = reliabilityText(theme);
    const hasEvidence = summary || verified || caveats || checks;
    const contract = chips(theme.api_changes, "api") + chips(theme.schema_changes, "sql");
    const singleHero = !many && hasOverview;
    let head = "";
    if (singleHero) {
      const h1 = data.title || theme.title || "";
      const kicker = [`<span class="num">01</span>`];
      if (theme.key) kicker.push(esc(theme.key));
      if (data.title && theme.title && data.title !== theme.title) kicker.push(esc(theme.title));
      head = `<header class="hero"><p class="kicker">${kicker.join(" · ")}</p><h1>${esc(h1)}</h1>${data.summary ? `<p class="prose">${esc(data.summary)}</p>` : ""}<p class="stats">${statLine(data.range, (data.files || []).length, data.added, data.deleted)}</p></header>`;
    } else if (many && hasOverview) {
      head = `${overviewCard()}<p class="kicker"><span class="num">${themeIndex + 1}</span>${theme.key ? " " + esc(theme.key) : ""}</p><h1>${esc(theme.title || "")}</h1>`;
    } else {
      head = `<p class="kicker"><span class="num">${String(themeIndex + 1).padStart(2, "0")}</span>${theme.key ? " " + esc(theme.key) : ""}</p><h1>${esc(theme.title || "")}</h1>`;
    }
    const outputStats = singleHero
      ? ""
      : `<p class="stats">${(theme.files || []).length} ${esc(tr("files"))} <span class="add">+${theme.added || 0}</span> <span class="del">-${theme.deleted || 0}</span></p>`;
    const commitBlock = commits
      ? `<details class="fold ref"><summary>${esc(tr("commits"))}</summary><div class="commits">${commits}</div></details>`
      : "";
    main.innerHTML = `<div class="doc">${[
      head,
      `<section class="pillar" id="sec-why"><h2>${esc(tr("why"))}</h2>${theme.why ? `<p class="prose">${esc(theme.why)}</p>` : `<p class="empty">${esc(tr("emptyWhy"))}</p>`}${tickets ? `<h3>${esc(tr("tickets"))}</h3><div class="timeline">${tickets}</div>` : ""}</section>`,
      `<section class="pillar" id="sec-idea"><h2>${esc(tr("idea"))}</h2>${plainIdeaBlock(theme)}${theme.core_idea ? `<p class="prose">${esc(theme.core_idea)}</p>` : `<p class="empty">${esc(tr("emptyIdea"))}</p>`}${causalFlowBlock(theme)}${bullets ? `<ul class="bullets">${bullets}</ul>` : ""}${contract ? `<div class="chips">${contract}</div>` : ""}<h3>${esc(tr("tour"))}</h3><div class="stops">${stops || `<p class="empty">—</p>`}</div>${turns ? `<details class="fold"><summary>${esc(tr("turns"))}</summary><div class="timeline">${turns}</div></details>` : ""}</section>`,
      `<section class="pillar" id="sec-outputs"><h2>${esc(tr("outputs"))}</h2><h3>${esc(tr("produced"))}</h3>${produced ? `<ul class="bullets">${produced}</ul>` : `<p class="empty">${esc(tr("empty"))}</p>`}${outputStats}${testTags ? `<p class="meta">${esc(tr("tests"))}</p><div class="chips">${testTags}</div>` : ""}${fileChips ? `<p class="meta">${esc(tr("changed"))}</p><div class="chips">${fileChips}</div>` : ""}<h3>${esc(tr("reliable"))}</h3>${summary ? `<p class="prose">${esc(summary)}</p>` : ""}${verified ? `<p class="meta">${esc(tr("verified"))}</p><ul class="bullets">${verified}</ul>` : ""}${caveats ? `<p class="meta">${esc(tr("caveats"))}</p><ul class="bullets">${caveats}</ul>` : ""}${checks ? `<p class="meta">${esc(tr("checks"))}</p><div class="checks">${checks}</div>` : ""}${hasEvidence ? "" : `<p class="empty">${esc(tr("emptyEvidence"))}</p>`}</section>`,
      references(commitBlock),
    ].join("")}</div>`;
    markTOC();
  }

  function boot() {
    applyChrome();
    document.getElementById("copy").onclick = copyTour;
    document.getElementById("lang").onclick = () => {
      lang = lang === "zh" ? "en" : "zh";
      applyChrome();
      renderSidebar();
      renderMain();
      if (document.getElementById("drawer").open) openAt(sequence, seqAt);
    };
    const search = document.getElementById("q");
    search.oninput = () => {
      const before = themeIndex;
      query = search.value;
      renderSidebar();
      if (themeIndex !== before) renderMain();
    };
    document.getElementById("themes").onclick = (event) => {
      const anchor = event.target.closest("[data-anchor]");
      if (anchor) {
        const target = document.getElementById(anchor.dataset.anchor);
        if (target) target.scrollIntoView({ behavior: "smooth", block: "start" });
        document.querySelectorAll(".toc-link").forEach((el) => el.classList.toggle("active", el === anchor));
        return;
      }
      const pathButton = event.target.closest("[data-path]");
      if (pathButton) {
        openPath(Number(pathButton.dataset.theme || 0), pathButton.dataset.path);
        return;
      }
      const button = event.target.closest("[data-theme]");
      if (!button) return;
      themeIndex = Number(button.dataset.theme);
      renderSidebar();
      renderMain();
    };
    document.getElementById("main").onclick = (event) => {
      const button = event.target.closest("[data-path]");
      if (!button) return;
      openPath(Number(button.dataset.theme ?? themeIndex), button.dataset.path);
    };
    document.getElementById("close").onclick = () => document.getElementById("drawer").close();
    document.getElementById("prev").onclick = () => openAt(sequence, seqAt - 1);
    document.getElementById("next").onclick = () => openAt(sequence, seqAt + 1);
    window.addEventListener("scroll", markTOC, { passive: true });
    renderSidebar();
    renderMain();
  }

  document.addEventListener("keydown", (event) => {
    const box = document.getElementById("drawer");
    if (!box || !box.open) return;
    if (event.key === "Escape") return;
    if (["ArrowLeft", "ArrowRight", "[", "]"].includes(event.key)) {
      event.preventDefault();
      if (event.key === "ArrowLeft" || event.key === "[") openAt(sequence, Math.max(0, seqAt - 1));
      if (event.key === "ArrowRight" || event.key === "]") openAt(sequence, Math.min(sequence.length - 1, seqAt + 1));
    }
  });

  boot();
})();
