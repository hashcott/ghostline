import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Browser } from "@wailsio/runtime";
import { Service, type Adapter, type Cert, type InstallInfo } from "../../../app/api";
import { useGhost } from "../../../app/store";
import { useUpdate } from "../../../app/format";
import { refreshSettings, saveSettings } from "../../../app/settings";
import { describeError, initI18n, LANG_LABEL, LANGS } from "../../../i18n";
import { Toggle } from "../../../components/neon/Toggle";
import { NumberField } from "../../../components/neon/NumberField";
import { Chip } from "../../../components/neon/Chip";
import { openSites } from "../Sites";
import css from "../full.module.css";
import { Backup } from "./settings/Backup";
import { Dialog } from "../Dialog";
import { UpdateAction } from "../../../components/UpdateAction";
import { openIssueForm } from "../../../app/report";
import { DONATE_URL } from "../../../brand";

export function Settings() {
  const { t } = useTranslation();
  const settings = useGhost((s) => s.settings);
  const snap = useGhost((s) => s.snapshot);
  const info = useGhost((s) => s.info);
  const certsEnabled = info?.certs !== false;
  const runningBeta = (info?.version ?? "").includes("-");
  const [error, setError] = useState<string | null>(null);
  const [note, setNote] = useState<{ text: string } | null>(null); // a new object each time restarts the timer
  const upd = useUpdate();
  useEffect(() => {
    if (!note) return;
    const id = setTimeout(() => setNote(null), 2500);
    return () => clearTimeout(id);
  }, [note]);
  const [adapters, setAdapters] = useState<Adapter[]>([]);
  const [dnsInfo, setDnsInfo] = useState<{ chain: string; adapterPick: boolean } | null>(null);
  const [bootstrap, setBootstrap] = useState((settings?.bootstrap ?? []).join("\n"));
  const [testDomain, setTestDomain] = useState(settings?.testDomain ?? "");
  const domainCount = new Set(testDomain.toLowerCase().split(/[\s,]+/).filter(Boolean)).size;
  const [confirmService, setConfirmService] = useState<string | null>(null);
  const [confirmUninstall, setConfirmUninstall] = useState(false);
  const [installInfo, setInstallInfo] = useState<InstallInfo | null>(null);
  const [check, setCheck] = useState<{ busy?: boolean; text?: string; error?: boolean } | null>(null);
  const [certs, setCerts] = useState<Cert[]>([]);
  const certsVersion = useGhost((s) => s.certsVersion);
  const removeFailed = useGhost((s) => (s.snapshot.warnings ?? []).some((w) => w.code === "CERT_REMOVE_FAILED"));
  const loadCerts = () => void Service.ListCerts().then((c) => setCerts(c ?? [])).catch(() => setCerts([]));
  useEffect(() => {
    if (!certsEnabled) return;
    loadCerts();
  }, [certsVersion, certsEnabled]);
  const removeAllCerts = () => {
    if (!window.confirm(t("settings.certs.confirmRemoveAll"))) return;
    Service.RemoveAllCerts()
      .then(() => Service.GetSettings())
      .then((s) => {
        if (s) useGhost.getState().setSettings(s);
        loadCerts();
      })
      .catch((e) => setError(describeError(e)));
  };

  const checkUpdate = () => {
    setCheck({ busy: true });
    Service.CheckUpdateNow()
      .then((r) => {
        if (r.newer) {
          useGhost.getState().setUpdate({ tag: r.latest, url: r.url });
          setCheck(null);
        } else setCheck({ text: t("settings.upToDate", { version: r.current }) });
      })
      .catch((e) => setCheck({ text: describeError(e), error: true }));
  };

  useEffect(() => {
    let live = true;
    void Service.ListAdapters().then((a) => live && setAdapters(a ?? []));
    void Service.DNSInfo().then((i) => live && setDnsInfo(i ?? null));
    void Promise.resolve()
      .then(() => Service.ServiceInstall())
      .then((i) => live && setInstallInfo(i ?? null))
      .catch(() => live && setInstallInfo(null));
    return () => {
      live = false;
    };
  }, []);

  if (!settings) return null;
  const save = async (patch: Parameters<typeof saveSettings>[0]) => {
    const err = await saveSettings(patch);
    setError(err);
    setNote(err ? null : { text: t("settings.saved") });
  };

  const busyService = snap.error?.code === "PORT53_BUSY" ? String(snap.error.params?.service ?? "") : "";
  const manual = settings.adapters === "manual";
  const guids = settings.adapterGuids ?? [];

  const toggleRow = (label: string, checked: boolean, patch: (v: boolean) => Parameters<typeof saveSettings>[0], hint?: string) => (
    <div className={css.setting}>
      <span>
        {label}
        {hint && <small> ({hint})</small>}
      </span>
      <Toggle label={label} checked={checked} disabled={!!hint} onChange={(v) => void save(patch(v))} />
    </div>
  );

  return (
    <div className={css.page}>
      <div className={css.grid2}>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("settings.group.general")}</div>
        <div className={css.settingStack}>
          <span>{t("settings.language")}</span>
          <div className={css.row}>
            {LANGS.map((l) => (
              <Chip key={l} active={settings.language === l} onClick={() => void initI18n(l).then(() => save((s) => ({ ...s, language: l }))).then(refreshSettings)}>
                {LANG_LABEL[l]}
              </Chip>
            ))}
          </div>
        </div>
        {toggleRow(t("settings.startWithWindows"), settings.startWithWindows, (v) => (s) => ({ ...s, startWithWindows: v }))}
        {toggleRow(t("settings.autoConnect"), settings.autoConnect, (v) => (s) => ({ ...s, autoConnect: v }))}
        {toggleRow(t("settings.closeToTray"), settings.closeToTray, (v) => (s) => ({ ...s, closeToTray: v }))}
        </div>

        <div className={css.panel}>
          <div className={css.panelTitle}>{t("settings.group.updates")}</div>
          <div className={css.setting}>
            <span>{t("settings.version", { version: info?.version ?? "" })}</span>
            {upd ? (
              <UpdateAction className={css.ok} />
            ) : (
              <Chip disabled={check?.busy} onClick={checkUpdate}>{check?.busy ? t("settings.checking") : t("settings.checkUpdate")}</Chip>
            )}
          </div>
          {!upd && check?.text && <div role="status" className={check.error ? css.bad : css.dim}>{check.text}</div>}
        {toggleRow(t("settings.updateServerList"), settings.updates.updateServerList, (v) => (s) => ({ ...s, updates: { ...s.updates, updateServerList: v } }))}
        {toggleRow(t("settings.checkApp"), settings.updates.checkApp, (v) => (s) => ({ ...s, updates: { ...s.updates, checkApp: v } }))}
        {/* A beta build always gets betas (core betaChannel); the switch shows it. */}
        {toggleRow(t("settings.beta"), runningBeta || !!settings.updates.beta, (v) => (s) => ({ ...s, updates: { ...s.updates, beta: v } }),
          runningBeta ? t("settings.betaRunning") : undefined)}
        </div>
      </div>

      <div className={css.grid2}>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("settings.group.network")}</div>
        {dnsInfo && !dnsInfo.adapterPick && (
          <div className={css.setting}>
            <span>{t("settings.dnsBackend")}</span>
            <span>{dnsInfo.chain}</span>
          </div>
        )}
        {dnsInfo?.adapterPick && (
          <>
          <div className={css.setting}>
            <span>{t("settings.adapters")}</span>
            <span className={css.row}>
              <Chip active={!manual} onClick={() => void save((s) => ({ ...s, adapters: "auto" }))}>{t("common.auto")}</Chip>
              <Chip active={manual} onClick={() => void save((s) => ({ ...s, adapters: "manual" }))}>{t("settings.adaptersManual")}</Chip>
            </span>
          </div>
          {manual &&
            adapters.map((a) => (
              <div key={a.guid} className={css.setting}>
                <span>{a.alias}</span>
                <Toggle
                  label={a.alias}
                  checked={guids.includes(a.guid)}
                  onChange={(v) =>
                    void save((s) => ({ ...s, adapterGuids: v ? [...guids, a.guid] : guids.filter((g) => g !== a.guid) }))
                  }
                />
              </div>
            ))}
          </>
        )}
        <div className={css.setting}>
          <span>{t("settings.maxUpstreams")}</span>
          <NumberField label={t("settings.maxUpstreams")} min={1} max={10} value={settings.maxUpstreams}
            onCommit={(maxUpstreams) => void save((s) => ({ ...s, maxUpstreams }))} />
        </div>
          <div className={css.stack}>
            <span>{t("settings.bootstrap")}</span>
            <textarea
              aria-label={t("settings.bootstrap")}
              rows={3}
              value={bootstrap}
              onChange={(e) => setBootstrap(e.target.value)}
              onBlur={() => {
                const next = bootstrap.split(/\s+/).filter(Boolean);
                if (next.join() !== (settings.bootstrap ?? []).join()) void save((s) => ({ ...s, bootstrap: next }));
              }}
            />
            <div className={css.passRule}>{t("settings.bootstrapHint")}</div>
          </div>
        </div>

        <div className={css.panel}>
          <div className={css.panelTitle}>{t("settings.testDomain")}</div>
          <div className={css.stack}>
            <textarea
              aria-label={t("settings.testDomain")}
              aria-describedby="test-domain-hint"
              rows={3}
              value={testDomain}
              onChange={(e) => setTestDomain(e.target.value)}
              onBlur={() => testDomain !== (settings.testDomain ?? "") && void save((s) => ({ ...s, testDomain }))}
            />
            <div id="test-domain-hint" className={css.passRule}>
              {t("settings.testDomainUse")} {t("settings.testDomainHint")}
            </div>
            {info?.dpi !== false && (
              <div className={css.passRule}>
                {t("settings.testDomainSite")}{" "}
                <button className={css.linkBtn} onClick={openSites}>{t("fix.add")} ›</button>
              </div>
            )}
          </div>
        {domainCount > 2 && (
          <div role="status" className={css.passRuleWarn}>
            {t("settings.testDomainMany", { count: domainCount })}
          </div>
        )}
        </div>
      </div>

      <div className={certsEnabled ? css.grid2 : undefined}>
        <div className={css.panel}>
          <div className={css.panelTitle}>{t("settings.group.rescue")}</div>
          <div className={css.dim}>{t("settings.restoreNote")}</div>
          <div className={css.row} style={{ marginTop: 6 }}>
            <button
              className={css.danger}
              onClick={() =>
                void Service.RestoreDNSNow()
                  .then(() => (setError(null), setNote({ text: t("settings.restored") })))
                  .catch((e) => setError(describeError(e)))
              }
            >
              {t("settings.restoreNow")}
            </button>
            {busyService && (
              <button className={css.danger} style={{ borderColor: "var(--amber)", color: "var(--amber)" }} onClick={() => setConfirmService(busyService)}>
                {t("settings.stopService", { name: busyService })}
              </button>
            )}
            {installInfo?.canUninstall && (
              <button className={css.danger} onClick={() => setConfirmUninstall(true)}>
                {t("settings.uninstallService")}
              </button>
            )}
          </div>
        </div>

        {certsEnabled && (
          <div className={css.panel}>
            <div className={css.panelTitle}>{t("settings.certs.title")}</div>
            {certs.length === 0 && <div className={css.dim}>{t("settings.certs.none")}</div>}
            {certs.map((c) => (
              <div key={c.thumbprint} className={css.setting}>
                <span>{c.subject}</span>
                <span className={css.dim} style={{ whiteSpace: "nowrap" }} title={c.thumbprint}>{t("settings.certs.expires", { date: String(c.notAfter).slice(0, 10) })}</span>
              </div>
            ))}
            <div className={css.row}>
              {certs.length > 0 && <button className={css.danger} onClick={removeAllCerts}>{t("settings.certs.removeAll")}</button>}
              {removeFailed && <Chip onClick={() => void Service.RetryCertRemoval().then(loadCerts).catch((e) => setError(describeError(e)))}>{t("settings.certs.retry")}</Chip>}
            </div>
          </div>
        )}
      </div>

      <Backup />

      {info?.repoUrl && (
        <div className={css.row}>
          <span className={css.dim} style={{ flex: 1 }}>{t("settings.about", { version: info.version, author: info.author })}</span>
          <Chip onClick={() => void openIssueForm()}>{t("settings.report")}</Chip>
          <Chip onClick={() => void Browser.OpenURL(DONATE_URL)}>{t("settings.donate")}</Chip>
          <Chip onClick={() => void Browser.OpenURL(info.repoUrl)}>{t("settings.github")}</Chip>
        </div>
      )}

      {/* Fixed, so a save far down the page is still seen. */}
      {error ? (
        <div className={`${css.toast} ${css.bad}`} role="alert">
          ✕ {error} <button className={css.pin} aria-label={t("common.dismiss")} onClick={() => setError(null)}>✕</button>
        </div>
      ) : (
        note && <div className={`${css.toast} ${css.ok}`} role="status">✓ <span>{note.text}</span></div>
      )}

      {confirmService && (
        <Dialog label={t("settings.stopService", { name: confirmService })} onClose={() => setConfirmService(null)}>
            <div>{t("settings.stopServiceConfirm", { name: confirmService })}</div>
            <div className={css.row}>
              <button
                className={css.danger}
                onClick={() => {
                  void Service.StopConflictingService(confirmService).catch((e) => setError(describeError(e)));
                  setConfirmService(null);
                }}
              >
                {t("common.confirm")}
              </button>
              <Chip onClick={() => setConfirmService(null)}>{t("common.cancel")}</Chip>
            </div>
        </Dialog>
      )}

      {confirmUninstall && (
        <Dialog label={t("settings.uninstallService")} onClose={() => setConfirmUninstall(false)}>
          <div>{t("settings.uninstallServiceConfirm")}</div>
          <div className={css.row}>
            <button
              className={css.danger}
              onClick={() => {
                setConfirmUninstall(false);
                void Service.UninstallService()
                  .then(() => {
                    setError(null);
                    setNote({ text: t("settings.uninstalled") });
                    setInstallInfo((cur) => (cur ? { ...cur, unit: false, canUninstall: false } : cur));
                  })
                  .catch((e) => setError(describeError(e)));
              }}
            >
              {t("common.confirm")}
            </button>
            <Chip onClick={() => setConfirmUninstall(false)}>{t("common.cancel")}</Chip>
          </div>
        </Dialog>
      )}
    </div>
  );
}
