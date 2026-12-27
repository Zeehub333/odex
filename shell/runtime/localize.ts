export type Direction = "rtl" | "ltr";

export interface LocalizationBundle {
  lang: string;
  dir: Direction;
  package?: string;
  headers?: Record<string, string>;
  messages: Record<string, string>;
  plurals?: Record<string, string[]>;
}

const RTL_LANGS = new Set(["ar", "he", "fa", "ur"]);
const STORAGE_KEY = "odex_lang_override";

export function getDirectionForLang(lang: string): Direction {
  const base = lang.trim().toLowerCase().split(/[-_]/)[0];
  return RTL_LANGS.has(base) ? "rtl" : "ltr";
}

export function detectDeviceLanguage(search?: string): string {
  if (typeof window !== "undefined") {
    const params = new URLSearchParams(search ?? window.location.search);
    const queryLang = params.get("lang")?.trim();
    if (queryLang) return queryLang.toLowerCase().split(/[-_]/)[0];

    try {
      const stored = window.localStorage.getItem(STORAGE_KEY)?.trim();
      if (stored) return stored.toLowerCase().split(/[-_]/)[0];
    } catch {
      // Ignore storage access errors in restricted contexts.
    }

    if (typeof navigator !== "undefined" && navigator.language) {
      return navigator.language.toLowerCase().split(/[-_]/)[0];
    }
  }
  return "ar";
}

export function setLanguageOverride(lang: string | null): void {
  if (typeof window === "undefined") return;
  try {
    if (!lang) window.localStorage.removeItem(STORAGE_KEY);
    else window.localStorage.setItem(STORAGE_KEY, lang.trim().toLowerCase().split(/[-_]/)[0]);
  } catch {
    // Ignore storage access errors.
  }
}

function unescapePO(s: string): string {
  return s
    .replace(/\\n/g, "\n")
    .replace(/\\t/g, "\t")
    .replace(/\\"/g, '"')
    .replace(/\\\\/g, "\\");
}

function unquotePO(s: string): string {
  const trimmed = s.trim();
  if (trimmed.length >= 2 && trimmed.startsWith('"') && trimmed.endsWith('"')) {
    return unescapePO(trimmed.slice(1, -1));
  }
  return "";
}

export function parsePMDictionary(raw: string): {
  headers: Record<string, string>;
  messages: Record<string, string>;
  plurals: Record<string, string[]>;
} {
  const headers: Record<string, string> = {};
  const messages: Record<string, string> = {};
  const plurals: Record<string, string[]> = {};

  let msgctxt = "";
  let msgid = "";
  let msgstr = "";
  let pluralForms: string[] = [];
  let activeField = "";
  let activePluralIdx = -1;
  let hasEntry = false;

  const flush = () => {
    if (!hasEntry) return;
    if (msgid === "" && msgctxt === "") {
      for (const hLine of msgstr.split("\n")) {
        const idx = hLine.indexOf(":");
        if (idx > 0) {
          const k = hLine.slice(0, idx).trim();
          const v = hLine.slice(idx + 1).trim();
          if (k) headers[k] = v;
        }
      }
    } else if (msgid !== "") {
      const key = msgctxt ? `${msgctxt}\u0004${msgid}` : msgid;
      if (pluralForms.length > 0) plurals[key] = [...pluralForms];
      else messages[key] = msgstr;
    }
    msgctxt = "";
    msgid = "";
    msgstr = "";
    pluralForms = [];
    activeField = "";
    activePluralIdx = -1;
    hasEntry = false;
  };

  for (const rawLine of raw.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line) {
      flush();
      continue;
    }
    if (line.startsWith("#")) continue;

    if (line.startsWith("msgctxt ")) {
      if (activeField === "msgstr" || activeField === "msgstr_plural") flush();
      hasEntry = true;
      activeField = "msgctxt";
      msgctxt = unquotePO(line.slice("msgctxt ".length));
      continue;
    }
    if (line.startsWith("msgid_plural ")) {
      hasEntry = true;
      activeField = "msgid_plural";
      continue;
    }
    if (line.startsWith("msgid ")) {
      if (activeField === "msgstr" || activeField === "msgstr_plural") flush();
      hasEntry = true;
      activeField = "msgid";
      msgid = unquotePO(line.slice("msgid ".length));
      continue;
    }
    const pluralMatch = line.match(/^msgstr\[(\d+)\]\s+"(.*)"$/);
    if (pluralMatch) {
      hasEntry = true;
      activeField = "msgstr_plural";
      const idx = Number(pluralMatch[1]);
      while (pluralForms.length <= idx) pluralForms.push("");
      pluralForms[idx] = unescapePO(pluralMatch[2]);
      activePluralIdx = idx;
      continue;
    }
    if (line.startsWith("msgstr ")) {
      hasEntry = true;
      activeField = "msgstr";
      msgstr = unquotePO(line.slice("msgstr ".length));
      continue;
    }
    if (line.startsWith('"') && line.endsWith('"')) {
      const chunk = unquotePO(line);
      if (activeField === "msgctxt") msgctxt += chunk;
      else if (activeField === "msgid") msgid += chunk;
      else if (activeField === "msgstr") msgstr += chunk;
      else if (activeField === "msgstr_plural" && activePluralIdx >= 0) {
        pluralForms[activePluralIdx] += chunk;
      }
    }
  }
  flush();
  return { headers, messages, plurals };
}

