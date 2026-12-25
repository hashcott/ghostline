import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Service, type LineError, type Rule, type RulesView } from "../../../app/api";
import { useGhost } from "../../../app/store";
import { saveSettings } from "../../../app/settings";
import { describeError } from "../../../i18n";
import { Chip } from "../../../components/neon/Chip";
import { RulesTable } from "./RulesTable";
import { RulesText } from "./RulesText";
import { Lists } from "./Lists";
import { explainText, formatRules } from "./rulesFormat";
import css from "../full.module.css";

export function Rules() {
  const { t } = useTranslation();
  const settings = useGhost((s) => s.settings);
  const version = useGhost((s) => s.rulesVersion);
  const [view, setView] = useState<RulesView | null>(null);
  const [tab, setTab] = useState<"table" | "text">("table");
  const [text, setText] = useState("");
  const [savedText, setSavedText] = useState("");
  const [saved, setSaved] = useState(false);
  const [errors, setErrors] = useState<LineError[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [host, setHost] = useState("");
  const [explained, setExplained] = useState<string | null>(null);

  const load = useCallback(() => {
    void Service.GetRules().then((v) => v && setView(v));
  }, []);
  useEffect(load, [load, version]);

  if (!view) return null;
  const rules = view.rules ?? [];
  const lists = view.lists ?? [];
  const upstreams = (settings?.proxy?.upstreams ?? []).map((u) => u.id);

  const saveTable = (next: Rule[]) => {
    setView({ ...view, rules: next });
    Service.SaveRulesTable(next)
      .then((errs) => {
        if (errs && errs.length) {
          setError(errs.map((e) => t("rules.lineError", { line: e.line, msg: e.msg })).join(" · "));
          load();
        } else setError(null);
      })
      .catch((e) => {
        setError(describeError(e));
        load(); // show what is really saved
      });
  };

  const dirty = tab === "text" && text !== savedText;
  const showTable = () => {
    if (dirty && !window.confirm(t("rules.discardConfirm"))) return;
    setTab("table");
  };
  const showText = () => {
    if (tab === "text") return; // a second click must not wipe the edits
    setText(formatRules(rules));
    setSavedText(formatRules(rules));
    setSaved(false);
    setError(null);
    setErrors([]);
    setTab("text");
  };

  const saveText = () => {
    Service.SaveRulesText(text)
      .then((errs) => {
        setErrors(errs ?? []);
        setError(null);
        if (errs && errs.length) return;
        setSavedText(text);
        setSaved(true);
        load();
      })
      .catch((e) => setError(describeError(e)));
  };

  const explain = () => {
    if (!host.trim()) return;
    Service.Explain(host.trim())
      .then((d) => setExplained(explainText(d, lists, t)))
      .catch((e) => setExplained(describeError(e)));
  };

  return (
    <div className={css.page}>
      <div className={css.panel}>
        <div className={css.panelTitle}>
          <span>{t("rules.mine")}</span>
          <span className={css.row} role="tablist">
            <button role="tab" aria-selected={tab === "table"} className={css.chipTab} onClick={showTable}>{t("rules.tabTable")}</button>
            <button role="tab" aria-selected={tab === "text"} className={css.chipTab} onClick={showText}>{t("rules.tabText")}</button>
          </span>
        </div>
        {tab === "table" ? (
          <RulesTable rules={rules} upstreams={upstreams} onSave={saveTable} />
        ) : (
          <>
            <RulesText value={text} onChange={(v) => { setText(v); setSaved(false); }} errors={errors} />
            <div className={css.row} style={{ marginTop: 6 }}>
              <Chip onClick={saveText} disabled={!dirty}>{t("common.save")}</Chip>
              <span role="status" className={saved ? css.ok : css.dim}>{saved ? t("rules.saved") : dirty ? t("rules.unsaved") : ""}</span>
            </div>
          </>
        )}
        {error && <div className={css.bad} role="alert">{error}</div>}
      </div>

      <div className={css.panel}>
        <form className={css.row} onSubmit={(e) => { e.preventDefault(); explain(); }}>
          <b>{t("rules.explain.title")}</b>
          <input aria-label={t("rules.explain.input")} placeholder="www.example.com" value={host}
            onChange={(e) => { setHost(e.target.value); setExplained(null); }} style={{ flex: 1 }} />
          <Chip submit disabled={!host.trim()}>{t("rules.explain.go")}</Chip>
        </form>
        <div role="status">{explained && <div style={{ marginTop: 6 }}>{explained}</div>}</div>
      </div>

      <Lists lists={lists} upstreams={upstreams} onChanged={load} />

      {settings && (
        <details className={css.passRule}>
          <summary>{t("rules.blockMode")}: {settings.dnsBlockMode === "nxdomain" ? "NXDOMAIN" : "0.0.0.0"}</summary>
          <div className={css.row}>
            {(["zero", "nxdomain"] as const).map((m) => (
              <Chip key={m} active={settings.dnsBlockMode === m} onClick={() => void saveSettings((s) => ({ ...s, dnsBlockMode: m })).then(setError)}>
                {t(`rules.blockModes.${m}`)}
              </Chip>
            ))}
            <span>{t("rules.blockModeNote")}</span>
          </div>
        </details>
      )}
    </div>
  );
}
