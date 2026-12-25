(() => {
  "use strict";

  const I18N = {
    fa: {
      brand_sub: "دستیار هوشمند آفلاین",
      new_chat: "گفت‌وگوی جدید",
      palette_trigger: "جستجو و دستورات...",
      palette_ph: "دستور یا بخش مورد نظر را تایپ کنید...",
      recent_chats: "گفت‌وگوها",
      workspace_lbl: "میز کار سیستم",
      nav_chat: "دستیار و ترمینال",
      nav_system: "منابع و پروسس‌ها",
      nav_history: "تاریخچه و ممیزی",
      nav_model: "مدل هوش مصنوعی",
      nav_security: "امنیت و سیاست‌ها",
      nav_kb: "پایگاه دانش (۳۱ ابزار)",
      btn_report: "گزارش",
      opt_autorun: "اجرای خودکار Read-Only",
      welcome_title: "چطور می‌توانم کمکتان کنم؟",
      welcome_sub: "سوالات آزاد لینوکس را بپرسید یا ۳۱ عملیات واقعی سیستم را به فارسی و انگلیسی اجرا کنید — سریع، ایمن و کاملاً محلی.",
      st1_t: "ممیزی امنیتی سیستم", st1_d: "امتیاز ۰–۱۰۰ کرنل، مجوزها، SSH و پورت‌های عمومی",
      st2_t: "پروسس‌های پرمصرف", st2_d: "مشاهده زنده مصرف حافظه رم از /proc",
      st3_t: "پرسش هوشمند آفلاین", st3_d: "تفاوت pacman و yay + راهنمای تأییدشده",
      st4_t: "یافتن بزرگ‌ترین فایل‌ها", st4_d: "اسکن ایمن مسیر مجاز بدون shell و symlink",
      st5_t: "پورت‌های باز شبکه", st5_d: "نمایش سوکت‌های در حال گوش‌دادن (ss -tuln)",
      st6_t: "نصب ایمن با تأیید", st6_d: "برنامه‌ریزی دقیق، SHA-256 PlanHash و تأیید صریح",
      prompt_ph: "هر سوالی دارید بپرسید یا دستوری به فارسی/انگلیسی (مثل /audit) بنویسید...",
      composer_hint: "Enter ارسال · Ctrl+K دستورات سریع · هیچ تغییری بدون تأیید شما اجرا نمی‌شود",
      chart_ram: "روند مصرف حافظه رم (زنده)",
      chart_load: "بار پردازشی سیستم (Load Avg)",
      proc_title: "فرایندهای پرمصرف زنده (/proc)",
      power_title: "باتری و حسگر دما",
      os_title: "سیستم‌عامل و آداپتور",
      disks_title: "حافظه‌های متصل",
      history_title: "تاریخچه و لاگ ممیزی (SHA-256)",
      history_ph: "جستجو...",
      btn_verify_chain: "راستی‌آزمایی زنجیره",
      snapshots_title: "نسخه‌های پشتیبان بازیابی (Rollback)",
      model_status_title: "وضعیت هوش مصنوعی محلی (llama.cpp)",
      btn_warmup: "بارگذاری در RAM", btn_unload: "تخلیه از RAM",
      model_cfg_title: "تنظیمات مدل و منابع",
      posture_title: "امتیاز امنیت محلی سیستم",
      posture_sub: "بررسی بدون shell و فقط‌خواندنی کرنل (ASLR / kptr / dmesg)، مجوز فایل‌های حساس، پورت‌های عمومی، SSH و زنجیره هش ممیزی.",
      btn_run_audit: "اجرای ممیزی جدید",
      btn_export_md: "دانلود گزارش (MD)",
      btn_export_json: "JSON",
      audit_findings_title: "یافته‌های ممیزی امنیتی",
      sec_shield_title: "سپر امنیتی و تشخیص ناهنجاری",
      btn_reset_lock: "بازگشایی قفل جلسه",
      sec_policy_title: "سیاست‌های امنیتی (قوانین سخت غیرقابل دور زدن)",
      kb_title: "پایگاه دانش آفلاین و کاتالوگ ابزارها",
      kb_ph: "جستجو در ابزارها، خطاها و راهنماها...",
      kb_actions: "عملیات ثبت‌شده و اعتبارسنجی‌شده (Allowlist)",
      kb_guides: "راهنماهای تأییدشده آفلاین (کلیک برای نمایش در چت)",
      kb_errors: "امضاهای خطای شناخته‌شده لینوکس",
      modal_title: "تأیید و اجرای دستور",
      modal_open_term: "باز کردن پنجره ترمینال کوچک واقعی (96x28) برای اجرا و ورود رمز sudo",
      btn_cancel: "انصراف", btn_confirm: "تأیید و اجرا", btn_save: "ذخیره تنظیمات",
      btn_approve: "تأیید و اجرا", btn_run: "اجرا", btn_open_term: "اجرا در ترمینال", btn_rollback: "بازگردانی (Rollback)",
      lbl_allow_priv: "اجازه اجرای واقعی دستورات با sudo",
      lbl_open_term: "باز کردن پنجره ترمینال کوچک واقعی پس از تأیید",
      lbl_req_phrase: "الزام تایپ عبارت CONFIRM برای حذف",
      toggle_lbl: "EN / LTR",
      col_time: "زمان", col_cat: "دسته", col_action: "عملیات", col_risk: "خطر", col_status: "وضعیت", col_summary: "خلاصه",
    },
    en: {
      brand_sub: "Offline Intelligent Assistant",
      new_chat: "New Chat",
      palette_trigger: "Search & commands...",
      palette_ph: "Type a command, diagnostic, or view...",
      recent_chats: "Conversations",
      workspace_lbl: "System Workspace",
      nav_chat: "Assistant & Terminal",
      nav_system: "Resources & Processes",
      nav_history: "History & Audit",
      nav_model: "Local AI Model",
      nav_security: "Security & Policies",
      nav_kb: "Knowledge Base (31 Tools)",
      btn_report: "Report",
      opt_autorun: "Auto-run Read-Only",
      welcome_title: "How can I help you?",
      welcome_sub: "Ask open-ended Linux questions or run 31 real, verified OS actions in Persian or English — fast, safe, and 100% local.",
      st1_t: "Security Posture Audit", st1_d: "Score kernel sysctls, permissions, SSH & public ports (0–100)",
      st2_t: "Top Processes", st2_d: "See live RAM consumption directly from /proc",
      st3_t: "Offline AI Answer", st3_d: "Explain pacman vs yay with verified offline guide",
      st4_t: "Largest Files Scan", st4_d: "Traversal-safe disk hog scan (no shell, no symlink escape)",
      st5_t: "Listening Ports", st5_d: "Inspect open TCP/UDP sockets (ss -tuln)",
      st6_t: "Safe Install Plan", st6_d: "Exact argv, SHA-256 PlanHash & explicit approval",
      prompt_ph: "Ask anything or type a command in Persian/English (e.g. /audit)...",
      composer_hint: "Enter to send · Ctrl+K quick commands · Nothing mutates without explicit approval",
      chart_ram: "Live RAM Usage Trend",
      chart_load: "Live Load Average (1m)",
      proc_title: "Live Top Processes (/proc)",
      power_title: "Battery & Thermal Sensors",
      os_title: "OS Environment & Adapter",
      disks_title: "Mounted Volumes",
      history_title: "Tamper-Evident Audit Log (SHA-256)",
      history_ph: "Search audit log...",
      btn_verify_chain: "Verify Hash Chain",
      snapshots_title: "Rollback Snapshots",
      model_status_title: "Local AI Runtime (llama.cpp)",
      btn_warmup: "Load into RAM", btn_unload: "Unload from RAM",
      model_cfg_title: "Model & Resource Settings",
      posture_title: "Local System Security Score",
      posture_sub: "Shell-free read-only audit of kernel hardening (ASLR / kptr / dmesg), sensitive file modes, public listeners, SSH & audit chain.",
      btn_run_audit: "Run Fresh Audit",
      btn_export_md: "Export Report (MD)",
      btn_export_json: "JSON",
      audit_findings_title: "Security Audit Findings",
      sec_shield_title: "Security Shield & Anomaly Detection",
      btn_reset_lock: "Reset Session Lock",
      sec_policy_title: "Security Policies (Hard blocks cannot be overridden)",
      kb_title: "Offline Knowledge Base & Tool Catalog",
      kb_ph: "Search tools, errors, and guides...",
      kb_actions: "Registered Typed Actions (Allowlist)",
      kb_guides: "Verified Offline Guides (click to open in chat)",
      kb_errors: "Curated Linux Error Signatures",
      modal_title: "Confirm & Execute Command",
      modal_open_term: "Open compact real terminal window (96×28) for live output & sudo password",
      btn_cancel: "Cancel", btn_confirm: "Approve & Run", btn_save: "Save Settings",
      btn_approve: "Approve & Run", btn_run: "Run", btn_open_term: "Run in Terminal", btn_rollback: "Rollback Snapshot",
      lbl_allow_priv: "Allow real elevated sudo execution",
      lbl_open_term: "Open compact real terminal window on approval",
      lbl_req_phrase: "Require typing CONFIRM phrase for deletions",
      toggle_lbl: "FA / RTL",
      col_time: "Time", col_cat: "Category", col_action: "Action", col_risk: "Risk", col_status: "Status", col_summary: "Summary",
    }
  };

  let lang = "fa";
  let openTerminalPref = true;
  let theme = localStorage.getItem("rs_theme") || "dark";
  let currentConvID = "";
  let modalPlan = null;
  let streamAbort = null;
  let activeView = "chat";
  let kbCategory = "all";
  let ramPctSeries = [];
  let loadAvgSeries = [];
  let paletteIdx = 0;
  let paletteFiltered = [];

  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  function toast(msg, isErr = false) {
    const el = document.createElement("div");
    el.className = `toast${isErr ? " err" : ""}`;
    el.textContent = msg;
    $("toast-stack").appendChild(el);
    setTimeout(() => el.remove(), 3200);
  }

  function applyTheme(next) {
    theme = next === "light" ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem("rs_theme", theme);
    $("btn-theme").textContent = theme === "dark" ? "☀" : "☾";
  }

  async function api(path, opts = {}) {
    const res = await fetch(path, {
      credentials: "same-origin",
      headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
      ...opts,
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
    return data;
  }

  async function downloadReport(fmt = "md") {
    try {
      const res = await fetch(`/api/report/export?format=${encodeURIComponent(fmt)}`, { credentials: "same-origin" });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = fmt === "json" ? "rs-diagnostic-report.json" : "rs-diagnostic-report.md";
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      toast(lang === "fa" ? "گزارش تشخیصی ذخیره شد ✓" : "Diagnostic report exported ✓");
    } catch (e) {
      toast(e.message, true);
    }
  }

  function renderMarkdown(md) {
    const raw = String(md ?? "");
    const parts = raw.split(/```([a-zA-Z0-9_-]*)\n?([\s\S]*?)```/g);
    let html = "";
    for (let i = 0; i < parts.length; i += 3) {
      let text = esc(parts[i]);
      text = text
        .replace(/^### (.+)$/gm, "<strong>$1</strong>")
        .replace(/^## (.+)$/gm, "<strong>$1</strong>")
        .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>")
        .replace(/`([^`\n]+)`/g, "<code>$1</code>")
        .replace(/^\s*[-*•]\s+(.+)$/gm, "<li>$1</li>");
      text = text.replace(/(<li>.*<\/li>\n?)+/g, (m) => `<ul>${m}</ul>`);
      text = text.split(/\n{2,}/).map((blk) => blk.trim().startsWith("<ul>") ? blk : `<p>${blk.replace(/\n/g, "<br>")}</p>`).join("");
      html += text;
      if (i + 2 < parts.length) {
        const codeLang = esc(parts[i + 1] || "shell");
        const codeBody = esc(parts[i + 2].replace(/^\n+|\n+$/g, ""));
        html += `<div class="code-block"><div class="code-bar"><span>${codeLang}</span><button class="copy-btn" type="button">Copy</button></div><pre>${codeBody}</pre></div>`;
      }
    }
    return html;
  }

  function wireCopyButtons(root) {
    root.querySelectorAll(".copy-btn").forEach((btn) => {
      if (btn.dataset.wired) return;
      btn.dataset.wired = "1";
      btn.addEventListener("click", () => {
        const target = btn.dataset.copyText ?? btn.closest(".code-block")?.querySelector("pre")?.textContent ?? "";
        navigator.clipboard?.writeText(target).catch(() => {});
        const orig = btn.textContent;
        btn.textContent = "Copied!";
        setTimeout(() => (btn.textContent = orig), 1400);
      });
    });
  }

  function scrollChat() {
    const el = $("chat-scroll");
    el.scrollTop = el.scrollHeight;
  }

  function applyLang() {
    document.documentElement.lang = lang;
    document.documentElement.dir = lang === "fa" ? "rtl" : "ltr";
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const k = el.getAttribute("data-i18n");
      if (I18N[lang][k]) el.textContent = I18N[lang][k];
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      const k = el.getAttribute("data-i18n-placeholder");
      if (I18N[lang][k]) el.setAttribute("placeholder", I18N[lang][k]);
    });
    $("btn-lang").textContent = I18N[lang].toggle_lbl;
    $("header-title").textContent = I18N[lang][`nav_${activeView}`] || activeView;
  }

  function closeSidebar() {
    $("sidebar").classList.remove("open");
    $("side-backdrop").classList.add("hidden");
  }

  function switchView(view) {
    activeView = view;
    closeSidebar();
    document.querySelectorAll(".nav-btn").forEach((b) => b.classList.toggle("active", b.dataset.view === view));
    document.querySelectorAll(".view").forEach((v) => v.classList.toggle("active", v.id === `view-${view}`));
    $("header-title").textContent = I18N[lang][`nav_${view}`] || view;
    if (view === "system") loadSystemAndProcs();
    if (view === "history") loadHistory();
    if (view === "model") loadStatusAndSettings();
    if (view === "security") { loadStatusAndSettings(); loadSecurityAudit(); }
    if (view === "kb") loadKB();
  }

  function renderSparkline(svgId, values, maxVal, strokeColor, fillColor) {
    const svg = $(svgId);
    if (!svg) return;
    const W = 360, H = 88, pad = 6;
    const data = values.length > 1 ? values : [values[0] || 0, values[0] || 0];
    const hi = Math.max(maxVal, ...data, 1);
    const pts = data.map((v, i) => {
      const x = (i / (data.length - 1)) * (W - pad * 2) + pad;
      const y = H - pad - (Math.max(0, v) / hi) * (H - pad * 2);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    });
    const polyLine = pts.join(" ");
    const area = `${pad},${H - pad} ${polyLine} ${W - pad},${H - pad}`;
    svg.innerHTML = `
      <line x1="0" y1="${H / 2}" x2="${W}" y2="${H / 2}" stroke="rgba(148,163,184,0.12)" stroke-dasharray="4 4" />
      <polygon points="${area}" fill="${fillColor}" />
      <polyline fill="none" stroke="${strokeColor}" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round" points="${polyLine}" />
    `;
  }

  function renderPlanCard(plan, container) {
    if (!plan || !plan.action_id || plan.action_id === "ai.chat") return;
    if (plan.hard_blocked) {
      const div = document.createElement("div");
      div.className = "plan-card blocked";
      div.innerHTML = `<div class="plan-head"><strong>⛔ ${lang === "fa" ? "مسدودسازی غیرقابل دور زدن" : "HARD BLOCKED"}</strong><span class="badge badge-critical">CRITICAL</span></div><div class="muted">${esc(lang === "fa" ? plan.block_reason_fa || plan.block_reason_en : plan.block_reason_en)}</div>`;
      container.appendChild(div);
      return;
    }
    if (plan.ambiguous) return;
    const cmd = (plan.steps || []).map((s) => s.display_cmd).join("\n");
    const div = document.createElement("div");
    div.className = "plan-card";
    div.innerHTML = `
      <div class="plan-head">
        <strong>${esc(lang === "fa" ? (plan.goal_fa || plan.goal_en) : plan.goal_en)}</strong>
        <span class="badge badge-${esc(plan.risk_level || "slate")}">${esc((plan.risk_level || "").replace("_", " "))}</span>
      </div>
      ${cmd ? `<div class="cmd-box"><span>${esc(cmd)}</span><button class="copy-btn" type="button" data-copy-text="${esc(cmd)}">Copy</button></div>` : ""}
      <div class="plan-meta">
        <span>${plan.requires_privilege ? "🔒 root/sudo" : "👤 user"}</span>
        <span dir="ltr">hash: ${esc((plan.plan_hash || "").slice(0, 14))}…</span>
        ${plan.affected_paths?.length ? `<span dir="ltr">${esc(plan.affected_paths.join(", "))}</span>` : ""}
      </div>
      ${(plan.notes || []).map((n) => `<div class="muted" style="color:#f59e0b">${esc(n)}</div>`).join("")}
      <div class="plan-btns"></div>
    `;
    wireCopyButtons(div);
    const btnRow = div.querySelector(".plan-btns");
    if (plan.requires_approval) {
      const b = document.createElement("button");
      b.className = "btn btn-sm btn-emerald";
      b.textContent = I18N[lang].btn_approve;
      b.addEventListener("click", () => openModal(plan, container));
      btnRow.appendChild(b);
      if ((plan.steps || []).some((s) => s.kind === "command") && !plan.requires_phrase) {
        const tb = document.createElement("button");
        tb.className = "btn btn-sm btn-accent";
        tb.textContent = "⌘ " + I18N[lang].btn_open_term;
        tb.addEventListener("click", () => runPlanInline(plan.plan_id, true, "", container, true));
        btnRow.appendChild(tb);
      }
    } else if (!container.dataset.hasResult) {
      const b = document.createElement("button");
      b.className = "btn btn-sm btn-emerald";
      b.textContent = I18N[lang].btn_run;
      b.addEventListener("click", () => runPlanInline(plan.plan_id, false, "", container, false));
      btnRow.appendChild(b);
      if ((plan.steps || []).some((s) => s.kind === "command")) {
        const tb = document.createElement("button");
        tb.className = "btn btn-sm btn-ghost";
        tb.textContent = "⌘ " + I18N[lang].btn_open_term;
        tb.addEventListener("click", () => runPlanInline(plan.plan_id, false, "", container, true));
        btnRow.appendChild(tb);
      }
    }
    container.appendChild(div);
  }

  function renderResultCard(res, container) {
    if (!res) return;
    container.dataset.hasResult = "1";
    const div = document.createElement("div");
    div.className = "result-card";
    let body = "";
    if (res.stdout) body += res.stdout;
    if (res.stderr) body += `\n[stderr]\n${res.stderr}`;
    if (res.error && !res.stderr?.includes(res.error)) body += `\n[error]\n${res.error}`;
    const badgeText = res.terminal_launched
      ? `TERMINAL LIVE · ${res.terminal_app || "term"}`
      : `exit ${res.exit_code}`;
    div.innerHTML = `
      <div class="plan-head">
        <span class="badge ${res.success ? "badge-read_only" : "badge-critical"}">${esc(badgeText)}</span>
        <span class="muted" dir="ltr">${res.duration_ms} ms${res.terminal_pid ? ` · PID ${res.terminal_pid}` : ""}${res.redacted_count ? ` · ${res.redacted_count} redacted` : ""}</span>
      </div>
      <pre class="result-pre">${esc(body.trim() || "(no output)")}</pre>
      <div class="plan-btns"></div>
    `;
    if (res.snapshot_id) {
      const rb = document.createElement("button");
      rb.className = "btn btn-sm btn-ghost";
      rb.textContent = I18N[lang].btn_rollback;
      rb.addEventListener("click", async () => {
        try {
          const out = await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: res.snapshot_id }) });
          rb.textContent = "✓ Restored";
          rb.disabled = true;
          div.querySelector("pre").textContent += `\n\n[rollback] ${out.message}`;
          toast(out.message);
        } catch (e) {
          toast(e.message, true);
        }
      });
      div.querySelector(".plan-btns").appendChild(rb);
    }
    container.appendChild(div);
  }

  function renderTrace(stages, intent, totalMS, container) {
    if (!stages?.length) return;
    const isLLM = intent?.engine === "llm";
    const isGuide = intent?.engine === "kb_guide";
    const label = isLLM ? "✦ Local AI" : isGuide ? "◉ Verified KB" : "⚡ Fast-Path";
    const pill = document.createElement("button");
    pill.type = "button";
    pill.className = "trace-toggle";
    pill.setAttribute("dir", "ltr");
    pill.textContent = `${label} · ${totalMS ?? 0} ms · ▸`;
    const list = document.createElement("div");
    list.className = "trace-list hidden";
    list.setAttribute("dir", "ltr");
    list.innerHTML = stages.map((s) =>
      `<div class="trace-item"><span class="trace-dot t-${esc(s.status)}"></span><strong>${esc(s.stage)}</strong><span class="muted">(${s.time_ms}ms)</span><span class="muted" style="flex:1;word-break:break-word">${esc(s.detail)}</span></div>`
    ).join("");
    pill.addEventListener("click", () => {
      list.classList.toggle("hidden");
      pill.textContent = `${label} · ${totalMS ?? 0} ms · ${list.classList.contains("hidden") ? "▸" : "▾"}`;
    });
    container.appendChild(pill);
    container.appendChild(list);
  }

  function appendUserBubble(text) {
    $("welcome-hero").classList.add("hidden");
    const el = document.createElement("div");
    el.className = "msg msg-user";
    el.innerHTML = `<div class="bubble" dir="auto">${esc(text)}</div>`;
    $("messages").appendChild(el);
    scrollChat();
  }

  function createAssistantBubble() {
    const el = document.createElement("div");
    el.className = "msg msg-assistant";
    el.innerHTML = `<div class="asst-row"><div class="asst-avatar">RS</div><div class="asst-body"><div class="asst-text" dir="auto"><span class="cursor"></span></div><div class="asst-cards"></div><div class="msg-actions"></div></div></div>`;
    $("messages").appendChild(el);
    scrollChat();
    return {
      root: el,
      textEl: el.querySelector(".asst-text"),
      cardsEl: el.querySelector(".asst-cards"),
      actionsEl: el.querySelector(".msg-actions"),
    };
  }

  function addMessageActions(text, actionsEl) {
    if (!text) return;
    const cp = document.createElement("button");
    cp.type = "button";
    cp.className = "trace-toggle";
    cp.textContent = lang === "fa" ? "کپی پاسخ" : "Copy";
    cp.addEventListener("click", () => {
      navigator.clipboard?.writeText(text).catch(() => {});
      toast(lang === "fa" ? "متن پاسخ کپی شد" : "Reply copied");
    });
    actionsEl.appendChild(cp);
  }

  function openModal(plan, targetCardsEl) {
    modalPlan = { plan, targetCardsEl };
    $("modal-risk").textContent = (plan.risk_level || "medium").toUpperCase();
    $("modal-risk").className = `badge badge-${plan.risk_level || "medium"}`;
    const cmd = (plan.steps || []).map((s) => s.display_cmd).join("\n");
    $("modal-body").innerHTML = `
      <div><strong>${esc(lang === "fa" ? plan.goal_fa : plan.goal_en)}</strong></div>
      <div class="muted">${esc(lang === "fa" ? plan.changes_fa : plan.changes_en)}</div>
      <div class="cmd-box"><span>${esc(cmd)}</span></div>
      <div class="muted" dir="ltr" style="text-align:start"><strong>SHA-256 PlanHash:</strong> <code>${esc((plan.plan_hash || "").slice(0, 24))}…</code></div>
      <div class="muted"><strong>Privilege:</strong> ${plan.requires_privilege ? "Root/sudo" : "Unprivileged"} · <strong>Paths:</strong> ${esc((plan.affected_paths || []).join(", ") || "—")}</div>
    `;
    const hasCmd = (plan.steps || []).some((s) => s.kind === "command");
    $("modal-term-wrap").classList.toggle("hidden", !hasCmd);
    $("modal-open-terminal").checked = hasCmd && openTerminalPref;
    $("modal-phrase-input").value = "";
    $("modal-phrase-wrap").classList.toggle("hidden", !plan.requires_phrase);
    $("approval-modal").classList.remove("hidden");
  }

  async function runPlanInline(planID, approved, phrase, cardsEl, openTerminal = false) {
    try {
      const res = await api("/api/execute", {
        method: "POST",
        body: JSON.stringify({ plan_id: planID, approved, phrase, open_terminal: !!openTerminal }),
      });
      renderResultCard(res, cardsEl);
      if (res.terminal_launched) {
        toast(lang === "fa"
          ? `پنجره ترمینال ${res.terminal_app} باز شد (PID ${res.terminal_pid})`
          : `Opened ${res.terminal_app} terminal (PID ${res.terminal_pid})`);
      }
      $("approval-modal").classList.add("hidden");
      scrollChat();
      loadStatus();
    } catch (e) {
      toast(e.message, true);
    }
  }

  async function sendPrompt(overrideText) {
    if (streamAbort) {
      streamAbort.abort();
      streamAbort = null;
      setStreamingUI(false);
      return;
    }
    const text = (overrideText ?? $("prompt-input").value).trim();
    if (!text) return;
    $("prompt-input").value = "";
    autoResizeComposer();
    switchView("chat");
    appendUserBubble(text);
    const asst = createAssistantBubble();

    let streamedText = "";
    streamAbort = new AbortController();
    setStreamingUI(true);

    try {
      const res = await fetch("/api/chat/stream", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          conversation_id: currentConvID,
          text,
          auto_run: $("chk-autorun").checked,
        }),
        signal: streamAbort.signal,
      });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);

      const reader = res.body.getReader();
      const dec = new TextDecoder();
      let buf = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buf += dec.decode(value, { stream: true });
        const lines = buf.split("\n\n");
        buf = lines.pop() || "";
        for (const chunk of lines) {
          const line = chunk.trim();
          if (!line.startsWith("data:")) continue;
          const ev = JSON.parse(line.slice(5).trim());
          if (ev.type === "token") {
            streamedText += ev.data;
            asst.textEl.innerHTML = renderMarkdown(streamedText) + `<span class="cursor"></span>`;
            scrollChat();
          } else if (ev.type === "response") {
            const d = ev.data;
            if (d.conversation_id) currentConvID = d.conversation_id;
            const finalText = d.assistant_reply || streamedText || "";
            asst.textEl.innerHTML = renderMarkdown(finalText);
            wireCopyButtons(asst.textEl);
            renderPlanCard(d.plan, asst.cardsEl);
            if (d.auto_result) renderResultCard(d.auto_result, asst.cardsEl);
            renderTrace(d.stages, d.intent, d.total_ms, asst.actionsEl);
            addMessageActions(finalText, asst.actionsEl);
            $("composer-engine").textContent = `${d.intent?.engine === "llm" ? "Local AI" : "Fast-Path"} · ${d.total_ms}ms`;
            scrollChat();
          }
        }
      }
      loadConversations();
      loadStatus();
    } catch (e) {
      if (e.name === "AbortError") {
        asst.textEl.innerHTML = renderMarkdown(streamedText + "\n\n*(stopped)*");
      } else {
        asst.textEl.innerHTML = `<span style="color:var(--crimson)">${esc(e.message)}</span>`;
      }
    } finally {
      streamAbort = null;
      setStreamingUI(false);
    }
  }

  function setStreamingUI(active) {
    const btn = $("btn-send");
    btn.classList.toggle("streaming", active);
    $("send-icon").textContent = active ? "■" : "↑";
  }

  function autoResizeComposer() {
    const ta = $("prompt-input");
    ta.style.height = "auto";
    ta.style.height = Math.min(ta.scrollHeight, 160) + "px";
  }

  async function loadConversations() {
    try {
      const data = await api("/api/conversations");
      const list = data.conversations || [];
      $("conv-list").innerHTML = list.map((c) =>
        `<div class="conv-item ${c.id === currentConvID ? "active" : ""}" data-id="${esc(c.id)}">
          <span class="conv-title">${esc(c.title)}</span>
          <button class="conv-del" data-del="${esc(c.id)}" title="Delete">×</button>
        </div>`
      ).join("") || `<div class="muted" style="padding:6px 10px">${lang === "fa" ? "گفت‌وگویی ذخیره نشده" : "No saved chats"}</div>`;

      $("conv-list").querySelectorAll(".conv-item").forEach((item) => {
        item.addEventListener("click", (e) => {
          if (e.target.dataset.del) return;
          openConversation(item.dataset.id);
        });
      });
      $("conv-list").querySelectorAll(".conv-del").forEach((btn) => {
        btn.addEventListener("click", async (e) => {
          e.stopPropagation();
          await api(`/api/conversations/${encodeURIComponent(btn.dataset.del)}`, { method: "DELETE" });
          if (currentConvID === btn.dataset.del) newChat();
          loadConversations();
        });
      });
    } catch (_) {}
  }

  async function openConversation(id) {
    currentConvID = id;
    switchView("chat");
    $("messages").innerHTML = "";
    const data = await api(`/api/conversations/${encodeURIComponent(id)}/messages`);
    const msgs = data.messages || [];
    $("welcome-hero").classList.toggle("hidden", msgs.length > 0);
    for (const m of msgs) {
      if (m.role === "user") {
        appendUserBubble(m.content);
      } else {
        const asst = createAssistantBubble();
        asst.textEl.innerHTML = renderMarkdown(m.content);
        wireCopyButtons(asst.textEl);
        try {
          const meta = JSON.parse(m.meta_json || "{}");
          if (meta.result) renderResultCard(meta.result, asst.cardsEl);
          if (meta.plan) renderPlanCard(meta.plan, asst.cardsEl);
          if (meta.stages) renderTrace(meta.stages, meta.intent, meta.total_ms, asst.actionsEl);
        } catch (_) {}
        addMessageActions(m.content, asst.actionsEl);
      }
    }
    loadConversations();
    scrollChat();
  }

  function newChat() {
    currentConvID = "";
    $("messages").innerHTML = "";
    $("welcome-hero").classList.remove("hidden");
    switchView("chat");
    loadConversations();
  }

  async function loadStatus() {
    try {
      const st = await api("/api/status");
      const sys = st.system || {};
      const hw = sys.hardware || {};
      const llm = st.llm || {};

      $("hdr-distro").textContent = `${sys.profile?.id || "linux"} · ${sys.package_manager || "?"}`;
      $("hdr-rss").textContent = `RS ${hw.rs_process_rss_mb ?? 0} MB`;
      $("brain-name").textContent = (llm.model_name || "No model").replace(".gguf", "");
      if (llm.running) {
        $("brain-dot").className = "dot dot-ready";
        $("brain-state").textContent = `${llm.rss_mb} MB · LIVE`;
      } else if (llm.available) {
        $("brain-dot").className = "dot dot-idle";
        $("brain-state").textContent = `Ready (lazy · 0 MB)`;
      } else {
        $("brain-dot").className = "dot dot-off";
        $("brain-state").textContent = "Not installed";
      }

      // Push rolling telemetry samples for live sparklines
      ramPctSeries.push(Number(hw.mem_used_pct || 0));
      loadAvgSeries.push(Number(hw.load_avg_1 || 0));
      if (ramPctSeries.length > 24) ramPctSeries.shift();
      if (loadAvgSeries.length > 24) loadAvgSeries.shift();
      $("ram-live-val").textContent = `${(hw.mem_used_pct || 0).toFixed(1)}%`;
      $("load-live-val").textContent = (hw.load_avg_1 || 0).toFixed(2);
      renderSparkline("svg-ram-chart", ramPctSeries, 100, "#06b6d4", "rgba(6,182,212,0.16)");
      renderSparkline("svg-load-chart", loadAvgSeries, Math.max(hw.cpu_cores || 2, 1), "#10b981", "rgba(16,185,129,0.15)");

      $("llm-grid").innerHTML = [
        ["Available", llm.available ? "Yes" : "No"],
        ["Running", llm.running ? `LIVE (PID ${llm.pid})` : "Idle (0 MB RAM)"],
        ["Model", `${llm.model_name || "—"} (${llm.model_size_mb || 0} MB)`],
        ["RSS", `${llm.rss_mb || 0} MB`],
        ["Idle Timeout", `${llm.idle_timeout_sec || 120}s`],
        ["Last Error", llm.last_error || "None"],
      ].map(([k, v]) => `<div class="kv"><div class="k">${esc(k)}</div><div class="v" dir="ltr">${esc(v)}</div></div>`).join("");

      const sec = st.security || {};
      $("sec-grid").innerHTML = [
        ["Offline Mode", st.offline_only ? "Enforced" : "Off"],
        ["Telemetry", "OFF (Hard-coded)"],
        ["Injection Attempts", String(sec.injection_attempts || 0)],
        ["Hard Blocks", String(sec.hard_blocks || 0)],
        ["Replay Blocked", String(sec.replay_attempts || 0)],
        ["Session Locked", sec.session_locked ? "YES" : "No"],
      ].map(([k, v]) => `<div class="kv"><div class="k">${esc(k)}</div><div class="v">${esc(v)}</div></div>`).join("");

      return st;
    } catch (_) {}
  }

  async function loadSecurityAudit() {
    try {
      const a = await api("/api/security/audit");
      const score = Number(a.score || 0);
      const circ = 314.16;
      const offset = circ - (circ * Math.max(0, Math.min(100, score))) / 100;
      const ring = $("audit-gauge-ring");
      ring.style.strokeDashoffset = offset.toFixed(2);
      ring.style.stroke = score >= 85 ? "var(--emerald)" : score >= 65 ? "var(--amber)" : "var(--crimson)";
      $("audit-score").textContent = String(score);
      $("audit-grade").textContent = `GRADE ${a.grade || "—"}`;
      $("hdr-score").textContent = `SEC ${score}/100`;
      $("audit-stats").innerHTML = `
        <span class="badge badge-pass">${a.passed || 0} PASS</span>
        <span class="badge badge-warn">${a.warnings || 0} WARN</span>
        <span class="badge badge-info">${a.infos || 0} INFO</span>
      `;
      $("audit-findings-grid").innerHTML = (a.findings || []).map((f) =>
        `<div class="info-card">
          <h4><span>${esc(lang === "fa" ? f.title_fa : f.title_en)}</span><span class="badge badge-${esc(f.status)}">${esc(f.status)}</span></h4>
          <p dir="auto">${esc(lang === "fa" ? f.detail_fa : f.detail_en)}</p>
        </div>`
      ).join("");
    } catch (e) {
      toast(e.message, true);
    }
  }

  async function loadSystemAndProcs() {
    const st = await loadStatus();
    if (!st) return;
    const sys = st.system || {};
    const hw = sys.hardware || {};
    const llm = st.llm || {};

    $("hw-kpis").innerHTML = [
      { k: "CPU", v: `${hw.cpu_cores || 0} cores`, s: hw.cpu_model || "" },
      { k: "RAM", v: `${(hw.mem_used_pct || 0).toFixed(1)}%`, s: `${hw.mem_used_mb || 0} / ${hw.mem_total_mb || 0} MB` },
      { k: "Load Avg", v: `${(hw.load_avg_1 || 0).toFixed(2)}`, s: `${(hw.load_avg_5 || 0).toFixed(2)} / ${(hw.load_avg_15 || 0).toFixed(2)}` },
      { k: "RS / LLM RSS", v: `${hw.rs_process_rss_mb || 0} / ${llm.running ? llm.rss_mb : 0} MB`, s: llm.running ? "LLM active" : "LLM unloaded" },
    ].map((m) => `<div class="kpi"><div class="k">${esc(m.k)}</div><div class="v" dir="ltr">${esc(m.v)}</div><div class="s" dir="ltr">${esc(m.s)}</div></div>`).join("");

    $("os-grid").innerHTML = [
      ["OS", sys.pretty_name], ["Kernel", sys.kernel_version], ["Arch", sys.architecture],
      ["Adapter", `${sys.profile?.id} (${sys.package_manager})`], ["Init", sys.init_system],
      ["Display", `${sys.display_server} / ${sys.desktop_env || "none"}`],
      ["User", `${sys.username} (sudo=${sys.can_sudo})`],
      ["Adapters", (sys.loaded_profiles || []).join(", ")],
    ].map(([k, v]) => `<div class="kv"><div class="k">${esc(k)}</div><div class="v" dir="ltr">${esc(v)}</div></div>`).join("");

    $("disks-list").innerHTML = (hw.disks || []).slice(0, 8).map((d) => {
      const tot = (d.total_bytes / 1073741824).toFixed(1);
      const free = (d.free_bytes / 1073741824).toFixed(1);
      return `<div class="info-card"><h4><span dir="ltr">${esc(d.mount_point)}</span><span class="badge badge-slate">${esc(d.fs_type)}</span></h4><p dir="ltr">${free} GB free / ${tot} GB (${d.used_pct.toFixed(1)}%)</p><div class="progress"><div style="width:${Math.min(100, d.used_pct).toFixed(1)}%"></div></div></div>`;
    }).join("");

    const procData = await api("/api/processes");
    $("proc-tbody").innerHTML = (procData.processes || []).map((p) =>
      `<tr><td>${p.pid}</td><td>${esc(p.name)}</td><td>${p.rss_mb.toFixed(1)}</td><td class="muted">${esc(p.cmdline)}</td></tr>`
    ).join("");

    const pwr = await api("/api/power");
    const items = [];
    for (const b of pwr.batteries || []) items.push([b.name, `${b.capacity_pct}% (${b.status})`]);
    for (const t of pwr.thermals || []) items.push([t.type, `${t.temp_c.toFixed(1)}°C`]);
    $("power-grid").innerHTML = items.length
      ? items.map(([k, v]) => `<div class="kv"><div class="k">${esc(k)}</div><div class="v" dir="ltr">${esc(v)}</div></div>`).join("")
      : `<div class="muted">No battery/thermal sensors exposed by host kernel/VM.</div>`;
  }

  async function loadStatusAndSettings() {
    await loadStatus();
    const cfg = await api("/api/settings");
    $("cfg-llm-enabled").checked = !!cfg.model?.enabled;
    $("cfg-model-path").value = cfg.model?.model_path || "";
    $("cfg-server-path").value = cfg.model?.llama_server_path || "";
    $("cfg-threads").value = cfg.model?.threads || 2;
    $("cfg-ctx").value = cfg.model?.context_size || 2048;
    $("cfg-idle").value = cfg.model?.idle_timeout_sec || 120;
    $("cfg-qkv").checked = !!cfg.model?.use_quantized_kv;
    $("cfg-sec-profile").value = cfg.security?.profile || "balanced";
    $("cfg-allow-priv").checked = !!cfg.security?.allow_privilege_action;
    $("cfg-open-term").checked = cfg.security?.open_terminal_on_approve !== false;
    $("cfg-req-phrase").checked = !!cfg.security?.require_phrase_high_risk;
    openTerminalPref = $("cfg-open-term").checked;
    $("cfg-cmd-timeout").value = cfg.security?.command_timeout_sec || 60;
    $("cfg-allowed-roots").value = (cfg.security?.allowed_roots || []).join("\n");
    $("cfg-redact").checked = !!cfg.security?.redact_secrets;
  }

  async function loadHistory() {
    const q = $("history-search").value.trim();
    const data = await api(`/api/history?q=${encodeURIComponent(q)}`);
    $("history-tbody").innerHTML = (data.events || []).map((e) =>
      `<tr><td>${e.id}</td><td dir="ltr">${esc((e.timestamp || "").slice(11, 19))}</td><td>${esc(e.category)}</td><td dir="ltr">${esc(e.action_id || "—")}</td><td><span class="badge badge-${esc(e.risk_level || "slate")}">${esc(e.risk_level || "—")}</span></td><td>${esc(e.status)}</td><td>${esc(e.summary)}</td></tr>`
    ).join("") || `<tr><td colspan="7" class="muted">No records yet.</td></tr>`;

    const sn = await api("/api/snapshots");
    $("snapshots-list").innerHTML = (sn.snapshots || []).map((s) =>
      `<div class="info-card"><h4><span>${esc(s.id)}</span><span class="badge badge-slate">${s.restored ? "Restored" : "Available"}</span></h4><p dir="ltr">${esc(s.original_path)}</p>${s.restored ? "" : `<button class="btn btn-sm btn-ghost" data-snap="${esc(s.id)}">${I18N[lang].btn_rollback}</button>`}</div>`
    ).join("") || `<div class="muted">No rollback snapshots yet.</div>`;
    $("snapshots-list").querySelectorAll("[data-snap]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        try {
          await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: btn.dataset.snap }) });
          toast("Snapshot restored ✓");
          loadHistory();
        } catch (e) { toast(e.message, true); }
      });
    });
  }

  async function loadKB() {
    const q = $("kb-search").value.trim();
    const data = await api(`/api/kb?q=${encodeURIComponent(q)}`);
    const actions = (data.actions || []).filter((a) => kbCategory === "all" || a.category === kbCategory);
    $("kb-actions-grid").innerHTML = actions.map((a) =>
      `<div class="info-card"><h4><span dir="ltr">${esc(a.id)}</span><span class="badge badge-${esc(a.risk)}">${esc(a.risk)}</span></h4><p><strong>${esc(lang === "fa" ? a.title_fa : a.title_en)}</strong></p><p>${esc(lang === "fa" ? a.description_fa : a.description_en)}</p></div>`
    ).join("") || `<div class="muted">No matching actions.</div>`;

    $("kb-guides-grid").innerHTML = (data.guides || []).map((g) =>
      `<div class="info-card clickable" data-guide-q="${esc(lang === "fa" ? g.title_fa : g.title_en)}"><h4><span>${esc(lang === "fa" ? g.title_fa : g.title_en)}</span><span class="badge badge-low">GUIDE</span></h4><p>${esc((g.keywords || []).slice(0, 5).join(" · "))}</p></div>`
    ).join("");
    $("kb-guides-grid").querySelectorAll("[data-guide-q]").forEach((el) => {
      el.addEventListener("click", () => sendPrompt(el.dataset.guideQ));
    });

    $("kb-errors-grid").innerHTML = (data.errors || []).map((e) =>
      `<div class="info-card"><h4><span>${esc(lang === "fa" ? e.title_fa : e.title_en)}</span><span class="badge badge-slate">${esc((e.distros || []).join(","))}</span></h4><p>${esc(lang === "fa" ? e.cause_fa : e.cause_en)}</p></div>`
    ).join("");
  }

  async function saveSettings(msgId) {
    try {
      const cur = await api("/api/settings");
      cur.model.enabled = $("cfg-llm-enabled").checked;
      cur.model.model_path = $("cfg-model-path").value.trim();
      cur.model.llama_server_path = $("cfg-server-path").value.trim();
      cur.model.threads = Number($("cfg-threads").value) || 2;
      cur.model.context_size = Number($("cfg-ctx").value) || 2048;
      cur.model.idle_timeout_sec = Number($("cfg-idle").value) || 120;
      cur.model.use_quantized_kv = $("cfg-qkv").checked;
      cur.security.profile = $("cfg-sec-profile").value;
      cur.security.allow_privilege_action = $("cfg-allow-priv").checked;
      cur.security.open_terminal_on_approve = $("cfg-open-term").checked;
      cur.security.require_phrase_high_risk = $("cfg-req-phrase").checked;
      openTerminalPref = $("cfg-open-term").checked;
      cur.security.command_timeout_sec = Number($("cfg-cmd-timeout").value) || 60;
      cur.security.allowed_roots = $("cfg-allowed-roots").value.split("\n").map((s) => s.trim()).filter(Boolean);
      cur.security.redact_secrets = $("cfg-redact").checked;
      await api("/api/settings", { method: "POST", body: JSON.stringify(cur) });
      $(msgId).textContent = "✓ Saved";
      toast(lang === "fa" ? "تنظیمات ذخیره شد" : "Settings saved");
      setTimeout(() => ($(msgId).textContent = ""), 2200);
      loadStatus();
    } catch (e) { toast(e.message, true); }
  }

  // Command Palette (Ctrl+K)
  function paletteActions() {
    return [
      { label: "New Chat / گفت‌وگوی جدید", hint: "chat", run: () => newChat() },
      { label: "Run Security Posture Audit (/audit)", hint: "security", run: () => sendPrompt("/audit") },
      { label: "View Security Posture Dashboard", hint: "view", run: () => switchView("security") },
      { label: "Top RAM Processes (/procs)", hint: "system", run: () => sendPrompt("/procs") },
      { label: "Scan Largest Files (/largest)", hint: "storage", run: () => sendPrompt("/largest") },
      { label: "Listening Ports (/ports)", hint: "network", run: () => sendPrompt("/ports") },
      { label: "Active Connections (/conn)", hint: "network", run: () => sendPrompt("/conn") },
      { label: "DNS Diagnostics (/dns)", hint: "network", run: () => sendPrompt("/dns") },
      { label: "Package Cache Size (/cache)", hint: "packages", run: () => sendPrompt("/cache") },
      { label: "Startup Boot Services (/startup)", hint: "services", run: () => sendPrompt("/startup") },
      { label: "Resources & Live Charts", hint: "view", run: () => switchView("system") },
      { label: "History & Audit Log", hint: "view", run: () => switchView("history") },
      { label: "Knowledge Base (31 Tools)", hint: "view", run: () => switchView("kb") },
      { label: "Export Diagnostic Report (Markdown)", hint: "export", run: () => downloadReport("md") },
      { label: "Export Diagnostic Report (JSON)", hint: "export", run: () => downloadReport("json") },
      { label: "Toggle Dark / Light Theme", hint: "ui", run: () => applyTheme(theme === "dark" ? "light" : "dark") },
      { label: "Switch Language (FA / EN)", hint: "ui", run: () => { lang = lang === "fa" ? "en" : "fa"; applyLang(); loadStatus(); } },
      { label: "Unload Local LLM from RAM", hint: "llm", run: () => api("/api/llm/unload", { method: "POST" }).then(() => { loadStatus(); toast("LLM unloaded (0 MB RAM)"); }) },
    ];
  }

  function renderPalette() {
    const q = $("palette-input").value.trim().toLowerCase();
    paletteFiltered = paletteActions().filter((a) => !q || a.label.toLowerCase().includes(q) || a.hint.includes(q));
    if (paletteIdx >= paletteFiltered.length) paletteIdx = 0;
    $("palette-list").innerHTML = paletteFiltered.map((a, i) =>
      `<button type="button" class="pal-item ${i === paletteIdx ? "selected" : ""}" data-pi="${i}"><span>${esc(a.label)}</span><span class="muted" dir="ltr">${esc(a.hint)}</span></button>`
    ).join("") || `<div class="muted" style="padding:12px">No matching commands</div>`;
    $("palette-list").querySelectorAll(".pal-item").forEach((btn) => {
      btn.addEventListener("click", () => {
        const act = paletteFiltered[Number(btn.dataset.pi)];
        closePalette();
        if (act) act.run();
      });
    });
  }

  function openPalette() {
    $("palette-modal").classList.remove("hidden");
    $("palette-input").value = "";
    paletteIdx = 0;
    renderPalette();
    $("palette-input").focus();
  }

  function closePalette() {
    $("palette-modal").classList.add("hidden");
  }

  // Event bindings
  document.querySelectorAll(".nav-btn").forEach((b) => b.addEventListener("click", () => switchView(b.dataset.view)));
  document.querySelectorAll(".starter-card, .slash-chip").forEach((b) => b.addEventListener("click", () => sendPrompt(b.dataset.prompt)));
  $("btn-new-chat").addEventListener("click", newChat);
  $("btn-open-palette").addEventListener("click", openPalette);
  $("btn-theme").addEventListener("click", () => applyTheme(theme === "dark" ? "light" : "dark"));
  $("btn-lang").addEventListener("click", () => { lang = lang === "fa" ? "en" : "fa"; applyLang(); loadStatus(); if (activeView === "security") loadSecurityAudit(); if (activeView === "kb") loadKB(); });
  $("btn-export-report").addEventListener("click", () => downloadReport("md"));
  $("btn-export-report-sec").addEventListener("click", () => downloadReport("md"));
  $("btn-export-json-sec").addEventListener("click", () => downloadReport("json"));
  $("btn-run-audit").addEventListener("click", () => { loadSecurityAudit(); toast(lang === "fa" ? "ممیزی امنیتی به‌روز شد" : "Security audit updated"); });
  $("btn-mobile-menu").addEventListener("click", () => { $("sidebar").classList.add("open"); $("side-backdrop").classList.remove("hidden"); });
  $("side-backdrop").addEventListener("click", closeSidebar);
  $("btn-send").addEventListener("click", () => sendPrompt());
  $("prompt-input").addEventListener("input", autoResizeComposer);
  $("prompt-input").addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); sendPrompt(); }
  });
  $("btn-refresh-procs").addEventListener("click", loadSystemAndProcs);
  $("btn-modal-cancel").addEventListener("click", () => $("approval-modal").classList.add("hidden"));
  $("btn-modal-confirm").addEventListener("click", () => {
    if (!modalPlan) return;
    runPlanInline(
      modalPlan.plan.plan_id,
      true,
      $("modal-phrase-input").value.trim(),
      modalPlan.targetCardsEl,
      $("modal-open-terminal").checked
    );
  });
  $("btn-verify-chain").addEventListener("click", async () => {
    const el = $("chain-status");
    el.classList.remove("hidden");
    try {
      const r = await api("/api/audit/verify");
      el.className = "banner banner-ok";
      el.textContent = `✓ Hash chain verified across ${r.verified_entries} tamper-evident entries.`;
    } catch (e) {
      el.className = "banner banner-err";
      el.textContent = `✗ Integrity check failed: ${e.message}`;
    }
  });
  $("history-search").addEventListener("input", loadHistory);
  $("kb-search").addEventListener("input", loadKB);
  $("kb-cats").querySelectorAll(".fpill").forEach((pill) => {
    pill.addEventListener("click", () => {
      kbCategory = pill.dataset.cat;
      $("kb-cats").querySelectorAll(".fpill").forEach((p) => p.classList.toggle("active", p === pill));
      loadKB();
    });
  });
  $("btn-warmup-llm").addEventListener("click", async () => {
    $("btn-warmup-llm").disabled = true;
    $("btn-warmup-llm").textContent = "Loading…";
    try {
      await api("/api/llm/warmup", { method: "POST" });
      toast("Local LLM loaded ✓");
    } catch (e) { toast(e.message, true); }
    finally {
      $("btn-warmup-llm").disabled = false;
      $("btn-warmup-llm").textContent = I18N[lang].btn_warmup;
      loadStatus();
    }
  });
  $("btn-unload-llm").addEventListener("click", async () => {
    await api("/api/llm/unload", { method: "POST" });
    toast("LLM unloaded (0 MB RAM)");
    loadStatus();
  });
  $("btn-reset-lock").addEventListener("click", async () => {
    await api("/api/security/reset-lock", { method: "POST" });
    toast("Session lock reset");
    loadStatus();
  });
  $("model-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("model-save-msg"); });
  $("sec-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("sec-save-msg"); });

  // Global keyboard shortcuts (Ctrl+K / Esc)
  $("palette-modal").addEventListener("click", (e) => { if (e.target === $("palette-modal")) closePalette(); });
  $("palette-input").addEventListener("input", () => { paletteIdx = 0; renderPalette(); });
  $("palette-input").addEventListener("keydown", (e) => {
    if (e.key === "ArrowDown") { e.preventDefault(); paletteIdx = (paletteIdx + 1) % Math.max(1, paletteFiltered.length); renderPalette(); }
    else if (e.key === "ArrowUp") { e.preventDefault(); paletteIdx = (paletteIdx - 1 + Math.max(1, paletteFiltered.length)) % Math.max(1, paletteFiltered.length); renderPalette(); }
    else if (e.key === "Enter" && paletteFiltered[paletteIdx]) { e.preventDefault(); const act = paletteFiltered[paletteIdx]; closePalette(); act.run(); }
    else if (e.key === "Escape") closePalette();
  });
  document.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      if ($("palette-modal").classList.contains("hidden")) openPalette(); else closePalette();
    } else if (e.key === "Escape") {
      closePalette();
      $("approval-modal").classList.add("hidden");
    }
  });

  // Boot
  applyTheme(theme);
  applyLang();
  loadStatus();
  loadSecurityAudit();
  loadConversations();
  setInterval(() => {
    loadStatus();
    if (activeView === "system") loadSystemAndProcs();
  }, 4000);
})();
