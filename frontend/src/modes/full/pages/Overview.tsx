import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useGhost } from "../../../app/store";
import { isConnected } from "../../../app/format";
import { Sparkline } from "../../../components/neon/Sparkline";
import { SiteBanner } from "../Sites";
import css from "../full.module.css";

export function Overview() {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const latency = useGhost((s) => s.latency);
  const queries = useGhost((s) => s.queries);
  const proxyStats = useGhost((s) => s.proxyStats);
  const dnsStats = useGhost((s) => s.dnsStats);
  const certs = useGhost((s) => s.info?.certs !== false);
  const connected = isConnected(String(snap.status));
  const servers = snap.servers ?? [];

  return (
    <div className={css.page}>
      <SiteBanner />
      <div className={css.panel}>
        <div className={css.panelTitle}>
          <span>{t("overview.latency60")}</span>
          <span className={css.big}>{connected ? t("common.ms", { value: latency.length ? latency[latency.length - 1] : snap.latencyMs }) : "—"}</span>
        </div>
        <Sparkline points={latency} width={600} height={130} unit="ms" />
      </div>
      <div className={css.grid2}>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.inUse")}</div>
          {servers.length === 0 && <div className={css.dim}>—</div>}
          {servers.map((s, i) => (
            <div key={s + i} className={css.ok}>{s}</div>
          ))}
          <div className={css.setting}>
            <span>{t("overview.queries")}</span>
            <span>{(queries || snap.queries || 0).toLocaleString()}</span>
          </div>
        </div>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("overview.services")}</div>
          <Service label={t("overview.proxy")}>
            {snap.proxy?.running && (
              <>
                <div className={css.ok}>{snap.proxy.addr}</div>
                <div className={css.dim}>
                  {t("proxy.stats.open", { count: proxyStats?.open ?? 0 })} · {t("proxy.stats.lan", { count: proxyStats?.lanClients ?? 0 })}
                </div>
              </>
            )}
          </Service>
          {certs && (
            <>
              <Service label={t("overview.dnsserver")}>
                {snap.dnsServer?.running && (
                  <>
                    {(snap.dnsServer.addrs ?? []).map((a) => (
                      <div key={a} className={css.ok}>{a}</div>
                    ))}
                    <div className={css.dim}>{t("overview.dnsDevices", { count: dnsStats?.clients10m ?? 0 })}</div>
                  </>
                )}
              </Service>
              <Service label={t("overview.fakesni")}>
                {snap.fakeSni?.active && <div className={css.ok}>{t("overview.fakesniDomains", { count: snap.fakeSni.domains })}</div>}
              </Service>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

/** Service is one optional service: what it is doing, or "off". */
function Service({ label, children }: { label: string; children: ReactNode }) {
  const { t } = useTranslation();
  return (
    <div className={css.setting}>
      <span>{label}</span>
      <div className={css.serviceState}>{children || <span className={css.dim}>{t("common.off")}</span>}</div>
    </div>
  );
}
