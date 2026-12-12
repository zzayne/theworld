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
      test: "测试代码",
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
      stopTime: "Stop time!",
      copy: "Copy tour",
      copied: "Copied",
      copyFailed: "Copy failed",
      lang: "中文",
      search: "Search themes",
      themes: "Themes",
      onpage: "On this page",
      refs: "Reference",
      expand: "Show sidebar",
      collapse: "Hide sidebar",
      why: "Why this changed",
      idea: "How it works",
      outputs: "Outputs & reliability",
      decisions: "Design choices",
      tradeoff: "Trade-off",
      examples: "Behavior by input",
      input: "Input",
      shared: "Selected changes",
      git: "From Git",
      produced: "Changes",
      reliable: "Verification",
      tour: "Code walkthrough",
      turns: "Session history",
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
      beforeFlow: "Before",
      afterFlow: "After",
      viewCode: "View code",
      viewTest: "View test",
      noFocus: "No unique match in this diff",
      emptyEvidence: "This tour has no test changes or recorded command results.",
      symbols: "Changed symbols",
      close: "Close ×",
      prev: "Previous",
      next: "Next",
      station: "Stop",
      file: "File",
      missingFile: "File outside this range",
      files: "files",
      details: "Details",
      overview: "Overview",
      passed: "Passed",
      failed: "Failed",
      running: "Running",
      unknown: "Unknown",
      session: "From session",
      guide: "From guide",
      added: "Added",
      modified: "Modified",
      removed: "Removed",
    },
    zh: {
      stopTime: "时间，停止吧！",
      copy: "复制导览",
      copied: "已复制",
      copyFailed: "复制失败",
      lang: "EN",
      search: "搜索主题",
      themes: "变更主题",
      onpage: "导览目录",
      refs: "参考索引",
      expand: "展开侧栏",
      collapse: "收起侧栏",
      why: "为什么变更",
      idea: "实现思路",
      outputs: "输出与可靠性",
      decisions: "方案取舍",
      tradeoff: "代价与边界",
      examples: "输入与输出对照",
      input: "输入",
      shared: "精选变更",
      git: "来自 Git",
      produced: "变更内容",
      reliable: "验证结果",
      tour: "代码导览",
      turns: "会话记录",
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
      beforeFlow: "改动前",
      afterFlow: "改动后",
      viewCode: "看代码",
      viewTest: "看测试",
      noFocus: "未能在差异中唯一定位",
      emptyEvidence: "当前导览未附带测试或命令运行记录。",
      symbols: "变更符号",
      close: "关闭 ×",
      prev: "上一站",
      next: "下一站",
      station: "站点",
      file: "文件",
      missingFile: "文件不在当前变更范围内",
      files: "个文件",
      details: "详情",
      overview: "总览",
      passed: "通过",
      failed: "失败",
      running: "进行中",
      unknown: "结果未知",
      session: "来自会话",
      guide: "来自导览",
      added: "新增",
      modified: "修改",
      removed: "移除",
    },
  };
  let lang = data.language === "zh" ? "zh" : "en";
  let themeIndex = 0;
  let query = "";
  let chosenAnchor = null;
  let sequence = [];
  let seqAt = 0;
  const narrow = window.matchMedia("(max-width: 860px)");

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
        const stops = (theme.tour_stops || []).map((s) => `${s.title} ${s.symbol || ""}`).join(" ");
        const decisions = (theme.decisions || []).map((d) => [d.choice, d.reason, d.tradeoff].join(" ")).join(" ");
        const examples = (theme.examples || []).map((e) => [e.input, e.before, e.after].join(" ")).join(" ");
        return `${theme.title} ${theme.key} ${theme.why || ""} ${theme.plain_idea || ""} ${theme.core_idea || ""} ${tickets} ${files} ${stops} ${decisions} ${examples}`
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
    return local || globalFiles.get(path) || { path, missing: true };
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

  function flowStop(theme, step) {
    return step.stop_id ? (theme.tour_stops || []).findIndex((stop) => stop.id === step.stop_id) : -1;
  }

  function storyLink(theme, item) {
    const i = flowStop(theme, item);
    if (i < 0) return "";
    const stop = theme.tour_stops[i];
    const label = tr(stop.role === "test" ? "viewTest" : "viewCode");
    return `<button type="button" class="story-link" data-path="${esc(stop.file)}" data-theme="${themeIndex}" data-stop-index="${i}" data-side="after" aria-haspopup="dialog">${esc(label)}<span aria-hidden="true"> ↗</span><span class="sr"> · ${esc(item.input || item.choice)} · ${esc(stop.title || stop.file)}</span></button>`;
  }

  function decisionBlock(theme) {
    if (!theme.decisions?.length) return "";
    return `<h3>${esc(tr("decisions"))}</h3>` + theme.decisions.map((d) =>
      `<article class="decision"><strong>${esc(d.choice)}</strong> ${storyLink(theme, d)}
        <p class="prose">${esc(d.reason)}</p>
        ${d.tradeoff ? `<p class="tradeoff"><span>${esc(tr("tradeoff"))}</span> ${esc(d.tradeoff)}</p>` : ""}
      </article>`
    ).join("");
  }

  function exampleBlock(theme) {
    const examples = theme.examples || [];
    if (!examples.length) return "";
    const before = examples.some((e) => e.before);
    const cells = (e) => [
      ["input", e.input],
      ...(before ? [["beforeFlow", e.before || "—"]] : []),
      ["afterFlow", e.after],
    ];
    return `<h3 id="example-title">${esc(tr("examples"))}</h3><table aria-labelledby="example-title" class="examples">
      <thead><tr>${cells(examples[0]).map(([key]) => `<th scope="col">${esc(tr(key))}</th>`).join("")}</tr></thead>
      <tbody>${examples.map((e) => `<tr>${cells(e).map(([key, text]) => {
        const tag = key === "input" ? 'th scope="row"' : "td";
        const link = key === "input" ? storyLink(theme, e) : "";
        return `<${tag}><span class="case-label" aria-hidden="true">${esc(tr(key))}</span><span class="case-value">${esc(text)}${link}</span></${key === "input" ? "th" : "td"}>`;
      }).join("")}</tr>`).join("")}</tbody></table>`;
  }

  function flowChain(theme, steps, side) {
    return (steps || [])
      .map((step, index) => {
        const kind = step.kind === "issue" || step.kind === "fix" ? ` ${step.kind}` : "";
        const arrow = index === steps.length - 1 ? "" : flowArrow();
        const detail = (step.detail || "").trim();
        const text = `<strong class="flow-name">${esc(step.label)}</strong>${detail ? `<span class="flow-detail">${esc(detail)}</span>` : ""}`;
        const i = flowStop(theme, step);
        if (i < 0) return `<div class="flow-unit"><div class="flow-step${kind}">${text}</div>${arrow}</div>`;
        const stop = theme.tour_stops[i];
        const action = tr(stop.role === "test" ? "viewTest" : "viewCode");
        const target = [stop.file, stop.symbol].filter(Boolean).join(" · ");
        return `<div class="flow-unit"><button type="button" class="flow-step${kind}" data-path="${esc(stop.file)}" data-theme="${themeIndex}" data-stop-index="${i}" data-side="${side}" aria-haspopup="dialog" title="${esc(target)}">
          ${text}<span class="flow-link">${esc(action)}<span aria-hidden="true"> ↗</span><span class="sr"> · ${esc(target)}</span></span>
        </button>${arrow}</div>`;
      })
      .join("");
  }

  function flowSide(theme, title, steps, side) {
    if (!steps || !steps.length) return "";
    return `<div class="flow-side ${side}"><p class="flow-kicker">${esc(title)}</p><div class="flow-chain">${flowChain(theme, steps, side)}</div></div>`;
  }

  function causalFlowBlock(theme) {
    const flow = theme.causal_flow;
    if (!flow) return "";
    const before = flow.before || [];
    const after = flow.after || [];
    if (!before.length && !after.length) return "";
    return `<div class="causal-flow">${flowSide(theme, flow.before_title || tr("beforeFlow"), before, "before")}${flowSide(theme, flow.after_title || tr("afterFlow"), after, "after")}</div>`;
  }

  function flowLabels(theme, steps) {
    return (steps || [])
      .map((step) => {
        const label = (step.label || step.detail || "").trim();
        const i = flowStop(theme, step);
        return i < 0 ? label : `${label} (${tr("station")} ${i + 1})`;
      })
      .filter(Boolean)
      .join(" → ");
  }

  function causalFlowMarkdown(theme) {
    const flow = theme.causal_flow;
    if (!flow) return [];
    const colon = lang === "zh" ? "：" : ": ";
    const lines = [];
    const before = flowLabels(theme, flow.before);
    const after = flowLabels(theme, flow.after);
    if (before) lines.push(`${flow.before_title || tr("beforeFlow")}${colon}${before}`);
    if (after) lines.push(`${flow.after_title || tr("afterFlow")}${colon}${after}`);
    return lines;
  }

  function markdown(theme) {
    if (!theme) return "";
    const lines = [`# ${single() && data.title ? data.title : theme.title || ""}`];
    if (single() && data.summary) lines.push("", data.summary);
    lines.push("", `## ${tr("why")}`, "", theme.why || tr("emptyWhy"));
    if (theme.why_source) lines.push(`_${tr(theme.why_source)}_`);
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
    if (theme.core_idea) lines.push(theme.core_idea);
    else if (!theme.plain_idea && !theme.causal_flow && !theme.decisions?.length) lines.push(tr("emptyIdea"));
    if (theme.idea_source) lines.push(`_${tr(theme.idea_source)}_`);
    const flowLines = causalFlowMarkdown(theme);
    if (flowLines.length) lines.push("", ...flowLines);
    (theme.approach_bullets || []).forEach((item) => lines.push(`- ${item}`));
    const stopRef = (item) => {
      const i = flowStop(theme, item);
      return i < 0 ? "" : ` (${tr("station")} ${i+1})`;
    };
    if (theme.decisions?.length) lines.push("", `### ${tr("decisions")}`, "");
    (theme.decisions || []).forEach((d) => {
      lines.push(`- **${d.choice}**${stopRef(d)} · ${d.reason}`);
      if (d.tradeoff) lines.push(`  - ${tr("tradeoff")} · ${d.tradeoff}`);
    });
    if (theme.tour_stops && theme.tour_stops.length) {
      lines.push("", `### ${tr("tour")}`, "");
      theme.tour_stops.forEach((stop, i) => {
        const location = [stop.file, stop.symbol].filter(Boolean).join(" · ");
        lines.push(`${i + 1}. **${stop.title || stop.file}** · ${roleName(stop.role) || ""} · \`${location}\``);
        const note = stopText(stop);
        if (note) lines.push(`   ${note}`);
      });
    }
    lines.push("", `## ${tr("outputs")}`, "", `### ${tr("produced")}`, "");
    const produced = outputLines(theme);
    if (produced.length) produced.forEach((item) => lines.push(`- ${item}`));
    else if (!theme.examples?.length) lines.push(`- ${tr("empty")}`);
    if (theme.examples?.length) lines.push("", `### ${tr("examples")}`, "");
    (theme.examples || []).forEach((e) => {
      lines.push(`- ${e.input}${stopRef(e)}`);
      if (e.before) lines.push(`  - ${tr("beforeFlow")} · ${e.before}`);
      lines.push(`  - ${tr("afterFlow")} · ${e.after}`);
    });
    (theme.test_files || []).forEach((path) => lines.push(`- \`${path}\``));
    lines.push("", `### ${tr("reliable")}`, "");
    const info = reliability(theme);
    const summary = reliabilityText(theme);
    const checks = info.checks || [];
    if (summary) lines.push(summary, "");
    (info.verified || []).forEach((item) => lines.push(`- ${item}`));
    if (info.caveats?.length) lines.push("", `**${tr("caveats")}**`);
    (info.caveats || []).forEach((item) => lines.push(`- ${item}`));
    if (checks.length) lines.push("", `**${tr("checks")}**`);
    checks.forEach((check) => {
      let row = `- \`${check.command || ""}\` · ${check.status || "unknown"}`;
      if (check.source) row += ` · ${tr(check.source)}`;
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
    const button = document.getElementById("copy-text");
    try {
      await navigator.clipboard.writeText(text);
    } catch (_) {
      const area = document.createElement("textarea");
      area.value = text;
      document.body.append(area);
      try {
        area.select();
        if (!document.execCommand("copy")) throw new Error("Copy declined");
      } catch (_) {
        button.textContent = tr("copyFailed");
        setTimeout(() => { button.textContent = tr("copy"); }, 1800);
        return;
      } finally {
        area.remove();
        document.getElementById("copy").focus({ preventScroll: true });
      }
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

  // A symbol may be on a changed line, in the context above it, or in
  // Git's hunk heading. Never guess between separate matching edits.
  function locateChange(lines, symbol, side) {
    if (!symbol) return [];
    const literal = symbol.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    const token = `${literal}(?![\\p{L}\\p{N}_$])`;
    const match = new RegExp(`(?:^|[^\\p{L}\\p{N}_$])${token}`, "u");
    // Prefer an explicit declaration to a call site in a different edit.
    const declaration = new RegExp(
      `^\\s*(?:(?:export|async|default|public|private|static)\\s+)*(?:func(?:\\s+\\([^)]*\\))?|function|def|class|interface|struct|type|const|let|var|enum)\\s+${token}`, "u"
    );
    const rank = (text) => declaration.test(text) ? 2 : match.test(text) ? 1 : 0;
    let best = 0, context = 0, matchLines = [];
    for (let i = 0; i < lines.length;) {
      const line = lines[i];
      if (line.startsWith("@@")) {
        context = rank(line.slice(line.indexOf("@@", 2) + 2));
        i++;
      } else if (/^[+-]/.test(line)) {
        const block = [], exact = [];
        let score = context;
        while (i < lines.length && /^[+-]/.test(lines[i])) {
          block.push(i);
          const hit = rank(lines[i].slice(1));
          if (hit > score) exact.length = 0;
          score = Math.max(score, hit);
          if (hit && hit === score) exact.push(i);
          i++;
        }
        if (score > best) {
          best = score;
          matchLines = exact.length ? exact : block;
        } else if (score && score === best) {
          matchLines = [];
        }
        if (score === 2 && exact.some((n, j) => j && lines[n][0] === lines[exact[j - 1]][0])) {
          return []; // Adjacent definitions can share a single Git change block.
        }
        context = 0;
      } else {
        if (line.trim() === "}") context = 0;
        else if (line.startsWith(" ")) context = Math.max(context, rank(line));
        i++;
      }
    }
    const sign = side === "before" ? "-" : "+";
    const preferred = side ? matchLines.filter((i) => lines[i][0] === sign) : [];
    return preferred.length ? preferred : matchLines;
  }

  function highlight(diff, symbol, side) {
    if (!diff) return `<span class="line filemeta">${esc(tr("noDiff"))}</span>`;
    const lines = diff.split("\n");
    if (lines.length && lines[lines.length - 1] === "") lines.pop();
    const kept = lines.filter((line) => !isDiffNoise(line));
    if (!kept.length) return `<span class="line filemeta">${esc(tr("noDiff"))}</span>`;
    const focus = new Set(locateChange(kept, symbol, side));
    return kept
      .map((line, i) => {
        let cls = "";
        if (line.startsWith("+") && !line.startsWith("+++")) cls = "add";
        else if (line.startsWith("-") && !line.startsWith("---")) cls = "del";
        else if (line.startsWith("@@")) cls = "hunk";
        else if (/^(diff |index |---|\+\+\+)/.test(line)) cls = "filemeta";
        if (focus.has(i)) cls += " target";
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
    progress.innerHTML = `<span class="where">${esc(tr(stop ? "station" : "file"))} ${seqAt + 1} / ${sequence.length}</span>${role ? `<span class="badge">${esc(role)}</span>` : ""}`;
    const symbols = document.getElementById("drawer-symbols");
    const names = file.symbols || [];
    const labels = names.map((s) => {
      const view = changeView(s.change);
      return `<span class="chip sym ${view.cls}">${esc(view.label)} ${esc(s.name)}</span>`;
    }).join("");
    const chips = `<div class="chips symbols">${labels}</div>`;
    if (names.length > 5) {
      symbols.innerHTML = `<details class="fold"><summary>${esc(tr("symbols"))} · ${names.length}</summary>${chips}</details>`;
    } else {
      symbols.innerHTML = names.length
        ? `<div class="symbol-block"><span class="meta">${esc(tr("symbols"))}</span>${chips}</div>`
        : "";
    }
    const head = document.getElementById("diff-head");
    head.innerHTML = `<code>${esc(file.path || "")}</code><span class="diff-stat">${file.missing ? esc(tr("missingFile")) : delta(file)}</span>`;
    const diff = document.getElementById("drawer-diff");
    const symbol = (stop?.symbol || "").trim();
    diff.innerHTML = highlight(file.diff, symbol, item.side);
    const target = diff.querySelector(".target");
    const hint = document.getElementById("drawer-hint");
    hint.textContent = symbol && !target && file.diff ? `${tr("noFocus")} · ${symbol}` : "";
    hint.hidden = !hint.textContent;
    box.scrollTop = diff.scrollLeft = 0;
    document.getElementById("prev").disabled = seqAt <= 0;
    document.getElementById("next").disabled = seqAt >= sequence.length - 1;
    if (!box.open) {
      box.showModal();
      // Dialogs focus the first button, which paints a ring before anyone tabs.
      box.focus();
    }
    if (target) {
      // Scroll only the dialog. Closing it must return to the same flow node.
      const offset = target.getBoundingClientRect().top - box.getBoundingClientRect().top;
      if (offset + target.offsetHeight > box.clientHeight) box.scrollTop = offset - box.clientHeight / 3;
    }
  }

  function openTarget(button) {
    const { path, stopIndex, fileIndex } = button.dataset;
    if (fileIndex !== undefined) {
      openAt(data.files.map((file) => ({ path: file.path })), Number(fileIndex));
      return;
    }
    const themeIndexValue = Number(button.dataset.theme ?? themeIndex);
    const theme = themes()[themeIndexValue];
    const stops = (theme && theme.tour_stops) || [];
    const source = stops.length
      ? stops.map((stop) => ({ theme: themeIndexValue, path: stop.file, stop }))
      : ((theme && theme.files) || []).map((file) => ({ theme: themeIndexValue, path: file.path }));
    let index = stopIndex === undefined ? source.findIndex((item) => item.path === path) : Number(stopIndex);
    if (index < 0) {
      source.push({ theme: themeIndexValue, path });
      index = source.length - 1;
    }
    source[index].side = button.dataset.side;
    openAt(source, index);
  }

  function icon(name) {
    const paths = {
      branch: "M5 3v10m0 0a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5Zm0 0c0-6 10 0 10-6m0 0a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z",
      "sec-why": "M3 3h14v11H8l-4 3v-3H3z M7 7h6M7 10h4",
      "sec-idea": "m7 5-5 5 5 5m6-10 5 5-5 5m-2-12-2 14",
      "sec-outputs": "M18 10a8 8 0 1 1-16 0 8 8 0 1 1 16 0M6 10l3 3 5-6",
      "sec-refs": "M3 4h5l2 2h7v10H3Z M3 8h14",
      next: "m7 4 6 6-6 6",
    };
    return `<svg class="icon" aria-hidden="true" viewBox="0 0 20 20"><path d="${paths[name]}"/></svg>`;
  }

  function setSidebar(open) {
    document.getElementById("sidebar").hidden = !open;
    const toggle = document.getElementById("toggle-sidebar");
    toggle.title = tr(open ? "collapse" : "expand");
    toggle.setAttribute("aria-label", toggle.title);
    toggle.setAttribute("aria-expanded", String(open));
  }

  function applyChrome() {
    setSidebar(!document.getElementById("sidebar").hidden);
    document.getElementById("brand").title = tr("stopTime");
    document.documentElement.lang = lang === "zh" ? "zh" : "en";
    document.title = data.title || `${data.repo || current()?.title || tr("shared")} · The World`;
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
    if (data.shared) bits.push(`<span class="repo-name">${esc(tr("shared"))}</span>`);
    if (data.repo) bits.push(`<span class="repo-name">${esc(data.repo)}</span>`);
    if (branch) bits.push(`${icon("branch")}<span class="branch" title="${esc(data.branch || "")}">${esc(branch)}</span>`);
    const range = lang === "zh" && data.range === "Demo" ? "示例"
      : lang === "zh" && data.range === "Staged" ? "暂存区"
      : lang === "zh" && data.range === "Working tree" ? "工作区" : data.range;
    if (range) bits.push(`<span class="repo-range">${esc(range)}</span>`);
    if (when.label) bits.push(`<time datetime="${esc(data.generated_at || "")}" title="${esc(when.title)}">${esc(when.label)}</time>`);
    repo.innerHTML = bits.join("");
    repo.title = [data.repo, data.branch, data.range, when.title || data.generated_at].filter(Boolean).join(" · ");
  }

  function tocLink(anchor, label) {
    return `<button type="button" class="toc-link" data-anchor="${esc(anchor)}">${icon(anchor)}${esc(label)}</button>`;
  }

  function renderTOC() {
    const theme = themes()[0];
    if (!theme) {
      return `<p class="empty">${esc(tr("empty"))}</p>${tocLink("sec-refs", tr("refs"))}`;
    }
    const stops = (theme.tour_stops || [])
      .map((stop, i) => {
        return `<button type="button" class="toc-stop" data-path="${esc(stop.file || "")}" data-theme="0" data-stop-index="${i}"><span class="ord">${i + 1}</span><span>${esc(stop.title || stop.file || "")}</span></button>`;
      })
      .join("");
    return [
      tocLink("sec-why", tr("why")),
      tocLink("sec-idea", tr("idea")),
      stops ? `<div class="toc-stops">${stops}</div>` : "",
      tocLink("sec-outputs", tr("outputs")),
      data.shared ? "" : tocLink("sec-refs", tr("refs")),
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
    // Short sections at the bottom can share the same scroll position.
    // Honor the clicked anchor until the reader scrolls away.
    if (chosenAnchor && Math.abs(window.scrollY - chosenAnchor.y) < 2) {
      current = links.find((link) => link.dataset.anchor === chosenAnchor.id) || current;
    } else {
      chosenAnchor = null;
      if (window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 2 && window.scrollY > 0) {
        const refs = document.getElementById("sec-refs");
        const showRefs = refs && (refs.querySelector("details[open]") || refs.getBoundingClientRect().top < window.innerHeight / 2);
        current = links.find((link) => link.dataset.anchor === (showRefs ? "sec-refs" : "sec-outputs")) || current;
      }
    }
    links.forEach((link) => {
      link.classList.toggle("active", link === current);
      if (link === current) link.setAttribute("aria-current", "location");
      else link.removeAttribute("aria-current");
    });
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
      .map((file, i) => {
        const other = (data.unassigned || []).includes(file.path);
        const layer = roleName(file.layer);
        const meta = [layer, other ? tr("other") : ""].filter(Boolean).join(" · ");
        return `<button type="button" class="index-row" data-path="${esc(file.path)}" data-file-index="${i}"><code>${esc(file.path)}</code> ${meta ? `<span class="meta">${esc(meta)}</span>` : ""} ${delta(file)}</button>`;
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
    const stats = data.shared ? "" : `<p class="stats">${statLine(data.range, (data.files || []).length, data.added, data.deleted)}</p>`;
    return `<section class="overview card"><p class="meta">${esc(tr("overview"))}</p>${data.title ? `<h2>${esc(data.title)}</h2>` : ""}${data.summary ? `<p class="prose">${esc(data.summary)}</p>` : ""}${stats}</section>`;
  }

  function references(commitsHTML) {
    if (data.shared) return "";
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
        return `<button type="button" class="stop" data-path="${esc(stop.file)}" data-theme="${themeIndex}" data-stop-index="${i}" aria-haspopup="dialog">
          <span class="ord">${i + 1}</span>
          <span>
            <strong>${esc(stop.title || stop.file)}</strong>${role ? `<span class="badge">${esc(role)}</span>` : ""}
            <span class="meta">${esc(stop.file)}${stop.symbol ? " · " + esc(stop.symbol) : ""} · ${file.missing ? esc(tr("missingFile")) : delta(file)}</span>
            ${stopText(stop) ? `<span class="why">${esc(stopText(stop))}</span>` : ""}
          </span>${icon("next")}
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
    const testFiles = new Set(theme.test_files || []);
    const rows = (theme.files || []).map((file) => {
      const test = testFiles.has(file.path) ? `<span class="meta">${esc(roleName("test"))}</span>` : "";
      return `<button type="button" class="theme-file" data-path="${esc(file.path)}" data-theme="${themeIndex}"><code>${esc(file.path)}</code>${test} ${delta(file)} ${icon("next")}</button>`;
    });
    const fileList = rows.length ? `<details class="fold"${rows.length <= 5 ? " open" : ""}><summary>${esc(tr("changed"))} · ${rows.length}</summary><div class="index">${rows.join("")}</div></details>` : "";
    const info = reliability(theme);
    const checks = (info.checks || [])
      .map((check) => {
        const status = check.status || "unknown";
        const source = check.source ? `<span class="meta">${esc(tr(check.source))}</span>` : "";
        const duration = check.duration_ms ? `<span class="meta">${esc(String(check.duration_ms))} ms</span>` : "";
        return `<article class="check"><header><code>${esc(check.command || "")}</code> <span class="badge ${esc(status)}">${esc(statusLabel(status))}</span> ${source} ${duration}</header>${check.output ? `<p class="why">${esc(check.output)}</p>` : ""}</article>`;
      })
      .join("");
    const verified = (info.verified || []).map((item) => `<li>${esc(item)}</li>`).join("");
    const caveats = (info.caveats || []).map((item) => `<li>${esc(item)}</li>`).join("");
    const summary = reliabilityText(theme);
    const hasEvidence = summary || verified || caveats || checks;
    const contract = chips(theme.api_changes, "api") + chips(theme.schema_changes, "sql");
    const title = !many && data.title ? data.title : theme.title;
    const subtitle = !many && data.title && theme.title !== title ? theme.title : "";
    const stats = statLine("", (theme.files || []).length, theme.added, theme.deleted);
    const head = `${many && hasOverview ? overviewCard() : ""}<header class="hero">
      <h1>${esc(title)}</h1>
      ${subtitle ? `<p class="kicker">${esc(subtitle)}</p>` : ""}
      ${!many && data.summary ? `<p class="prose">${esc(data.summary)}</p>` : ""}
      <p class="stats">${stats}</p>
    </header>`;
    const commitBlock = commits
      ? `<details class="fold ref"><summary>${esc(tr("commits"))}</summary><div class="commits">${commits}</div></details>`
      : "";
    main.innerHTML = `<div class="doc">${[
      head,
      `<section class="pillar" id="sec-why"><h2>${esc(tr("why"))}</h2>${theme.why ? `<p class="prose">${esc(theme.why)}</p>` : `<p class="empty">${esc(tr("emptyWhy"))}</p>`}${theme.why_source ? `<p class="meta">${esc(tr(theme.why_source))}</p>` : ""}${tickets ? `<h3>${esc(tr("tickets"))}</h3><div class="timeline">${tickets}</div>` : ""}</section>`,
      `<section class="pillar" id="sec-idea">
        <h2>${esc(tr("idea"))}</h2>
        ${plainIdeaBlock(theme)}
        ${theme.core_idea ? `<p class="prose">${esc(theme.core_idea)}</p>` : !theme.plain_idea && !theme.causal_flow && !theme.decisions?.length ? `<p class="empty">${esc(tr("emptyIdea"))}</p>` : ""}
        ${theme.idea_source ? `<p class="meta">${esc(tr(theme.idea_source))}</p>` : ""}
        ${causalFlowBlock(theme)}
        ${decisionBlock(theme)}
        ${bullets ? `<ul class="bullets">${bullets}</ul>` : ""}
        ${contract ? `<div class="chips">${contract}</div>` : ""}
        ${stops ? `<h3>${esc(tr("tour"))}</h3><div class="stops">${stops}</div>` : ""}
        ${turns ? `<details class="fold"><summary>${esc(tr("turns"))}</summary><div class="timeline">${turns}</div></details>` : ""}
      </section>`,
      `<section class="pillar" id="sec-outputs">
        <h2>${esc(tr("outputs"))}</h2>
        ${produced ? `<ul class="bullets">${produced}</ul>` : ""}
        ${exampleBlock(theme)}
        ${fileList}
        <h3>${esc(tr("reliable"))}</h3>
        ${summary ? `<p class="prose">${esc(summary)}</p>` : ""}
        ${verified ? `<p class="meta">${esc(tr("verified"))}</p><ul class="bullets">${verified}</ul>` : ""}
        ${checks ? `<div class="checks">${checks}</div>` : ""}
        ${caveats ? `<p class="meta">${esc(tr("caveats"))}</p><ul class="bullets">${caveats}</ul>` : ""}
        ${hasEvidence ? "" : `<p class="empty">${esc(tr("emptyEvidence"))}</p>`}
      </section>`,
      references(commitBlock),
    ].join("")}</div>`;
    markTOC();
  }

  function boot() {
    document.getElementById("brand-icon").src = document.getElementById("favicon").href;
    const stand = document.getElementById("stand-name");
    const name = stand.textContent;
    document.getElementById("brand").onclick = () => {
      if (stand.textContent !== name) return;
      stand.textContent = "時よ止まれ！";
      setTimeout(() => { stand.textContent = name; }, 9000);
    };
    const sidebar = document.getElementById("sidebar");
    const toggle = document.getElementById("toggle-sidebar");
    sidebar.hidden = narrow.matches;
    toggle.onclick = () => setSidebar(sidebar.hidden);
    narrow.addEventListener("change", () => setSidebar(!narrow.matches));
    document.addEventListener("pointerdown", (event) => {
      if (narrow.matches && !sidebar.hidden && !sidebar.contains(event.target) && !toggle.contains(event.target)) setSidebar(false);
    });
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
      if (themeIndex !== before) {
        renderMain();
        window.scrollTo(0, 0);
      }
    };
    document.getElementById("themes").onclick = (event) => {
      if (narrow.matches && event.target.closest("button")) {
        setSidebar(false);
        toggle.focus({ preventScroll: true });
      }
      const anchor = event.target.closest("[data-anchor]");
      if (anchor) {
        const target = document.getElementById(anchor.dataset.anchor);
        if (target) {
          target.scrollIntoView({ block: "start" });
          chosenAnchor = { id: anchor.dataset.anchor, y: window.scrollY };
          markTOC();
        }
        return;
      }
      const pathButton = event.target.closest("[data-path]");
      if (pathButton) {
        openTarget(pathButton);
        return;
      }
      const button = event.target.closest("[data-theme]");
      if (!button) return;
      themeIndex = Number(button.dataset.theme);
      renderSidebar();
      renderMain();
      window.scrollTo(0, 0);
    };
    document.getElementById("main").onclick = (event) => {
      const button = event.target.closest("[data-path]");
      if (!button) return;
      openTarget(button);
    };
    const drawer = document.getElementById("drawer");
    document.getElementById("close").onclick = () => drawer.close();
    if (!("closedBy" in drawer)) {
      // Backdrop clicks target the dialog itself, just like its empty space.
      // Require the press to start outside too, so dragging out to select code is safe.
      const onBackdrop = (event) => event.target === drawer && event.clientX < drawer.getBoundingClientRect().left;
      let pressedOutside = false;
      drawer.onpointerdown = (event) => { pressedOutside = onBackdrop(event); };
      drawer.onclick = (event) => {
        if (pressedOutside && onBackdrop(event)) drawer.close();
        pressedOutside = false;
      };
    }
    document.getElementById("prev").onclick = () => openAt(sequence, seqAt - 1);
    document.getElementById("next").onclick = () => openAt(sequence, seqAt + 1);
    window.addEventListener("scroll", markTOC, { passive: true });
    renderSidebar();
    renderMain();
  }

  document.addEventListener("keydown", (event) => {
    const box = document.getElementById("drawer");
    if (!box.open) {
      if (event.key === "Escape" && narrow.matches && !document.getElementById("sidebar").hidden) {
        setSidebar(false);
        document.getElementById("toggle-sidebar").focus();
      }
      if (event.key === "/" && !single() && !event.metaKey && !event.ctrlKey && !event.altKey && event.target.tagName !== "INPUT") {
        event.preventDefault();
        setSidebar(true);
        document.getElementById("q").focus();
      }
      return;
    }
    if (event.key === "Escape") return;
    if (["ArrowLeft", "ArrowRight", "[", "]"].includes(event.key)) {
      event.preventDefault();
      if (event.key === "ArrowLeft" || event.key === "[") openAt(sequence, Math.max(0, seqAt - 1));
      if (event.key === "ArrowRight" || event.key === "]") openAt(sequence, Math.min(sequence.length - 1, seqAt + 1));
    }
  });

  boot();
})();