export function getPluralIndex(lang: string, count: number): number {
  const base = lang.toLowerCase().split(/[-_]/)[0];
  if (base === "ar") {
    if (count === 0) return 0;
    if (count === 1) return 1;
    if (count === 2) return 2;
    const mod100 = count % 100;
    if (mod100 >= 3 && mod100 <= 10) return 3;
    if (mod100 >= 11) return 4;
    return 5;
  }
  return count !== 1 ? 1 : 0;
}

export function formatMessage(
  template: string,
  params?: Record<string, string | number>,
): string {
  if (!params) return template;
  return template.replace(/\{([A-Za-z0-9_.-]+)\}/g, (_, key: string) =>
    params[key] !== undefined ? String(params[key]) : `{${key}}`,
  );
}

const missingLocalizationKeys = new Set<string>();

export function getMissingLocalizationKeys(): string[] {
  return [...missingLocalizationKeys];
}

export function clearMissingLocalizationKeys(): void {
  missingLocalizationKeys.clear();
}

export function normalizeIdentifierFallback(identifier: string): string {
  if (!/[_.-]/.test(identifier)) return identifier;
  return identifier
    .split(/[_.-]+/)
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

export interface TranslatorOptions {
  devMode?: boolean;
  onMissingKey?: (info: {
    key: string;
    msgctxt?: string;
    lang: string;
    fallback: string;
  }) => void;
}

export function createTranslator(
  bundle: LocalizationBundle,
  options: TranslatorOptions = {},
) {
  return (
    msgid: string,
    params?: Record<string, string | number>,
    msgctxt?: string,
  ): string => {
    const key = msgctxt ? `${msgctxt}\u0004${msgid}` : msgid;
    const found = bundle.messages[key] ?? bundle.messages[msgid];
    if (found) {
      return formatMessage(found, params);
    }

    missingLocalizationKeys.add(key);
    const fallback = normalizeIdentifierFallback(msgid);
    options.onMissingKey?.({
      key: msgid,
      msgctxt,
      lang: bundle.lang,
      fallback,
    });
    const rendered = formatMessage(fallback, params);
    return options.devMode ? `${rendered} [missing]` : rendered;
  };
}

export function createPluralTranslator(bundle: LocalizationBundle) {
  return (
    msgid: string,
    msgidPlural: string,
    count: number,
    params?: Record<string, string | number>,
    msgctxt?: string,
  ): string => {
    const key = msgctxt ? `${msgctxt}\u0004${msgid}` : msgid;
    const forms = bundle.plurals?.[key] ?? bundle.plurals?.[msgid];
    const idx = getPluralIndex(bundle.lang, count);
    const raw = forms?.[idx] ?? (count === 1 ? msgid : msgidPlural);
    return formatMessage(raw, { count, ...params });
  };
}

export async function loadLocalizationBundle(options: {
  lang?: string;
  pkg?: string;
  endpoint?: string;
} = {}): Promise<LocalizationBundle> {
  const lang = options.lang ?? detectDeviceLanguage();
  const query = new URLSearchParams({ lang });
  if (options.pkg) query.set("pkg", options.pkg);
  const url = `${options.endpoint ?? "/api/localize"}?${query.toString()}`;

  const response = await fetch(url);
  if (!response.ok) {
    return { lang, dir: getDirectionForLang(lang), package: options.pkg, messages: {} };
  }
  return (await response.json()) as LocalizationBundle;
}

export function applyDocumentLocalization(
  bundle: LocalizationBundle,
  root?: ParentNode,
): void {
  if (typeof document === "undefined") return;
  document.documentElement.lang = bundle.lang;
  document.documentElement.dir = bundle.dir;

  const scope = root ?? document;
  const t = createTranslator(bundle);

  scope.querySelectorAll<HTMLElement>("[data-i18n]").forEach((el) => {
    const key = el.getAttribute("data-i18n");
    const ctx = el.getAttribute("data-i18n-ctx") ?? undefined;
    if (key) el.textContent = t(key, undefined, ctx);
  });

  scope.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>("[data-i18n-placeholder]").forEach((el) => {
    const key = el.getAttribute("data-i18n-placeholder");
    const ctx = el.getAttribute("data-i18n-ctx") ?? undefined;
    if (key) el.placeholder = t(key, undefined, ctx);
  });
}
