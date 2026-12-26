import { afterEach, beforeAll, beforeEach, describe, expect, test, vi } from "vitest";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { UpdateModal } from "./UpdateModal";
import { useGhost } from "../app/store";
import { initI18n } from "../i18n";

const svc = vi.hoisted(() => ({
  InstallUpdate: vi.fn(),
  Connect: vi.fn(() => Promise.resolve()),
  GetSnapshot: vi.fn(() =>
    Promise.resolve({
      status: "disconnected",
      step: 0,
      warnings: [],
      servers: [],
      since: "",
      latencyMs: 0,
      queries: 0,
      dpi: { enabled: false, running: false, preset: "light" },
      blockedSites: [],
    }),
  ),
  GetSettings: vi.fn(() =>
    Promise.resolve({ language: "en", mode: "simple", probeSites: [], dpi: {}, fragmentDns: {} }),
  ),
  GetLogs: vi.fn(() => Promise.resolve([])),
  AppInfo: vi.fn(() =>
    Promise.resolve({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      updateNotes: "- Faster startup",
      selfUpdate: true,
    }),
  ),
  ServiceInstall: vi.fn(() => Promise.resolve({ kind: "", outdated: false })),
  SetMode: vi.fn(() => Promise.resolve()),
  SaveSettings: vi.fn(() => Promise.resolve()),
  TermsAccepted: vi.fn(() => Promise.resolve(true)),
}));
vi.mock("../app/api", () => ({ Service: svc }));

const browser = vi.hoisted(() => ({ OpenURL: vi.fn(() => Promise.resolve()) }));
const events = vi.hoisted(() => ({ On: vi.fn(() => () => {}) }));
vi.mock("@wailsio/runtime", () => ({ Browser: browser, Events: events }));

beforeAll(() => initI18n("en"));

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
  useGhost.getState().reset();
});

afterEach(() => {
  localStorage.clear();
});

