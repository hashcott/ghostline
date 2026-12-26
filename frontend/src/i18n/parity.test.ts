import { describe, expect, test } from "vitest";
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
import { initI18n, isRTL, LANGS, tCode, type Lang } from "./index";

const bundles: Record<Lang, Record<string, unknown>> = {
  vi,
  en,
  zh,
  "zh-TW": zhTW,
  es,
  de,
  ja,
  ko,
  fr,
  ru,
  tr,
  "pt-BR": ptBR,
  uk,
  ar,
};

const keys = (o: Record<string, unknown>, p = ""): string[] =>
  Object.entries(o).flatMap(([k, v]) =>
    v && typeof v === "object" ? keys(v as Record<string, unknown>, p + k + ".") : [p + k],
  );

const leafMap = (o: Record<string, unknown>, p = ""): Record<string, string> => {
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(o)) {
    if (v && typeof v === "object") Object.assign(out, leafMap(v as Record<string, unknown>, p + k + "."));
    else out[p + k] = String(v);
  }
  return out;
};

const placeholders = (s: string) => Array.from(s.matchAll(/\{\{[^}]+\}\}/g), (m) => m[0]).sort();

const goCodes = [
  "NOT_ADMIN", "PORT53_BUSY", "NO_SERVERS", "ENGINE_SELFTEST_FAILED", "DNS_INTERCEPTED", "SET_DNS_FAILED", "VERIFY_LEAK", "VPN_OWNS_DNS",
  "RESTORE_FAILED", "DPI_START_FAILED", "DPI_BLOCKED_BY_AV", "DPI_HASH_MISMATCH", "SERVERLIST_BAD_SIGNATURE",
  "UPDATE_CHECK_FAILED", "UPDATE_INSTALL_FAILED", "AUTOTUNE_NO_PRESET", "INTERNAL", "SETTINGS_RESET", "STATE_RESET", "NOT_CONNECTED",
  // Phase 3.
  "TOOL_BUSY", "LOOKUP_NOT_CONNECTED", "LOOKUP_BAD_NAME", "SCAN_TOO_MANY", "CFSCAN_NO_NETWORK", "CFSCAN_HOST_INVALID",
  "STAMP_INVALID", "IMPORT_INVALID", "IMPORT_WHILE_CONNECTED", "IMPORT_EXPIRED", "IMPORT_WRITE_FAILED", "EXPORT_WRITE_FAILED",
  "TEST_DOMAIN_BROKEN", "TEST_DOMAIN_NO_ADDRESS",
  "DPI_VPN_ACTIVE", "DPI_ROUTE_FAILED", "DPI_ENGINE_CRASHED",
];

describe("i18n", () => {
  test("all 14 languages have identical keys", () => {
    const enKeys = keys(en).sort();
    for (const lang of LANGS) {
      expect(keys(bundles[lang]).sort(), lang).toEqual(enKeys);
    }
  });

  test("all languages preserve all interpolation placeholders from en", () => {
    const enLeaves = leafMap(en);
    for (const lang of LANGS) {
      if (lang === "en") continue;
      const leaves = leafMap(bundles[lang]);
      for (const [k, v] of Object.entries(enLeaves)) {
        expect(placeholders(leaves[k]), `${lang}:${k}`).toEqual(placeholders(v));
      }
    }
  });

  test("RTL direction toggles on document root for Arabic", async () => {
    expect(isRTL("ar")).toBe(true);
    expect(isRTL("en")).toBe(false);
    await initI18n("ar");
    expect(document.documentElement.dir).toBe("rtl");
    expect(document.documentElement.lang).toBe("ar");
    await initI18n("vi");
    expect(document.documentElement.dir).toBe("ltr");
    expect(document.documentElement.lang).toBe("vi");
  });

  test("every DNS interceptor in internal/app/intercept.go has a hint", () => {
    for (const id of ["adguard", "avast", "avg", "yogadns", "portmaster"]) {
      expect((vi as any).errors.DNS_INTERCEPTED.hint[id], id).toBeTruthy();
    }
  });

  test("every Go error code has a message", () => {
    for (const c of goCodes) expect((vi as any).errors[c]?.message, c).toBeTruthy();
  });

  test("fixed copy from the spec", () => {
    expect(vi.simple.errorUnchanged).toBe("DNS của máy vẫn như cũ, không có gì bị thay đổi");
    expect(vi.simple.tapToConnect).toBe("Bấm để kết nối");
  });

  test("tCode translates codes with params and falls back to the code", async () => {
    await initI18n("vi");
    expect(tCode("errors.NO_SERVERS.message", { checked: 142, elapsed: 20 })).toContain("142");
    expect(tCode("errors.UNKNOWN_CODE.message")).toBe("UNKNOWN_CODE");
  });
});

describe("tCode fallback", () => {
  test("a non-code error (HTTP 404) is shown as is, not as the key's last part", async () => {
    await initI18n("vi");
    expect(tCode("errors.HTTP 404.message")).toBe("HTTP 404");
    expect(tCode("errors.UNKNOWN_CODE.message")).toBe("UNKNOWN_CODE");
    expect(tCode("log.SOME_CODE")).toBe("SOME_CODE");
  });
});
