import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Window } from "@wailsio/runtime";
import { APP_LABEL } from "../../brand";
import type { Mode } from "../../app/store";
import { useGhost } from "../../app/store";
import { LANG_LABEL, LANGS, type Lang } from "../../i18n";
import css from "./TitleBar.module.css";

type Props = {
  mode: Mode;
  onMode: (m: Mode) => void;
  lang: Lang;
  onLang: (l: Lang) => void;
  /** Shown at the right of the tabs. */
  children?: ReactNode;
};

const noDrag = { "--wails-draggable": "no-drag" } as React.CSSProperties;

export function TitleBar({ mode, onMode, lang, onLang, children }: Props) {
  const { t } = useTranslation();
  const nativeControls = useGhost((s) => !!s.info?.nativeWindowControls);
  return (
    <header className={css.bar}>
      <div
        className={nativeControls ? `${css.top} ${css.nativeControls}` : css.top}
        data-drag
        style={{ "--wails-draggable": "drag" } as React.CSSProperties}
      >
        <span className={css.label}>{APP_LABEL}</span>
        <div className={css.controls}>
          <select
            style={noDrag}
            className={css.lang}
            aria-label={t("title.language")}
            value={lang}
            onChange={(e) => onLang(e.target.value as Lang)}
          >
            {LANGS.map((l) => (
              <option key={l} value={l}>
                {LANG_LABEL[l]}
              </option>
            ))}
          </select>
          {!nativeControls && (
            <>
              <button style={noDrag} aria-label={t("title.minimise")} onClick={() => void Window.Minimise()}>
                —
              </button>
              <button style={noDrag} aria-label={t("title.close")} onClick={() => void Window.Close()}>
                ✕
              </button>
            </>
          )}
        </div>
      </div>
      <div className={css.tabRow}>
        <div className={css.tabs} role="tablist">
          {(["simple", "full"] as Mode[]).map((m) => (
            <button
              key={m}
              role="tab"
              aria-selected={mode === m}
              className={mode === m ? css.on : undefined}
              onClick={() => onMode(m)}
            >
              {mode === m ? `[${t(`mode.${m}`)}]` : t(`mode.${m}`)}
            </button>
          ))}
        </div>
        {children}
      </div>
    </header>
  );
}
