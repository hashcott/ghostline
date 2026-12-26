import { afterEach, beforeAll, beforeEach, expect, test, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { FullView } from "./FullView";
import { Overview } from "./pages/Overview";
import { Settings } from "./pages/Settings";
import { TitleBar } from "../../components/neon/TitleBar";
import titleCss from "../../components/neon/TitleBar.module.css";
import { ProtectionLevels } from "../simple/ProtectionLevels";
import { ConnectError } from "../../components/ConnectError";
import { ServiceOutdated } from "../../components/ServiceOutdated";
import { useGhost } from "../../app/store";
import { initI18n } from "../../i18n";

const svc = vi.hoisted(() => ({
  Connect: vi.fn(() => Promise.resolve()),
  Disconnect: vi.fn(() => Promise.resolve()),
  CancelConnect: vi.fn(() => Promise.resolve()),
  SaveSettings: vi.fn(() => Promise.resolve()),
  GetSettings: vi.fn(() => Promise.resolve(null as any)),
  GetSnapshot: vi.fn(() => Promise.resolve({ status: "disconnected" })),
  SetDPIEnabled: vi.fn(() => Promise.resolve()),
  SetFakeSNI: vi.fn(() => Promise.resolve()),
  ScanAll: vi.fn(() => Promise.resolve()),
  ListCerts: vi.fn(() => Promise.resolve([])),
  RemoveAllCerts: vi.fn(() => Promise.resolve()),
  RetryCertRemoval: vi.fn(() => Promise.resolve()),
  ListAdapters: vi.fn(() => Promise.resolve([])),
  DNSInfo: vi.fn(() => Promise.resolve({ backend: "darwin", chain: "networksetup", interfaces: [], adapterPick: false, adapters: [] })),
  RestoreDNSNow: vi.fn(() => Promise.resolve()),
  StopConflictingService: vi.fn(() => Promise.resolve()),
  CheckUpdateNow: vi.fn(() => Promise.resolve({ newer: false, current: "0.9.0", latest: "0.9.0", url: "" })),
  ServiceInstall: vi.fn(() => Promise.resolve({ kind: "", unit: false, canUninstall: false, steamos: false, packaged: false, serviceVersion: "", appVersion: "0.9.0", outdated: false })),
  InstallService: vi.fn(() => Promise.resolve()),
  StartService: vi.fn(() => Promise.resolve()),
  UninstallService: vi.fn(() => Promise.resolve()),
}));
vi.mock("../../app/api", () => ({ Service: svc }));
vi.mock("@wailsio/runtime", () => ({
  Browser: { OpenURL: vi.fn() },
  Window: { Minimise: vi.fn(), Close: vi.fn() },
}));

const { stub } = vi.hoisted(() => ({ stub: (name: string) => () => name + " PAGE" }));
vi.mock("./pages/Servers", () => ({ Servers: stub("SERVERS") }));
vi.mock("./pages/Dpi", () => ({ Dpi: stub("DPI") }));
vi.mock("./pages/Proxy", () => ({ Proxy: stub("PROXY") }));
vi.mock("./pages/Rules", () => ({ Rules: stub("RULES") }));
vi.mock("./pages/DnsServer", () => ({ DnsServer: stub("DNSSERVER") }));
vi.mock("./pages/FakeSni", () => ({ FakeSni: stub("FAKESNI") }));
vi.mock("./pages/tools/Tools", () => ({ Tools: stub("TOOLS") }));
vi.mock("./pages/settings/Backup", () => ({ Backup: () => null }));
vi.mock("../../components/Warnings", () => ({ Warnings: () => null }));

const baseSettings = {
  version: 3,
  language: "en",
  mode: "full",
  startWithWindows: false,
  autoConnect: false,
  closeToTray: true,
  adapters: "auto",
  adapterGuids: [],
  testDomain: "www.google.com",
  bootstrap: ["1.1.1.1:53"],
  maxUpstreams: 5,
  includeTags: ["no-filter"],
  pinned: [],
  pinnedOnly: false,
  probeSites: ["store.steampowered.com"],
  dpi: { enabled: false, engine: "zapret2", preset: "light", customArgs: "", scope: "all" },
  proxy: { enabled: false, systemProxy: false, shareLan: false, port: 8080, upstreams: [] },
  fakeSni: { enabled: false, ackVersion: 1 },
  fragmentDns: { enabled: false, chunks: 5, delayMs: 5 },
  updates: { checkApp: true, updateServerList: true, beta: false },
  simple: {},
};

const baseSnap = {
  status: "disconnected",
  step: 0,
  warnings: [],
  servers: [],
  since: "",
  latencyMs: 0,
  queries: 0,
  dpi: { enabled: false, running: false, preset: "light" },
  blockedSites: [],
  reasons: [],
  proxy: { running: false, addr: "", systemProxy: false, shareLan: false },
  dnsServer: { running: false, addrs: [] },
  fakeSni: { active: false, domains: 0 },
};

const darwinInfo = {
  version: "0.9.0",
  portable: false,
  updateTag: "",
  updateUrl: "",
  selfUpdate: false,
  author: "test",
  repoUrl: "",
  certs: false,
  dpi: false,
  nativeWindowControls: true,
};

const fullInfo = {
  ...darwinInfo,
  certs: true,
  dpi: true,
  nativeWindowControls: false,
};

const realLocation = window.location;

beforeAll(() => initI18n("en"));
beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
  svc.GetSettings.mockImplementation(() => Promise.resolve(structuredClone(baseSettings)));
  svc.GetSnapshot.mockImplementation(() => Promise.resolve({ status: "disconnected" }));
  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "", unit: false, canUninstall: false, steamos: false, packaged: false, serviceVersion: "", appVersion: "0.9.0", outdated: false }),
  );
  useGhost.getState().reset();
  useGhost.getState().setSettings(structuredClone(baseSettings) as any);
  useGhost.getState().setSnapshot(structuredClone(baseSnap) as any);
});
afterEach(() => {
  cleanup();
  Object.defineProperty(window, "location", { configurable: true, value: realLocation });
});

