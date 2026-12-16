export interface LocaleInfo {
  /** URL segment and canonical locale key (lowercase, matching user specification). */
  code: string;
  /** BCP-47 language tag emitted in `<html lang="...">` and `hreflang`. */
  htmlLang: string;
  /** Native language name (endonym) shown in the language switcher. */
  nativeName: string;
  /** English language name used for search filtering in the language switcher. */
  englishName: string;
  /** Text direction for the locale. */
  dir: "ltr" | "rtl";
}

export const DEFAULT_LOCALE = "en";

export const LOCALES: readonly LocaleInfo[] = [
  { code: "en", htmlLang: "en", nativeName: "English", englishName: "English", dir: "ltr" },
  { code: "af", htmlLang: "af", nativeName: "Afrikaans", englishName: "Afrikaans", dir: "ltr" },
  { code: "sq", htmlLang: "sq", nativeName: "Shqip", englishName: "Albanian", dir: "ltr" },
  { code: "am", htmlLang: "am", nativeName: "አማርኛ", englishName: "Amharic", dir: "ltr" },
  { code: "ar", htmlLang: "ar", nativeName: "العربية", englishName: "Arabic", dir: "rtl" },
  { code: "hy", htmlLang: "hy", nativeName: "Հայերեն", englishName: "Armenian", dir: "ltr" },
  { code: "az", htmlLang: "az", nativeName: "Azərbaycan", englishName: "Azerbaijani", dir: "ltr" },
  { code: "eu", htmlLang: "eu", nativeName: "Euskara", englishName: "Basque", dir: "ltr" },
  { code: "be", htmlLang: "be", nativeName: "Беларуская", englishName: "Belarusian", dir: "ltr" },
  { code: "bn", htmlLang: "bn", nativeName: "বাংলা", englishName: "Bengali", dir: "ltr" },
  { code: "bs", htmlLang: "bs", nativeName: "Bosanski", englishName: "Bosnian", dir: "ltr" },
  { code: "bg", htmlLang: "bg", nativeName: "Български", englishName: "Bulgarian", dir: "ltr" },
  { code: "my", htmlLang: "my", nativeName: "မြန်မာဘာသာ", englishName: "Burmese", dir: "ltr" },
  { code: "ca", htmlLang: "ca", nativeName: "Català", englishName: "Catalan", dir: "ltr" },
  { code: "zh-hans", htmlLang: "zh-Hans", nativeName: "简体中文", englishName: "Chinese (Simplified)", dir: "ltr" },
  { code: "zh-hant", htmlLang: "zh-Hant", nativeName: "繁體中文", englishName: "Chinese (Traditional)", dir: "ltr" },
  { code: "hr", htmlLang: "hr", nativeName: "Hrvatski", englishName: "Croatian", dir: "ltr" },
  { code: "cs", htmlLang: "cs", nativeName: "Čeština", englishName: "Czech", dir: "ltr" },
  { code: "da", htmlLang: "da", nativeName: "Dansk", englishName: "Danish", dir: "ltr" },
  { code: "nl", htmlLang: "nl", nativeName: "Nederlands", englishName: "Dutch", dir: "ltr" },
  { code: "eo", htmlLang: "eo", nativeName: "Esperanto", englishName: "Esperanto", dir: "ltr" },
  { code: "et", htmlLang: "et", nativeName: "Eesti", englishName: "Estonian", dir: "ltr" },
  { code: "fil", htmlLang: "fil", nativeName: "Filipino", englishName: "Filipino", dir: "ltr" },
  { code: "fi", htmlLang: "fi", nativeName: "Suomi", englishName: "Finnish", dir: "ltr" },
  { code: "fr", htmlLang: "fr", nativeName: "Français", englishName: "French", dir: "ltr" },
  { code: "gl", htmlLang: "gl", nativeName: "Galego", englishName: "Galician", dir: "ltr" },
  { code: "ka", htmlLang: "ka", nativeName: "ქართული", englishName: "Georgian", dir: "ltr" },
  { code: "de", htmlLang: "de", nativeName: "Deutsch", englishName: "German", dir: "ltr" },
  { code: "el", htmlLang: "el", nativeName: "Ελληνικά", englishName: "Greek", dir: "ltr" },
  { code: "gu", htmlLang: "gu", nativeName: "ગુજરાતી", englishName: "Gujarati", dir: "ltr" },
  { code: "he", htmlLang: "he", nativeName: "עברית", englishName: "Hebrew", dir: "rtl" },
  { code: "hi", htmlLang: "hi", nativeName: "हिन्दी", englishName: "Hindi", dir: "ltr" },
  { code: "hu", htmlLang: "hu", nativeName: "Magyar", englishName: "Hungarian", dir: "ltr" },
  { code: "id", htmlLang: "id", nativeName: "Bahasa Indonesia", englishName: "Indonesian", dir: "ltr" },
  { code: "ga", htmlLang: "ga", nativeName: "Gaeilge", englishName: "Irish", dir: "ltr" },
  { code: "it", htmlLang: "it", nativeName: "Italiano", englishName: "Italian", dir: "ltr" },
  { code: "ja", htmlLang: "ja", nativeName: "日本語", englishName: "Japanese", dir: "ltr" },
  { code: "kn", htmlLang: "kn", nativeName: "ಕನ್ನಡ", englishName: "Kannada", dir: "ltr" },
  { code: "kk", htmlLang: "kk", nativeName: "Қазақ тілі", englishName: "Kazakh", dir: "ltr" },
  { code: "km", htmlLang: "km", nativeName: "ភាសាខ្មែរ", englishName: "Khmer", dir: "ltr" },
  { code: "ko", htmlLang: "ko", nativeName: "한국어", englishName: "Korean", dir: "ltr" },
  { code: "ku", htmlLang: "ku", nativeName: "Kurdî (Kurmancî)", englishName: "Kurdish (Northern)", dir: "ltr" },
  { code: "ckb", htmlLang: "ckb", nativeName: "کوردی (سۆرانی)", englishName: "Kurdish (Central)", dir: "rtl" },
  { code: "ky", htmlLang: "ky", nativeName: "Кыргызча", englishName: "Kyrgyz", dir: "ltr" },
  { code: "lv", htmlLang: "lv", nativeName: "Latviešu", englishName: "Latvian", dir: "ltr" },
  { code: "lt", htmlLang: "lt", nativeName: "Lietuvių", englishName: "Lithuanian", dir: "ltr" },
  { code: "ms", htmlLang: "ms", nativeName: "Bahasa Melayu", englishName: "Malay", dir: "ltr" },
  { code: "ml", htmlLang: "ml", nativeName: "മലയാളം", englishName: "Malayalam", dir: "ltr" },
  { code: "mt", htmlLang: "mt", nativeName: "Malti", englishName: "Maltese", dir: "ltr" },
  { code: "mr", htmlLang: "mr", nativeName: "मराठी", englishName: "Marathi", dir: "ltr" },
  { code: "mn", htmlLang: "mn", nativeName: "Монгол", englishName: "Mongolian", dir: "ltr" },
  { code: "ne", htmlLang: "ne", nativeName: "नेपाली", englishName: "Nepali", dir: "ltr" },
  { code: "nb", htmlLang: "nb", nativeName: "Norsk bokmål", englishName: "Norwegian Bokmål", dir: "ltr" },
  { code: "or", htmlLang: "or", nativeName: "ଓଡ଼ିଆ", englishName: "Odia", dir: "ltr" },
  { code: "ps", htmlLang: "ps", nativeName: "پښتو", englishName: "Pashto", dir: "rtl" },
  { code: "fa", htmlLang: "fa", nativeName: "فارسی", englishName: "Persian", dir: "rtl" },
  { code: "pl", htmlLang: "pl", nativeName: "Polski", englishName: "Polish", dir: "ltr" },
  { code: "pt-br", htmlLang: "pt-BR", nativeName: "Português (Brasil)", englishName: "Portuguese (Brazil)", dir: "ltr" },
  { code: "pt-pt", htmlLang: "pt-PT", nativeName: "Português (Portugal)", englishName: "Portuguese (Portugal)", dir: "ltr" },
  { code: "pa", htmlLang: "pa", nativeName: "ਪੰਜਾਬੀ", englishName: "Punjabi", dir: "ltr" },
  { code: "ro", htmlLang: "ro", nativeName: "Română", englishName: "Romanian", dir: "ltr" },
  { code: "ru", htmlLang: "ru", nativeName: "Русский", englishName: "Russian", dir: "ltr" },
  { code: "sr", htmlLang: "sr", nativeName: "Српски", englishName: "Serbian", dir: "ltr" },
  { code: "si", htmlLang: "si", nativeName: "සිංහල", englishName: "Sinhala", dir: "ltr" },
  { code: "sk", htmlLang: "sk", nativeName: "Slovenčina", englishName: "Slovak", dir: "ltr" },
  { code: "sl", htmlLang: "sl", nativeName: "Slovenščina", englishName: "Slovenian", dir: "ltr" },
  { code: "es", htmlLang: "es", nativeName: "Español", englishName: "Spanish", dir: "ltr" },
  { code: "sw", htmlLang: "sw", nativeName: "Kiswahili", englishName: "Swahili", dir: "ltr" },
  { code: "sv", htmlLang: "sv", nativeName: "Svenska", englishName: "Swedish", dir: "ltr" },
  { code: "tg", htmlLang: "tg", nativeName: "Тоҷикӣ", englishName: "Tajik", dir: "ltr" },
  { code: "ta", htmlLang: "ta", nativeName: "தமிழ்", englishName: "Tamil", dir: "ltr" },
  { code: "te", htmlLang: "te", nativeName: "తెలుగు", englishName: "Telugu", dir: "ltr" },
  { code: "th", htmlLang: "th", nativeName: "ไทย", englishName: "Thai", dir: "ltr" },
  { code: "tr", htmlLang: "tr", nativeName: "Türkçe", englishName: "Turkish", dir: "ltr" },
  { code: "tk", htmlLang: "tk", nativeName: "Türkmençe", englishName: "Turkmen", dir: "ltr" },
  { code: "uk", htmlLang: "uk", nativeName: "Українська", englishName: "Ukrainian", dir: "ltr" },
  { code: "ur", htmlLang: "ur", nativeName: "اردو", englishName: "Urdu", dir: "rtl" },
  { code: "uz", htmlLang: "uz", nativeName: "Oʻzbekcha", englishName: "Uzbek", dir: "ltr" },
  { code: "vi", htmlLang: "vi", nativeName: "Tiếng Việt", englishName: "Vietnamese", dir: "ltr" },
] as const;

