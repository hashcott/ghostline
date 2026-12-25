import { act } from "react";
import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { Scanner } from "./Scanner";
import { useGhost } from "../../../../app/store";
import { initI18n } from "../../../../i18n";

const row = (id: string, extra: Record<string, unknown> = {}, result: Record<string, unknown> = {}) => ({
  server: { id, name: id.toUpperCase(), protocol: "doh", address: `https://${id}.example/dns-query`, source: "custom", provider: "", tags: [] },
  pinned: false, pasted: false,
  result: { serverId: id, reach: { ok: true }, minMs: 10, medianMs: 20, p90Ms: 30, jitterMs: 2, loss: 0, dnssec: "yes", adFilter: "no", poisoned: [], ...result },
  ...extra,
});

const svc = vi.hoisted(() => ({
  StartAdvancedScan: vi.fn(() => Promise.resolve({ total: 3, skipped: 0, bad: [] as string[] })),
  CountScanServers: vi.fn(() => Promise.resolve(42)),
  CancelAdvancedScan: vi.fn(() => Promise.resolve()),
  AdvancedResults: vi.fn(() => Promise.resolve([] as any[])),
  AddScannedServers: vi.fn(() => Promise.resolve(1)),
  ExportAdvancedCSV: vi.fn(() => Promise.resolve()),
  SetPinnedMany: vi.fn(() => Promise.resolve()),
  UseOnlyServer: vi.fn(() => Promise.resolve()),
  SaveSettings: vi.fn(() => Promise.resolve()),
  GetSettings: vi.fn(() => Promise.resolve(null as any)),
}));
vi.mock("../../../../app/api", () => ({ Service: svc }));

const settings = {
  language: "vi", pinned: [], probeSites: ["youtube.com"],
  tools: { scanner: { rounds: 5, workers: 8, timeoutMs: 3000, maxServers: 500 }, cfscan: { host: "speed.cloudflare.com", maxIps: 2000, want: 50, concurrency: 64, timeoutMs: 2000, speedTest: true, speedBytes: 1048576 } },
};

beforeAll(() => initI18n("vi"));
beforeEach(() => {
  vi.clearAllMocks();
  useGhost.getState().reset();
  useGhost.getState().setSettings(structuredClone(settings) as any);
});

test("start, progress from events, cancel", async () => {
  render(<Scanner />);
  fireEvent.click(screen.getByRole("button", { name: "Quét" }));
  await waitFor(() => expect(svc.StartAdvancedScan).toHaveBeenCalled());
  expect((svc.StartAdvancedScan.mock.calls[0] as any[])[0].filter).toBeTruthy();
  act(() => useGhost.getState().setAdvScan({ done: 1, total: 3, running: true }));
  expect(await screen.findByText("1/3")).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Huỷ" }));
  expect(svc.CancelAdvancedScan).toHaveBeenCalled();
});

test("results load when the scan ends; filters, bulk pin, use only, add pasted, export", async () => {
  svc.AdvancedResults.mockResolvedValue([
    row("aa"),
    row("bb", { pasted: true }, { dnssec: "no" }),
  ]);
  render(<Scanner />);
  act(() => useGhost.getState().setAdvScan({ done: 2, total: 2, running: false }));
  expect(await screen.findByText("AA")).toBeInTheDocument();
  expect(screen.getByText("BB")).toBeInTheDocument();

  fireEvent.click(screen.getByRole("checkbox", { name: "Chỉ server có DNSSEC" }));
  expect(screen.queryByText("BB")).not.toBeInTheDocument();
  fireEvent.click(screen.getByRole("checkbox", { name: "Chỉ server có DNSSEC" }));

  fireEvent.click(screen.getByRole("checkbox", { name: "Chọn AA" }));
  fireEvent.click(screen.getByRole("button", { name: "Ghim mục đã chọn" }));
  await waitFor(() => expect(svc.SetPinnedMany).toHaveBeenCalledWith(["aa"], true));

  const aa = screen.getByText("AA").closest("tr")!;
  fireEvent.click(within(aa).getByRole("button", { name: "Chỉ dùng" }));
  await waitFor(() => expect(svc.UseOnlyServer).toHaveBeenCalledWith("aa"));

  const bb = screen.getByText("BB").closest("tr")!;
  fireEvent.click(within(bb).getByRole("button", { name: "Thêm" }));
  await waitFor(() => expect(svc.AddScannedServers).toHaveBeenCalledWith(["bb"]));

  fireEvent.click(screen.getByRole("button", { name: "Xuất CSV" }));
  expect(svc.ExportAdvancedCSV).toHaveBeenCalled();
});

