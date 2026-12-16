/**
 * Client-side controller for smart OS/arch-aware TeleTidy download buttons,
 * release matrices, and one-line install script switchers.
 */
import {
  GITHUB_LATEST_RELEASE_URL,
  INSTALL_PS1_CMD,
  INSTALL_SH_CMD,
  PACKAGE_BY_ID,
  detectBrowserPlatform,
  fetchLatestRelease,
  formatBytes,
  type DetectedPlatform,
  type PackageId,
  type PlatformOS,
  type ResolvedRelease,
} from "@/lib/releases";

function isPackageId(value: string | undefined): value is PackageId {
  return Boolean(value && value in PACKAGE_BY_ID);
}

function updatePrimaryLink(
  widget: HTMLElement,
  pkgId: PackageId | null,
  release: ResolvedRelease | null,
): void {
  const link = widget.querySelector<HTMLAnchorElement>("[data-download-primary]");
  const labelEl = widget.querySelector<HTMLElement>("[data-download-label]");
  const metaEl = widget.querySelector<HTMLElement>("[data-download-meta]");
  if (!link || !labelEl) return;

  const prefix = widget.dataset.downloadForPrefix || "Download for";
  const fallbackLabel = widget.dataset.downloadFallback || "Download";
  const pkg = pkgId ? PACKAGE_BY_ID[pkgId] : null;
  const asset = pkgId ? release?.assets[pkgId] : undefined;

  if (pkg) {
    labelEl.textContent = `${prefix} ${pkg.label}`;
    link.dataset.trackPlatform = pkg.os;
    link.dataset.trackLabel = `${widget.dataset.location || "download"}_${pkg.id}`;
  } else {
    labelEl.textContent = fallbackLabel;
    link.dataset.trackPlatform = "unknown";
  }

  link.href = asset?.url || release?.releaseUrl || GITHUB_LATEST_RELEASE_URL;

  if (metaEl) {
    const parts: string[] = [];
    if (release?.tag) parts.push(release.tag);
    if (pkg) parts.push(pkg.format);
    const text = parts.join(" · ");
    metaEl.textContent = text;
    metaEl.hidden = !text;
  }

  // Highlight active item inside dropdown menu.
  widget.querySelectorAll<HTMLElement>("[data-package-item]").forEach((item) => {
    const isSelected = item.dataset.packageItem === pkgId;
    item.dataset.selected = isSelected ? "true" : "false";
    const check = item.querySelector<HTMLElement>("[data-package-check]");
    if (check) check.style.opacity = isSelected ? "1" : "0";
  });
}

function hydratePackageLinks(root: ParentNode, release: ResolvedRelease): void {
  root.querySelectorAll<HTMLAnchorElement>("a[data-package-id]").forEach((anchor) => {
    const rawId = anchor.dataset.packageId;
    if (!isPackageId(rawId)) return;
    const asset = release.assets[rawId];
    anchor.href = asset?.url || release.releaseUrl || GITHUB_LATEST_RELEASE_URL;

    const sizeEl = anchor.querySelector<HTMLElement>("[data-package-size]");
    if (sizeEl) {
      const formatted = formatBytes(asset?.size);
      sizeEl.textContent = formatted;
      sizeEl.hidden = !formatted;
    }

    const fileEl = anchor.querySelector<HTMLElement>("[data-package-filename]");
    if (fileEl && asset?.name) {
      fileEl.textContent = asset.name;
    }
  });
}

function bindDropdown(widget: HTMLElement): void {
  if (widget.dataset.downloadBound === "1") return;
  widget.dataset.downloadBound = "1";

  const toggle = widget.querySelector<HTMLButtonElement>("[data-download-toggle]");
  const menu = widget.querySelector<HTMLElement>("[data-download-menu]");
  if (!toggle || !menu) return;

  const setOpen = (open: boolean) => {
    menu.hidden = !open;
    toggle.setAttribute("aria-expanded", open ? "true" : "false");
  };

  toggle.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    const next = menu.hidden;
    // Close other open download menus first.
    document.querySelectorAll<HTMLElement>("[data-download-menu]").forEach((other) => {
      if (other !== menu) {
        other.hidden = true;
        const otherToggle = other
          .closest("[data-download-widget]")
          ?.querySelector<HTMLButtonElement>("[data-download-toggle]");
        otherToggle?.setAttribute("aria-expanded", "false");
      }
    });
    setOpen(next);
  });

  menu.addEventListener("click", (event) => {
    const link = (event.target as Element | null)?.closest<HTMLAnchorElement>("a[data-package-id]");
    if (link && isPackageId(link.dataset.packageId)) {
      widget.dataset.selectedPackage = link.dataset.packageId;
      setOpen(false);
    }
  });

  document.addEventListener("click", (event) => {
    if (!menu.hidden && !widget.contains(event.target as Node)) {
      setOpen(false);
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !menu.hidden) {
      setOpen(false);
      toggle.focus();
    }
  });
}

