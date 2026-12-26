import { Service } from "./api";
import { useGhost } from "./store";

/** hostOf returns the site name in a pasted link or bare name, or "". */
export function hostOf(text: string): string {
  try {
    const s = text.trim();
    const host = new URL(/^[a-z][a-z0-9+.-]*:\/\//i.test(s) ? s : `https://${s}`).hostname.replace(/\.$/, "");
    const label = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/;
    return host.includes(".") && !/^[\d.]+$/.test(host) && host.split(".").every((l) => label.test(l)) ? host : "";
  } catch {
    return "";
  }
}

export type FixOutcome = "fine" | "address" | "bypass" | "down" | "blocked" | "off" | "rule";
export const fixWorked = (o: string) => o === "fine" || o === "address" || o === "bypass";

export const fixSite = (site: string) => Service.FixSite(site);
export const closeFix = () => void Service.CancelFix();

/** retryFix runs the shown fix again; when DPI bypass is off it is turned on first. */
export async function retryFix(site: string, outcome: string): Promise<void> {
  if (outcome === "off") {
    await Service.SetDPIEnabled(true);
    await refreshSettings();
  }
  await fixSite(site);
}

/** refreshSettings: the daemon changed the settings; keep the UI's copy current. */
export async function refreshSettings(): Promise<void> {
  const st = await Service.GetSettings();
  if (st) useGhost.getState().setSettings(st);
}

export const cannotOpen = (t: (k: string, p?: Record<string, unknown>) => string, sites: string[]) =>
  sites.length > 1 ? t("fix.cannotOpenMore", { site: sites[0], more: sites.length - 1 }) : t("fix.cannotOpen", { site: sites[0] });
