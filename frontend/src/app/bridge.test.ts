import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useGhost } from "./store";
import { startBridge } from "./bridge";

const handlers = vi.hoisted(() => new Map<string, (ev: any) => void>());

const svc = vi.hoisted(() => ({
  GetSnapshot: vi.fn(),
  GetSettings: vi.fn(),
  GetLogs: vi.fn(),
  AppInfo: vi.fn(),
  SetMode: vi.fn(() => Promise.resolve()),
}));

const applyPlatform = vi.hoisted(() => vi.fn());
const initI18n = vi.hoisted(() => vi.fn(() => Promise.resolve()));

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: vi.fn((name: string, fn: (ev: any) => void) => {
      handlers.set(name, fn);
      return () => handlers.delete(name);
    }),
  },
}));
vi.mock("./api", () => ({ Service: svc }));
vi.mock("../i18n", () => ({
  applyPlatform,
  initI18n,
  normalizeLang: (s: string) =>
    (["vi", "en", "zh", "zh-TW", "es", "de", "ja", "ko", "fr", "ru", "tr", "pt-BR", "uk", "ar"].includes(s) ? s : "vi"),
}));

const flush = () => new Promise((r) => setTimeout(r, 0));

const fallbackInfo = {
  version: "0.9.0",
  portable: false,
  updateTag: "",
  updateUrl: "",
  selfUpdate: false,
  author: "",
  repoUrl: "",
  certs: true,
  dpi: true,
  nativeWindowControls: false,
};

const liveInfo = {
  version: "0.9.1",
  portable: false,
  updateTag: "",
  updateUrl: "",
  selfUpdate: false,
  author: "Harry Nguyen",
  repoUrl: "https://github.com/hashcott/ghostline",
  certs: true,
  dpi: true,
  nativeWindowControls: false,
};

const unreachableSnap = {
  status: "error",
  platform: "linux",
  error: { code: "DAEMON_UNREACHABLE" },
  warnings: [],
  servers: [],
  blockedSites: [],
};

const liveSnap = {
  status: "disconnected",
  platform: "linux",
  warnings: [],
  servers: [],
  blockedSites: [],
  dpi: { enabled: false, running: false, preset: "light" },
};

let stop: (() => void) | undefined;

beforeEach(() => {
  vi.clearAllMocks();
  handlers.clear();
  useGhost.getState().reset();
  svc.GetSettings.mockResolvedValue({ language: "en", dpi: { enabled: false } });
  svc.GetLogs.mockResolvedValue([]);
});

afterEach(() => {
  stop?.();
  stop = undefined;
});

test("re-fetches AppInfo when a live state arrives after a daemon-error state", async () => {
  svc.GetSnapshot.mockResolvedValue(unreachableSnap);
  svc.AppInfo.mockResolvedValueOnce(fallbackInfo).mockResolvedValueOnce(liveInfo);

  stop = startBridge();
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);
  expect(useGhost.getState().info).toEqual(fallbackInfo);

  handlers.get("state")?.({ data: unreachableSnap });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);

  handlers.get("state")?.({ data: liveSnap });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(2);
  expect(useGhost.getState().info).toEqual(liveInfo);
});

test("re-fetches AppInfo after daemon error even when previous info had repoUrl, and not on steady live updates", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValueOnce({ ...liveInfo, version: "0.9.0" }).mockResolvedValueOnce(liveInfo);

  stop = startBridge();
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);
  expect(useGhost.getState().info?.version).toBe("0.9.0");

  handlers.get("state")?.({ data: { ...liveSnap, status: "protected" } });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);

  handlers.get("state")?.({ data: unreachableSnap });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);

  handlers.get("state")?.({ data: liveSnap });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(2);
  expect(useGhost.getState().info?.version).toBe("0.9.1");
});

test("re-fetches AppInfo when a live state arrives while info has no repoUrl", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValueOnce(fallbackInfo).mockResolvedValueOnce(liveInfo);

  stop = startBridge();
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);
  expect(useGhost.getState().info?.repoUrl).toBe("");

  handlers.get("state")?.({ data: { ...liveSnap, status: "protected" } });
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(2);
  expect(useGhost.getState().info).toEqual(liveInfo);
});