function updateInstallBox(box: HTMLElement, os: PlatformOS | "unknown"): void {
  const mode: "unix" | "windows" = os === "windows" ? "windows" : "unix";
  const cmd = mode === "windows" ? INSTALL_PS1_CMD : INSTALL_SH_CMD;
  box.dataset.installMode = mode;

  const codeEl = box.querySelector<HTMLElement>("[data-install-code]");
  if (codeEl) codeEl.textContent = cmd;

  box.querySelectorAll<HTMLButtonElement>("[data-install-tab]").forEach((btn) => {
    const active = btn.dataset.installTab === mode;
    btn.setAttribute("aria-pressed", active ? "true" : "false");
    btn.dataset.active = active ? "true" : "false";
  });
}

function bindInstallBox(box: HTMLElement): void {
  if (box.dataset.installBound === "1") return;
  box.dataset.installBound = "1";

  box.querySelectorAll<HTMLButtonElement>("[data-install-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const tab = btn.dataset.installTab === "windows" ? "windows" : "macos";
      updateInstallBox(box, tab);
    });
  });

  const copyBtn = box.querySelector<HTMLButtonElement>("[data-install-copy]");
  const codeEl = box.querySelector<HTMLElement>("[data-install-code]");
  if (copyBtn && codeEl) {
    copyBtn.addEventListener("click", async () => {
      const text = codeEl.textContent?.trim() || "";
      if (!text) return;
      try {
        await navigator.clipboard.writeText(text);
        const orig = copyBtn.dataset.copyLabel || copyBtn.textContent || "Copy";
        const copied = copyBtn.dataset.copiedLabel || "Copied";
        copyBtn.textContent = copied;
        window.setTimeout(() => {
          copyBtn.textContent = orig;
        }, 1600);
      } catch {
        // Clipboard API unavailable; ignore.
      }
    });
  }
}

function highlightMatrix(matrix: HTMLElement, detected: DetectedPlatform, release: ResolvedRelease | null): void {
  const badge = matrix.querySelector<HTMLElement>("[data-release-version]");
  if (badge && release?.tag) {
    badge.textContent = release.tag;
    badge.hidden = false;
  }

  matrix.querySelectorAll<HTMLElement>("[data-matrix-row]").forEach((row) => {
    const isDetected = Boolean(detected.packageId && row.dataset.matrixRow === detected.packageId);
    row.dataset.detected = isDetected ? "true" : "false";
    const pill = row.querySelector<HTMLElement>("[data-detected-pill]");
    if (pill) pill.hidden = !isDetected;
  });
}

async function initDownloadUI(): Promise<void> {
  const widgets = Array.from(document.querySelectorAll<HTMLElement>("[data-download-widget]"));
  const matrices = Array.from(document.querySelectorAll<HTMLElement>("[data-download-matrix]"));
  const installBoxes = Array.from(document.querySelectorAll<HTMLElement>("[data-install-cmd]"));

  if (widgets.length === 0 && matrices.length === 0 && installBoxes.length === 0) return;

  widgets.forEach(bindDropdown);
  installBoxes.forEach(bindInstallBox);

  const detected = await detectBrowserPlatform();

  widgets.forEach((widget) => {
    const selected = isPackageId(widget.dataset.selectedPackage)
      ? widget.dataset.selectedPackage
      : detected.packageId;
    updatePrimaryLink(widget, selected, null);
  });

  installBoxes.forEach((box) => {
    updateInstallBox(box, detected.os);
  });

  matrices.forEach((matrix) => {
    highlightMatrix(matrix, detected, null);
  });

  const release = await fetchLatestRelease();

  widgets.forEach((widget) => {
    const selected = isPackageId(widget.dataset.selectedPackage)
      ? widget.dataset.selectedPackage
      : detected.packageId;
    hydratePackageLinks(widget, release);
    updatePrimaryLink(widget, selected, release);
  });

  matrices.forEach((matrix) => {
    hydratePackageLinks(matrix, release);
    highlightMatrix(matrix, detected, release);
  });
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", () => {
    void initDownloadUI();
  });
} else {
  void initDownloadUI();
}

document.addEventListener("astro:page-load", () => {
  void initDownloadUI();
});
