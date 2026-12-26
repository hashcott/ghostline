// Live HTML replica of Ghostline's Simple view on the homepage.
// Uses the same state machine, power dial rings, radar scan, latency sparkline,
// and terminal panel layout as the desktop app so the showcase is sharp at any
// DPI and responds to real clicks.
(() => {
  const STR = {
    vi: {
      simple: "Đơn giản",
      full: "Đầy đủ",
      langBadge: "Tiếng Việt",
      status: {
        off: "[ Chưa bảo vệ ]",
        busy: "[ Đang kết nối ]",
        on: "[ Đã bảo vệ ]",
      },
      sub: {
        off: "Bấm để kết nối",
        busy: "Bấm để huỷ",
        on: "Mọi truy vấn DNS đều được mã hoá",
      },
      levels: [
        { id: "dns", label: "Chỉ DNS", note: "Chỉ mã hoá DNS; nhẹ nhất, hợp khi nhà mạng chỉ can thiệp vào DNS.", dpiOn: false, dpiStrategy: "Tắt" },
        { id: "dpi", label: "DNS + vượt DPI", note: "Thêm vượt DPI cho mọi ứng dụng (khuyên dùng).", dpiOn: true, dpiStrategy: "Nhẹ ✓" },
        { id: "max", label: "Tối đa", note: "Thêm proxy cắt nhỏ gói tin cho trình duyệt và tự dò chiến lược mạnh hơn.", dpiOn: true, dpiStrategy: "Tự động ✓" },
        { id: "custom", label: "Tuỳ chỉnh", note: "Dùng cài đặt máy chủ, quy tắc và DPI bạn tự chọn ở chế độ Đầy đủ.", dpiOn: true, dpiStrategy: "Tuỳ chỉnh ✓" },
      ],
      sparkLabel: "Độ trễ 60 giây",
      kServer: "Máy chủ",
      kLatency: "Độ trễ",
      kDpi: "Vượt DPI",
      kUptime: "Thời gian",
      serverAuto: "Tự động",
      serverLive: "dnscry.pt-hanoi +4",
      dpiEnabled: "Bật",
      dpiDisabled: "Tắt",
      steps: [
        "Kiểm tra dịch vụ nền",
        "Đo máy chủ nhanh nhất",
        "Khởi động DNS cục bộ",
        "Chuyển DNS hệ thống",
        "Bật vượt DPI",
      ],
      powerAria: {
        off: "Kết nối Ghostline (bản thử)",
        busy: "Huỷ kết nối (bản thử)",
        on: "Ngắt kết nối Ghostline (bản thử)",
      },
      pause: "Tạm dừng hiệu ứng",
      play: "Tiếp tục hiệu ứng",
      liveHint: "Mọi câu hỏi DNS của máy đã được mã hoá — bấm nút nguồn để thử",
      offHint: "Trước khi bấm — bấm nút nguồn để xem quá trình kết nối",
    },
    en: {
      simple: "Simple",
      full: "Full",
      langBadge: "English",
      status: {
        off: "[ Not protected ]",
        busy: "[ Connecting ]",
        on: "[ Protected ]",
      },
      sub: {
        off: "Press to connect",
        busy: "Press to cancel",
        on: "Every DNS query is encrypted",
      },
      levels: [
        { id: "dns", label: "DNS only", note: "Encrypted DNS only; lightest mode when your ISP only interferes with DNS.", dpiOn: false, dpiStrategy: "Off" },
        { id: "dpi", label: "DNS + DPI bypass", note: "Adds system-wide DPI bypass for every app (recommended).", dpiOn: true, dpiStrategy: "Light ✓" },
        { id: "max", label: "Maximum", note: "Adds local proxy TLS fragmentation and deeper automatic DPI tuning.", dpiOn: true, dpiStrategy: "Auto ✓" },
        { id: "custom", label: "Custom", note: "Uses the servers, rules, and DPI strategy you configured in Full mode.", dpiOn: true, dpiStrategy: "Custom ✓" },
      ],
      sparkLabel: "Latency (60s)",
      kServer: "Server",
      kLatency: "Latency",
      kDpi: "DPI bypass",
      kUptime: "Uptime",
      serverAuto: "Auto",
      serverLive: "dnscry.pt-hanoi +4",
      dpiEnabled: "On",
      dpiDisabled: "Off",
      steps: [
        "Checking background service",
        "Measuring fastest servers",
        "Starting local DNS",
        "Switching system DNS",
        "Starting DPI bypass",
      ],
      powerAria: {
        off: "Connect Ghostline (interactive demo)",
        busy: "Cancel connecting (interactive demo)",
        on: "Disconnect Ghostline (interactive demo)",
      },
      pause: "Pause animation",
      play: "Resume animation",
      liveHint: "Every DNS question from this computer is encrypted — click the power button to try",
      offHint: "Before you press it — click the power button to preview connecting",
    },
    ...(window.SiteI18n ? window.SiteI18n.demo : {}),
  };

  const section = document.querySelector("section.button");
  if (!section) return;

  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
  let paused = false;
  let visible = true;
  let lang = window.Site ? window.Site.lang : "vi";

  const cards = [];

  function fmtUptime(sec) {
    const h = String(Math.floor(sec / 3600)).padStart(2, "0");
    const m = String(Math.floor((sec % 3600) / 60)).padStart(2, "0");
    const s = String(sec % 60).padStart(2, "0");
    return `${h}:${m}:${s}`;
  }

  function niceCeiling(v) {
    const target = Math.max(v * 1.15, 10);
    const mag = 10 ** Math.floor(Math.log10(target));
    for (const step of [1, 2, 2.5, 5, 10]) {
      if (step * mag >= target) return Math.ceil(step * mag);
    }
    return Math.ceil(target);
  }

  function createCard(el) {
    const initialState = el.dataset.initial === "on" ? "on" : "off";
    const idPrefix = el.id || `gl-${cards.length}`;
    const card = {
      el,
      state: initialState, // "off" | "busy" | "on"
      level: "dpi",
      step: 0,
      scanDone: 0,
      uptime: initialState === "on" ? 381 : 0, // 00:06:21
      points: [19, 17, 18, 22, 17, 16, 15, 20, 17, 18, 23, 18, 16, 15, 19, 16, 17, 19, 21, 18],
      hoverIdx: null,
      timers: [],
      gradId: `${idPrefix}-spark-grad`,
    };

    el.innerHTML = `
      <div class="gl-top">
        <span class="gl-brand">&gt;_ GHOSTLINE</span>
        <div class="gl-ctrl">
          <span class="gl-lang-pill" data-el="lang"></span>
          <span class="gl-winbtn" aria-hidden="true">—</span>
          <span class="gl-winbtn" aria-hidden="true">✕</span>
        </div>
      </div>
      <div class="gl-tabs">
        <span class="gl-tab is-on" data-el="tab-simple"></span>
        <button type="button" class="gl-tab gl-tab-full" data-el="tab-full"></button>
      </div>
      <div class="gl-body" data-status="${card.state}">
        <div class="gl-hero">
          <button type="button" class="gl-power" data-state="${card.state}" data-el="power">
            <span class="gl-orbit" aria-hidden="true"></span>
            <span class="gl-inner" aria-hidden="true"></span>
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
              <path d="M12 3v8"/>
              <path d="M6.3 6.3a8 8 0 1 0 11.4 0"/>
            </svg>
          </button>
          <div class="gl-status" data-status="${card.state}" data-el="status"></div>
          <div class="gl-sub" data-el="sub"></div>
          <div class="gl-levels" role="radiogroup" data-el="levels"></div>
          <div class="gl-level-note" data-el="note"></div>
        </div>
        <div class="gl-bottom">
          <div class="gl-graph" data-el="graph">
            <div class="gl-spark-meta">
              <span data-el="spark-label"></span>
              <span class="gl-spark-val" data-el="spark-val"></span>
            </div>
            <svg class="gl-spark-svg" viewBox="0 0 320 42" preserveAspectRatio="none" aria-hidden="true" data-el="spark-svg">
              <defs>
                <linearGradient id="${card.gradId}" x1="0" x2="0" y1="0" y2="1">
                  <stop offset="0%" stop-color="#00ffa3" stop-opacity="0.36"/>
                  <stop offset="100%" stop-color="#00ffa3" stop-opacity="0"/>
                </linearGradient>
              </defs>
              <line x1="0" x2="320" y1="2" y2="2" stroke="rgba(0,255,163,0.16)" stroke-dasharray="2 3" vector-effect="non-scaling-stroke"/>
              <line x1="0" x2="320" y1="21" y2="21" stroke="rgba(0,255,163,0.16)" stroke-dasharray="2 3" vector-effect="non-scaling-stroke"/>
              <line x1="0" x2="320" y1="40" y2="40" stroke="rgba(0,255,163,0.16)" stroke-dasharray="2 3" vector-effect="non-scaling-stroke"/>
              <polygon fill="url(#${card.gradId})" data-el="spark-area"/>
              <polyline fill="none" stroke="#00ffa3" stroke-width="2" vector-effect="non-scaling-stroke" data-el="spark-line"/>
              <line x1="0" x2="0" y1="0" y2="42" stroke="#00ffa3" stroke-opacity="0.45" vector-effect="non-scaling-stroke" hidden data-el="spark-cursor"/>
              <path stroke="#00ffa3" stroke-width="7" stroke-linecap="round" vector-effect="non-scaling-stroke" data-el="spark-dot"/>
            </svg>
          </div>
          <div class="gl-term" data-el="term"></div>
        </div>
      </div>
    `;

    const q = (name) => el.querySelector(`[data-el="${name}"]`);
    card.els = {
      lang: q("lang"),
      tabSimple: q("tab-simple"),
      tabFull: q("tab-full"),
      body: el.querySelector(".gl-body"),
      power: q("power"),
      status: q("status"),
      sub: q("sub"),
      levels: q("levels"),
      note: q("note"),
      graph: q("graph"),
      sparkLabel: q("spark-label"),
      sparkVal: q("spark-val"),
      sparkSvg: q("spark-svg"),
      sparkArea: q("spark-area"),
      sparkLine: q("spark-line"),
      sparkCursor: q("spark-cursor"),
      sparkDot: q("spark-dot"),
      term: q("term"),
    };

    card.clearTimers = () => {
      while (card.timers.length) clearTimeout(card.timers.pop());
    };

    card.els.power.addEventListener("click", () => {
      card.clearTimers();
      if (card.state === "on" || card.state === "busy") {
        card.state = "off";
        card.step = 0;
        card.scanDone = 0;
        renderCard(card, true);
        return;
      }
      // Reduced motion goes straight to the connected result.
      if (reduceMotion.matches || paused) {
        card.state = "on";
        card.uptime = Math.max(card.uptime, 1);
        renderCard(card, true);
        return;
      }
      card.state = "busy";
      card.step = 1;
      card.scanDone = 0;
      renderCard(card, true);

      const schedule = [
        [320, () => { card.step = 2; card.scanDone = 214; renderCard(card); }],
        [680, () => { card.step = 2; card.scanDone = 576; renderCard(card); }],
        [1040, () => { card.step = 2; card.scanDone = 900; renderCard(card); }],
        [1360, () => { card.step = 3; renderCard(card); }],
        [1720, () => { card.step = 4; renderCard(card); }],
        [2060, () => { card.step = 5; renderCard(card); }],
        [2440, () => {
          card.state = "on";
          card.uptime = 1;
          card.points = card.points.slice(1).concat(16 + Math.floor(Math.random() * 5));
          renderCard(card, true);
        }],
      ];
      for (const [ms, fn] of schedule) {
        card.timers.push(setTimeout(fn, ms));
      }
    });

    card.els.tabFull.addEventListener("click", () => {
      const fullSec = document.getElementById("full");
      if (fullSec) {
        fullSec.scrollIntoView({ behavior: reduceMotion.matches ? "auto" : "smooth", block: "start" });
      }
    });

    card.els.sparkSvg.addEventListener("mousemove", (e) => {
      const rect = card.els.sparkSvg.getBoundingClientRect();
      if (rect.width <= 0) return;
      const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
      const idx = Math.round(ratio * (card.points.length - 1));
      if (idx !== card.hoverIdx) {
        card.hoverIdx = idx;
        renderSparkline(card);
      }
    });
    card.els.sparkSvg.addEventListener("mouseleave", () => {
      if (card.hoverIdx !== null) {
        card.hoverIdx = null;
        renderSparkline(card);
      }
    });

    cards.push(card);
    renderCard(card);
  }

  function renderSparkline(card) {
    const t = STR[lang] || STR.vi;
    const pts = card.points;
    const W = 320, H = 42;
    const min = Math.min(...pts);
    const max = Math.max(...pts);
    const scaleMax = niceCeiling(Math.max(max, 1));
    const step = pts.length > 1 ? W / (pts.length - 1) : 0;
    const mapped = pts.map((v, i) => ({
      x: i * step,
      y: H - (v / scaleMax) * (H - 6) - 3,
    }));
    const coords = mapped.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");
    card.els.sparkLine.setAttribute("points", coords);
    card.els.sparkArea.setAttribute("points", `0,${H} ${coords} ${((pts.length - 1) * step).toFixed(1)},${H}`);

    const active = card.hoverIdx !== null && card.hoverIdx < pts.length ? card.hoverIdx : null;
    const dot = mapped[active ?? mapped.length - 1];
    card.els.sparkDot.setAttribute("d", `M${dot.x.toFixed(1)} ${dot.y.toFixed(1)}h0`);

    if (active !== null) {
      card.els.sparkCursor.hidden = false;
      card.els.sparkCursor.setAttribute("x1", dot.x.toFixed(1));
      card.els.sparkCursor.setAttribute("x2", dot.x.toFixed(1));
      card.els.sparkVal.textContent = `${pts[active]} ms`;
      card.els.sparkVal.classList.add("is-active");
    } else {
      card.els.sparkCursor.hidden = true;
      card.els.sparkVal.textContent = min === max ? `${max} ms` : `${min}–${max} ms`;
      card.els.sparkVal.classList.remove("is-active");
    }
    card.els.sparkLabel.textContent = t.sparkLabel;
  }

  function renderCard(card, retype = false) {
    const t = STR[lang] || STR.vi;
    const lvl = t.levels.find((l) => l.id === card.level) || t.levels[1];

    card.els.lang.textContent = t.langBadge;
    card.els.tabSimple.textContent = `[${t.simple}]`;
    card.els.tabFull.textContent = t.full;

    card.els.body.dataset.status = card.state;
    card.els.power.dataset.state = card.state;
    card.els.power.setAttribute("aria-label", t.powerAria[card.state]);
    card.els.power.setAttribute("aria-pressed", String(card.state !== "off"));

    card.els.status.dataset.status = card.state;
    card.els.status.innerHTML = `${t.status[card.state]}${card.state !== "off" ? '<span class="gl-cursor" aria-hidden="true">_</span>' : ""}`;
    if (retype && !reduceMotion.matches && !paused) {
      card.els.status.classList.remove("is-typing");
      void card.els.status.offsetWidth;
      card.els.status.classList.add("is-typing");
    }
    card.els.sub.textContent = t.sub[card.state];

    // Protection levels segmented control
    card.els.levels.innerHTML = "";
    for (const item of t.levels) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "gl-level";
      btn.setAttribute("role", "radio");
      btn.setAttribute("aria-checked", String(item.id === card.level));
      btn.disabled = card.state === "busy";
      btn.textContent = item.label;
      btn.addEventListener("click", () => {
        if (card.level === item.id) return;
        card.level = item.id;
        renderCard(card);
      });
      card.els.levels.append(btn);
    }
    card.els.note.textContent = lvl.note;

    // Sparkline only shown when connected
    card.els.graph.hidden = card.state !== "on";
    if (card.state === "on") renderSparkline(card);

    // Terminal panel rows / connect steps
    if (card.state === "busy") {
      const lines = t.steps.map((label, idx) => {
        const n = idx + 1;
        const cls = n < card.step ? "is-done" : n === card.step ? "is-cur" : "is-todo";
        const mark = n < card.step ? "✓ " : n === card.step ? "› " : "  ";
        const suffix = n === 2 && n === card.step && card.scanDone ? ` ${card.scanDone}/900` : "";
        return `<div class="gl-step ${cls}"><span class="gl-mark">${mark}</span><span>${label}${suffix}</span></div>`;
      });
      card.els.term.innerHTML = `<div class="gl-steps">${lines.join("")}</div>`;
    } else if (card.state === "on") {
      const latest = card.points[card.points.length - 1];
      const dpiTone = lvl.dpiOn ? "ok" : "dim";
      const dpiVal = lvl.dpiOn ? lvl.dpiStrategy : t.dpiDisabled;
      card.els.term.innerHTML = `
        <div class="gl-row"><span class="gl-k">${t.kServer}</span><span class="gl-v">${t.serverLive}</span></div>
        <div class="gl-row"><span class="gl-k">${t.kLatency}</span><span class="gl-v" data-live="latency">${latest} ms</span></div>
        <div class="gl-row"><span class="gl-k">${t.kDpi}</span><span class="gl-v" data-tone="${dpiTone}">${dpiVal}</span></div>
        <div class="gl-row"><span class="gl-k">${t.kUptime}</span><span class="gl-v" data-live="uptime">${fmtUptime(card.uptime)}</span></div>
      `;
    } else {
      const dpiTone = lvl.dpiOn ? "ok" : "dim";
      const dpiVal = lvl.dpiOn ? t.dpiEnabled : t.dpiDisabled;
      card.els.term.innerHTML = `
        <div class="gl-row"><span class="gl-k">${t.kServer}</span><span class="gl-v">${t.serverAuto}</span></div>
        <div class="gl-row"><span class="gl-k">${t.kDpi}</span><span class="gl-v" data-tone="${dpiTone}">${dpiVal}</span></div>
      `;
    }
  }

  // Live ticks for connected windows (uptime + gentle realistic latency drift)
  let tickTimer = null;
  function shouldTick() {
    return visible && !paused && !reduceMotion.matches && !document.hidden;
  }
  function syncTimer() {
    if (shouldTick() && !tickTimer) {
      tickTimer = setInterval(() => {
        for (const card of cards) {
          if (card.state !== "on") continue;
          card.uptime += 1;
          const upEl = card.els.term.querySelector('[data-live="uptime"]');
          if (upEl) upEl.textContent = fmtUptime(card.uptime);
          // Shift sparkline every 2 seconds with natural low-latency variance
          if (card.uptime % 2 === 0) {
            const prev = card.points[card.points.length - 1];
            const delta = Math.round((Math.random() - 0.48) * 5);
            const next = Math.max(14, Math.min(25, prev + delta));
            card.points = card.points.slice(1).concat(next);
            const latEl = card.els.term.querySelector('[data-live="latency"]');
            if (latEl) latEl.textContent = `${next} ms`;
            renderSparkline(card);
          }
        }
      }, 1000);
    } else if (!shouldTick() && tickTimer) {
      clearInterval(tickTimer);
      tickTimer = null;
    }
  }

  // Accessible pause/resume control (WCAG 2.2.2) — label swaps without aria-pressed
  const pauseBtn = document.getElementById("demo-pause");
  function syncCaptions() {
    const t = STR[lang] || STR.vi;
    if (pauseBtn) pauseBtn.textContent = paused ? t.play : t.pause;
  }
  if (pauseBtn) {
    pauseBtn.addEventListener("click", () => {
      paused = !paused;
      section.classList.toggle("is-paused", paused);
      syncCaptions();
      syncTimer();
    });
  }

  // Pause background timers when off-screen (contentvisibilityautostatechange + IO fallback)
  if ("contentVisibility" in document.documentElement.style) {
    section.addEventListener("contentvisibilityautostatechange", (e) => {
      visible = !e.skipped;
      syncTimer();
    });
  }
  if ("IntersectionObserver" in window) {
    const io = new IntersectionObserver((entries) => {
      visible = entries.some((e) => e.isIntersecting);
      syncTimer();
    }, { rootMargin: "160px" });
    io.observe(section);
  }
  document.addEventListener("visibilitychange", syncTimer);
  reduceMotion.addEventListener?.("change", () => {
    for (const c of cards) renderCard(c);
    syncTimer();
  });

  // Mount live app windows
  section.querySelectorAll("[data-gl-demo]").forEach(createCard);
  syncCaptions();
  syncTimer();

  if (window.Site) {
    window.Site.onLang((l) => {
      lang = l;
      for (const c of cards) renderCard(c);
      syncCaptions();
    });
  }
})();
