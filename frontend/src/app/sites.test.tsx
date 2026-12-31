import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { initI18n } from "../i18n";
import { useGhost } from "./store";
import { hostOf } from "./sites";
import { SimpleView } from "../modes/simple/SimpleView";
import { SiteBanner, Sites } from "../modes/full/Sites";

const svc = vi.hoisted(() => ({
  FixSite: vi.fn(() => Promise.resolve()),
  CancelFix: vi.fn(() => Promise.resolve()),
  RemoveSite: vi.fn(() => Promise.resolve()),
  RecheckSites: vi.fn(() => Promise.resolve()),
  SetDPIEnabled: vi.fn(() => Promise.resolve()),
  GetSettings: vi.fn(() => Promise.resolve(null)),
  DPIStrategies: vi.fn(() => Promise.resolve([])),
  ReportIssueURL: vi.fn(() => Promise.resolve("https://github.com/hashcott/ghostline/issues/new?template=bug.yml&version=0.9.2")),
}));
vi.mock("./api", () => ({ Service: svc }));
const browser = vi.hoisted(() => ({ OpenURL: vi.fn((_: string) => Promise.resolve()) }));
vi.mock("@wailsio/runtime", () => ({ Browser: browser }));

const show = (over: object = {}) =>
  act(() =>
    useGhost.getState().setSnapshot({
      status: "protected", warnings: [], servers: ["Cloudflare"], since: new Date().toISOString(), latencyMs: 4, queries: 0, reasons: [],
      dpi: { enabled: true, running: true, engine: "zapret2", preset: "z-split" }, blockedSites: [], probed: true, sites: [], ...over,
    } as any),
  );
const button = (name: string | RegExp) => screen.getByRole("button", { name });
const field = () => screen.getByRole("textbox", { name: "Dán link hoặc tên trang" });

beforeAll(() => initI18n("vi"));
beforeEach(() => {
  vi.clearAllMocks();
  useGhost.getState().reset();
  useGhost.getState().setSettings({ dpi: { enabled: true, engine: "zapret2" }, simple: { checked: true }, probeSites: ["youtube.com", "x.com"] } as any);
  show();
});

test.each([
  ["https://store.steampowered.com/app/730?l=vietnamese", "store.steampowered.com"],
  ["  Discord.com ", "discord.com"],
  ["http://a.example:8080/x", "a.example"],
  ["bücher.example", "xn--bcher-kva.example"],
  ["abc", ""], ["", ""], ["1.2.3.4", ""], ["http://[::1]/", ""], ["two words.com", ""], ["a_b.com", ""],
])("hostOf(%s)", (text, host) => expect(hostOf(text)).toBe(host));

test("simple: add a site from a pasted link", () => {
  render(<SimpleView onOpenLogs={() => {}} />);
  fireEvent.click(button("+ Thêm trang bạn muốn vào"));
  expect(field()).toHaveFocus();
  expect(button("Thêm")).toBeDisabled();
  fireEvent.change(field(), { target: { value: "abc" } });
  fireEvent.click(button("Thêm"));
  expect(screen.getByRole("alert")).toHaveTextContent("Chưa nhận ra tên trang");
  expect(svc.FixSite).not.toHaveBeenCalled();
  fireEvent.change(field(), { target: { value: "https://reddit.com/r/x" } });
  fireEvent.click(button("Thêm"));
  expect(svc.FixSite).toHaveBeenCalledWith("reddit.com");
  show({ fix: { site: "reddit.com", step: 3, index: 2, total: 3, outcome: "" } });
  expect(screen.getByText("Thử cách vượt chặn 2/3…")).toBeInTheDocument();
  show({ fix: { site: "reddit.com", step: 3, outcome: "bypass" } });
  expect(screen.getByRole("status")).toHaveTextContent("Đã vào được");
  expect(button("Xong")).toHaveFocus();
  fireEvent.click(button("Xong"));
  expect(svc.CancelFix).toHaveBeenCalled();
  show();
  expect(button("+ Thêm trang bạn muốn vào")).toBeInTheDocument();
});

test("simple: the daemon's refusal is shown", async () => {
  svc.FixSite.mockRejectedValueOnce(new Error("TOOL_BUSY"));
  render(<SimpleView onOpenLogs={() => {}} />);
  fireEvent.click(button("+ Thêm trang bạn muốn vào"));
  fireEvent.change(field(), { target: { value: "reddit.com" } });
  fireEvent.click(button("Thêm"));
  expect(await screen.findByRole("alert")).not.toBeEmptyDOMElement();
});

test("simple: only offered while connected, and closed by a disconnect", () => {
  render(<SimpleView onOpenLogs={() => {}} />);
  fireEvent.click(button("+ Thêm trang bạn muốn vào"));
  show({ status: "disconnected" });
  expect(screen.queryByRole("textbox")).toBeNull();
  expect(screen.queryByText(/Thêm trang bạn muốn vào/)).toBeNull();
  show();
  expect(screen.queryByRole("textbox")).toBeNull();
});

