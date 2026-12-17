import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import {
  DEFAULT_LOCALE,
  LOCALES,
  localizePath,
  stripLocaleFromPath,
  type LocaleInfo,
} from "../i18n/locales.ts";

export interface SitemapLink {
  lang: string;
  url: string;
}

export interface SitemapItem {
  url: string;
  lastmod?: string;
  changefreq?: "always" | "hourly" | "daily" | "weekly" | "monthly" | "yearly" | "never";
  priority?: number;
  links?: SitemapLink[];
}

export interface SitemapSerializerOptions {
  site: string;
  projectRoot: string;
  /** Optional precomputed file timestamp index (relative to projectRoot → ISO string), primarily for tests. */
  fileDates?: ReadonlyMap<string, string>;
  /** Optional fallback ISO timestamp when git history is shallow or unavailable. */
  fallbackDate?: string;
}

const GIT_LOG_PATHS = [
  "src/content/docs",
  "src/i18n/content",
  "src/i18n/ui",
  "src/components/LandingPage.astro",
];

function toIsoDate(value: string | Date | number | undefined): string | undefined {
  if (value === undefined) return undefined;
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? undefined : date.toISOString();
}

export function parseGitDates(stdout: string): Map<string, string> {
  const dates = new Map<string, string>();
  let currentIso: string | undefined;

  for (const rawLine of stdout.split("\n")) {
    const line = rawLine.endsWith("\r") ? rawLine.slice(0, -1) : rawLine;
    if (line.startsWith("t:")) {
      const sec = Number(line.slice(2));
      currentIso = Number.isFinite(sec) ? new Date(sec * 1000).toISOString() : undefined;
      continue;
    }
    if (!currentIso) continue;
    const tab = line.lastIndexOf("\t");
    if (tab === -1) continue;
    const relPath = line.slice(tab + 1).replaceAll("\\", "/");
    if (relPath && !dates.has(relPath)) {
      dates.set(relPath, currentIso);
    }
  }

  return dates;
}

