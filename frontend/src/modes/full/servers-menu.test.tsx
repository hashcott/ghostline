import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { Servers } from "./pages/Servers";
import { ConnectError } from "../../components/ConnectError";
import { useGhost } from "../../app/store";
import { initI18n } from "../../i18n";

const rows = [
  { server: { id: "cf", name: "Cloudflare", protocol: "doh", address: "https://cloudflare-dns.com/dns-query", ips: ["1.1.1.1"], tags: ["no-filter"], source: "builtin" }, result: { serverId: "cf", ok: true, latency: 18e6 }, inUse: true, pinned: false },
  { server: { id: "q9", name: "Quad9", protocol: "dot", address: "tls://dns.quad9.net", tags: ["no-filter"], source: "builtin" }, result: { serverId: "q9", ok: true, latency: 24e6 }, inUse: false, pinned: true },
  { server: { id: "my", name: "My DoH", protocol: "doh", address: "https://my.example/dns-query", tags: [], source: "custom" }, inUse: false, pinned: false },
];

const svc = vi.hoisted(() => ({
  ListServers: vi.fn(),
  SetPinned: vi.fn(() => Promise.resolve()),
  SetPinnedMany: vi.fn(() => Promise.resolve()),
  UseOnlyServer: vi.fn(() => Promise.resolve()),
  CheckServer: vi.fn(),
  RemoveCustomServer: vi.fn(() => Promise.resolve()),
  SaveSettings: vi.fn(() => Promise.resolve()),
  GetSettings: vi.fn(),
  Connect: vi.fn(() => Promise.resolve()),
  Disconnect: vi.fn(() => Promise.resolve()),
  ScanAll: vi.fn(() => Promise.resolve()),
  CancelScan: vi.fn(() => Promise.resolve()),
}));
vi.mock("../../app/api", () => ({ Service: svc }));

const settings = { pinnedOnly: false, pinned: ["q9"], includeTags: ["no-filter"], fragmentDns: { enabled: false } };
const clipboard = { writeText: vi.fn(() => Promise.resolve()) };

beforeAll(() => {
  initI18n("vi");
  Object.assign(navigator, { clipboard });
});
beforeEach(() => {
  vi.clearAllMocks();
  svc.ListServers.mockResolvedValue(structuredClone(rows));
  svc.GetSettings.mockResolvedValue(structuredClone(settings));
  useGhost.getState().reset();
  useGhost.getState().setSettings(structuredClone(settings) as any);
});

const rowOf = async (name: string) => (await screen.findByText(name)).closest("tr")!;
const openMenu = async (name: string) => {
  fireEvent.contextMenu(await rowOf(name), { clientX: 100, clientY: 120 });
  return screen.getByRole("menu");
};

test("right-click shows the row actions; copy IP only with IPs, delete only for custom", async () => {
  render(<Servers />);
  let menu = await openMenu("Cloudflare");
  const items = within(menu).getAllByRole("menuitem").map((i) => i.textContent);
  expect(items).toEqual(["★ Ghim", "Chỉ dùng máy chủ này", "Kiểm tra lại", "Sao chép địa chỉ", "Sao chép IP"]);
  fireEvent.click(within(menu).getByRole("menuitem", { name: "Sao chép địa chỉ" }));
  expect(clipboard.writeText).toHaveBeenCalledWith("https://cloudflare-dns.com/dns-query");
  expect(screen.queryByRole("menu")).not.toBeInTheDocument();

  menu = await openMenu("Quad9");
  expect(within(menu).getByRole("menuitem", { name: "☆ Bỏ ghim" })).toBeInTheDocument();
  expect(within(menu).queryByRole("menuitem", { name: "Sao chép IP" })).not.toBeInTheDocument();
  fireEvent.keyDown(menu, { key: "Escape" });
  expect(screen.queryByRole("menu")).not.toBeInTheDocument();

  const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
  menu = await openMenu("My DoH");
  fireEvent.click(within(menu).getByRole("menuitem", { name: "✕ Xoá" }));
  expect(svc.RemoveCustomServer).not.toHaveBeenCalled();
  menu = await openMenu("My DoH");
  fireEvent.click(within(menu).getByRole("menuitem", { name: "✕ Xoá" }));
  await waitFor(() => expect(svc.RemoveCustomServer).toHaveBeenCalledWith("my"));
  confirm.mockRestore();
});

test("menu pin and re-check update the row", async () => {
  svc.CheckServer.mockResolvedValueOnce({ ...rows[2], result: { serverId: "my", ok: true, latency: 7e6 } });
  render(<Servers />);
  fireEvent.click(within(await openMenu("Cloudflare")).getByRole("menuitem", { name: "★ Ghim" }));
  await waitFor(() => expect(svc.SetPinned).toHaveBeenCalledWith("cf", true));
  fireEvent.click(within(await openMenu("My DoH")).getByRole("menuitem", { name: "Kiểm tra lại" }));
  await waitFor(() => expect(svc.CheckServer).toHaveBeenCalledWith("my"));
  expect(await within(await rowOf("My DoH")).findByText("7 ms")).toBeInTheDocument();
});

