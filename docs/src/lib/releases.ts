/**
 * GitHub Release catalog, OS/architecture detection, and latest-release asset
 * resolution for TeleTidy (`bestony/teletidy`).
 *
 * Asset naming matches `.github/workflows/release.yml` and `mygo build -upload`:
 * - macOS:   `teletidy-<ver>-arm64.dmg`, `teletidy-<ver>-amd64.dmg`
 * - Windows: `teletidy-setup-<ver>-amd64.exe`, `teletidy-setup-<ver>-arm64.exe`,
 *            `teletidy-<ver>-windows-amd64.zip`, `teletidy-<ver>-windows-arm64.zip`
 * - Linux:   `teletidy_<ver>_amd64.deb`, `teletidy_<ver>_arm64.deb`,
 *            `teletidy-<ver>-1.x86_64.rpm`, `teletidy-<ver>-1.aarch64.rpm`,
 *            `teletidy-<ver>-linux-amd64.tar.gz`, `teletidy-<ver>-linux-arm64.tar.gz`
 * - Scripts: `install.sh` (macOS/Linux), `install.ps1` (Windows), `SHA256SUMS`
 */

export const GITHUB_REPO = "bestony/teletidy";
export const GITHUB_REPO_URL = `https://github.com/${GITHUB_REPO}`;
export const GITHUB_RELEASES_URL = `${GITHUB_REPO_URL}/releases`;
export const GITHUB_LATEST_RELEASE_URL = `${GITHUB_RELEASES_URL}/latest`;
export const GITHUB_LATEST_API_URL = `https://api.github.com/repos/${GITHUB_REPO}/releases/latest`;
export const INSTALL_SH_URL = `${GITHUB_LATEST_RELEASE_URL}/download/install.sh`;
export const INSTALL_PS1_URL = `${GITHUB_LATEST_RELEASE_URL}/download/install.ps1`;
export const CHECKSUMS_URL = `${GITHUB_LATEST_RELEASE_URL}/download/SHA256SUMS`;

export const INSTALL_SH_CMD = `curl -fsSL ${INSTALL_SH_URL} | sh`;
export const INSTALL_PS1_CMD = `irm ${INSTALL_PS1_URL} | iex`;

export type PlatformOS = "macos" | "windows" | "linux";
export type PlatformArch = "arm64" | "amd64";

export type PackageId =
  | "macos-arm64"
  | "macos-amd64"
  | "windows-amd64-exe"
  | "windows-arm64-exe"
  | "windows-amd64-zip"
  | "windows-arm64-zip"
  | "linux-amd64-deb"
  | "linux-arm64-deb"
  | "linux-amd64-rpm"
  | "linux-arm64-rpm"
  | "linux-amd64-tar"
  | "linux-arm64-tar";

export interface ReleasePackage {
  id: PackageId;
  os: PlatformOS;
  arch: PlatformArch;
  format: string;
  label: string;
  shortLabel: string;
  filePattern: string;
  assetRegex: RegExp;
  recommended?: boolean;
}

