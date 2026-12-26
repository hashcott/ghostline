import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Dpi } from "./pages/Dpi";
import { useGhost } from "../../app/store";
import { initI18n } from "../../i18n";

const MACOS_GROUPS = [
  { id: "steam", name: { vi: "Steam", en: "Steam" }, domains: ["steampowered.com", "steamcommunity.com", "steamstatic.com", "steam-chat.com", "s.team"] },
  { id: "discord", name: { vi: "Discord", en: "Discord" }, domains: ["discord.com", "discordapp.com", "discordapp.net", "discord.gg", "discord.media"] },
  { id: "youtube", name: { vi: "YouTube", en: "YouTube" }, domains: ["youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "ggpht.com", "youtube-nocookie.com"] },
  { id: "x", name: { vi: "X (Twitter)", en: "X (Twitter)" }, domains: ["x.com", "twitter.com", "t.co", "twimg.com"] },
];

const svc = vi.hoisted(() => ({
  DPIInfo: vi.fn(),
  SaveSettings: vi.fn(() => Promise.resolve()),
  SetDPIEnabled: vi.fn(() => Promise.resolve()),
  StartAutotune: vi.fn(() => Promise.resolve()),
  CancelAutotune: vi.fn(() => Promise.resolve()),
  ProbeNow: vi.fn(() => Promise.resolve([])),
  PreviewDPIArgs: vi.fn(() => Promise.resolve(["serve", "--clean", "--app-mode", "tun"])),
  GetDPIBlacklist: vi.fn(() => Promise.resolve("")),
  SaveDPIBlacklist: vi.fn(() => Promise.resolve()),
  DPIStrategies: vi.fn(),
  GetDPIAutoHostlist: vi.fn(() => Promise.resolve([])),
  SaveDPIAutoHostlist: vi.fn(() => Promise.resolve()),
  RetryZapret2: vi.fn(() => Promise.resolve()),
  RetryDPI: vi.fn(() => Promise.resolve()),
  DPIEngineDir: vi.fn(() => Promise.resolve("")),
}));
vi.mock("../../app/api", () => ({ Service: svc }));

const strategiesFor = () =>
  Promise.resolve([
    { id: "s-split", name: { vi: "Nhẹ", en: "Light" } },
    { id: "s-disorder", name: { vi: "Vừa", en: "Medium" } },
    { id: "s-fake", name: { vi: "Mạnh", en: "Strong" } },
    { id: "s-fake-disorder", name: { vi: "Rất mạnh", en: "Extreme" } },
  ]);

const base = {
  version: 5,
  language: "vi",
  mode: "full",
  probeSites: ["youtube.com"],
  dpi: {
    enabled: true,
    engine: "spoofdpi",
    preset: "light",
    customArgs: "",
    scope: "all",
    zapret2: { strategy: "z-split", customArgs: "", autoHostlist: false },
    spoofdpi: { strategy: "s-split", customArgs: "" },
    hideEngineHint: false,
  },
  fragmentDns: { enabled: false, chunks: 5, delayMs: 5 },
};

const withDPI = (dpi: Record<string, unknown>) =>
  useGhost.getState().setSettings({ ...structuredClone(base), dpi: { ...structuredClone(base.dpi), ...dpi } } as any);

const snap = (dpi: Record<string, unknown>) =>
  useGhost.getState().setSnapshot({
    status: "protected",
    warnings: [],
    servers: [],
    dpi: { enabled: true, running: true, engine: "spoofdpi", preset: "s-split", fallback: false, tun: "", routes: 0, ...dpi },
  } as any);

const lastSaved = () => {
  const c = svc.SaveSettings.mock.calls as any[][];
  return c[c.length - 1][0];
};

beforeAll(() => initI18n("vi"));
beforeEach(() => {
  vi.clearAllMocks();
  svc.DPIInfo.mockResolvedValue({
    engines: [{ id: "spoofdpi", exe: "spoofdpi" }],
    mechanism: "utun (selective routing)",
    avExclusions: false,
    scopeLocked: true,
    hasAutoHostlist: false,
    groups: MACOS_GROUPS,
  });
  svc.DPIStrategies.mockImplementation(strategiesFor as any);
  svc.PreviewDPIArgs.mockResolvedValue(["serve", "--clean", "--app-mode", "tun"]);
  svc.GetDPIBlacklist.mockResolvedValue("");
  useGhost.getState().reset();
  withDPI({});
  snap({});
});

test("hides engine selector, scope selector, AV exclusions and auto-hostlist when capabilities say so", async () => {
  snap({ fallback: true });
  render(<Dpi />);

  expect(await screen.findByRole("button", { name: "Steam" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Discord" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "YouTube" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "X (Twitter)" })).toBeInTheDocument();

  // Engine selector panel/buttons and engine hint are hidden
  expect(screen.queryByRole("button", { name: /SpoofDPI/i })).toBeNull();
  expect(screen.queryByRole("button", { name: /zapret2/i })).toBeNull();
  expect(screen.queryByRole("button", { name: /GoodbyeDPI/i })).toBeNull();
  expect(screen.queryByText(/Thử engine mới zapret2/)).toBeNull();

  // Scope All/Blacklist chips are hidden; blacklist textarea is always visible
  expect(screen.queryByRole("button", { name: "Mọi kết nối" })).toBeNull();
  expect(screen.queryByRole("button", { name: /Danh sách đen/ })).toBeNull();
  expect(screen.getByRole("textbox", { name: "Danh sách đen (mỗi dòng một domain)" })).toBeInTheDocument();

  // Auto-hostlist toggle and AV exclusions banner are hidden
  expect(screen.queryByRole("switch", { name: "Tự phát hiện trang bị can thiệp" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Thử lại zapret2" })).toBeNull();

  // Mechanism and command preview remain visible
  expect(screen.getByText(/utun \(selective routing\)/)).toBeInTheDocument();
  await waitFor(() => expect(screen.getByLabelText("Dòng lệnh").textContent).toContain("spoofdpi serve --clean"));
});

test("toggling a domain group adds/removes its domains and saves", async () => {
  render(<Dpi />);
  const steamBtn = await screen.findByRole("button", { name: "Steam" });
  expect(steamBtn).toHaveAttribute("aria-pressed", "false");

  fireEvent.click(steamBtn);
  await waitFor(() => expect(svc.SaveDPIBlacklist).toHaveBeenCalledTimes(1));
  const added = (svc.SaveDPIBlacklist.mock.calls[0] as any[])[0] as string;
  for (const d of ["steampowered.com", "steamcommunity.com", "steamstatic.com", "steam-chat.com", "s.team"]) {
    expect(added).toContain(d);
  }
  await waitFor(() => expect(steamBtn).toHaveAttribute("aria-pressed", "true"));

  fireEvent.click(steamBtn);
  await waitFor(() => expect(svc.SaveDPIBlacklist).toHaveBeenCalledTimes(2));
  const removed = (svc.SaveDPIBlacklist.mock.calls[1] as any[])[0] as string;
  for (const d of ["steampowered.com", "steamcommunity.com", "steamstatic.com", "steam-chat.com", "s.team"]) {
    expect(removed).not.toContain(d);
  }
  await waitFor(() => expect(steamBtn).toHaveAttribute("aria-pressed", "false"));
});

test("prompts user to pick a group when DPI is enabled with an empty list", async () => {
  render(<Dpi />);
  expect(await screen.findByText(/Chọn ít nhất một nhóm trang/)).toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Steam" }));
  await waitFor(() => expect(svc.SaveDPIBlacklist).toHaveBeenCalled());
  await waitFor(() => expect(screen.queryByText(/Chọn ít nhất một nhóm trang/)).toBeNull());
});

test("shows TUN interface and active route count while running", async () => {
  snap({ enabled: true, running: true, engine: "spoofdpi", preset: "s-split", tun: "utun11", routes: 14 });
  render(<Dpi />);
  expect(await screen.findByText(/SpoofDPI đã chạy \(preset Nhẹ\)/)).toBeInTheDocument();
  expect(screen.getByText(/utun11/)).toBeInTheDocument();
  expect(screen.getByText(/14/)).toBeInTheDocument();
});

test("shows DPI_VPN_ACTIVE, DPI_ROUTE_FAILED, and DPI_ENGINE_CRASHED with retry button", async () => {
  snap({ enabled: true, running: false, error: { code: "DPI_VPN_ACTIVE" } });
  const { rerender } = render(<Dpi />);
  expect(await screen.findByText(/VPN đang giữ đường mặc định/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Thử lại vượt DPI" })).toBeNull();

  snap({ enabled: true, running: false, error: { code: "DPI_ROUTE_FAILED" } });
  rerender(<Dpi />);
  expect(await screen.findByText(/Không đặt được route cho vượt DPI/)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Thử lại vượt DPI" }));
  await waitFor(() => expect(svc.RetryDPI).toHaveBeenCalledTimes(1));

  snap({ enabled: true, running: false, error: { code: "DPI_ENGINE_CRASHED" } });
  rerender(<Dpi />);
  expect(await screen.findByText(/Vượt DPI đã dừng sau nhiều lần lỗi/)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Thử lại vượt DPI" }));
  await waitFor(() => expect(svc.RetryDPI).toHaveBeenCalledTimes(2));
});

test("saves spoofdpi strategy and custom args to settings.dpi.spoofdpi", async () => {
  render(<Dpi />);
  await waitFor(() => expect(svc.DPIStrategies).toHaveBeenCalledWith("spoofdpi"));
  const sel = screen.getByRole("combobox", { name: "preset" }) as HTMLSelectElement;
  await waitFor(() => expect(screen.getByRole("option", { name: "Mạnh" })).toBeInTheDocument());
  expect(screen.queryByRole("option", { name: "Mode 1" })).toBeNull();

  fireEvent.change(sel, { target: { value: "s-fake" } });
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect(lastSaved().dpi.spoofdpi.strategy).toBe("s-fake");
  expect(lastSaved().dpi.zapret2.strategy).toBe("z-split");
  expect(lastSaved().dpi.preset).toBe("light");

  fireEvent.change(sel, { target: { value: "custom" } });
  const box = screen.getByRole("textbox", { name: "Tham số tự nhập" });
  fireEvent.change(box, { target: { value: "--desync-tls-split-mode chunk:5" } });
  fireEvent.blur(box);
  await waitFor(() => expect(lastSaved().dpi.spoofdpi).toEqual({ strategy: "custom", customArgs: "--desync-tls-split-mode chunk:5" }));
  expect(lastSaved().dpi.customArgs).toBe("");
  expect(lastSaved().dpi.zapret2.customArgs).toBe("");
});

test("rapid domain group clicks while a save is pending do not overwrite each other", async () => {
  let resolveFirst!: () => void;
  svc.SaveDPIBlacklist.mockImplementationOnce(
    () =>
      new Promise<void>((r) => {
        resolveFirst = r;
      }),
  );

  render(<Dpi />);
  const steamBtn = await screen.findByRole("button", { name: "Steam" });
  const discordBtn = screen.getByRole("button", { name: "Discord" });

  // Click Steam and immediately click Discord before the first save resolves.
  fireEvent.click(steamBtn);
  fireEvent.click(discordBtn);

  expect(svc.SaveDPIBlacklist).toHaveBeenCalledTimes(1);
  expect(steamBtn).toBeDisabled();
  expect(discordBtn).toBeDisabled();

  resolveFirst();
  await waitFor(() => expect(steamBtn).toHaveAttribute("aria-pressed", "true"));
  await waitFor(() => expect(discordBtn).toBeEnabled());

  // Now clicking Discord preserves Steam's domains as well as adding Discord's.
  fireEvent.click(discordBtn);
  await waitFor(() => expect(svc.SaveDPIBlacklist).toHaveBeenCalledTimes(2));
  const secondSaved = (svc.SaveDPIBlacklist.mock.calls[1] as any[])[0] as string;
  expect(secondSaved).toContain("steampowered.com");
  expect(secondSaved).toContain("discord.com");
});

test("reloads blacklist and group toggles after FixSite bypass adds domains", async () => {
  const steamList = "steampowered.com\nsteamcommunity.com\nsteamstatic.com\nsteam-chat.com\ns.team\n";
  svc.GetDPIBlacklist.mockResolvedValueOnce("").mockResolvedValueOnce(steamList);

  render(<Dpi />);
  const steamBtn = await screen.findByRole("button", { name: "Steam" });
  expect(steamBtn).toHaveAttribute("aria-pressed", "false");
  expect(screen.getByText(/Chọn ít nhất một nhóm trang/)).toBeInTheDocument();

  act(() => {
    useGhost.getState().setSnapshot({
      ...useGhost.getState().snapshot,
      fix: { site: "store.steampowered.com", step: 3, outcome: "bypass" },
    } as any);
  });

  await waitFor(() => expect(steamBtn).toHaveAttribute("aria-pressed", "true"));
  expect(screen.queryByText(/Chọn ít nhất một nhóm trang/)).toBeNull();
  expect(screen.getByRole("textbox", { name: "Danh sách đen (mỗi dòng một domain)" })).toHaveValue(steamList);
});

test("reloading blacklist after FixSite preserves unsaved editor edits", async () => {
  const steamList = "steampowered.com\nsteamcommunity.com\nsteamstatic.com\nsteam-chat.com\ns.team\n";
  svc.GetDPIBlacklist.mockResolvedValueOnce("youtube.com\n").mockResolvedValueOnce("youtube.com\n" + steamList);

  render(<Dpi />);
  const box = (await screen.findByRole("textbox", { name: "Danh sách đen (mỗi dòng một domain)" })) as HTMLTextAreaElement;
  await waitFor(() => expect(box.value).toBe("youtube.com\n"));

  fireEvent.change(box, { target: { value: "youtube.com\ncustom-draft.example\n" } });

  act(() => {
    useGhost.getState().setSnapshot({
      ...useGhost.getState().snapshot,
      fix: { site: "store.steampowered.com", step: 3, outcome: "bypass" },
    } as any);
  });

  await waitFor(() => expect(svc.GetDPIBlacklist).toHaveBeenCalledTimes(2));
  expect(box.value).toBe("youtube.com\ncustom-draft.example\n");
});
