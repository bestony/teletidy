import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  inferPlatform,
  parseDownloadInfo,
  sanitizeParams,
  trackDownload,
  trackEvent,
} from "./analytics.ts";

describe("analytics helpers", () => {
  it("sanitizes undefined parameters", () => {
    const result = sanitizeParams({
      label: "hero_quickstart",
      count: 3,
      enabled: true,
      empty: undefined,
    });
    assert.deepEqual(result, {
      label: "hero_quickstart",
      count: 3,
      enabled: true,
    });
  });

  it("infers platform from installer filenames and URLs", () => {
    assert.equal(inferPlatform("TeleTidy-1.0.0-arm64.dmg"), "macos");
    assert.equal(inferPlatform("teletidy-darwin-universal.zip"), "macos");
    assert.equal(inferPlatform("TeleTidy-Setup.exe"), "windows");
    assert.equal(inferPlatform("teletidy-linux-amd64.tar.gz"), "linux");
    assert.equal(inferPlatform("teletidy-x86_64.AppImage"), "linux");
    assert.equal(inferPlatform("teletidy-source.zip"), "unknown");
  });

  it("detects binary, archive, GitHub release, and explicit download links", () => {
    const dmg = parseDownloadInfo(
      "https://github.com/bestony/teletidy/releases/download/v1.0.0/TeleTidy-1.0.0.dmg",
      "https://www.teletidy.com",
    );
    assert.deepEqual(dmg, {
      fileName: "TeleTidy-1.0.0.dmg",
      fileExtension: "dmg",
      platform: "macos",
      linkUrl: "https://github.com/bestony/teletidy/releases/download/v1.0.0/TeleTidy-1.0.0.dmg",
    });

    const tarGz = parseDownloadInfo(
      "/downloads/teletidy-linux-amd64.tar.gz",
      "https://www.teletidy.com",
    );
    assert.deepEqual(tarGz, {
      fileName: "teletidy-linux-amd64.tar.gz",
      fileExtension: "tar.gz",
      platform: "linux",
      linkUrl: "https://www.teletidy.com/downloads/teletidy-linux-amd64.tar.gz",
    });

    const explicit = parseDownloadInfo(
      "/custom-release",
      "https://www.teletidy.com",
      true,
    );
    assert.equal(explicit?.fileName, "custom-release");

    const normalPage = parseDownloadInfo(
      "/getting-started/installation/",
      "https://www.teletidy.com",
    );
    assert.equal(normalPage, null);
  });
});

describe("trackEvent and trackDownload", () => {
  const originalWindow = globalThis.window;
  const originalDocument = globalThis.document;

  afterEach(() => {
    if (originalWindow === undefined) {
      delete (globalThis as Record<string, unknown>).window;
    } else {
      globalThis.window = originalWindow;
    }
    if (originalDocument === undefined) {
      delete (globalThis as Record<string, unknown>).document;
    } else {
      globalThis.document = originalDocument;
    }
  });

  it("forwards events to window.gtag with page context", () => {
    const calls: unknown[][] = [];
    (globalThis as Record<string, unknown>).window = {
      location: { pathname: "/zh-hant/getting-started/installation/", href: "https://www.teletidy.com/zh-hant/getting-started/installation/" },
      gtag: (...args: unknown[]) => calls.push(args),
    };
    (globalThis as Record<string, unknown>).document = {
      documentElement: { lang: "zh-Hant" },
    };

    trackEvent("cta_click", { label: "hero_quickstart", unused: undefined });

    assert.equal(calls.length, 1);
    assert.deepEqual(calls[0], [
      "event",
      "cta_click",
      {
        page_path: "/zh-hant/getting-started/installation/",
        page_locale: "zh-Hant",
        label: "hero_quickstart",
      },
    ]);
  });

  it("emits file_download with normalized fields", () => {
    const calls: unknown[][] = [];
    (globalThis as Record<string, unknown>).window = {
      location: { pathname: "/", href: "https://www.teletidy.com/" },
      gtag: (...args: unknown[]) => calls.push(args),
    };
    (globalThis as Record<string, unknown>).document = {
      documentElement: { lang: "en" },
    };

    trackDownload({
      fileName: "TeleTidy-1.0.0.dmg",
      fileExtension: "dmg",
      linkUrl: "https://www.teletidy.com/downloads/TeleTidy-1.0.0.dmg",
      linkText: "Download for macOS",
      source: "hero",
    });

    assert.equal(calls.length, 1);
    assert.deepEqual(calls[0], [
      "event",
      "file_download",
      {
        page_path: "/",
        page_locale: "en",
        file_name: "TeleTidy-1.0.0.dmg",
        file_extension: "dmg",
        platform: "macos",
        link_url: "https://www.teletidy.com/downloads/TeleTidy-1.0.0.dmg",
        link_text: "Download for macOS",
        source: "hero",
      },
    ]);
  });
});
