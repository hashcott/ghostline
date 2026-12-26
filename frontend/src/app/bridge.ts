import { Events } from "@wailsio/runtime";
import { Service } from "./api";
import { refreshSettings } from "./sites";
import { useGhost, type Page } from "./store";
import { applyPlatform, initI18n, normalizeLang } from "../i18n";

const DAEMON_ERROR_CODES = new Set(["DAEMON_UNREACHABLE", "DAEMON_PROTOCOL_MISMATCH", "NOT_AUTHORIZED"]);
const NAV_PAGES: ReadonlySet<string> = new Set([
  "overview", "servers", "dpi", "proxy", "rules", "dnsserver", "fakesni", "tools", "logs", "settings",
]);

function isDaemonError(snap: any): boolean {
  return snap?.status === "error" && DAEMON_ERROR_CODES.has(snap?.error?.code);
}

/** startBridge subscribes to Go events and loads the initial state. */
export function startBridge(): () => void {
  const s = useGhost.getState();
  let wasDaemonError = isDaemonError(s.snapshot);
  let infoInFlight = false;
  let infoPending = false;
  const refreshInfo = (queueIfBusy = false) => {
    if (infoInFlight) {
      if (queueIfBusy) infoPending = true;
      return;
    }
    infoInFlight = true;
    void Service.AppInfo().then(
      (info) => {
        infoInFlight = false;
        if (info) useGhost.getState().setInfo(info);
        if (infoPending) {
          infoPending = false;
          refreshInfo();
        }
      },
      () => {
        infoInFlight = false;
        if (infoPending) {
          infoPending = false;
          refreshInfo();
        }
      },
    );
  };
  const handleSnapshot = (snap: any) => {
    applyPlatform(snap?.platform);
    const prevErr = wasDaemonError || isDaemonError(useGhost.getState().snapshot);
    const fixed = !!snap?.fix?.outcome && useGhost.getState().snapshot.fix?.outcome !== snap.fix.outcome;
    useGhost.getState().setSnapshot(snap);
    // The daemon saved the site, and maybe another strategy.
    if (fixed) void refreshSettings().catch(() => {});
    if (isDaemonError(snap)) {
      wasDaemonError = true;
    } else if (prevErr || !useGhost.getState().info?.repoUrl) {
      wasDaemonError = false;
      refreshInfo();
    }
  };
  const navigateTo = (target: unknown) => {
    if (typeof target !== "string" || !NAV_PAGES.has(target)) return;
    const state = useGhost.getState();
    state.setPage(target as Page);
    if (state.settings && state.settings.mode !== "full") {
      state.setSettings({ ...state.settings, mode: "full" });
      void Service.SetMode("full");
    }
  };
  let initialNav = "";
  if (typeof window !== "undefined" && window.location.hash.startsWith("#")) {
    const h = window.location.hash.slice(1);
    if (NAV_PAGES.has(h)) {
      initialNav = h;
      window.history.replaceState(null, "", window.location.pathname + window.location.search);
    } else if (h === "update") {
      useGhost.getState().openUpdateModal();
      window.history.replaceState(null, "", window.location.pathname + window.location.search);
    }
  }
  const offs = [
    Events.On("state", (ev: any) => handleSnapshot(ev.data)),
    Events.On("ui:navigate", (ev: any) => navigateTo(ev.data)),
    Events.On("stats", (ev: any) => useGhost.getState().pushStats(ev.data)),
    Events.On("log", (ev: any) => useGhost.getState().pushLog(ev.data)),
    Events.On("query", (ev: any) => useGhost.getState().pushQuery(ev.data)),
    Events.On("scan:progress", (ev: any) => useGhost.getState().setScan(ev.data.running ? ev.data : null)),
    Events.On("dpi:autotune", (ev: any) => {
      useGhost.getState().setAutotune(ev.data);
      // Auto-tune saves the strategy it found: keep the UI's copy current,
      // or the next save from it would put the old one back.
      if (!ev.data?.running) void Service.GetSettings().then((st) => st && useGhost.getState().setSettings(st));
    }),
    Events.On("update", (ev: any) => {
      const infoTag = useGhost.getState().info?.updateTag ?? "";
      useGhost.getState().setUpdate(ev.data);
      if (ev.data?.tag && ev.data.tag !== infoTag) refreshInfo(true);
    }),
    Events.On("update:progress", (ev: any) => useGhost.getState().setUpdateProgress(ev.data)),
    Events.On("ui:showUpdate", () => useGhost.getState().openUpdateModal()),
    Events.On("proxy:stats", (ev: any) => useGhost.getState().setProxyStats(ev.data)),
    Events.On("proxy:conn", (ev: any) => useGhost.getState().pushProxyConn(ev.data)),
    Events.On("rules:compiled", () => useGhost.getState().bumpRules()),
    Events.On("dnsserver:stats", (ev: any) => useGhost.getState().setDnsStats(ev.data)),
    Events.On("setup:countdown", (ev: any) => useGhost.getState().setSetup(ev.data)),
    Events.On("certs:changed", () => useGhost.getState().bumpCerts()),
    Events.On("lists:progress", () => useGhost.getState().bumpRules()),
    Events.On("tools:scan", (ev: any) => useGhost.getState().setAdvScan(ev.data)),
    Events.On("tools:cfscan", (ev: any) => useGhost.getState().setCfScan(ev.data)),
  ];
  void Service.GetSnapshot().then(handleSnapshot);
  void Service.GetSettings().then((st) => {
    if (initialNav) {
      const next = st.mode === "full" ? st : { ...st, mode: "full" };
      s.setSettings(next);
      s.setPage(initialNav as Page);
      if (st.mode !== "full") void Service.SetMode("full");
      initialNav = "";
    } else {
      s.setSettings(st);
    }
    void initI18n(normalizeLang(st.language));
  });
  void Service.GetLogs().then((l) => s.setLogs(l ?? []));
  refreshInfo();
  return () => offs.forEach((off) => off());
}
