import { useLayoutEffect, useRef, type ReactNode } from "react";
import css from "./full.module.css";

type Props = { label: string; onClose: () => void; children: ReactNode };

/** Dialog is a native modal: it keeps focus inside, closes on Esc and gives focus back. */
export function Dialog({ label, onClose, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const d = ref.current!;
    if (d.showModal) d.showModal();
    else d.setAttribute("open", ""); // jsdom and old webviews
    d.querySelector("textarea")?.focus();
    return () => d.close?.(); // a layout effect: still on the page here, so focus goes back
  }, []);
  return (
    <dialog
      ref={ref}
      className={css.dialog}
      aria-label={label}
      onCancel={(e) => {
        e.preventDefault(); // the owner takes it off the page
        onClose();
      }}
    >
      <div className={css.dialogBox}>{children}</div>
    </dialog>
  );
}
