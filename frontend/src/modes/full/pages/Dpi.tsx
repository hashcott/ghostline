import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Service, type DPIInfo, type ProbeResult } from "../../../app/api";
import { useGhost } from "../../../app/store";
import { saveSettings } from "../../../app/settings";
import { describeError, tCode } from "../../../i18n";
import { useStrategyName } from "../../../app/strategies";
import { Toggle } from "../../../components/neon/Toggle";
import { NumberField } from "../../../components/neon/NumberField";
import { Chip } from "../../../components/neon/Chip";
import css from "../full.module.css";

// entries counts domains in blacklist text the way Go does: one per line,
// blank lines and # comments skipped.
const entries = (text: string) => text.split("\n").filter((l) => l.trim() && !l.trim().startsWith("#")).length;

const domainSet = (text: string) =>
  new Set(
    text
      .split("\n")
      .map((l) => l.trim().toLowerCase())
      .filter((l) => l && !l.startsWith("#")),
  );

const toggleGroupDomains = (text: string, domains: string[], active: boolean): string => {
  const rawLines = text.split("\n");
  const target = new Set(domains.map((d) => d.toLowerCase()));
  if (active) {
    const kept = rawLines.filter((l) => {
      const trimmed = l.trim();
      return trimmed !== "" && !target.has(trimmed.toLowerCase());
    });
    return kept.length > 0 ? kept.join("\n") + "\n" : "";
  }
  const existing = domainSet(text);
  const kept = rawLines.filter((l) => l.trim() !== "");
  const toAdd = domains.filter((d) => !existing.has(d.toLowerCase()));
  const combined = [...kept, ...toAdd];
  return combined.length > 0 ? combined.join("\n") + "\n" : "";
};

// GoodbyeDPI's numbered modes are not autotune steps, so the engine does not
// list them; they stay selectable here.
const GOODBYE_MODES = ["mode1", "mode2", "mode3", "mode4", "mode5", "mode6"];
const ENGINE_NAME: Record<string, string> = { zapret2: "zapret2", goodbyedpi: "GoodbyeDPI", spoofdpi: "SpoofDPI" };
const ENGINE_EXE: Record<string, string> = { zapret2: "winws2.exe", goodbyedpi: "goodbyedpi.exe", spoofdpi: "spoofdpi" };

type Strategy = { id: string; name: Record<string, string> | null };
type Zapret2 = { strategy: string; customArgs: string; autoHostlist: boolean };
type SpoofDPI = { strategy: string; customArgs: string };
type DomainGroup = { id: string; name: Record<string, string> | null; domains: string[] };

