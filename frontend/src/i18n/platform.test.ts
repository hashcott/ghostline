import { beforeAll, expect, test } from "vitest";
import i18n, { applyPlatform, initI18n, LANGS, type Lang } from "./index";
import en from "./en.json";
import vi from "./vi.json";
import zh from "./zh.json";
import zhTW from "./zh-TW.json";
import es from "./es.json";
import de from "./de.json";
import ja from "./ja.json";
import ko from "./ko.json";
import fr from "./fr.json";
import ru from "./ru.json";
import tr from "./tr.json";
import ptBR from "./pt-BR.json";
import uk from "./uk.json";
import ar from "./ar.json";
import enLinux from "./en.linux.json";
import viLinux from "./vi.linux.json";
import zhLinux from "./zh.linux.json";
import zhTWLinux from "./zh-TW.linux.json";
import esLinux from "./es.linux.json";
import deLinux from "./de.linux.json";
import jaLinux from "./ja.linux.json";
import koLinux from "./ko.linux.json";
import frLinux from "./fr.linux.json";
import ruLinux from "./ru.linux.json";
import trLinux from "./tr.linux.json";
import ptBRLinux from "./pt-BR.linux.json";
import ukLinux from "./uk.linux.json";
import arLinux from "./ar.linux.json";
import enDarwin from "./en.darwin.json";
import viDarwin from "./vi.darwin.json";
import zhDarwin from "./zh.darwin.json";
import zhTWDarwin from "./zh-TW.darwin.json";
import esDarwin from "./es.darwin.json";
import deDarwin from "./de.darwin.json";
import jaDarwin from "./ja.darwin.json";
import koDarwin from "./ko.darwin.json";
import frDarwin from "./fr.darwin.json";
import ruDarwin from "./ru.darwin.json";
import trDarwin from "./tr.darwin.json";
import ptBRDarwin from "./pt-BR.darwin.json";
import ukDarwin from "./uk.darwin.json";
import arDarwin from "./ar.darwin.json";

type Tree = { [k: string]: string | Tree };
const keys = (o: Tree, p = ""): string[] =>
  Object.entries(o).flatMap(([k, v]) => (typeof v === "string" ? [p + k] : keys(v, p + k + ".")));
const values = (o: Tree): string[] => Object.values(o).flatMap((v) => (typeof v === "string" ? [v] : values(v)));

const baseBundles: Record<Lang, Tree> = {
  vi, en, zh, "zh-TW": zhTW, es, de, ja, ko, fr, ru, tr, "pt-BR": ptBR, uk, ar,
};
const linuxBundles: Record<Lang, Tree> = {
  vi: viLinux, en: enLinux, zh: zhLinux, "zh-TW": zhTWLinux, es: esLinux, de: deLinux,
  ja: jaLinux, ko: koLinux, fr: frLinux, ru: ruLinux, tr: trLinux, "pt-BR": ptBRLinux, uk: ukLinux, ar: arLinux,
};
const darwinBundles: Record<Lang, Tree> = {
  vi: viDarwin, en: enDarwin, zh: zhDarwin, "zh-TW": zhTWDarwin, es: esDarwin, de: deDarwin,
  ja: jaDarwin, ko: koDarwin, fr: frDarwin, ru: ruDarwin, tr: trDarwin, "pt-BR": ptBRDarwin, uk: ukDarwin, ar: arDarwin,
};

beforeAll(() => initI18n("en"));

test("windows keeps base strings", () => {
  applyPlatform("windows");
  expect(i18n.t("errors.SYSPROXY_FAILED.message")).toBe("Could not set the Windows system proxy");
});

test("linux overrides replace Windows wording across all languages", async () => {
  applyPlatform("linux");
  for (const lang of LANGS) {
    await i18n.changeLanguage(lang);
    expect(i18n.t("errors.SYSPROXY_FAILED.message"), lang).not.toMatch(/Windows/);
    expect(i18n.t("proxy.lan.public"), lang).not.toMatch(/Windows/);
  }
  await i18n.changeLanguage("en");
});

test("linux bundles have the same keys in all 14 languages", () => {
  const enKeys = keys(enLinux as Tree).sort();
  for (const lang of LANGS) {
    expect(keys(linuxBundles[lang]).sort(), lang).toEqual(enKeys);
  }
});

test("every linux key exists in every base bundle", () => {
  const bases = LANGS.map((l) => [l, new Set(keys(baseBundles[l]))] as const);
  for (const k of keys(enLinux as Tree)) {
    for (const [lang, base] of bases) expect(base.has(k), `${lang}:${k}`).toBe(true);
  }
});

test("no linux override mentions Windows", () => {
  for (const lang of LANGS) {
    for (const v of values(linuxBundles[lang])) {
      expect(v, lang).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V/);
    }
  }
});

test("darwin overrides replace Windows wording across all languages", async () => {
  applyPlatform("darwin");
  const trayMatchers: Record<Lang, RegExp> = {
    en: /menu bar/i,
    vi: /thanh menu/i,
    zh: /菜单栏/,
    "zh-TW": /選單列/,
    es: /barra de menús/i,
    de: /Menüleiste/i,
    ja: /メニューバー/,
    ko: /메뉴 막대/,
    fr: /barre de menus/i,
    ru: /строке меню/i,
    tr: /menü çubuğ/i,
    "pt-BR": /barra de menus/i,
    uk: /рядку меню|рядок меню/i,
    ar: /شريط القوائم/,
  };
  for (const lang of LANGS) {
    await i18n.changeLanguage(lang);
    expect(i18n.t("errors.SYSPROXY_FAILED.message"), lang).not.toMatch(/Windows/);
    expect(i18n.t("settings.closeToTray"), lang).toMatch(trayMatchers[lang]);
    expect(i18n.t("errors.AUTOTUNE_NO_PRESET.message"), lang).toMatch(/IP/i);
  }
  await i18n.changeLanguage("en");
});

test("darwin bundles have the same keys in all 14 languages", () => {
  const enKeys = keys(enDarwin as Tree).sort();
  for (const lang of LANGS) {
    expect(keys(darwinBundles[lang]).sort(), lang).toEqual(enKeys);
  }
});

test("every darwin key exists in every base bundle", () => {
  const bases = LANGS.map((l) => [l, new Set(keys(baseBundles[l]))] as const);
  for (const k of keys(enDarwin as Tree)) {
    for (const [lang, base] of bases) expect(base.has(k), `${lang}:${k}`).toBe(true);
  }
});

test("no darwin override mentions Windows or Linux-only tools", () => {
  for (const lang of LANGS) {
    for (const v of values(darwinBundles[lang])) {
      expect(v, lang).not.toMatch(/Windows|Defender|WinDivert|svchost|Hyper-V|pkexec|systemd/);
    }
  }
});
