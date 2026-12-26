import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from "react";
import { useTranslation } from "react-i18next";
import { Service } from "../../app/api";
import { confirmDisconnect } from "../../app/disconnect";
import { useGhost } from "../../app/store";
import { isConnected, powerState, serverSummary, useUptime } from "../../app/format";
import { tCode } from "../../i18n";
import { useStrategyName } from "../../app/strategies";
import { PowerButton } from "../../components/neon/PowerButton";
import { TerminalPanel } from "../../components/neon/TerminalPanel";
import { Banner } from "../../components/neon/Banner";
import { UpdateAction } from "../../components/UpdateAction";
import { ConnectError } from "../../components/ConnectError";
import { Warnings } from "../../components/Warnings";
import { ProtectionLevels } from "./ProtectionLevels";
import { useFirstRunTune } from "./useFirstRunTune";
import { cannotOpen } from "../../app/sites";
import { FixSite } from "./FixSite";
import fixCss from "./FixSite.module.css";
import css from "./SimpleView.module.css";

const ENGINE_NAME: Record<string, string> = { zapret2: "zapret2", goodbyedpi: "GoodbyeDPI", spoofdpi: "SpoofDPI" };

/**
 * useSmoothHeight follows an element's height so its wrapper can animate to
 * it: when the panel under the levels grows (connect steps) or shrinks, the
 * power button above glides instead of jumping.
 */
function useSmoothHeight<T extends HTMLElement>() {
  const ref = useRef<T>(null);
  const [height, setHeight] = useState<number>();
  // Measured after every render, before paint (state changes here), and on
  // resize (parts that update by themselves, like the error banners).
  useLayoutEffect(() => {
    const h = ref.current?.offsetHeight;
    if (h !== undefined && h !== height) setHeight(h);
  });
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => setHeight(el.offsetHeight));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  return [ref, height] as const;
}

const POWER_SIZES = [120, 84, 60]; // the largest that fits is used
const TUNE_DONE_MS = 6000;

/** px reads a computed length; "normal" and "" are 0. */
const px = (v: string) => parseFloat(v) || 0;

/**
 * useFit keeps the view from scrolling: the window's height is fixed, while
 * the text's depends on the language and on what there is to say, so the
 * power button shrinks. This is decided from the height with the full-size
 * button, so that a decision never undoes itself; growing back takes 2px
 * more, as heights are rounded.
 */
function useFit(bottom: RefObject<HTMLElement | null>) {
  const view = useRef<HTMLElement>(null);
  const hero = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState(POWER_SIZES[0]);
  const measure = () => {
    const last = hero.current?.lastElementChild as HTMLElement | null | undefined;
    if (!view.current || !hero.current || !bottom.current || !last) return;
    // The hero stretches over free room: its content ends with its last child.
    const heroTop = hero.current.getBoundingClientRect().top - view.current.getBoundingClientRect().top + view.current.scrollTop;
    const heroHeight = last.offsetTop + last.offsetHeight + px(getComputedStyle(hero.current).paddingBottom);
    const shrunk = POWER_SIZES[0] - size;
    const free = view.current.clientHeight - (heroTop + heroHeight + shrunk + bottom.current.offsetHeight);
    const fits = (s: number) => free + POWER_SIZES[0] - s >= (s > size ? 2 : 0);
    const next = POWER_SIZES.find(fits) ?? POWER_SIZES[POWER_SIZES.length - 1];
    if (next !== size) setSize(next);
  };
  // After every render, before paint, and when a part resizes by itself.
  useLayoutEffect(measure);
  const latest = useRef(measure);
  latest.current = measure;
  useLayoutEffect(() => {
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => latest.current());
    for (const el of [view.current, hero.current, bottom.current]) if (el) ro.observe(el);
    return () => ro.disconnect();
  }, [bottom]);
  return { view, hero, size };
}