test("use only this server asks when other pins exist, then reconnects if connected", async () => {
  useGhost.getState().setSnapshot({ status: "protected", warnings: [], servers: [], dpi: {} } as any);
  const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
  render(<Servers />);
  fireEvent.click(within(await openMenu("Cloudflare")).getByRole("menuitem", { name: "Chỉ dùng máy chủ này" }));
  expect(confirm).toHaveBeenCalledTimes(1);
  expect(svc.UseOnlyServer).not.toHaveBeenCalled();
  fireEvent.click(within(await openMenu("Cloudflare")).getByRole("menuitem", { name: "Chỉ dùng máy chủ này" }));
  await waitFor(() => expect(svc.UseOnlyServer).toHaveBeenCalledWith("cf"));
  await waitFor(() => expect(svc.Connect).toHaveBeenCalled());
  expect(svc.Disconnect).toHaveBeenCalled();
});

test("keyboard: Shift+F10 on a row opens the menu, arrows and Enter run an item", async () => {
  render(<Servers />);
  const row = await rowOf("Cloudflare");
  row.focus();
  fireEvent.keyDown(row, { key: "F10", shiftKey: true });
  const menu = screen.getByRole("menu");
  fireEvent.keyDown(menu, { key: "ArrowDown" }); // ★ ghim → ⚡ chỉ dùng…
  fireEvent.keyDown(menu, { key: "ArrowDown" }); // → ⟳ kiểm tra lại
  svc.CheckServer.mockResolvedValueOnce(rows[0]);
  fireEvent.keyDown(menu, { key: "Enter" });
  await waitFor(() => expect(svc.CheckServer).toHaveBeenCalledWith("cf"));
});

test("pinned-only switch is disabled with nothing pinned; unpin all turns it off", async () => {
  svc.ListServers.mockResolvedValue(rows.map((r) => ({ ...r, pinned: false })));
  render(<Servers />);
  await rowOf("Cloudflare");
  const sw = screen.getByRole("switch", { name: "Chỉ dùng máy chủ đã ghim" });
  expect(sw).toBeDisabled();
  const hint = "ⓘ Chưa ghim máy chủ nào. Bấm ☆ hoặc double-click một dòng để ghim; cần có ít nhất một máy chủ ghim mới bật được \"chỉ dùng máy chủ đã ghim\".";
  expect(screen.queryByText(hint)).not.toBeInTheDocument(); // tooltip only, no extra line
  expect(sw.closest("[title]")?.getAttribute("title")).toBe(hint);
});

test("unpin all with pinned-only on reloads settings (Go turns it off)", async () => {
  useGhost.getState().setSettings({ ...structuredClone(settings), pinnedOnly: true } as any);
  render(<Servers />);
  await rowOf("Quad9");
  fireEvent.click(screen.getByRole("button", { name: "★ Đã ghim (1)" }));
  fireEvent.click(screen.getByRole("button", { name: "Bỏ ghim tất cả" }));
  await waitFor(() => expect(svc.GetSettings).toHaveBeenCalled());
  await waitFor(() => expect(useGhost.getState().settings?.pinnedOnly).toBe(false));
});

