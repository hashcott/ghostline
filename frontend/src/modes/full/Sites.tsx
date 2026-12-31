import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Service } from "../../app/api";
import { useGhost } from "../../app/store";
import { isConnected } from "../../app/format";
import { cannotOpen, closeFix, fixSite, fixWorked, hostOf, refreshSettings, retryFix } from "../../app/sites";
import { Banner } from "../../components/neon/Banner";
import { Chip } from "../../components/neon/Chip";
import { SendResult } from "../../components/SendResult";
import { describeError } from "../../i18n";
import css from "./full.module.css";
import own from "./Sites.module.css";

const ignore = () => {}; // the panel on the DPI page shows why it failed

const ADD_ID = "add-site";

/** openSites shows the DPI page with the field for adding a site focused. */
export function openSites() {
  useGhost.getState().setPage("dpi");
  requestAnimationFrame(() => document.getElementById(ADD_ID)?.focus());
}

/** SiteBanner tells Overview about a site that does not open, and nothing else. */
export function SiteBanner() {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const setPage = useGhost((s) => s.setPage);
  const dismissed = useGhost((s) => s.bannerDismissed);
  const dismiss = useGhost((s) => s.dismissBanner);
  if (!isConnected(String(snap.status))) return null;
  const details = { label: t("common.details"), onClick: () => setPage("dpi") };
  const fix = snap.fix;
  if (fix?.site && !fix.outcome)
    return (
      <Banner tone="warn" actions={[{ label: t("common.cancel"), onClick: closeFix }, details]}>
        {fix.site}: {t(`fix.step.${fix.step}`)}
        {fix.total ? ` ${fix.index}/${fix.total}` : ""}…
      </Banner>
    );
  if (fix?.site) {
    const text = `${fix.site}: ${t(`fix.outcome.${fix.outcome}.title`)}. ${t(`fix.outcome.${fix.outcome}.text`)}`;
    if (fixWorked(fix.outcome)) return <Banner tone="ok" actions={[{ label: t("fix.done"), onClick: closeFix, primary: true }]}>✓ {text}</Banner>;
    const again = { label: t(fix.outcome === "off" ? "fix.enable" : "common.retry"), onClick: () => void retryFix(fix.site, fix.outcome).catch(ignore), primary: true };
    return <Banner tone="err" actions={[...(fix.outcome === "rule" ? [] : [again]), { label: t("common.close"), onClick: closeFix }, details]}>{text}</Banner>;
  }
  const blocked = snap.blockedSites ?? [];
  if (!blocked.length || dismissed) return null;
  return (
    <Banner
      tone="warn"
      actions={[
        { label: t("fix.fix"), onClick: () => void fixSite(blocked[0]).catch(ignore), primary: true },
        details,
        { label: t("common.dismiss"), onClick: () => dismiss(true) },
      ]}
    >
      {cannotOpen(t, blocked)}
    </Banner>
  );
}

/** Sites lists the sites Ghostline watches, with a way to add, fix and remove one. */
export function Sites() {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const watched = useGhost((s) => s.settings?.probeSites) ?? [];
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [checking, setChecking] = useState(false);
  const fix = snap.fix;
  const running = fix?.site && !fix.outcome ? fix.site : "";
  const busy = !!running || checking || !isConnected(String(snap.status));
  const attempt = (p: Promise<unknown>) => {
    setError("");
    return p.catch((e) => setError(describeError(e)));
  };
  const recheck = async () => {
    setChecking(true);
    await attempt(Service.RecheckSites());
    setChecking(false);
  };
  const add = () => {
    const host = hostOf(text);
    if (!host) return setError(t("fix.invalid"));
    void attempt(fixSite(host).then(() => setText("")));
  };
  const hosts = running && !watched.includes(running) ? [...watched, running] : watched;
  return (
    <div className={css.panel}>
      <div className={css.panelTitle}>
        <span>{t("fix.sites")}</span>
        <Chip disabled={busy || hosts.length === 0} onClick={() => void recheck()}>
          {t(checking ? "dpi.probing" : "fix.recheck")}
        </Chip>
      </div>
      <form
        className={own.add}
        onSubmit={(e) => {
          e.preventDefault();
          add();
        }}
      >
        <input
          id={ADD_ID}
          aria-label={t("fix.placeholder")}
          placeholder={t("fix.placeholder")}
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            setError("");
          }}
        />
        <Chip submit disabled={busy || !text.trim()}>
          {t("fix.submit")}
        </Chip>
      </form>
      {error && <div className={css.bad} role="alert">{error}</div>}
      <ul className={own.list}>
        {hosts.map((host) => {
          const st = (snap.sites ?? []).find((s) => s.host === host);
          const state = st?.state ?? "none";
          const run = running === host;
          const good = state === "ok" || state === "moved";
          return (
            <li key={host}>
              <div className={own.what}>
                <div className={own.host} title={host}>{host}</div>
                <div role={run ? "status" : undefined} className={run ? css.busy : checking || state === "none" ? css.dim : good ? css.ok : css.bad}>
                  {run
                    ? `› ${t(`fix.step.${fix!.step}`)}${fix!.total ? ` ${fix!.index}/${fix!.total}` : ""}…`
                    : checking
                      ? t("dpi.probing")
                      : `${state === "none" ? "" : good ? "✓ " : "✕ "}${t(`fix.state.${state}`, { addr: st?.addr })}`}
                </div>
              </div>
              {run ? (
                <Chip onClick={closeFix}>{t("common.cancel")}</Chip>
              ) : (
                !good && state !== "none" && state !== "rule" && (
                  <Chip disabled={busy} onClick={() => void attempt(retryFix(host, state))}>
                    {t(state === "bad" ? "fix.fix" : state === "off" ? "fix.enable" : "common.retry")}
                  </Chip>
                )
              )}
              <button className={own.x} aria-label={t("fix.remove", { site: host })} title={t("fix.remove", { site: host })} disabled={run}
                onClick={() => void attempt(Service.RemoveSite(host).then(refreshSettings))}>
                ×
              </button>
            </li>
          );
        })}
      </ul>
      <div className={css.row}>
        <span className={css.dim} style={{ flex: 1 }}>{t("fix.note")}</span>
        <SendResult />
      </div>
    </div>
  );
}