test("darwin capabilities hide DNS server, DPI bypass, Fake SNI tab, overview rows, and certificates panel", async () => {
  useGhost.getState().setInfo(darwinInfo);

  const { unmount } = render(<FullView />);
  const nav = screen.getByRole("navigation");
  const pages = within(nav).getAllByRole("button").map((b) => b.textContent);
  expect(pages).toEqual(["Overview", "Servers", "Proxy", "Rules", "Tools", "Settings"]);
  expect(within(nav).queryByRole("button", { name: "DNS server" })).toBeNull();
  expect(within(nav).queryByRole("button", { name: "DPI bypass" })).toBeNull();

  fireEvent.click(within(nav).getByRole("button", { name: "Proxy" }));
  expect(screen.getByText("PROXY PAGE")).toBeInTheDocument();
  expect(screen.queryByRole("tab", { name: "Fake SNI" })).toBeNull();
  unmount();

  render(<Overview />);
  expect(screen.getByText("Proxy")).toBeInTheDocument();
  expect(screen.queryByText("DNS server")).toBeNull();
  expect(screen.queryByText("Fake SNI")).toBeNull();
  cleanup();

  render(<Settings />);
  await waitFor(() => expect(svc.DNSInfo).toHaveBeenCalled());
  expect(screen.queryByText("Certificates")).toBeNull();
  expect(svc.ListCerts).not.toHaveBeenCalled();
});

