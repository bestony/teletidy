import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  GITHUB_LATEST_RELEASE_URL,
  INSTALL_PS1_CMD,
  INSTALL_SH_CMD,
  detectPlatform,
  formatBytes,
  getInstallCommand,
  resolveReleaseAssets,
} from "./releases.ts";

describe("detectPlatform", () => {
  it("detects macOS Apple Silicon from userAgentData", () => {
    const result = detectPlatform({
      userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
      platform: "MacIntel",
      uaDataPlatform: "macOS",
      uaDataArch: "arm",
    });
    assert.deepEqual(result, { os: "macos", arch: "arm64", packageId: "macos-arm64" });
  });

  it("detects macOS Intel from userAgentData", () => {
    const result = detectPlatform({
      userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
      platform: "MacIntel",
      uaDataPlatform: "macOS",
      uaDataArch: "x86",
    });
    assert.deepEqual(result, { os: "macos", arch: "amd64", packageId: "macos-amd64" });
  });

  it("uses WebGL renderer to distinguish Intel vs Apple Silicon on Safari/Firefox", () => {
    const apple = detectPlatform({
      userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15",
      platform: "MacIntel",
      webglRenderer: "Apple M3 Pro",
    });
    assert.equal(apple.packageId, "macos-arm64");

    const intel = detectPlatform({
      userAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15",
      platform: "MacIntel",
      webglRenderer: "Intel(R) Iris(TM) Plus Graphics",
    });
    assert.equal(intel.packageId, "macos-amd64");
  });

  it("detects Windows x64 and ARM64 installers", () => {
    const win64 = detectPlatform({
      userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
      platform: "Win32",
    });
    assert.deepEqual(win64, { os: "windows", arch: "amd64", packageId: "windows-amd64-exe" });

    const winArm = detectPlatform({
      userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
      uaDataPlatform: "Windows",
      uaDataArch: "arm",
    });
    assert.deepEqual(winArm, { os: "windows", arch: "arm64", packageId: "windows-arm64-exe" });
  });

  it("detects Linux Debian/Ubuntu and Fedora/RPM variants across architectures", () => {
    const ubuntu = detectPlatform({
      userAgent: "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:130.0)",
      platform: "Linux x86_64",
    });
    assert.deepEqual(ubuntu, { os: "linux", arch: "amd64", packageId: "linux-amd64-deb" });

    const fedoraArm = detectPlatform({
      userAgent: "Mozilla/5.0 (X11; Fedora; Linux aarch64; rv:130.0)",
      platform: "Linux aarch64",
    });
    assert.deepEqual(fedoraArm, { os: "linux", arch: "arm64", packageId: "linux-arm64-rpm" });
  });

  it("returns unknown for mobile devices", () => {
    const iphone = detectPlatform({
      userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)",
      platform: "iPhone",
    });
    assert.deepEqual(iphone, { os: "unknown", arch: "unknown", packageId: null });
  });
});

describe("resolveReleaseAssets", () => {
  it("matches all release.yml artifacts to package IDs", () => {
    const base = "https://github.com/bestony/teletidy/releases/download/v0.2.0";
    const resolved = resolveReleaseAssets({
      tag_name: "v0.2.0",
      html_url: "https://github.com/bestony/teletidy/releases/tag/v0.2.0",
      assets: [
        { name: "teletidy-0.2.0-arm64.dmg", browser_download_url: `${base}/teletidy-0.2.0-arm64.dmg`, size: 15_000_000 },
        { name: "teletidy-0.2.0-amd64.dmg", browser_download_url: `${base}/teletidy-0.2.0-amd64.dmg`, size: 15_500_000 },
        { name: "teletidy-setup-0.2.0-amd64.exe", browser_download_url: `${base}/teletidy-setup-0.2.0-amd64.exe`, size: 12_000_000 },
        { name: "teletidy-setup-0.2.0-arm64.exe", browser_download_url: `${base}/teletidy-setup-0.2.0-arm64.exe`, size: 11_800_000 },
        { name: "teletidy-0.2.0-windows-amd64.zip", browser_download_url: `${base}/teletidy-0.2.0-windows-amd64.zip`, size: 11_200_000 },
        { name: "teletidy-0.2.0-windows-arm64.zip", browser_download_url: `${base}/teletidy-0.2.0-windows-arm64.zip`, size: 11_000_000 },
        { name: "teletidy_0.2.0_amd64.deb", browser_download_url: `${base}/teletidy_0.2.0_amd64.deb`, size: 10_000_000 },
        { name: "teletidy_0.2.0_arm64.deb", browser_download_url: `${base}/teletidy_0.2.0_arm64.deb`, size: 9_800_000 },
        { name: "teletidy-0.2.0-1.x86_64.rpm", browser_download_url: `${base}/teletidy-0.2.0-1.x86_64.rpm`, size: 10_100_000 },
        { name: "teletidy-0.2.0-1.aarch64.rpm", browser_download_url: `${base}/teletidy-0.2.0-1.aarch64.rpm`, size: 9_900_000 },
        { name: "teletidy-0.2.0-linux-amd64.tar.gz", browser_download_url: `${base}/teletidy-0.2.0-linux-amd64.tar.gz`, size: 9_500_000 },
        { name: "teletidy-0.2.0-linux-arm64.tar.gz", browser_download_url: `${base}/teletidy-0.2.0-linux-arm64.tar.gz`, size: 9_300_000 },
      ],
    });

    assert.equal(resolved.tag, "v0.2.0");
    assert.equal(Object.keys(resolved.assets).length, 12);
    assert.equal(resolved.assets["macos-arm64"]?.url, `${base}/teletidy-0.2.0-arm64.dmg`);
    assert.equal(resolved.assets["windows-amd64-exe"]?.url, `${base}/teletidy-setup-0.2.0-amd64.exe`);
    assert.equal(resolved.assets["windows-amd64-zip"]?.url, `${base}/teletidy-0.2.0-windows-amd64.zip`);
    assert.equal(resolved.assets["linux-amd64-deb"]?.url, `${base}/teletidy_0.2.0_amd64.deb`);
    assert.equal(resolved.assets["linux-arm64-rpm"]?.url, `${base}/teletidy-0.2.0-1.aarch64.rpm`);
    assert.equal(resolved.assets["linux-amd64-tar"]?.url, `${base}/teletidy-0.2.0-linux-amd64.tar.gz`);
  });

  it("falls back cleanly when no release data is available", () => {
    const resolved = resolveReleaseAssets(null);
    assert.deepEqual(resolved, {
      tag: null,
      releaseUrl: GITHUB_LATEST_RELEASE_URL,
      assets: {},
    });
  });
});

describe("helpers", () => {
  it("formats byte sizes cleanly", () => {
    assert.equal(formatBytes(15 * 1024 * 1024), "15.0 MB");
    assert.equal(formatBytes(512 * 1024), "512 KB");
    assert.equal(formatBytes(0), "");
  });

  it("selects install script by OS", () => {
    assert.equal(getInstallCommand("windows").command, INSTALL_PS1_CMD);
    assert.equal(getInstallCommand("macos").command, INSTALL_SH_CMD);
    assert.equal(getInstallCommand("linux").command, INSTALL_SH_CMD);
  });
});