export function Dpi() {
  const { t, i18n } = useTranslation();
  const settings = useGhost((s) => s.settings);
  const snap = useGhost((s) => s.snapshot);
  const autotune = useGhost((s) => s.autotune);
  const dpi = settings?.dpi;
  // The engines this OS has come from the backend; the buttons wait for
  // them so no engine flashes up that this OS lacks.
  const [info, setInfo] = useState<DPIInfo | null>(null);
  const available = (info?.engines ?? []).map((e) => e.id);
  // Settings from before zapret2 have no engine: they are GoodbyeDPI's. A
  // backup from another OS may name an engine this one lacks: the backend
  // runs its first engine then, and so does the page.
  const wanted: string = dpi?.engine || "goodbyedpi";
  const engine: string = info && available.length > 0 && !available.includes(wanted) ? available[0] : wanted;
  const z: Zapret2 = dpi?.zapret2 ?? { strategy: "", customArgs: "", autoHostlist: false };
  const sp: SpoofDPI = (dpi as any)?.spoofdpi ?? { strategy: "", customArgs: "" };
  const isZ = engine === "zapret2";
  const isSpoof = engine === "spoofdpi";
  const scopeLocked = !!(info as any)?.scopeLocked;
  const hasAutoHostlist = (info as any)?.hasAutoHostlist !== false;
  const groups = ((info as any)?.groups ?? []) as DomainGroup[];
  const hideEnginePicker = scopeLocked && available.length <= 1;
  const strategy = (isZ ? z.strategy : isSpoof ? sp.strategy : dpi?.preset) ?? "";
  const customArgs = (isZ ? z.customArgs : isSpoof ? sp.customArgs : dpi?.customArgs) ?? "";
  const effectiveScope = scopeLocked ? "blacklist" : (dpi?.scope ?? "all");
  const autoOn = hasAutoHostlist && isZ && effectiveScope === "blacklist" && z.autoHostlist;
  const [custom, setCustom] = useState(customArgs);
  // Custom with no args yet is only picked here, not saved: saving restarts
  // a running engine, which would then have nothing to run. It is saved
  // with its first args.
  const [pickedCustom, setPickedCustom] = useState(false);
  const shownStrategy = pickedCustom ? "custom" : strategy;
  const [loaded, setLoaded] = useState<{ engine: string; list: Strategy[] }>({ engine: "", list: [] });
  const [autoSites, setAutoSites] = useState<string[]>([]);
  const [engineDir, setEngineDir] = useState("");
  const runningName = useStrategyName(snap.dpi?.engine || engine, snap.dpi?.preset);
  const tuneName = useStrategyName(autotune?.engine || engine, autotune?.preset);
  const [error, setError] = useState<string | null>(null);
  const [shown, setShown] = useState<{ engine: string; args: string[] }>({ engine: "", args: [] });
  const [probe, setProbe] = useState<ProbeResult[]>([]);
  const [probing, setProbing] = useState(false);
  const [probeError, setProbeError] = useState<string | null>(null);
  // saved: the blacklist file as stored; draft: the editor text. newList is
  // true while a first list is being written: scope switches to blacklist
  // only once it is saved.
  const [saved, setSaved] = useState("");
  const [draft, setDraft] = useState("");
  const [listLoaded, setListLoaded] = useState(false);
  const [savingList, setSavingList] = useState(false);
  const savingListRef = useRef(false);
  const [newList, setNewList] = useState(false);
  const [listNote, setListNote] = useState<string | null>(null);
  const [sites, setSites] = useState((settings?.probeSites ?? []).join("\n"));

  useEffect(() => {
    if (!dpi) return;
    Service.PreviewDPIArgs(engine, strategy, customArgs, effectiveScope, autoOn)
      .then((a) => setShown({ engine, args: a ?? [] }))
      .catch(() => setShown({ engine, args: [] }));
  }, [engine, strategy, customArgs, effectiveScope, autoOn]);
  useEffect(() => {
    setCustom(customArgs);
    Service.DPIStrategies(engine)
      .then((l) => setLoaded({ engine, list: (l ?? []) as Strategy[] }))
      .catch(() => setLoaded({ engine, list: [] }));
  }, [engine]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => setPickedCustom(false), [engine, strategy]);
  useEffect(() => {
    if (!autoOn) return;
    Service.GetDPIAutoHostlist()
      .then((l) => setAutoSites(l ?? []))
      .catch(() => setAutoSites([]));
  }, [autoOn, snap.dpi?.running]);
  useEffect(() => {
    if (!dpi) return;
    Service.DPIInfo()
      .then((i) => setInfo(i ?? null))
      .catch(() => setInfo(null));
  }, [!!dpi]); // eslint-disable-line react-hooks/exhaustive-deps
  // A result only holds for the setup it was measured with.
  useEffect(() => setProbe([]), [engine, strategy, customArgs, dpi?.enabled, dpi?.scope, snap.status]);
  const fallback = !!snap.dpi?.fallback;
  useEffect(() => {
    if (!fallback) return;
    Service.DPIEngineDir("zapret2")
      .then((d) => setEngineDir(d ?? ""))
      .catch(() => setEngineDir(""));
  }, [fallback]);
  useEffect(() => {
    Service.GetDPIBlacklist()
      .then((b) => {
        setSaved(b ?? "");
        setDraft((d) => d || (b ?? "")); // keep what was typed meanwhile
      })
      .catch(() => {})
      .finally(() => setListLoaded(true));
  }, []);

  if (!settings || !dpi) return null;

  const save = async (patch: Parameters<typeof saveSettings>[0]) => setError(await saveSettings(patch));
  const running = snap.dpi?.running;
  const tun = (snap.dpi as any)?.tun as string | undefined;
  const routes = ((snap.dpi as any)?.routes as number | undefined) ?? 0;
  const dpiError = (snap.dpi as any)?.error as { code?: string; params?: Record<string, unknown> } | null | undefined;
  const canRetryDpiError = dpiError?.code === "DPI_ENGINE_CRASHED" || dpiError?.code === "DPI_ROUTE_FAILED";
  const setEnabled = (on: boolean) => {
    const s = useGhost.getState().settings;
    if (s) useGhost.getState().setSettings({ ...s, dpi: { ...s.dpi, enabled: on } });
  };
  const setZ = (patch: Partial<Zapret2>) => save((s) => ({ ...s, dpi: { ...s.dpi, zapret2: { ...z, ...patch } } }));
  const setSp = (patch: Partial<SpoofDPI>) =>
    save((s) => ({ ...s, dpi: { ...s.dpi, spoofdpi: { ...sp, ...patch } } } as any));
  const setStrategy = (v: string) => {
    setPickedCustom(v === "custom" && !customArgs.trim());
    if (v === "custom" && !customArgs.trim()) return;
    if (isZ) void setZ({ strategy: v });
    else if (isSpoof) void setSp({ strategy: v });
    else void save((s) => ({ ...s, dpi: { ...s.dpi, preset: v } }));
  };
  const saveCustom = () => {
    if (!custom.trim()) {
      setCustom(customArgs);
      return;
    }
    if (isZ) void setZ({ strategy: "custom", customArgs: custom });
    else if (isSpoof) void setSp({ strategy: "custom", customArgs: custom });
    else void save((s) => ({ ...s, dpi: { ...s.dpi, preset: "custom", customArgs: custom } }));
  };
  const pickEngine = (e: string) => {
    setError(null);
    // Choosing by hand means the user knows both engines: the hint is done.
    if (e !== engine) void save((s) => ({ ...s, dpi: { ...s.dpi, engine: e, hideEngineHint: true } }));
  };
  const saveAutoSites = (list: string[]) => {
    setAutoSites(list);
    Service.SaveDPIAutoHostlist(list).catch((e) => setError(describeError(e)));
  };
  // Results for the engine just left are dropped, so a switch never shows
  // one engine's args or strategies under the other's name.
  const strategies = loaded.engine === engine ? loaded.list : [];
  const preview = shown.engine === engine ? shown.args : [];
  const nameOf = (st: Strategy) => st.name?.[i18n.language] || st.name?.en || st.id;
  const options: { id: string; label: string }[] = [
    ...strategies.map((st) => ({ id: st.id, label: nameOf(st) })),
    ...(engine === "goodbyedpi" ? GOODBYE_MODES.map((m) => ({ id: m, label: t(`dpi.presets.${m}`) })) : []),
    { id: "custom", label: t("dpi.presets.custom") },
  ];
  if (strategy && !options.some((o) => o.id === strategy))
    options.unshift({ id: strategy, label: loaded.engine === engine ? t(`dpi.presets.${strategy}`, strategy) : "…" });
  const runningEngine = snap.dpi?.engine || engine;
  const suggested = () => (settings.probeSites ?? []).map((s) => s + "\n").join("");
  const showList = scopeLocked || dpi.scope === "blacklist" || newList;
  const currentDomains = domainSet(draft);
  const isGroupActive = (g: DomainGroup) => g.domains.length > 0 && g.domains.every((d) => currentDomains.has(d.toLowerCase()));
  const groupLabel = (g: DomainGroup) => g.name?.[i18n.language] || g.name?.en || t(`dpi.groups.${g.id}`, g.id);
  const savedListNote = () =>
    !running
      ? t("dpi.blacklistSaved")
      : runningEngine === "zapret2"
        ? t("dpi.blacklistSavedReload")
        : runningEngine === "goodbyedpi"
          ? t("dpi.blacklistSavedRestart", { engine: ENGINE_NAME[runningEngine] })
          : t("dpi.blacklistSaved");
  const toggleGroup = async (g: DomainGroup) => {
    if (savingListRef.current) return;
    savingListRef.current = true;
    setSavingList(true);
    setListNote(null);
    const next = toggleGroupDomains(draft, g.domains, isGroupActive(g));
    try {
      await Service.SaveDPIBlacklist(next);
      setError(null);
      setDraft(next);
      setSaved(next);
      setListNote(savedListNote());
    } catch (e) {
      setError(describeError(e));
    } finally {
      savingListRef.current = false;
      setSavingList(false);
    }
  };
  const pickScope = (sc: "all" | "blacklist") => {
    setError(null);
    setListNote(null);
    if (sc === "all") {
      setNewList(false);
      if (dpi.scope !== "all") void save((s) => ({ ...s, dpi: { ...s.dpi, scope: "all" } }));
      return;
    }
    if (dpi.scope === "blacklist") return;
    if (entries(saved) > 0) {
      void save((s) => ({ ...s, dpi: { ...s.dpi, scope: "blacklist" } }));
      return;
    }
    if (entries(draft) === 0) setDraft(suggested());
    setNewList(true);
  };
  const saveList = async () => {
    if (savingListRef.current) return;
    setListNote(null);
    if (!scopeLocked && entries(draft) === 0) {
      setError(tCode("errors.DPI_BLACKLIST_EMPTY.message"));
      return;
    }
    savingListRef.current = true;
    setSavingList(true);
    try {
      await Service.SaveDPIBlacklist(draft);
      setError(null);
      setSaved(draft);
      if (newList) {
        setNewList(false);
        await save((s) => ({ ...s, dpi: { ...s.dpi, scope: "blacklist" } }));
      }
      setListNote(savedListNote());
    } catch (e) {
      setError(describeError(e));
    } finally {
      savingListRef.current = false;
      setSavingList(false);
    }
  };
  const cancelList = () => {
    setError(null);
    setListNote(null);
    setNewList(false);
    setDraft(scopeLocked ? saved : entries(saved) > 0 ? saved : suggested());
  };
  const runProbe = async () => {
    setProbing(true);
    setProbeError(null);
    try {
      setProbe((await Service.ProbeNow()) ?? []);
    } catch (e) {
      setProbeError(describeError(e));
    } finally {
      setProbing(false);
    }
  };
  const toggleDPI = (on: boolean) => {
    setError(null);
    setEnabled(on);
    Service.SetDPIEnabled(on).catch((e) => {
      setEnabled(!on);
      setError(describeError(e));
    });
  };

  return (
    <div className={css.page}>
      <div className={css.head}>{t("dpi.title")}</div>
      <div className={css.dim}>{t("dpi.legalNote")}</div>

      {/* What it does and whether it works, side by side. */}
      <div className={css.grid2}>
        <div className={css.panel}>
          <div className={css.panelTitle}>
            <span>{t("dpi.engineTitle")}</span>
            <Toggle label={t("dpi.engineTitle")} checked={dpi.enabled} onChange={toggleDPI} />
          </div>
          {running ? (
            <div className={css.ok}>● {t("log.DPI_STARTED", { engine: ENGINE_NAME[runningEngine] ?? runningEngine, preset: runningName })}</div>
          ) : dpiError?.code ? null : dpi.enabled ? (
            <div className={css.dim}>○ {t(snap.status === "protected" || snap.status === "degraded" ? "dpi.starting" : "dpi.waiting")}</div>
          ) : null}
          {running && tun && <div className={css.dim}>{t("dpi.tunStatus", { tun, count: routes })}</div>}
          {dpiError?.code && (
            <div className={dpiError.code === "DPI_VPN_ACTIVE" ? css.warn : css.bad}>
              <div>⚠ {tCode(`errors.${dpiError.code}.message`, dpiError.params ?? undefined)}</div>
              {canRetryDpiError && (
                <Chip
                  onClick={() => {
                    setError(null);
                    void Service.RetryDPI().catch((e) => setError(describeError(e)));
                  }}
                >
                  {t("dpi.retry")}
                </Chip>
              )}
            </div>
          )}
          {fallback && info?.avExclusions !== false && (
            <div className={css.bad}>
              <div>⚠ {t("dpi.fallback.text", { dir: engineDir })}</div>
              <Chip onClick={() => void Service.RetryZapret2().catch((e) => setError(describeError(e)))}>{t("dpi.fallback.retry")}</Chip>
            </div>
          )}
          <div className={css.setting}>
            <span>{t("dpi.preset")}</span>
            <span className={css.row}>
              <select aria-label="preset" value={shownStrategy} onChange={(e) => setStrategy(e.target.value)}>
                {options.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.label}
                  </option>
                ))}
              </select>
              {autotune?.running ? (
                <Chip onClick={() => void Service.CancelAutotune()}>{t("simple.autotuning", { preset: tuneName, index: autotune.index, total: autotune.total })}</Chip>
              ) : (
                <Chip onClick={() => void Service.StartAutotune()}>{t("dpi.autotune")}</Chip>
              )}
            </span>
          </div>
          {shownStrategy === "custom" && (
            <div className={css.setting}>
              <span>{t("dpi.customArgs")}</span>
              <input
                aria-label={t("dpi.customArgs")}
                style={{ flex: 1 }}
                value={custom}
                onChange={(e) => setCustom(e.target.value)}
                onBlur={saveCustom}
              />
            </div>
          )}
          {!scopeLocked && (
            <div className={css.setting}>
              <span>{t("dpi.scope")}</span>
              <span className={css.row}>
                <Chip active={!showList} onClick={() => pickScope("all")}>
                  {t("dpi.scopeAll")}
                </Chip>
                <Chip active={showList} onClick={() => pickScope("blacklist")}>
                  {entries(saved) > 0 ? `${t("dpi.scopeBlacklist")} (${entries(saved)})` : t("dpi.scopeBlacklist")}
                </Chip>
              </span>
            </div>
          )}
          {scopeLocked && groups.length > 0 && (
            <div className={css.setting}>
              <span>{t("dpi.groups.label")}</span>
              <span className={css.row}>
                {groups.map((g) => (
                  <Chip key={g.id} active={isGroupActive(g)} disabled={savingList} onClick={() => void toggleGroup(g)}>
                    {groupLabel(g)}
                  </Chip>
                ))}
              </span>
            </div>
          )}
          {scopeLocked && dpi.enabled && listLoaded && entries(saved) === 0 && (
            <div className={css.warn}>ⓘ {t("dpi.emptyListHint")}</div>
          )}
          {showList && (
            <div className={css.blacklist}>
              <textarea
                aria-label={t("dpi.blacklistTitle")}
                placeholder={t("dpi.blacklistTitle")}
                title={t("dpi.blacklistTitle")}
                style={{ width: "100%", minHeight: 96 }}
                value={draft}
                onChange={(e) => {
                  setDraft(e.target.value);
                  setListNote(null);
                }}
                spellCheck={false}
              />
              <div className={css.row}>
                <Chip onClick={() => void saveList()} disabled={savingList || (!newList && draft === saved)}>
                  {t("common.save")}
                </Chip>
                <Chip onClick={cancelList} disabled={savingList || (!newList && draft === saved)}>
                  {t("common.cancel")}
                </Chip>
                {newList && <span className={css.dim}>{t("dpi.blacklistSuggested")}</span>}
                {listNote && <span className={css.ok}>✓ {listNote}</span>}
              </div>
            </div>
          )}
          {hasAutoHostlist && isZ && showList && !newList && (
            <div className={css.blacklist}>
              <div className={css.setting}>
                <span>{t("dpi.autoHostlist.label")}</span>
                <Toggle label={t("dpi.autoHostlist.label")} checked={z.autoHostlist} onChange={(v) => void setZ({ autoHostlist: v })} />
              </div>
              {autoOn &&
                (autoSites.length === 0 ? (
                  <div className={css.dim}>{t("dpi.autoHostlist.empty")}</div>
                ) : (
                  <>
                    {autoSites.map((d) => (
                      <div key={d} className={css.setting}>
                        <span>{d}</span>
                        <Chip label={t("dpi.autoHostlist.removeOne", { domain: d })} onClick={() => saveAutoSites(autoSites.filter((x) => x !== d))}>
                          ✕
                        </Chip>
                      </div>
                    ))}
                    <Chip onClick={() => saveAutoSites([])}>{t("dpi.autoHostlist.clear")}</Chip>
                  </>
                ))}
            </div>
          )}
          {error && <div className={css.bad}>{error}</div>}
          {autotune && !autotune.running && autotune.error && <div className={css.bad}>{tCode(`errors.${autotune.error.code}.message`)}</div>}
          {autotune && !autotune.running && !autotune.error && autotune.preset && (
            <div className={css.ok}>{t("dpi.autotuneDone", { preset: tuneName, engine: ENGINE_NAME[autotune.engine] ?? autotune.engine })}</div>
          )}
        </div>

        <div className={css.panel}>
          <div className={css.panelTitle}>
            <span>{t("dpi.probeSites")}</span>
            <Chip disabled={probing} onClick={() => void runProbe()}>
              {t(probing ? "dpi.probing" : probe.length > 0 ? "dpi.probeAgain" : "dpi.probeNow")}
            </Chip>
          </div>
          {(settings.probeSites ?? []).map((site) => {
            const r = probe.find((p) => p.site === site);
            // Not tested here yet, but the check after connecting found it blocked.
            const blocked = !r && (snap.blockedSites ?? []).includes(site);
            return (
              <div key={site} className={css.setting}>
                <span>{site}</span>
                <span className={r ? (r.stage === "ok" ? css.ok : css.bad) : blocked ? css.warn : css.dim}>
                  {r ? t(`dpi.stage.${r.stage}`) : t(blocked ? "dpi.probeBlocked" : "dpi.probeNone")}
                </span>
              </div>
            );
          })}
          {probeError && <div className={css.bad}>{probeError}</div>}
          <details className={css.passRule}>
            <summary>{t("dpi.probeEdit")}</summary>
            <textarea
              aria-label={t("dpi.probeSites")}
              style={{ width: "100%", minHeight: 60, marginTop: 6 }}
              value={sites}
              onChange={(e) => setSites(e.target.value)}
              onBlur={() => void save((s) => ({ ...s, probeSites: sites.split(/\s+/).filter(Boolean) }))}
            />
          </details>
        </div>
      </div>

      {/* Rarely changed: which engine runs, and DNS fragmenting. */}
      <div className={css.grid2}>
        <div className={css.panel}>
          {!hideEnginePicker ? (
            <>
              <div className={css.panelTitle}>
                <span>{t("dpi.engine.label")}</span>
              </div>
              <span className={css.row}>
                {available.map((e) => (
                  <Chip key={e} active={engine === e} onClick={() => pickEngine(e)} title={t(`dpi.engine.${e}Desc`)}>
                    {t(`dpi.engine.${e}`)}
                  </Chip>
                ))}
              </span>
            </>
          ) : (
            <div className={css.panelTitle}>
              <span>{t("dpi.preview")}</span>
            </div>
          )}
          {info?.mechanism && <div className={css.dim}>{t("dpi.mechanism", { mechanism: info.mechanism })}</div>}
          {!hideEnginePicker && !isZ && !isSpoof && (!info || available.includes("zapret2")) && !dpi.hideEngineHint && (
            <div className={css.row}>
              <span className={css.dim}>ⓘ {t("dpi.engineHint.text")}</span>
              <Chip onClick={() => pickEngine("zapret2")}>{t("dpi.engineHint.try")}</Chip>
              <Chip onClick={() => void save((s) => ({ ...s, dpi: { ...s.dpi, hideEngineHint: true } }))}>{t("dpi.engineHint.dismiss")}</Chip>
            </div>
          )}
          <div className={css.code} aria-label={t("dpi.preview")}>
            {info?.engines?.find((e) => e.id === engine)?.exe ?? ENGINE_EXE[engine]} {preview.join(" ")}
          </div>
        </div>

        <div className={css.panel}>
          <div className={css.panelTitle}>
            <span>{t("dpi.fragment")}</span>
            <Toggle label={t("dpi.fragment")} checked={settings.fragmentDns.enabled} onChange={(v) => void save((s) => ({ ...s, fragmentDns: { ...s.fragmentDns, enabled: v } }))} />
          </div>
          <div className={css.setting}>
            <span>{t("dpi.chunks")}</span>
            <NumberField label={t("dpi.chunks")} min={2} max={20} value={settings.fragmentDns.chunks}
              onCommit={(chunks) => void save((s) => ({ ...s, fragmentDns: { ...s.fragmentDns, chunks } }))} />
          </div>
          <div className={css.setting}>
            <span>{t("dpi.delay")}</span>
            <NumberField label={t("dpi.delay")} min={0} max={200} value={settings.fragmentDns.delayMs}
              onCommit={(delayMs) => void save((s) => ({ ...s, fragmentDns: { ...s.fragmentDns, delayMs } }))} />
          </div>
          {dpi.enabled && <div className={css.dim}>{t("dpi.redundant")}</div>}
          <div className={css.dim}>{t("dpi.webFragmentNote")}</div>
        </div>
      </div>
    </div>
  );
}
