import type { ReactNode } from "react";
import css from "./neon.module.css";

type Props = { active?: boolean; onClick?: () => void; children: ReactNode; title?: string; label?: string; disabled?: boolean; submit?: boolean };

export function Chip({ active, onClick, children, title, label, disabled, submit }: Props) {
  return (
    <button type={submit ? "submit" : "button"} className={css.chip} aria-pressed={!!active} onClick={onClick} title={title} aria-label={label} disabled={disabled}>
      {children}
    </button>
  );
}
