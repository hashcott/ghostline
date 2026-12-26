import { beforeAll, expect, test } from "vitest";
import i18n, { applyPlatform, initI18n } from "./index";
import en from "./en.json";
import vi from "./vi.json";
import enLinux from "./en.linux.json";
import viLinux from "./vi.linux.json";
import enDarwin from "./en.darwin.json";
import viDarwin from "./vi.darwin.json";

type Tree = { [k: string]: string | Tree };
const keys = (o: Tree, p = ""): string[] =>
  Object.entries(o).flatMap(([k, v]) => (typeof v === "string" ? [p + k] : keys(v, p + k + ".")));
const values = (o: Tree): string[] => Object.values(o).flatMap((v) => (typeof v === "string" ? [v] : values(v)));

beforeAll(() => initI18n("en"));

test("windows keeps base strings", () => {
  applyPlatform("windows");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).toBe("Could not set the Windows system proxy");
});

test("linux overrides replace Windows wording", async () => {
  applyPlatform("linux");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).not.toMatch(/Windows/);
  expect(i18n.t("proxy.lan.public")).not.toMatch(/Windows/);
  await i18n.changeLanguage("vi");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).not.toMatch(/Windows/);
  await i18n.changeLanguage("en");
});

test("linux bundles have the same keys in vi and en", () => {
  expect(keys(viLinux as Tree).sort()).toEqual(keys(enLinux as Tree).sort());
});

test("every linux key exists in the base bundle", () => {
  const base = new Set(keys(en as Tree));
  const baseVi = new Set(keys(vi as Tree));
  for (const k of keys(enLinux as Tree)) {
    expect(base.has(k), k).toBe(true);
    expect(baseVi.has(k), k).toBe(true);
  }
});

test("no linux override mentions Windows", () => {
  for (const v of [...values(enLinux as Tree), ...values(viLinux as Tree)]) {
    expect(v).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V/);
  }
});

test("darwin overrides replace Windows wording", async () => {
  applyPlatform("darwin");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).not.toMatch(/Windows/);
  expect(i18n.t("settings.closeToTray")).toMatch(/menu bar/i);
  expect(i18n.t("errors.AUTOTUNE_NO_PRESET.message")).toMatch(/IP/i);
  await i18n.changeLanguage("vi");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).not.toMatch(/Windows/);
  expect(i18n.t("settings.closeToTray")).toMatch(/thanh menu/i);
  expect(i18n.t("errors.AUTOTUNE_NO_PRESET.message")).toMatch(/IP/i);
  await i18n.changeLanguage("en");
});

test("darwin bundles have the same keys in vi and en", () => {
  expect(keys(viDarwin as Tree).sort()).toEqual(keys(enDarwin as Tree).sort());
});

test("every darwin key exists in the base bundle", () => {
  const base = new Set(keys(en as Tree));
  const baseVi = new Set(keys(vi as Tree));
  for (const k of keys(enDarwin as Tree)) {
    expect(base.has(k), k).toBe(true);
    expect(baseVi.has(k), k).toBe(true);
  }
});

test("no darwin override mentions Windows or Linux-only tools", () => {
  for (const v of [...values(enDarwin as Tree), ...values(viDarwin as Tree)]) {
    expect(v).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V|pkexec|systemd/);
  }
});