export const NON_DEFAULT_LOCALES: readonly LocaleInfo[] = LOCALES.filter(
  (l) => l.code !== DEFAULT_LOCALE,
);

const LOCALE_MAP = new Map<string, LocaleInfo>(LOCALES.map((l) => [l.code, l]));

export function isValidLocale(code: string | undefined): code is string {
  return typeof code === "string" && LOCALE_MAP.has(code.toLowerCase());
}

export function getLocaleInfo(code: string | undefined): LocaleInfo {
  if (code) {
    const found = LOCALE_MAP.get(code.toLowerCase());
    if (found) return found;
  }
  return LOCALE_MAP.get(DEFAULT_LOCALE)!;
}

/**
 * Extract the locale code (if any) and the locale-free path from a pathname.
 * Always returns a normalized leading-slash path (e.g. "/" or "/guides/cleanup-tabs/").
 */
export function stripLocaleFromPath(pathname: string): {
  locale: string;
  pathWithoutLocale: string;
} {
  const normalized = pathname.startsWith("/") ? pathname : `/${pathname}`;
  const segments = normalized.split("/").filter(Boolean);
  if (segments.length > 0 && isValidLocale(segments[0])) {
    const locale = segments[0].toLowerCase();
    const rest = segments.slice(1).join("/");
    return {
      locale,
      pathWithoutLocale: rest ? `/${rest}/` : "/",
    };
  }
  return {
    locale: DEFAULT_LOCALE,
    pathWithoutLocale: normalized === "/" ? "/" : normalized.endsWith("/") ? normalized : `${normalized}/`,
  };
}

