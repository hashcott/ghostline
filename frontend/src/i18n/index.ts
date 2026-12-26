import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import vi from "./vi.json";
import en from "./en.json";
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
import viLinux from "./vi.linux.json";
import enLinux from "./en.linux.json";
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
import viDarwin from "./vi.darwin.json";
import enDarwin from "./en.darwin.json";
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

export const LANGS = [
  "vi",
  "en",
  "zh",
  "zh-TW",
  "es",
  "de",
  "ja",
  "ko",
  "fr",
  "ru",
  "tr",
  "pt-BR",
  "uk",
  "ar",
] as const;
export type Lang = (typeof LANGS)[number];

export const LANG_LABEL: Record<Lang, string> = {
  vi: "Tiếng Việt",
  en: "English",
  zh: "简体中文",
  "zh-TW": "繁體中文",
  es: "Español",
  de: "Deutsch",
  ja: "日本語",
  ko: "한국어",
  fr: "Français",
  ru: "Русский",
  tr: "Türkçe",
  "pt-BR": "Português (Brasil)",
  uk: "Українська",
  ar: "العربية",
};

const RTL_LANGS: ReadonlySet<Lang> = new Set(["ar"]);

export function isRTL(lang: Lang): boolean {
  return RTL_LANGS.has(lang);
}

export function normalizeLang(s: string | undefined): Lang {
  return (LANGS as readonly string[]).includes(s ?? "") ? (s as Lang) : "vi";
}

function applyDocumentLang(lang: Lang) {
  if (typeof document === "undefined") return;
  document.documentElement.lang = lang;
  document.documentElement.dir = isRTL(lang) ? "rtl" : "ltr";
}

let dirBound = false;

export function initI18n(lang: Lang) {
  applyDocumentLang(lang);
  if (!dirBound) {
    dirBound = true;
    i18n.on("languageChanged", (next) => applyDocumentLang(normalizeLang(next)));
  }
  if (i18n.isInitialized) return i18n.changeLanguage(lang);
  return i18n.use(initReactI18next).init({
    resources: {
      vi: { translation: vi },
      en: { translation: en },
      zh: { translation: zh },
      "zh-TW": { translation: zhTW },
      es: { translation: es },
      de: { translation: de },
      ja: { translation: ja },
      ko: { translation: ko },
      fr: { translation: fr },
      ru: { translation: ru },
      tr: { translation: tr },
      "pt-BR": { translation: ptBR },
      uk: { translation: uk },
      ar: { translation: ar },
    },
    lng: lang,
    fallbackLng: "en",
    interpolation: { escapeValue: false }, // React escapes
    returnNull: false,
  });
}

// Wording that differs by OS: the backend's platform picks a bundle that
// overrides the base strings; components never branch on the OS.
const platformBundles: Record<string, Record<Lang, object>> = {
  linux: {
    vi: viLinux,
    en: enLinux,
    zh: zhLinux,
    "zh-TW": zhTWLinux,
    es: esLinux,
    de: deLinux,
    ja: jaLinux,
    ko: koLinux,
    fr: frLinux,
    ru: ruLinux,
    tr: trLinux,
    "pt-BR": ptBRLinux,
    uk: ukLinux,
    ar: arLinux,
  },
  darwin: {
    vi: viDarwin,
    en: enDarwin,
    zh: zhDarwin,
    "zh-TW": zhTWDarwin,
    es: esDarwin,
    de: deDarwin,
    ja: jaDarwin,
    ko: koDarwin,
    fr: frDarwin,
    ru: ruDarwin,
    tr: trDarwin,
    "pt-BR": ptBRDarwin,
    uk: ukDarwin,
    ar: arDarwin,
  },
};
let platformApplied = "";

/** applyPlatform loads the wording for the backend's OS, once. */
export function applyPlatform(platform: string | undefined) {
  if (!platform || platform === platformApplied) return;
  platformApplied = platform;
  const b = platformBundles[platform];
  if (!b) return;
  for (const lang of LANGS) i18n.addResourceBundle(lang, "translation", b[lang], true, true);
}

/**
 * tCode translates a key built from a Go code (errors.<CODE>.message,
 * log.<CODE>, step.<n>). A missing key falls back to the code itself.
 */
export function tCode(key: string, params?: Record<string, unknown>): string {
  if (i18n.exists(key)) return i18n.t(key, params as any) as string;
  // Untranslated: show the code (or free text such as "HTTP 404") between
  // the prefix and the suffix, never the suffix ("message") alone.
  const parts = key.split(".");
  if (parts.length > 2) return parts.slice(1, -1).join(".");
  return parts.length > 1 ? parts[1] : key;
}

export default i18n;

/**
 * describeError turns an error from a Go binding ("CODE" or "CODE: cause")
 * into the translated message; anything else is shown as-is.
 */
export function describeError(e: unknown): string {
  const msg = e instanceof Error ? e.message : String(e);
  const m = /^([A-Z][A-Z0-9_]{2,})(?::\s*([\s\S]*))?$/.exec(msg.trim());
  if (m && i18n.exists(`errors.${m[1]}.message`)) {
    const text = i18n.t(`errors.${m[1]}.message`) as string;
    return m[2] ? `${text} (${m[2]})` : text;
  }
  return msg;
}
