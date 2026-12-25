import { useTranslation } from "react-i18next";
import { useGhost } from "../../../app/store";
import { isConnected, powerState, useUptime } from "../../../app/format";
import { Sparkline } from "../../../components/neon/Sparkline";
import css from "../full.module.css";

export function Overview() {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const latency = useGhost((s) => s.latency);
  const queries = useGhost((s) => s.queries);
  const proxyStats = useGhost((s) => s.proxyStats);
  const dnsStats = useGhost((s) => s.dnsStats);
  const uptime = useUptime(snap.since);
  const status = String(snap.status);
  const servers = snap.servers ?? [];
  const lastLatency = latency.length ? latency[latency.length - 1] : snap.latencyMs;
  const pState = powerState(status);
  const dotTone = pState === "on" ? "ok" : pState === "warn" ? "warn" : pState === "err" ? "err" : pState === "busy" ? "busy" : undefined;

  return (
    <div className={css.page}>
      <div className={css.overviewScope}>
        <div className={css.overviewStatus}>
          <span className={css.statusDot} data-tone={dotTone} aria-hidden="true" />
          <span>{t(`status.${status}`)}</span>
          {isConnected(status) && <span className={css.count}>{uptime}</span>}
        </div>
        <div className={css.overviewRoute}>{t("overview.route", { servers: servers.length ? servers.join(", ") : "—" })}</div>
      </div>

      <div className={css.panel}>
        <div className={css.panelTitle}>
          <span>{t("overview.latency60")}</span>
          <span className={css.big}>{t("common.ms", { value: lastLatency })}</span>
        </div>
        <Sparkline points={latency} width={680} height={84} />
      </div>

      <div className={css.grid2}>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.queries")}</div>
          <div className={css.big}>{(queries || snap.queries || 0).toLocaleString()}</div>
        </div>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.proxy")}</div>
          {snap.proxy?.running ? (
            <>
              <div className={css.ok}>{snap.proxy.addr}</div>
              <div className={css.dim}>
                {t("proxy.stats.open", { count: proxyStats?.open ?? 0 })} · {t("proxy.stats.lan", { count: proxyStats?.lanClients ?? 0 })}
              </div>
            </>
          ) : (
            <span className={css.dim}>{t("common.off")}</span>
          )}
        </div>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.dnsserver")}</div>
          {snap.dnsServer?.running ? (
            <>
              {(snap.dnsServer.addrs ?? []).map((a) => (
                <div key={a} className={css.ok}>{a}</div>
              ))}
              <div className={css.dim}>{t("overview.dnsDevices", { count: dnsStats?.clients10m ?? 0 })}</div>
            </>
          ) : (
            <span className={css.dim}>{t("common.off")}</span>
          )}
        </div>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.fakesni")}</div>
          {snap.fakeSni?.active ? (
            <div className={css.ok}>{t("overview.fakesniDomains", { count: snap.fakeSni.domains })}</div>
          ) : (
            <span className={css.dim}>{t("common.off")}</span>
          )}
        </div>
        <div className={css.panel} style={{ gridColumn: "1 / -1" }}>
          <div className={css.panelTitle}>
            <span>{t("overview.inUse")}</span>
            <span className={snap.dpi?.running ? css.ok : css.dim}>
              {t("simple.dpi")}: {snap.dpi?.running ? (snap.dpi.preset || t("common.on")) : t("common.off")}
            </span>
          </div>
          {servers.length === 0 ? (
            <span className={css.dim}>—</span>
          ) : (
            <div className={css.serverList}>
              {servers.map((s, i) => (
                <div key={s + i} className={css.serverRow}>
                  <span className={css.statusDot} data-tone={i === 0 ? "ok" : undefined} aria-hidden="true" />
                  <span className={i === 0 ? css.ok : undefined}>{s}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
