import { useTranslation } from "react-i18next";
import { Service } from "../../app/api";
import { confirmDisconnect } from "../../app/disconnect";
import { useGhost } from "../../app/store";
import { isConnected, useUptime } from "../../app/format";
import css from "./full.module.css";

/** StatusStrip is the connection at a glance and its one action, on every Full page. */
export function StatusStrip() {
  const { t } = useTranslation();
  const snap = useGhost((s) => s.snapshot);
  const latency = useGhost((s) => s.latency);
  const uptime = useUptime(snap.since);
  const status = String(snap.status);
  const connected = isConnected(status);

  const onPower = () => {
    if (status === "connecting") void Service.CancelConnect();
    else if (connected) { if (confirmDisconnect(t)) void Service.Disconnect(); }
    else if (status !== "disconnecting") void Service.Connect();
  };

  const tone =
    status === "protected" ? css.ok : status === "degraded" ? css.warn : status === "error" ? css.bad : status === "disconnected" ? css.dim : css.busy;
  const action = status === "connecting" ? t("side.cancel") : connected ? t("side.disconnect") : t("side.connect");
  return (
    <div className={css.strip}>
      {connected && (
        <span className={css.dim}>
          {t("side.summary", { latency: latency.length ? latency[latency.length - 1] : snap.latencyMs, count: snap.servers?.length ?? 0 })} · {uptime}
        </span>
      )}
      <span className={`${css.stripState} ${tone}`}>{t(`status.${status}`)}</span>
      <button
        className={`${css.stripBtn} ${connected || status === "connecting" ? "" : css.primary}`}
        disabled={status === "disconnecting"}
        onClick={onPower}
      >
        {action}
      </button>
    </div>
  );
}
