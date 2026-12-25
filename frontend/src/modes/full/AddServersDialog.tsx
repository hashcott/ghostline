import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Service } from "../../app/api";
import { describeError } from "../../i18n";
import { Chip } from "../../components/neon/Chip";
import { Dialog } from "./Dialog";
import css from "./full.module.css";

export function AddServersDialog({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const [text, setText] = useState("");
  const [result, setResult] = useState<{ added: number; bad: string[] } | null>(null);

  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit = async () => {
    setBusy(true);
    setError(null);
    setResult(null);
    try {
      const [added, bad] = await Service.AddServers(text);
      setResult({ added, bad: bad ?? [] });
      setText((bad ?? []).join("\n")); // only the lines that still need fixing
    } catch (e) {
      setError(describeError(e));
    } finally {
      setBusy(false);
    }
  };

  const onFile = async (f: File | undefined) => {
    if (f) setText((await f.text()).trim());
  };

  return (
    <Dialog label={t("servers.addTitle")} onClose={onClose}>
        <div className={css.panelTitle}>{t("servers.addTitle")}</div>
        <div className={css.dim}>{t("servers.addHint")}</div>
        <textarea aria-label={t("servers.addTitle")} placeholder="https://dns.example/dns-query" value={text} onChange={(e) => setText(e.target.value)} spellCheck={false} />
        <label className={css.row}>
          <span className={css.dim}>{t("servers.importFile")}</span>
          <input type="file" accept=".txt,.md,.json" onChange={(e) => void onFile(e.target.files?.[0])} />
        </label>
        {error && <div className={css.bad} role="alert">✕ {error}</div>}
        {result && (
          <div>
            <div className={css.ok}>{t("servers.added", { count: result.added })}</div>
            {result.bad.length > 0 && <div className={css.bad}>{t("servers.rejected", { lines: result.bad.join(", ") })}</div>}
          </div>
        )}
        <div className={css.row}>
          <Chip disabled={!text.trim() || busy} onClick={() => void submit()}>{t("common.save")}</Chip>
          <Chip onClick={onClose}>{t("common.close")}</Chip>
        </div>
    </Dialog>
  );
}
