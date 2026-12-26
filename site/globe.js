// The Earth at night behind the homepage's opening. Lights are real cities
// sized by population (lights.js). Packets fly from the visitor's city, or
// Hanoi, to cities with a dnscry.pt server, and the answers fly back.
(() => {
  const canvas = document.getElementById("sky"), ctx = canvas.getContext("2d");
  const pin = document.getElementById("pin"), stop = document.getElementById("stop");
  // Sky, rim and lights are painted here once, and again only while it turns.
  const base = document.createElement("canvas"), sky = base.getContext("2d");

  const RAD = Math.PI / 180, SEGMENTS = 48;
  const BG = "5,5,6", SILVER = "#f3f1ee";
  const INTRO = 2.1; // seconds before the first packet leaves

  const clamp = (x) => Math.max(0, Math.min(1, x));
  const smooth = (x) => x * x * (3 - 2 * x);
  const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const unit = (a) => { const l = Math.hypot(...a); return a.map((x) => x / l); };
  const angle = (a, b) => Math.acos(clamp(dot(a, b)));
  const onGlobe = (lat, lon) => {
    lat *= RAD; lon *= RAD;
    return [Math.cos(lat) * Math.sin(lon), Math.sin(lat), Math.cos(lat) * Math.cos(lon)];
  };

  const bytes = Uint8Array.from(atob(LIGHTS), (c) => c.charCodeAt(0));
  const view = new DataView(bytes.buffer);
  const lamps = [];
  for (let i = 0; i < bytes.length; i += 5) {
    lamps.push([...onGlobe(view.getInt16(i, true) / 100, view.getInt16(i + 2, true) / 100), bytes[i + 4] / 255]);
  }
  const cities = CITIES.map(([lat, lon]) => onGlobe(lat, lon));

  // Where the example starts: the city of this computer's time zone. It is
  // read here and sent nowhere; an IP lookup would tell someone else.
  const RENAMED = { Asmera: "Asmara", Calcutta: "Kolkata", Coral_Harbour: "Atikokan", Enderbury: "Kanton", Faeroe: "Faroe", Godthab: "Nuuk", Katmandu: "Kathmandu", Kiev: "Kyiv", Ponape: "Pohnpei", Rangoon: "Yangon", Truk: "Chuuk" };
  function start() {
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone || "";
    const last = zone.split("/").pop(), city = RENAMED[last] || last;
    // Windows in Vietnam with another region set says Bangkok.
    const vietnamese = [Site.lang, ...navigator.languages].some((l) => l.startsWith("vi"));
    const place = !(city === "Bangkok" && vietnamese) && PLACES.split("|").find((p) => p.startsWith(city + " "));
    if (place) {
      const [, lat, lon] = place.split(" ").map(Number);
      const v = onGlobe(lat, lon), reach = cities.filter((c) => angle(c, v) > 0.09 && angle(c, v) < 1.2);
      if (reach.length > 2) return { city: city.replaceAll("_", " "), lat, lon };
    }
    return { lat: HANOI[0], lon: HANOI[1] }; // also Vietnam, and browsers that hide the zone
  }
  const from = start(), home = onGlobe(from.lat, from.lon);
  // Home sits at the same height on screen wherever it is, a little lower in
  // the far south.
  const tilt = Math.max(-78, from.lat - 55) * RAD, sinTilt = Math.sin(tilt), cosTilt = Math.cos(tilt);

  let width, height, radius, cx, cy, unitSize, ratio, sin, cos;
  let lon, time = 0, last = 0, frame = 0, drag = null, dirty = true, seen = true, routes = [];
  let playing = !matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!playing) time = 9.1; // a still picture with packets under way

  // One soft light: a hard core that falls off fast, with no visible edge.
  function light(r, g, b) {
    const c = document.createElement("canvas"), q = c.getContext("2d");
    c.width = c.height = 128;
    const fill = q.createRadialGradient(64, 64, 0, 64, 64, 64);
    for (let i = 0; i <= 24; i++) {
      const x = i / 24, w = Math.min(1, x * 3);
      const rgb = [r, g, b].map((v) => 255 - (255 - v) * w).join();
      fill.addColorStop(x, `rgba(${rgb},${Math.min(1, (0.022 / (x * x + 0.012)) * (1 - x) ** 2)})`);
    }
    q.fillStyle = fill;
    q.fillRect(0, 0, 128, 128);
    return c;
  }
  const warm = light(255, 241, 211), white = light(236, 242, 255);
  function glow(g, img, p, size, alpha) {
    g.globalAlpha = clamp(alpha);
    g.drawImage(img, p[0] - size / 2, p[1] - size / 2, size, size);
  }

  function turn(l) { sin = Math.sin(l * RAD); cos = Math.cos(l * RAD); }
  // To the screen; the third number is above zero on the near side.
  function project(v) {
    const x = v[0] * cos - v[2] * sin, z = v[0] * sin + v[2] * cos;
    return [cx + x * radius, cy - (v[1] * cosTilt - z * sinTilt) * radius, v[1] * sinTilt + z * cosTilt];
  }

  // Everything written over the sky, line by line, with some air around it.
  function writing() {
    const top = canvas.getBoundingClientRect(), range = document.createRange();
    return [...document.querySelectorAll(".words > *, #cap")].flatMap((el) => {
      range.selectNodeContents(el);
      return [...range.getClientRects()].map((b) => [b.left - top.left - 20, b.top - top.top - 20, b.right - top.left + 20, b.bottom - top.top + 20]);
    });
  }

  // Servers on screen at rest whose line crosses no words, one per area, each
  // with its own curve and rhythm.
  function plan(words) {
    turn(lon);
    routes = [];
    const clear = (p) => !words.some((b) => p[0] > b[0] && p[0] < b[2] && p[1] > b[1] && p[1] < b[3]);
    const h = project(home);
    if (h[0] < 120 || h[0] > width - 24 || !clear(h) || !clear([h[0] - 100, h[1] - 24])) return;
    const near = cities.map((v) => [v, angle(v, home)]).filter(([v, d]) => {
      const p = project(v);
      return d > 0.09 && d < 1.2 && p[2] > 0.08 && p[0] > 8 && p[0] < width - 8 && p[1] < height - 40;
    }).sort((a, b) => a[1] - b[1]);
    for (const [v, d] of near) {
      if (routes.some((r) => angle(r.v, v) < 0.075)) continue;
      // Bow the curve to one side, always away from the equator.
      let side = unit(cross(home, v));
      const east = v[0] * home[2] - v[2] * home[0];
      const flip = Math.abs(side[1]) > 0.45 ? side[1] < 0 : (side[0] * home[2] - side[2] * home[0]) * (east || 1) < 0;
      if (flip) side = side.map((x) => -x);
      const points = [];
      for (let k = 0; k <= SEGMENTS; k++) {
        const t = k / SEGMENTS, bow = Math.sin(Math.PI * t);
        const a = Math.sin((1 - t) * d) / Math.sin(d), b = Math.sin(t * d) / Math.sin(d);
        points.push(home.map((x, j) => (x * a + v[j] * b) * (1 + bow * d * 0.24) + side[j] * bow * d * 0.13));
      }
      if (!points.every((q) => clear(project(q)))) continue;
      const i = routes.length;
      routes.push({ v, d, points, fly: 0.75 + d * 1.15, start: i * 0.17, rest: 1.1 + ((i * 0.618) % 1) * 2.2 });
    }
  }

  function resize() {
    ratio = Math.min(2, devicePixelRatio || 1);
    width = canvas.clientWidth;
    height = canvas.clientHeight;
    for (const c of [canvas, base]) { c.width = width * ratio; c.height = height * ratio; }
    const narrow = width < 860;
    radius = narrow ? width * 0.98 : Math.max(width * 0.5, height * 0.86);
    cx = width * (narrow ? 0.56 : 0.72);
    cy = narrow ? height - radius * 0.02 : height * 0.36 + radius;
    unitSize = Math.max(0.62, Math.min(1.25, radius / 720));
    // Turn to the nearest view with enough lines, or the one with most.
    const words = writing(), front = from.lon - 1.85;
    let best = [-1, front];
    for (const off of [0, 5, -5, 10, -10, 15, -15, 20, -20, 25, -25, 30, -30]) {
      lon = front + off;
      plan(words);
      if (routes.length > best[0]) best = [routes.length, lon];
      if (routes.length > 5) break;
    }
    lon = best[1];
    plan(words);
    dirty = true;
    ask();
  }

  function scene() {
    const g = sky;
    g.setTransform(ratio, 0, 0, ratio, 0, 0);
    g.globalAlpha = 1;
    g.globalCompositeOperation = "source-over";
    g.fillStyle = `rgb(${BG})`;
    g.fillRect(0, 0, width, height);
    for (let i = 0; i < 150; i++) {
      const size = i % 9 ? 1 : 1.6;
      g.fillStyle = `rgba(255,250,242,${0.1 + ((i * 7) % 10) / 26})`;
      g.fillRect(((i * 0.61803) % 1) * width, ((i * 0.75487) % 1) * height * 0.8, size, size);
    }
    // The silver rim, then the shade that keeps the words readable.
    const air = g.createRadialGradient(cx, cy, radius * 0.985, cx, cy, radius * 1.5);
    for (const [at, c] of [[0, "255,253,248,1"], [0.018, "236,232,226,.9"], [0.06, "190,186,180,.55"], [0.15, "140,137,132,.36"], [0.32, "92,90,87,.22"], [0.6, "44,43,42,.11"], [1, BG + ",0"]]) air.addColorStop(at, `rgba(${c})`);
    g.fillStyle = air;
    g.fillRect(0, 0, width, height);
    const shade = g.createLinearGradient(cx - radius * 1.1, 0, cx + radius * 0.95, 0);
    for (const [at, a] of [[0, 0.96], [0.3, 0.5], [0.6, 0], [1, 0.12]]) shade.addColorStop(at, `rgba(${BG},${a})`);
    g.fillStyle = shade;
    g.fillRect(0, 0, width, height);
    g.beginPath();
    g.arc(cx, cy, radius, 0, 7);
    g.fillStyle = "#030304";
    g.fill();

    g.globalCompositeOperation = "lighter";
    g.fillStyle = "#fff3e0";
    for (const v of lamps) {
      const p = project(v);
      if (p[2] < 0.02 || p[1] > height + 20 || p[0] < -20 || p[0] > width + 20) continue;
      const m = v[3], facing = 0.35 + 0.65 * Math.min(1, p[2] * 1.6);
      if (m < 0.34) {
        const size = (0.75 + 1.5 * m) * unitSize;
        g.globalAlpha = clamp((0.26 + 1.9 * m) * facing);
        g.fillRect(p[0] - size / 2, p[1] - size / 2, size, size);
      } else {
        glow(g, warm, p, (5 + 30 * m ** 2.1) * unitSize, (0.45 + 0.6 * m) * facing);
      }
    }
  }

  const along = (line, t) => {
    const f = clamp(t) * SEGMENTS, i = Math.min(SEGMENTS - 1, Math.floor(f)), k = f - i;
    return [line[i][0] + (line[i + 1][0] - line[i][0]) * k, line[i][1] + (line[i + 1][1] - line[i][1]) * k];
  };

  // A ripple lying on the surface where a question lands.
  function ripple(v, grown) {
    const a = unit(cross(v, [0, 1, 0])), b = cross(v, a), r = 0.062 * (0.15 + 0.85 * grown);
    ctx.beginPath();
    for (let i = 0; i <= 30; i++) {
      const t = (i / 30) * 2 * Math.PI;
      const p = project(unit(v.map((x, j) => x + r * (a[j] * Math.cos(t) + b[j] * Math.sin(t)))));
      ctx.lineTo(p[0], p[1]);
    }
    ctx.globalAlpha = (1 - grown) ** 1.6 * 0.85;
    ctx.strokeStyle = "#fff";
    ctx.lineWidth = 1.3;
    ctx.stroke();
  }

  // A tail of light with small packets inside it. way: 1 out, -1 back.
  function packet(line, head, way, d) {
    const tail = 0.24 / d;
    ctx.lineCap = "round";
    ctx.strokeStyle = way > 0 ? "#eef3ff" : "#ffe9c4";
    for (let i = 0; i < 16; i++) {
      const a = head - way * tail * (i / 16), b = head - way * tail * ((i + 1) / 16);
      if ((a <= 0 && b <= 0) || (a >= 1 && b >= 1)) continue;
      const f = 1 - i / 16;
      ctx.beginPath();
      ctx.moveTo(...along(line, a));
      ctx.lineTo(...along(line, b));
      ctx.globalAlpha = f * f * 0.75;
      ctx.lineWidth = (0.7 + 1.7 * f) * unitSize;
      ctx.stroke();
    }
    for (let i = 0; i < 5; i++) {
      const t = head - (way * i * 0.034) / d;
      if (t > 0 && t < 1) glow(ctx, way > 0 ? white : warm, along(line, t), (i ? 17 - i * 1.6 : 34) * unitSize, 1 - i * 0.15);
    }
  }

  function traffic(t) {
    ctx.globalCompositeOperation = "lighter";
    const move = (x) => 0.45 * x + 0.55 * smooth(x);
    let beat = 0; // home glows when an answer arrives
    for (const r of routes) {
      const now = t - r.start;
      if (now < 0) continue;
      const line = r.points.map(project), round = r.fly * 2 + 0.16, m = now % (round + r.rest);
      const first = now < r.fly, out = clamp(m / r.fly), back = clamp((m - r.fly - 0.16) / r.fly);
      const drawn = first ? move(out) : 1, heat = m < round ? 1 : clamp(1 - (m - round) / 0.9);
      // The line: a soft band under a hairline, brighter while in use.
      for (const [w, a] of [[5, 0.035 + 0.05 * heat], [1.1, 0.13 + 0.17 * heat]]) {
        ctx.beginPath();
        for (let i = 0; i <= SEGMENTS * drawn; i++) ctx.lineTo(line[i][0], line[i][1]);
        ctx.globalAlpha = a;
        ctx.strokeStyle = SILVER;
        ctx.lineWidth = w * unitSize;
        ctx.stroke();
      }
      if (m < r.fly + 0.5) packet(line, move(out) + Math.max(0, m - r.fly) * 0.9, 1, r.d);
      if (m > r.fly + 0.16 && m < round + 0.5) packet(line, 1 - move(back) - Math.max(0, m - round) * 0.9, -1, r.d);
      const end = line[SEGMENTS], hit = (m - r.fly) / 1.1, got = (m - round) / 0.8;
      glow(ctx, warm, end, 34 * unitSize, first ? 0.5 : 0.95);
      if (hit > 0 && hit < 1) {
        ripple(r.v, hit);
        glow(ctx, white, end, (40 + 60 * (1 - hit)) * unitSize, (1 - hit) ** 1.5);
      }
      if (got > 0 && got < 1) beat = Math.max(beat, (1 - got) ** 1.5);
    }
    const h = project(home);
    glow(ctx, warm, h, (110 + 55 * beat) * unitSize, 0.9);
    glow(ctx, white, h, 52 * unitSize, 1);
    ctx.globalAlpha = 1;
    ctx.globalCompositeOperation = "source-over";
  }

  function tick(ms) {
    frame = 0;
    const dt = Math.min(0.05, (ms - last) / 1000 || 0);
    last = ms;
    if (playing) time += dt;
    turn(lon + (1 - clamp(time / 2.8)) ** 3 * 46); // it turns into place once
    if (dirty || (playing && time < 2.95)) { scene(); dirty = false; }
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.drawImage(base, 0, 0);
    ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
    if (time > INTRO) traffic(time - INTRO);
    const h = project(home);
    pin.style.transform = `translate(${h[0]}px,${h[1]}px)`;
    pin.style.opacity = h[2] > 0.05 && time > 1.8 ? 1 : 0;
    if (playing && seen) ask();
  }
  function ask() { if (!frame) frame = requestAnimationFrame(tick); }

  const TEXT = {
    vi: {
      stop: ["Chạy chuyển động", "Dừng chuyển động"], hanoi: "Hà Nội",
      cap: (city, guess) => `Ví dụ từ ${city}${guess ? ", đoán theo múi giờ của máy bạn" : ""}: câu hỏi đã mã hoá bay tới thành phố có máy chủ dnscry.pt, câu trả lời bay về. Chuyển động là minh hoạ.`,
    },
    en: {
      stop: ["Play motion", "Stop motion"], hanoi: "Hanoi",
      cap: (city, guess) => `An example from ${city}${guess ? ", guessed from your computer’s time zone" : ""}: encrypted questions fly to cities with a dnscry.pt server, and the answers fly back. The motion is an illustration.`,
    },
  };
  function label() {
    const t = (window.SiteI18n && SiteI18n.globe[Site.lang]) || TEXT[Site.lang] || TEXT.en;
    const city = from.city || t.hanoi;
    stop.textContent = t.stop[+playing];
    pin.firstElementChild.textContent = city;
    document.getElementById("story").textContent = t.cap(city, from.city);
  }
  stop.addEventListener("click", () => { playing = !playing; label(); ask(); });
  canvas.addEventListener("pointerdown", (e) => {
    if (e.pointerType !== "mouse") return; // a finger scrolls the page
    drag = [e.clientX, lon];
    canvas.setPointerCapture(e.pointerId);
    canvas.style.cursor = "grabbing";
  });
  canvas.addEventListener("pointermove", (e) => {
    if (!drag) return;
    lon = drag[1] - (e.clientX - drag[0]) / radius / RAD;
    dirty = true;
    ask();
  });
  for (const type of ["pointerup", "pointercancel"]) canvas.addEventListener(type, () => { drag = null; canvas.style.cursor = ""; });
  new IntersectionObserver(([e]) => { seen = e.isIntersecting; if (seen) ask(); }).observe(canvas);
  new ResizeObserver(resize).observe(canvas);
  document.getElementById("cap").hidden = false;
  Site.onLang(label);
})();