/**
 * Build a localized URL path for any logical path (with or without an existing locale prefix).
 * Default locale ("en") lives at the root without prefix; other locales live under `/<locale>/...`.
 */
export function localizePath(path: string, targetLocale: string): string {
  const { pathWithoutLocale } = stripLocaleFromPath(path);
  const loc = getLocaleInfo(targetLocale).code;
  if (loc === DEFAULT_LOCALE) {
    return pathWithoutLocale;
  }
  if (pathWithoutLocale === "/") {
    return `/${loc}/`;
  }
  return `/${loc}${pathWithoutLocale}`;
}

/**
 * Build `<link rel="alternate" hreflang="...">` head elements for a page across all locales.
 */
export function buildAlternateHeadLinks(
  pathWithoutLocale: string,
  siteUrl: string | URL | undefined,
  availableLocales: readonly LocaleInfo[] = LOCALES,
) {
  if (!siteUrl) return [];
  const origin = typeof siteUrl === "string" ? siteUrl : siteUrl.href;
  const links = availableLocales.map((loc) => ({
    tag: "link" as const,
    attrs: {
      rel: "alternate",
      hreflang: loc.htmlLang,
      href: new URL(localizePath(pathWithoutLocale, loc.code), origin).href,
    },
  }));
  links.push({
    tag: "link" as const,
    attrs: {
      rel: "alternate",
      hreflang: "x-default",
      href: new URL(localizePath(pathWithoutLocale, DEFAULT_LOCALE), origin).href,
    },
  });
  return links;
}