function loadGitTimestamps(projectRoot: string): {
  fileDates: Map<string, string>;
  headDate: string | undefined;
} {
  let headDate: string | undefined;
  try {
    const rawHead = execFileSync("git", ["log", "-1", "--format=%cI"], {
      cwd: projectRoot,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
    headDate = toIsoDate(rawHead);
  } catch {
    headDate = undefined;
  }

  let isShallow = false;
  try {
    const shallowOut = execFileSync("git", ["rev-parse", "--is-shallow-repository"], {
      cwd: projectRoot,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
    isShallow = shallowOut === "true";
  } catch {
    isShallow = true;
  }

  if (isShallow) {
    return { fileDates: new Map(), headDate };
  }

  try {
    const logOut = execFileSync(
      "git",
      [
        "-c",
        "core.quotePath=false",
        "log",
        "--format=t:%at",
        "--name-status",
        "--relative",
        "--",
        ...GIT_LOG_PATHS,
      ],
      {
        cwd: projectRoot,
        encoding: "utf8",
        maxBuffer: 32 * 1024 * 1024,
        stdio: ["ignore", "pipe", "ignore"],
      },
    );
    return { fileDates: parseGitDates(logOut), headDate };
  } catch {
    return { fileDates: new Map(), headDate };
  }
}

function findDocFileRelativePath(
  projectRoot: string,
  locale: string,
  slug: string,
): string | null {
  const baseDir =
    locale === DEFAULT_LOCALE ? "src/content/docs" : `src/i18n/content/${locale}`;
  for (const ext of [".mdx", ".md"]) {
    const rel = `${baseDir}/${slug}${ext}`;
    if (fs.existsSync(path.join(projectRoot, rel))) {
      return rel;
    }
  }
  return null;
}

function resolveAvailableLocales(
  projectRoot: string,
  pathWithoutLocale: string,
  cache: Map<string, readonly LocaleInfo[]>,
): readonly LocaleInfo[] {
  const cached = cache.get(pathWithoutLocale);
  if (cached) return cached;

  let available: LocaleInfo[];
  if (pathWithoutLocale === "/") {
    available = [...LOCALES];
  } else {
    const slug = pathWithoutLocale.replace(/^\/+|\/+$/g, "");
    available = LOCALES.filter((loc) =>
      findDocFileRelativePath(projectRoot, loc.code, slug) !== null,
    );
  }

  cache.set(pathWithoutLocale, available);
  return available;
}

export function buildSitemapAlternateLinks(
  pathWithoutLocale: string,
  site: string,
  availableLocales: readonly LocaleInfo[],
): SitemapLink[] | undefined {
  if (availableLocales.length <= 1) return undefined;

  const links: SitemapLink[] = availableLocales.map((loc) => ({
    lang: loc.htmlLang,
    url: new URL(localizePath(pathWithoutLocale, loc.code), site).href,
  }));

  if (availableLocales.some((loc) => loc.code === DEFAULT_LOCALE)) {
    links.push({
      lang: "x-default",
      url: new URL(localizePath(pathWithoutLocale, DEFAULT_LOCALE), site).href,
    });
  }

  return links;
}

function newestIsoDate(candidates: readonly (string | undefined)[]): string | undefined {
  let newestMs = -Infinity;
  let newestIso: string | undefined;
  for (const iso of candidates) {
    if (!iso) continue;
    const ms = Date.parse(iso);
    if (Number.isFinite(ms) && ms > newestMs) {
      newestMs = ms;
      newestIso = iso;
    }
  }
  return newestIso;
}

function fileMtimeIso(projectRoot: string, relPath: string): string | undefined {
  try {
    return fs.statSync(path.join(projectRoot, relPath)).mtime.toISOString();
  } catch {
    return undefined;
  }
}

/**
 * Create an `@astrojs/sitemap` `serialize` hook for TeleTidy that populates
 * both `<lastmod>` (for all English, i18n, and landing pages, including in
 * shallow CI clones) and `<xhtml:link rel="alternate" hreflang="...">` entries
 * across all available locales plus `x-default`.
 */
export function createTeletidySitemapSerializer(options: SitemapSerializerOptions) {
  let loadedGit: { fileDates: ReadonlyMap<string, string>; headDate: string | undefined } | null =
    null;
  const availableLocalesCache = new Map<string, readonly LocaleInfo[]>();
  const linksCache = new Map<string, SitemapLink[] | undefined>();

  const getGitData = () => {
    if (loadedGit) return loadedGit;
    if (options.fileDates) {
      loadedGit = { fileDates: options.fileDates, headDate: options.fallbackDate };
    } else {
      loadedGit = loadGitTimestamps(options.projectRoot);
    }
    return loadedGit;
  };

  return (item: SitemapItem): SitemapItem => {
    let pathname: string;
    try {
      pathname = new URL(item.url).pathname;
    } catch {
      return item;
    }

    const { locale, pathWithoutLocale } = stripLocaleFromPath(pathname);

    let links = linksCache.get(pathWithoutLocale);
    if (!linksCache.has(pathWithoutLocale)) {
      const available = resolveAvailableLocales(
        options.projectRoot,
        pathWithoutLocale,
        availableLocalesCache,
      );
      links = buildSitemapAlternateLinks(pathWithoutLocale, options.site, available);
      linksCache.set(pathWithoutLocale, links);
    }

    let lastmod = toIsoDate(item.lastmod);
    if (!lastmod) {
      const { fileDates, headDate } = getGitData();
      const sourcePaths: string[] = [];

      if (pathWithoutLocale === "/") {
        sourcePaths.push(`src/i18n/ui/${locale}.json`, "src/components/LandingPage.astro");
      } else {
        const slug = pathWithoutLocale.replace(/^\/+|\/+$/g, "");
        const docRel = findDocFileRelativePath(options.projectRoot, locale, slug);
        if (docRel) sourcePaths.push(docRel);
      }

      lastmod =
        newestIsoDate(sourcePaths.map((rel) => fileDates.get(rel))) ??
        headDate ??
        options.fallbackDate ??
        newestIsoDate(sourcePaths.map((rel) => fileMtimeIso(options.projectRoot, rel))) ??
        new Date().toISOString();
    }

    return {
      ...item,
      ...(lastmod ? { lastmod } : {}),
      ...(links ? { links } : {}),
    };
  };
}
