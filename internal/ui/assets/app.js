(function () {
  "use strict";

  const $ = (id) => document.getElementById(id);
  const words = {
    walkthrough: ["AI 变更导览", "AI change walkthrough"],
    themes: ["变更主题", "Change themes"],
    search: ["搜索主题或编号", "Search themes or keys"],
    scope: ["Git 范围", "Git scope"],
    working: ["工作区", "Working tree"],
    root: ["仓库根目录", "Repository root"],
    staged: ["暂存区", "Staged"],
    today: ["今天", "Today"],
    week: ["近 7 天", "Last 7 days"],
    month: ["近 30 天", "Last 30 days"],
    recent: ["最近 20 次提交", "Last 20 commits"],
    author: ["作者", "Author"],
    all: ["全部作者", "All authors"],
    me: ["我的提交", "My commits"],
    refresh: ["刷新", "Refresh"],
    language: ["切换语言", "Switch language"],
    copy: ["复制导览", "Copy guide"],
    copied: ["已复制导览", "Guide copied"],
    newTheme: ["记录主题", "New theme"],
    key: ["编号或模块", "Key or module"],
    title: ["主题标题", "Theme title"],
    input: ["输入与背景", "Context & input"],
    approach: ["思路与取舍", "Reasoning & approach"],
    outputs: ["产出导览", "Outputs & guided tour"],
    timeline: ["AI 轮次轨迹", "AI turn timeline"],
    index: ["Git 提交与文件索引", "Git commits & file index"],
    logs: ["会话执行记录", "Session commands"],
    from: ["原始输入", "Original input"],
    thinking: ["思路与要点", "Approach & notes"],
    changed: ["本轮改动文件", "Files in this turn"],
    generate: ["生成解说", "Generate guide"],
    engine: ["AI 导览解说", "AI narration"],
    busy: ["正在生成…", "Generating…"],
    noEngine: ["未配置引擎", "No engine configured"],
    edit: ["编辑", "Edit"],
    save: ["保存", "Save"],
    cancel: ["取消", "Cancel"],
    bullets: ["要点（每行一条）", "Key points (one per line)"],
    noInput: ["未找到原始输入。", "Original input unavailable."],
    noSummary: ["未记录思路。", "No approach recorded."],
    noStops: ["此主题还没有导览站点。", "No reading stops for this theme yet."],
    empty: ["当前范围没有变更主题", "No themes in this scope"],
    noMatch: ["没有匹配的主题", "No matching themes"],
    emptyHint: ["切换 Git 范围或记录一个主题。", "Choose another Git scope or create a theme."],
    file: ["个文件", "file"],
    files: ["个文件", "files"],
    commit: ["次提交", "commit"],
    commits: ["次提交", "commits"],
    turn: ["轮", "turn"],
    turns: ["轮", "turns"],
    request: ["会话输入", "Session input"],
    notes: ["导览笔记", "Guide notes"],
    derived: ["据 Git 推断", "Inferred from Git"],
    history: ["Git 提交", "Git commit"],
    missing: ["来源缺失", "Source unavailable"],
    contract: ["接口契约", "API contract"],
    schema: ["数据结构", "Data model"],
    core: ["核心逻辑", "Core logic"],
    ui: ["视图交互", "User interface"],
    config: ["配置工程", "Configuration"],
    test: ["测试覆盖", "Test coverage"],
    docs: ["文档", "Documentation"],
    prev: ["上一站", "Previous stop"],
    next: ["下一站", "Next stop"],
    close: ["关闭", "Close"],
    stop: ["阅读站点", "Reading stop"],
    scopeDiff: ["当前范围的 Diff", "Diff in this scope"],
    missingDiff: ["当前 Git 范围没有此文件的差异。", "This file has no diff in the selected Git scope."],
    binary: ["二进制文件", "Binary file"],
    noDiff: ["没有文本差异", "No text changes"],
    symbols: ["变更符号", "Changed symbols"],
    added: ["新增", "added"],
    removed: ["移除", "removed"],
    modified: ["修改", "modified"],
    failed: ["操作未完成", "Request failed"],
    loaded: ["已刷新", "Refreshed"],
    saved: ["导览已保存", "Guide saved"],
    loading: ["正在读取变更…", "Loading changes…"],
    command: ["命令", "Command"],
    untimed: ["工作区快照", "Working snapshot"],
    connectors: ["外部 MCP", "External MCP"],
    connectorsTitle: ["外部工单 MCP 连接器", "External ticket MCP connectors"],
    connectorsIntro: [
      "接入远程 HTTP/SSE 或本地 stdio MCP，在会话或提交命中工单号时自动拉取工单上下文并缓存。",
      "Connect remote HTTP/SSE or local stdio MCP servers to fetch and cache ticket context when sessions or commits mention a ticket ID.",
    ],
    addConnector: ["新增连接器", "Add connector"],
    editConnector: ["编辑连接器", "Edit connector"],
    noConnectors: ["尚未配置外部工单 MCP 连接器。", "No external ticket MCP connectors configured yet."],
    connName: ["连接器名称", "Connector name"],
    connTransport: ["传输协议", "Transport"],
    connTransportHTTP: ["远程 Streamable HTTP / SSE（自动）", "Remote Streamable HTTP / SSE (auto)"],
    connTransportSSE: ["远程 Legacy SSE", "Remote Legacy SSE"],
    connTransportStdio: ["本地 stdio 命令", "Local stdio command"],
    connURL: ["MCP Endpoint URL", "MCP endpoint URL"],
    connCommand: ["命令", "Command"],
    connArgs: ["参数（每行一个）", "Args (one per line)"],
    connHeaders: ["请求头（每行 Key: Value，支持 ${ENV_VAR}）", "Headers (Key: Value per line, supports ${ENV_VAR})"],
    connPattern: ["工单号正则（默认 \\b[A-Z]{2,10}-\\d+\\b）", "Ticket regex (default \\b[A-Z]{2,10}-\\d+\\b)"],
    connTool: ["查询工单的 MCP Tool 名称", "MCP tool name for ticket lookup"],
    connArgsJSON: ["Tool 参数模板（JSON，使用 {{ticket}} 占位）", "Tool arguments template (JSON with {{ticket}})"],
    connURLTemplate: ["工单跳转链接模板（可选，含 {{ticket}}）", "Ticket URL template (optional, with {{ticket}})"],
    connEnabled: ["启用此连接器", "Enable connector"],
    discoverTools: ["探测工具", "Discover tools"],
    discovering: ["正在探测…", "Discovering…"],
    discoveredTools: ["可用工具（点击自动填入）", "Available tools (click to fill)"],
    testTicket: ["试查工单", "Test lookup"],
    testing: ["查询中…", "Testing…"],
    testTicketPlaceholder: ["输入工单号，如 CAWP-12345", "Ticket ID, e.g. ENG-1042"],
    delete: ["删除", "Delete"],
    enabled: ["已启用", "Enabled"],
    disabled: ["已停用", "Disabled"],
    repoConnector: ["仓库配置 · 在 Git 公共目录的 theworld/connectors.json 中编辑", "Repository connector · Edit theworld/connectors.json in the Git common directory"],
    ticketContext: ["工单上下文", "Ticket context"],
    refreshTickets: ["刷新工单", "Refresh tickets"],
    fetchingTicket: ["正在从外部 MCP 拉取工单上下文…", "Fetching ticket context from external MCP…"],
    openTicket: ["打开原工单 ↗", "Open ticket ↗"],
    fullTicket: ["展开完整工单详情", "Show full ticket details"],
    configureMCP: ["配置外部 MCP 获取上下文", "Configure external MCP"],
    detectedTicket: ["检测到工单", "Detected ticket"],
    retry: ["重试", "Retry"],
    connectorSaved: ["外部 MCP 连接器已保存", "External MCP connector saved"],
    connectorDeleted: ["连接器已删除", "Connector deleted"],
    ticketsRefreshed: ["工单上下文已更新", "Ticket context updated"],
    invalidJSON: ["Tool 参数模板必须是合法的 JSON 对象", "Arguments template must be a valid JSON object"],
    invalidHeader: ["每行请求头需填写名称、冒号和值", "Enter each header as a name, a colon and a value"],
  };
  const explanations = {
    "Follow the interface used by callers.": "从调用方使用的接口读起。",
    "Read the changes to the stored data model.": "查看持久化数据结构的变化。",
    "Follow the implementation that carries out the requested behavior.":
      "沿着实现代码理解需求如何落地。",
    "See how the change reaches the user interface.": "查看这项变更如何体现在界面上。",
    "See how the project configures or builds this behavior.": "查看这项功能的配置与构建方式。",
    "Read the cases that describe the expected behavior.": "通过测试用例理解预期行为。",
    "Read the updated guidance for using the change.": "阅读此次改动对应的使用说明。",
  };
  const state = {
    lang:
      localStorage.getItem("theworld_lang") ||
      (navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en"),
    report: null,
    history: {},
    selected: null,
    editing: null,
    stops: [],
    index: 0,
    busy: false,
    engine: localStorage.getItem("theworld_engine") || "",
    fetchingTickets: new Set(),
    attemptedTickets: new Set(),
    ticketErrors: new Map(),
    editingConnector: null,
    discoveredTools: [],
    testResult: null,
    connectorBusy: false,
  };
  const tr = (key) => words[key]?.[state.lang === "zh" ? 0 : 1] ?? key;
  const esc = (value) =>
    String(value ?? "").replace(
      /[&<>"']/g,
      (ch) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[ch],
    );
  const theme = () => state.report?.Themes?.find((t) => t.ID === state.selected);
  const keyLabel = (key) =>
    key === "Working tree" ? tr("working") : key === "Repository root" ? tr("root") : key;
  const nlabel = (n, one, many) => `${n} ${tr(n === 1 ? one : many)}`;
  const list = (items) =>
    items?.length ? `<ul>${items.map((item) => `<li>${esc(item)}</li>`).join("")}</ul>` : "";
  const agent = (name) =>
    ({ codex: "Codex", claude: "Claude Code", antigravity: "Antigravity", api: "API" })[name] || name;
  const file = (path) =>
    theme()?.shared_files?.[path] || state.report.Files?.find((f) => f.Path === path);
  const roles = {
    "api-route": "contract",
    "db-migration": "schema",
    "backend-logic": "core",
    "auth-security": "core",
    "frontend-ui": "ui",
    "config-infra": "config",
    test: "test",
    docs: "docs",
  };
  const role = (stop) => tr(stop.role || roles[file(stop.file)?.Layer] || "core");
  const delta = (t) => `<span class="delta"><b>+${t.Added}</b> <i>−${t.Deleted}</i></span>`;
  const opts = (values) =>
    values.map(([v, label]) => `<option value="${esc(v)}">${esc(label)}</option>`).join("");
  function when(value) {
    const date = new Date(value);
    if (!value || Number.isNaN(date.getTime())) return "";
    return new Intl.DateTimeFormat(state.lang, {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    }).format(date);
  }
  function source(s) {
    if (s?.Source?.startsWith("session:")) return agent(s.Source.slice(8));
    if (s?.Source?.startsWith("ai-")) return agent(s.Source.slice(3));
    return tr({ dossier: "notes", commit: "history", derived: "derived" }[s?.Source] || "missing");
  }
  function narration(stop) {
    const value = stop.why_look || "";
    if (state.lang !== "zh") return value;
    const prefix = Object.keys(explanations).find((p) => value.startsWith(p));
    if (!prefix) return value;
    return (
      explanations[prefix] + value.slice(prefix.length).replace(/\b(added|removed|modified)\b/g, tr)
    );
  }
  function approachText(t) {
    if (state.lang === "zh" && t.Approach.Source === "derived")
      return t.Approach.Summary.replace(
        /^(\d+) files changed across (\d+) layers\.$/,
        "改动涉及 $2 个分层，共 $1 个文件。",
      );
    return t.Approach.Summary;
  }
  function highlights(t) {
    return (t.Approach.Highlights || []).map((point) =>
      state.lang === "zh" && t.Approach.Source === "derived"
        ? point.replace(
            /^((?:API|Schema): )(added|removed|modified) /,
            (_, prefix, change) => prefix + tr(change) + " ",
          )
        : point,
    );
  }
  function applyLanguage() {
    document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
    document.title = "The World · " + tr("walkthrough");
    document.querySelectorAll("[data-text]").forEach((el) => {
      el.textContent = tr(el.dataset.text);
    });
    document.querySelectorAll("[data-label]").forEach((el) => {
      el.setAttribute("aria-label", tr(el.dataset.label));
      el.title = tr(el.dataset.label);
    });
    $("lang").textContent = state.lang === "zh" ? "EN" : "中文";
    $("connectorsLang").textContent = $("lang").textContent;
    $("search").placeholder = tr("search");
  }
  function scopeBar() {
    const r = state.report,
      o = r.Options || {};
    const choices = [
      ["working", tr("working")],
      ["staged", tr("staged")],
      ["today", tr("today")],
      ["7d", tr("week")],
      ["30d", tr("month")],
      ["recent", tr("recent")],
    ];
    let active = "working";
    if (
      o.commit ||
      o.Base ||
      o.Head ||
      o.until ||
      (o.Commits && o.Commits !== 20) ||
      (o.since && !["today", "7d", "30d"].includes(o.since))
    ) {
      active = "custom";
      choices.push(["custom", r.Range]);
    } else if (o.Staged) active = "staged";
    else if (o.since) active = o.since;
    else if (o.Commits) active = "recent";
    $("scope").innerHTML = opts(choices);
    $("scope").value = active;
    const authors = [
      ...new Set([...(state.history.Authors || []), o.author].filter((a) => a && a !== "me")),
    ];
    $("author").innerHTML = opts([["", tr("all")], ["me", tr("me")], ...authors.map((a) => [a, a])]);
    $("author").value = o.author || "";
    $("author").hidden = !o.since && !o.until && !o.author;
    $("repo").textContent = [
      state.history.RepoName || r.Root?.split(/[/\\]/).pop(),
      state.history.Branch,
    ]
      .filter(Boolean)
      .join(" / ");
    const activeConns = (r.Connectors || []).filter((c) => c.enabled).length;
    $("connectorsBtn").textContent = activeConns
      ? `${tr("connectors")} · ${activeConns}`
      : tr("connectors");
  }
  function canFetchTicket(id) {
    return state.report?.FetchableTickets?.[id.toUpperCase()] === true;
  }
  function safeHTTPURL(u) {
    return typeof u === "string" && /^https?:\/\//i.test(u.trim()) ? u.trim() : "";
  }
  function ticketContextBlock(t) {
    const ids = t.TicketIDs || [];
    const byID = new Map((t.tickets || []).map((tk) => [String(tk.id || "").toUpperCase(), tk]));
    if (!ids.length && !byID.size) return "";
    const allIDs = [...ids];
    for (const tk of t.tickets || []) {
      if (!allIDs.some((x) => x.toUpperCase() === String(tk.id || "").toUpperCase())) {
        allIDs.push(tk.id);
      }
    }
    const hasConnector = allIDs.some(canFetchTicket);
    const anyFetching = allIDs.some((id) => state.fetchingTickets.has(id.toUpperCase()));
    const cards = allIDs
      .map((id) => {
        const key = id.toUpperCase();
        const tk = byID.get(key);
        const conn = canFetchTicket(id);
        const fetching = state.fetchingTickets.has(key);
        const err = state.ticketErrors.get(key);
        if (tk) {
          const meta = [tk.status, tk.priority, tk.assignee].filter(Boolean);
          const href = safeHTTPURL(tk.url);
          const hasMore = tk.body && tk.body.trim() && tk.body.trim() !== (tk.summary || "").trim();
          return `<div class="ticket-card">
            <div class="ticket-head">
              <code class="ticket-id">${esc(tk.id)}</code>
              ${tk.title ? `<strong>${esc(tk.title)}</strong>` : ""}
              ${meta.map((m) => `<span class="ticket-pill">${esc(m)}</span>`).join("")}
              ${tk.connector_name ? `<span class="source">${esc(tk.connector_name)}</span>` : ""}
              ${href ? `<a class="ticket-link" href="${esc(href)}" target="_blank" rel="noopener noreferrer">${esc(tr("openTicket"))}</a>` : ""}
            </div>
            ${tk.summary ? `<p class="ticket-summary">${esc(tk.summary)}</p>` : ""}
            ${err && conn ? `<span class="muted">${esc(err)}</span>` : ""}
            ${hasMore ? `<details class="ticket-more"><summary>${esc(tr("fullTicket"))}</summary><pre class="ticket-body">${esc(tk.body)}</pre></details>` : ""}
          </div>`;
        }
        if (fetching) {
          return `<div class="ticket-card ticket-muted">
            <code class="ticket-id">${esc(id)}</code>
            <span class="muted">${esc(tr("fetchingTicket"))}</span>
          </div>`;
        }
        if (err && conn) {
          return `<div class="ticket-card ticket-muted">
            <code class="ticket-id">${esc(id)}</code>
            <span class="muted">${esc(err)}</span>
            <button type="button" class="text-action" data-fetch-ticket="${esc(id)}">${esc(tr("retry"))}</button>
          </div>`;
        }
        if (conn) {
          return `<div class="ticket-card ticket-muted">
            <code class="ticket-id">${esc(id)}</code>
            <button type="button" class="text-action" data-fetch-ticket="${esc(id)}">${esc(tr("refreshTickets"))}</button>
          </div>`;
        }
        return `<div class="ticket-card ticket-muted">
          <span class="muted">${esc(tr("detectedTicket"))}</span>
          <code class="ticket-id">${esc(id)}</code>
          <button type="button" class="text-action" data-open-connectors>${esc(tr("configureMCP"))}</button>
        </div>`;
      })
      .join("");
    return `<div class="ticket-block">
      <div class="ticket-block-head">
        <h3>${esc(tr("ticketContext"))}</h3>
        ${hasConnector ? `<button type="button" class="text-action" data-refresh-tickets ${anyFetching ? "disabled" : ""}>${esc(anyFetching ? tr("testing") : tr("refreshTickets"))}</button>` : ""}
      </div>
      ${cards}
    </div>`;
  }
  function redrawTickets() {
    const block = document.querySelector(".ticket-block");
    if (block && theme()) block.outerHTML = ticketContextBlock(theme());
  }
  async function fetchTickets(ids, force) {
    const attempts = state.attemptedTickets;
    const clean = [];
    for (const id of ids) {
      const key = id.toUpperCase();
      if (!canFetchTicket(id) || state.fetchingTickets.has(key) || (!force && attempts.has(key))) continue;
      clean.push(id);
      state.fetchingTickets.add(key);
      attempts.add(key);
      state.ticketErrors.delete(key);
    }
    if (!clean.length) return;
    redrawTickets();
    try {
      const res = await request("/api/tickets/fetch", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Theworld-Action": "fetch-tickets" },
        body: JSON.stringify({ ids: clean, force: Boolean(force) }),
      });
      if (attempts !== state.attemptedTickets) return;
      const updated = new Map();
      for (const item of res.fetched || []) {
        const key = item.id.toUpperCase();
        if (item.error) state.ticketErrors.set(key, item.error);
        else {
          updated.set(key, item);
          attempts.delete(key);
        }
      }
      // The user may have changed scope or started editing during the request.
      for (const t of state.report.Themes || []) {
        const cached = new Map((t.tickets || []).map((tk) => [tk.id.toUpperCase(), tk]));
        t.tickets = (t.TicketIDs || []).map((id) => updated.get(id.toUpperCase()) || cached.get(id.toUpperCase())).filter(Boolean);
      }
      if (force) notice(tr(updated.size === clean.length ? "ticketsRefreshed" : "failed"));
    } catch (err) {
      if (attempts !== state.attemptedTickets) return;
      for (const id of clean) state.ticketErrors.set(id.toUpperCase(), err.message);
      if (force) notice(`${tr("failed")} · ${err.message}`);
    } finally {
      for (const id of clean) state.fetchingTickets.delete(id.toUpperCase());
      redrawTickets();
      if (attempts !== state.attemptedTickets) maybeAutoFetchTickets(theme());
    }
  }
  function maybeAutoFetchTickets(t) {
    if (!t || !t.TicketIDs?.length) return;
    const cached = new Set((t.tickets || []).map((tk) => String(tk.id || "").toUpperCase()));
    const missing = t.TicketIDs.filter((id) => !cached.has(id.toUpperCase()));
    if (missing.length) fetchTickets(missing, false);
  }
  function sidebar() {
    const all = state.report.Themes || [],
      search = $("search").value.trim().toLowerCase();
    const shown = all.filter((t) =>
      [keyLabel(t.Key), t.Key, t.Title].join(" ").toLowerCase().includes(search),
    );
    if (!shown.some((t) => t.ID === state.selected)) {
      state.selected = shown[0]?.ID;
      state.editing = null;
    }
    $("count").textContent = shown.length;
    $("themes").innerHTML =
      shown
        .map((t) => {
          const turns = t.turns || [];
          const agents = [...new Set(turns.map((turn) => agent(turn.agent)))].join(" / ");
          return `<button class="theme" data-id="${esc(t.ID)}" aria-current="${t.ID === state.selected}">
        <span class="meta">${esc(keyLabel(t.Key))} · ${esc(when(t.UpdatedAt || state.report.CapturedAt) || tr("untimed"))}</span>
        <strong>${esc(keyLabel(t.Title))}</strong>
        <span class="stats">${nlabel(t.Files?.length || 0, "file", "files")} ${delta(t)}</span>
        ${turns.length ? `<span class="agent">${esc(agents)} · ${nlabel(turns.length, "turn", "turns")}</span>` : ""}
      </button>`;
        })
        .join("") || `<p class="muted">${tr(search ? "noMatch" : "empty")}</p>`;
  }
  function chips(paths) {
    return (paths || [])
      .map((p) => `<button class="chip" data-file="${esc(p)}"><code>${esc(p)}</code></button>`)
      .join("");
  }
  function commands(logs) {
    if (!logs?.length) return "";
    return `<details class="logs"><summary>${tr("logs")} <small>${logs.length}</small></summary>${logs
      .map(
        (run) => `<div class="run">
      <small>${esc(when(run.timestamp))}${run.duration_ms ? ` · ${run.duration_ms} ms` : ""}</small>
      <pre>${esc(run.command)}</pre>${run.output ? `<p>${esc(run.output)}</p>` : ""}</div>`,
      )
      .join("")}</details>`;
  }
  function turnTimeline(turns) {
    if (!turns?.length) return "";
    return `<section><h2>${tr("timeline")}</h2><ol class="timeline">${turns
      .map(
        (turn, i) => `<li data-turn="${i}">
      <div class="turn-meta"><strong>${esc(agent(turn.agent))}</strong> <time>${esc(when(turn.timestamp))}</time>
        <code>${esc(turn.turn_id || `${tr("turn")} ${i + 1}`)}</code>${turn.branch ? `<code>${esc(turn.branch)}</code>` : ""}</div>
      <h3>${tr("from")}</h3><p>${esc(turn.prompt || tr("noInput"))}</p>
      <h3>${tr("thinking")}</h3><p>${esc(turn.summary || tr("noSummary"))}</p>${list(turn.summary_bullets)}
      ${turn.files?.length ? `<h3>${tr("changed")}</h3><div class="chips">${chips(turn.files)}</div>` : ""}${commands(turn.checks)}
      </li>`,
      )
      .join("")}</ol></section>`;
  }
  function textSection(t, field) {
    const isInput = field === "requirement",
      section = isInput ? t.Requirement : t.Approach;
    const value = isInput ? section.Text : approachText(t);
    const label = tr(isInput ? "input" : "approach");
    const edit = state.editing === field;
    const heading = `<div class="section-head"><h2>${label}</h2><span class="source">${esc(source(section))}</span>
      ${edit ? "" : `<button class="text-action" data-edit="${field}">${tr("edit")}</button>`}</div>`;
    if (edit)
      return `<section>${heading}<form id="inline" data-field="${field}"><textarea aria-label="${label}" name="body" rows="4">${esc(value)}</textarea>
      ${isInput ? "" : `<label>${tr("bullets")}<textarea name="bullets" rows="4">${esc(highlights(t).join("\n"))}</textarea></label>`}
      <div class="actions"><button type="button" data-cancel>${tr("cancel")}</button><button class="primary">${tr("save")}</button></div></form></section>`;
    const surfaces = [
      ["API", t.APIChanges],
      ["SQL", t.SchemaChanges],
    ]
      .flatMap(([name, items]) =>
        (items || []).map(
          (v) =>
            `<button class="contract" data-file="${esc(v.File)}">${name} · ${esc(tr(v.Change))} <code>${esc(v.Declaration)}</code></button>`,
        ),
      )
      .join("");
    return `<section>${heading}<p>${esc(value || tr(isInput ? "noInput" : "noSummary"))}</p>
      ${isInput ? ticketContextBlock(t) : list(highlights(t)) + `<div class="chips">${surfaces}</div>`}</section>`;
  }
  function documentView() {
    const t = theme();
    $("copy").disabled = !t;
    if (!t) {
      $("document").innerHTML =
        `<h1>${tr($("search").value ? "noMatch" : "empty")}</h1><p>${tr("emptyHint")}</p>`;
      return;
    }
    const engines = (state.report.SynthEngines || []).filter((e) => e.available);
    const stops = t.TourStops || [];
    $("document").innerHTML =
      `<header class="hero"><div class="meta">${esc(keyLabel(t.Key))} · ${esc(when(t.UpdatedAt || state.report.CapturedAt) || tr("untimed"))}</div>
      <h1>${esc(keyLabel(t.Title))}</h1><div class="hero-foot"><span class="stats">${nlabel(t.Commits?.length || 0, "commit", "commits")} · ${nlabel(t.Files?.length || 0, "file", "files")} ${delta(t)}</span>
      <div class="synth"><label for="engine">${tr("engine")}</label><select id="engine">${opts(engines.length ? engines.map((e) => [e.id, e.label]) : [["", tr("noEngine")]])}</select>
      <button id="generate" class="primary" ${engines.length ? "" : "disabled"}>${tr("generate")}</button></div></div></header>
      ${textSection(t, "requirement")}${textSection(t, "approach")}
      <section><h2>${tr("outputs")}</h2><ol class="stops">${stops
        .map(
          (s, i) => `<li><button class="stop" data-stop="${i}">
        <span class="number">${i + 1}</span><span class="stop-copy"><span class="role">${esc(role(s))}</span><strong>${esc(s.title || s.file)}</strong>
        <span>${esc(narration(s))}</span><code>${esc(s.file)}${s.symbol ? " · " + esc(s.symbol) : ""}</code></span><span aria-hidden="true">→</span></button></li>`,
        )
        .join("")}</ol>
      ${stops.length ? "" : `<p class="muted">${tr("noStops")}</p>`}</section>
      ${turnTimeline(t.turns)}
      <footer><details><summary>${tr("index")}</summary>${(t.Commits || [])
        .map(
          (
            c,
          ) => `<div class="commit" data-commit="${esc(c.Hash)}"><code>${esc(c.Hash.slice(0, 10))}</code>
        <strong>${esc(c.Subject)}</strong><small>${esc(c.Author)} · ${esc(when(c.Date))}</small>${c.Body ? `<p>${esc(c.Body)}</p>` : ""}<div class="chips">${chips(c.Files)}</div></div>`,
        )
        .join("")}
        <div class="chips">${chips(t.Files)}</div></details>${commands(t.run_logs)}</footer>`;
    if (engines.some((e) => e.id === state.engine)) $("engine").value = state.engine;
    $("engine").disabled = !engines.length;
    maybeAutoFetchTickets(t);
  }
  function render() {
    applyLanguage();
    $("connectorsBtn").disabled = !state.report;
    if (!state.report) {
      $("document").textContent = tr("loading");
      return;
    }
    scopeBar();
    sidebar();
    documentView();
    if ($("drawer").open) drawStop();
  }
  function diffBlock(f, caption) {
    if (!f) return `<p>${tr("missingDiff")}</p>`;
    const lines = (f.Diff || "")
      .trimEnd()
      .split("\n")
      .map((line) => {
        const type = line.startsWith("@@")
          ? "hunk"
          : line.startsWith("+") && !line.startsWith("+++")
            ? "add"
            : line.startsWith("-") && !line.startsWith("---")
              ? "del"
              : "";
        return `<span class="${type}">${esc(line)}\n</span>`;
      })
      .join("");
    return `<h3>${esc(caption)} ${delta(f)}</h3>
      ${f.Symbols?.length ? `<p class="symbol-list">${tr("symbols")} · ${f.Symbols.map((sym) => `<code>${esc(sym.Name)} (${esc(tr(sym.Change))})</code>`).join(" · ")}</p>` : ""}
      ${f.Diff && !f.Binary ? `<pre class="diff">${lines}</pre>` : `<p>${tr(f.Binary ? "binary" : "noDiff")}</p>`}`;
  }
  function drawStop() {
    const s = state.stops[state.index];
    $("position").textContent = `${tr("stop")} ${state.index + 1} / ${state.stops.length} · ${role(s)}`;
    $("drawerTitle").textContent = s.title || s.file;
    $("prev").disabled = state.index === 0;
    $("next").disabled = state.index === state.stops.length - 1;
    const content = s.loading
      ? `<p>${tr("loading")}</p>`
      : s.patches?.length
        ? s.patches.map((p) => diffBlock(p.file, `${tr("history")} · ${p.hash.slice(0, 10)}`)).join("")
        : diffBlock(file(s.file), tr("scopeDiff"));
    $("code").innerHTML =
      `<p>${esc(narration(s))}</p><div class="diff-meta"><code>${esc(s.file)}</code></div>${content}`;
    $("code").scrollTop = 0;
  }
  async function loadPatches(stop) {
    const themeID = theme().ID;
    stop.loading = true;
    try {
      const patches = await Promise.all(
        stop.commits.map(async (hash) => {
          const query = new URLSearchParams({ theme: themeID, commit: hash, file: stop.file });
          const res = await fetch("/api/commit-file?" + query);
          if (!res.ok || res.status === 204) return null;
          return { hash, file: await res.json() };
        }),
      );
      stop.patches = patches.filter(Boolean);
    } catch {
      stop.patches = [];
    } finally {
      stop.loading = false;
      if ($("drawer").open && state.stops[state.index] === stop) drawStop();
    }
  }
  function openStop(stops, index) {
    state.stops = stops;
    state.index = index;
    const stop = stops[index];
    if (stop.commits?.length && !stop.patches && !stop.loading) loadPatches(stop);
    drawStop();
    if (!$("drawer").open) $("drawer").showModal();
  }
  function step(offset) {
    const next = state.index + offset;
    if (next >= 0 && next < state.stops.length) openStop(state.stops, next);
  }
  let noticeTimer;
  function notice(message) {
    ($("connectorsDialog").open ? $("connectorsDialog") : document.body).append($("notice"));
    $("notice").textContent = message;
    $("notice").hidden = false;
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => {
      $("notice").hidden = true;
    }, 5000);
  }
  async function request(url, options) {
    const res = await fetch(url, options);
    if (!res.ok) throw new Error((await res.text()).trim() || String(res.status));
    return res.json();
  }
  async function update(url, action, payload, onSuccess) {
    if (state.busy) return;
    state.busy = true;
    document.querySelector(".workspace").inert = true;
    $("scope").disabled = $("author").disabled = $("refresh").disabled = $("lang").disabled = true;
    if (action === "synthesize") $("generate").textContent = tr("busy");
    try {
      state.report = await request(url, {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Theworld-Action": action },
        body: JSON.stringify(payload),
      });
      state.editing = null;
      if (action === "refresh") state.attemptedTickets.clear();
      onSuccess?.();
      render();
      notice(tr(action === "refresh" ? "loaded" : "saved"));
    } catch (err) {
      scopeBar();
      if ($("generate")) $("generate").textContent = tr("generate");
      notice(`${tr("failed")} · ${err.message}`);
    } finally {
      document.querySelector(".workspace").inert = false;
      $("scope").disabled = $("author").disabled = $("refresh").disabled = $("lang").disabled = false;
      state.busy = false;
    }
  }
  $("themes").onclick = (e) => {
    const button = e.target.closest("[data-id]");
    if (!button) return;
    state.selected = button.dataset.id;
    state.editing = null;
    sidebar();
    documentView();
    $("main").scrollTop = 0;
  };
  $("document").onclick = (e) => {
    const button = e.target.closest("button");
    if (!button) return;
    const t = theme(),
      d = button.dataset;
    if ("stop" in d) openStop(t.TourStops, Number(d.stop));
    if ("file" in d) {
      const paths = [...button.closest(".chips").querySelectorAll("[data-file]")].map(
        (el) => el.dataset.file,
      );
      const turnIndex = button.closest("[data-turn]")?.dataset.turn;
      const commit = button.closest("[data-commit]")?.dataset.commit;
      const commits = commit ? [commit] : t.turns?.[turnIndex]?.commits;
      const stops = paths.map((p) => ({ ...t.TourStops?.find((s) => s.file === p), file: p, commits }));
      openStop(stops, paths.indexOf(d.file));
    }
    if (d.edit || "cancel" in d) {
      state.editing = d.edit || null;
      documentView();
      $("inline")?.elements.body.focus();
    }
    if (button.id === "generate")
      update("/api/themes/synthesize", "synthesize", {
        id: t.ID,
        engine: $("engine").value,
        language: state.lang,
      });
    if ("refreshTickets" in d && t?.TicketIDs?.length) fetchTickets(t.TicketIDs, true);
    if ("fetchTicket" in d) fetchTickets([d.fetchTicket], true);
    if ("openConnectors" in d) openConnectorsDialog();
  };
  $("document").onchange = (e) => {
    if (e.target.id === "engine") {
      state.engine = e.target.value;
      localStorage.setItem("theworld_engine", state.engine);
    }
  };
  $("document").onsubmit = (e) => {
    e.preventDefault();
    const t = theme(),
      form = e.target,
      field = form.dataset.field;
    const patch = {
      key: t.RecordedBy ? t.RecordKey : t.Key,
      theme: t.Title,
      files: t.Files,
      commits: t.Commits?.map((c) => c.Hash),
      [field]: form.elements.body.value.trim(),
      clear_fields: [],
    };
    if (!patch[field]) patch.clear_fields.push(field);
    if (field === "approach")
      patch.approach_bullets = form.elements.bullets.value
        .split("\n")
        .map((v) => v.trim())
        .filter(Boolean);
    update("/api/dossiers", "save", patch);
  };
  function renderKeepingInlineDraft() {
    const form = $("inline");
    const selected = state.selected;
    const draft = form && Array.from(form.querySelectorAll("textarea"), (el) => el.value);
    render();
    if (draft && state.selected === selected)
      $("inline")
        ?.querySelectorAll("textarea")
        .forEach((el, i) => {
          el.value = draft[i];
        });
  }
  $("connectorsLang").onclick = $("lang").onclick = () => {
    state.lang = state.lang === "zh" ? "en" : "zh";
    localStorage.setItem("theworld_lang", state.lang);
    renderKeepingInlineDraft();
    if ($("connectorsDialog").open) renderConnectorsDialog(true);
  };
  $("search").oninput = () => {
    if (state.report) {
      sidebar();
      documentView();
    }
  };
  function refreshScope() {
    const value = $("scope").value;
    const payload = { no_sessions: state.report.Options?.no_sessions };
    if (value === "custom") Object.assign(payload, state.report.Options);
    if (value === "staged") payload.Staged = true;
    if (value === "recent") payload.Commits = 20;
    if (["today", "7d", "30d"].includes(value)) payload.since = value;
    if (payload.since || payload.until || payload.author) payload.author = $("author").value;
    update("/api/refresh", "refresh", payload);
  }
  $("scope").onchange = $("author").onchange = refreshScope;
  $("refresh").onclick = () => (state.report ? update("/api/refresh", "refresh") : init());
  $("close").onclick = () => $("drawer").close();
  $("prev").onclick = () => step(-1);
  $("next").onclick = () => step(1);
  $("drawer").onkeydown = (e) => {
    if (e.key === "Escape") {
      e.preventDefault();
      $("drawer").close();
    } else if (["ArrowLeft", "[", "ArrowRight", "]"].includes(e.key)) {
      e.preventDefault();
      step(["ArrowLeft", "["].includes(e.key) ? -1 : 1);
    }
  };
  $("newTheme").onclick = () => $("newDialog").showModal();
  $("cancelNew").onclick = () => $("newDialog").close();
  $("newForm").onsubmit = (e) => {
    e.preventDefault();
    const payload = Object.fromEntries(new FormData(e.target));
    update("/api/dossiers", "save", payload, () => {
      state.selected = state.report.Themes.find((t) => t.Key === (payload.key || payload.theme))?.ID;
      $("search").value = "";
      $("newDialog").close();
      $("newForm").reset();
    });
  };
  $("copy").onclick = async () => {
    try {
      const t = theme();
      const lines = [
        `# ${keyLabel(t.Title)}`,
        keyLabel(t.Key),
        `## ${tr("input")}`,
        t.Requirement.Text || tr("noInput"),
        ...(t.tickets?.length
          ? [
              `### ${tr("ticketContext")}`,
              ...t.tickets.map(
                (tk) =>
                  `- ${tk.id}${tk.title ? " · " + tk.title : ""}${tk.status ? ` (${tk.status})` : ""}${tk.url ? " " + tk.url : ""}${tk.summary ? "\n  " + tk.summary : ""}`,
              ),
            ]
          : []),
        `## ${tr("approach")}`,
        approachText(t) || tr("noSummary"),
        ...highlights(t).map((point) => "- " + point),
        `## ${tr("outputs")}`,
        ...(t.TourStops || []).map(
          (s, i) => `${i + 1}. ${role(s)} · ${s.title || s.file} · ${s.file}\n   ${narration(s)}`,
        ),
      ];
      if (t.turns?.length) lines.push("## " + tr("timeline"));
      for (const turn of t.turns || []) {
        lines.push(
          `### ${agent(turn.agent)} · ${turn.turn_id || ""} · ${when(turn.timestamp)}`,
          turn.prompt || tr("noInput"),
          turn.summary || tr("noSummary"),
          ...(turn.summary_bullets || []).map((point) => "- " + point),
          (turn.files || []).join(", "),
        );
      }
      if (t.run_logs?.length) lines.push("## " + tr("logs"));
      for (const run of t.run_logs || []) lines.push(`- ${run.command}\n  ${run.output || ""}`);
      await navigator.clipboard.writeText(lines.filter(Boolean).join("\n\n"));
      notice(tr("copied"));
    } catch (err) {
      notice(`${tr("failed")} · ${err.message}`);
    }
  };
  function headersToText(headers) {
    return Object.entries(headers || {})
      .map(([k, v]) => `${k}: ${v}`)
      .join("\n");
  }
  function textToHeaders(raw) {
    const out = {};
    for (const line of String(raw || "").split("\n")) {
      if (!line.trim()) continue;
      const idx = line.indexOf(":");
      if (idx <= 0 || !line.slice(0, idx).trim()) throw new Error(tr("invalidHeader"));
      const k = line.slice(0, idx).trim();
      const v = line.slice(idx + 1).trim();
      out[k] = v;
    }
    return out;
  }
  function suggestArgsFromTool(tool) {
    const props = tool?.inputSchema?.properties || {};
    const required = Array.isArray(tool?.inputSchema?.required) ? tool.inputSchema.required : [];
    const keys = Object.keys(props);
    const preferred = ["ticket_id", "issue_id", "display_id", "issue_key", "key", "id", "ticket", "issue", "query"];
    let pick = preferred.find((k) => keys.includes(k));
    if (!pick) pick = required.find((k) => keys.includes(k)) || keys[0] || "id";
    return { [pick]: "{{ticket}}" };
  }
  function emptyConnector() {
    return {
      id: "",
      name: "",
      enabled: true,
      transport: "http",
      url: "",
      headers: {},
      command: "",
      args: [],
      ticket_pattern: "\\b[A-Z]{2,10}-\\d+\\b",
      tool: "",
      arguments: { id: "{{ticket}}" },
      url_template: "",
      timeout_seconds: 15,
    };
  }
  function readConnectorForm() {
    const form = $("connectorForm");
    if (!form) return null;
    const fd = new FormData(form);
    const transport = String(fd.get("transport") || "http");
    const rawArgs = String(fd.get("arguments_json") || "").trim();
    let parsedArgs = {};
    if (rawArgs) {
      try {
        parsedArgs = JSON.parse(rawArgs);
      } catch {
        throw new Error(tr("invalidJSON"));
      }
      if (!parsedArgs || typeof parsedArgs !== "object" || Array.isArray(parsedArgs)) throw new Error(tr("invalidJSON"));
    }
    return {
      id: state.editingConnector.id,
      name: String(fd.get("name") || "").trim(),
      enabled: form.elements.enabled.checked,
      transport,
      url: transport === "stdio" ? "" : String(fd.get("url") || "").trim(),
      headers: transport === "stdio" ? {} : textToHeaders(fd.get("headers")),
      env: transport === "stdio" ? state.editingConnector.env : undefined,
      command: transport === "stdio" ? String(fd.get("command") || "").trim() : "",
      args:
        transport === "stdio"
          ? String(fd.get("cmd_args") || "")
              .split("\n")
              .map((s) => s.trim())
              .filter(Boolean)
          : [],
      ticket_pattern: String(fd.get("ticket_pattern") || "").trim(),
      tool: String(fd.get("tool") || "").trim(),
      arguments: parsedArgs,
      url_template: String(fd.get("url_template") || "").trim(),
      timeout_seconds: state.editingConnector.timeout_seconds,
    };
  }
  function setTransportFields() {
    const stdio = $("connTransport").value === "stdio";
    $("connHTTP").hidden = $("connHTTP").disabled = stdio;
    $("connStdio").hidden = $("connStdio").disabled = !stdio;
  }
  function renderConnectorsDialog(preserveDraft = false) {
    // Keep raw values, including partially typed JSON, during translation and requests.
    const previous = preserveDraft && $("connectorForm");
    $("connectorsBody").inert = Boolean(state.connectorBusy);
    const conns = state.report?.Connectors || [];
    $("connectorsPath").textContent = state.report?.ConnectorsPath || "~/.config/theworld/connectors.json";
    const c = state.editingConnector;
    const listHTML = `<p class="muted">${esc(tr("connectorsIntro"))}</p>
      <div class="connectors-list">
        ${
          conns.length
            ? conns
                .map(
                  (item) => `<div class="connector-row">
                  <div class="connector-info">
                    <div class="connector-top">
                      <strong>${esc(item.name || item.id)}</strong>
                      <span class="ticket-pill">${esc(item.transport.toUpperCase())}</span>
                      <span class="ticket-pill ${item.enabled ? "pill-on" : ""}">${esc(tr(item.enabled ? "enabled" : "disabled"))}</span>
                    </div>
                    <code class="muted">${esc(item.url || item.command || "")}</code>
                    <small>${esc(item.tool || "—")} · ${esc(item.ticket_pattern || "\\b[A-Z]{2,10}-\\d+\\b")}</small>
                  </div>
                  ${item.scope === "repo" ? `<small>${esc(tr("repoConnector"))}</small>` : `<div class="actions">
                    <button type="button" data-edit-conn="${esc(item.id)}">${esc(tr("edit"))}</button>
                    <button type="button" data-del-conn="${esc(item.id)}">${esc(tr("delete"))}</button>
                  </div>`}
                </div>`,
                )
                .join("")
            : `<p class="muted">${esc(tr("noConnectors"))}</p>`
        }
      </div>
      <div class="actions"><button type="button" id="addConnectorBtn" class="primary">${esc(tr("addConnector"))}</button></div>`;

    if (!c) {
      $("connectorsBody").innerHTML = listHTML;
      return;
    }
    const toolsHTML = state.discoveredTools.length
      ? `<div class="tool-list"><small>${esc(tr("discoveredTools"))}</small><div class="chips">${state.discoveredTools
          .map(
            (tool, idx) =>
              `<button type="button" class="chip" data-pick-tool="${idx}"><code>${esc(tool.name)}</code>${tool.description ? ` · ${esc(tool.description.slice(0, 60))}` : ""}</button>`,
          )
          .join("")}</div></div>`
      : "";
    const testHTML = state.testResult
      ? state.testResult.error
        ? `<div class="ticket-card ticket-muted"><span class="muted">${esc(state.testResult.error)}</span></div>`
        : `<div class="ticket-card">
            <div class="ticket-head">
              <code class="ticket-id">${esc(state.testResult.id)}</code>
              ${state.testResult.title ? `<strong>${esc(state.testResult.title)}</strong>` : ""}
              ${[state.testResult.status, state.testResult.priority, state.testResult.assignee]
                .filter(Boolean)
                .map((m) => `<span class="ticket-pill">${esc(m)}</span>`)
                .join("")}
            </div>
            ${state.testResult.summary ? `<p class="ticket-summary">${esc(state.testResult.summary)}</p>` : ""}
          </div>`
      : "";

    $("connectorsBody").innerHTML = `
      <form id="connectorForm" class="connector-form">
        <div class="form-row-2">
          <label><span>${esc(tr("connName"))}</span><input name="name" value="${esc(c.name || "")}" placeholder="CawPlan / Linear / Jira" required></label>
          <label><span>${esc(tr("connTransport"))}</span>
            <select name="transport" id="connTransport">
              <option value="http" ${c.transport === "http" ? "selected" : ""}>${esc(tr("connTransportHTTP"))}</option>
              <option value="sse" ${c.transport === "sse" ? "selected" : ""}>${esc(tr("connTransportSSE"))}</option>
              <option value="stdio" ${c.transport === "stdio" ? "selected" : ""}>${esc(tr("connTransportStdio"))}</option>
            </select>
          </label>
        </div>
        <fieldset id="connHTTP">
          <label><span>${esc(tr("connURL"))}</span><input name="url" type="url" value="${esc(c.url || "")}" placeholder="https://mcp.example.com/mcp" required></label>
          <label><span>${esc(tr("connHeaders"))}</span><textarea name="headers" rows="2" placeholder="Authorization: Bearer \${TICKET_TOKEN}">${esc(headersToText(c.headers))}</textarea></label>
        </fieldset>
        <fieldset id="connStdio">
          <label><span>${esc(tr("connCommand"))}</span><input name="command" value="${esc(c.command || "")}" placeholder="npx" required></label>
          <label><span>${esc(tr("connArgs"))}</span><textarea name="cmd_args" rows="2">${esc((c.args || []).join("\n"))}</textarea></label>
        </fieldset>
        <div class="inline-bar">
          <button type="button" id="discoverToolsBtn" ${state.connectorBusy ? "disabled" : ""}>${esc(tr(state.connectorBusy === "discover" ? "discovering" : "discoverTools"))}</button>
        </div>
        ${toolsHTML}
        <div class="form-row-2">
          <label><span>${esc(tr("connTool"))}</span><input name="tool" value="${esc(c.tool || "")}" placeholder="get_ticket"></label>
          <label><span>${esc(tr("connPattern"))}</span><input name="ticket_pattern" value="${esc(c.ticket_pattern || "")}" placeholder="\\bCAWP-\\d+\\b"></label>
        </div>
        <label><span>${esc(tr("connArgsJSON"))}</span><textarea name="arguments_json" rows="2">${esc(JSON.stringify(c.arguments && Object.keys(c.arguments).length ? c.arguments : { id: "{{ticket}}" }, null, 2))}</textarea></label>
        <label><span>${esc(tr("connURLTemplate"))}</span><input name="url_template" value="${esc(c.url_template || "")}" placeholder="https://app.example.com/issue/{{ticket}}"></label>
        <label class="checkbox-row"><input type="checkbox" name="enabled" ${c.enabled !== false ? "checked" : ""}><span>${esc(tr("connEnabled"))}</span></label>
        <div class="test-bar">
          <input id="testTicketInput" name="test_ticket" type="text" aria-label="${esc(tr("testTicketPlaceholder"))}" placeholder="${esc(tr("testTicketPlaceholder"))}">
          <button type="button" id="testConnectorBtn" ${state.connectorBusy ? "disabled" : ""}>${esc(tr(state.connectorBusy === "test" ? "testing" : "testTicket"))}</button>
        </div>
        ${testHTML}
        <div class="actions">
          <button type="button" id="cancelConnectorBtn">${esc(tr("cancel"))}</button>
          <button type="submit" class="primary" ${state.connectorBusy ? "disabled" : ""}>${esc(tr("save"))}</button>
        </div>
      </form>`;
    if (previous) {
      const fields = $("connectorForm").elements;
      for (const el of previous.elements) {
        if (!el.name) continue;
        if (el.type === "checkbox") fields.namedItem(el.name).checked = el.checked;
        else fields.namedItem(el.name).value = el.value;
      }
    }
    setTransportFields();
  }
  function openConnectorsDialog() {
    if (!state.connectorBusy) {
      state.editingConnector = null;
      state.discoveredTools = [];
      state.testResult = null;
      renderConnectorsDialog();
    }
    if (!$("connectorsDialog").open) $("connectorsDialog").showModal();
  }
  $("connectorsBtn").onclick = openConnectorsDialog;
  $("closeConnectors").onclick = () => $("connectorsDialog").close();
  function connectorsChanged() {
    state.attemptedTickets = new Set();
    state.ticketErrors.clear();
    renderKeepingInlineDraft();
  }
  $("connectorsBody").onclick = async (e) => {
    const btn = e.target.closest("button");
    if (!btn || state.connectorBusy) return;
    if (btn.id === "addConnectorBtn") {
      state.editingConnector = emptyConnector();
      state.discoveredTools = [];
      state.testResult = null;
      renderConnectorsDialog();
      return;
    }
    if (btn.id === "cancelConnectorBtn") {
      state.editingConnector = null;
      state.discoveredTools = [];
      state.testResult = null;
      renderConnectorsDialog();
      return;
    }
    if (btn.dataset.editConn) {
      const found = (state.report?.Connectors || []).find((x) => x.id === btn.dataset.editConn);
      if (found) {
        state.editingConnector = found;
        state.discoveredTools = [];
        state.testResult = null;
        renderConnectorsDialog();
      }
      return;
    }
    if (btn.dataset.delConn) {
      state.connectorBusy = "delete";
      renderConnectorsDialog();
      try {
        state.report = await request("/api/connectors/delete", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Theworld-Action": "delete-connector" },
          body: JSON.stringify({ id: btn.dataset.delConn }),
        });
        connectorsChanged();
        notice(tr("connectorDeleted"));
      } catch (err) {
        notice(`${tr("failed")} · ${err.message}`);
      } finally {
        state.connectorBusy = false;
        renderConnectorsDialog();
      }
      return;
    }
    if ("pickTool" in btn.dataset) {
      const tool = state.discoveredTools[Number(btn.dataset.pickTool)];
      const form = $("connectorForm");
      if (tool && form) {
        form.elements.tool.value = tool.name;
        form.elements.arguments_json.value = JSON.stringify(suggestArgsFromTool(tool), null, 2);
      }
      return;
    }
    if (btn.id === "discoverToolsBtn") {
      try {
        const draft = readConnectorForm();
        state.connectorBusy = "discover";
        state.discoveredTools = [];
        renderConnectorsDialog(true);
        const res = await request("/api/connectors/discover", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Theworld-Action": "discover-connector" },
          body: JSON.stringify(draft),
        });
        state.discoveredTools = res.tools || [];
      } catch (err) {
        notice(`${tr("failed")} · ${err.message}`);
      } finally {
        state.connectorBusy = false;
        renderConnectorsDialog(true);
      }
      return;
    }
    if (btn.id === "testConnectorBtn") {
      const ticketID = ($("testTicketInput")?.value || "").trim();
      if (!ticketID) return;
      try {
        const draft = readConnectorForm();
        state.connectorBusy = "test";
        state.testResult = null;
        renderConnectorsDialog(true);
        const res = await request("/api/connectors/test", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Theworld-Action": "test-connector" },
          body: JSON.stringify({ connector: draft, ticket_id: ticketID }),
        });
        state.testResult = res.ticket || null;
      } catch (err) {
        state.testResult = { error: err.message };
      } finally {
        state.connectorBusy = false;
        renderConnectorsDialog(true);
      }
    }
  };
  $("connectorsBody").onchange = (e) => {
    if (e.target.id === "connTransport") {
      state.discoveredTools = [];
      state.testResult = null;
      renderConnectorsDialog(true);
    }
  };
  $("connectorsBody").onsubmit = async (e) => {
    e.preventDefault();
    if (e.target !== $("connectorForm") || state.connectorBusy) return;
    try {
      const payload = readConnectorForm();
      state.connectorBusy = "save";
      renderConnectorsDialog(true);
      state.report = await request("/api/connectors", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Theworld-Action": "save-connector" },
        body: JSON.stringify(payload),
      });
      state.editingConnector = null;
      state.discoveredTools = [];
      state.testResult = null;
      connectorsChanged();
      notice(tr("connectorSaved"));
    } catch (err) {
      notice(`${tr("failed")} · ${err.message}`);
    } finally {
      state.connectorBusy = false;
      renderConnectorsDialog(true);
    }
  };
  async function init() {
    render();
    try {
      [state.report, state.history] = await Promise.all([
        request("/api/report"),
        request("/api/history").catch(() => ({})),
      ]);
      render();
    } catch (err) {
      $("document").textContent = `${tr("failed")} · ${err.message}`;
    }
  }
  init();
})();
