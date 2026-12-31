import { useState } from "react";
import { useTranslation } from "react-i18next";
import { openResultForm, siteResult } from "../app/report";
import { useGhost } from "../app/store";
import { describeError } from "../i18n";
import { Dialog } from "../modes/full/Dialog";
import css from "../modes/full/full.module.css";
import { Chip } from "./neon/Chip";

/**
 * SendResult lets the user tell the project what opens on their network.
 * GitHub gets the text as soon as the form opens, so it is shown, and can be
 * edited, before that.
 */
export function SendResult() {
  const { t } = useTranslation();
  const result = useGhost((s) => siteResult(s.snapshot));
  const [text, setText] = useState<string | null>(null);
  const [error, setError] = useState("");
  const open = () => {
    setError("");
    openResultForm(text!).then(() => setText(null), (e) => setError(describeError(e)));
  };
  return (
    <>
      {result && <Chip onClick={() => setText(result)}>{t("fix.send")}</Chip>}
      {text !== null && (
        <Dialog label={t("fix.send")} onClose={() => setText(null)}>
          <div>{t("fix.sendNote")}</div>
          <textarea aria-label={t("fix.send")} value={text} onChange={(e) => setText(e.target.value)} />
          {error && <div className={css.bad} role="alert">{error}</div>}
          <div className={css.row}>
            <Chip onClick={open}>{t("fix.sendOpen")}</Chip>
            <Chip onClick={() => setText(null)}>{t("common.cancel")}</Chip>
          </div>
        </Dialog>
      )}
    </>
  );
}