export function SimpleView({
  onOpenLogs,
  onOpenServers = () => {},
  onOpenFull = () => {},
}: {
  onOpenLogs: () => void;
  onOpenServers?: () => void;
  onOpenFull?: () => void;
}) {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const settings = useGhost((s) => s.settings);
  const dpiEnabled = useGhost((s) => s.info?.dpi !== false);
  const latency = useGhost((s) => s.latency);
  const autotune = useGhost((s) => s.autotune);
  const bannerDismissed = useGhost((s) => s.bannerDismissed);
  const tuneName = useStrategyName(autotune?.engine || snap.dpi?.engine || settings?.dpi?.engine || "goodbyedpi", autotune?.preset);
  const strategyName = useStrategyName(snap.dpi?.engine || settings?.dpi?.engine || "goodbyedpi", snap.dpi?.preset);
  const dismissBanner = useGhost((s) => s.dismissBanner);
  const uptime = useUptime(snap.since);
  const status = String(snap.status);
  // The first LAN (non-loopback) DNS server address, without its port.
  const lanDNS = (snap.dnsServer?.running ? snap.dnsServer.addrs ?? [] : [])
    .map((x) => x.replace(/:\d+$/, "").replace(/^\[|\]$/g, ""))
    .find((h) => h !== "127.0.0.1" && h !== "::1");
  const label = `[ ${t(`status.${status}`)} ]`;
  const firstRun = useFirstRunTune(status);
  const [bottomRef, bottomHeight] = useSmoothHeight<HTMLDivElement>();
  const { view, hero, size } = useFit(bottomRef);
  // The first-run tune shows as one more connect step, not as banners.
  const tuneBanners = !firstRun;
  // The result is news for a moment; the DPI row keeps showing the strategy.
  const [tuneSeen, setTuneSeen] = useState<typeof autotune>(null);
  const tuneDone =
    tuneBanners && isConnected(status) && !!autotune && !autotune.running && !autotune.error && !!autotune.preset && autotune !== tuneSeen;
  useEffect(() => {
    if (!tuneDone) return;
    const timer = setTimeout(() => setTuneSeen(autotune), TUNE_DONE_MS);
    return () => clearTimeout(timer);
  }, [tuneDone, autotune]);

  const onPower = () => {
    if (status === "connecting") void Service.CancelConnect();
    else if (isConnected(status)) { if (confirmDisconnect(t)) void Service.Disconnect(); }
    else if (status !== "disconnecting") void Service.Connect();
  };


  const lastLatency = latency.length ? latency[latency.length - 1] : snap.latencyMs;
  const blocked = snap.blockedSites ?? [];
  const [adding, setAdding] = useState(false);
  const canAdd = isConnected(status) && !firstRun;
  useEffect(() => {
    if (!canAdd) setAdding(false);
  }, [canAdd]);
  const fixing = canAdd && (adding || !!snap.fix?.site);
  const showBlocked = canAdd && blocked.length > 0 && !bannerDismissed && !autotune?.running;
  const dpiError = (snap.dpi as any)?.error as { code?: string; params?: Record<string, unknown> } | null | undefined;
  const canRetryDpiError = dpiError?.code === "DPI_ENGINE_CRASHED" || dpiError?.code === "DPI_ROUTE_FAILED";

  // The slow steps say why, in one dim line under them.
  const hintLine = (text: string) => (
    <span key="hint" data-testid="step-hint" className={css.stepHint}>
      {text}
    </span>
  );
  const stepLines = (current: number, extra?: string) => [
    ...[1, 2, 3, 4, 5, 6, 7].flatMap((n) => {
      const state = n < current ? "done" : n === current ? "current" : "todo";
      const scanning = n === 2 && state === "current" && !!snap.pickTotal;
      return [
        <span key={n} data-step={state} className={css[state]}>
          <span className={css.mark}>{state === "done" ? "✓ " : state === "current" ? "› " : "  "}</span>
          <span>
            {t(`step.${n}`)}
            {scanning ? ` ${snap.pickDone}/${snap.pickTotal}` : ""}
          </span>
        </span>,
        ...(scanning ? [hintLine(t("simple.stepHint.scan"))] : []),
      ];
    }),
    ...(extra
      ? [
          <span key="extra" data-step="current" className={css.current}>
            <span className={css.mark}>{"› "}</span>
            <span>{extra}</span>
          </span>,
          hintLine(t("simple.stepHint.firstRun")),
        ]
      : []),
  ];

  let below;
  if (firstRun) {
    below = (
      <TerminalPanel
        className={css.steps}
        lines={stepLines(
          8,
          firstRun === "tune" && autotune?.running
            ? t("simple.firstRun.tune", { index: autotune.index, total: autotune.total })
            : t("simple.firstRun.probe"),
        )}
      />
    );
  } else if (status === "connecting") {
    below = (
      <TerminalPanel className={css.steps} lines={stepLines(snap.step)} />
    );
  } else if (isConnected(status)) {
    below = (
      <TerminalPanel
        rows={[
          { k: t("simple.server"), v: serverSummary(snap.servers) },
          { k: t("simple.latency"), v: t("common.ms", { value: lastLatency }) },
          ...(dpiEnabled
            ? [{ k: t("simple.dpi"), v: snap.dpi.running ? `${strategyName} ✓` : t("common.off"), tone: (snap.dpi.running ? "ok" : "dim") as "ok" | "dim" }]
            : []),
          { k: t("simple.uptime"), v: uptime },
          ...(snap.proxy?.running ? [{ k: t("simple.proxy"), v: snap.proxy.addr }] : []),
          ...(lanDNS ? [{ k: t("simple.dnsLan"), v: lanDNS }] : []),
        ]}
      />
    );
  } else if (status === "error") {
    below = (
      <TerminalPanel
        rows={[{ k: t("common.details"), v: <button className={css.link} onClick={onOpenLogs}>{t("common.openLogs")}</button> }]}
      />
    );
  } else {
    below = (
      <TerminalPanel
        rows={[
          { k: t("simple.server"), v: t("simple.serverAuto") },
          ...(dpiEnabled
            ? [{ k: t("simple.dpi"), v: settings?.dpi.enabled ? t("common.on") : t("common.off"), tone: (settings?.dpi.enabled ? "ok" : "dim") as "ok" | "dim" }]
            : []),
        ]}
      />
    );
  }


  return (
    <section ref={view} className={css.view}>
      <Warnings />
      <div ref={hero} className={css.hero} data-status={status}>
        <PowerButton size={size} state={powerState(status)} label={label} onClick={onPower} disabled={status === "disconnecting"} />
        <div key={status} className={css.status} data-status={status}>
          {label}
          {(status === "connecting" || isConnected(status)) && <span className={css.cursor}>_</span>}
        </div>
        <div className={css.sub}>
          {status === "disconnected" && t("simple.tapToConnect")}
          {status === "connecting" && t("simple.tapToCancel")}
          {isConnected(status) && t("simple.encrypted")}
          {status === "error" && snap.error?.code !== "RESTORE_FAILED" && t("simple.errorUnchanged")}
        </div>
        <ProtectionLevels onOpenFull={onOpenFull} disabled={status === "connecting" || status === "disconnecting"} />
      </div>
      {/* The wrapper animates to the panel's height (see useSmoothHeight). */}
      <div className={css.bottomWrap} style={bottomHeight === undefined ? undefined : { height: bottomHeight }}>
        <div ref={bottomRef} className={css.bottom}>
          <ConnectError onOpenServers={onOpenServers} onOpenLogs={onOpenLogs} />
          {tuneBanners && isConnected(status) && autotune?.running && (
            <Banner tone="warn">{t("simple.autotuning", { preset: tuneName, index: autotune.index, total: autotune.total })}</Banner>
          )}
          {tuneDone && autotune && (
            <Banner tone="ok">{t("dpi.autotuneDone", { preset: tuneName, engine: ENGINE_NAME[autotune.engine] ?? autotune.engine })}</Banner>
          )}
          {isConnected(status) && autotune && !autotune.running && autotune.error && (
            <Banner tone="err">{tCode(`errors.${autotune.error.code}.message`)}</Banner>
          )}
          {dpiEnabled && isConnected(status) && dpiError?.code && (
            <Banner
              tone={dpiError.code === "DPI_VPN_ACTIVE" ? "warn" : "err"}
              actions={canRetryDpiError ? [{ label: t("dpi.retry"), onClick: () => void Service.RetryDPI().catch(() => {}), primary: true }] : undefined}
            >
              {tCode(`errors.${dpiError.code}.message`, dpiError.params ?? undefined)}
            </Banner>
          )}
          {showBlocked && !fixing && (
            <Banner
              tone="warn"
              actions={[
                { label: t("fix.fix"), onClick: () => void Service.FixSite(blocked[0]).catch(() => {}), primary: true },
                { label: t("common.dismiss"), onClick: () => dismissBanner(true) },
              ]}
            >
              {cannotOpen(t, blocked)}
            </Banner>
          )}
          {fixing ? <FixSite asking={adding} onClose={() => setAdding(false)} /> : below}
          {/* Banners need the room, and are the thing to act on first. */}
          {canAdd && !fixing && !showBlocked && !tuneDone && !autotune?.running && !dpiError?.code && (
            <button className={fixCss.add} onClick={() => setAdding(true)}>
              + {t("fix.add")}
            </button>
          )}
          <UpdateAction className={css.update} />
        </div>
      </div>
    </section>
  );
}
