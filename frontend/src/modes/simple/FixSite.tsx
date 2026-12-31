import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useGhost } from "../../app/store";
import { SendResult } from "../../components/SendResult";
import { closeFix, fixSite, fixWorked, hostOf, retryFix } from "../../app/sites";
import { describeError } from "../../i18n";
import css from "./FixSite.module.css";

/** FixSite asks for a site and shows how fixing it goes, in place of the info table. */
export function FixSite({ asking, onClose }: { asking: boolean; onClose: () => void }) {
  const { t } = useTranslation();
  const fix = useGhost((s) => s.snapshot.fix);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const main = useRef<HTMLButtonElement>(null);
  const outcome = fix?.outcome ?? "";
  useEffect(() => {
    if (outcome) main.current?.focus();
  }, [outcome]);
  const attempt = (p: Promise<unknown>) => {
    setError("");
    p.catch((e) => setError(describeError(e)));
  };

  if (!fix?.site) {
    if (!asking) return null;
    const submit = () => {
      const host = hostOf(text);
      if (host) attempt(fixSite(host));
      else setError(t("fix.invalid"));
    };
    return (
      <form
        className={css.panel}
        onKeyDown={(e) => e.key === "Escape" && onClose()}
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <button type="button" className={css.back} onClick={onClose}>
          ‹ {t("fix.add")}
        </button>
        <input
          autoFocus
          aria-label={t("fix.placeholder")}
          aria-invalid={!!error}
          placeholder={t("fix.placeholder")}
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            setError("");
          }}
        />
        {error && <div className={css.bad} role="alert">{error}</div>}
        <button type="submit" className={css.main} disabled={!text.trim()}>
          {t("fix.submit")}
        </button>
        <div className={css.note}>{t("fix.note")}</div>
      </form>
    );
  }

  const close = () => {
    closeFix();
    onClose();
  };
  const site = <div className={css.site} title={fix.site}>{fix.site}</div>;
  if (!outcome)
    return (
      <div className={css.panel}>
        {site}
        <ol className={css.steps} role="status">
          {[1, 2, 3].slice(0, fix.step).map((n) => (
            <li key={n} data-now={n === fix.step}>
              <span aria-hidden>{n < fix.step ? "✓" : "›"}</span>
              <span>
                {t(`fix.step.${n}`)}
                {n === fix.step && (fix.total ? ` ${fix.index}/${fix.total}…` : "…")}
              </span>
            </li>
          ))}
        </ol>
        <button className={css.minor} onClick={close}>
          {t("common.cancel")}
        </button>
      </div>
    );

  const ok = fixWorked(outcome);
  return (
    <div className={css.panel}>
      {site}
      <div className={css.result} data-ok={ok} role="status">
        <b>
          {ok ? "✓ " : "✕ "}
          {t(`fix.outcome.${outcome}.title`)}
        </b>
        <div>{t(`fix.outcome.${outcome}.text`)}</div>
        {error && <div className={css.bad} role="alert">{error}</div>}
      </div>
      <div className={css.actions}>
        {ok || outcome === "rule" ? (
          <button ref={main} className={css.main} onClick={close}>
            {t(ok ? "fix.done" : "common.close")}
          </button>
        ) : (
          <>
            <button ref={main} className={css.main} onClick={() => attempt(retryFix(fix.site, outcome))}>
              {t(outcome === "off" ? "fix.enable" : "common.retry")}
            </button>
            <button className={css.minor} onClick={close}>
              {t("common.close")}
            </button>
          </>
        )}
      </div>
      {outcome !== "rule" && outcome !== "off" && <SendResult />}
    </div>
  );
}
