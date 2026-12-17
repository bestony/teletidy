import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  APP_LICENSE_URL,
  buildFaqPageJsonLd,
  buildSoftwareApplicationJsonLd,
  buildStageImageAlt,
  readAppVersion,
  stripBrandPrefix,
  toJsonLdHeadElement,
} from "./seo.ts";

describe("stripBrandPrefix", () => {
  it("strips TeleTidy brand prefix across separators without duplicating brand", () => {
    assert.equal(
      stripBrandPrefix("TeleTidy — Tidy up Telegram in seconds, not hours."),
      "Tidy up Telegram in seconds, not hours.",
    );
    assert.equal(
      stripBrandPrefix("TeleTidy — 几秒整理 Telegram，而不是几小时。"),
      "几秒整理 Telegram，而不是几小时。",
    );
    assert.equal(stripBrandPrefix("TeleTidy - Fast cleanup"), "Fast cleanup");
    assert.equal(stripBrandPrefix("Introduction"), "Introduction");
    assert.equal(stripBrandPrefix("TeleTidy"), "TeleTidy");
  });
});

describe("buildStageImageAlt", () => {
  const base = {
    previewHeader: "Select chats/bots to remove",
    stageDescription: "Sort by join date and filter restricted chats.",
    tabs: {
      bot: { name: "Bot" },
      channel: { name: "Channel" },
      group: { name: "Group" },
      restricted: { name: "Restricted" },
      contact: { name: "Contact" },
    },
  };

  it("prefers explicit stageImageAlt when provided", () => {
    assert.equal(
      buildStageImageAlt({ ...base, stageImageAlt: "Custom screenshot description." }),
      "Custom screenshot description.",
    );
  });

  it("builds a descriptive localized fallback when stageImageAlt is absent", () => {
    const alt = buildStageImageAlt(base);
    assert.match(alt, /TeleTidy/);
    assert.match(alt, /Bot, Channel, Group, Restricted, Contact/);
    assert.match(alt, /Sort by join date/);
  });
});

describe("structured data builders", () => {
  it("builds valid SoftwareApplication JSON-LD", () => {
    const schema = buildSoftwareApplicationJsonLd({
      description: "Pure-Go Telegram cleaner",
      pageUrl: "https://www.teletidy.com/",
      siteRootUrl: "https://www.teletidy.com/",
      installUrl: "https://www.teletidy.com/getting-started/installation/",
      screenshotUrl: "https://www.teletidy.com/images/app-preview-en.webp",
      imageUrl: "https://www.teletidy.com/og.png",
      inLanguage: "en",
      featureList: ["Bot cleanup", "Channel cleanup"],
      version: "1.0.1",
    });

    assert.equal(schema["@type"], "SoftwareApplication");
    assert.equal(schema.name, "TeleTidy");
    assert.equal(schema.applicationCategory, "UtilitiesApplication");
    assert.equal(schema.operatingSystem, "macOS, Windows, Linux");
    assert.equal(schema.softwareVersion, "1.0.1");
    assert.equal(schema.license, APP_LICENSE_URL);
    assert.deepEqual(schema.offers, {
      "@type": "Offer",
      price: "0",
      priceCurrency: "USD",
    });
  });

  it("reads the current app version from repository mygo.json", () => {
    assert.match(readAppVersion(), /^\d+\.\d+\.\d+/);
  });

  it("builds valid FAQPage JSON-LD matching visible FAQs", () => {
    const schema = buildFaqPageJsonLd({
      pageUrl: "https://www.teletidy.com/",
      inLanguage: "en",
      faqs: [
        { q: "Where are credentials stored?", a: "Locally on your device." },
      ],
    });

    assert.equal(schema["@type"], "FAQPage");
    assert.equal(schema.inLanguage, "en");
    assert.deepEqual(schema.mainEntity, [
      {
        "@type": "Question",
        name: "Where are credentials stored?",
        acceptedAnswer: {
          "@type": "Answer",
          text: "Locally on your device.",
        },
      },
    ]);
  });

  it("escapes < characters safely when serializing script head elements", () => {
    const el = toJsonLdHeadElement({ text: "</script>" });
    assert.equal(el.tag, "script");
    assert.equal(el.attrs.type, "application/ld+json");
    assert.ok(!el.content.includes("</script>"));
    assert.ok(el.content.includes("\\u003c/script>"));
  });
});