test("simple: bypass off is turned on before trying again", async () => {
  render(<SimpleView onOpenLogs={() => {}} />);
  show({ fix: { site: "x.com", step: 2, outcome: "off" } });
  fireEvent.click(button("Bật và sửa"));
  await waitFor(() => expect(svc.FixSite).toHaveBeenCalledWith("x.com"));
  expect(svc.SetDPIEnabled).toHaveBeenCalledWith(true);
  expect(svc.SetDPIEnabled.mock.invocationCallOrder[0]).toBeLessThan(svc.FixSite.mock.invocationCallOrder[0]);
});

test("simple: nothing to retry when the user's own list blocks the site", () => {
  render(<SimpleView onOpenLogs={() => {}} />);
  show({ fix: { site: "ads.example", step: 1, outcome: "rule" } });
  expect(screen.getByText(/Bạn đang chặn trang này/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Thử lại" })).toBeNull();
});

test("full: rows show state and offer what fits", async () => {
  show({ sites: [{ host: "youtube.com", state: "moved", addr: "192.0.2.7" }, { host: "x.com", state: "bad" }] });
  render(<Sites />);
  const row = (host: string) => within(screen.getByText(host).closest("li")!);
  expect(row("youtube.com").getByText("✓ Vào được, đã đổi sang 192.0.2.7")).toBeInTheDocument();
  expect(row("youtube.com").queryByRole("button", { name: "Sửa" })).toBeNull();
  fireEvent.click(row("x.com").getByRole("button", { name: "Sửa" }));
  await waitFor(() => expect(svc.FixSite).toHaveBeenCalledWith("x.com"));
  show({ fix: { site: "new.example", step: 1, outcome: "" } });
  expect(row("new.example").getByRole("status")).toHaveTextContent("Kiểm tra trang…");
  expect(row("youtube.com").getByText("Chưa kiểm tra")).toBeInTheDocument();
  show();
  fireEvent.click(button("Bỏ x.com khỏi danh sách"));
  await waitFor(() => expect(svc.GetSettings).toHaveBeenCalled());
  expect(svc.RemoveSite).toHaveBeenCalledWith("x.com");
  fireEvent.click(button("Thử lại tất cả"));
  expect(svc.RecheckSites).toHaveBeenCalled();
  await waitFor(() => expect(button("Thử lại tất cả")).toBeEnabled());
});

test("full: overview speaks up only when a site does not open", () => {
  const { container } = render(<SiteBanner />);
  expect(container).toBeEmptyDOMElement();
  show({ blockedSites: ["x.com"] });
  expect(screen.getByText(/Không vào được x\.com$/)).toBeInTheDocument();
  fireEvent.click(button("Chi tiết"));
  expect(useGhost.getState().page).toBe("dpi");
  fireEvent.click(button("Bỏ qua"));
  expect(container).toBeEmptyDOMElement();
});

test("send result: only what is left in the box reaches the form", async () => {
  render(<Sites />);
  expect(screen.queryByRole("button", { name: "Gửi kết quả" })).toBeNull(); // nothing checked yet
  show({ sites: [{ host: "x.com", state: "blocked" }, { host: "private.example", state: "ok" }, { host: "youtube.com", state: "none" }] });
  fireEvent.click(button("Gửi kết quả"));
  const box = screen.getByRole("textbox", { name: "Gửi kết quả" });
  expect(box).toHaveValue("bypass: zapret2/z-split\nx.com: blocked\nprivate.example: ok");
  expect(browser.OpenURL).not.toHaveBeenCalled();
  fireEvent.change(box, { target: { value: "bypass: zapret2/z-split\nx.com: blocked" } });
  fireEvent.click(button("Mở biểu mẫu ↗"));
  await waitFor(() => expect(browser.OpenURL).toHaveBeenCalled());
  const q = new URL(browser.OpenURL.mock.calls[0][0]).searchParams;
  expect(Object.fromEntries(q)).toEqual({ template: "network.yml", version: "0.9.2", result: "bypass: zapret2/z-split\nx.com: blocked" });
});

test("simple: a finished fix can be sent, a site the user blocks cannot", () => {
  render(<SimpleView onOpenLogs={() => {}} />);
  show({ fix: { site: "roblox.com", step: 3, outcome: "bypass" } });
  fireEvent.click(button("Gửi kết quả"));
  expect(screen.getByRole("textbox", { name: "Gửi kết quả" })).toHaveValue("bypass: zapret2/z-split\nroblox.com: bypass");
  show({ fix: { site: "roblox.com", step: 1, outcome: "rule" } });
  expect(screen.queryByRole("button", { name: "Gửi kết quả" })).toBeNull();
});
