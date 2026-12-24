(() => {
  "use strict";

  const I18N = {
    fa: {
      brand_sub: "دستیار هوشمند آفلاین لینوکس",
      nav_chat: "گفت‌وگو و برنامه‌ریزی",
      nav_history: "تاریخچه و ممیزی",
      nav_system: "منابع سخت‌افزاری",
      nav_model: "مدل هوش مصنوعی",
      nav_security: "تنظیمات امنیتی",
      nav_kb: "پایگاه دانش و قابلیت‌ها",
      chat_subtitle: "درخواست‌های فارسی یا انگلیسی بدون اجرای مستقیم Shell تحلیل و اعتبارسنجی می‌شوند.",
      rs_ram: "رم هسته RS",
      llm_ram: "رم مدل",
      telemetry_lbl: "تله‌متری",
      btn_analyze: "تحلیل امن",
      opt_autorun: "اجرای خودکار عملیات فقط‌خواندنی (Read-Only)",
      pipeline_title: "مراحل تحلیل هوشمند ترکیبی",
      plan_title: "برنامه عملیاتی ساختاریافته",
      output_title: "خروجی اجرا",
      btn_rollback: "بازگردانی (Rollback)",
      btn_approve: "بازبینی و تأیید امنیتی",
      btn_run_ro: "اجرای امن",
      btn_verify_chain: "راستی‌آزمایی زنجیره",
      history_title: "تاریخچه و لاگ ممیزی مقاوم در برابر دستکاری (SHA-256)",
      snapshots_title: "نسخه‌های پشتیبان بازیابی (Snapshots)",
      os_env_title: "محیط سیستم‌عامل و آداپتور",
      disks_title: "حافظه‌های متصل (Mounts)",
      model_status_title: "وضعیت موتور هوش مصنوعی محلی (llama.cpp)",
      model_cfg_title: "تنظیمات مدل و منابع",
      btn_unload: "تخلیه مدل از RAM",
      sec_shield_title: "وضعیت سپر امنیتی و تشخیص ناهنجاری",
      sec_policy_title: "سیاست‌های امنیتی (قوانین سخت قابل دور زدن نیستند)",
      btn_reset_lock: "بازگشایی قفل جلسه",
      kb_title: "پایگاه دانش آفلاین و مدیریت قابلیت‌ها",
      kb_actions: "عملیات ثبت‌شده و اعتبارسنجی‌شده (Allowlist)",
      kb_errors: "امضاهای خطای شناخته‌شده لینوکس",
      modal_title: "تأیید امنیتی پیش از اجرا",
      btn_cancel: "انصراف",
      btn_confirm: "تأیید و اجرا",
      btn_save: "ذخیره تنظیمات",
      toggle_lbl: "English / LTR",
      empty_pipeline: "یک درخواست ارسال کنید تا مراحل تحلیل نمایش داده شوند.",
      empty_plan: "هنوز برنامه عملیاتی ایجاد نشده است.",
      prompt_ph: "درخواست خود را به فارسی یا انگلیسی بنویسید... (مثال: فضای دیسک را بررسی کن)",
      history_ph: "جستجو در تاریخچه...",
      kb_ph: "جستجو در خطاها و عملیات...",
    },
    en: {
      brand_sub: "Offline Intelligent Linux Assistant",
      nav_chat: "Chat & Planning",
      nav_history: "History & Audit",
      nav_system: "Hardware Resources",
      nav_model: "Local AI Model",
      nav_security: "Security Settings",
      nav_kb: "Knowledge Base & Capabilities",
      chat_subtitle: "Persian and English requests are validated strictly with zero direct shell execution.",
      rs_ram: "RS Core RSS",
      llm_ram: "Model RSS",
      telemetry_lbl: "Telemetry",
      btn_analyze: "Analyze Safely",
      opt_autorun: "Auto-run Read-Only inspections",
      pipeline_title: "Hybrid Analysis Pipeline",
      plan_title: "Structured Action Plan",
      output_title: "Execution Output",
      btn_rollback: "Rollback Snapshot",
      btn_approve: "Review & Approve",
      btn_run_ro: "Execute Read-Only",
      btn_verify_chain: "Verify Hash Chain",
      history_title: "Tamper-Evident Audit Log (SHA-256 Chain)",
      snapshots_title: "Rollback Snapshots",
      os_env_title: "OS Environment & Active Adapter",
      disks_title: "Mounted Storage Volumes",
      model_status_title: "Local Inference Engine (llama.cpp)",
      model_cfg_title: "Model & Resource Settings",
      btn_unload: "Unload Model from RAM",
      sec_shield_title: "Security Shield & Anomaly Detection",
      sec_policy_title: "Security Policies (Hard blocks cannot be overridden)",
      btn_reset_lock: "Reset Session Lock",
      kb_title: "Offline Knowledge Base & Capabilities",
      kb_actions: "Registered Typed Actions (Allowlist)",
      kb_errors: "Curated Linux Error Signatures",
      modal_title: "Security Confirmation Required",
      btn_cancel: "Cancel",
      btn_confirm: "Confirm & Execute",
      btn_save: "Save Settings",
      toggle_lbl: "فارسی / RTL",
      empty_pipeline: "Submit a request to inspect security, fast-path, LLM, and policy stages.",
      empty_plan: "No action plan generated yet.",
      prompt_ph: "Describe your request in Persian or English... (e.g. Check disk space)",
      history_ph: "Search audit history...",
      kb_ph: "Search errors and actions...",
    }
  };

  let lang = "fa";
  let currentPlan = null;
  let lastSnapshotID = "";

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
    if (currentPlan) renderPlan(currentPlan);
  }

  function switchView(view) {
    document.querySelectorAll(".nav-item").forEach((b) => b.classList.toggle("active", b.dataset.view === view));
    document.querySelectorAll(".view").forEach((v) => v.classList.toggle("active", v.id === `view-${view}`));
    const navKey = `nav_${view}`;
    $("page-title").textContent = I18N[lang][navKey] || view;
    if (view === "history") loadHistory();
    if (view === "system" || view === "model" || view === "security") loadStatusAndSettings();
    if (view === "kb") loadKB();
  }

  async function loadStatus() {
    try {
      const st = await api("/api/status");
      const sys = st.system || {};
      const hw = sys.hardware || {};
      const llm = st.llm || {};

      $("pill-distro").textContent = sys.distro_id || "linux";
      $("top-adapter").textContent = `Adapter: ${sys.profile?.id || "—"} (${sys.package_manager || "?"})`;
      $("top-profile").textContent = `Profile: ${st.profile || "balanced"}`;
      $("side-rs-rss").textContent = `${hw.rs_process_rss_mb ?? 0} MB`;
      $("side-llm-rss").textContent = llm.running ? `${llm.rss_mb} MB` : "0 MB (idle)";

      // System view
      const metrics = [
        { label: lang === "fa" ? "پردازنده" : "CPU Cores", val: `${hw.cpu_cores || 0}`, sub: hw.cpu_model || "" },
        { label: lang === "fa" ? "حافظه رم" : "RAM Usage", val: `${(hw.mem_used_pct || 0).toFixed(1)}%`, sub: `${hw.mem_used_mb || 0} / ${hw.mem_total_mb || 0} MB` },
        { label: lang === "fa" ? "بار سیستم" : "Load Avg", val: `${(hw.load_avg_1 || 0).toFixed(2)}`, sub: `${(hw.load_avg_5 || 0).toFixed(2)} / ${(hw.load_avg_15 || 0).toFixed(2)}` },
        { label: lang === "fa" ? "رم RS / مدل" : "RS / LLM RSS", val: `${hw.rs_process_rss_mb || 0} / ${llm.running ? llm.rss_mb : 0} MB`, sub: llm.running ? llm.model_name : "LLM unloaded" },
      ];
      $("hw-metrics").innerHTML = metrics.map((m) =>
        `<div class="metric-card"><div class="metric-label">${esc(m.label)}</div><div class="metric-value">${esc(m.val)}</div><div class="metric-sub">${esc(m.sub)}</div></div>`
      ).join("");

      const osPairs = [
        ["OS", sys.pretty_name], ["Kernel", sys.kernel_version], ["Arch", sys.architecture],
        ["Package Manager", sys.package_manager], ["Init", sys.init_system],
        ["Display / DE", `${sys.display_server || "tty"} / ${sys.desktop_env || "none"}`],
        ["User", `${sys.username} (root=${sys.is_root}, sudo=${sys.can_sudo})`],
        ["Loaded Adapters", (sys.loaded_profiles || []).join(", ")],
        ["Active Services", (sys.active_services || []).join(", ") || "none"],
      ];
      $("os-details").innerHTML = osPairs.map(([k, v]) =>
        `<div class="kv-item"><div class="k">${esc(k)}</div><div class="v">${esc(v)}</div></div>`
      ).join("");

      $("disks-list").innerHTML = (hw.disks || []).map((d) => {
        const tot = (d.total_bytes / 1073741824).toFixed(1);
        const free = (d.free_bytes / 1073741824).toFixed(1);
        return `<div class="info-card">
          <h4><span>${esc(d.mount_point)}</span><span class="badge badge-slate">${esc(d.fs_type)}</span></h4>
          <p>${free} GB free / ${tot} GB total (${d.used_pct.toFixed(1)}% used) — ${esc(d.device)}</p>
          <div class="progress"><div style="width:${Math.min(100, d.used_pct).toFixed(1)}%"></div></div>
        </div>`;
      }).join("") || `<div class="empty-state">No mounted volumes found</div>`;

      // LLM status
      const llmPairs = [
        ["Available", llm.available ? "Yes" : "No (Fast-path active)"],
        ["Running", llm.running ? `Yes (PID ${llm.pid})` : "No (0 MB idle)"],
        ["Model", `${llm.model_name || "—"} (${llm.model_size_mb || 0} MB)`],
        ["RAM (RSS)", `${llm.rss_mb || 0} MB`],
        ["Idle Timeout", `${llm.idle_timeout_sec || 0}s`],
        ["SHA-256 Verified", llm.sha256_verified ? "Verified" : "Not pinned"],
        ["Last Error", llm.last_error || "None"],
      ];
      $("llm-status-grid").innerHTML = llmPairs.map(([k, v]) =>
        `<div class="kv-item"><div class="k">${esc(k)}</div><div class="v">${esc(v)}</div></div>`
      ).join("");

      // Security anomaly stats
      const sec = st.security || {};
      const secPairs = [
        ["Offline Only", st.offline_only ? "Enforced" : "No"],
        ["Telemetry", "OFF (Hard-coded)"],
        ["Injection Attempts", String(sec.injection_attempts || 0)],
        ["Hard Blocks Triggered", String(sec.hard_blocks || 0)],
        ["Replay Attempts Blocked", String(sec.replay_attempts || 0)],
        ["Session Locked", sec.session_locked ? `YES (${sec.lock_reason})` : "No"],
      ];
      $("sec-stats-grid").innerHTML = secPairs.map(([k, v]) =>
        `<div class="kv-item"><div class="k">${esc(k)}</div><div class="v">${esc(v)}</div></div>`
      ).join("");
    } catch (e) {
      console.error("status error", e);
    }
  }

  async function loadStatusAndSettings() {
    await loadStatus();
    try {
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
    } catch (e) {
      console.error("settings load error", e);
    }
  }

  function renderStages(stages, intent) {
    $("engine-badge").textContent = intent?.engine || "—";
    $("stages-list").innerHTML = (stages || []).map((s) =>
      `<div class="stage-item">
        <span class="stage-dot dot-${esc(s.status)}"></span>
        <div class="stage-body">
          <div class="stage-head"><span>${esc(s.stage)}</span><span class="muted" dir="ltr">${s.time_ms} ms</span></div>
          <div class="stage-detail" dir="ltr">${esc(s.detail)}</div>
        </div>
      </div>`
    ).join("");
  }

  function renderPlan(plan) {
    currentPlan = plan;
    const badge = $("risk-badge");
    badge.textContent = (plan.risk_level || "unknown").replace("_", " ");
    badge.className = `badge badge-${plan.risk_level || "slate"}`;

    if (plan.hard_blocked) {
      const reason = lang === "fa" ? (plan.block_reason_fa || plan.block_reason_en) : plan.block_reason_en;
      $("plan-container").innerHTML = `<div class="alert alert-crimson"><strong>⛔ ${lang === "fa" ? "مسدودسازی غیرقابل دور زدن" : "HARD BLOCKED"}</strong><p style="margin:6px 0 0">${esc(reason)}</p></div>`;
      return;
    }
    if (plan.ambiguous) {
      const reason = lang === "fa" ? (plan.ambiguity_fa || plan.ambiguity_en) : plan.ambiguity_en;
      $("plan-container").innerHTML = `<div class="alert alert-amber"><strong>? ${lang === "fa" ? "نیاز به شفاف‌سازی" : "Clarification Needed"}</strong><p style="margin:6px 0 0">${esc(reason)}</p></div>`;
      return;
    }

    const goal = lang === "fa" ? (plan.goal_fa || plan.goal_en) : plan.goal_en;
    const changes = lang === "fa" ? (plan.changes_fa || plan.changes_en) : plan.changes_en;
    const cons = lang === "fa" ? (plan.consequences_fa || plan.consequences_en) : plan.consequences_en;
    const rb = lang === "fa" ? (plan.rollback_fa || plan.rollback_en) : plan.rollback_en;
    const cmd = (plan.steps || []).map((s) => s.display_cmd).join("\n");
    const paths = (plan.affected_paths || []).join(", ") || "—";
    const notesHtml = (plan.notes || []).map((n) => `<div class="alert alert-amber" style="font-size:12px">${esc(n)}</div>`).join("");

    let actionBtn = "";
    if (plan.requires_approval) {
      actionBtn = `<button class="btn btn-danger" id="btn-open-modal">${I18N[lang].btn_approve}</button>`;
    } else {
      actionBtn = `<button class="btn btn-emerald" id="btn-run-readonly">${I18N[lang].btn_run_ro}</button>`;
    }

    $("plan-container").innerHTML = `
      <div class="plan-kv"><span>${lang === "fa" ? "هدف" : "Goal"}</span><strong>${esc(goal)}</strong></div>
      <div class="plan-kv"><span>${lang === "fa" ? "تغییرات" : "Changes"}</span><div>${esc(changes)}</div></div>
      <div class="plan-kv"><span>${lang === "fa" ? "پیامدها" : "Consequences"}</span><div>${esc(cons)}</div></div>
      <div class="plan-kv"><span>${lang === "fa" ? "مسیرها" : "Paths"}</span><div dir="ltr" style="text-align:start">${esc(paths)}</div></div>
      <div class="plan-kv"><span>${lang === "fa" ? "دسترسی" : "Privilege"}</span><div>${plan.requires_privilege ? "Root / sudo required" : "Standard user"}</div></div>
      <div class="plan-kv"><span>${lang === "fa" ? "بازگردانی" : "Rollback"}</span><div>${esc(rb)}</div></div>
      ${cmd ? `<div class="cmd-box">${esc(cmd)}</div>` : ""}
      ${notesHtml}
      <div class="plan-actions">${actionBtn}</div>
    `;

    const om = $("btn-open-modal");
    if (om) om.addEventListener("click", () => openApprovalModal(plan));
    const ro = $("btn-run-readonly");
    if (ro) ro.addEventListener("click", () => executePlan(plan.plan_id, false, ""));
  }

  function renderResult(res) {
    const meta = `exit=${res.exit_code} · ${res.duration_ms}ms · redacted=${res.redacted_count || 0}`;
    $("exec-meta").textContent = meta;
    let out = "";
    if (res.stdout) out += res.stdout;
    if (res.stderr) out += `\n[stderr]\n${res.stderr}`;
    if (res.error && !res.stderr.includes(res.error)) out += `\n[error]\n${res.error}`;
    $("console-output").textContent = out.trim() || "(no output)";
    if (res.snapshot_id) {
      lastSnapshotID = res.snapshot_id;
      $("btn-rollback-last").classList.remove("hidden");
    } else {
      $("btn-rollback-last").classList.add("hidden");
    }
  }

  function openApprovalModal(plan) {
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

  async function executePlan(planID, approved, phrase) {
    try {
      $("console-output").textContent = "Executing safely...";
      const res = await api("/api/execute", {
        method: "POST",
        body: JSON.stringify({ plan_id: planID, approved, phrase }),
      });
      renderResult(res);
      $("approval-modal").classList.add("hidden");
      loadStatus();
    } catch (e) {
      $("console-output").textContent = `Execution error: ${e.message}`;
    }
  }

  async function analyze() {
    const text = $("prompt-input").value.trim();
    if (!text) return;
    $("btn-analyze").disabled = true;
    try {
      const data = await api("/api/analyze", {
        method: "POST",
        body: JSON.stringify({ text, auto_run: $("chk-autorun").checked }),
      });
      $("last-latency").textContent = `${data.total_ms} ms`;
      renderStages(data.stages, data.intent);
      renderPlan(data.plan);
      if (data.auto_result) {
        renderResult(data.auto_result);
      } else if (data.plan?.requires_approval) {
        $("console-output").textContent = lang === "fa"
          ? "منتظر تأیید صریح کاربر... هیچ تغییری روی سیستم اعمال نشده است."
          : "Awaiting explicit user approval. No system changes have been made.";
      } else if (data.plan?.hard_blocked) {
        $("console-output").textContent = `BLOCKED: ${data.plan.block_reason_en}`;
      }
      loadStatus();
    } catch (e) {
      $("console-output").textContent = `Error: ${e.message}`;
    } finally {
      $("btn-analyze").disabled = false;
    }
  }

  async function loadHistory() {
    const q = $("history-search").value.trim();
    const data = await api(`/api/history?q=${encodeURIComponent(q)}`);
    $("history-tbody").innerHTML = (data.events || []).map((e) =>
      `<tr>
        <td>${e.id}</td>
        <td dir="ltr">${esc((e.timestamp || "").slice(11, 19))}</td>
        <td>${esc(e.category)}</td>
        <td dir="ltr">${esc(e.action_id || "—")}</td>
        <td><span class="badge badge-${esc(e.risk_level || "slate")}">${esc(e.risk_level || "—")}</span></td>
        <td>${esc(e.status)}</td>
        <td>${esc(e.summary)}</td>
      </tr>`
    ).join("") || `<tr><td colspan="7" class="empty-state">No audit records yet</td></tr>`;

    const sn = await api("/api/snapshots");
    $("snapshots-list").innerHTML = (sn.snapshots || []).map((s) =>
      `<div class="info-card">
        <h4><span>${esc(s.id)}</span><span class="badge badge-slate">${s.restored ? "Restored" : "Available"}</span></h4>
        <p dir="ltr">${esc(s.original_path)} (sha256: ${esc((s.sha256 || "").slice(0, 16))}…)</p>
        ${s.restored ? "" : `<button class="btn btn-sm btn-outline" data-snap="${esc(s.id)}">${I18N[lang].btn_rollback}</button>`}
      </div>`
    ).join("") || `<div class="empty-state">No rollback snapshots recorded yet.</div>`;
    $("snapshots-list").querySelectorAll("[data-snap]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const msg = await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: btn.dataset.snap }) });
        alert(msg.message);
        loadHistory();
      });
    });
  }

  async function loadKB() {
    const q = $("kb-search").value.trim();
    const data = await api(`/api/kb?q=${encodeURIComponent(q)}`);
    $("kb-actions-grid").innerHTML = (data.actions || []).map((a) =>
      `<div class="info-card">
        <h4><span dir="ltr">${esc(a.id)}</span><span class="badge badge-${esc(a.risk)}">${esc(a.risk)}</span></h4>
        <p><strong>${esc(lang === "fa" ? a.title_fa : a.title_en)}</strong></p>
        <p>${esc(lang === "fa" ? a.description_fa : a.description_en)}</p>
      </div>`
    ).join("");
    $("kb-errors-grid").innerHTML = (data.errors || []).map((e) =>
      `<div class="info-card">
        <h4><span>${esc(lang === "fa" ? e.title_fa : e.title_en)}</span><span class="badge badge-slate">${esc((e.distros || []).join(","))}</span></h4>
        <p>${esc(lang === "fa" ? e.cause_fa : e.cause_en)}</p>
      </div>`
    ).join("");
  }

  // Event bindings
  document.querySelectorAll(".nav-item").forEach((b) => b.addEventListener("click", () => switchView(b.dataset.view)));
  document.querySelectorAll(".quick-btn").forEach((b) => b.addEventListener("click", () => {
    $("prompt-input").value = b.dataset.prompt;
    analyze();
  }));
  $("btn-lang").addEventListener("click", () => { lang = lang === "fa" ? "en" : "fa"; applyLang(); loadStatus(); });
  $("btn-analyze").addEventListener("click", analyze);
  $("prompt-input").addEventListener("keydown", (e) => { if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) analyze(); });

  $("btn-modal-cancel").addEventListener("click", () => $("approval-modal").classList.add("hidden"));
  $("btn-modal-confirm").addEventListener("click", () => {
    if (!currentPlan) return;
    executePlan(currentPlan.plan_id, true, $("modal-phrase-input").value.trim());
  });

  $("btn-rollback-last").addEventListener("click", async () => {
    if (!lastSnapshotID) return;
    const res = await api("/api/rollback", { method: "POST", body: JSON.stringify({ id: lastSnapshotID }) });
    $("console-output").textContent = res.message;
    $("btn-rollback-last").classList.add("hidden");
  });

  $("btn-verify-chain").addEventListener("click", async () => {
    const el = $("chain-status");
    el.classList.remove("hidden");
    try {
      const r = await api("/api/audit/verify");
      el.className = "alert alert-emerald";
      el.textContent = `✓ Hash chain verified across ${r.verified_entries} tamper-evident entries.`;
    } catch (e) {
      el.className = "alert alert-crimson";
      el.textContent = `✗ Integrity check failed: ${e.message}`;
    }
  });
  $("btn-refresh-history").addEventListener("click", loadHistory);
  $("history-search").addEventListener("input", loadHistory);
  $("kb-search").addEventListener("input", loadKB);

  $("btn-unload-llm").addEventListener("click", async () => {
    await api("/api/llm/unload", { method: "POST" });
    loadStatus();
  });
  $("btn-reset-lock").addEventListener("click", async () => {
    await api("/api/security/reset-lock", { method: "POST" });
    loadStatus();
  });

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
    setTimeout(() => ($(msgId).textContent = ""), 2500);
    loadStatus();
  }

  $("model-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("model-save-msg"); });
  $("sec-form").addEventListener("submit", (e) => { e.preventDefault(); saveSettings("sec-save-msg"); });

  applyLang();
  loadStatus();
  setInterval(loadStatus, 10000);
})();
