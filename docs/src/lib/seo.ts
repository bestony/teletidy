import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import {
  GITHUB_LATEST_RELEASE_URL,
  GITHUB_RELEASES_URL,
  GITHUB_REPO_URL,
} from "./releases.ts";

export const APP_LICENSE_URL = "https://www.gnu.org/licenses/gpl-3.0.html";
const DEFAULT_APP_VERSION = "1.0.1";

let cachedAppVersion: string | null = null;

/**
 * Read the desktop app version from the repository root `mygo.json` at build
 * time, falling back cleanly if the docs directory is built standalone.
 */
export function readAppVersion(fallback = DEFAULT_APP_VERSION): string {
  if (cachedAppVersion !== null) return cachedAppVersion;
  try {
    const here = path.dirname(fileURLToPath(import.meta.url));
    const mygoPath = path.resolve(here, "../../../mygo.json");
    const parsed = JSON.parse(fs.readFileSync(mygoPath, "utf8")) as { version?: unknown };
    if (typeof parsed.version === "string" && parsed.version.trim().length > 0) {
      cachedAppVersion = parsed.version.trim();
      return cachedAppVersion;
    }
  } catch {
    // Fall back when built outside the full monorepo checkout.
  }
  cachedAppVersion = fallback;
  return cachedAppVersion;
}

/**
 * Strip a leading `<brand> — ` / `<brand> - ` prefix from a localized site
 * title so NimbusHead appends `| <brand>` once without repeating the brand.
 */
export function stripBrandPrefix(title: string, brand = "TeleTidy"): string {
  const escaped = brand.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const stripped = title
    .replace(new RegExp(`^${escaped}\\s*[—–\\-:|]\\s*`, "i"), "")
    .trim();
  return stripped || title;
}

export interface StageImageAltSource {
  stageImageAlt?: string;
  previewHeader: string;
  stageDescription: string;
  tabs: {
    bot: { name: string };
    channel: { name: string };
    group: { name: string };
    restricted: { name: string };
    contact: { name: string };
  };
}

/**
 * Build descriptive, localized alt text for the main TeleTidy desktop preview
 * screenshot that never duplicates the section H2 heading.
 */
export function buildStageImageAlt(landing: StageImageAltSource): string {
  if (landing.stageImageAlt && landing.stageImageAlt.trim().length > 0) {
    return landing.stageImageAlt.trim();
  }
  const tabNames = [
    landing.tabs.bot.name,
    landing.tabs.channel.name,
    landing.tabs.group.name,
    landing.tabs.restricted.name,
    landing.tabs.contact.name,
  ].join(", ");
  return `TeleTidy — ${landing.previewHeader} (${tabNames}). ${landing.stageDescription}`;
}

export interface SoftwareApplicationJsonLdOptions {
  name?: string;
  description: string;
  pageUrl: string;
  siteRootUrl: string;
  installUrl: string;
  screenshotUrl: string;
  imageUrl: string;
  inLanguage: string;
  featureList: string[];
  version?: string;
}

export function buildSoftwareApplicationJsonLd(
  options: SoftwareApplicationJsonLdOptions,
): Record<string, unknown> {
  const name = options.name ?? "TeleTidy";
  return {
    "@context": "https://schema.org",
    "@type": "SoftwareApplication",
    name,
    description: options.description,
    url: options.pageUrl,
    inLanguage: options.inLanguage,
    applicationCategory: "UtilitiesApplication",
    operatingSystem: "macOS, Windows, Linux",
    softwareVersion: options.version ?? readAppVersion(),
    downloadUrl: GITHUB_LATEST_RELEASE_URL,
    releaseNotes: GITHUB_RELEASES_URL,
    installUrl: options.installUrl,
    screenshot: options.screenshotUrl,
    image: options.imageUrl,
    license: APP_LICENSE_URL,
    isAccessibleForFree: true,
    offers: {
      "@type": "Offer",
      price: "0",
      priceCurrency: "USD",
    },
    publisher: {
      "@type": "Organization",
      name,
      url: options.siteRootUrl,
    },
    sameAs: [GITHUB_REPO_URL],
    featureList: options.featureList,
  };
}

export interface FaqEntry {
  q: string;
  a: string;
}

export interface FaqPageJsonLdOptions {
  pageUrl: string;
  inLanguage: string;
  faqs: readonly FaqEntry[];
}

export function buildFaqPageJsonLd(
  options: FaqPageJsonLdOptions,
): Record<string, unknown> {
  return {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    url: options.pageUrl,
    inLanguage: options.inLanguage,
    mainEntity: options.faqs.map((item) => ({
      "@type": "Question",
      name: item.q,
      acceptedAnswer: {
        "@type": "Answer",
        text: item.a,
      },
    })),
  };
}

export function toJsonLdHeadElement(schema: Record<string, unknown>) {
  return {
    tag: "script" as const,
    attrs: { type: "application/ld+json" },
    content: JSON.stringify(schema).replaceAll("<", "\\u003c"),
  };
}