test("SCAN_TOO_MANY is shown", async () => {
  svc.StartAdvancedScan.mockRejectedValueOnce(new Error("SCAN_TOO_MANY: 501 servers, at most 500 per scan"));
  render(<Scanner />);
  fireEvent.click(screen.getByRole("radio", { name: "Dán danh sách" }));
  fireEvent.change(screen.getByRole("textbox", { name: "Server cần quét" }), { target: { value: "https://a.example/dns-query" } });
  fireEvent.click(screen.getByRole("button", { name: "Quét" }));
  expect(await screen.findByText(/at most 500 per scan/)).toBeInTheDocument();
  expect((svc.StartAdvancedScan.mock.calls[0] as any[])[0]).toEqual({ pasted: "https://a.example/dns-query", poisonDomains: ["youtube.com"] });
});

test("options save tools.scanner and show range errors", async () => {
  svc.SaveSettings.mockRejectedValueOnce(new Error("tools: scanner rounds must be 3..20"));
  render(<Scanner />);
  fireEvent.click(screen.getByText("Tuỳ chọn"));
  const rounds = screen.getByRole("spinbutton", { name: "Số lượt đo" });
  fireEvent.change(rounds, { target: { value: "30" } });
  fireEvent.blur(rounds);
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect((svc.SaveSettings.mock.calls[0] as any[])[0].tools.scanner.rounds).toBe(30);
  expect(await screen.findByText(/3\.\.20/)).toBeInTheDocument();
});

test("the filter shows how many servers match, and a large one is capped at 500", async () => {
  svc.CountScanServers.mockResolvedValue(1325);
  svc.StartAdvancedScan.mockResolvedValueOnce({ total: 500, skipped: 825, bad: [] });
  render(<Scanner />);
  expect(await screen.findByText(/1325 server khớp/)).toBeInTheDocument();
  expect(screen.getByText(/sẽ quét 500 server ưu tiên/)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("checkbox", { name: "dot" }));
  await waitFor(() => expect(svc.CountScanServers).toHaveBeenLastCalledWith({ protocols: ["dot"], tags: [], sources: [], pinnedOnly: false }));
  fireEvent.click(screen.getByRole("button", { name: "Quét" }));
  expect(await screen.findByText(/bỏ qua 825 server/)).toBeInTheDocument();
});

test("the per-scan limit is a setting and drives the notes", async () => {
  useGhost.getState().setSettings({ ...structuredClone(settings), tools: { ...settings.tools, scanner: { ...settings.tools.scanner, maxServers: 800 } } } as any);
  svc.CountScanServers.mockResolvedValue(1325);
  svc.StartAdvancedScan.mockResolvedValueOnce({ total: 800, skipped: 525, bad: [] });
  render(<Scanner />);
  expect(await screen.findByText(/sẽ quét 800 server ưu tiên/)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Quét" }));
  expect(await screen.findByText(/Lượt này quét 800 server ưu tiên, bỏ qua 525/)).toBeInTheDocument();

  fireEvent.click(screen.getByText("Tuỳ chọn"));
  const max = screen.getByRole("spinbutton", { name: "Số server tối đa mỗi lượt quét" });
  expect(max).toHaveValue(800);
  fireEvent.change(max, { target: { value: "2000" } });
  fireEvent.blur(max);
  await waitFor(() => expect(svc.SaveSettings).toHaveBeenCalled());
  expect((svc.SaveSettings.mock.calls[svc.SaveSettings.mock.calls.length - 1] as any[])[0].tools.scanner.maxServers).toBe(2000);
  expect(screen.getByText(/Quét càng nhiều server càng lâu/i)).toBeInTheDocument();
});

test("using one server only asks first when it would drop other pins", async () => {
  const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
  useGhost.getState().setSettings({ ...structuredClone(settings), pinned: ["x", "y"] } as any);
  svc.GetSettings.mockResolvedValueOnce({ ...structuredClone(settings), pinned: ["aa"] });
  svc.AdvancedResults.mockResolvedValueOnce([row("aa")]).mockResolvedValueOnce([row("aa")]);
  render(<Scanner />);
  const btn = await screen.findByRole("button", { name: "Chỉ dùng" });
  fireEvent.click(btn);
  expect(svc.UseOnlyServer).not.toHaveBeenCalled();
  fireEvent.click(btn);
  await waitFor(() => expect(svc.UseOnlyServer).toHaveBeenCalledWith("aa"));
  // The new pins reach the store, so a later save cannot bring the old ones back.
  await waitFor(() => expect(useGhost.getState().settings?.pinned).toEqual(["aa"]));
  confirm.mockRestore();
});
