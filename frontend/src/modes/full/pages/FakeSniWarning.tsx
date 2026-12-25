import { useLayoutEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Chip } from "../../../components/neon/Chip";
import css from "../full.module.css";

const PARAGRAPHS = ["p1", "p2", "p3", "p4", "p5", "p6"] as const;

/** FakeSniWarning must be scrolled to the end and confirmed before Fake SNI
 * can be turned on (spec 2B 9.1). */
export function FakeSniWarning({ onAck }: { onAck: () => void }) {
  const { t } = useTranslation();
  const box = useRef<HTMLDivElement>(null);
  const [read, setRead] = useState(false);
  const [ticked, setTicked] = useState(false);

  const check = () => {
    const el = box.current;
    if (el && el.scrollTop + el.clientHeight >= el.scrollHeight - 2) setRead(true);
  };
  // Text shorter than the box: nothing to scroll.
  useLayoutEffect(() => {
    const el = box.current;
    if (el && el.scrollHeight > 0 && el.scrollHeight <= el.clientHeight) setRead(true);
  }, []);

  return (
    <div className={css.panel}>
      <div className={css.panelTitle}>{t("fakesni.warning.title")}</div>
      <div ref={box} tabIndex={0} data-testid="fakesni-warning" onScroll={check} style={{ maxHeight: 300, overflowY: "auto", marginBottom: 8 }}>
        {PARAGRAPHS.map((p) => (
          <p key={p} className={p === "p4" ? css.warn : undefined}>{t(`fakesni.warning.${p}`)}</p>
        ))}
      </div>
      <label className={css.row} style={{ minHeight: 26, width: "fit-content", cursor: "pointer" }}>
        <input type="checkbox" checked={ticked} onChange={(e) => setTicked(e.target.checked)} />
        <span>{t("fakesni.warning.understood")}</span>
      </label>
      <div className={css.row} style={{ marginTop: 6 }}>
        <Chip disabled={!read || !ticked} onClick={onAck}>{t("fakesni.warning.continue")}</Chip>
        {!read && <span className={css.dim}>{t("fakesni.warning.scroll")}</span>}
      </div>
    </div>
  );
}