export const RELEASE_PACKAGES: readonly ReleasePackage[] = [
  {
    id: "macos-arm64",
    os: "macos",
    arch: "arm64",
    format: ".dmg",
    label: "macOS (Apple Silicon)",
    shortLabel: "Apple Silicon",
    filePattern: "teletidy-<version>-arm64.dmg",
    assetRegex: /^teletidy-.+-arm64\.dmg$/i,
    recommended: true,
  },
  {
    id: "macos-amd64",
    os: "macos",
    arch: "amd64",
    format: ".dmg",
    label: "macOS (Intel)",
    shortLabel: "Intel x64",
    filePattern: "teletidy-<version>-amd64.dmg",
    assetRegex: /^teletidy-.+-amd64\.dmg$/i,
  },
  {
    id: "windows-amd64-exe",
    os: "windows",
    arch: "amd64",
    format: ".exe",
    label: "Windows (x64 Installer)",
    shortLabel: "x64 Installer",
    filePattern: "teletidy-setup-<version>-amd64.exe",
    assetRegex: /^teletidy-setup-.+-amd64\.exe$/i,
    recommended: true,
  },
  {
    id: "windows-arm64-exe",
    os: "windows",
    arch: "arm64",
    format: ".exe",
    label: "Windows (ARM64 Installer)",
    shortLabel: "ARM64 Installer",
    filePattern: "teletidy-setup-<version>-arm64.exe",
    assetRegex: /^teletidy-setup-.+-arm64\.exe$/i,
  },
  {
    id: "windows-amd64-zip",
    os: "windows",
    arch: "amd64",
    format: ".zip",
    label: "Windows (x64 Portable)",
    shortLabel: "x64 Portable",
    filePattern: "teletidy-<version>-windows-amd64.zip",
    assetRegex: /^teletidy-.+-windows-amd64\.zip$/i,
  },
  {
    id: "windows-arm64-zip",
    os: "windows",
    arch: "arm64",
    format: ".zip",
    label: "Windows (ARM64 Portable)",
    shortLabel: "ARM64 Portable",
    filePattern: "teletidy-<version>-windows-arm64.zip",
    assetRegex: /^teletidy-.+-windows-arm64\.zip$/i,
  },
  {
    id: "linux-amd64-deb",
    os: "linux",
    arch: "amd64",
    format: ".deb",
    label: "Linux (Debian / Ubuntu x64)",
    shortLabel: "Debian / Ubuntu x64",
    filePattern: "teletidy_<version>_amd64.deb",
    assetRegex: /^teletidy_.+_amd64\.deb$/i,
    recommended: true,
  },
  {
    id: "linux-arm64-deb",
    os: "linux",
    arch: "arm64",
    format: ".deb",
    label: "Linux (Debian / Ubuntu ARM64)",
    shortLabel: "Debian / Ubuntu ARM64",
    filePattern: "teletidy_<version>_arm64.deb",
    assetRegex: /^teletidy_.+_arm64\.deb$/i,
  },
  {
    id: "linux-amd64-rpm",
    os: "linux",
    arch: "amd64",
    format: ".rpm",
    label: "Linux (Fedora / RHEL x64)",
    shortLabel: "Fedora / RHEL x64",
    filePattern: "teletidy-<version>-1.x86_64.rpm",
    assetRegex: /^teletidy-.+\.x86_64\.rpm$/i,
  },
  {
    id: "linux-arm64-rpm",
    os: "linux",
    arch: "arm64",
    format: ".rpm",
    label: "Linux (Fedora / RHEL ARM64)",
    shortLabel: "Fedora / RHEL ARM64",
    filePattern: "teletidy-<version>-1.aarch64.rpm",
    assetRegex: /^teletidy-.+\.aarch64\.rpm$/i,
  },
  {
    id: "linux-amd64-tar",
    os: "linux",
    arch: "amd64",
    format: ".tar.gz",
    label: "Linux (x64 Archive)",
    shortLabel: "x64 Archive",
    filePattern: "teletidy-<version>-linux-amd64.tar.gz",
    assetRegex: /^teletidy-.+-linux-amd64\.tar\.gz$/i,
  },
  {
    id: "linux-arm64-tar",
    os: "linux",
    arch: "arm64",
    format: ".tar.gz",
    label: "Linux (ARM64 Archive)",
    shortLabel: "ARM64 Archive",
    filePattern: "teletidy-<version>-linux-arm64.tar.gz",
    assetRegex: /^teletidy-.+-linux-arm64\.tar\.gz$/i,
  },
] as const;

export const PACKAGE_BY_ID: Record<PackageId, ReleasePackage> = Object.fromEntries(
  RELEASE_PACKAGES.map((pkg) => [pkg.id, pkg]),
) as Record<PackageId, ReleasePackage>;

export interface PlatformDetectionInput {
  userAgent?: string;
  platform?: string;
  uaDataPlatform?: string;
  uaDataArch?: string;
  webglRenderer?: string;
}

export interface DetectedPlatform {
  os: PlatformOS | "unknown";
  arch: PlatformArch | "unknown";
  packageId: PackageId | null;
}

/**
 * Detect the visitor's desktop OS, CPU architecture, and best matching
 * TeleTidy release package from browser environment signals.
 */
