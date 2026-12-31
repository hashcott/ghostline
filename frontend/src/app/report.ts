import { Browser } from "@wailsio/runtime";
import { Service } from "./api";
import type { useGhost } from "./store";

type Snapshot = ReturnType<typeof useGhost.getState>["snapshot"];

// Opens GitHub's bug report form with the version, the OS and the package
// filled in by the backend.
export async function openIssueForm(): Promise<void> {
  const url = await Service.ReportIssueURL();
  await Browser.OpenURL(url);
}

/**
 * siteResult is what the network-result form is filled in with, in English
 * for whoever reads it: the bypass in use, then each checked site.
 */
export function siteResult(snap: Snapshot): string {
  const { dpi, fix } = snap;
  const sites = (snap.sites ?? []).filter((s) => s.state && s.state !== "none").map((s) => `${s.host}: ${s.state}`);
  if (fix?.site && fix.outcome && !sites.some((s) => s.startsWith(`${fix.site}: `))) sites.push(`${fix.site}: ${fix.outcome}`);
  if (!sites.length) return "";
  return [`bypass: ${dpi.running ? `${dpi.engine}/${dpi.preset}` : "off"}`, ...sites].join("\n");
}

/** openResultForm opens the network-result form with text the user has read. */
export async function openResultForm(text: string): Promise<void> {
  const url = new URL(await Service.ReportIssueURL());
  url.searchParams.set("template", "network.yml");
  url.searchParams.set("result", text);
  await Browser.OpenURL(url.href);
}