test("NO_PINNED_SERVERS error offers opening Servers and turning pinned-only off", async () => {
  useGhost.getState().setSettings({ ...structuredClone(settings), pinnedOnly: true, mode: "simple" } as any);
  useGhost.getState().setSnapshot({ status: "error", error: { code: "NO_PINNED_SERVERS", params: { checked: 0 } }, warnings: [], dpi: {} } as any);
  const onOpenServers = vi.fn();
  render(<ConnectError onOpenServers={onOpenServers} onOpenLogs={() => {}} />);
  expect(screen.getByText(/Chưa có máy chủ ghim nào dùng được/i)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Mở trang máy chủ" }));
  expect(onOpenServers).toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Tắt chỉ dùng máy chủ ghim" }));
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect((svc.SaveSettings.mock.calls[0] as any[])[0].pinnedOnly).toBe(false);
  await waitFor(() => expect(svc.Connect).toHaveBeenCalled());
});

test("connect errors are shown in Advanced mode too", async () => {
  act(() => useGhost.getState().setSnapshot({ status: "error", error: { code: "NO_SERVERS", params: { checked: 3, elapsed: 2 } }, warnings: [], dpi: {} } as any));
  render(<ConnectError onOpenServers={() => {}} onOpenLogs={() => {}} />);
  expect(screen.getByRole("alert")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Thử lại" })).toBeInTheDocument();
});

test("double-click a row toggles its pin", async () => {
  render(<Servers />);
  fireEvent.doubleClick(await rowOf("Cloudflare"));
  await waitFor(() => expect(svc.SetPinned).toHaveBeenCalledWith("cf", true));
  fireEvent.doubleClick(await rowOf("Quad9"));
  await waitFor(() => expect(svc.SetPinned).toHaveBeenCalledWith("q9", false));
});

test("searching does not add anything to the title row", async () => {
  render(<Servers />);
  await rowOf("Cloudflare");
  const head = screen.getByRole("searchbox", { name: "Tìm máy chủ" }).closest("[data-row=head]") as HTMLElement;
  const before = head.querySelectorAll("button").length;
  fireEvent.change(screen.getByRole("searchbox", { name: "Tìm máy chủ" }), { target: { value: "doh" } });
  const pinRow = screen.getByRole("switch", { name: "Chỉ dùng máy chủ đã ghim" }).closest("[data-row=pin]") as HTMLElement;
  expect(within(pinRow).getByRole("button", { name: "★ Ghim 2 kết quả" })).toBeInTheDocument();
  expect(within(pinRow).getByText(/khớp 2/)).toBeInTheDocument();
  // only the ✕ inside the search box appears in the title row
  expect(head.querySelectorAll("button").length).toBe(before + 1);
  expect(within(head).getByRole("button", { name: "Xoá tìm kiếm" }).closest("[data-search]")).toBeTruthy();
});

test("search ignores the base64 inside sdns:// stamps", async () => {
  svc.ListServers.mockResolvedValue([
    ...structuredClone(rows),
    { server: { id: "st", name: "Circl Doh", protocol: "doh", address: "sdns://AgcAAAAAAAAADadgXyZ", tags: ["no-filter"], source: "dnscrypt" }, inUse: false, pinned: false },
  ]);
  render(<Servers />);
  await rowOf("Circl Doh");
  const box = screen.getByRole("searchbox", { name: "Tìm máy chủ" });
  fireEvent.change(box, { target: { value: "adg" } });
  expect(screen.queryByText("Circl Doh")).not.toBeInTheDocument();
  fireEvent.change(box, { target: { value: "sdns" } });
  expect(screen.getByText("Circl Doh")).toBeInTheDocument();
});

test("the page says what a pass means, with the test domain, and links to change it", async () => {
  useGhost.getState().setSettings({ ...structuredClone(settings), testDomain: "cloudflare.com\nyoutube.com" } as any);
  const rs = structuredClone(rows) as any[];
  rs.push({ server: { id: "ad", name: "AdGuard", protocol: "doh", address: "https://dns.adguard.com/dns-query", tags: ["adblock"], source: "builtin" }, result: { serverId: "ad", ok: true, latency: 9e6 }, inUse: false, pinned: false, auto: false });
  rs.forEach((r) => (r.auto ??= true));
  svc.ListServers.mockResolvedValue(rs);
  render(<Servers />);
  const rule = screen.getByTestId("pass-rule");
  expect(rule).toHaveTextContent("Đạt = trả lời đúng cloudflare.com, youtube.com (tên miền đầu 2 lần)");
  expect(rule).toHaveTextContent("Chưa phát hiện được");
  expect(within(await rowOf("AdGuard")).getByText(/không tự chọn/)).toBeInTheDocument();
  expect(within(await rowOf("Quad9")).queryByText(/không tự chọn/)).toBeNull();
  fireEvent.click(within(rule).getByRole("button", { name: /Đổi tên miền thử/ }));
  expect(useGhost.getState().page).toBe("settings");
});

test("scan results show row by row while the scan runs", async () => {
  const rs = structuredClone(rows) as any[];
  rs[2].result = undefined;
  svc.ListServers.mockResolvedValue(rs);
  render(<Servers />);
  expect(within(await rowOf("My DoH")).getByText("Chưa kiểm tra")).toBeInTheDocument();
  act(() => useGhost.getState().setScan({ running: true, done: 1, total: 3, result: { serverId: "my", ok: true, latency: 7e6 } } as any));
  expect(within(await rowOf("My DoH")).getByText("7 ms")).toBeInTheDocument();
  act(() => useGhost.getState().setScan({ running: true, done: 2, total: 3, result: { serverId: "q9", ok: false, reason: "timeout" } } as any));
  expect(within(await rowOf("Quad9")).getByText(/timeout/)).toBeInTheDocument();
  expect(within(await rowOf("My DoH")).getByText("7 ms"), "earlier results stay").toBeInTheDocument();
  expect(svc.ListServers, "loaded on open and when the scan starts, not per result").toHaveBeenCalledTimes(2);
});
