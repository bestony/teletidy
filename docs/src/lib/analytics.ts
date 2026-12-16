/**
 * Google Tag / GTM analytics client for the TeleTidy documentation site.
 *
 * All custom events flow through `trackEvent`, which forwards structured
 * parameters to `window.gtag("event", ...)` and automatically attaches
 * `page_path` and `page_locale`.
 */

export type AnalyticsParamValue = string | number | boolean;
export type AnalyticsParams = Record<string, AnalyticsParamValue | undefined>;

export interface DownloadInfo {
  fileName: string;
  fileExtension: string;
  platform: "macos" | "windows" | "linux" | "unknown";
  linkUrl: string;
}

declare global {
  interface Window {
    dataLayer?: unknown[];
    gtag?: (...args: unknown[]) => void;
    __teletidyAnalyticsBound?: boolean;
  }
}

const DOWNLOAD_EXTENSIONS = [
  ".tar.gz",
  ".dmg",
  ".pkg",
  ".exe",
  ".msi",
  ".zip",
  ".tgz",
  ".appimage",
  ".deb",
  ".rpm",
  ".7z",
  ".apk",
  ".ipa",
] as const;

const DEBUG_STORAGE_KEY = "teletidy-analytics-debug";
const MAX_CODE_PREVIEW_LEN = 80;

function isDebugEnabled(): boolean {
  if (typeof window === "undefined") return false;
  try {
    if (window.localStorage?.getItem(DEBUG_STORAGE_KEY) === "1") return true;
  } catch {
    // Ignore restricted storage contexts.
  }
  return Boolean(import.meta.env?.DEV);
}

/** Remove undefined values so gtag receives a clean payload. */
export function sanitizeParams(params: AnalyticsParams): Record<string, AnalyticsParamValue> {
  const clean: Record<string, AnalyticsParamValue> = {};
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined) clean[key] = value;
  }
  return clean;
}

/** Infer target OS from a download file name or URL. */
export function inferPlatform(input: string): DownloadInfo["platform"] {
  const lower = input.toLowerCase();
  if (/(darwin|macos|osx|\.dmg|\.pkg|apple-silicon|universal)/.test(lower)) return "macos";
  if (/(windows|win32|win64|\.exe|\.msi)/.test(lower)) return "windows";
  if (/(linux|\.appimage|\.deb|\.rpm)/.test(lower)) return "linux";
  return "unknown";
}

/**
 * Inspect a link URL and optional `download` attribute to determine if it is a
 * downloadable artifact (installer, archive, or GitHub release asset).
 */
