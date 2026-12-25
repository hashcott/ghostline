import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Chip } from "./Chip";

type Props = { text: () => string; label: string; disabled?: boolean };

/** CopyButton copies text and says so for a moment. */
export function CopyButton({ text, label, disabled }: Props) {
  const { t } = useTranslation();
  const [done, setDone] = useState(false);
  const copy = () =>
    void navigator.clipboard
      ?.writeText(text())
      .then(() => {
        setDone(true);
        setTimeout(() => setDone(false), 1500);
      })
      .catch(() => {}); // the label does not change: nothing was copied
  return <Chip disabled={disabled} onClick={copy}>{done ? `✓ ${t("tools.copied")}` : label}</Chip>;
}
