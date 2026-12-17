const CANONICAL_HOST = "www.teletidy.com";
const APEX_HOST = "teletidy.com";
const HSTS_VALUE = "max-age=31536000; includeSubDomains; preload";

export interface AssetsBinding {
  fetch(request: Request): Promise<Response>;
}

export interface WorkerEnv {
  ASSETS: AssetsBinding;
}

function isPlainHttp(request: Request, url: URL): boolean {
  if (url.protocol === "http:") return true;

  const cfVisitor = request.headers.get("cf-visitor");
  if (cfVisitor) {
    try {
      const parsed = JSON.parse(cfVisitor) as { scheme?: string };
      if (parsed.scheme?.toLowerCase() === "http") return true;
    } catch {
      // Ignore malformed proxy headers.
    }
  }

  return false;
}

/**
 * Compute a permanent 301 redirect response when a request hits a non-canonical
 * protocol or hostname variant of teletidy.com (`http://teletidy.com`,
 * `http://www.teletidy.com`, or `https://teletidy.com`).
 *
 * Returns `null` for canonical HTTPS requests to `www.teletidy.com` as well as
 * local dev (`localhost`) and preview (`*.workers.dev`) hosts.
 */
export function buildCanonicalRedirect(request: Request): Response | null {
  const url = new URL(request.url);
  const hostname = url.hostname.toLowerCase();
  const http = isPlainHttp(request, url);

  const isApex = hostname === APEX_HOST;
  const isCanonicalHttp = hostname === CANONICAL_HOST && http;

  if (!isApex && !isCanonicalHttp) {
    return null;
  }

  const target = new URL(request.url);
  target.protocol = "https:";
  target.hostname = CANONICAL_HOST;
  target.port = "";

  const headers = new Headers({
    Location: target.toString(),
    "Cache-Control": "public, max-age=3600",
  });

  // Per RFC 6797 §7.2, HSTS MUST only be sent over HTTPS responses.
  // Sending it on https://teletidy.com redirects also satisfies HSTS preload.
  if (!http) {
    headers.set("Strict-Transport-Security", HSTS_VALUE);
  }

  return new Response(null, { status: 301, headers });
}

export async function handleRequest(request: Request, env: WorkerEnv): Promise<Response> {
  const redirect = buildCanonicalRedirect(request);
  if (redirect) {
    return redirect;
  }

  const response = await env.ASSETS.fetch(request);
  const url = new URL(request.url);
  const hostname = url.hostname.toLowerCase();

  if (
    hostname === CANONICAL_HOST &&
    !isPlainHttp(request, url) &&
    !response.headers.has("Strict-Transport-Security")
  ) {
    const headers = new Headers(response.headers);
    headers.set("Strict-Transport-Security", HSTS_VALUE);
    return new Response(response.body, {
      status: response.status,
      statusText: response.statusText,
      headers,
    });
  }

  return response;
}

export default {
  fetch: handleRequest,
};