test("TitleBar hides custom minimise/close buttons and adds native inset when nativeWindowControls is true", () => {
  useGhost.getState().setInfo(darwinInfo);
  const { container, rerender } = render(<TitleBar mode="simple" onMode={() => {}} lang="en" onLang={() => {}} />);
  expect(screen.queryByRole("button", { name: "Minimise" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
  expect(container.querySelector("[data-drag]")).toHaveClass(titleCss.nativeControls);

  useGhost.getState().setInfo(fullInfo);
  rerender(<TitleBar mode="simple" onMode={() => {}} lang="en" onLang={() => {}} />);
  expect(screen.getByRole("button", { name: "Minimise" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Close" })).toBeInTheDocument();
  expect(container.querySelector("[data-drag]")).not.toHaveClass(titleCss.nativeControls);
});

test("ProtectionLevels hides DPI presets when dpi is false and never calls SetDPIEnabled(true)", async () => {
  useGhost.getState().setInfo(darwinInfo);
  const customSettings = structuredClone(baseSettings) as any;
  customSettings.dpi.enabled = true;
  customSettings.simple.custom = { dpi: true, proxy: true, systemProxy: true, fakeSni: false };
  svc.GetSettings.mockResolvedValue(customSettings);
  useGhost.getState().setSettings(structuredClone(baseSettings) as any);

  render(<ProtectionLevels onOpenFull={() => {}} />);
  expect(screen.getByRole("radio", { name: "DNS only" })).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "Custom" })).toBeInTheDocument();
  expect(screen.queryByRole("radio", { name: "DNS + DPI bypass" })).toBeNull();
  expect(screen.queryByRole("radio", { name: "Maximum" })).toBeNull();

  fireEvent.click(screen.getByRole("radio", { name: "Custom" }));
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect(svc.SetDPIEnabled).not.toHaveBeenCalledWith(true);
  const saved = (svc.SaveSettings.mock.calls[0] as any[])[0];
  expect(saved.dpi.enabled).toBe(false);
  expect(saved.proxy).toMatchObject({ enabled: true, systemProxy: true });
});

test("macOS M2 capabilities (dpi=true, certs=false) show DPI bypass and hide max level, DNS server, and Fake SNI", async () => {
  const macDpiInfo = { ...darwinInfo, dpi: true, certs: false };
  useGhost.getState().setInfo(macDpiInfo);

  const { unmount } = render(<FullView />);
  const nav = screen.getByRole("navigation");
  expect(within(nav).getByRole("button", { name: "DPI bypass" })).toBeInTheDocument();
  expect(within(nav).queryByRole("button", { name: "DNS server" })).toBeNull();
  fireEvent.click(within(nav).getByRole("button", { name: "Proxy" }));
  expect(screen.queryByRole("tab", { name: "Fake SNI" })).toBeNull();
  unmount();

  const customSettings = structuredClone(baseSettings) as any;
  customSettings.simple.custom = { dpi: true, proxy: true, systemProxy: true, fakeSni: true };
  svc.GetSettings.mockResolvedValue(customSettings);
  useGhost.getState().setSettings(structuredClone(baseSettings) as any);

  render(<ProtectionLevels onOpenFull={() => {}} />);
  expect(screen.getByRole("radio", { name: "DNS only" })).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "DNS + DPI bypass" })).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "Custom" })).toBeInTheDocument();
  expect(screen.queryByRole("radio", { name: "Maximum" })).toBeNull();

  fireEvent.click(screen.getByRole("radio", { name: "Custom" }));
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect(svc.SetFakeSNI).not.toHaveBeenCalledWith(true);
});