export function detectPlatform(input: PlatformDetectionInput): DetectedPlatform {
  const ua = (input.userAgent ?? "").toLowerCase();
  const plat = (input.platform ?? "").toLowerCase();
  const uaPlat = (input.uaDataPlatform ?? "").toLowerCase();
  const uaArch = (input.uaDataArch ?? "").toLowerCase();
  const gpu = (input.webglRenderer ?? "").toLowerCase();

  // Exclude mobile platforms so we fall back cleanly to the releases overview.
  if (
    /iphone|ipad|ipod|android/.test(ua) ||
    uaPlat === "ios" ||
    uaPlat === "android"
  ) {
    return { os: "unknown", arch: "unknown", packageId: null };
  }

  let os: PlatformOS | "unknown" = "unknown";
  if (uaPlat.includes("mac") || plat.includes("mac") || ua.includes("mac os") || ua.includes("macintosh")) {
    os = "macos";
  } else if (uaPlat.includes("win") || plat.includes("win") || ua.includes("windows")) {
    os = "windows";
  } else if (uaPlat.includes("linux") || plat.includes("linux") || ua.includes("linux") || ua.includes("x11")) {
    os = "linux";
  }

  if (os === "unknown") {
    return { os: "unknown", arch: "unknown", packageId: null };
  }

  let arch: PlatformArch | "unknown" = "unknown";
  if (uaArch.includes("arm") || /arm64|aarch64|woa/.test(ua) || /arm64|aarch64/.test(plat)) {
    arch = "arm64";
  } else if (uaArch.includes("x86") || /x86_64|x64|amd64|win64|wow64/.test(ua)) {
    arch = "amd64";
  }

  if (os === "macos") {
    if (arch === "unknown" && gpu) {
      if (gpu.includes("apple")) {
        arch = "arm64";
      } else if (/intel|amd|radeon|nvidia/.test(gpu)) {
        arch = "amd64";
      }
    }
    const resolvedArch: PlatformArch = arch === "amd64" ? "amd64" : "arm64";
    return {
      os,
      arch: resolvedArch,
      packageId: resolvedArch === "amd64" ? "macos-amd64" : "macos-arm64",
    };
  }

  if (os === "windows") {
    const resolvedArch: PlatformArch = arch === "arm64" ? "arm64" : "amd64";
    return {
      os,
      arch: resolvedArch,
      packageId: resolvedArch === "arm64" ? "windows-arm64-exe" : "windows-amd64-exe",
    };
  }

  // Linux: prefer .rpm on Red Hat / Fedora / SUSE user agents, otherwise .deb.
  const resolvedArch: PlatformArch = arch === "arm64" ? "arm64" : "amd64";
  const isRpmDistro = /fedora|red hat|rhel|centos|opensuse|suse|rocky|alma/.test(ua);
  const packageId: PackageId = isRpmDistro
    ? resolvedArch === "arm64"
      ? "linux-arm64-rpm"
      : "linux-amd64-rpm"
    : resolvedArch === "arm64"
      ? "linux-arm64-deb"
      : "linux-amd64-deb";

  return { os, arch: resolvedArch, packageId };
}

export interface GitHubReleaseAsset {
  name: string;
  browser_download_url: string;
  size?: number;
}

export interface GitHubReleaseResponse {
  tag_name?: string;
  html_url?: string;
  assets?: GitHubReleaseAsset[];
}

export interface ResolvedAsset {
  name: string;
  url: string;
  size?: number;
}

export interface ResolvedRelease {
  tag: string | null;
  releaseUrl: string;
  assets: Partial<Record<PackageId, ResolvedAsset>>;
}

/** Match GitHub release assets against the TeleTidy release package catalog. */
export function resolveReleaseAssets(release: GitHubReleaseResponse | null | undefined): ResolvedRelease {
  const tag = typeof release?.tag_name === "string" && release.tag_name.trim() ? release.tag_name.trim() : null;
  const releaseUrl =
    typeof release?.html_url === "string" && release.html_url.startsWith("https://")
      ? release.html_url
      : GITHUB_LATEST_RELEASE_URL;

  const assets: Partial<Record<PackageId, ResolvedAsset>> = {};
  const list = Array.isArray(release?.assets) ? release.assets : [];

  for (const pkg of RELEASE_PACKAGES) {
    const match = list.find(
      (asset) =>
        typeof asset?.name === "string" &&
        typeof asset?.browser_download_url === "string" &&
        pkg.assetRegex.test(asset.name),
    );
    if (match) {
      assets[pkg.id] = {
        name: match.name,
        url: match.browser_download_url,
        size: typeof match.size === "number" ? match.size : undefined,
      };
    }
  }

  return { tag, releaseUrl, assets };
}

/** Format byte size into a human-readable MB/KB label. */
export function formatBytes(bytes?: number): string {
  if (typeof bytes !== "number" || !Number.isFinite(bytes) || bytes <= 0) return "";
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  }
  if (bytes >= 1024) {
    return `${Math.round(bytes / 1024)} KB`;
  }
  return `${bytes} B`;
}