describe("UpdateModal", () => {
  test("auto-opens in App when update exists and terms are accepted, but not when terms are pending", async () => {
    const { default: App } = await import("../App");

    svc.TermsAccepted.mockResolvedValueOnce(false);
    const { unmount } = render(<App />);
    expect(await screen.findByTestId("terms-text")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).toBeNull();
    unmount();

    useGhost.getState().reset();
    svc.TermsAccepted.mockResolvedValueOnce(true);
    render(<App />);
    const dialog = await screen.findByRole("dialog");
    expect(dialog).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /UPDATE NOW/i })).toBeInTheDocument();
  });

  test("shows prominent CTA and close X only (no Later/Skip), dismisses in-memory without localStorage, and reappears on next window session", () => {
    const setItemSpy = vi.spyOn(Storage.prototype, "setItem");
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      updateNotes: "- Better DPI bypass\n- Lower memory usage",
      selfUpdate: true,
    } as any);

    const { unmount } = render(<UpdateModal />);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /UPDATE NOW/i })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Close" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /later|skip|remind/i })).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(setItemSpy).not.toHaveBeenCalled();
    expect(localStorage.length).toBe(0);
    unmount();

    // Simulate next window session: fresh store + AppInfo loaded again.
    useGhost.getState().reset();
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      selfUpdate: true,
    } as any);
    render(<UpdateModal />);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    setItemSpy.mockRestore();
  });

  test("stays closed if same tag re-emits, but re-opens on openUpdateModal or when a newer tag arrives", () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);

    render(<UpdateModal />);
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();

    // Re-emitting the same tag must NOT re-open.
    act(() => {
      useGhost.getState().setUpdate({ tag: "v0.9.1", url: "https://example/v0.9.1", notes: "- same" });
    });
    expect(screen.queryByRole("dialog")).toBeNull();

    // Explicit showUpdate (e.g. from tray or UpdateAction) re-opens immediately.
    act(() => {
      useGhost.getState().openUpdateModal();
    });
    expect(screen.getByRole("dialog")).toBeInTheDocument();

    // Dismiss again, then announce a newer tag -> must re-open immediately.
    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();

    act(() => {
      useGhost.getState().setUpdate({ tag: "v0.9.2", url: "https://example/v0.9.2", notes: "- newer" });
    });
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Ghostline v0.9.2" })).toBeInTheDocument();
  });

  test("renders release notes strictly as plain text without HTML injection", () => {
    const xss = '<img src=x onerror=alert(1)>';
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      updateNotes: `- Safe bullet\n- ${xss}`,
      selfUpdate: true,
    } as any);

    const { container } = render(<UpdateModal />);
    expect(container.querySelector("img")).toBeNull();
    expect(screen.getByText("Safe bullet")).toBeInTheDocument();
    expect(screen.getByText(xss)).toBeInTheDocument();
  });

  test("progress state: calls InstallUpdate, locks close & Esc, displays determinate % + MB and indeterminate MB when total === -1", () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);
    svc.InstallUpdate.mockReturnValueOnce(new Promise(() => {}));

    render(<UpdateModal />);
    fireEvent.click(screen.getByRole("button", { name: /UPDATE NOW/i }));
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);

    // Close button must be hidden/locked and Esc ignored while installing.
    expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.getByRole("dialog")).toBeInTheDocument();

    // Determinate progress (known total).
    act(() => {
      useGhost.getState().setUpdateProgress({
        stage: "downloading",
        tag: "v0.9.1",
        downloaded: Math.round(14.2 * 1024 * 1024),
        total: Math.round(22.1 * 1024 * 1024),
        percent: 64,
        error: "",
      });
    });
    const bar = screen.getByRole("progressbar");
    expect(bar).toHaveAttribute("aria-valuenow", "64");
    expect(bar).toHaveAttribute("data-indeterminate", "false");
    expect(screen.getByText("64%")).toBeInTheDocument();
    expect(screen.getByText(/14\.2 \/ 22\.1 MB/)).toBeInTheDocument();

    // Indeterminate progress (unknown Content-Length: total === -1).
    act(() => {
      useGhost.getState().setUpdateProgress({
        stage: "downloading",
        tag: "v0.9.1",
        downloaded: Math.round(8.5 * 1024 * 1024),
        total: -1,
        percent: -1,
        error: "",
      });
    });
    const indetBar = screen.getByRole("progressbar");
    expect(indetBar).not.toHaveAttribute("aria-valuenow");
    expect(indetBar).toHaveAttribute("data-indeterminate", "true");
    expect(screen.getByText(/8\.5 MB/)).toBeInTheDocument();
    expect(screen.queryByText("-1%")).toBeNull();
  });

  test("error state on rejected InstallUpdate shows error box, Retry CTA, manual GitHub button, and re-enables close X", async () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      selfUpdate: true,
    } as any);
    svc.InstallUpdate.mockRejectedValueOnce(new Error("UPDATE_INSTALL_FAILED: checksum mismatch"));

    render(<UpdateModal />);
    fireEvent.click(screen.getByRole("button", { name: /UPDATE NOW/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/checksum mismatch/);
    expect(screen.getByRole("button", { name: /RETRY UPDATE/i })).toBeInTheDocument();
    const manualBtn = screen.getByRole("button", { name: /Open manual download on GitHub/i });
    fireEvent.click(manualBtn);
    expect(browser.OpenURL).toHaveBeenCalledWith("https://github.com/hashcott/ghostline/releases/tag/v0.9.1");

    // Close button is re-enabled and works.
    const closeBtn = screen.getByRole("button", { name: "Close" });
    expect(closeBtn).not.toBeDisabled();
    fireEvent.click(closeBtn);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  test("error state on update:progress stage === 'error' unlocks close X and supports Retry", () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);
    svc.InstallUpdate.mockReturnValue(new Promise(() => {}));

    render(<UpdateModal />);
    act(() => {
      useGhost.getState().setUpdateProgress({
        stage: "error",
        tag: "v0.9.1",
        downloaded: 0,
        total: -1,
        percent: -1,
        error: "UPDATE_INSTALL_FAILED: signature invalid",
      });
    });

    expect(screen.getByRole("alert")).toHaveTextContent(/signature invalid/);
    expect(screen.getByRole("button", { name: "Close" })).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /RETRY UPDATE/i }));
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);
  });

  test("Linux manual update shows package badge, Download button using downloadUrl, and copyable command box", async () => {
    const writeText = vi.fn(() => Promise.resolve());
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });

    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      updateDownloadUrl: "https://github.com/hashcott/ghostline/releases/download/v0.9.1/ghostline_0.9.1_amd64.deb",
      updateCommand: "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
      updateKind: "deb",
      selfUpdate: false,
    } as any);

    render(<UpdateModal />);
    expect(screen.getByText(/\.deb package/i)).toBeInTheDocument();
    expect(screen.getByText("curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /DOWNLOAD UPDATE/i }));
    expect(browser.OpenURL).toHaveBeenCalledWith(
      "https://github.com/hashcott/ghostline/releases/download/v0.9.1/ghostline_0.9.1_amd64.deb",
    );

    fireEvent.click(screen.getByRole("button", { name: /Copy/i }));
    expect(writeText).toHaveBeenCalledWith("curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh");
  });

  test("macOS dmg-manual update shows /Applications hint and falls back to release url when downloadUrl is empty", () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://github.com/hashcott/ghostline/releases/tag/v0.9.1",
      updateKind: "dmg-manual",
      selfUpdate: false,
    } as any);

    render(<UpdateModal />);
    expect(screen.getByText(/\/Applications/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: /DOWNLOAD UPDATE/i }));
    expect(browser.OpenURL).toHaveBeenCalledWith("https://github.com/hashcott/ghostline/releases/tag/v0.9.1");
  });

  test("Esc and backdrop click close when idle, and backdrop click is ignored while installing", () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);
    svc.InstallUpdate.mockReturnValueOnce(new Promise(() => {}));

    const { container } = render(<UpdateModal />);
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();

    act(() => useGhost.getState().openUpdateModal());
    expect(screen.getByRole("dialog")).toBeInTheDocument();

    // Backdrop click closes while idle.
    fireEvent.click(container.firstElementChild as HTMLElement);
    expect(screen.queryByRole("dialog")).toBeNull();

    // Reopen and start installing -> backdrop click must be ignored.
    act(() => useGhost.getState().openUpdateModal());
    fireEvent.click(screen.getByRole("button", { name: /UPDATE NOW/i }));
    fireEvent.click(container.firstElementChild as HTMLElement);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  test("Vietnamese locale renders Vietnamese CTA copy", async () => {
    await initI18n("vi");
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);

    render(<UpdateModal />);
    expect(screen.getByRole("button", { name: "↑ CẬP NHẬT NGAY" })).toBeInTheDocument();
    await initI18n("en");
  });

  test("ignores duplicate synchronous clicks in the same tick, and allows Retry after an error", async () => {
    useGhost.getState().setInfo({
      version: "0.9.0",
      portable: false,
      updateTag: "v0.9.1",
      updateUrl: "https://example/v0.9.1",
      selfUpdate: true,
    } as any);
    svc.InstallUpdate
      .mockRejectedValueOnce(new Error("UPDATE_INSTALL_FAILED: network drop"))
      .mockReturnValueOnce(new Promise(() => {}));

    render(<UpdateModal />);
    const updateBtn = screen.getByRole("button", { name: /UPDATE NOW/i });
    act(() => {
      fireEvent.click(updateBtn);
      fireEvent.click(updateBtn);
    });
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(1);

    const retryBtn = await screen.findByRole("button", { name: /RETRY UPDATE/i });
    fireEvent.click(retryBtn);
    expect(svc.InstallUpdate).toHaveBeenCalledTimes(2);
  });
});