test("ui:navigate opens full mode and switches to settings page", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.GetSettings.mockResolvedValue({ language: "vi", mode: "simple", dpi: { enabled: false } });
  svc.AppInfo.mockResolvedValue(liveInfo);

  stop = startBridge();
  await flush();
  expect(useGhost.getState().settings?.mode).toBe("simple");

  handlers.get("ui:navigate")?.({ data: "settings" });
  expect(useGhost.getState().page).toBe("settings");
  expect(useGhost.getState().settings?.mode).toBe("full");
  expect(svc.SetMode).toHaveBeenCalledWith("full");
});

test("update:progress updates store progress state", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValue(liveInfo);

  stop = startBridge();
  await flush();

  const progress = {
    stage: "downloading",
    tag: "v0.9.2",
    downloaded: 1024,
    total: 4096,
    percent: 25,
    error: "",
  };
  handlers.get("update:progress")?.({ data: progress });
  expect(useGhost.getState().updateProgress).toEqual(progress);
});

test("ui:showUpdate re-opens UpdateModal even after dismissal", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValue({ ...liveInfo, updateTag: "v0.9.2", updateUrl: "https://example/v0.9.2" });

  stop = startBridge();
  await flush();

  useGhost.getState().dismissUpdateModal();
  expect(useGhost.getState().updateModalOpen).toBe(false);
  expect(useGhost.getState().updateModalDismissedTag).toBe("v0.9.2");

  handlers.get("ui:showUpdate")?.({ data: true });
  expect(useGhost.getState().updateModalOpen).toBe(true);
  expect(useGhost.getState().updateModalDismissedTag).toBeNull();
});

test("initial #update hash opens UpdateModal and strips the hash", async () => {
  window.history.replaceState(null, "", "/#update");
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValue(liveInfo);

  stop = startBridge();
  await flush();

  expect(useGhost.getState().updateModalOpen).toBe(true);
  expect(window.location.hash).toBe("");
});

test("update event with a new tag refreshes AppInfo to sync platform download metadata", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValueOnce(liveInfo).mockResolvedValueOnce({
    ...liveInfo,
    updateTag: "v0.9.2",
    updateUrl: "https://example/v0.9.2",
    updateKind: "deb",
    updateCommand: "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
  });

  stop = startBridge();
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);

  handlers.get("update")?.({ data: { tag: "v0.9.2", url: "https://example/v0.9.2", notes: "- Fix" } });
  await flush();

  expect(svc.AppInfo).toHaveBeenCalledTimes(2);
  expect(useGhost.getState().info?.updateKind).toBe("deb");
});

test("update event still refreshes AppInfo when setUpdate already ran before the event (CheckUpdateNow race)", async () => {
  svc.GetSnapshot.mockResolvedValue(liveSnap);
  svc.AppInfo.mockResolvedValueOnce(liveInfo).mockResolvedValueOnce({
    ...liveInfo,
    updateTag: "v0.9.2",
    updateUrl: "https://example/v0.9.2",
    updateKind: "deb",
    updateDownloadUrl: "https://example/ghostline_0.9.2_amd64.deb",
    updateCommand: "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
  });

  stop = startBridge();
  await flush();
  expect(svc.AppInfo).toHaveBeenCalledTimes(1);

  // Simulate CheckUpdateNow() resolving in Settings.tsx before the "update" event arrives.
  useGhost.getState().setUpdate({ tag: "v0.9.2", url: "https://example/v0.9.2" });

  handlers.get("update")?.({ data: { tag: "v0.9.2", url: "https://example/v0.9.2", notes: "- Fix" } });
  await flush();

  expect(svc.AppInfo).toHaveBeenCalledTimes(2);
  expect(useGhost.getState().info?.updateKind).toBe("deb");
  expect(useGhost.getState().info?.updateCommand).toBe(
    "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
  );
  expect(useGhost.getState().info?.updateDownloadUrl).toBe("https://example/ghostline_0.9.2_amd64.deb");
});
