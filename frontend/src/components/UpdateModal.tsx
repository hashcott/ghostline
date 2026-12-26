import { useCallback, useEffect, useId, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Browser } from "@wailsio/runtime";
import { Service } from "../app/api";
import { useGhost } from "../app/store";
import { useUpdate } from "../app/format";
import { describeError } from "../i18n";
import { CopyButton } from "./neon/CopyButton";
import css from "./UpdateModal.module.css";

const ACTIVE_STAGES = new Set(["verifying", "downloading", "installing", "restarting"]);
const KNOWN_KINDS = new Set(["deb", "rpm", "tarball", "appimage", "aur", "portable", "dmg-manual"]);
const MB = 1024 * 1024;

function formatMB(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "0.0";
  return (bytes / MB).toFixed(1);
}

function parseNotes(raw: string): string[] {
  return raw
    .split(/\r?\n/)
    .map((line) => line.replace(/^\s*[-*•]\s*/, "").trim())
    .filter(Boolean);
}

type StepState = "done" | "current" | "todo";

function stepStates(stage: string): [StepState, StepState, StepState] {
  switch (stage) {
    case "downloading":
      return ["done", "current", "todo"];
    case "installing":
    case "restarting":
      return ["done", "done", "current"];
    default:
      return ["current", "todo", "todo"];
  }
}

