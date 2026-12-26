import { beforeAll, expect, test } from "vitest";
import i18n, { applyPlatform, initI18n } from "./index";
import en from "./en.json";
import vi from "./vi.json";
import zh from "./zh.json";
import ru from "./ru.json";
import enLinux from "./en.linux.json";
import viLinux from "./vi.linux.json";
import zhLinux from "./zh.linux.json";
import ruLinux from "./ru.linux.json";
import enDarwin from "./en.darwin.json";
import viDarwin from "./vi.darwin.json";
import zhDarwin from "./zh.darwin.json";
import ruDarwin from "./ru.darwin.json";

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
  for (const lang of ["en", "vi", "zh", "ru"] as const) {
    await i18n.changeLanguage(lang);
    expect(i18n.t("errors.SYSPROXY_FAILED.message"), lang).not.toMatch(/Windows/);
    expect(i18n.t("proxy.lan.public"), lang).not.toMatch(/Windows/);
  }
  await i18n.changeLanguage("en");
});

test("linux bundles have the same keys in vi, en, zh and ru", () => {
  const enKeys = keys(enLinux as Tree).sort();
  expect(keys(viLinux as Tree).sort()).toEqual(enKeys);
  expect(keys(zhLinux as Tree).sort()).toEqual(enKeys);
  expect(keys(ruLinux as Tree).sort()).toEqual(enKeys);
});

test("every linux key exists in the base bundle", () => {
  const bases = [en, vi, zh, ru].map((b) => new Set(keys(b as Tree)));
  for (const k of keys(enLinux as Tree)) {
    for (const base of bases) expect(base.has(k), k).toBe(true);
  }
});

test("no linux override mentions Windows", () => {
  for (const v of [
    ...values(enLinux as Tree),
    ...values(viLinux as Tree),
    ...values(zhLinux as Tree),
    ...values(ruLinux as Tree),
  ]) {
    expect(v).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V/);
  }
});

test("darwin overrides replace Windows wording", async () => {
  applyPlatform("darwin");
  for (const [lang, trayRe] of [
    ["en", /menu bar/i],
    ["vi", /thanh menu/i],
    ["zh", /菜单栏/],
    ["ru", /строке меню/i],
  ] as const) {
    await i18n.changeLanguage(lang);
    expect(i18n.t("errors.SYSPROXY_FAILED.message"), lang).not.toMatch(/Windows/);
    expect(i18n.t("settings.closeToTray"), lang).toMatch(trayRe);
    expect(i18n.t("errors.AUTOTUNE_NO_PRESET.message"), lang).toMatch(/IP/i);
  }
  await i18n.changeLanguage("en");
});

test("darwin bundles have the same keys in vi, en, zh and ru", () => {
  const enKeys = keys(enDarwin as Tree).sort();
  expect(keys(viDarwin as Tree).sort()).toEqual(enKeys);
  expect(keys(zhDarwin as Tree).sort()).toEqual(enKeys);
  expect(keys(ruDarwin as Tree).sort()).toEqual(enKeys);
});

test("every darwin key exists in the base bundle", () => {
  const bases = [en, vi, zh, ru].map((b) => new Set(keys(b as Tree)));
  for (const k of keys(enDarwin as Tree)) {
    for (const base of bases) expect(base.has(k), k).toBe(true);
  }
});

test("no darwin override mentions Windows or Linux-only tools", () => {
  for (const v of [
    ...values(enDarwin as Tree),
    ...values(viDarwin as Tree),
    ...values(zhDarwin as Tree),
    ...values(ruDarwin as Tree),
  ]) {
    expect(v).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V|pkexec|systemd/);
  }
});
