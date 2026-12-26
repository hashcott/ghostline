import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Settings } from "./Settings";
import { Sites } from "../Sites";
import { useGhost } from "../../../app/store";
import { initI18n } from "../../../i18n";

const svc = vi.hoisted(() => ({
  ListCerts: vi.fn(() => Promise.resolve([])),
  CheckUpdateNow: vi.fn(),
  ListAdapters: vi.fn(() => Promise.resolve([])),
  DNSInfo: vi.fn(),
  SaveSettings: vi.fn(() => Promise.resolve()),
}));
vi.mock("../../../app/api", () => ({ Service: svc }));
vi.mock("@wailsio/runtime", () => ({ Browser: { OpenURL: vi.fn() } }));

beforeAll(() => initI18n("vi"));
beforeEach(() => {
  vi.clearAllMocks();
  useGhost.getState().reset();
  useGhost.getState().setSettings({
    version: 5, language: "vi", adapters: "auto", adapterGuids: [], bootstrap: ["1.1.1.1:53"], testDomain: "www.google.com",
    maxUpstreams: 5, updates: { checkApp: true, updateServerList: true },
  } as any);
  useGhost.getState().setInfo({ version: "0.6.0", portable: false, updateTag: "", updateUrl: "" } as any);
});

test("linux shows the DNS chain instead of the adapter picker", async () => {
  svc.DNSInfo.mockResolvedValue({ backend: "networkmanager", chain: "NetworkManager → systemd-resolved", interfaces: [], adapterPick: false, adapters: [] });
  render(<Settings />);
  expect(await screen.findByText("NetworkManager → systemd-resolved")).toBeInTheDocument();
  expect(screen.getByText("DNS hệ thống")).toBeInTheDocument();
  expect(screen.queryByText("Chọn tay")).not.toBeInTheDocument();
});

test("windows keeps the adapter picker", async () => {
  svc.DNSInfo.mockResolvedValue({ backend: "windows", chain: "Windows", interfaces: ["Wi-Fi"], adapterPick: true, adapters: [] });
  render(<Settings />);
  expect(await screen.findByText("Chọn tay")).toBeInTheDocument();
  expect(screen.queryByText("DNS hệ thống")).not.toBeInTheDocument();
});

test("settings that arrive after the first render do not break the page", () => {
  const st = useGhost.getState().settings;
  useGhost.setState({ settings: null });
  render(<Settings />);
  act(() => useGhost.setState({ settings: st }));
  expect(screen.getByText("Tên miền thử máy chủ DNS")).toBeInTheDocument();
});

test("the test domain panel sends people with a broken site to the right place", async () => {
  useGhost.getState().setPage("settings");
  render(<><Settings /><Sites /></>);
  expect(screen.getByText(/Có trang không vào được\?/)).toBeInTheDocument();
  fireEvent.click(screen.getByRole("button", { name: "Thêm trang bạn muốn vào ›" }));
  expect(useGhost.getState().page).toBe("dpi");
  await waitFor(() => expect(screen.getByRole("textbox", { name: "Dán link hoặc tên trang" })).toHaveFocus());
});