export function UpdateModal() {
  const { t } = useTranslation();
  const titleId = useId();
  const update = useUpdate();
  const info = useGhost((s) => s.info);
  const progress = useGhost((s) => s.updateProgress);
  const modalOpen = useGhost((s) => s.updateModalOpen);
  const dismissedTag = useGhost((s) => s.updateModalDismissedTag);
  const dismissUpdateModal = useGhost((s) => s.dismissUpdateModal);
  const setUpdateProgress = useGhost((s) => s.setUpdateProgress);

  const [busy, setBusy] = useState(false);
  const [localError, setLocalError] = useState<string | null>(null);
  const inFlightRef = useRef(false);

  const visible = Boolean(update && (modalOpen || dismissedTag !== update.tag));
  const activeProgress =
    update && progress && (!progress.tag || progress.tag === update.tag) ? progress : null;
  const stage = activeProgress?.stage ?? "";
  const isError = stage === "error" || Boolean(localError);
  const isInstalling = !isError && (busy || ACTIVE_STAGES.has(stage));

  useEffect(() => {
    inFlightRef.current = false;
    setLocalError(null);
    setBusy(false);
  }, [update?.tag]);

  useEffect(() => {
    if (stage === "error") {
      inFlightRef.current = false;
      setBusy(false);
    }
  }, [stage]);

  const handleClose = useCallback(() => {
    if (isInstalling) return;
    inFlightRef.current = false;
    setLocalError(null);
    setBusy(false);
    dismissUpdateModal();
  }, [dismissUpdateModal, isInstalling]);

  useEffect(() => {
    if (!visible) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !isInstalling) {
        e.preventDefault();
        handleClose();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [visible, isInstalling, handleClose]);

  if (!visible || !update) return null;

  const selfUpdate = Boolean(info?.selfUpdate);
  const currentVersion = info?.version ?? "";
  const noteLines = parseNotes(update.notes);

  const startInstall = () => {
    if (isInstalling || inFlightRef.current) return;
    inFlightRef.current = true;
    setLocalError(null);
    setUpdateProgress(null);
    setBusy(true);
    void Service.InstallUpdate().catch((e) => {
      inFlightRef.current = false;
      setBusy(false);
      setLocalError(describeError(e));
    });
  };

  const openReleasePage = () => void Browser.OpenURL(update.url);
  const openDownload = () => void Browser.OpenURL(update.downloadUrl || update.url);

  const total = activeProgress?.total ?? -1;
  const downloaded = activeProgress?.downloaded ?? 0;
  const rawPercent = activeProgress?.percent ?? -1;
  const determinate =
    (stage === "downloading" && total > 0 && rawPercent >= 0) || stage === "restarting";
  const percent =
    stage === "restarting"
      ? 100
      : determinate
        ? Math.max(0, Math.min(100, Math.round(rawPercent)))
        : null;

  const stageLabel =
    stage === "downloading"
      ? t("updateModal.stage.downloading", { tag: update.tag })
      : stage === "installing"
        ? t("updateModal.stage.installing", { tag: update.tag })
        : stage === "restarting"
          ? t("updateModal.stage.restarting")
          : t("updateModal.stage.verifying");

  const bytesLabel =
    stage === "downloading"
      ? total > 0
        ? t("updateModal.bytesOf", { downloaded: formatMB(downloaded), total: formatMB(total) })
        : downloaded > 0
          ? t("updateModal.bytesOnly", { downloaded: formatMB(downloaded) })
          : ""
      : "";

  const errorMessage =
    localError ||
    (activeProgress?.error ? describeError(activeProgress.error) : "") ||
    t("errors.UPDATE_INSTALL_FAILED.message");

  const [stepVerify, stepDownload, stepInstall] = stepStates(stage);
  const kindBadge =
    !selfUpdate && update.kind && KNOWN_KINDS.has(update.kind)
      ? t(`updateModal.kind.${update.kind}`)
      : "";

  const badgeTone = isError ? "err" : isInstalling ? "busy" : "ok";
  const badgeText = isError
    ? t("updateModal.errorBadge")
    : isInstalling
      ? t("updateModal.updatingBadge")
      : t("updateModal.badge");

  return (
    <div
      className={css.backdrop}
      onClick={(e) => {
        if (e.target === e.currentTarget && !isInstalling) handleClose();
      }}
    >
      <div className={css.modal} role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className={css.header}>
          <div className={css.headerMeta}>
            <span className={css.badge} data-tone={badgeTone}>
              <span className={css.dot} aria-hidden="true" />
              {badgeText}
            </span>
            {kindBadge && <span className={css.kindPill}>{kindBadge}</span>}
          </div>
          {!isInstalling && (
            <button
              type="button"
              className={css.close}
              aria-label={t("common.close")}
              onClick={handleClose}
            >
              ×
            </button>
          )}
        </div>

        <div className={css.titleRow}>
          <h2 id={titleId} className={css.title}>
            {t("updateModal.title", { tag: update.tag })}
          </h2>
          {currentVersion && (
            <div className={css.versionDiff}>
              {t("updateModal.versionDiff", { current: currentVersion, tag: update.tag })}
            </div>
          )}
        </div>

        {isInstalling ? (
          <div className={css.progressSection}>
            <div className={css.progressMeta}>
              <span className={css.stageText}>{stageLabel}</span>
              <span className={css.progressStats}>
                {percent !== null && <span className={css.percent}>{percent}%</span>}
                {bytesLabel && <span className={css.bytes}>{bytesLabel}</span>}
              </span>
            </div>

            <div
              className={css.progressTrack}
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={percent ?? undefined}
              aria-label={stageLabel}
              data-indeterminate={determinate ? "false" : "true"}
            >
              <div
                className={css.progressFill}
                style={percent !== null ? { width: `${percent}%` } : undefined}
              />
            </div>

            <div className={css.steps}>
              {[
                { key: "verify", state: stepVerify, label: t("updateModal.steps.verify") },
                { key: "download", state: stepDownload, label: t("updateModal.steps.download") },
                { key: "install", state: stepInstall, label: t("updateModal.steps.install") },
              ].map((s) => (
                <div key={s.key} className={css.step} data-step={s.state}>
                  <span className={css.stepMark} aria-hidden="true">
                    {s.state === "done" ? "✓" : s.state === "current" ? "›" : "·"}
                  </span>
                  <span>{s.label}</span>
                </div>
              ))}
            </div>

            <p className={css.note}>{t("updateModal.progressNote")}</p>
          </div>
        ) : isError ? (
          <div className={css.errorSection}>
            <div className={css.errorBox} role="alert">
              <div className={css.errorMessage}>{errorMessage}</div>
              <div className={css.errorUnchanged}>{t("updateModal.errorUnchanged")}</div>
            </div>

            <div className={css.actions}>
              <button type="button" className={css.ctaPrimary} onClick={startInstall}>
                {t("updateModal.retry")}
              </button>
              <button type="button" className={css.ctaSecondary} onClick={openReleasePage}>
                {t("updateModal.manualDownload")}
              </button>
            </div>
          </div>
        ) : (
          <>
            {noteLines.length > 0 && (
              <div className={css.notesBox}>
                <div className={css.notesTitle}>{t("updateModal.notesTitle")}</div>
                <ul className={css.notesList}>
                  {noteLines.map((line, i) => (
                    <li key={i}>{line}</li>
                  ))}
                </ul>
              </div>
            )}

            <button type="button" className={css.link} onClick={openReleasePage}>
              {t("updateModal.releaseNotesLink")}
            </button>

            {selfUpdate ? (
              <div className={css.actions}>
                <button type="button" className={css.ctaPrimary} onClick={startInstall}>
                  {t("updateModal.updateNow")}
                </button>
                <div className={css.subtext}>{t("updateModal.updateSubtext")}</div>
              </div>
            ) : (
              <div className={css.actions}>
                <button type="button" className={css.ctaDownload} onClick={openDownload}>
                  {t("updateModal.downloadUpdate")}
                </button>

                {update.command && (
                  <div className={css.commandWrap}>
                    <div className={css.commandLabel}>{t("updateModal.commandLabel")}</div>
                    <div className={css.commandBox}>
                      <code className={css.commandCode} dir="ltr">
                        {update.command}
                      </code>
                      <CopyButton text={() => update.command} label={t("updateModal.copy")} />
                    </div>
                  </div>
                )}

                {update.kind === "dmg-manual" && (
                  <p className={css.hint}>{t("updateModal.dmgHint")}</p>
                )}
                {update.kind === "portable" && (
                  <p className={css.hint}>{t("updateModal.portableHint")}</p>
                )}
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}
