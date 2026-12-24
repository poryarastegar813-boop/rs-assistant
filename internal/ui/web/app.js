(() => {
  "use strict";

  const I18N = {
    fa: {
      brand_sub: "دستیار هوشمند آفلاین",
      new_chat: "گفت‌وگوی جدید",
      recent_chats: "گفت‌وگوها",
      workspace_lbl: "میز کار سیستم",
      nav_chat: "دستیار و ترمینال",
      nav_system: "منابع و پروسس‌ها",
      nav_history: "تاریخچه و ممیزی",
      nav_model: "مدل هوش مصنوعی",
      nav_security: "امنیت و سیاست‌ها",
      nav_kb: "پایگاه دانش (۲۵ ابزار)",
      opt_autorun: "اجرای خودکار Read-Only",
      welcome_title: "چطور می‌توانم کمکتان کنم؟",
      welcome_sub: "سوالات آزاد لینوکس را بپرسید یا درخواست‌های واقعی سیستم را به فارسی و انگلیسی اجرا کنید — ۱۰۰٪ آفلاین و امن.",
      st1_t: "پروسس‌های پرمصرف", st1_d: "ببین چه برنامه‌ای حافظه رم را مصرف می‌کند",
      st2_t: "پرسش هوشمند آفلاین", st2_d: "تفاوت pacman و yay با مدل محلی Qwen3.5",
      st3_t: "پورت‌های باز شبکه", st3_d: "نمایش سوکت‌های در حال گوش‌دادن (ss -tuln)",
      st4_t: "نصب ایمن با تأیید", st4_d: "برنامه‌ریزی دقیق، SHA-256 PlanHash و تأیید صریح",
      prompt_ph: "هر سوالی دارید بپرسید یا دستوری به فارسی/انگلیسی بنویسید...",
      composer_hint: "Enter برای ارسال · Shift+Enter خط جدید · هیچ تغییری بدون تأیید شما اجرا نمی‌شود",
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
      sec_shield_title: "سپر امنیتی و تشخیص ناهنجاری",
      btn_reset_lock: "بازگشایی قفل جلسه",
      sec_policy_title: "سیاست‌های امنیتی (قوانین سخت غیرقابل دور زدن)",
      kb_title: "پایگاه دانش آفلاین و کاتالوگ ابزارها",
      kb_ph: "جستجو در ابزارها و خطاها...",
      kb_actions: "عملیات ثبت‌شده و اعتبارسنجی‌شده (Allowlist)",
      kb_errors: "امضاهای خطای شناخته‌شده لینوکس",
      modal_title: "تأیید امنیتی پیش از اجرا",
      btn_cancel: "انصراف", btn_confirm: "تأیید و اجرا", btn_save: "ذخیره تنظیمات",
      btn_approve: "بازبینی و تأیید", btn_run: "اجرای امن", btn_rollback: "بازگردانی (Rollback)",
      toggle_lbl: "EN / LTR",
      col_time: "زمان", col_cat: "دسته", col_action: "عملیات", col_risk: "خطر", col_status: "وضعیت", col_summary: "خلاصه",
    },
    en: {
      brand_sub: "Offline Intelligent Assistant",
      new_chat: "New Chat",
      recent_chats: "Conversations",
      workspace_lbl: "System Workspace",
      nav_chat: "Assistant & Terminal",
      nav_system: "Resources & Processes",
      nav_history: "History & Audit",
      nav_model: "Local AI Model",
      nav_security: "Security & Policies",
      nav_kb: "Knowledge Base (25 Tools)",
      opt_autorun: "Auto-run Read-Only",
      welcome_title: "How can I help you?",
      welcome_sub: "Ask open-ended Linux questions or run real, verified OS actions in Persian or English — 100% offline & secure.",
      st1_t: "Top Processes", st1_d: "See what is consuming your system RAM right now",
      st2_t: "Offline AI Answer", st2_d: "Explain pacman vs yay with local Qwen3.5",
      st3_t: "Listening Ports", st3_d: "Inspect open TCP/UDP sockets (ss -tuln)",
      st4_t: "Safe Install Plan", st4_d: "Exact argv, SHA-256 PlanHash & explicit approval",
      prompt_ph: "Ask anything or type a Linux request in Persian or English...",
      composer_hint: "Enter to send · Shift+Enter newline · Nothing mutates without explicit approval",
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
      sec_shield_title: "Security Shield & Anomaly Detection",
      btn_reset_lock: "Reset Session Lock",
      sec_policy_title: "Security Policies (Hard blocks cannot be overridden)",
      kb_title: "Offline Knowledge Base & Tool Catalog",
      kb_ph: "Search tools and errors...",
      kb_actions: "Registered Typed Actions (Allowlist)",
      kb_errors: "Curated Linux Error Signatures",
      modal_title: "Security Confirmation Required",
      btn_cancel: "Cancel", btn_confirm: "Confirm & Execute", btn_save: "Save Settings",
      btn_approve: "Review & Approve", btn_run: "Execute Safely", btn_rollback: "Rollback Snapshot",
      toggle_lbl: "FA / RTL",
      col_time: "Time", col_cat: "Category", col_action: "Action", col_risk: "Risk", col_status: "Status", col_summary: "Summary",
    }
  };

  let lang = "fa";
  let currentConvID = "";
  let modalPlan = null;
  let streamAbort = null;

  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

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

  // XSS-safe Markdown renderer (escapes ALL HTML first, then formats fenced code, inline code, bold, bullets).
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
      text = text.split(/\n{2,}/).map((blk) => {
        if (blk.trim().startsWith("<ul>")) return blk;
        return `<p>${blk.replace(/\n/g, "<br>")}</p>`;
      }).join("");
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
        const pre = btn.closest(".code-block")?.querySelector("pre");
        if (pre) {
          navigator.clipboard?.writeText(pre.textContent).catch(() => {});
          btn.textContent = "Copied!";
          setTimeout(() => (btn.textContent = "Copy"), 1500);
        }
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
  }

  function switchView(view) {
    document.querySelectorAll(".nav-btn").forEach((b) => b.classList.toggle("active", b.dataset.view === view));
    document.querySelectorAll(".view").forEach((v) => v.classList.toggle("active", v.id === `view-${view}`));
    $("header-title").textContent = I18N[lang][`nav_${view}`] || view;
    if (view === "system") loadSystemAndProcs();
    if (view === "history") loadHistory();
    if (view === "model" || view === "security") loadStatusAndSettings();
    if (view === "kb") loadKB();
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
    if (plan.ambiguous) {
      return; // Ambiguity explanation is already rendered clearly in assistant text!
    }
    const cmd = (plan.steps || []).map((s) => s.display_cmd).join("\n");
    const div = document.createElement("div");
    div.className = "plan-card";
    div.innerHTML = `
      <div class="plan-head">
        <strong>${esc(lang === "fa" ? (plan.goal_fa || plan.goal_en) : plan.goal_en)}</strong>
        <span class="badge badge-${esc(plan.risk_level || "slate")}">${esc((plan.risk_level || "").replace("_", " "))}</span>
      </div>
      ${cmd ? `<div class="cmd-box">${esc(cmd)}</div>` : ""}
      <div class="plan-meta">
        <span>${plan.requires_privilege ? "🔒 root/sudo" : "👤 user"}</span>
        <span dir="ltr">hash: ${esc((plan.plan_hash || "").slice(0, 14))}…</span>
        ${plan.affected_paths?.length ? `<span dir="ltr">${esc(plan.affected_paths.join(", "))}</span>` : ""}
      </div>
      ${(plan.notes || []).map((n) => `<div class="muted" style="color:#fcd34d">${esc(n)}</div>`).join("")}
      <div class="plan-btns"></div>
    `;
    const btnRow = div.querySelector(".plan-btns");
    if (plan.requires_approval) {
      const b = document.createElement("button");
      b.className = "btn btn-sm btn-danger";
      b.textContent = I18N[lang].btn_approve;
      b.addEventListener("click", () => openModal(plan, container));
      btnRow.appendChild(b);
    } else if (!container.dataset.hasResult) {
      const b = document.createElement("button");
      b.className = "btn btn-sm btn-emerald";
      b.textContent = I18N[lang].btn_run;
      b.addEventListener("click", () => runPlanInline(plan.plan_id, false, "", container));
      btnRow.appendChild(b);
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
    div.innerHTML = `
      <div class="plan-head">
        <span class="badge ${res.success ? "badge-read_only" : "badge-critical"}">exit ${res.exit_code}</span>
        <span class="muted" dir="ltr">${res.duration_ms} ms${res.redacted_count ? ` · ${res.redacted_count} redacted` : ""}</span>
      </div>
      <pre class="result-pre">${esc(body.trim() || "(no output)")}</pre>
      <div class="plan-btns"></div>
    `;
    if (res.snapshot_id) {
      const rb = document.createElement("button");
      rb.className = "btn btn-sm btn-ghost";
      rb.textContent = I18N[lang].btn_rollback;
      rb.addEventListener("click", async () => {
        const out = await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: res.snapshot_id }) });
        rb.textContent = "✓ Restored";
        rb.disabled = true;
        div.querySelector("pre").textContent += `\n\n[rollback] ${out.message}`;
      });
      div.querySelector(".plan-btns").appendChild(rb);
    }
    container.appendChild(div);
  }

  function renderTrace(stages, intent, totalMS, container) {
    if (!stages?.length) return;
    const isLLM = intent?.engine === "llm";
    const pill = document.createElement("button");
    pill.type = "button";
    pill.className = "trace-toggle";
    pill.setAttribute("dir", "ltr");
    pill.textContent = `${isLLM ? "✦ Local AI" : "⚡ Fast-Path"} · ${totalMS ?? 0} ms · ▸`;
    const list = document.createElement("div");
    list.className = "trace-list hidden";
    list.setAttribute("dir", "ltr");
    list.innerHTML = stages.map((s) =>
      `<div class="trace-item"><span class="trace-dot t-${esc(s.status)}"></span><strong>${esc(s.stage)}</strong><span class="muted">(${s.time_ms}ms)</span><span class="muted" style="flex:1;word-break:break-word">${esc(s.detail)}</span></div>`
    ).join("");
    pill.addEventListener("click", () => {
      list.classList.toggle("hidden");
      pill.textContent = `${isLLM ? "✦ Local AI" : "⚡ Fast-Path"} · ${totalMS ?? 0} ms · ${list.classList.contains("hidden") ? "▸" : "▾"}`;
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
    el.innerHTML = `<div class="asst-row"><div class="asst-avatar">RS</div><div class="asst-body"><div class="asst-text" dir="auto"><span class="cursor"></span></div><div class="asst-cards"></div></div></div>`;
    $("messages").appendChild(el);
    scrollChat();
    return {
      root: el,
      textEl: el.querySelector(".asst-text"),
      cardsEl: el.querySelector(".asst-cards"),
    };
  }

  function openModal(plan, targetCardsEl) {
    modalPlan = { plan, targetCardsEl };
    $("modal-risk").textContent = (plan.risk_level || "medium").toUpperCase();
    $("modal-risk").className = `badge badge-${plan.risk_level || "medium"}`;
    const cmd = (plan.steps || []).map((s) => s.display_cmd).join("\n");
    $("modal-body").innerHTML = `
      <div><strong>${esc(lang === "fa" ? plan.goal_fa : plan.goal_en)}</strong></div>
      <div class="muted">${esc(lang === "fa" ? plan.changes_fa : plan.changes_en)}</div>
      <div class="cmd-box">${esc(cmd)}</div>
      <div class="muted" dir="ltr" style="text-align:start"><strong>SHA-256 PlanHash:</strong> <code>${esc((plan.plan_hash || "").slice(0, 24))}…</code></div>
      <div class="muted"><strong>Privilege:</strong> ${plan.requires_privilege ? "Root/sudo" : "Unprivileged"} · <strong>Paths:</strong> ${esc((plan.affected_paths || []).join(", ") || "—")}</div>
    `;
    $("modal-phrase-input").value = "";
    $("modal-phrase-wrap").classList.toggle("hidden", !plan.requires_phrase);
    $("approval-modal").classList.remove("hidden");
  }

  async function runPlanInline(planID, approved, phrase, cardsEl) {
    try {
      const res = await api("/api/execute", {
        method: "POST",
        body: JSON.stringify({ plan_id: planID, approved, phrase }),
      });
      renderResultCard(res, cardsEl);
      $("approval-modal").classList.add("hidden");
      scrollChat();
      loadStatus();
    } catch (e) {
      const errCard = document.createElement("div");
      errCard.className = "plan-card blocked";
      errCard.textContent = `Execution error: ${e.message}`;
      cardsEl.appendChild(errCard);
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
            renderTrace(d.stages, d.intent, d.total_ms, asst.cardsEl);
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
        asst.textEl.innerHTML = `<span style="color:#fca5a5">${esc(e.message)}</span>`;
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
          if (meta.stages) renderTrace(meta.stages, meta.intent, meta.total_ms, asst.cardsEl);
        } catch (_) {}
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

      // LLM status panel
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
    } catch (e) {
      console.error("status", e);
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
    $("cfg-cmd-timeout").value = cfg.security?.command_timeout_sec || 30;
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
        await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: btn.dataset.snap }) });
        loadHistory();
      });
    });
  }

  async function loadKB() {
    const q = $("kb-search").value.trim();
    const data = await api(`/api/kb?q=${encodeURIComponent(q)}`);
    $("kb-actions-grid").innerHTML = (data.actions || []).map((a) =>
      `<div class="info-card"><h4><span dir="ltr">${esc(a.id)}</span><span class="badge badge-${esc(a.risk)}">${esc(a.risk)}</span></h4><p><strong>${esc(lang === "fa" ? a.title_fa : a.title_en)}</strong></p><p>${esc(lang === "fa" ? a.description_fa : a.description_en)}</p></div>`
    ).join("");
    $("kb-errors-grid").innerHTML = (data.errors || []).map((e) =>
      `<div class="info-card"><h4><span>${esc(lang === "fa" ? e.title_fa : e.title_en)}</span><span class="badge badge-slate">${esc((e.distros || []).join(","))}</span></h4><p>${esc(lang === "fa" ? e.cause_fa : e.cause_en)}</p></div>`
    ).join("");
  }

  async function saveSettings(msgId) {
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
    cur.security.command_timeout_sec = Number($("cfg-cmd-timeout").value) || 30;
    cur.security.allowed_roots = $("cfg-allowed-roots").value.split("\n").map((s) => s.trim()).filter(Boolean);
    cur.security.redact_secrets = $("cfg-redact").checked;
    await api("/api/settings", { method: "POST", body: JSON.stringify(cur) });
    $(msgId).textContent = "✓ Saved";
    setTimeout(() => ($(msgId).textContent = ""), 2200);
    loadStatus();
  }

  // Event bindings
  document.querySelectorAll(".nav-btn").forEach((b) => b.addEventListener("click", () => switchView(b.dataset.view)));
  document.querySelectorAll(".starter-card").forEach((b) => b.addEventListener("click", () => sendPrompt(b.dataset.prompt)));
  $("btn-new-chat").addEventListener("click", newChat);
  $("btn-lang").addEventListener("click", () => { lang = lang === "fa" ? "en" : "fa"; applyLang(); loadStatus(); });
  $("btn-send").addEventListener("click", () => sendPrompt());
  $("prompt-input").addEventListener("input", autoResizeComposer);
  $("prompt-input").addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendPrompt();
    }
  });
  $("btn-refresh-procs").addEventListener("click", loadSystemAndProcs);
  $("btn-modal-cancel").addEventListener("click", () => $("approval-modal").classList.add("hidden"));
  $("btn-modal-confirm").addEventListener("click", () => {
    if (!modalPlan) return;
    runPlanInline(modalPlan.plan.plan_id, true, $("modal-phrase-input").value.trim(), modalPlan.targetCardsEl);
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
  $("btn-warmup-llm").addEventListener("click", async () => {
    $("btn-warmup-llm").disabled = true;
    $("btn-warmup-llm").textContent = "Loading…";
    try {
      await api("/api/llm/warmup", { method: "POST" });
    } catch (e) {
      alert(e.message);
    } finally {
      $("btn-warmup-llm").disabled = false;
      $("btn-warmup-llm").textContent = I18N[lang].btn_warmup;
      loadStatus();
    }
  });
  $("btn-unload-llm").addEventListener("click", async () => {
    await api("/api/llm/unload", { method: "POST" });
    loadStatus();
  });
  $("btn-reset-lock").addEventListener("click", async () => {
    await api("/api/security/reset-lock", { method: "POST" });
    loadStatus();
  });
  $("model-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("model-save-msg"); });
  $("sec-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("sec-save-msg"); });

  applyLang();
  loadStatus();
  loadConversations();
  setInterval(loadStatus, 10000);
})();
