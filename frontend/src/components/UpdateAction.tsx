import { useTranslation } from "react-i18next";
import { useGhost } from "../app/store";
import { useUpdate } from "../app/format";

/**
 * UpdateAction is the "new version" trigger shown in SimpleView and Settings.
 * Clicking it opens the centered UpdateModal instead of a browser confirm.
 */
export function UpdateAction({ className, style }: { className?: string; style?: React.CSSProperties }) {
  const { t } = useTranslation();
  const update = useUpdate();
  const self = useGhost((s) => s.info?.selfUpdate);
  const openUpdateModal = useGhost((s) => s.openUpdateModal);
  if (!update) return null;

  return (
    <button className={className} style={style} onClick={openUpdateModal}>
      {self ? t("settings.installUpdate", { tag: update.tag }) : t("settings.update", { tag: update.tag })}
    </button>
  );
}