test("Windows/Linux capabilities (true or null info) render every page, tab, row, panel, and preset", async () => {
  for (const info of [fullInfo, null]) {
    cleanup();
    vi.clearAllMocks();
    useGhost.getState().reset();
    useGhost.getState().setSettings(structuredClone(baseSettings) as any);
    useGhost.getState().setSnapshot(structuredClone(baseSnap) as any);
    if (info) useGhost.getState().setInfo(info);

    render(<FullView />);
    const nav = screen.getByRole("navigation");
    expect(within(nav).getByRole("button", { name: "DNS server" })).toBeInTheDocument();
    expect(within(nav).getByRole("button", { name: "DPI bypass" })).toBeInTheDocument();
    fireEvent.click(within(nav).getByRole("button", { name: "Proxy" }));
    expect(screen.getByRole("tab", { name: "Fake SNI" })).toBeInTheDocument();
    cleanup();

    render(<Overview />);
    expect(screen.getByText("Proxy")).toBeInTheDocument();
    expect(screen.getByText("DNS server")).toBeInTheDocument();
    expect(screen.getByText("Fake SNI")).toBeInTheDocument();
    cleanup();

    render(<Settings />);
    await waitFor(() => expect(svc.ListCerts).toHaveBeenCalled());
    expect(screen.getByText("Certificates")).toBeInTheDocument();
    cleanup();

    render(<ProtectionLevels onOpenFull={() => {}} />);
    expect(screen.getByRole("radio", { name: "DNS only" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "DNS + DPI bypass" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Maximum" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Custom" })).toBeInTheDocument();
  }
});

test("app install kind enables Start, Install, Update, and confirmed UninstallService", async () => {
  const reload = vi.fn();
  Object.defineProperty(window, "location", { configurable: true, value: { ...realLocation, reload } });

  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "app", unit: true, canUninstall: true, steamos: false, packaged: false, serviceVersion: "", appVersion: "0.9.0", outdated: false }),
  );
  useGhost.getState().setSnapshot({ ...baseSnap, status: "error", error: { code: "DAEMON_UNREACHABLE" } } as any);
  render(<ConnectError onOpenServers={() => {}} onOpenLogs={() => {}} />);
  expect(await screen.findByRole("button", { name: "Start the service" })).toBeInTheDocument();
  cleanup();

  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "app", unit: false, canUninstall: false, steamos: false, packaged: false, serviceVersion: "", appVersion: "0.9.0", outdated: false }),
  );
  render(<ConnectError onOpenServers={() => {}} onOpenLogs={() => {}} />);
  expect(await screen.findByRole("button", { name: "Install the service" })).toBeInTheDocument();
  cleanup();

  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "app", unit: true, canUninstall: true, steamos: false, packaged: false, serviceVersion: "0.8.0", appVersion: "0.9.0", outdated: true }),
  );
  useGhost.getState().setSnapshot({ ...baseSnap, status: "error", error: { code: "DAEMON_PROTOCOL_MISMATCH" } } as any);
  render(<ConnectError onOpenServers={() => {}} onOpenLogs={() => {}} />);
  expect(await screen.findByRole("button", { name: "Update the service" })).toBeInTheDocument();
  cleanup();

  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "app", unit: true, canUninstall: true, steamos: false, packaged: false, serviceVersion: "0.8.0", appVersion: "0.9.0", outdated: true }),
  );
  useGhost.getState().setSnapshot(structuredClone(baseSnap) as any);
  render(<ServiceOutdated />);
  await waitFor(() => expect(svc.InstallService).toHaveBeenCalledTimes(1));
  cleanup();

  svc.ServiceInstall.mockImplementation(() =>
    Promise.resolve({ kind: "app", unit: true, canUninstall: true, steamos: false, packaged: false, serviceVersion: "0.9.0", appVersion: "0.9.0", outdated: false }),
  );
  useGhost.getState().setInfo(darwinInfo);
  render(<Settings />);
  const uninstallBtn = await screen.findByRole("button", { name: "Uninstall service" });
  fireEvent.click(uninstallBtn);
  expect(svc.UninstallService).not.toHaveBeenCalled();
  expect(screen.getByRole("dialog")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Confirm" }));
  await waitFor(() => expect(svc.UninstallService).toHaveBeenCalledTimes(1));
  expect(await screen.findByText("Service uninstalled")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Uninstall service" })).toBeNull();
});