/** Return the one-line install script command for a given OS. */
export function getInstallCommand(os: PlatformOS | "unknown"): { label: string; command: string } {
  if (os === "windows") {
    return { label: "PowerShell", command: INSTALL_PS1_CMD };
  }
  return { label: "Shell (macOS / Linux)", command: INSTALL_SH_CMD };
}

interface NavigatorUAData {
  platform?: string;
  getHighEntropyValues?: (hints: string[]) => Promise<{ platform?: string; architecture?: string }>;
}

function readWebGLRenderer(): string {
  if (typeof document === "undefined") return "";
  try {
    const canvas = document.createElement("canvas");
    const gl = canvas.getContext("webgl") || canvas.getContext("experimental-webgl");
    if (!gl || typeof (gl as WebGLRenderingContext).getExtension !== "function") return "";
    const ctx = gl as WebGLRenderingContext;
    const ext = ctx.getExtension("WEBGL_debug_renderer_info");
    if (!ext) return "";
    const renderer = ctx.getParameter(ext.UNMASKED_RENDERER_WEBGL);
    return typeof renderer === "string" ? renderer : "";
  } catch {
    return "";
  }
}

/** Asynchronously detect the current browser's OS and CPU architecture. */
export async function detectBrowserPlatform(): Promise<DetectedPlatform> {
  if (typeof navigator === "undefined") {
    return { os: "unknown", arch: "unknown", packageId: null };
  }

  let uaDataPlatform: string | undefined;
  let uaDataArch: string | undefined;

  const uaData = (navigator as Navigator & { userAgentData?: NavigatorUAData }).userAgentData;
  if (uaData) {
    uaDataPlatform = uaData.platform;
    if (typeof uaData.getHighEntropyValues === "function") {
      try {
        const high = await uaData.getHighEntropyValues(["platform", "architecture"]);
        uaDataPlatform = high.platform || uaDataPlatform;
        uaDataArch = high.architecture;
      } catch {
        // Fallback to UA string and WebGL heuristics.
      }
    }
  }

  return detectPlatform({
    userAgent: navigator.userAgent,
    platform: navigator.platform,
    uaDataPlatform,
    uaDataArch,
    webglRenderer: uaDataArch ? "" : readWebGLRenderer(),
  });
}

const RELEASE_CACHE_KEY = "teletidy-latest-release-v1";
const RELEASE_CACHE_TTL_MS = 10 * 60 * 1000;

interface CachedReleaseEntry {
  ts: number;
  data: ResolvedRelease;
}

let inFlightRelease: Promise<ResolvedRelease> | null = null;

/**
 * Fetch and cache the latest published GitHub release for `bestony/teletidy`.
 * Falls back gracefully to the GitHub Releases page when unavailable or before
 * the first release is published.
 */
export async function fetchLatestRelease(): Promise<ResolvedRelease> {
  if (typeof window === "undefined") {
    return { tag: null, releaseUrl: GITHUB_LATEST_RELEASE_URL, assets: {} };
  }

  try {
    const raw = window.sessionStorage?.getItem(RELEASE_CACHE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as CachedReleaseEntry;
      if (parsed && typeof parsed.ts === "number" && Date.now() - parsed.ts < RELEASE_CACHE_TTL_MS && parsed.data) {
        return parsed.data;
      }
    }
  } catch {
    // Ignore storage errors in private browsing or restricted contexts.
  }

  if (inFlightRelease) return inFlightRelease;

  inFlightRelease = (async () => {
    try {
      const resp = await fetch(GITHUB_LATEST_API_URL, {
        headers: { Accept: "application/vnd.github+json" },
      });
      if (!resp.ok) {
        return { tag: null, releaseUrl: GITHUB_LATEST_RELEASE_URL, assets: {} };
      }
      const json = (await resp.json()) as GitHubReleaseResponse;
      const resolved = resolveReleaseAssets(json);
      try {
        window.sessionStorage?.setItem(
          RELEASE_CACHE_KEY,
          JSON.stringify({ ts: Date.now(), data: resolved } satisfies CachedReleaseEntry),
        );
      } catch {
        // Ignore storage write errors.
      }
      return resolved;
    } catch {
      return { tag: null, releaseUrl: GITHUB_LATEST_RELEASE_URL, assets: {} };
    } finally {
      inFlightRelease = null;
    }
  })();

  return inFlightRelease;
}
