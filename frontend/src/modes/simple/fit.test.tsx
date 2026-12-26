import { afterEach, beforeAll, beforeEach, expect, test, vi } from "vitest";
import { act, render, screen } from "@testing-library/react";
import { SimpleView } from "./SimpleView";
import { useGhost } from "../../app/store";
import { initI18n } from "../../i18n";

vi.mock("../../app/api", () => ({
  Service: new Proxy({}, { get: () => vi.fn().mockResolvedValue([]) }),
}));

const GRAPH = 70;
const HERO = 300; // with the full-size button
let rest = 0; // height of everything under the hero but the graph
let viewHeight = 0;

const connected = {
  status: "protected", step: 0, warnings: [], servers: ["Cloudflare"], since: new Date().toISOString(), latencyMs: 4, queries: 0,
  dpi: { running: true, engine: "zapret2", preset: "z-split" }, probed: true, blockedSites: [],
} as any;
const graph = () => document.querySelector(".spark");
const buttonSize = () => (document.querySelector(".power") as HTMLElement).style.getPropertyValue("--size");
const done = { running: false, engine: "zapret2", preset: "z-split", index: 1, total: 4 } as any;

beforeAll(() => initI18n("vi"));
beforeEach(() => {
  // jsdom has no layout: give the parts the view measures a height.
  vi.spyOn(HTMLElement.prototype, "clientHeight", "get").mockImplementation(function (this: HTMLElement) {
    return this.classList.contains("view") ? viewHeight : 0;
  });
  vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockImplementation(function (this: HTMLElement) {
    if (this.classList.contains("graph")) return GRAPH;
    if (this.classList.contains("bottom")) return rest + (graph() ? GRAPH : 0);
    if (this === document.querySelector(".hero")?.lastElementChild) return HERO - (120 - parseInt(buttonSize()));
    return 0;
  });
  useGhost.getState().reset();
  useGhost.getState().setSettings({ dpi: { enabled: true, engine: "zapret2" }, simple: { checked: true }, probeSites: [] } as any);
  useGhost.getState().setSnapshot(connected);
  for (const latencyMs of [4, 5, 4]) useGhost.getState().pushStats({ latencyMs, queries: 1 } as any);
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

test.each([
  ["everything fits", 500, true, "120px"],
  ["no room for the graph", 440, false, "120px"],
  ["no room even without the graph", 390, false, "84px"],
])("%s", (_name, height, hasGraph, size) => {
  viewHeight = height;
  rest = 100;
  render(<SimpleView onOpenLogs={() => {}} />);
  expect(!!graph()).toBe(hasGraph);
  expect(buttonSize()).toBe(size);
});

test("graph and button size come back when there is room again", () => {
  viewHeight = 500;
  rest = 220;
  render(<SimpleView onOpenLogs={() => {}} />);
  expect(graph()).toBeNull();
  expect(buttonSize()).toBe("84px");
  rest = 100;
  act(() => useGhost.getState().setSnapshot({ ...connected, latencyMs: 5 }));
  expect(graph()).not.toBeNull();
  expect(buttonSize()).toBe("120px");
});

test("the autotune result goes away by itself, a new one shows again", () => {
  viewHeight = 900;
  vi.useFakeTimers();
  render(<SimpleView onOpenLogs={() => {}} />);
  act(() => useGhost.getState().setAutotune(done));
  expect(screen.getByText(/Tự dò đã chọn/)).toBeInTheDocument();
  act(() => vi.advanceTimersByTime(5000));
  expect(screen.getByText(/Tự dò đã chọn/)).toBeInTheDocument();
  act(() => vi.advanceTimersByTime(1500));
  expect(screen.queryByText(/Tự dò đã chọn/)).toBeNull();
  act(() => useGhost.getState().setAutotune({ ...done }));
  expect(screen.getByText(/Tự dò đã chọn/)).toBeInTheDocument();
});
