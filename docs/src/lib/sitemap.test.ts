import assert from "node:assert/strict";
import path from "node:path";
import { describe, it } from "node:test";
import { fileURLToPath } from "node:url";
import { LOCALES } from "../i18n/locales.ts";
import {
  buildSitemapAlternateLinks,
  createTeletidySitemapSerializer,
  parseGitDates,
} from "./sitemap.ts";

const DOCS_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "../..");
const SITE = "https://www.teletidy.com";

describe("parseGitDates", () => {
  it("parses git log output keeping the most recent timestamp per file", () => {
    const sample = [
      "t:1700000200",
      "",
      "M\tsrc/content/docs/introduction.mdx",
      "t:1700000100",
      "",
      "A\tsrc/content/docs/introduction.mdx",
      "A\tsrc/i18n/content/zh-hans/introduction.mdx",
    ].join("\n");

    const dates = parseGitDates(sample);
    assert.equal(dates.get("src/content/docs/introduction.mdx"), new Date(1700000200 * 1000).toISOString());
    assert.equal(
      dates.get("src/i18n/content/zh-hans/introduction.mdx"),
      new Date(1700000100 * 1000).toISOString(),
    );
  });
});

describe("buildSitemapAlternateLinks", () => {
  it("emits every locale including BCP-47 tags and x-default", () => {
    const links = buildSitemapAlternateLinks("/guides/cleanup-tabs/", SITE, LOCALES);
    assert.ok(links);
    assert.equal(links.length, LOCALES.length + 1);
    assert.deepEqual(links[0], {
      lang: "en",
      url: "https://www.teletidy.com/guides/cleanup-tabs/",
    });
    assert.ok(
      links.some(
        (l) =>
          l.lang === "zh-Hans" &&
          l.url === "https://www.teletidy.com/zh-hans/guides/cleanup-tabs/",
      ),
    );
    assert.deepEqual(links.at(-1), {
      lang: "x-default",
      url: "https://www.teletidy.com/guides/cleanup-tabs/",
    });
  });
});

describe("createTeletidySitemapSerializer", () => {
  it("populates lastmod and xhtml links for landing and localized doc URLs", () => {
    const serialize = createTeletidySitemapSerializer({
      site: SITE,
      projectRoot: DOCS_ROOT,
      fileDates: new Map([
        ["src/i18n/ui/en.json", "2026-12-16T10:00:00.000Z"],
        ["src/components/LandingPage.astro", "2026-12-16T12:00:00.000Z"],
        ["src/i18n/content/zh-hans/introduction.mdx", "2026-12-16T11:30:00.000Z"],
      ]),
      fallbackDate: "2026-12-16T09:00:00.000Z",
    });

    const home = serialize({ url: "https://www.teletidy.com/" });
    assert.equal(home.lastmod, "2026-12-16T12:00:00.000Z");
    assert.equal(home.links?.length, LOCALES.length + 1);
    assert.equal(home.links?.at(-1)?.lang, "x-default");
    assert.equal(home.links?.at(-1)?.url, "https://www.teletidy.com/");

    const zhDoc = serialize({ url: "https://www.teletidy.com/zh-hans/introduction/" });
    assert.equal(zhDoc.lastmod, "2026-12-16T11:30:00.000Z");
    assert.equal(zhDoc.links?.length, LOCALES.length + 1);
    assert.ok(
      zhDoc.links?.some(
        (l) => l.lang === "zh-Hans" && l.url === "https://www.teletidy.com/zh-hans/introduction/",
      ),
    );
  });

  it("falls back to commit date when fileDates is empty (shallow clone simulation)", () => {
    const serialize = createTeletidySitemapSerializer({
      site: SITE,
      projectRoot: DOCS_ROOT,
      fileDates: new Map(),
      fallbackDate: "2026-12-17T07:30:00.000Z",
    });

    const frHome = serialize({ url: "https://www.teletidy.com/fr/" });
    assert.equal(frHome.lastmod, "2026-12-17T07:30:00.000Z");
    assert.equal(frHome.links?.length, LOCALES.length + 1);
  });

  it("preserves an existing item.lastmod provided upstream", () => {
    const serialize = createTeletidySitemapSerializer({
      site: SITE,
      projectRoot: DOCS_ROOT,
      fileDates: new Map(),
      fallbackDate: "2026-12-17T07:30:00.000Z",
    });

    const enDoc = serialize({
      url: "https://www.teletidy.com/introduction/",
      lastmod: "2026-12-16T17:05:04.000Z",
    });
    assert.equal(enDoc.lastmod, "2026-12-16T17:05:04.000Z");
    assert.equal(enDoc.links?.length, LOCALES.length + 1);
  });
});