export function parseDownloadInfo(
  rawHref: string,
  baseOrigin: string,
  hasDownloadAttr = false,
  explicitDownload = false,
): DownloadInfo | null {
  if (!rawHref) return null;
  let url: URL;
  try {
    url = new URL(rawHref, baseOrigin);
  } catch {
    return null;
  }

  const pathname = url.pathname;
  const lowerPath = pathname.toLowerCase();
  const matchedExt = DOWNLOAD_EXTENSIONS.find((ext) => lowerPath.endsWith(ext));
  const isGitHubReleaseDownload =
    url.hostname === "github.com" &&
    (/\/releases\/download\//.test(pathname) || /\/releases\/latest\/?$/.test(pathname));

  if (!hasDownloadAttr && !explicitDownload && !matchedExt && !isGitHubReleaseDownload) {
    return null;
  }

  const segments = pathname.split("/").filter(Boolean);
  const lastSegment = segments[segments.length - 1] ?? "";
  const fileName = decodeURIComponent(lastSegment || url.hostname);
  const fileExtension = matchedExt
    ? matchedExt.slice(1)
    : fileName.includes(".")
      ? fileName.slice(fileName.lastIndexOf(".") + 1).toLowerCase()
      : "";

  return {
    fileName,
    fileExtension,
    platform: inferPlatform(`${fileName} ${pathname}`),
    linkUrl: url.href,
  };
}

/** Send a custom event through gtag with standard page context attached. */
export function trackEvent(eventName: string, params: AnalyticsParams = {}): void {
  if (typeof window === "undefined") return;

  const pagePath = window.location?.pathname ?? "/";
  const pageLocale = document.documentElement?.lang || "en";
  const payload = sanitizeParams({
    page_path: pagePath,
    page_locale: pageLocale,
    ...params,
  });

  if (typeof window.gtag === "function") {
    window.gtag("event", eventName, payload);
  } else {
    window.dataLayer = window.dataLayer || [];
    window.dataLayer.push(["event", eventName, payload]);
  }

  if (isDebugEnabled()) {
    console.debug("[analytics]", eventName, payload);
  }
}

/** Report a virtual page view after an Astro client-side route transition. */
export function trackPageView(): void {
  if (typeof window === "undefined") return;
  trackEvent("page_view", {
    page_title: document.title,
    page_location: window.location.href,
  });
}

/** Report a file or release download action using the GA4 `file_download` schema. */
export function trackDownload(params: {
  fileName: string;
  fileExtension?: string;
  platform?: DownloadInfo["platform"];
  linkUrl: string;
  linkText?: string;
  source?: string;
}): void {
  trackEvent("file_download", {
    file_name: params.fileName,
    file_extension: params.fileExtension || undefined,
    platform: params.platform ?? inferPlatform(`${params.fileName} ${params.linkUrl}`),
    link_url: params.linkUrl,
    link_text: params.linkText?.trim() || undefined,
    source: params.source || undefined,
  });
}

function getElementText(el: Element): string {
  return (el.textContent ?? "").replace(/\s+/g, " ").trim().slice(0, 120);
}

function handleDocumentClick(event: MouseEvent): void {
  const target = event.target;
  if (!(target instanceof Element)) return;

  // 1. Code block copy button rendered by nimbus-docs `codeCopy()`.
  const copyBtn = target.closest<HTMLButtonElement>(".nb-code-copy");
  if (copyBtn) {
    const figure = copyBtn.closest(".nb-code-figure");
    const pre = figure?.querySelector("pre.astro-code") ?? copyBtn.parentElement;
    const codeText = (pre?.querySelector("code")?.textContent ?? "").trim();
    const firstLine = codeText.split("\n")[0]?.trim().slice(0, MAX_CODE_PREVIEW_LEN) ?? "";
    const language = pre?.getAttribute("data-language") || undefined;
    const title = figure?.querySelector(".nb-code-title")?.textContent?.trim() || undefined;

    trackEvent("code_copy", {
      code_language: language,
      code_title: title,
      code_preview: firstLine || undefined,
    });
    return;
  }

  // 2. Anchor click: downloads, explicit tracked CTAs, or outbound links.
  const anchor = target.closest<HTMLAnchorElement>("a[href]");
  if (anchor) {
    const rawHref = anchor.getAttribute("href") ?? "";
    const explicitEvent = anchor.dataset.trackEvent;
    const explicitDownload =
      anchor.hasAttribute("data-track-download") || explicitEvent === "file_download";

    const downloadInfo = parseDownloadInfo(
      rawHref,
      window.location.origin,
      anchor.hasAttribute("download"),
      explicitDownload,
    );

    if (downloadInfo) {
      trackDownload({
        fileName: anchor.dataset.trackFileName || downloadInfo.fileName,
        fileExtension: downloadInfo.fileExtension,
        platform: (anchor.dataset.trackPlatform as DownloadInfo["platform"]) || downloadInfo.platform,
        linkUrl: downloadInfo.linkUrl,
        linkText: anchor.dataset.trackLabel || getElementText(anchor),
        source: anchor.dataset.trackLocation || undefined,
      });
      return;
    }

    if (explicitEvent) {
      trackEvent(explicitEvent, {
        label: anchor.dataset.trackLabel || getElementText(anchor),
        location: anchor.dataset.trackLocation || undefined,
        link_url: anchor.href,
      });
      return;
    }

    try {
      const resolved = new URL(rawHref, window.location.origin);
      if (
        (resolved.protocol === "http:" || resolved.protocol === "https:") &&
        resolved.origin !== window.location.origin
      ) {
        trackEvent("outbound_click", {
          link_url: resolved.href,
          link_domain: resolved.hostname,
          link_text: getElementText(anchor),
        });
      }
    } catch {
      // Ignore malformed href values.
    }
    return;
  }

  // 3. Non-anchor elements annotated with `data-track-event`.
  const tracked = target.closest<HTMLElement>("[data-track-event]");
  if (tracked && tracked.dataset.trackEvent) {
    trackEvent(tracked.dataset.trackEvent, {
      label: tracked.dataset.trackLabel || getElementText(tracked),
      location: tracked.dataset.trackLocation || undefined,
    });
  }
}

function handleFaqToggle(event: Event): void {
  const target = event.target;
  if (!(target instanceof HTMLDetailsElement)) return;
  if (!target.hasAttribute("data-track-faq") || !target.open) return;

  const summary = target.querySelector("summary");
  trackEvent("faq_toggle", {
    question: summary ? getElementText(summary) : undefined,
    faq_index: target.dataset.trackFaqIndex
      ? Number(target.dataset.trackFaqIndex)
      : undefined,
  });
}

/**
 * Bind global analytics listeners once per browsing session.
 * Safe to call repeatedly across Astro ClientRouter transitions.
 */
export function initAnalytics(): void {
  if (typeof window === "undefined" || window.__teletidyAnalyticsBound) return;
  window.__teletidyAnalyticsBound = true;

  let isInitialPageLoad = true;
  document.addEventListener("astro:page-load", () => {
    if (isInitialPageLoad) {
      isInitialPageLoad = false;
      return;
    }
    trackPageView();
  });

  document.addEventListener("click", handleDocumentClick, { capture: true });
  document.addEventListener("toggle", handleFaqToggle, { capture: true });
}
