// Shared by every page: the header and footer, the language, and turning
// the repository's Markdown (copied next to the pages by the pages
// workflow) into page content.
window.Site = (() => {
  const REPO = "hashcott/ghostline";
  const GH = `https://github.com/${REPO}`;

  const I18N = window.SiteI18n;
  const LANGS = I18N ? I18N.LANGS : [{ code: "vi", label: "Tiếng Việt" }, { code: "en", label: "English" }];
  const STR = I18N ? I18N.chrome : {
    vi: {
      pages: { index: "Tải về", guide: "Hướng dẫn", faq: "Hỏi đáp", changelog: "Thay đổi", report: "Báo lỗi", disclaimer: "Miễn trừ trách nhiệm" },
      donate: "Ủng hộ", source: "Mã nguồn", issues: "Báo lỗi", privacy: "Quyền riêng tư", privacyAnchor: "#quyền-riêng-tư",
      gh: "Mã nguồn Ghostline trên GitHub",
      star: (n) => `Tặng sao cho Ghostline trên GitHub${n ? `, hiện có ${n} sao` : ""}`,
      license: "Ghostline là phần mềm mã nguồn mở theo giấy phép GPL-3.0.",
      lawful: 'Hãy dùng Ghostline đúng pháp luật nơi bạn sống. Xem <a href="disclaimer.html">miễn trừ trách nhiệm</a>.',
      loading: "Đang tải…",
      failed: (url) => `Không tải được nội dung. Xem trên <a href="${url}">GitHub</a>.`,
      callout: { NOTE: "Lưu ý", TIP: "Mẹo", IMPORTANT: "Quan trọng", WARNING: "Cảnh báo", CAUTION: "Thận trọng" },
      langLabel: "Ngôn ngữ",
    },
    en: {
      pages: { index: "Download", guide: "Guide", faq: "FAQ", changelog: "Changelog", report: "Report", disclaimer: "Disclaimer" },
      donate: "Donate", source: "Source code", issues: "Report a problem", privacy: "Privacy", privacyAnchor: "#privacy",
      gh: "Ghostline's source code on GitHub",
      star: (n) => `Star Ghostline on GitHub${n ? `, ${n} stars so far` : ""}`,
      license: "Ghostline is open-source software under the GPL-3.0 license.",
      lawful: 'Use Ghostline within the law where you live. See the <a href="disclaimer.html">disclaimer</a>.',
      loading: "Loading…",
      failed: (url) => `The content could not be loaded. Read it on <a href="${url}">GitHub</a>.`,
      callout: { NOTE: "Note", TIP: "Tip", IMPORTANT: "Important", WARNING: "Warning", CAUTION: "Caution" },
      langLabel: "Language",
    },
  };

  // The visitor's choice, else the browser's language.
  let lang = I18N
    ? I18N.detectLang()
    : (navigator.language || "").toLowerCase().startsWith("vi") ? "vi" : "en";
  if (!I18N) {
    try {
      const saved = localStorage.getItem("lang");
      if (saved === "vi" || saved === "en") lang = saved;
    } catch {}
  }
  const str = () => STR[lang] || STR.en;
  const isRTL = (l = lang) => (I18N ? I18N.isRTL(l) : l === "ar");
  const subs = [];
  const ICON = {
    gh: '<svg viewBox="0 0 16 16" width="17" height="17" fill="currentColor" aria-hidden="true"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>',
    star: '<svg viewBox="0 0 16 16" width="17" height="17" fill="currentColor" aria-hidden="true"><path d="M8 .25a.75.75 0 0 1 .673.418l1.882 3.815 4.21.612a.75.75 0 0 1 .416 1.279l-3.046 2.97.719 4.192a.75.75 0 0 1-1.088.791L8 12.347l-3.766 1.98a.75.75 0 0 1-1.088-.79l.72-4.194L.818 6.374a.75.75 0 0 1 .416-1.28l4.21-.611L7.327.668A.75.75 0 0 1 8 .25z"/></svg>',
    globe: '<svg viewBox="0 0 16 16" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.35" aria-hidden="true"><circle cx="8" cy="8" r="6.25"/><path d="M1.75 8h12.5M8 1.75a9.5 9.5 0 0 1 0 12.5M8 1.75a9.5 9.5 0 0 0 0 12.5"/></svg>',
  };
  const page = document.body.dataset.page;

  function chrome() {
    const s = str();
    document.documentElement.lang = lang;
    document.documentElement.dir = isRTL(lang) ? "rtl" : "ltr";
    const bar = document.getElementById("bar");
    bar.innerHTML = `
      <a class="brand" href="./">Ghostline</a>
      <nav class="pages" aria-label="Ghostline">
        ${Object.entries(s.pages).filter(([k]) => k !== "disclaimer").map(([k, v]) =>
          `<a href="${k === "index" ? "./" : k + ".html"}"${k === page ? ' aria-current="page"' : ""}>${v}</a>`).join("")}
      </nav>
      <span class="gh">
        <a href="${GH}" aria-label="${s.gh}">${ICON.gh}<span>GitHub</span></a>
        <a href="${GH}" id="star">${ICON.star}Star<b id="stars" hidden></b></a>
      </span>
      <label class="lang-wrap">
        <span class="lang-icon">${ICON.globe}</span>
        <select class="lang-select" name="lang" aria-label="${s.langLabel || "Language"}">
          ${LANGS.map((l) => `<option value="${l.code}"${l.code === lang ? " selected" : ""}>${l.label}</option>`).join("")}
        </select>
      </label>`;
    bar.querySelector(".lang-select").addEventListener("change", (e) => setLang(e.target.value));
    document.getElementById("foot").innerHTML = `
      <p>${s.license} ${s.lawful}</p>
      <nav>
        <a href="${GH}">${s.source}</a>
        <a href="${GH}/releases">Releases</a>
        <a href="report.html">${s.issues}</a>
        <a href="donate.html">${s.donate}</a>
        ${lang === "tr" ? '<a href="tr/">Discord ve Roblox</a>' : ""}
        <a href="disclaimer.html${s.privacyAnchor}">${s.privacy}</a>
        <a href="disclaimer.html">${s.pages.disclaimer}</a>
        <a href="llms.txt">llms.txt</a>
      </nav>`;
    showStars();
  }

  // The star count, asked once per visit: GitHub allows few calls an hour,
  // and the homepage needs one for the downloads. Without it, just "Star".
  let stars = 0;
  function showStars() {
    const n = stars ? stars.toLocaleString(lang) : "";
    document.getElementById("stars").textContent = n;
    document.getElementById("stars").hidden = !n;
    document.getElementById("star").setAttribute("aria-label", str().star(n));
  }
  async function countStars() {
    try { stars = Number(sessionStorage.getItem("stars")) || 0; } catch {}
    if (!stars) {
      try {
        const r = await fetch(`https://api.github.com/repos/${REPO}`);
        if (r.ok) stars = (await r.json()).stargazers_count || 0;
        if (stars) sessionStorage.setItem("stars", stars);
      } catch {}
    }
    showStars();
  }

  function setLang(l) {
    if (l === lang) return;
    lang = l;
    try { localStorage.setItem("lang", lang); } catch {}
    chrome();
    subs.forEach((fn) => fn(lang));
  }

  // GitHub's heading anchors, so the Markdown's own "#2-cài-đặt" links work.
  const slug = (text) => text.trim().toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, "").replace(/\s/g, "-");

  // Markdown from the repository to safe HTML. file is the Markdown's path in
  // the repository: relative images resolve against it on this site, other
  // relative links go to GitHub.
  function render(md, file) {
    const el = document.createElement("div");
    el.innerHTML = DOMPurify.sanitize(marked.parse(md, { gfm: true }));
    const dir = file.includes("/") ? file.slice(0, file.lastIndexOf("/") + 1) : "";
    const seen = {};
    el.querySelectorAll("h1, h2, h3, h4").forEach((h) => {
      let id = slug(h.textContent);
      if (seen[id] !== undefined) id += "-" + ++seen[id]; else seen[id] = 0;
      h.id = id;
    });
    el.querySelectorAll("img").forEach((img) => {
      const src = img.getAttribute("src") || "";
      if (!/^[a-z]+:|^\//i.test(src)) img.src = dir + src;
      img.loading = "lazy";
    });
    el.querySelectorAll("a[href]").forEach((a) => {
      const href = a.getAttribute("href");
      if (href.startsWith("#") || /^[a-z]+:/i.test(href)) return;
      // The README's disclaimer and PRIVACY.md have their own page here.
      if (/README(\.vi)?\.md#(disclaimer|tuyên-bố)/.test(decodeURIComponent(href))) { a.href = "disclaimer.html"; return; }
      if (/(?:^|\/)PRIVACY\.md(?:#.*)?$/.test(href)) { a.href = `disclaimer.html${str().privacyAnchor}`; return; }
      a.href = new URL(href, `${GH}/blob/main/${file}`).href;
    });
    el.querySelectorAll("table").forEach((t) => {
      const w = document.createElement("div");
      w.className = "table-wrap";
      t.replaceWith(w);
      w.append(t);
    });
    el.querySelectorAll("blockquote").forEach((q) => {
      const p = q.querySelector("p");
      const m = p && p.innerHTML.match(/^\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*(<br>)?/);
      if (!m) return;
      p.innerHTML = p.innerHTML.slice(m[0].length);
      q.classList.add("callout");
      if (m[1] === "WARNING" || m[1] === "CAUTION") q.classList.add("warn");
      const title = document.createElement("span");
      title.className = "callout-title";
      title.textContent = str().callout[m[1]];
      q.prepend(title);
    });
    return el;
  }

  // The part of md under the heading that matches re, up to the next heading
  // of the same level; the heading itself is left out.
  function section(md, re) {
    const lines = md.split("\n");
    const start = lines.findIndex((l) => re.test(l));
    if (start < 0) return "";
    const level = lines[start].match(/^#+/)[0].length;
    let end = lines.length;
    for (let i = start + 1; i < lines.length; i++) {
      const h = lines[i].match(/^(#+)\s/);
      if (h && h[1].length <= level) { end = i; break; }
    }
    return lines.slice(start + 1, end).join("\n").trim();
  }

  // Fetches a Markdown file of the repository, as copied next to the pages.
  async function fetchMd(file) {
    const r = await fetch(file, { cache: "no-cache" });
    if (!r.ok) throw new Error(`${file}: HTTP ${r.status}`);
    return r.text();
  }

  // Shows loading, then build()'s element, or a link to GitHub on failure.
  async function fill(target, build, fallback) {
    const s = str();
    target.innerHTML = `<p class="loading">${s.loading}</p>`;
    try {
      const el = await build();
      target.replaceChildren(...el.childNodes);
      // The content came after the browser looked for #anchor.
      const hash = decodeURIComponent(location.hash.slice(1));
      if (hash) document.getElementById(hash)?.scrollIntoView();
    } catch (e) {
      console.error(e);
      target.innerHTML = `<p class="failed">${s.failed(fallback)}</p>`;
    }
  }

  chrome();
  countStars();
  return {
    REPO, GH, LANGS,
    get lang() { return lang; },
    get docLang() { return lang === "vi" ? "vi" : "en"; },
    get isRTL() { return isRTL(lang); },
    t(dict) { return dict[lang] || dict.en || dict.vi; },
    onLang(fn) { subs.push(fn); fn(lang); },
    render, section, fetchMd, fill, slug,
  };
})();
