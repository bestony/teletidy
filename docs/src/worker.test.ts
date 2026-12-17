import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { buildCanonicalRedirect, handleRequest, type WorkerEnv } from "./worker.ts";

function createMockEnv(headers: Record<string, string> = {}): WorkerEnv {
  return {
    ASSETS: {
      async fetch() {
        return new Response("ok", { status: 200, headers });
      },
    },
  };
}

describe("buildCanonicalRedirect", () => {
  it("301-redirects http://teletidy.com/ directly to https://www.teletidy.com/ without HSTS", () => {
    const res = buildCanonicalRedirect(new Request("http://teletidy.com/guides/cleanup-tabs/?ref=test"));
    assert.ok(res);
    assert.equal(res.status, 301);
    assert.equal(res.headers.get("Location"), "https://www.teletidy.com/guides/cleanup-tabs/?ref=test");
    assert.equal(res.headers.get("Strict-Transport-Security"), null);
  });

  it("301-redirects http://www.teletidy.com/ to https://www.teletidy.com/ without HSTS", () => {
    const res = buildCanonicalRedirect(new Request("http://www.teletidy.com/"));
    assert.ok(res);
    assert.equal(res.status, 301);
    assert.equal(res.headers.get("Location"), "https://www.teletidy.com/");
    assert.equal(res.headers.get("Strict-Transport-Security"), null);
  });

  it("301-redirects https://teletidy.com/ to https://www.teletidy.com/ with HSTS", () => {
    const res = buildCanonicalRedirect(new Request("https://teletidy.com/zh-hans/"));
    assert.ok(res);
    assert.equal(res.status, 301);
    assert.equal(res.headers.get("Location"), "https://www.teletidy.com/zh-hans/");
    assert.equal(
      res.headers.get("Strict-Transport-Security"),
      "max-age=31536000; includeSubDomains; preload",
    );
  });

  it("respects cf-visitor http scheme header on www.teletidy.com", () => {
    const res = buildCanonicalRedirect(
      new Request("https://www.teletidy.com/", {
        headers: { "cf-visitor": '{"scheme":"http"}' },
      }),
    );
    assert.ok(res);
    assert.equal(res.status, 301);
    assert.equal(res.headers.get("Location"), "https://www.teletidy.com/");
    assert.equal(res.headers.get("Strict-Transport-Security"), null);
  });

  it("does not redirect canonical https://www.teletidy.com/ requests", () => {
    const res = buildCanonicalRedirect(new Request("https://www.teletidy.com/"));
    assert.equal(res, null);
  });

  it("does not redirect localhost or workers.dev preview hosts", () => {
    assert.equal(buildCanonicalRedirect(new Request("http://localhost:8787/")), null);
    assert.equal(buildCanonicalRedirect(new Request("http://127.0.0.1:8787/")), null);
    assert.equal(buildCanonicalRedirect(new Request("https://teletidy.example.workers.dev/")), null);
  });
});

describe("handleRequest", () => {
  it("adds HSTS on canonical HTTPS responses when absent", async () => {
    const res = await handleRequest(
      new Request("https://www.teletidy.com/"),
      createMockEnv({ Link: '<https://www.teletidy.com/llms.txt>; rel="describedby"' }),
    );
    assert.equal(res.status, 200);
    assert.equal(
      res.headers.get("Strict-Transport-Security"),
      "max-age=31536000; includeSubDomains; preload",
    );
    assert.equal(
      res.headers.get("Link"),
      '<https://www.teletidy.com/llms.txt>; rel="describedby"',
    );
  });

  it("preserves existing HSTS header without duplicating", async () => {
    const res = await handleRequest(
      new Request("https://www.teletidy.com/"),
      createMockEnv({ "Strict-Transport-Security": "max-age=31536000; includeSubDomains; preload" }),
    );
    assert.equal(res.status, 200);
    assert.equal(
      res.headers.get("Strict-Transport-Security"),
      "max-age=31536000; includeSubDomains; preload",
    );
  });
});
